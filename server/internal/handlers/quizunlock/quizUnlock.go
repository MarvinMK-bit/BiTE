package quizunlock

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/Tibz-Dankan/BiTE/internal/pkg"
	"github.com/gofiber/fiber/v2"
)

// How long a quiz unlock invoice stays payable.
const invoiceExpiryMinutes = 15

func currentUser(c *fiber.Ctx) (models.User, error) {
	user, ok := c.Locals("user").(models.User)
	if !ok {
		return user, fiber.NewError(fiber.StatusInternalServerError, "Invalid user type!")
	}
	return user, nil
}

// refreshPending asks Blink whether a pending invoice has been paid and saves
// the new status. It returns the (possibly updated) unlock.
func refreshPending(quizUnlock models.QuizUnlock) models.QuizUnlock {
	if quizUnlock.ID == "" || quizUnlock.Status != models.QuizUnlockStatusPending {
		return quizUnlock
	}

	status, err := pkg.NewBlinkClient().GetInvoicePaymentStatus(quizUnlock.PaymentRequest)
	if err != nil {
		log.Printf("Quiz unlock %s: could not check invoice status: %v", quizUnlock.ID, err)
		// Fall back to our own clock so a dead invoice isn't shown forever.
		if quizUnlock.IsExpiredAt(time.Now()) {
			status = models.QuizUnlockStatusExpired
		} else {
			return quizUnlock
		}
	}

	if status == models.QuizUnlockStatusPaid || status == models.QuizUnlockStatusExpired {
		quizUnlock.Status = status
		if _, err := quizUnlock.Update(); err != nil {
			log.Printf("Quiz unlock %s: could not save status %s: %v", quizUnlock.ID, status, err)
		}
		if status == models.QuizUnlockStatusPaid {
			log.Printf("Quiz unlock %s PAID: user %s unlocked quiz %s (%d sats to %s)",
				quizUnlock.ID, quizUnlock.UserID, quizUnlock.QuizID, quizUnlock.AmountSats, quizUnlock.RecipientAddress)
		}
	}

	return quizUnlock
}

func lockedResponse(c *fiber.Ctx, price int64, pending models.QuizUnlock) error {
	data := fiber.Map{
		"locked":    true,
		"priceSats": price,
	}
	if pending.ID != "" && pending.Status == models.QuizUnlockStatusPending {
		data["paymentRequest"] = pending.PaymentRequest
		data["expiresAt"] = pending.ExpiresAt
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "success", "data": data})
}

func unlockedResponse(c *fiber.Ctx, price int64) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "success",
		"data":   fiber.Map{"locked": false, "priceSats": price},
	})
}

// GetQuizUnlockStatus tells the user whether a quiz is locked for them and,
// if they have an unpaid invoice, checks whether it has now been paid.
// GET /api/v1/quiz/:id/unlock
var GetQuizUnlockStatus = func(c *fiber.Ctx) error {
	quizID := c.Params("id")
	user, err := currentUser(c)
	if err != nil {
		return err
	}

	price, _, err := models.QuizUnlockPrice(quizID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	unlocked, err := models.IsQuizUnlockedFor(user, quizID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if unlocked {
		return unlockedResponse(c, price)
	}

	quizUnlock := models.QuizUnlock{}
	pending, err := quizUnlock.FindLatestPending(user.ID, quizID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	pending = refreshPending(pending)
	if pending.Status == models.QuizUnlockStatusPaid {
		return unlockedResponse(c, price)
	}

	return lockedResponse(c, price, pending)
}

// CreateQuizUnlockInvoice gives the user a Lightning invoice that pays the
// quiz creator's Blink wallet directly. Paying it unlocks the quiz for good.
// POST /api/v1/quiz/:id/unlock
var CreateQuizUnlockInvoice = func(c *fiber.Ctx) error {
	quizID := c.Params("id")
	user, err := currentUser(c)
	if err != nil {
		return err
	}

	price, poster, err := models.QuizUnlockPrice(quizID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	unlocked, err := models.IsQuizUnlockedFor(user, quizID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if unlocked {
		return unlockedResponse(c, price)
	}

	// Reuse an invoice that is still payable instead of making a new one.
	quizUnlock := models.QuizUnlock{}
	pending, err := quizUnlock.FindLatestPending(user.ID, quizID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	pending = refreshPending(pending)
	if pending.Status == models.QuizUnlockStatusPaid {
		return unlockedResponse(c, price)
	}
	if pending.ID != "" && pending.Status == models.QuizUnlockStatusPending &&
		time.Until(pending.ExpiresAt) > time.Minute {
		return lockedResponse(c, price, pending)
	}

	// The creator's verified default Blink address receives the sats.
	address := models.SatsRewardAddress{}
	creatorAddress, err := address.FindDefaultAndVerifiedByUser(poster.ID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if creatorAddress.ID == "" {
		return fiber.NewError(fiber.StatusServiceUnavailable,
			"This quiz can't be unlocked yet: its creator has no verified Blink wallet.")
	}

	blink := pkg.NewBlinkClient()
	walletInfo, err := blink.CheckLightningAddressAvailability(creatorAddress.Address)
	if err != nil {
		return fiber.NewError(fiber.StatusBadGateway, "Couldn't reach the creator's Blink wallet: "+err.Error())
	}
	if walletInfo.WalletID == "" || !strings.EqualFold(walletInfo.WalletCurrency, "BTC") {
		return fiber.NewError(fiber.StatusServiceUnavailable,
			"This quiz can't be unlocked yet: its creator's Blink BTC wallet wasn't found.")
	}

	quiz := models.Quiz{}
	savedQuiz, _ := quiz.FindOne(quizID)
	memo := fmt.Sprintf("BitcoinHighSchool.com: unlock quiz \"%s\"", savedQuiz.Title)
	if runes := []rune(memo); len(runes) > 200 {
		memo = string(runes[:200])
	}

	invoice, err := blink.CreateInvoiceOnBehalfOfRecipient(walletInfo.WalletID, price, memo, invoiceExpiryMinutes)
	if err != nil {
		return fiber.NewError(fiber.StatusBadGateway, "Couldn't create the Lightning invoice: "+err.Error())
	}

	newUnlock, err := quizUnlock.Create(models.QuizUnlock{
		UserID:           user.ID,
		QuizID:           quizID,
		RecipientUserID:  poster.ID,
		RecipientAddress: creatorAddress.Address,
		AmountSats:       price,
		PaymentRequest:   invoice.PaymentRequest,
		PaymentHash:      invoice.PaymentHash,
		Status:           models.QuizUnlockStatusPending,
		ExpiresAt:        time.Now().Add(invoiceExpiryMinutes * time.Minute),
	})
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return lockedResponse(c, price, newUnlock)
}

// GetMyQuizEarnings shows a quiz creator the sats their paid quizzes have
// earned, and which students paid.
// GET /api/v1/quizunlock/earnings
var GetMyQuizEarnings = func(c *fiber.Ctx) error {
	user, err := currentUser(c)
	if err != nil {
		return err
	}

	totalSats, unlockCount, byQuiz, recent, err := models.EarningsForCreator(user.ID, 50)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	if byQuiz == nil {
		byQuiz = []models.QuizEarningByQuiz{}
	}
	if recent == nil {
		recent = []models.QuizEarning{}
	}

	address := models.SatsRewardAddress{}
	wallet, err := address.FindDefaultAndVerifiedByUser(user.ID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "success",
		"data": fiber.Map{
			"priceSats":     user.QuizUnlockSats,
			"walletAddress": wallet.Address,
			"totalSats":     totalSats,
			"unlockCount":   unlockCount,
			"byQuiz":        byQuiz,
			"recent":        recent,
		},
	})
}

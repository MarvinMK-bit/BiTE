package auth

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/joho/godotenv"
)

func UpdateUserToAdminRole() {
	user := models.User{}
	env := os.Getenv("GO_ENV")
	if env == "development" {
		if err := godotenv.Load(); err != nil {
			log.Fatalf("Error loading .env file")
		}
		log.Println("Loaded .env var file")
	}

	adminEmailsStr := os.Getenv("ADMIN_EMAIL")
	if adminEmailsStr == "" {
		log.Println("No admin emails are provided")
		return
	}

	adminEmails := strings.Split(adminEmailsStr, ",")

	// Process each email
	for _, email := range adminEmails {
		email = strings.TrimSpace(email)
		if email == "" {
			continue
		}

		processAdminEmail(email, user)
	}
}

func processAdminEmail(adminEmail string, user models.User) {
	savedUser, err := user.FindByEmail(adminEmail)
	if err != nil {
		log.Printf("Error finding user with email %s: %v", adminEmail, err)
		return
	}

	if savedUser.ID == "" {
		log.Printf("User with email %s doesn't exist!", adminEmail)
		return
	}

	if savedUser.Role == "ADMIN" {
		log.Printf("%s (%s) is already an admin!", savedUser.Name, adminEmail)
		return
	}

	err = savedUser.SetRole("ADMIN")
	if err != nil {
		log.Printf("Error setting role for %s: %v", adminEmail, err)
		return
	}

	_, err = savedUser.Update()
	if err != nil {
		log.Printf("Error updating user %s: %v", adminEmail, err)
		return
	}

	log.Printf("%s (%s) set as ADMIN successfully!", savedUser.Name, adminEmail)
}

// UpdatePaywallAdmins makes every email in PAYWALL_ADMIN_EMAIL (comma-separated)
// an ADMIN whose quizzes cost QUIZ_UNLOCK_SATS sats (default 21) to unlock.
// Users pay that amount by Lightning straight into the admin's verified
// default Blink wallet.
func UpdatePaywallAdmins() {
	emailsStr := os.Getenv("PAYWALL_ADMIN_EMAIL")
	if emailsStr == "" {
		return
	}

	price := int64(21)
	if priceStr := os.Getenv("QUIZ_UNLOCK_SATS"); priceStr != "" {
		parsed, err := strconv.ParseInt(priceStr, 10, 64)
		if err != nil || parsed <= 0 {
			log.Printf("Invalid QUIZ_UNLOCK_SATS %q, using %d sats", priceStr, price)
		} else {
			price = parsed
		}
	}

	for _, email := range strings.Split(emailsStr, ",") {
		email = strings.TrimSpace(email)
		if email == "" {
			continue
		}

		user := models.User{}
		savedUser, err := user.FindByEmail(email)
		if err != nil || savedUser.ID == "" {
			log.Printf("Paywall admin %s doesn't exist yet: they must sign up first", email)
			continue
		}

		if savedUser.Role == "ADMIN" && savedUser.QuizUnlockSats == price {
			log.Printf("%s (%s) is already a paywall admin (%d sats)", savedUser.Name, email, price)
		} else {
			if err := savedUser.SetRole("ADMIN"); err != nil {
				log.Printf("Error setting role for %s: %v", email, err)
				continue
			}
			savedUser.QuizUnlockSats = price
			if _, err := savedUser.Update(); err != nil {
				log.Printf("Error updating paywall admin %s: %v", email, err)
				continue
			}
			log.Printf("%s (%s) set as paywall ADMIN: quizzes cost %d sats", savedUser.Name, email, price)
		}

		address := models.SatsRewardAddress{}
		wallet, err := address.FindDefaultAndVerifiedByUser(savedUser.ID)
		if err != nil || wallet.ID == "" {
			log.Printf("WARNING: paywall admin %s has no verified default Blink address; users can't unlock their quizzes until they add one", email)
		} else {
			log.Printf("Paywall admin %s receives unlock payments at %s", email, wallet.Address)
		}
	}
}

// func init() {
// 	UpdateUserToAdminRole()
// }

package middlewares

import (
	"fmt"

	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/gofiber/fiber/v2"
)

// quizIDResolver finds which quiz a request is about ("" if it can't tell).
type quizIDResolver func(c *fiber.Ctx) string

// requireQuizUnlocked blocks a quiz's questions, answers and attempts until
// the user has paid to unlock it. Free quizzes, admins and the quiz's creator
// pass straight through.
func requireQuizUnlocked(resolve quizIDResolver) fiber.Handler {
	return func(c *fiber.Ctx) error {
		quizID := resolve(c)
		if quizID == "" {
			// Let the handler report a missing or unknown quiz as it already does.
			return c.Next()
		}

		user, ok := c.Locals("user").(models.User)
		if !ok {
			return fiber.NewError(fiber.StatusInternalServerError, "Invalid user type!")
		}

		unlocked, err := models.IsQuizUnlockedFor(user, quizID)
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		if !unlocked {
			price, _, _ := models.QuizUnlockPrice(quizID)
			return fiber.NewError(fiber.StatusPaymentRequired,
				fmt.Sprintf("This quiz is locked. Pay %d sats to unlock it.", price))
		}

		return c.Next()
	}
}

// QuizUnlockByQuizParam checks a route whose URL parameter is the quiz ID.
func QuizUnlockByQuizParam(param string) fiber.Handler {
	return requireQuizUnlocked(func(c *fiber.Ctx) string {
		return c.Params(param)
	})
}

// QuizUnlockByQuizQuery checks a route whose query string carries the quiz ID.
func QuizUnlockByQuizQuery(key string) fiber.Handler {
	return requireQuizUnlocked(func(c *fiber.Ctx) string {
		return c.Query(key)
	})
}

// QuizUnlockByQuestionParam checks a route whose URL parameter is a question ID.
func QuizUnlockByQuestionParam(param string) fiber.Handler {
	return requireQuizUnlocked(func(c *fiber.Ctx) string {
		return models.QuizIDForQuestion(c.Params(param))
	})
}

// QuizUnlockByAnswerParam checks a route whose URL parameter is an answer ID.
func QuizUnlockByAnswerParam(param string) fiber.Handler {
	return requireQuizUnlocked(func(c *fiber.Ctx) string {
		return models.QuizIDForAnswer(c.Params(param))
	})
}

// QuizUnlockByQuestionBody checks a request whose JSON body has a questionID.
func QuizUnlockByQuestionBody() fiber.Handler {
	return requireQuizUnlocked(func(c *fiber.Ctx) string {
		var body struct {
			QuestionID string `json:"questionID"`
		}
		if err := c.BodyParser(&body); err != nil {
			return ""
		}
		return models.QuizIDForQuestion(body.QuestionID)
	})
}

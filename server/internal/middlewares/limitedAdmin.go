package middlewares

import (
	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/gofiber/fiber/v2"
)

// IsFullAdmin allows only full admins. Use it after IsAdmin on site-wide
// admin routes (users, site visits, rewards, rankings, analytics, categories,
// certificates) so limited (paywall) admins can't reach them.
func IsFullAdmin(c *fiber.Ctx) error {
	user, ok := c.Locals("user").(models.User)
	if !ok {
		return fiber.NewError(fiber.StatusInternalServerError, "Invalid user type!")
	}
	if user.IsLimitedAdmin() {
		return fiber.NewError(fiber.StatusForbidden, "You don't have permission to perform this action!")
	}
	return c.Next()
}

// ownsQuiz lets full admins through, and lets a limited admin through only
// when the request is about one of their own quizzes. It also stops a limited
// admin from setting postedByUserID to anyone but themselves.
func ownsQuiz(resolve quizIDResolver) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user, ok := c.Locals("user").(models.User)
		if !ok {
			return fiber.NewError(fiber.StatusInternalServerError, "Invalid user type!")
		}
		if !user.IsLimitedAdmin() {
			return c.Next()
		}

		var body struct {
			PostedByUserID string `json:"postedByUserID" form:"postedByUserID"`
		}
		_ = c.BodyParser(&body)
		if body.PostedByUserID != "" && body.PostedByUserID != user.ID {
			return fiber.NewError(fiber.StatusForbidden, "You can only post as yourself!")
		}

		if resolve == nil {
			return c.Next()
		}
		quizID := resolve(c)
		if quizID == "" || models.QuizOwnerID(quizID) != user.ID {
			return fiber.NewError(fiber.StatusForbidden, "You can only manage your own quizzes!")
		}
		return c.Next()
	}
}

// PostsAsSelf checks only that a limited admin posts as themselves (new quizzes).
func PostsAsSelf() fiber.Handler { return ownsQuiz(nil) }

// OwnsQuizByParam: the URL parameter is the quiz ID.
func OwnsQuizByParam(param string) fiber.Handler {
	return ownsQuiz(func(c *fiber.Ctx) string { return c.Params(param) })
}

// OwnsQuizByQuestionParam: the URL parameter is a question ID.
func OwnsQuizByQuestionParam(param string) fiber.Handler {
	return ownsQuiz(func(c *fiber.Ctx) string { return models.QuizIDForQuestion(c.Params(param)) })
}

// OwnsQuizByAnswerParam: the URL parameter is an answer ID.
func OwnsQuizByAnswerParam(param string) fiber.Handler {
	return ownsQuiz(func(c *fiber.Ctx) string { return models.QuizIDForAnswer(c.Params(param)) })
}

// OwnsQuizByAIPreviewParam: the URL parameter is an AI preview ID.
func OwnsQuizByAIPreviewParam(param string) fiber.Handler {
	return ownsQuiz(func(c *fiber.Ctx) string { return models.QuizIDForAIPreview(c.Params(param)) })
}

// OwnsQuizByQuizQuery: the query string carries the quiz ID.
func OwnsQuizByQuizQuery(key string) fiber.Handler {
	return ownsQuiz(func(c *fiber.Ctx) string { return c.Query(key) })
}

// OwnsQuizByQuestionQuery: the query string carries a question ID.
func OwnsQuizByQuestionQuery(key string) fiber.Handler {
	return ownsQuiz(func(c *fiber.Ctx) string { return models.QuizIDForQuestion(c.Query(key)) })
}

// OwnsQuizByBodyQuizID: the form/JSON body carries quizID (new questions).
func OwnsQuizByBodyQuizID() fiber.Handler {
	return ownsQuiz(func(c *fiber.Ctx) string {
		var body struct {
			QuizID string `json:"quizID" form:"quizID"`
		}
		_ = c.BodyParser(&body)
		return body.QuizID
	})
}

// OwnsQuizByBodyQuestionID: the form/JSON body carries questionID (new
// answers, new AI previews).
func OwnsQuizByBodyQuestionID() fiber.Handler {
	return ownsQuiz(func(c *fiber.Ctx) string {
		var body struct {
			QuestionID string `json:"questionID" form:"questionID"`
		}
		_ = c.BodyParser(&body)
		return models.QuizIDForQuestion(body.QuestionID)
	})
}

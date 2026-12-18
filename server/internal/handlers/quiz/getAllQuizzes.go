package quiz

import (
	"log"

	"github.com/Tibz-Dankan/BiTE/internal/models"
	"github.com/Tibz-Dankan/BiTE/internal/pkg"
	"github.com/gofiber/fiber/v2"
)

var GetAllQuizzes = func(c *fiber.Ctx) error {
	quiz := models.Quiz{}
	limitParam := c.Query("limit")
	cursorParam := c.Query("cursor")
	quizCategoryIDParam := c.Query("quizCategoryID")

	limit, err := pkg.ValidateQueryLimit(limitParam)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	if cursorParam == "" {
		cursorParam = ""
	}

	var userID string
	if c.Locals("userID") != nil {
		userID = c.Locals("userID").(string)
	}

	user, ok := c.Locals("user").(models.User)
	if !ok {
		log.Println("Invalid user type")
		user = models.User{}
	}

	var userRole string
	if user.ID != "" {
		userRole = user.Role
	}

	allQuiz, err := func() ([]map[string]interface{}, error) {
		if userRole == "ADMIN" && user.IsLimitedAdmin() {
			// Limited admins only see and manage their own quizzes.
			return quiz.FindAllWithDetails(limit+1, cursorParam, quizCategoryIDParam, userID, user.ID)
		}
		if userRole == "ADMIN" {
			return quiz.FindAllWithDetails(limit+1, cursorParam, quizCategoryIDParam, userID)
		}
		return quiz.FindAllWithDetailsForUser(limit+1, cursorParam, quizCategoryIDParam, userID)
	}()

	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	var nextCursor string = ""
	var hasNextItems bool = false

	if len(allQuiz) > int(limit) {
		allQuiz = allQuiz[:len(allQuiz)-1] // Remove last element
		nextCursor = allQuiz[len(allQuiz)-1]["id"].(string)
		hasNextItems = true
	}

	pagination := map[string]interface{}{
		"limit":        limit,
		"nextCursor":   nextCursor,
		"hasNextItems": hasNextItems,
		"count":        len(allQuiz),
	}

	response := fiber.Map{
		"status":     "success",
		"data":       allQuiz,
		"pagination": pagination,
	}

	return c.Status(fiber.StatusOK).JSON(response)
}

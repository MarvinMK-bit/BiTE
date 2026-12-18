package main

import (
	"fmt"
	"log"
	"os"

	"github.com/Tibz-Dankan/BiTE/internal/events/subscribers"
	"github.com/Tibz-Dankan/BiTE/internal/handlers/aipreview"
	"github.com/Tibz-Dankan/BiTE/internal/handlers/analytics"
	"github.com/Tibz-Dankan/BiTE/internal/handlers/answer"
	"github.com/Tibz-Dankan/BiTE/internal/handlers/attempt"
	"github.com/Tibz-Dankan/BiTE/internal/handlers/attemptduration"
	"github.com/Tibz-Dankan/BiTE/internal/handlers/auth"
	"github.com/Tibz-Dankan/BiTE/internal/handlers/categorycertificate"
	"github.com/Tibz-Dankan/BiTE/internal/handlers/chesspuzzle"
	"github.com/Tibz-Dankan/BiTE/internal/handlers/health"
	"github.com/Tibz-Dankan/BiTE/internal/handlers/monitor"
	"github.com/Tibz-Dankan/BiTE/internal/handlers/question"
	"github.com/Tibz-Dankan/BiTE/internal/handlers/quiz"
	"github.com/Tibz-Dankan/BiTE/internal/handlers/quizcategory"
	"github.com/Tibz-Dankan/BiTE/internal/handlers/quizunlock"
	"github.com/Tibz-Dankan/BiTE/internal/handlers/ranking"
	"github.com/Tibz-Dankan/BiTE/internal/handlers/satsreward"
	"github.com/Tibz-Dankan/BiTE/internal/handlers/sitevisit"
	"github.com/Tibz-Dankan/BiTE/internal/handlers/status"
	"github.com/Tibz-Dankan/BiTE/internal/handlers/user"
	"github.com/Tibz-Dankan/BiTE/internal/middlewares"
	"github.com/Tibz-Dankan/BiTE/internal/pkg"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
)

func main() {
	app := fiber.New(fiber.Config{
		ErrorHandler: pkg.DefaultErrorHandler,
	})

	app.Use(cors.New(cors.Config{
		AllowOrigins:  "*",
		AllowHeaders:  "Origin, Content-Type, Accept, Authorization, X-Device",
		ExposeHeaders: "Content-Length",
	}))

	app.Use(logger.New())

	// app.Use(middlewares.RateLimit)
	app.Use(middlewares.SetClientIP)

	// Load dev .env file
	env := os.Getenv("GO_ENV")
	if env == "development" {
		err := godotenv.Load()
		if err != nil {
			log.Fatalf("Error loading .env file")
		}
		log.Println("Loaded .env var file")
	}

	// Promote every email listed in ADMIN_EMAIL (comma-separated) to ADMIN
	auth.UpdateUserToAdminRole()
	// Promote PAYWALL_ADMIN_EMAIL users to ADMIN with paid (QUIZ_UNLOCK_SATS) quizzes
	auth.UpdatePaywallAdmins()

	// auth
	userGroup := app.Group("/api/v1/user", func(c *fiber.Ctx) error {
		return c.Next()
	})
	userGroup.Post("/auth/signup", middlewares.LockSignUp, auth.SignUp)
	userGroup.Post("/auth/signin", auth.SignIn)
	userGroup.Post("/auth/rt-signin", auth.SignInWithRefreshToken)
	userGroup.Post("/auth/forgot-password", auth.ForgotPassword)
	userGroup.Patch("/auth/verify-otp", auth.VerifyOTP)
	userGroup.Patch("/auth/reset-password/:otp", auth.ResetPassword)
	userGroup.Patch("/:id/auth/change-password", middlewares.Auth, auth.ChangePassword)
	userGroup.Patch("/:id/image", middlewares.Auth, auth.UpdateUserImage)
	userGroup.Patch("/:id", middlewares.Auth, auth.UpdateUser)
	userGroup.Get("/", middlewares.Auth, middlewares.IsAdmin, middlewares.IsFullAdmin, user.GetAllUsers)

	// Quiz Category
	quizCategoryGroup := app.Group("/api/v1/quizcategory", func(c *fiber.Ctx) error {
		return c.Next()
	})
	quizCategoryGroup.Post("/", middlewares.Auth, middlewares.IsAdmin, middlewares.IsFullAdmin, quizcategory.PostQuizCategory)
	quizCategoryGroup.Patch("/:id", middlewares.Auth, middlewares.IsAdmin, middlewares.IsFullAdmin, quizcategory.UpdateQuizCategory)
	quizCategoryGroup.Get("/:id", middlewares.Auth, quizcategory.GetQuizCategory)
	quizCategoryGroup.Get("/", middlewares.Auth, quizcategory.GetAllQuizCategories)
	quizCategoryGroup.Delete("/:id", middlewares.Auth, middlewares.IsAdmin, middlewares.IsFullAdmin, quizcategory.DeleteQuizCategory)
	quizCategoryGroup.Patch("/:id/attachment/:attachmentID", middlewares.Auth, middlewares.IsAdmin, middlewares.IsFullAdmin, quizcategory.UpdateQuizCategoryAttachment)

	// Quiz
	quizGroup := app.Group("/api/v1/quiz", func(c *fiber.Ctx) error {
		return c.Next()
	})
	quizGroup.Post("/", middlewares.Auth, middlewares.IsAdmin, middlewares.PostsAsSelf(), quiz.PostQuiz)
	quizGroup.Post("/:id/duplicate", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByParam("id"), quiz.DuplicateQuiz)
	quizGroup.Patch("/:id", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByParam("id"), quiz.UpdateQuiz)
	quizGroup.Patch("/:id/dates", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByParam("id"), quiz.UpdateQuizDates)
	quizGroup.Get("/search", middlewares.Auth, quiz.SearchQuiz)
	quizGroup.Get("/:id/unlock", middlewares.Auth, quizunlock.GetQuizUnlockStatus)
	quizGroup.Post("/:id/unlock", middlewares.Auth, quizunlock.CreateQuizUnlockInvoice)
	quizGroup.Get("/:id", middlewares.Auth, middlewares.QuizUnlockByQuizParam("id"), quiz.GetQuiz)
	quizGroup.Get("/", middlewares.Auth, quiz.GetAllQuizzes)
	quizGroup.Delete("/:id", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByParam("id"), quiz.DeleteQuiz)
	quizGroup.Patch("/:id/attachment/:attachmentID", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByParam("id"), quiz.UpdateQuizAttachment)
	quizGroup.Patch("/:id/attemptable", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByParam("id"), quiz.MakeQuizAttemptable)
	quizGroup.Patch("/:id/unattemptable", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByParam("id"), quiz.MakeQuizUnAttemptable)
	quizGroup.Patch("/:id/show", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByParam("id"), quiz.ShowQuiz)
	quizGroup.Patch("/:id/hide", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByParam("id"), quiz.HideQuiz)
	quizGroup.Patch("/auto-number-questions", middlewares.Auth, middlewares.IsAdmin, middlewares.IsFullAdmin, quiz.AutoNumberAllQuizzesQuestions)
	quizGroup.Patch("/:id/auto-number-questions", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByParam("id"), quiz.AutoNumberQuizQuestions)
	quizGroup.Get("/", middlewares.Auth, quiz.GetAllQuizzes)
	quizGroup.Get("/attempt/:id", middlewares.Auth, middlewares.QuizUnlockByQuizParam("id"), quiz.GetQuizDataForAttempt)
	quizGroup.Get("/attempted-data/:id", middlewares.Auth, middlewares.QuizUnlockByQuizParam("id"), quiz.GetQuizAttemptedData)
	quizGroup.Get("/analytics/summary", middlewares.Auth, middlewares.IsAdmin, middlewares.IsFullAdmin, quiz.GetQuizAnalytics)
	quizGroup.Get("/user/:userID/progress", middlewares.Auth, quiz.GetQuizzesByUserAndProgress)
	quizGroup.Get("/user/:userID/progress/count", middlewares.Auth, quiz.GetQuizUserProgressCount)

	// Quiz unlock earnings (for creators of paid quizzes)
	quizUnlockGroup := app.Group("/api/v1/quizunlock", func(c *fiber.Ctx) error {
		return c.Next()
	})
	quizUnlockGroup.Get("/earnings", middlewares.Auth, middlewares.IsAdmin, quizunlock.GetMyQuizEarnings)

	// Question
	questionGroup := app.Group("/api/v1/question", func(c *fiber.Ctx) error {
		return c.Next()
	})
	questionGroup.Post("/", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByBodyQuizID(), question.PostQuestion)
	questionGroup.Get("/search", middlewares.Auth, middlewares.QuizUnlockByQuizQuery("quizID"), question.SearchQuestion)
	questionGroup.Get("/next-sequence", middlewares.Auth, middlewares.IsAdmin, question.GetNextQuestionSequenceNumber)
	questionGroup.Patch("/:id", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByQuestionParam("id"), question.UpdateQuestion)
	questionGroup.Get("/:id", middlewares.Auth, middlewares.QuizUnlockByQuestionParam("id"), question.GetQuestion)
	questionGroup.Delete("/:id", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByQuestionParam("id"), question.DeleteQuestion)
	questionGroup.Get("/quiz/:quizID", middlewares.Auth, middlewares.QuizUnlockByQuizParam("quizID"), question.GetAllQuestionsByQuiz)
	questionGroup.Patch("/:id/attachment/:attachmentID", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByQuestionParam("id"), question.UpdateQuestionAttachment)
	questionGroup.Patch("/:id/show-ai-preview", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByQuestionParam("id"), question.ShowQuestionAIPreview)
	questionGroup.Patch("/:id/hide-ai-preview", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByQuestionParam("id"), question.HideQuestionAIPreview)
	questionGroup.Patch("/quiz/:quizID/show-ai-preview", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByParam("quizID"), question.ShowAllQuestionsAIPreviewByQuiz)
	questionGroup.Patch("/quiz/:quizID/hide-ai-preview", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByParam("quizID"), question.HideAllQuestionsAIPreviewByQuiz)

	// Answer
	answerGroup := app.Group("/api/v1/answer", func(c *fiber.Ctx) error {
		return c.Next()
	})
	answerGroup.Post("/", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByBodyQuestionID(), answer.PostAnswer)
	answerGroup.Get("/next-sequence", middlewares.Auth, middlewares.IsAdmin, answer.GetNextAnswerSequenceNumber)
	answerGroup.Patch("/:id", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByAnswerParam("id"), answer.UpdateAnswer)
	answerGroup.Get("/:id", middlewares.Auth, middlewares.QuizUnlockByAnswerParam("id"), answer.GetAnswer)
	answerGroup.Delete("/:id", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByAnswerParam("id"), answer.DeleteAnswer)
	answerGroup.Get("/question/:questionID", middlewares.Auth, middlewares.QuizUnlockByQuestionParam("questionID"), answer.GetAllAnswersByQuestion)
	answerGroup.Patch("/:id/attachment/:attachmentID", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByAnswerParam("id"), answer.UpdateAnswerAttachment)

	// Attempt
	attemptGroup := app.Group("/api/v1/attempt", func(c *fiber.Ctx) error {
		return c.Next()
	})
	attemptGroup.Post("/", middlewares.Auth, middlewares.QuizUnlockByQuestionBody(), attempt.PostAttempt)

	// AttemptDuration
	attemptDurationGroup := app.Group("/api/v1/attemptduration", func(c *fiber.Ctx) error {
		return c.Next()
	})
	attemptDurationGroup.Patch("/quiz/:quizID", middlewares.Auth, attemptduration.UpdateAttemptDuration)
	attemptDurationGroup.Get("/quiz/:quizID", middlewares.Auth, attemptduration.GetAttemptDuration)

	// SiteVisit
	siteVisitGroup := app.Group("/api/v1/sitevisit", func(c *fiber.Ctx) error {
		return c.Next()
	})
	siteVisitGroup.Post("/", middlewares.SetUserInRequest, sitevisit.PostSiteVisit)
	siteVisitGroup.Get("/", middlewares.Auth, middlewares.IsAdmin, middlewares.IsFullAdmin, sitevisit.GetSiteVisits)

	// Ranking
	rankingGroup := app.Group("/api/v1/ranking", func(c *fiber.Ctx) error {
		return c.Next()
	})
	rankingGroup.Get("/users", middlewares.Auth, middlewares.IsAdmin, middlewares.IsFullAdmin, ranking.GetUsersWithRanks)

	// Analytics
	analyticsGroup := app.Group("/api/v1/analytics", func(c *fiber.Ctx) error {
		return c.Next()
	})
	analyticsGroup.Get("/admin", middlewares.Auth, middlewares.IsAdmin, middlewares.IsFullAdmin, analytics.GetAdminAnalytics)
	analyticsGroup.Get("/user", middlewares.Auth, analytics.GetUserAnalytics)

	// SatsReward
	satsRewardGroup := app.Group("/api/v1/satsreward", func(c *fiber.Ctx) error {
		return c.Next()
	})
	satsRewardGroup.Get("/", middlewares.Auth, middlewares.IsAdmin, middlewares.IsFullAdmin, satsreward.GetAllSatsRewards)
	satsRewardGroup.Patch("/:satsRewardID/reconcile", middlewares.Auth, middlewares.IsAdmin, middlewares.IsFullAdmin, satsreward.ReconcileSatsReward)
	satsRewardGroup.Patch("/:satsRewardID/claim", middlewares.Auth, satsreward.ClaimSatsReward)
	satsRewardGroup.Post("/claim-quiz", middlewares.Auth, satsreward.ClaimQuizSatsReward)
	satsRewardGroup.Get("/user/:userID", middlewares.Auth, satsreward.GetAllSatsRewardsByUser)
	satsRewardGroup.Get("/user/:userID/quizzes", middlewares.Auth, satsreward.GetAllUserSatsRewardForQuizzes)
	satsRewardGroup.Get("/user/:userID/stats", middlewares.Auth, satsreward.GetUserSatsRewardStats)
	satsRewardGroup.Post("/address", middlewares.Auth, satsreward.PostSatsRewardAddress)
	satsRewardGroup.Get("/address", middlewares.Auth, middlewares.IsAdmin, middlewares.IsFullAdmin, satsreward.GetAllSatsRewardAddresses)
	satsRewardGroup.Get("/address/user/:userID", middlewares.Auth, satsreward.GetSatsRewardAddressesByUser)
	satsRewardGroup.Patch("/address/:address/verify", middlewares.Auth, satsreward.VerifySatsRewardAddress)
	satsRewardGroup.Patch("/address/:id/edit", middlewares.Auth, satsreward.UpdateSatsRewardAddress)
	satsRewardGroup.Patch("/address/:id/default", middlewares.Auth, satsreward.MakeDefaultSatsRewardAddress)
	satsRewardGroup.Get("/operations", middlewares.Auth, middlewares.IsAdmin, middlewares.IsFullAdmin, satsreward.GetAllSatsRewardOperations)

	// CategoryCertificate
	categoryCertificateGroup := app.Group("/api/v1/certificate", func(c *fiber.Ctx) error {
		return c.Next()
	})
	categoryCertificateGroup.Post("/", middlewares.Auth, middlewares.IsAdmin, middlewares.IsFullAdmin, categorycertificate.PostCategoryCertificate)
	categoryCertificateGroup.Get("/", middlewares.Auth, categorycertificate.GetAllCategoryCertificates)
	categoryCertificateGroup.Get("/awards", middlewares.Auth, middlewares.IsAdmin, middlewares.IsFullAdmin, categorycertificate.GetAllCertificatesAwarded)
	categoryCertificateGroup.Get("/awards/user/:userID", middlewares.Auth, categorycertificate.GetCertificatesAwardedByUser)
	categoryCertificateGroup.Post("/claim", middlewares.Auth, categorycertificate.ClaimCertificate)
	categoryCertificateGroup.Get("/:id/claim-status/user/:userID", middlewares.Auth, categorycertificate.GetCertificateClaimStatus)
	categoryCertificateGroup.Get("/:certID/awards/user/:userID", middlewares.Auth, categorycertificate.GetCertificateAwardByUser)
	categoryCertificateGroup.Get("/:id", middlewares.Auth, categorycertificate.GetCategoryCertificate)
	categoryCertificateGroup.Put("/:id", middlewares.Auth, middlewares.IsAdmin, middlewares.IsFullAdmin, categorycertificate.UpdateCategoryCertificate)
	categoryCertificateGroup.Patch("/:id", middlewares.Auth, middlewares.IsAdmin, middlewares.IsFullAdmin, categorycertificate.PatchCategoryCertificate)
	categoryCertificateGroup.Delete("/:id", middlewares.Auth, middlewares.IsAdmin, middlewares.IsFullAdmin, categorycertificate.DeleteCategoryCertificate)
	categoryCertificateGroup.Delete("/awards/:id", middlewares.Auth, middlewares.IsAdmin, middlewares.IsFullAdmin, categorycertificate.DeleteCertificateAwarded)

	// AI Preview
	aiPreviewGroup := app.Group("/api/v1/aipreview", func(c *fiber.Ctx) error {
		return c.Next()
	})
	aiPreviewGroup.Post("/", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByBodyQuestionID(), aipreview.PostAIPreview)
	aiPreviewGroup.Get("/question/:questionID", middlewares.Auth, middlewares.QuizUnlockByQuestionParam("questionID"), aipreview.GetAllAIPreviewsByQuestion)
	aiPreviewGroup.Get("/:id", middlewares.Auth, middlewares.IsAdmin, aipreview.GetAIPreview)
	aiPreviewGroup.Put("/:id", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByAIPreviewParam("id"), aipreview.UpdateAIPreview)
	aiPreviewGroup.Delete("/:id", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByAIPreviewParam("id"), aipreview.DeleteAIPreview)
	aiPreviewGroup.Patch("/:id/default", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByAIPreviewParam("id"), aipreview.MakeDefaultAIPreview)
	aiPreviewGroup.Post("/quiz/:quizID", middlewares.Auth, middlewares.IsAdmin, middlewares.OwnsQuizByParam("quizID"), aipreview.PostAIPreviewsByQuiz)
	aiPreviewGroup.Get("/quiz/:quizID/exists", middlewares.Auth, aipreview.CheckAIPreviewsByQuiz)

	// Chess Puzzle
	chessPuzzleGroup := app.Group("/api/v1/chesspuzzle", func(c *fiber.Ctx) error {
		return c.Next()
	})
	chessPuzzleGroup.Get("/next", middlewares.Auth, chesspuzzle.GetNextChessPuzzle)
	chessPuzzleGroup.Get("/rating", middlewares.Auth, chesspuzzle.GetChessUserPuzzleRating)
	chessPuzzleGroup.Get("/user/:userID/rewards", middlewares.Auth, chesspuzzle.GetChessPuzzleSatsRewardsByUser)
	chessPuzzleGroup.Get("/user/:userID/claims", middlewares.Auth, chesspuzzle.GetClaimableChessPuzzleRewardsByUser)
	chessPuzzleGroup.Get("/:id", middlewares.Auth, middlewares.IsAdmin, middlewares.IsFullAdmin, chesspuzzle.GetChessPuzzleDetails)
	chessPuzzleGroup.Post("/move", middlewares.Auth, chesspuzzle.ValidateChessPuzzleMove)
	chessPuzzleGroup.Post("/attempt", middlewares.Auth, chesspuzzle.PostChessPuzzleAttempt)
	chessPuzzleGroup.Post("/claim", middlewares.Auth, chesspuzzle.ClaimChessPuzzleSatsReward)

	// Metrics
	app.Get("/metrics", monitor.GetMetrics)

	// Status
	app.Get("/status", status.GetAppStatus)

	// Health
	app.Get("/health", health.CheckHealth)

	app.Use("*", func(c *fiber.Ctx) error {
		message := fmt.Sprintf("api route '%s' doesn't exist!", c.Path())
		return fiber.NewError(fiber.StatusNotFound, message)
	})

	// Initialize event subscribers
	subscribers.InitEventSubscribers()

	log.Fatal(app.Listen("0.0.0.0:5000"))
}

package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	QuizUnlockStatusPending = "PENDING"
	QuizUnlockStatusPaid    = "PAID"
	QuizUnlockStatusExpired = "EXPIRED"
)

func (qu *QuizUnlock) BeforeCreate(tx *gorm.DB) error {
	tx.Statement.SetColumn("ID", uuid.New().String())
	return nil
}

func (qu *QuizUnlock) Create(quizUnlock QuizUnlock) (QuizUnlock, error) {
	if err := db.Create(&quizUnlock).Error; err != nil {
		return quizUnlock, err
	}
	return quizUnlock, nil
}

// IsPaid reports whether the user has a PAID unlock for the quiz.
func (qu *QuizUnlock) IsPaid(userID, quizID string) (bool, error) {
	var count int64
	err := db.Model(&QuizUnlock{}).
		Where("\"userID\" = ? AND \"quizID\" = ? AND \"status\" = ?", userID, quizID, QuizUnlockStatusPaid).
		Count(&count).Error
	return count > 0, err
}

// FindLatestPending returns the newest PENDING unlock for the user and quiz.
// An empty ID means there is none.
func (qu *QuizUnlock) FindLatestPending(userID, quizID string) (QuizUnlock, error) {
	var quizUnlock QuizUnlock
	err := db.Where("\"userID\" = ? AND \"quizID\" = ? AND \"status\" = ?", userID, quizID, QuizUnlockStatusPending).
		Order("\"createdAt\" DESC").
		First(&quizUnlock).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return quizUnlock, err
	}
	return quizUnlock, nil
}

func (qu *QuizUnlock) Update() (QuizUnlock, error) {
	err := db.Save(qu).Error
	return *qu, err
}

// QuizUnlockPrice returns how many sats a user must pay to open the quiz and
// the user who posted it. A price of 0 means the quiz is free.
func QuizUnlockPrice(quizID string) (int64, User, error) {
	var quiz Quiz
	if err := db.First(&quiz, "id = ?", quizID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return 0, User{}, nil
		}
		return 0, User{}, err
	}

	var poster User
	if err := db.First(&poster, "id = ?", quiz.PostedByUserID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return 0, User{}, nil
		}
		return 0, User{}, err
	}

	if poster.Role != "ADMIN" || poster.QuizUnlockSats <= 0 {
		return 0, poster, nil
	}
	return poster.QuizUnlockSats, poster, nil
}

// IsQuizUnlockedFor reports whether the user may open the quiz's content.
// Admins and the quiz's creator always can; free quizzes are open to everyone.
func IsQuizUnlockedFor(user User, quizID string) (bool, error) {
	price, poster, err := QuizUnlockPrice(quizID)
	if err != nil {
		return false, err
	}
	if price == 0 || user.Role == "ADMIN" || user.ID == poster.ID {
		return true, nil
	}
	quizUnlock := QuizUnlock{}
	return quizUnlock.IsPaid(user.ID, quizID)
}

// QuizIDForQuestion returns the quiz a question belongs to ("" if not found).
func QuizIDForQuestion(questionID string) string {
	var question Question
	if err := db.Select("\"quizID\"").First(&question, "id = ?", questionID).Error; err != nil {
		return ""
	}
	return question.QuizID
}

// QuizIDForAnswer returns the quiz an answer belongs to ("" if not found).
func QuizIDForAnswer(answerID string) string {
	var answer Answer
	if err := db.Select("\"questionID\"").First(&answer, "id = ?", answerID).Error; err != nil {
		return ""
	}
	return QuizIDForQuestion(answer.QuestionID)
}

// IsExpiredAt reports whether a pending invoice has passed its expiry time.
func (qu *QuizUnlock) IsExpiredAt(now time.Time) bool {
	return !qu.ExpiresAt.IsZero() && now.After(qu.ExpiresAt)
}

// IsLimitedAdmin reports whether the user is a paywall admin: an ADMIN whose
// quizzes cost sats. Limited admins manage only their own quizzes and can't
// see site-wide data (users, site visits, rewards, rankings, analytics).
func (u User) IsLimitedAdmin() bool {
	return u.Role == "ADMIN" && u.QuizUnlockSats > 0
}

// QuizOwnerID returns who posted the quiz ("" if the quiz doesn't exist).
func QuizOwnerID(quizID string) string {
	var quiz Quiz
	if err := db.Select("\"postedByUserID\"").First(&quiz, "id = ?", quizID).Error; err != nil {
		return ""
	}
	return quiz.PostedByUserID
}

// QuizIDForAIPreview returns the quiz an AI preview belongs to ("" if not found).
func QuizIDForAIPreview(aiPreviewID string) string {
	var aiPreview AIPreview
	if err := db.Select("\"questionID\"").First(&aiPreview, "id = ?", aiPreviewID).Error; err != nil {
		return ""
	}
	return QuizIDForQuestion(aiPreview.QuestionID)
}

// QuizEarning is one paid unlock of a creator's quiz, with the student who paid.
type QuizEarning struct {
	QuizID      string    `json:"quizID"`
	QuizTitle   string    `json:"quizTitle"`
	StudentName string    `json:"studentName"`
	AmountSats  int64     `json:"amountSats"`
	PaidAt      time.Time `json:"paidAt"`
}

// QuizEarningByQuiz totals the paid unlocks of one quiz.
type QuizEarningByQuiz struct {
	QuizID      string `json:"quizID"`
	QuizTitle   string `json:"quizTitle"`
	UnlockCount int64  `json:"unlockCount"`
	TotalSats   int64  `json:"totalSats"`
}

// EarningsForCreator returns what a quiz creator has earned from paid
// unlocks: overall totals, a per-quiz breakdown, and the most recent unlocks
// with the name of the student who paid.
func EarningsForCreator(creatorID string, recentLimit int) (totalSats int64, unlockCount int64, byQuiz []QuizEarningByQuiz, recent []QuizEarning, err error) {
	base := db.Table("quiz_unlocks AS qu").
		Where("qu.\"recipientUserID\" = ? AND qu.status = ?", creatorID, QuizUnlockStatusPaid)

	var totals struct {
		TotalSats   int64
		UnlockCount int64
	}
	if err = base.Session(&gorm.Session{}).
		Select("COALESCE(SUM(qu.\"amountSats\"), 0) AS total_sats, COUNT(*) AS unlock_count").
		Scan(&totals).Error; err != nil {
		return
	}

	if err = base.Session(&gorm.Session{}).
		Select("qu.\"quizID\" AS quiz_id, COALESCE(q.title, '(deleted quiz)') AS quiz_title, COUNT(*) AS unlock_count, SUM(qu.\"amountSats\") AS total_sats").
		Joins("LEFT JOIN quizzes AS q ON q.id::text = qu.\"quizID\"").
		Group("qu.\"quizID\", q.title").
		Order("total_sats DESC").
		Scan(&byQuiz).Error; err != nil {
		return
	}

	if err = base.Session(&gorm.Session{}).
		Select("qu.\"quizID\" AS quiz_id, COALESCE(q.title, '(deleted quiz)') AS quiz_title, COALESCE(u.name, '(deleted user)') AS student_name, qu.\"amountSats\" AS amount_sats, qu.\"updatedAt\" AS paid_at").
		Joins("LEFT JOIN quizzes AS q ON q.id::text = qu.\"quizID\"").
		Joins("LEFT JOIN users AS u ON u.id::text = qu.\"userID\"").
		Order("qu.\"updatedAt\" DESC").
		Limit(recentLimit).
		Scan(&recent).Error; err != nil {
		return
	}

	return totals.TotalSats, totals.UnlockCount, byQuiz, recent, nil
}

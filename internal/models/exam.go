package models

import "time"

// 考试状态。
const (
	ExamOngoing   = "ongoing"
	ExamSubmitted = "submitted"
	ExamExpired   = "expired"
)

// ExamSession 是一次模拟考试的会话。QuestionIDs 与 Answers 由 GORM JSON serializer 存储。
// Answers 的 key 是题目 ID 的字符串形式。
type ExamSession struct {
	ID           uint                `json:"id" gorm:"primaryKey"`
	QuestionIDs  []uint              `json:"question_ids" gorm:"serializer:json"`
	Answers      map[string][]string `json:"-" gorm:"serializer:json"`
	DurationSec  int                 `json:"duration_sec"`
	StartedAt    time.Time           `json:"started_at"`
	Deadline     time.Time           `json:"deadline"`
	Status       string              `json:"status" gorm:"size:16;index"`
	Score        float64             `json:"score"`
	CorrectCount int                 `json:"correct_count"`
	TotalCount   int                 `json:"total_count"`
	SubmittedAt  *time.Time          `json:"submitted_at"`
	CreatedAt    time.Time           `json:"created_at"`
	UpdatedAt    time.Time           `json:"updated_at"`
}

// ExamRecord 是一次已结束考试的成绩记录。
type ExamRecord struct {
	ID           uint         `json:"id" gorm:"primaryKey"`
	SessionID    uint         `json:"session_id" gorm:"index"`
	TotalCount   int          `json:"total_count"`
	CorrectCount int          `json:"correct_count"`
	Score        float64      `json:"score"`
	DurationSec  int          `json:"duration_sec"`
	Status       string       `json:"status" gorm:"size:16"`
	StartedAt    time.Time    `json:"started_at"`
	SubmittedAt  time.Time    `json:"submitted_at"`
	Details      []ExamAnswer `json:"details" gorm:"foreignKey:RecordID"`
	CreatedAt    time.Time    `json:"created_at"`
}

// ExamAnswer 记录考试中每道题的作答与判定结果。
type ExamAnswer struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	RecordID      uint      `json:"record_id" gorm:"index"`
	QuestionID    uint      `json:"question_id" gorm:"index"`
	Stem          string    `json:"stem" gorm:"type:text"`
	Category      string    `json:"category" gorm:"size:64"`
	Difficulty    string    `json:"difficulty" gorm:"size:16"`
	Type          string    `json:"type" gorm:"size:16"`
	Options       []string  `json:"options" gorm:"serializer:json"`
	UserAnswer    []string  `json:"user_answer" gorm:"serializer:json"`
	CorrectAnswer []string  `json:"correct_answer" gorm:"serializer:json"`
	Analysis      string    `json:"analysis" gorm:"type:text"`
	IsCorrect     bool      `json:"is_correct"`
	CreatedAt     time.Time `json:"created_at"`
}

// AnswerLog 记录每一次被判定的作答（练习 + 考试），用于正确率统计。
type AnswerLog struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	QuestionID uint      `json:"question_id" gorm:"index"`
	Category   string    `json:"category" gorm:"size:64;index"`
	Difficulty string    `json:"difficulty" gorm:"size:16"`
	Mode       string    `json:"mode" gorm:"size:16"` // practice / exam
	IsCorrect  bool      `json:"is_correct"`
	CreatedAt  time.Time `json:"created_at"`
}

// WrongQuestion 自动收集的错题。同一道题只保留一条，累计错误次数。
type WrongQuestion struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	QuestionID   uint      `json:"question_id" gorm:"uniqueIndex"`
	WrongCount   int       `json:"wrong_count"`
	CorrectCount int       `json:"correct_count"`
	Mastered     bool      `json:"mastered" gorm:"index"`
	LastWrongAt  time.Time `json:"last_wrong_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

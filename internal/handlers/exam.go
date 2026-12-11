package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"exam-system/internal/database"
	"exam-system/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ExamHandler 处理模拟考试：组卷、计时、交卷与判分。
type ExamHandler struct {
	DB *gorm.DB
}

type createExamRequest struct {
	Count       int    `json:"count"`
	Type        string `json:"type"`
	Difficulty  string `json:"difficulty"`
	Category    string `json:"category"`
	DurationMin int    `json:"duration_min"`
}

// Create POST /api/v1/exams —— 自动组卷并生成考试会话。
func (h *ExamHandler) Create(c *gin.Context) {
	var req createExamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "请求格式错误")
		return
	}
	if req.Count <= 0 || req.Count > 100 {
		req.Count = 10
	}
	if req.DurationMin <= 0 || req.DurationMin > 300 {
		req.DurationMin = 30
	}
	if req.Type != "" && !models.IsValidType(req.Type) {
		fail(c, http.StatusBadRequest, "题型参数无效")
		return
	}
	if req.Difficulty != "" && !models.IsValidDifficulty(req.Difficulty) {
		fail(c, http.StatusBadRequest, "难度参数无效")
		return
	}

	questions, err := database.RandomQuestions(h.DB, req.Type, req.Difficulty, req.Category, req.Count)
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	if len(questions) < req.Count {
		fail(c, http.StatusBadRequest, "题库中符合条件的题目不足，请放宽筛选条件")
		return
	}

	ids := make([]uint, 0, len(questions))
	items := make([]models.PublicQuestion, 0, len(questions))
	for _, q := range questions {
		ids = append(ids, q.ID)
		items = append(items, q.ToPublic())
	}
	now := time.Now()
	session := models.ExamSession{
		QuestionIDs: ids, Answers: map[string][]string{}, TotalCount: len(ids),
		DurationSec: req.DurationMin * 60, StartedAt: now,
		Deadline: now.Add(time.Duration(req.DurationMin) * time.Minute),
		Status:   models.ExamOngoing,
	}
	if err := h.DB.Create(&session).Error; err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, gin.H{
		"session":       session,
		"questions":     items,
		"remaining_sec": session.DurationSec,
	})
}

// loadSession 读取会话；若已超时则立即自动交卷。
func (h *ExamHandler) loadSession(id string) (*models.ExamSession, error) {
	n, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return nil, err
	}
	var s models.ExamSession
	if err := h.DB.First(&s, uint(n)).Error; err != nil {
		return nil, err
	}
	if s.Status == models.ExamOngoing && !time.Now().Before(s.Deadline) {
		if _, err := database.GradeSession(h.DB, &s, models.ExamExpired); err != nil {
			return nil, err
		}
	}
	return &s, nil
}

// Detail GET /api/v1/exams/:id
func (h *ExamHandler) Detail(c *gin.Context) {
	s, err := h.loadSession(c.Param("id"))
	if err != nil {
		fail(c, http.StatusNotFound, "考试会话不存在")
		return
	}
	if s.Status != models.ExamOngoing {
		h.returnResult(c, s)
		return
	}

	questions, err := database.FindSessionsQuestions(h.DB, s.QuestionIDs)
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	items := make([]models.PublicQuestion, 0, len(questions))
	for _, q := range questions {
		items = append(items, q.ToPublic())
	}
	remaining := int(time.Until(s.Deadline).Seconds())
	if remaining < 0 {
		remaining = 0
	}
	answers := s.Answers
	if answers == nil {
		answers = map[string][]string{}
	}
	ok(c, gin.H{
		"session":       s,
		"questions":     items,
		"answers":       answers,
		"remaining_sec": remaining,
	})
}

type answerRequest struct {
	QuestionID uint     `json:"question_id" binding:"required"`
	Answer     []string `json:"answer"`
}

// SaveAnswer POST /api/v1/exams/:id/answer —— 自动保存作答草稿。
func (h *ExamHandler) SaveAnswer(c *gin.Context) {
	s, err := h.loadSession(c.Param("id"))
	if err != nil {
		fail(c, http.StatusNotFound, "考试会话不存在")
		return
	}
	if s.Status != models.ExamOngoing {
		fail(c, http.StatusConflict, "考试已结束，无法继续作答")
		return
	}
	var req answerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "请求格式错误")
		return
	}
	allowed := false
	for _, id := range s.QuestionIDs {
		if id == req.QuestionID {
			allowed = true
			break
		}
	}
	if !allowed {
		fail(c, http.StatusBadRequest, "该题目不属于本次考试")
		return
	}
	if s.Answers == nil {
		s.Answers = map[string][]string{}
	}
	s.Answers[strconv.FormatUint(uint64(req.QuestionID), 10)] = req.Answer
	// 使用结构体式 Updates，让 GORM 的 serializer:json 正确序列化 map。
	if err := h.DB.Model(&models.ExamSession{}).Where("id = ?", s.ID).
		Select("answers").Updates(&models.ExamSession{Answers: s.Answers}).Error; err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, gin.H{"saved": true})
}

// Submit POST /api/v1/exams/:id/submit
func (h *ExamHandler) Submit(c *gin.Context) {
	s, err := h.loadSession(c.Param("id"))
	if err != nil {
		fail(c, http.StatusNotFound, "考试会话不存在")
		return
	}
	if s.Status == models.ExamOngoing {
		if _, err := database.GradeSession(h.DB, s, models.ExamSubmitted); err != nil {
			fail(c, http.StatusInternalServerError, err.Error())
			return
		}
	}
	h.returnResult(c, s)
}

// Result GET /api/v1/exams/:id/result
func (h *ExamHandler) Result(c *gin.Context) {
	s, err := h.loadSession(c.Param("id"))
	if err != nil {
		fail(c, http.StatusNotFound, "考试会话不存在")
		return
	}
	h.returnResult(c, s)
}

func (h *ExamHandler) returnResult(c *gin.Context, s *models.ExamSession) {
	var record models.ExamRecord
	err := h.DB.Preload("Details", func(db *gorm.DB) *gorm.DB {
		return db.Order("exam_answers.id ASC")
	}).Where("session_id = ?", s.ID).First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		fail(c, http.StatusNotFound, "成绩记录尚未生成")
		return
	}
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, gin.H{"session": s, "record": record})
}

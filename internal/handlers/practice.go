package handlers

import (
	"net/http"
	"strconv"

	"exam-system/internal/database"
	"exam-system/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// PracticeHandler 提供练习模式：即时反馈、不记录成绩。
type PracticeHandler struct {
	DB *gorm.DB
}

type practiceQuery struct {
	Count      int    `form:"count"`
	Type       string `form:"type"`
	Difficulty string `form:"difficulty"`
	Category   string `form:"category"`
	WrongOnly  bool   `form:"wrong_only"`
}

// Questions GET /api/v1/practice/questions
func (h *PracticeHandler) Questions(c *gin.Context) {
	var req practiceQuery
	if err := c.ShouldBindQuery(&req); err != nil {
		fail(c, http.StatusBadRequest, "查询参数错误")
		return
	}
	if req.Count <= 0 || req.Count > 100 {
		req.Count = 10
	}

	q := h.DB.Model(&models.Question{})
	if req.WrongOnly {
		q = q.Joins("JOIN wrong_questions w ON w.question_id = questions.id").
			Where("w.mastered = 0")
	}
	if req.Type != "" {
		q = q.Where("questions.type = ?", req.Type)
	}
	if req.Difficulty != "" {
		q = q.Where("questions.difficulty = ?", req.Difficulty)
	}
	if req.Category != "" {
		q = q.Where("questions.category = ?", req.Category)
	}
	var questions []models.Question
	if err := q.Order("RANDOM()").Limit(req.Count).Find(&questions).Error; err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}

	items := make([]models.PublicQuestion, 0, len(questions))
	for _, q := range questions {
		items = append(items, q.ToPublic())
	}
	ok(c, gin.H{"items": items, "total": len(items)})
}

type checkRequest struct {
	QuestionID uint     `json:"question_id" binding:"required"`
	Answer     []string `json:"answer"`
}

// Check POST /api/v1/practice/check
func (h *PracticeHandler) Check(c *gin.Context) {
	var req checkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "请求格式错误")
		return
	}
	q, err := findQuestion(h.DB, strconv.FormatUint(uint64(req.QuestionID), 10))
	if err != nil {
		fail(c, http.StatusNotFound, "题目不存在")
		return
	}
	isCorrect, correct := models.CheckAnswer(q, req.Answer)

	err = h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&models.AnswerLog{
			QuestionID: q.ID, Category: q.Category, Difficulty: q.Difficulty,
			Mode: "practice", IsCorrect: isCorrect,
		}).Error; err != nil {
			return err
		}
		return database.UpdateWrongBook(tx, q.ID, isCorrect)
	})
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, gin.H{
		"correct":       isCorrect,
		"correct_answer": correct,
		"analysis":      q.Analysis,
		"type_label":    models.TypeLabel(q.Type),
	})
}

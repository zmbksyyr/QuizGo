package handlers

import (
	"net/http"
	"strconv"

	"exam-system/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// RecordHandler 处理成绩历史、错题本与统计。
type RecordHandler struct {
	DB *gorm.DB
}

// Records GET /api/v1/records
func (h *RecordHandler) Records(c *gin.Context) {
	p := parsePage(c)
	q := h.DB.Model(&models.ExamRecord{}).Omit("Details")
	var total int64
	if err := q.Count(&total).Error; err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	var items []models.ExamRecord
	if err := q.Order("submitted_at DESC").Offset((p.Page - 1) * p.PageSize).
		Limit(p.PageSize).Find(&items).Error; err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, gin.H{"items": items, "total": total, "page": p.Page, "page_size": p.PageSize})
}

// Detail GET /api/v1/records/:id
func (h *RecordHandler) Detail(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "无效的记录 ID")
		return
	}
	var record models.ExamRecord
	if err := h.DB.Preload("Details", func(db *gorm.DB) *gorm.DB {
		return db.Order("exam_answers.id ASC")
	}).First(&record, id).Error; err != nil {
		fail(c, http.StatusNotFound, "成绩记录不存在")
		return
	}
	ok(c, record)
}

// WrongList GET /api/v1/wrong
func (h *RecordHandler) WrongList(c *gin.Context) {
	p := parsePage(c)
	q := h.DB.Model(&models.WrongQuestion{})
	if v := c.Query("mastered"); v == "true" || v == "1" {
		q = q.Where("mastered = 1")
	} else if v == "false" || v == "0" {
		q = q.Where("mastered = 0")
	}
	if v := c.Query("category"); v != "" {
		q = q.Where("question_id IN (?)",
			h.DB.Model(&models.Question{}).Select("id").Where("category = ?", v))
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	var wrongs []models.WrongQuestion
	if err := q.Order("last_wrong_at DESC").Offset((p.Page - 1) * p.PageSize).
		Limit(p.PageSize).Find(&wrongs).Error; err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	items := make([]gin.H, 0, len(wrongs))
	if len(wrongs) > 0 {
		ids := make([]uint, 0, len(wrongs))
		for _, w := range wrongs {
			ids = append(ids, w.QuestionID)
		}
		var questions []models.Question
		if err := h.DB.Where("id IN ?", ids).Find(&questions).Error; err != nil {
			fail(c, http.StatusInternalServerError, err.Error())
			return
		}
		byID := make(map[uint]models.Question, len(questions))
		for _, question := range questions {
			byID[question.ID] = question
		}
		for _, w := range wrongs {
			question := byID[w.QuestionID]
			items = append(items, gin.H{
				"id": w.ID, "question_id": w.QuestionID, "wrong_count": w.WrongCount,
				"correct_count": w.CorrectCount, "mastered": w.Mastered,
				"last_wrong_at": w.LastWrongAt, "stem": question.Stem,
				"type": question.Type, "type_label": models.TypeLabel(question.Type),
				"options": question.Options, "answer": question.Answer,
				"analysis": question.Analysis, "category": question.Category,
				"difficulty": question.Difficulty,
			})
		}
	}
	ok(c, gin.H{"items": items, "total": total, "page": p.Page, "page_size": p.PageSize})
}

// WrongDelete DELETE /api/v1/wrong/:id
func (h *RecordHandler) WrongDelete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		fail(c, http.StatusBadRequest, "无效的错题 ID")
		return
	}
	if err := h.DB.Delete(&models.WrongQuestion{}, id).Error; err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, gin.H{"deleted": id})
}

type categoryStatRow struct {
	Category string `json:"category"`
	Total    int64  `json:"total"`
	Correct  int64  `json:"correct"`
	Accuracy float64 `json:"accuracy"`
}

// CategoryStats GET /api/v1/stats/category
func (h *RecordHandler) CategoryStats(c *gin.Context) {
	var rows []categoryStatRow
	err := h.DB.Model(&models.AnswerLog{}).
		Select("category, COUNT(*) as total, SUM(CASE WHEN is_correct = 1 THEN 1 ELSE 0 END) as correct, ROUND(100.0 * SUM(CASE WHEN is_correct = 1 THEN 1 ELSE 0 END) / COUNT(*), 1) as accuracy").
		Group("category").Order("total DESC").Scan(&rows).Error
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, gin.H{"items": rows})
}

// DifficultyStats GET /api/v1/stats/difficulty
func (h *RecordHandler) DifficultyStats(c *gin.Context) {
	var rows []categoryStatRow
	err := h.DB.Model(&models.AnswerLog{}).
		Select("difficulty as category, COUNT(*) as total, SUM(CASE WHEN is_correct = 1 THEN 1 ELSE 0 END) as correct, ROUND(100.0 * SUM(CASE WHEN is_correct = 1 THEN 1 ELSE 0 END) / COUNT(*), 1) as accuracy").
		Group("difficulty").Scan(&rows).Error
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, gin.H{"items": rows})
}

// Overview GET /api/v1/stats/overview
func (h *RecordHandler) Overview(c *gin.Context) {
	var questionCount, examCount, wrongCount, totalAnswers, correctAnswers int64
	var avgScore float64
	_ = h.DB.Model(&models.Question{}).Count(&questionCount).Error
	_ = h.DB.Model(&models.ExamRecord{}).Count(&examCount).Error
	_ = h.DB.Model(&models.WrongQuestion{}).Where("mastered = 0").Count(&wrongCount).Error
	_ = h.DB.Model(&models.AnswerLog{}).Count(&totalAnswers).Error
	_ = h.DB.Model(&models.AnswerLog{}).Where("is_correct = 1").Count(&correctAnswers).Error
	_ = h.DB.Model(&models.ExamRecord{}).Select("COALESCE(AVG(score), 0)").Scan(&avgScore).Error

	accuracy := float64(0)
	if totalAnswers > 0 {
		accuracy = float64(correctAnswers) / float64(totalAnswers) * 100
	}
	ok(c, gin.H{
		"question_count": questionCount,
		"exam_count":     examCount,
		"wrong_count":    wrongCount,
		"answer_count":   totalAnswers,
		"accuracy":       accuracy,
		"avg_score":      avgScore,
	})
}

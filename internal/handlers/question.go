package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"exam-system/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// QuestionHandler 处理题库 CRUD 与统计元数据。
type QuestionHandler struct {
	DB *gorm.DB
}

// List GET /api/v1/questions
func (h *QuestionHandler) List(c *gin.Context) {
	p := parsePage(c)
	q := h.DB.Model(&models.Question{})
	if v := c.Query("type"); v != "" {
		q = q.Where("type = ?", v)
	}
	if v := c.Query("difficulty"); v != "" {
		q = q.Where("difficulty = ?", v)
	}
	if v := c.Query("category"); v != "" {
		q = q.Where("category = ?", v)
	}
	if v := c.Query("keyword"); v != "" {
		q = q.Where("stem LIKE ? OR category LIKE ?", "%"+v+"%", "%"+v+"%")
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	var items []models.Question
	if err := q.Order("id DESC").Offset((p.Page - 1) * p.PageSize).Limit(p.PageSize).Find(&items).Error; err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	ok(c, gin.H{"items": items, "total": total, "page": p.Page, "page_size": p.PageSize})
}

// Meta GET /api/v1/questions/meta
func (h *QuestionHandler) Meta(c *gin.Context) {
	meta := gin.H{}
	var types, diffs, categories []struct {
		Value string `json:"value"`
		Count int64  `json:"count"`
	}
	if err := h.DB.Model(&models.Question{}).Select("type as value, count(*) as count").Group("type").Scan(&types).Error; err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	if err := h.DB.Model(&models.Question{}).Select("difficulty as value, count(*) as count").Group("difficulty").Scan(&diffs).Error; err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	if err := h.DB.Model(&models.Question{}).Select("category as value, count(*) as count").Group("category").Order("count desc").Scan(&categories).Error; err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	meta["types"] = types
	meta["difficulties"] = diffs
	meta["categories"] = categories
	ok(c, meta)
}

// Get GET /api/v1/questions/:id
func (h *QuestionHandler) Get(c *gin.Context) {
	q, err := findQuestion(h.DB, c.Param("id"))
	if err != nil {
		fail(c, http.StatusNotFound, "题目不存在")
		return
	}
	ok(c, q)
}

// Create POST /api/v1/questions
func (h *QuestionHandler) Create(c *gin.Context) {
	var q models.Question
	if err := c.ShouldBindJSON(&q); err != nil {
		fail(c, http.StatusBadRequest, "请求格式错误: "+err.Error())
		return
	}
	q.ID = 0
	if msg := validateQuestion(&q); msg != "" {
		fail(c, http.StatusBadRequest, msg)
		return
	}
	if err := h.DB.Create(&q).Error; err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	created(c, q)
}

// Update PUT /api/v1/questions/:id
func (h *QuestionHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		fail(c, http.StatusBadRequest, "无效的题目 ID")
		return
	}
	var q models.Question
	if err := c.ShouldBindJSON(&q); err != nil {
		fail(c, http.StatusBadRequest, "请求格式错误: "+err.Error())
		return
	}
	if msg := validateQuestion(&q); msg != "" {
		fail(c, http.StatusBadRequest, msg)
		return
	}
	q.ID = uint(id)
	// 用结构体式 Updates + Select：Options/Answer 是 serializer:json 字段，
	// map 更新会把 []string 原样拼进 SQL（row value misused）。
	res := h.DB.Model(&models.Question{}).Where("id = ?", id).
		Select("type", "stem", "options", "answer", "analysis", "difficulty", "category", "updated_at").
		Updates(&q)
	if res.Error != nil {
		fail(c, http.StatusInternalServerError, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		fail(c, http.StatusNotFound, "题目不存在")
		return
	}
	// 回读一次，保证返回的 created_at / updated_at 等字段是库内真实值。
	var saved models.Question
	if err := h.DB.First(&saved, uint(id)).Error; err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	created(c, saved)
}

// Delete DELETE /api/v1/questions/:id
func (h *QuestionHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		fail(c, http.StatusBadRequest, "无效的题目 ID")
		return
	}
	res := h.DB.Delete(&models.Question{}, id)
	if res.Error != nil {
		fail(c, http.StatusInternalServerError, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		fail(c, http.StatusNotFound, "题目不存在")
		return
	}
	ok(c, gin.H{"deleted": true})
}

func findQuestion(db *gorm.DB, id string) (models.Question, error) {
	var q models.Question
	n, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return q, err
	}
	err = db.First(&q, uint(n)).Error
	return q, err
}

// validateQuestion 校验手动录入/编辑的题目。
func validateQuestion(q *models.Question) string {
	if !models.IsValidType(q.Type) {
		return "题型无效"
	}
	q.Stem = strings.TrimSpace(q.Stem)
	if q.Stem == "" {
		return "题干不能为空"
	}
	if !models.IsValidDifficulty(q.Difficulty) {
		return "难度无效"
	}
	q.Category = strings.TrimSpace(q.Category)
	if q.Category == "" {
		return "分类不能为空"
	}
	clean := make([]string, 0, len(q.Options))
	for _, o := range q.Options {
		if s := strings.TrimSpace(o); s != "" {
			clean = append(clean, s)
		}
	}
	q.Options = clean
	q.Answer = models.NormalizeAnswer(q.Type, q.Answer)
	switch q.Type {
	case models.TypeSingle, models.TypeMultiple:
		if len(q.Options) < 2 {
			return "选择题至少需要两个选项"
		}
		if len(q.Answer) == 0 {
			return "请填写答案"
		}
		minAnswers := 1
		if q.Type == models.TypeMultiple {
			minAnswers = 2
		}
		if len(q.Answer) < minAnswers {
			return "答案数量不符合题型要求"
		}
		for _, a := range q.Answer {
			if len(a) != 1 || a[0] < 'A' || int(a[0]-'A') >= len(q.Options) {
				return fmt.Sprintf("答案 %s 不在选项范围内", a)
			}
		}
	case models.TypeJudge:
		if len(q.Answer) != 1 || (q.Answer[0] != "正确" && q.Answer[0] != "错误") {
			return "判断题答案必须是「正确」或「错误」"
		}
		q.Options = nil
	case models.TypeBlank:
		if len(q.Answer) == 0 {
			return "请填写填空题答案，多个空用 | 分隔"
		}
		q.Options = nil
	}
	return ""
}

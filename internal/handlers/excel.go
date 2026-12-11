package handlers

import (
	"fmt"
	"net/http"
	"net/url"
	"time"

	"exam-system/internal/excel"
	"exam-system/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ExcelHandler 处理模板下载、导入与导出。
type ExcelHandler struct {
	DB         *gorm.DB
	MaxUploadM int64
}

// Template GET /api/v1/excel/template
func (h *ExcelHandler) Template(c *gin.Context) {
	data, err := excel.BuildTemplate()
	if err != nil {
		fail(c, http.StatusInternalServerError, "生成模板失败: "+err.Error())
		return
	}
	sendXLSX(c, data, fmt.Sprintf("题库导入模板_%s.xlsx", time.Now().Format("20060102")))
}

// Import POST /api/v1/excel/import
func (h *ExcelHandler) Import(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.MaxUploadM<<20)
	file, err := c.FormFile("file")
	if err != nil {
		fail(c, http.StatusBadRequest, "请选择 Excel 文件")
		return
	}
	src, err := file.Open()
	if err != nil {
		fail(c, http.StatusBadRequest, "无法读取上传文件")
		return
	}
	defer src.Close()

	questions, rowErrors, err := excel.ParseImport(src)
	if err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	if len(rowErrors) > 0 {
		failWithErrors(c, http.StatusBadRequest, fmt.Sprintf("发现 %d 处数据错误，未导入任何数据", len(rowErrors)), rowErrors)
		return
	}
	if len(questions) == 0 {
		fail(c, http.StatusBadRequest, "没有可导入的题目")
		return
	}
	if err := h.DB.CreateInBatches(questions, 100).Error; err != nil {
		fail(c, http.StatusInternalServerError, "批量入库失败: "+err.Error())
		return
	}
	ok(c, gin.H{"imported": len(questions)})
}

// Export GET /api/v1/excel/export
func (h *ExcelHandler) Export(c *gin.Context) {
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
	// 一万题量级仍需一次生成 xlsx；上限放宽到 5 万，避免静默截断。
	var questions []models.Question
	if err := q.Order("id DESC").Limit(50000).Find(&questions).Error; err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	data, err := excel.ExportQuestions(questions)
	if err != nil {
		fail(c, http.StatusInternalServerError, "生成导出文件失败: "+err.Error())
		return
	}
	sendXLSX(c, data, fmt.Sprintf("题库导出_%s.xlsx", time.Now().Format("20060102")))
}

func sendXLSX(c *gin.Context, data []byte, name string) {
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename*=UTF-8''%s", url.PathEscape(name)))
	c.Header("Content-Length", fmt.Sprintf("%d", len(data)))
	c.Status(http.StatusOK)
	_, _ = c.Writer.Write(data)
}

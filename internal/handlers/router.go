package handlers

import (
	"io/fs"
	"net/http"
	"strings"

	"exam-system/internal/config"
	"exam-system/internal/web"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// NewRouter 注册全部 API 与嵌入式前端静态资源。
func NewRouter(db *gorm.DB, cfg config.Config) (*gin.Engine, error) {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(corsMiddleware())

	question := &QuestionHandler{DB: db}
	excelH := &ExcelHandler{DB: db, MaxUploadM: cfg.MaxUploadM}
	practice := &PracticeHandler{DB: db}
	exam := &ExamHandler{DB: db}
	record := &RecordHandler{DB: db}

	api := r.Group("/api/v1")
	{
		api.GET("/health", func(c *gin.Context) {
			ok(c, gin.H{"status": "ok", "version": "1.0.0"})
		})

		api.GET("/questions", question.List)
		api.GET("/questions/meta", question.Meta)
		api.GET("/questions/:id", question.Get)
		api.POST("/questions", question.Create)
		api.PUT("/questions/:id", question.Update)
		api.DELETE("/questions/:id", question.Delete)

		api.GET("/excel/template", excelH.Template)
		api.POST("/excel/import", excelH.Import)
		api.GET("/excel/export", excelH.Export)

		api.GET("/practice/questions", practice.Questions)
		api.POST("/practice/check", practice.Check)

		api.POST("/exams", exam.Create)
		api.GET("/exams/:id", exam.Detail)
		api.POST("/exams/:id/answer", exam.SaveAnswer)
		api.POST("/exams/:id/submit", exam.Submit)
		api.GET("/exams/:id/result", exam.Result)

		api.GET("/records", record.Records)
		api.GET("/records/:id", record.Detail)
		api.GET("/wrong", record.WrongList)
		api.DELETE("/wrong/:id", record.WrongDelete)
		api.GET("/stats/overview", record.Overview)
		api.GET("/stats/category", record.CategoryStats)
		api.GET("/stats/difficulty", record.DifficultyStats)
	}

	assets, err := web.FS()
	if err != nil {
		return nil, err
	}
	index, err := fs.ReadFile(assets, "index.html")
	if err != nil {
		return nil, err
	}
	fileServer := http.FileServer(http.FS(assets))
	r.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		if strings.HasPrefix(path, "/api/") {
			fail(c, http.StatusNotFound, "接口不存在")
			return
		}
		name := strings.TrimPrefix(path, "/")
		if name != "" {
			if f, err := assets.Open(name); err == nil {
				info, statErr := f.Stat()
				_ = f.Close()
				if statErr == nil && !info.IsDir() {
					c.Request.URL.Path = path
					fileServer.ServeHTTP(c.Writer, c.Request)
					return
				}
			}
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", index)
	})
	return r, nil
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type,Authorization")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

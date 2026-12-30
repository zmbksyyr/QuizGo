package handlers

import (
	"compress/gzip"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"sync"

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
	r.Use(gzipMiddleware())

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
					// 文件名带内容哈希的前端产物可以长期缓存；入口 HTML 必须每次校验。
					if strings.HasPrefix(path, "/assets/") {
						c.Header("Cache-Control", "public, max-age=31536000, immutable")
					} else {
						c.Header("Cache-Control", "no-cache")
					}
					c.Request.URL.Path = path
					fileServer.ServeHTTP(c.Writer, c.Request)
					return
				}
			}
		}
		c.Header("Cache-Control", "no-cache")
		c.Data(http.StatusOK, "text/html; charset=utf-8", index)
	})
	return r, nil
}

// gzipResponseWriter 边压缩边写出，避免整段响应在内存里再复制一遍。
// 是否压缩要等 handler 写好 Content-Type 才能判断（如 /excel/export 路径没有扩展名）。
type gzipResponseWriter struct {
	gin.ResponseWriter
	gz      *gzip.Writer
	decided bool
	use     bool
}

// begin 在首次写响应头/体之前决定本次是否压缩，且必须早于响应头下发。
func (g *gzipResponseWriter) begin() {
	if g.decided {
		return
	}
	g.decided = true
	ct := strings.ToLower(g.Header().Get("Content-Type"))
	if isBinaryContent(ct) {
		g.use = false
		g.Header().Del("Content-Encoding")
		return
	}
	g.use = true
	g.Header().Set("Content-Encoding", "gzip")
	// 压缩后长度必然改变：必须在响应头下发前清掉 handler 已写入的 Content-Length
	// （如 gin 的 c.Data 会先按未压缩长度设置它）。若只在 WriteHeader 里清，
	// c.Data 这类直接 Write 的路径不会经过本包装器的 WriteHeader，长度会残留，
	// 导致声明值与实际字节数不符；经 HTTP/2 中继时会被对端判定为协议错误。
	g.Header().Del("Content-Length")
}

func (g *gzipResponseWriter) WriteHeader(code int) {
	g.begin()
	g.ResponseWriter.WriteHeader(code)
}

func (g *gzipResponseWriter) Write(b []byte) (int, error) {
	g.begin()
	if !g.use {
		return g.ResponseWriter.Write(b)
	}
	// handler 可能在 WriteHeader 之后、Write 之前才设置 Content-Length
	// （如 gin 的 render.Data 先 Status 再按未压缩长度写入），这里再清一次。
	g.Header().Del("Content-Length")
	return g.gz.Write(b)
}

func (g *gzipResponseWriter) WriteString(s string) (int, error) {
	g.begin()
	if !g.use {
		return g.ResponseWriter.WriteString(s)
	}
	g.Header().Del("Content-Length")
	return g.gz.Write([]byte(s))
}

func (g *gzipResponseWriter) Flush() {
	if g.decided && !g.use {
		g.ResponseWriter.Flush()
		return
	}
	g.Header().Del("Content-Length")
	_ = g.gz.Flush()
	g.ResponseWriter.Flush()
}

var gzipPool = sync.Pool{New: func() any { return gzip.NewWriter(io.Discard) }}

// gzipMiddleware 对文本类响应做 gzip；已压缩格式和 HEAD 请求跳过。
func gzipMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodHead ||
			!strings.Contains(strings.ToLower(c.GetHeader("Accept-Encoding")), "gzip") ||
			skipCompress(c.Request.URL.Path) {
			c.Next()
			return
		}
		gz := gzipPool.Get().(*gzip.Writer)
		gz.Reset(c.Writer)
		c.Header("Vary", "Accept-Encoding")
		w := &gzipResponseWriter{ResponseWriter: c.Writer, gz: gz}
		c.Writer = w
		c.Next()
		if w.use {
			_ = gz.Close() // 写出 gzip 尾部，此时仍指向原始响应流
		}
		gz.Reset(io.Discard)
		gzipPool.Put(gz)
	}
}

// skipCompress 处理带扩展名的静态资源，避免二压。
func skipCompress(p string) bool {
	switch strings.ToLower(path.Ext(p)) {
	case ".xlsx", ".xls", ".zip", ".png", ".jpg", ".jpeg", ".gif", ".ico", ".woff2":
		return true
	}
	return false
}

// isBinaryContent 判断响应是否已是压缩/二进制格式，不能再用 gzip 包裹。
func isBinaryContent(ct string) bool {
	switch {
	case strings.Contains(ct, "spreadsheet"),
		strings.Contains(ct, "zip"),
		strings.Contains(ct, "octet-stream"),
		strings.HasPrefix(ct, "image/"),
		strings.HasPrefix(ct, "audio/"),
		strings.HasPrefix(ct, "video/"):
		return true
	}
	return false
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

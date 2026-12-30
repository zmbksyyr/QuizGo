package handlers

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"
)

// c.Data 会先写入未压缩内容的 Content-Length，再写入响应体；
// gzip 中间件必须在压缩前清掉这个长度，否则声明长度与实际字节数不一致，
// 经 HTTP/2 中继（如飞牛 FN Connect）时浏览器会报 ERR_HTTP2_PROTOCOL_ERROR。
func TestGzipMiddlewareDropsStaleContentLength(t *testing.T) {
	gin.SetMode(gin.TestMode)
	body := []byte("<html><body>" + string(make([]byte, 512)) + "</body></html>")

	r := gin.New()
	r.Use(gzipMiddleware())
	r.GET("/", func(c *gin.Context) {
		c.Header("Cache-Control", "no-cache")
		c.Data(http.StatusOK, "text/html; charset=utf-8", body)
	})

	srv := httptest.NewServer(r)
	defer srv.Close()

	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	// 关闭自动解压，直接检查线缆上的字节。
	client := &http.Client{Transport: &http.Transport{DisableCompression: true}}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("读取响应失败: %v", err)
	}
	if ce := resp.Header.Get("Content-Encoding"); ce != "gzip" {
		t.Fatalf("期望 Content-Encoding=gzip，实际 %q", ce)
	}
	if cl := resp.Header.Get("Content-Length"); cl != "" {
		if n, err := strconv.Atoi(cl); err != nil || n != len(raw) {
			t.Fatalf("Content-Length 与实际响应体不符: 声明 %q，实际 %d 字节", cl, len(raw))
		}
	}

	zr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("响应体不是合法 gzip: %v", err)
	}
	defer zr.Close()
	plain, err := io.ReadAll(zr)
	if err != nil {
		t.Fatalf("解压失败: %v", err)
	}
	if string(plain) != string(body) {
		t.Fatalf("解压后内容不一致: got %d bytes, want %d bytes", len(plain), len(body))
	}
}

// Package handlers 提供 HTTP API 处理函数与路由注册。
package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// APIResponse 是前后端统一的响应结构。
type APIResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func ok(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, APIResponse{Code: 0, Message: "ok", Data: data})
}

func created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, APIResponse{Code: 0, Message: "保存成功", Data: data})
}

func fail(c *gin.Context, status int, message string) {
	c.JSON(status, APIResponse{Code: status, Message: message})
}

func failWithErrors(c *gin.Context, status int, message string, errors interface{}) {
	c.JSON(status, struct {
		Code    int         `json:"code"`
		Message string      `json:"message"`
		Errors  interface{} `json:"errors"`
	}{Code: status, Message: message, Errors: errors})
}

type pageParams struct {
	Page     int
	PageSize int
}

func parsePage(c *gin.Context) pageParams {
	page, _ := strconv.Atoi(c.Query("page"))
	size, _ := strconv.Atoi(c.Query("page_size"))
	if page <= 0 {
		page = 1
	}
	if size <= 0 || size > 500 {
		size = 20
	}
	return pageParams{Page: page, PageSize: size}
}

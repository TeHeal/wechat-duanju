// Package httpx 提供 Gin 中间件、统一响应结构，以及业务错误到 HTTP 状态码的映射。
package httpx

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response 统一响应结构：code=0 表示成功；出错时 code 默认等于 HTTP 状态码，
// 需要前端区分的业务情况（如余额不足）再定义专门的业务码。
type Response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// OK 成功响应。
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Response{Code: 0, Message: "ok", Data: data})
}

// Fail 失败响应，code 用 HTTP 状态码。
func Fail(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, Response{Code: status, Message: message})
}

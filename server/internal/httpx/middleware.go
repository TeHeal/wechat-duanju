package httpx

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// RequestIDHeader 请求 ID 的请求头和响应头。
const RequestIDHeader = "X-Request-ID"

type ctxKey struct{}

// 客户端传来的请求 ID 只接受这种格式，防止往日志里注入奇怪内容。
var validRequestID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// RequestIDFrom 从 context 取请求 ID，用于业务日志串联。
func RequestIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(ctxKey{}).(string)
	return id
}

// RequestID 为每个请求分配 ID：客户端传了合法的就沿用，否则生成新的。
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(RequestIDHeader)
		if !validRequestID.MatchString(id) {
			id = uuid.NewString()
		}
		c.Header(RequestIDHeader, id)
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), ctxKey{}, id))
		c.Next()
	}
}

// AccessLog 每个请求记一条日志：5xx 记 error，4xx 记 warn（499 和未匹配路由的扫描请求记 info），其余记 info。
// 成功的健康检查（容器每 30 秒一次）不记，免得淹没真实请求。
func AccessLog(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		status := c.Writer.Status()
		path := c.FullPath() // 用路由模板，避免把 ID 等变量打散成无数条
		unmatched := path == ""
		if unmatched {
			path = "(未匹配) " + c.Request.URL.Path
		} else if strings.HasSuffix(path, "/healthz") && status < http.StatusBadRequest {
			return
		}
		fields := []zap.Field{
			zap.String("request_id", RequestIDFrom(c.Request.Context())),
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.Int("status", status),
			zap.Duration("latency", time.Since(start)),
			zap.String("ip", c.ClientIP()),
		}
		if len(c.Errors) > 0 {
			fields = append(fields, zap.String("error", c.Errors.String()))
		}
		switch {
		case status >= http.StatusInternalServerError:
			log.Error("http", fields...)
		case status == StatusClientClosedRequest, unmatched && status == http.StatusNotFound:
			log.Info("http", fields...)
		case status >= http.StatusBadRequest:
			log.Warn("http", fields...)
		default:
			log.Info("http", fields...)
		}
	}
}

// Recovery 捕获 panic，记录日志并返回统一的 500 响应。
func Recovery(log *zap.Logger) gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, rec any) {
		log.Error("panic",
			zap.String("request_id", RequestIDFrom(c.Request.Context())),
			zap.Any("panic", rec),
			zap.Stack("stack"))
		Fail(c, http.StatusInternalServerError, "服务器内部错误")
	})
}

// NotFound 未匹配到路由时返回统一的 404 响应。
func NotFound(c *gin.Context) {
	Fail(c, http.StatusNotFound, "接口不存在")
}

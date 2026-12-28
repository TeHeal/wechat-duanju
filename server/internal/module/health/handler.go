// Package health 提供存活检查和客户端异常上报（只写日志）。依赖（Dgraph、Redis）的就绪检查等接入后再加。
package health

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"duanju/server/internal/buildinfo"
	"duanju/server/internal/gen/openapi"
)

// Handler 健康检查与客户端异常上报接口。
type Handler struct{ log *zap.Logger }

// New 创建接口；log 为 nil 时不记录客户端异常。
func New(log *zap.Logger) *Handler {
	if log == nil {
		log = zap.NewNop()
	}
	return &Handler{log: log}
}

// GetHealth 处理 GET /healthz：只证明进程存活，不探测下游依赖。
func (h *Handler) GetHealth(c *gin.Context) {
	c.JSON(http.StatusOK, openapi.HealthResponse{
		Code:    0,
		Message: "ok",
		Data:    openapi.Health{Status: "ok", Version: buildinfo.Version()},
	})
}

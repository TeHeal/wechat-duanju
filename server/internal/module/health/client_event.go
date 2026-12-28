package health

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"duanju/server/internal/gen/openapi"
	"duanju/server/internal/httpx"
)

// ReportClientEvent 处理 POST /client/events：把客户端异常（例如播放器报错）写进服务端日志，便于线上排障。
// 不落库；长度由契约限制，这里再截断一次防止超长日志。
func (h *Handler) ReportClientEvent(c *gin.Context) {
	var req openapi.ClientEventRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Where == "" || req.Event == "" {
		httpx.HandleError(c, fmt.Errorf("%w: 参数不对", httpx.ErrBadRequest))
		return
	}
	detail := ""
	if req.Detail != nil {
		detail = truncate(*req.Detail, 2000)
	}
	h.log.Warn("客户端异常",
		zap.String("user_id", httpx.UserID(c)),
		zap.String("where", truncate(req.Where, 64)),
		zap.String("event", truncate(req.Event, 64)),
		zap.String("detail", detail),
	)
	httpx.OK(c, nil)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

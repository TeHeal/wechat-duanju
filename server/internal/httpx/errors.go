package httpx

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// 通用错误哨兵。业务层用 fmt.Errorf("%w: 给用户看的原因", httpx.ErrXxx) 包装，
// HandleError 会去掉哨兵前缀，只把原因返回给前端。
var (
	ErrBadRequest         = errors.New("ERR_BAD_REQUEST")
	ErrUnauthorized       = errors.New("ERR_UNAUTHORIZED")
	ErrPaymentRequired    = errors.New("ERR_PAYMENT_REQUIRED")
	ErrForbidden          = errors.New("ERR_FORBIDDEN")
	ErrNotFound           = errors.New("ERR_NOT_FOUND")
	ErrConflict           = errors.New("ERR_CONFLICT")
	ErrTooManyRequests    = errors.New("ERR_TOO_MANY_REQUESTS")
	ErrServiceUnavailable = errors.New("ERR_SERVICE_UNAVAILABLE")
)

// StatusClientClosedRequest 客户端先断开（与 nginx 的 499 同义），不算服务端故障。
const StatusClientClosedRequest = 499

type mapping struct {
	sentinel error
	status   int
	fallback string
}

var mappings = []mapping{
	{ErrBadRequest, http.StatusBadRequest, "请求参数错误"},
	{ErrUnauthorized, http.StatusUnauthorized, "请先登录"},
	{ErrPaymentRequired, http.StatusPaymentRequired, "泡泡余额不足，请先充值"},
	{ErrForbidden, http.StatusForbidden, "没有权限"},
	{ErrNotFound, http.StatusNotFound, "内容不存在"},
	{ErrConflict, http.StatusConflict, "当前状态不允许该操作，请稍后重试"},
	{ErrTooManyRequests, http.StatusTooManyRequests, "操作太频繁，请稍后再试"},
	{ErrServiceUnavailable, http.StatusServiceUnavailable, "服务暂时不可用，请稍后重试"},
}

// HandleError 把错误转换成统一响应。未识别的错误一律返回 500 和通用文案，
// 内部错误信息只进日志（通过 c.Error），不返回给客户端。
func HandleError(c *gin.Context, err error) {
	if errors.Is(err, context.Canceled) {
		_ = c.Error(err)
		Fail(c, StatusClientClosedRequest, "请求已取消")
		return
	}
	for _, m := range mappings {
		if errors.Is(err, m.sentinel) {
			Fail(c, m.status, reasonOf(err, m.sentinel, m.fallback))
			return
		}
	}
	_ = c.Error(err)
	Fail(c, http.StatusInternalServerError, "服务器内部错误")
}

// reasonOf 去掉错误信息里的哨兵（如 "ERR_NOT_FOUND: "），只留给人看的原因；没有原因时用兜底文案。
func reasonOf(err, sentinel error, fallback string) string {
	msg := strings.ReplaceAll(err.Error(), sentinel.Error()+": ", "")
	msg = strings.TrimSuffix(msg, ": "+sentinel.Error())
	if msg == "" || msg == sentinel.Error() {
		return fallback
	}
	return msg
}

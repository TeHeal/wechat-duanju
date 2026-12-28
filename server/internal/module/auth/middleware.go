package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"duanju/server/internal/httpx"
)

// Middleware 校验令牌。public 里登记的接口（"GET /api/v1/healthz" 这种 方法+路由模板）不需要登录；
// 其他接口一律要求有效令牌（默认拒绝）。未匹配到路由的请求放行，交给 404 处理。
func Middleware(signer *Signer, public map[string]bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		route := c.FullPath()
		if route == "" || public[c.Request.Method+" "+route] {
			c.Next()
			return
		}
		h := c.GetHeader("Authorization")
		token, ok := strings.CutPrefix(h, "Bearer ")
		if !ok || token == "" {
			httpx.Fail(c, http.StatusUnauthorized, "请先登录")
			return
		}
		uid, err := signer.Verify(token)
		if err != nil {
			httpx.Fail(c, http.StatusUnauthorized, "登录已过期，请重新登录")
			return
		}
		httpx.SetUserID(c, uid)
		c.Next()
	}
}

package app

import (
	"fmt"
	"regexp"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"duanju/server/internal/gen/openapi"
	"duanju/server/internal/httpx"
	"duanju/server/internal/module/auth"
	"duanju/server/internal/module/drama"
	"duanju/server/internal/module/follow"
	"duanju/server/internal/module/health"
	"duanju/server/internal/module/member"
	"duanju/server/internal/module/unlock"
	"duanju/server/internal/module/user"
	"duanju/server/internal/module/wallet"
)

// APIPrefix 所有接口的路径前缀，与 api/openapi.yaml 的 servers 保持一致。
const APIPrefix = "/api/v1"

// 各模块的 Handler 同名，用别名区分嵌入字段。
type (
	healthAPI = health.Handler
	authAPI   = auth.Handler
	userAPI   = user.Handler
	dramaAPI  = drama.Handler
	unlockAPI = unlock.Handler
	walletAPI = wallet.Handler
	followAPI = follow.Handler
	memberAPI = member.Handler
)

// api 把各模块的 Handler 组合成生成代码要求的 ServerInterface。新增模块时在这里嵌入它的 Handler。
type api struct {
	*healthAPI
	*authAPI
	*userAPI
	*dramaAPI
	*unlockAPI
	*walletAPI
	*followAPI
	*memberAPI
}

var _ openapi.ServerInterface = (*api)(nil)

// NewRouter 创建路由：中间件、静态文件、按契约注册接口。
func NewRouter(log *zap.Logger, d Deps) (*gin.Engine, error) {
	public, err := PublicRoutes()
	if err != nil {
		return nil, err
	}
	r := gin.New()
	// 默认信任所有代理会让客户端伪造 X-Forwarded-For；只信任配置的反向代理（支付接口要用真实 IP）
	if err := r.SetTrustedProxies(d.TrustedProxies); err != nil {
		return nil, fmt.Errorf("app.trusted_proxies 无效: %w", err)
	}
	r.MaxMultipartMemory = 4 << 20
	r.Use(httpx.Recovery(log), httpx.RequestID(), httpx.AccessLog(log))
	r.NoRoute(httpx.NotFound)
	if d.FilesDir != "" {
		r.Static("/files", d.FilesDir)
	}
	g := r.Group(APIPrefix, auth.Middleware(d.Signer, public))
	openapi.RegisterHandlers(g, &api{healthAPI: d.Health, authAPI: d.Auth, userAPI: d.User, dramaAPI: d.Drama, unlockAPI: d.Unlock, walletAPI: d.Wallet, followAPI: d.Follow, memberAPI: d.Member})
	return r, nil
}

var pathParam = regexp.MustCompile(`\{(\w+)\}`)

// PublicRoutes 从内嵌契约读出不需要登录的接口（security: []），返回 "方法 路由模板" 集合。
func PublicRoutes() (map[string]bool, error) {
	spec, err := openapi.GetSwagger()
	if err != nil {
		return nil, fmt.Errorf("读取内嵌契约: %w", err)
	}
	out := map[string]bool{}
	for path, item := range spec.Paths.Map() {
		for method, op := range item.Operations() {
			if op.Security != nil && len(*op.Security) == 0 {
				out[method+" "+APIPrefix+pathParam.ReplaceAllString(path, ":$1")] = true
			}
		}
	}
	return out, nil
}

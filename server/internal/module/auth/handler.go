package auth

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"duanju/server/internal/gen/openapi"
	"duanju/server/internal/httpx"
	"duanju/server/internal/module/user"
)

// Handler 登录接口。
type Handler struct{ svc *Service }

// NewHandler 创建登录接口。
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// Login POST /auth/login
func (h *Handler) Login(c *gin.Context) {
	var req openapi.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.HandleError(c, fmt.Errorf("%w: 请求格式不对", httpx.ErrBadRequest))
		return
	}
	r, err := h.svc.Login(c.Request.Context(), req.Code)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, openapi.Login{Token: r.Token, ExpiresIn: r.ExpiresIn, User: user.ToAPI(r.User)})
}

package member

import (
	"github.com/gin-gonic/gin"

	"duanju/server/internal/gen/openapi"
	"duanju/server/internal/httpx"
)

// Handler 会员接口。
type Handler struct {
	svc *Service
}

// NewHandler 创建处理器。
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func toAPI(m Membership, s *Service) openapi.Membership {
	out := openapi.Membership{Active: m.Active(s.now())}
	if !m.ExpireAt.IsZero() {
		out.ExpireAt = int(m.ExpireAt.Unix())
	}
	return out
}

// GetMembership GET /member
func (h *Handler) GetMembership(c *gin.Context) {
	m, err := h.svc.Status(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, toAPI(m, h.svc))
}

// ListMemberPlans GET /member/plans
func (h *Handler) ListMemberPlans(c *gin.Context) {
	items := make([]openapi.MemberPlan, len(Plans))
	for i, p := range Plans {
		items[i] = openapi.MemberPlan{Id: p.ID, Name: p.Name, Days: p.Days, PriceFen: int(p.PriceFen), Tag: p.Tag}
	}
	httpx.OK(c, openapi.MemberPlans{Items: items})
}

// CreateMemberOrder POST /member/orders
func (h *Handler) CreateMemberOrder(c *gin.Context) {
	var req openapi.CreateMemberOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.HandleError(c, httpx.ErrBadRequest)
		return
	}
	no, p, err := h.svc.CreateOrder(c.Request.Context(), httpx.UserID(c), c.ClientIP(), req.PlanId)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, openapi.Recharge{OutTradeNo: no, Mode: p.Mode, SignData: p.SignData, PaySig: p.PaySig, Signature: p.Signature, DevPay: p.DevPay})
}

// ConfirmMemberOrder POST /member/orders/{outTradeNo}/confirm
func (h *Handler) ConfirmMemberOrder(c *gin.Context, outTradeNo string) {
	m, err := h.svc.Confirm(c.Request.Context(), httpx.UserID(c), c.ClientIP(), outTradeNo)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, toAPI(m, h.svc))
}

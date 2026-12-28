package wallet

import (
	"github.com/gin-gonic/gin"

	"duanju/server/internal/gen/openapi"
	"duanju/server/internal/httpx"
)

// Handler 钱包接口。
type Handler struct{ svc *Service }

// NewHandler 创建处理器。
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func toAPI(b Balance) openapi.Wallet {
	return openapi.Wallet{Balance: int(b.Balance), PresentBalance: int(b.PresentBalance)}
}

// GetWallet GET /wallet
func (h *Handler) GetWallet(c *gin.Context) {
	b, err := h.svc.Balance(c.Request.Context(), httpx.UserID(c), c.ClientIP())
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, toAPI(b))
}

// ListRechargePacks GET /wallet/packs
func (h *Handler) ListRechargePacks(c *gin.Context) {
	packs := h.svc.Packs()
	items := make([]openapi.RechargePack, len(packs))
	for i, p := range packs {
		items[i] = openapi.RechargePack{Id: p.ID, PriceFen: int(p.PriceFen), Coins: int(p.Coins), Tag: p.Tag}
	}
	httpx.OK(c, openapi.RechargePacks{Items: items})
}

// CreateRecharge POST /wallet/recharge
func (h *Handler) CreateRecharge(c *gin.Context) {
	var req openapi.CreateRechargeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.HandleError(c, httpx.ErrBadRequest)
		return
	}
	no, p, err := h.svc.CreateRecharge(c.Request.Context(), httpx.UserID(c), c.ClientIP(), req.PackId)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, openapi.Recharge{OutTradeNo: no, Mode: p.Mode, SignData: p.SignData, PaySig: p.PaySig, Signature: p.Signature, DevPay: p.DevPay})
}

// DevPayRecharge POST /wallet/recharge/{outTradeNo}/dev-pay
func (h *Handler) DevPayRecharge(c *gin.Context, outTradeNo string) {
	b, err := h.svc.DevPay(c.Request.Context(), httpx.UserID(c), c.ClientIP(), outTradeNo)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	httpx.OK(c, toAPI(b))
}

// ListWalletTxns GET /wallet/txns
func (h *Handler) ListWalletTxns(c *gin.Context, params openapi.ListWalletTxnsParams) {
	cursor, limit := "", 0
	if params.Cursor != nil {
		cursor = *params.Cursor
	}
	if params.Limit != nil {
		limit = *params.Limit
	}
	list, next, err := h.svc.Txns(c.Request.Context(), httpx.UserID(c), cursor, limit)
	if err != nil {
		httpx.HandleError(c, err)
		return
	}
	items := make([]openapi.WalletTxn, len(list))
	for i, t := range list {
		items[i] = openapi.WalletTxn{Id: t.ID, Kind: openapi.WalletTxnKind(t.Kind), Coins: int(t.Coins), Title: t.Title, CreatedAt: int(t.CreatedAt.Unix())}
	}
	httpx.OK(c, openapi.WalletTxnPage{Items: items, NextCursor: next})
}

// Package member 会员：套餐、下单（道具直购）、确认支付后开通、有效期。规格见 docs/specs/0007-membership.md。
package member

import (
	"context"
	"errors"
	"time"
)

// Plan 会员套餐。ID 同时是公众平台的道具 productId。
type Plan struct {
	ID       string
	Name     string
	Days     int
	PriceFen int64
	Tag      string
}

// Plans 套餐（价格必须与公众平台道具价格一致）。
var Plans = []Plan{
	{ID: "vip_7d", Name: "周卡", Days: 7, PriceFen: 190},
	{ID: "vip_30d", Name: "月卡", Days: 30, PriceFen: 390, Tag: "热门"},
	{ID: "vip_90d", Name: "季卡", Days: 90, PriceFen: 990},
	{ID: "vip_365d", Name: "年卡", Days: 365, PriceFen: 2900, Tag: "超值"},
}

// 订单状态。
const (
	StatusPending = "pending"
	StatusDone    = "done"
)

// Order 会员订单。ID 是 outTradeNo。
type Order struct {
	ID        string
	UserID    string
	PlanID    string
	Days      int
	PriceFen  int64
	Status    string
	CreatedAt time.Time
}

// Membership 会员状态。ExpireAt 为零值表示从未开通。
type Membership struct {
	ExpireAt time.Time
}

// Active 在 now 时是否有效。
func (m Membership) Active(now time.Time) bool { return m.ExpireAt.After(now) }

// Account 调用支付接口需要的用户身份。
type Account struct {
	UserID     string
	OpenID     string
	SessionKey string
	IP         string
}

// PayParams 前端调起支付需要的参数。DevPay 为 true 时是开发桩：不调微信支付，直接 confirm。
type PayParams struct {
	Mode, SignData, PaySig, Signature string
	DevPay                            bool
}

// Cashier 现金支付（微信虚拟支付道具直购或开发桩）。
type Cashier interface {
	Order(a Account, outTradeNo string, p Plan) (PayParams, error)
	// Paid 查这一单：是否已付款、微信侧是否已标记发货。
	Paid(ctx context.Context, a Account, outTradeNo string) (paid, delivered bool, err error)
	// MarkDelivered 告诉微信这一单已发货（先在我们这边开通，再调它）。
	MarkDelivered(ctx context.Context, outTradeNo string) error
}

// 错误。
var (
	ErrOrderNotFound = errors.New("member: 订单不存在")
)

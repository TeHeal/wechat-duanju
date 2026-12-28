// Package wallet 泡泡钱包：余额（微信托管）、充值、扣币、流水。规格见 docs/specs/0005-wallet-and-recharge.md。
package wallet

import (
	"context"
	"errors"
	"time"
)

// 流水类型。
const (
	KindRecharge = "recharge"
	KindUnlock   = "unlock"
	KindGift     = "gift"
)

// 流水状态：充值下单时是 pending，到账后 done；扣币、赠送直接 done。
const (
	StatusPending = "pending"
	StatusDone    = "done"
)

// Txn 一条流水。ID 是业务单号（充值 outTradeNo / 扣币 order_id），同一单号只记一次。
type Txn struct {
	ID        string
	UserID    string
	Kind      string
	Coins     int64 // 收入为正、支出为负
	Title     string
	Status    string
	CreatedAt time.Time
}

// Pack 充值档位。
type Pack struct {
	ID       string
	PriceFen int64
	Coins    int64
	Tag      string
}

// Balance 余额（微信侧代币账户）。
type Balance struct {
	Balance        int64
	PresentBalance int64
}

// Account 调用代币接口需要的用户身份。
type Account struct {
	UserID     string
	OpenID     string
	SessionKey string
	IP         string
}

// RechargeParams 前端调起支付需要的参数。DevPay 为 true 时是开发桩：不调微信支付，调 dev-pay 直接到账。
type RechargeParams struct {
	Mode, SignData, PaySig, Signature string
	DevPay                            bool
}

// Coins 代币账户（微信虚拟支付或开发桩）。
type Coins interface {
	Balance(ctx context.Context, a Account) (Balance, error)
	// Pay 扣币；orderID 为幂等键，重复调用按成功处理。余额不足返回 ErrNotEnough。
	// Pay 扣代币，返回扣后总余额；拿不到（例如重复单号）时为 -1。
	Pay(ctx context.Context, a Account, orderID string, amount int64, productID, remark string) (int64, error)
	Recharge(a Account, outTradeNo string, coins int64) (RechargeParams, error)
	// DevCredit 开发桩直接到账；真实支付返回 ErrDevOnly。
	DevCredit(ctx context.Context, a Account, coins int64) error
}

// 代币账户错误。
var (
	ErrNotEnough      = errors.New("wallet: 余额不足")
	ErrSessionExpired = errors.New("wallet: 登录态过期")
	ErrDevOnly        = errors.New("wallet: 只有开发桩支持")
	ErrTxnNotFound    = errors.New("wallet: 流水不存在")
)

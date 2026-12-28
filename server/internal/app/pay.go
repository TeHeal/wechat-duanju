package app

import (
	"context"
	"errors"

	"duanju/server/internal/module/member"
	"duanju/server/internal/module/wallet"
	"duanju/server/internal/platform/wechat"
)

// xpayCoins 把微信虚拟支付（代币模式）适配成 wallet.Coins。
type xpayCoins struct{ x *wechat.XPay }

func coinErr(err error) error {
	switch {
	case errors.Is(err, wechat.ErrCoinsNotEnough):
		return wallet.ErrNotEnough
	case errors.Is(err, wechat.ErrSessionExpired):
		return wallet.ErrSessionExpired
	}
	return err
}

func (c xpayCoins) Balance(ctx context.Context, a wallet.Account) (wallet.Balance, error) {
	b, err := c.x.Balance(ctx, a.OpenID, a.IP, a.SessionKey)
	return wallet.Balance{Balance: b.Balance, PresentBalance: b.PresentBalance}, coinErr(err)
}

func (c xpayCoins) Pay(ctx context.Context, a wallet.Account, orderID string, amount int64, productID, remark string) (int64, error) {
	bal, err := c.x.Pay(ctx, wechat.CoinPay{OpenID: a.OpenID, UserIP: a.IP, OrderID: orderID, ProductID: productID, Remark: remark, Amount: amount}, a.SessionKey)
	return bal, coinErr(err)
}

func (c xpayCoins) Recharge(a wallet.Account, outTradeNo string, coins int64) (wallet.RechargeParams, error) {
	p, err := c.x.Recharge(a.SessionKey, outTradeNo, coins, a.UserID)
	return wallet.RechargeParams{Mode: p.Mode, SignData: p.SignData, PaySig: p.PaySig, Signature: p.Signature}, err
}

func (xpayCoins) DevCredit(context.Context, wallet.Account, int64) error { return wallet.ErrDevOnly }

// xpayCashier 把微信虚拟支付道具直购适配成 member.Cashier。
type xpayCashier struct{ x *wechat.XPay }

func (c xpayCashier) Order(a member.Account, outTradeNo string, p member.Plan) (member.PayParams, error) {
	r, err := c.x.Goods(a.SessionKey, outTradeNo, p.ID, p.PriceFen, a.UserID)
	return member.PayParams{Mode: r.Mode, SignData: r.SignData, PaySig: r.PaySig, Signature: r.Signature}, err
}

func (c xpayCashier) Paid(ctx context.Context, a member.Account, outTradeNo string) (bool, bool, error) {
	o, err := c.x.QueryOrder(ctx, a.OpenID, outTradeNo)
	if err != nil {
		return false, false, err
	}
	switch o.Status {
	case wechat.OrderPaid:
		return true, false, nil
	case wechat.OrderProviding, wechat.OrderProvided:
		return true, true, nil
	}
	return false, false, nil
}

func (c xpayCashier) MarkDelivered(ctx context.Context, outTradeNo string) error {
	return c.x.ProvideGoods(ctx, outTradeNo)
}

package member

import "context"

// DevCashier 开发桩：不调微信支付，所有订单都视为已付款（debug 且没有配置支付密钥时使用，发布模式禁止）。
type DevCashier struct{}

func (DevCashier) Order(Account, string, Plan) (PayParams, error) {
	return PayParams{Mode: "short_series_goods", DevPay: true}, nil
}

func (DevCashier) Paid(context.Context, Account, string) (bool, bool, error) { return true, true, nil }

func (DevCashier) MarkDelivered(context.Context, string) error { return nil }

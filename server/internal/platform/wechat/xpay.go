package wechat

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
)

// 虚拟支付（代币模式）。文档与签名规则见 docs/wechat/virtual-payment.md。

// 虚拟支付的业务错误。
var (
	ErrCoinsNotEnough = errors.New("wechat: 代币余额不足")
	ErrSessionExpired = errors.New("wechat: session_key 不存在或已过期")
)

// xpay 错误码。
const (
	xpayDuplicate      = 268490004 // 重复操作：之前那次已经成功
	xpayNotEnough      = 268490006
	xpaySessionExpired = 268490009
)

// PaySig 支付签名：hex(HMAC_SHA256(AppKey, uri + "&" + body))。客户端调用时 uri 为 requestVirtualPayment。
func PaySig(appKey, uri string, body []byte) string {
	m := hmac.New(sha256.New, []byte(appKey))
	m.Write([]byte(uri + "&"))
	m.Write(body)
	return hex.EncodeToString(m.Sum(nil))
}

// UserSig 用户态签名：hex(HMAC_SHA256(session_key 字符串本身, body))。
func UserSig(sessionKey string, body []byte) string {
	m := hmac.New(sha256.New, []byte(sessionKey))
	m.Write(body)
	return hex.EncodeToString(m.Sum(nil))
}

// XPay 虚拟支付客户端。Env：0 现网，1 沙箱；AppKey 必须与 Env 对应。
type XPay struct {
	C       *Client
	AppKey  string
	Env     int
	OfferID string
}

// CoinBalance 用户的代币余额。
type CoinBalance struct {
	Balance        int64 `json:"balance"`
	PresentBalance int64 `json:"present_balance"`
}

// RechargeParams wx.requestVirtualPayment 需要的参数（mode 为代币充值）。
type RechargeParams struct {
	Mode      string
	SignData  string
	PaySig    string
	Signature string
}

// Recharge 生成代币充值参数。coins 为充值的代币个数（buyQuantity 含义待沙箱确认，见文档）。
func (x *XPay) Recharge(sessionKey, outTradeNo string, coins int64, attach string) (RechargeParams, error) {
	data, err := json.Marshal(map[string]any{
		"offerId": x.OfferID, "buyQuantity": coins, "env": x.Env, "currencyType": "CNY",
		"outTradeNo": outTradeNo, "attach": attach,
	})
	if err != nil {
		return RechargeParams{}, err
	}
	return RechargeParams{
		Mode: "short_series_coin", SignData: string(data),
		PaySig: PaySig(x.AppKey, "requestVirtualPayment", data), Signature: UserSig(sessionKey, data),
	}, nil
}

// call 调用 /xpay/<name>：body 只序列化一次，签名和发送用同一份。sessionKey 为空时不带用户态签名。
func (x *XPay) call(ctx context.Context, name string, body map[string]any, sessionKey string, out interface{ err(string) error }) error {
	body["env"] = x.Env
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	uri := "/xpay/" + name
	for attempt := 0; ; attempt++ {
		tok, err := x.C.AccessToken(ctx)
		if err != nil {
			return err
		}
		q := url.Values{}
		q.Set("access_token", tok)
		q.Set("pay_sig", PaySig(x.AppKey, uri, raw))
		if sessionKey != "" {
			q.Set("signature", UserSig(sessionKey, raw))
		}
		if err := x.C.doJSON(ctx, x.C.BaseURL+uri+"?"+q.Encode(), raw, out); err != nil {
			return err
		}
		err = out.err(name)
		if tokenInvalid(err) && attempt == 0 {
			x.C.dropToken()
			continue
		}
		return mapXPayError(err)
	}
}

func mapXPayError(err error) error {
	var e *APIError
	if !errors.As(err, &e) {
		return err
	}
	switch e.Code {
	case xpayDuplicate:
		return nil
	case xpayNotEnough:
		return fmt.Errorf("%w: %v", ErrCoinsNotEnough, err)
	case xpaySessionExpired:
		return fmt.Errorf("%w: %v", ErrSessionExpired, err)
	}
	return err
}

type balanceResp struct {
	apiError
	CoinBalance
}

// Balance 查询代币余额（需要用户当前的 session_key）。
func (x *XPay) Balance(ctx context.Context, openID, userIP, sessionKey string) (CoinBalance, error) {
	var r balanceResp
	err := x.call(ctx, "query_user_balance", map[string]any{"openid": openID, "user_ip": userIP}, sessionKey, &r)
	return r.CoinBalance, err
}

// CoinPay 扣减代币的请求。OrderID 是幂等键：同一个单号重复提交按成功处理。
type CoinPay struct {
	OpenID, UserIP, OrderID, ProductID, Remark string
	Amount                                     int64
}

type payResp struct {
	apiError
	Balance int64 `json:"balance"`
}

// Pay 扣减代币（currency_pay）。返回扣后余额；重复单号时余额为 -1（微信不返回）。
func (x *XPay) Pay(ctx context.Context, p CoinPay, sessionKey string) (int64, error) {
	item, _ := json.Marshal([]map[string]any{{"productid": p.ProductID, "unit_price": p.Amount, "quantity": 1}})
	var r payResp
	r.Balance = -1
	err := x.call(ctx, "currency_pay", map[string]any{
		"openid": p.OpenID, "user_ip": p.UserIP, "amount": p.Amount, "order_id": p.OrderID,
		"payitem": string(item), "remark": p.Remark,
	}, sessionKey, &r)
	return r.Balance, err
}

// Present 赠送代币（present_currency）。不能按单号查询，调用方失败时用同一单号重试。
func (x *XPay) Present(ctx context.Context, openID, orderID string, amount int64) error {
	var r apiErrorResp
	return x.call(ctx, "present_currency", map[string]any{"openid": openID, "order_id": orderID, "amount": amount}, "", &r)
}

type apiErrorResp struct{ apiError }

// Goods 道具直购（mode short_series_goods）的前端参数；会员单次购买用它。price 必须与公众平台道具价格一致（分）。
func (x *XPay) Goods(sessionKey, outTradeNo, productID string, price int64, attach string) (RechargeParams, error) {
	data, err := json.Marshal(map[string]any{
		"offerId": x.OfferID, "buyQuantity": 1, "env": x.Env, "currencyType": "CNY",
		"productId": productID, "goodsPrice": price, "outTradeNo": outTradeNo, "attach": attach,
	})
	if err != nil {
		return RechargeParams{}, err
	}
	return RechargeParams{
		Mode: "short_series_goods", SignData: string(data),
		PaySig: PaySig(x.AppKey, "requestVirtualPayment", data), Signature: UserSig(sessionKey, data),
	}, nil
}

// 现金单状态（query_order 的 order.status）。
const (
	OrderPaid      = 2 // 已支付，待发货
	OrderProviding = 3 // 发货中
	OrderProvided  = 4 // 已发货
)

// Order 现金单（充值单、道具直购单）。
type Order struct {
	Status  int   `json:"status"`
	PaidFee int64 `json:"paid_fee"`
}

type orderResp struct {
	apiError
	Order Order `json:"order"`
}

// QueryOrder 按我们的单号（outTradeNo）查现金单。
func (x *XPay) QueryOrder(ctx context.Context, openID, orderID string) (Order, error) {
	var r orderResp
	err := x.call(ctx, "query_order", map[string]any{"openid": openID, "order_id": orderID}, "", &r)
	return r.Order, err
}

// ProvideGoods 把已支付的现金单标记为已发货（没有消息推送、靠轮询发货时调用）。
func (x *XPay) ProvideGoods(ctx context.Context, orderID string) error {
	var r apiErrorResp
	return x.call(ctx, "notify_provide_goods", map[string]any{"order_id": orderID}, "", &r)
}

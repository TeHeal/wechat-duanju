package wechat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// 官方文档里的签名测试向量。
func TestSignVectors(t *testing.T) {
	body := []byte(`{"openid": "xxx", "user_ip": "127.0.0.1", "env": 0}`)
	if got := PaySig("12345", "/xpay/query_user_balance", body); got != "c37809f27c6d7fd1837ad2500a04512b66b34fd793a39a385fade56dca89a4b5" {
		t.Errorf("pay_sig %s", got)
	}
	if got := UserSig("9hAb/NEYUlkaMBEsmFgzig==", body); got != "089d9e8dc5d308977360c4b79ec600a93d736802802a807d634192328032f6c7" {
		t.Errorf("signature %s", got)
	}
}

func TestRechargeParams(t *testing.T) {
	x := &XPay{AppKey: "k", Env: 1, OfferID: "offer"}
	p, err := x.Recharge("sk", "r20261226abc", 600, "u1")
	if err != nil {
		t.Fatal(err)
	}
	var d map[string]any
	_ = json.Unmarshal([]byte(p.SignData), &d)
	if p.Mode != "short_series_coin" || d["offerId"] != "offer" || d["buyQuantity"] != float64(600) || d["env"] != float64(1) || d["currencyType"] != "CNY" {
		t.Fatalf("signData %s", p.SignData)
	}
	if p.PaySig != PaySig("k", "requestVirtualPayment", []byte(p.SignData)) || p.Signature != UserSig("sk", []byte(p.SignData)) {
		t.Fatal("签名应基于 signData 原文")
	}
}

func TestGoodsParams(t *testing.T) {
	x := &XPay{AppKey: "k", Env: 0, OfferID: "offer"}
	p, err := x.Goods("sk", "m20261226abc", "vip_30d", 3990, "u1")
	if err != nil {
		t.Fatal(err)
	}
	var d map[string]any
	_ = json.Unmarshal([]byte(p.SignData), &d)
	if p.Mode != "short_series_goods" || d["productId"] != "vip_30d" || d["goodsPrice"] != float64(3990) || d["buyQuantity"] != float64(1) || d["outTradeNo"] != "m20261226abc" {
		t.Fatalf("signData %s", p.SignData)
	}
	if p.PaySig != PaySig("k", "requestVirtualPayment", []byte(p.SignData)) {
		t.Fatal("paySig 应基于 signData 原文")
	}
}

func TestXPayCalls(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/cgi-bin/stable_token" {
			fmt.Fprint(w, `{"access_token":"t","expires_in":7200}`)
			return
		}
		var raw json.RawMessage
		_ = json.NewDecoder(r.Body).Decode(&raw)
		if r.URL.Query().Get("pay_sig") != PaySig("k", r.URL.Path, raw) {
			t.Errorf("%s pay_sig 不对", r.URL.Path)
		}
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		switch r.URL.Path {
		case "/xpay/query_user_balance":
			if r.URL.Query().Get("signature") != UserSig("sk", raw) {
				t.Error("signature 不对")
			}
			fmt.Fprint(w, `{"errcode":0,"balance":120,"present_balance":20}`)
		case "/xpay/query_order":
			if body["order_id"] != "m1" || body["openid"] != "o" {
				t.Errorf("query_order 参数 %v", body)
			}
			fmt.Fprint(w, `{"errcode":0,"order":{"status":2,"paid_fee":3990}}`)
		case "/xpay/notify_provide_goods":
			fmt.Fprint(w, `{"errcode":0}`)
		case "/xpay/currency_pay":
			switch body["order_id"] {
			case "dup":
				fmt.Fprint(w, `{"errcode":268490004,"errmsg":"duplicate"}`)
			case "poor":
				fmt.Fprint(w, `{"errcode":268490006,"errmsg":"not enough"}`)
			case "expired":
				fmt.Fprint(w, `{"errcode":268490009,"errmsg":"session"}`)
			default:
				fmt.Fprint(w, `{"errcode":0,"balance":90}`)
			}
		}
	}))
	defer srv.Close()
	c := NewClient("wx", "sec")
	c.BaseURL = srv.URL
	x := &XPay{C: c, AppKey: "k", Env: 1}
	ctx := context.Background()
	b, err := x.Balance(ctx, "o", "1.1.1.1", "sk")
	if err != nil || b.Balance != 120 || b.PresentBalance != 20 {
		t.Fatalf("余额 %+v %v", b, err)
	}
	if bal, err := x.Pay(ctx, CoinPay{OpenID: "o", OrderID: "ok", Amount: 30}, "sk"); err != nil || bal != 90 {
		t.Errorf("扣币 %d %v", bal, err)
	}
	if bal, err := x.Pay(ctx, CoinPay{OrderID: "dup", Amount: 30}, "sk"); err != nil || bal != -1 {
		t.Errorf("重复单号应按成功处理：%d %v", bal, err)
	}
	if _, err := x.Pay(ctx, CoinPay{OrderID: "poor"}, "sk"); !errors.Is(err, ErrCoinsNotEnough) {
		t.Errorf("余额不足 %v", err)
	}
	if _, err := x.Pay(ctx, CoinPay{OrderID: "expired"}, "sk"); !errors.Is(err, ErrSessionExpired) {
		t.Errorf("session 过期 %v", err)
	}
	if o, err := x.QueryOrder(ctx, "o", "m1"); err != nil || o.Status != OrderPaid || o.PaidFee != 3990 {
		t.Errorf("查单 %+v %v", o, err)
	}
	if err := x.ProvideGoods(ctx, "m1"); err != nil {
		t.Errorf("标记发货 %v", err)
	}
}

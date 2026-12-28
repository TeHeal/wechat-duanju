package app

import (
	"net/http"
	"testing"
)

func TestMemberFlow(t *testing.T) {
	e := newEnv(t)
	token := e.login()

	if code, m := e.do(http.MethodGet, "/member", token, nil); code != 200 || data(m)["active"] != false || data(m)["expireAt"] != float64(0) {
		t.Fatalf("初始会员状态 %d %v", code, m)
	}
	if _, plans := e.do(http.MethodGet, "/member/plans", token, nil); len(data(plans)["items"].([]any)) != 4 {
		t.Fatalf("套餐 %v", plans)
	}
	code, o := e.do(http.MethodPost, "/member/orders", token, map[string]any{"planId": "vip_30d"})
	no, _ := data(o)["outTradeNo"].(string)
	if code != 200 || no == "" || data(o)["devPay"] != true || data(o)["mode"] != "short_series_goods" {
		t.Fatalf("下单 %d %v", code, o)
	}
	code, m := e.do(http.MethodPost, "/member/orders/"+no+"/confirm", token, nil)
	if code != 200 || data(m)["active"] != true || data(m)["expireAt"].(float64) <= 0 {
		t.Fatalf("开通 %d %v", code, m)
	}
	// 会员直接能看付费集，不扣泡泡
	if _, acc := e.do(http.MethodGet, "/dramas/d01/episodes/30/access", token, nil); data(acc)["canPlay"] != true {
		t.Fatalf("会员应能看第 30 集 %v", acc)
	}
	if code, _ := e.do(http.MethodPost, "/dramas/d01/episodes/30/unlock", token, nil); code != 200 {
		t.Fatalf("会员解锁应直接成功（余额为 0 也不 402），得到 %d", code)
	}
	if code, _ := e.do(http.MethodPost, "/member/orders/nope/confirm", token, nil); code != 404 {
		t.Errorf("不存在的订单应 404，得到 %d", code)
	}
}

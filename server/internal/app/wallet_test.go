package app

import (
	"net/http"
	"testing"
)

func TestWalletFlow(t *testing.T) {
	e := newEnv(t)
	token := e.login()

	// 余额不足时解锁返回 402
	if code, _ := e.do(http.MethodPost, "/dramas/d01/episodes/11/unlock", token, nil); code != http.StatusPaymentRequired {
		t.Fatalf("余额 0 解锁应 402，得到 %d", code)
	}
	code, packs := e.do(http.MethodGet, "/wallet/packs", token, nil)
	if list, _ := data(packs)["items"].([]any); code != 200 || len(list) != 6 {
		t.Fatalf("充值档位 %d %v", code, packs)
	}
	code, rc := e.do(http.MethodPost, "/wallet/recharge", token, map[string]any{"packId": "p6"})
	no, _ := data(rc)["outTradeNo"].(string)
	if code != 200 || no == "" || data(rc)["devPay"] != true {
		t.Fatalf("创建充值 %d %v", code, rc)
	}
	if code, _ := e.do(http.MethodPost, "/wallet/recharge", token, map[string]any{"packId": "p7"}); code != 400 {
		t.Errorf("不存在的档位应 400，得到 %d", code)
	}
	code, w := e.do(http.MethodPost, "/wallet/recharge/"+no+"/dev-pay", token, nil)
	if code != 200 || data(w)["balance"] != float64(600) {
		t.Fatalf("开发桩到账 %d %v", code, w)
	}
	// 重复确认不重复到账
	if _, w := e.do(http.MethodPost, "/wallet/recharge/"+no+"/dev-pay", token, nil); data(w)["balance"] != float64(600) {
		t.Fatalf("重复 dev-pay 不应重复到账 %v", w)
	}

	for range 2 { // 第二次是重复请求，不应重复扣费
		code, acc := e.do(http.MethodPost, "/dramas/d01/episodes/11/unlock", token, nil)
		if code != 200 || data(acc)["canPlay"] != true {
			t.Fatalf("解锁第 11 集 %d %v", code, acc)
		}
	}
	if _, w := e.do(http.MethodGet, "/wallet", token, nil); data(w)["balance"] != float64(560) {
		t.Fatalf("解锁后余额应 560，得到 %v", w)
	}
	if _, acc := e.do(http.MethodGet, "/dramas/d01/episodes/11/access", token, nil); data(acc)["canPlay"] != true {
		t.Fatalf("解锁后应能看 %v", acc)
	}
	_, txns := e.do(http.MethodGet, "/wallet/txns", token, nil)
	list, _ := data(txns)["items"].([]any)
	if len(list) != 2 {
		t.Fatalf("流水应有 2 条，得到 %v", txns)
	}
	first, _ := list[0].(map[string]any)
	if first["kind"] != "unlock" || first["coins"] != float64(-40) {
		t.Errorf("最新一条应为解锁 -40，得到 %v", first)
	}
}

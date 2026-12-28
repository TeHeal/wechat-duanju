package app

import (
	"net/http"
	"testing"
)

func TestFollowFlow(t *testing.T) {
	e := newEnv(t)
	token := e.login()

	code, rel := e.do(http.MethodGet, "/dramas/d01/me", token, nil)
	if code != 200 || data(rel)["following"] != false || data(rel)["lastSerialNo"] != float64(0) {
		t.Fatalf("初始关系 %d %v", code, rel)
	}
	if code, rel := e.do(http.MethodPut, "/dramas/d01/follow", token, nil); code != 200 || data(rel)["following"] != true {
		t.Fatalf("追剧 %d %v", code, rel)
	}
	_, list := e.do(http.MethodGet, "/me/follows", token, nil)
	items, _ := data(list)["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("我的追剧应有 1 部 %v", list)
	}
	first, _ := items[0].(map[string]any)
	if d, _ := first["drama"].(map[string]any); d["id"] != "d01" || first["hasUpdate"] != false {
		t.Fatalf("追剧项 %v", first)
	}

	if code, _ := e.do(http.MethodPost, "/me/history", token, map[string]any{"dramaId": "d01", "serialNo": 7}); code != 200 {
		t.Fatalf("上报观看 %d", code)
	}
	if code, _ := e.do(http.MethodPost, "/me/history", token, map[string]any{"dramaId": "d01", "serialNo": 999}); code != 400 {
		t.Errorf("超出集数应 400，得到 %d", code)
	}
	if code, _ := e.do(http.MethodPost, "/me/history", token, map[string]any{"dramaId": "nope", "serialNo": 1}); code != 404 {
		t.Errorf("不存在的剧应 404，得到 %d", code)
	}
	_, hist := e.do(http.MethodGet, "/me/history", token, nil)
	hitems, _ := data(hist)["items"].([]any)
	if len(hitems) != 1 || hitems[0].(map[string]any)["lastSerialNo"] != float64(7) {
		t.Fatalf("最近观看 %v", hist)
	}
	// 不带集号的票据：从上次看到的第 7 集继续
	if _, tk := e.do(http.MethodGet, "/dramas/d01/play", token, nil); data(tk)["serialNo"] != float64(7) {
		t.Fatalf("票据应从第 7 集继续 %v", tk)
	}
	if _, rel := e.do(http.MethodGet, "/dramas/d01/me", token, nil); data(rel)["lastSerialNo"] != float64(7) || data(rel)["following"] != true {
		t.Fatalf("关系 %v", rel)
	}
	if code, _ := e.do(http.MethodDelete, "/me/history", token, nil); code != 200 {
		t.Fatalf("清空 %d", code)
	}
	if _, hist := e.do(http.MethodGet, "/me/history", token, nil); len(data(hist)["items"].([]any)) != 0 {
		t.Fatalf("清空后应为空 %v", hist)
	}
	if code, rel := e.do(http.MethodDelete, "/dramas/d01/follow", token, nil); code != 200 || data(rel)["following"] != false {
		t.Fatalf("取消追剧 %d %v", code, rel)
	}
}

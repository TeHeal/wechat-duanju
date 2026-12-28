package wechat

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestAllMediaDramas(t *testing.T) {
	var tokenCalls, listCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/cgi-bin/stable_token":
			n := tokenCalls.Add(1)
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["grant_type"] != "client_credential" || body["appid"] != "wxa" || body["secret"] != "sec" {
				t.Errorf("stable_token 请求体不对：%v", body)
			}
			fmt.Fprintf(w, `{"access_token":"tok%d","expires_in":7200}`, n)
		case r.URL.Path == "/wxa/sec/vod/listdramas":
			n := listCalls.Add(1)
			if n == 1 { // 第一次模拟 token 失效
				fmt.Fprint(w, `{"errcode":40001,"errmsg":"invalid credential"}`)
				return
			}
			if r.URL.Query().Get("access_token") != "tok2" {
				t.Errorf("应使用重新获取的 token，得到 %s", r.URL.Query().Get("access_token"))
			}
			var body struct{ Offset, Limit int }
			_ = json.NewDecoder(r.Body).Decode(&body)
			count := 100
			if body.Offset >= 100 {
				count = 3
			}
			items := make([]string, count)
			for i := range items {
				items[i] = fmt.Sprintf(`{"drama_id":%d,"name":"剧%d","media_count":80,"status":0}`, body.Offset+i, body.Offset+i)
			}
			fmt.Fprintf(w, `{"errcode":0,"drama_info_list":[%s]}`, strings.Join(items, ","))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewClient("wxa", "sec")
	c.BaseURL = srv.URL
	all, err := c.AllMediaDramas(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 103 || all[102].DramaID != 102 || all[0].MediaCount != 80 {
		t.Fatalf("得到 %d 部", len(all))
	}
	if tokenCalls.Load() != 2 {
		t.Errorf("token 应获取 2 次（首次 + 失效后一次），实际 %d", tokenCalls.Load())
	}
}

func TestVodError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/cgi-bin/stable_token" {
			fmt.Fprint(w, `{"access_token":"t","expires_in":7200}`)
			return
		}
		fmt.Fprint(w, `{"errcode":10090038,"errmsg":"no category"}`)
	}))
	defer srv.Close()
	c := NewClient("wxa", "sec")
	c.BaseURL = srv.URL
	_, err := c.AllMediaDramas(context.Background())
	if e, ok := err.(*APIError); !ok || e.Code != 10090038 {
		t.Fatalf("应返回 APIError 10090038，得到 %v", err)
	}
}

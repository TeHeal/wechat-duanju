package wechat

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCode2Session(t *testing.T) {
	cases := []struct {
		name string
		body string
		want error
	}{
		{"成功", `{"openid":"o1","session_key":"k","unionid":"u"}`, nil},
		{"code 无效", `{"errcode":40029,"errmsg":"invalid code"}`, ErrInvalidCode},
		{"频率限制", `{"errcode":45011,"errmsg":"api minute-quota reach limit"}`, ErrUnavailable},
		{"缺少 openid", `{}`, ErrUnavailable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/sns/jscode2session" || r.URL.Query().Get("js_code") != "c1" || r.URL.Query().Get("secret") != "s" {
					t.Errorf("请求不对: %s", r.URL)
				}
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			c := NewClient("wx1", "s")
			c.BaseURL = srv.URL
			s, err := c.Code2Session(context.Background(), "c1")
			if tc.want == nil {
				if err != nil || s.OpenID != "o1" || s.UnionID != "u" || s.SessionKey != "k" {
					t.Fatalf("得到 %+v, %v", s, err)
				}
				return
			}
			if !errors.Is(err, tc.want) {
				t.Fatalf("错误 %v，想要 %v", err, tc.want)
			}
		})
	}
}

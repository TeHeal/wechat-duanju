package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() { gin.SetMode(gin.TestMode) }

func run(t *testing.T, err error) (int, Response) {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	HandleError(c, err)
	var body Response
	if e := json.Unmarshal(w.Body.Bytes(), &body); e != nil {
		t.Fatalf("响应不是 JSON: %v", e)
	}
	return w.Code, body
}

func TestHandleError(t *testing.T) {
	cases := []struct {
		name    string
		err     error
		status  int
		message string
	}{
		{"带原因", fmt.Errorf("%w: 这一集不存在", ErrNotFound), 404, "这一集不存在"},
		{"裸哨兵用兜底文案", ErrUnauthorized, 401, "请先登录"},
		{"多层包装", fmt.Errorf("unlock: %w", fmt.Errorf("%w: 余额不足", ErrConflict)), 409, "unlock: 余额不足"},
		{"未知错误不泄露内部信息", errors.New("dgraph: connection refused"), 500, "服务器内部错误"},
		{"调用方取消", fmt.Errorf("query: %w", context.Canceled), 499, "请求已取消"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, body := run(t, tc.err)
			if status != tc.status || body.Code != tc.status || body.Message != tc.message {
				t.Errorf("得到 %d/%d/%q，想要 %d/%q", status, body.Code, body.Message, tc.status, tc.message)
			}
		})
	}
}

func TestRequestID(t *testing.T) {
	r := gin.New()
	r.Use(RequestID())
	var seen string
	r.GET("/", func(c *gin.Context) { seen = RequestIDFrom(c.Request.Context()) })

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(RequestIDHeader, "abc-123")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if seen != "abc-123" || w.Header().Get(RequestIDHeader) != "abc-123" {
		t.Errorf("合法的请求 ID 应沿用，得到 %q", seen)
	}

	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(RequestIDHeader, "bad id\nwith newline")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if seen == "" || seen == "bad id\nwith newline" {
		t.Errorf("非法的请求 ID 应重新生成，得到 %q", seen)
	}
}

package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"duanju/server/internal/httpx"
)

type env struct {
	t *testing.T
	r *gin.Engine
}

// newDeps 创建测试用依赖：默认全内存；加 -tags=integration 时由 integration_test.go 换成真实 Dgraph/Redis。
var newDeps = func(t *testing.T) Deps {
	return NewMemoryDeps(t.TempDir(), "../../seed/dramas.json")
}

func newEnv(t *testing.T) *env {
	gin.SetMode(gin.TestMode)
	r, err := NewRouter(zap.NewNop(), newDeps(t))
	if err != nil {
		t.Fatal(err)
	}
	return &env{t: t, r: r}
}

var loginSeq atomic.Int64

// login 用登录桩登录成一个全新的用户（code 为 dev:<唯一值>），返回令牌。真实数据库里每次运行也互不影响。
func (e *env) login() string {
	e.t.Helper()
	code := fmt.Sprintf("dev:%d_%d", time.Now().UnixNano(), loginSeq.Add(1))
	status, out := e.do(http.MethodPost, "/auth/login", "", map[string]any{"code": code})
	token, _ := data(out)["token"].(string)
	if status != 200 || token == "" {
		e.t.Fatalf("登录失败 %d %v", status, out)
	}
	return token
}

func (e *env) do(method, path, token string, body any) (int, map[string]any) {
	e.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, APIPrefix+path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	e.r.ServeHTTP(w, req)
	var out map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out
}

func data(m map[string]any) map[string]any {
	d, _ := m["data"].(map[string]any)
	return d
}

func TestRouterBasics(t *testing.T) {
	e := newEnv(t)
	if code, _ := e.do(http.MethodGet, "/healthz", "", nil); code != 200 {
		t.Errorf("健康检查不需要登录，得到 %d", code)
	}
	w := httptest.NewRecorder()
	e.r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/nope", nil))
	if w.Code != 404 || w.Header().Get(httpx.RequestIDHeader) == "" {
		t.Errorf("未知路由应返回 404 并带请求 ID，得到 %d", w.Code)
	}
}

func TestLoginFlow(t *testing.T) {
	e := newEnv(t)
	if code, _ := e.do(http.MethodGet, "/me", "", nil); code != 401 {
		t.Fatalf("未登录访问 /me 应返回 401，得到 %d", code)
	}
	if code, _ := e.do(http.MethodGet, "/me", "bad.token", nil); code != 401 {
		t.Fatalf("无效令牌应返回 401，得到 %d", code)
	}
	code, out := e.do(http.MethodPost, "/auth/login", "", map[string]string{"code": "c1"})
	if code != 200 {
		t.Fatalf("登录失败：%d %v", code, out)
	}
	token, _ := data(out)["token"].(string)
	uid, _ := data(out)["user"].(map[string]any)["id"].(string)

	code, out = e.do(http.MethodGet, "/me", token, nil)
	if code != 200 || data(out)["id"] != uid {
		t.Fatalf("/me 得到 %d %v", code, out)
	}
	if _, has := data(out)["openid"]; has {
		t.Error("不应返回 openid")
	}

	code, out = e.do(http.MethodPut, "/me/profile", token, map[string]string{"nickname": "追剧达人"})
	if code != 200 || data(out)["nickname"] != "追剧达人" {
		t.Fatalf("改昵称得到 %d %v", code, out)
	}
	if code, _ = e.do(http.MethodPut, "/me/profile", token, map[string]string{"avatarUrl": "https://evil.example.com/a.png"}); code != 400 {
		t.Errorf("外部头像地址应返回 400，得到 %d", code)
	}
}

func upload(e *env, token string, content []byte) (int, map[string]any) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", "a.png")
	_, _ = fw.Write(content)
	_ = mw.Close()
	req := httptest.NewRequest(http.MethodPost, APIPrefix+"/me/avatar", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	e.r.ServeHTTP(w, req)
	var out map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out
}

func TestAvatarUpload(t *testing.T) {
	e := newEnv(t)
	token := e.login()
	var out map[string]any

	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x02\x00\x00\x00")
	code, out := upload(e, token, png)
	url, _ := data(out)["url"].(string)
	if code != 200 || !strings.HasPrefix(url, "http://127.0.0.1:8088/files/avatars/") {
		t.Fatalf("上传 PNG 得到 %d %v", code, out)
	}
	if code, _ = e.do(http.MethodPut, "/me/profile", token, map[string]string{"avatarUrl": url}); code != 200 {
		t.Errorf("用上传得到的地址设置头像应成功，得到 %d", code)
	}
	w := httptest.NewRecorder()
	e.r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, strings.TrimPrefix(url, "http://127.0.0.1:8088"), nil))
	if w.Code != 200 {
		t.Errorf("上传的文件应能通过 /files 访问，得到 %d", w.Code)
	}
	if code, _ = upload(e, token, []byte("not an image at all")); code != 400 {
		t.Errorf("非图片应返回 400，得到 %d", code)
	}
}

func TestPublicRoutesFromSpec(t *testing.T) {
	pub, err := PublicRoutes()
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"GET /api/v1/healthz", "POST /api/v1/auth/login"} {
		if !pub[k] {
			t.Errorf("%s 应该不需要登录", k)
		}
	}
	if pub["GET /api/v1/me"] {
		t.Error("/me 必须登录")
	}
}

func TestDramaFlow(t *testing.T) {
	e := newEnv(t)
	if code, _ := e.do(http.MethodGet, "/theater", "", nil); code != http.StatusUnauthorized {
		t.Fatalf("剧场需要登录，得到 %d", code)
	}
	token := e.login()

	code, th := e.do(http.MethodGet, "/theater", token, nil)
	if code != 200 {
		t.Fatalf("剧场 %d %v", code, th)
	}
	banners, _ := data(th)["banners"].([]any)
	if len(banners) == 0 {
		t.Fatal("剧场没有横幅")
	}
	first, _ := banners[0].(map[string]any)
	if cover, _ := first["coverUrl"].(string); !strings.HasPrefix(cover, "http://127.0.0.1:8088/files/covers/") {
		t.Errorf("封面地址应为完整地址，得到 %q", cover)
	}

	code, page := e.do(http.MethodGet, "/dramas?tab=ranking&limit=5", token, nil)
	items, _ := data(page)["items"].([]any)
	if code != 200 || len(items) != 5 || data(page)["nextCursor"] == "" {
		t.Fatalf("排行第一页 %d %v", code, page)
	}

	code, det := e.do(http.MethodGet, "/dramas/d01", token, nil)
	eps, _ := data(det)["episodes"].([]any)
	if code != 200 || len(eps) != 80 || data(det)["mediaDramaId"] != "100001" {
		t.Fatalf("详情 %d %v", code, data(det)["mediaDramaId"])
	}
	if code, _ := e.do(http.MethodGet, "/dramas/nope", token, nil); code != http.StatusNotFound {
		t.Errorf("不存在的剧应 404，得到 %d", code)
	}

	code, sr := e.do(http.MethodGet, "/dramas/search?q=%E9%87%8D%E7%94%9F", token, nil)
	items, _ = data(sr)["items"].([]any)
	if code != 200 || len(items) == 0 {
		t.Fatalf("搜索“重生” %d %v", code, sr)
	}

	code, feed := e.do(http.MethodGet, "/feed?limit=3", token, nil)
	items, _ = data(feed)["items"].([]any)
	if code != 200 || len(items) != 3 {
		t.Fatalf("推荐流 %d %v", code, feed)
	}
}

func TestPlayFlow(t *testing.T) {
	e := newEnv(t)
	token := e.login()

	code, tk := e.do(http.MethodGet, "/dramas/d01/play?serialNo=1", token, nil)
	if code != 200 || data(tk)["dramaId"] != "100001" || data(tk)["lockData"] == "" || data(tk)["serialNo"] != float64(1) {
		t.Fatalf("播放票据 %d %v", code, tk)
	}
	if code, _ := e.do(http.MethodGet, "/dramas/d02/play", token, nil); code != http.StatusConflict {
		t.Errorf("没有媒资 ID 的剧应 409，得到 %d", code)
	}
	code, acc := e.do(http.MethodGet, "/dramas/d01/episodes/11/access", token, nil)
	if code != 200 || data(acc)["canPlay"] != false {
		t.Fatalf("第 11 集应未解锁 %d %v", code, acc)
	}
	code, acc = e.do(http.MethodGet, "/dramas/d01/episodes/3/access", token, nil)
	if code != 200 || data(acc)["canPlay"] != true {
		t.Fatalf("第 3 集免费 %d %v", code, acc)
	}
}

package health

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"duanju/server/internal/gen/openapi"
)

func TestGetHealth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/healthz", New(nil).GetHealth)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("状态码 %d，想要 200", w.Code)
	}
	var body openapi.HealthResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Code != 0 || body.Data.Status != "ok" || body.Data.Version == "" {
		t.Errorf("响应不对: %+v", body)
	}
}

func TestReportClientEvent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/client/events", New(nil).ReportClientEvent)

	ok := httptest.NewRecorder()
	r.ServeHTTP(ok, httptest.NewRequest(http.MethodPost, "/client/events",
		strings.NewReader(`{"where":"player","event":"REQUEST_ERROR","detail":"{\"ret\":21003}"}`)))
	if ok.Code != http.StatusOK {
		t.Fatalf("正常上报应返回 200，实际 %d", ok.Code)
	}

	bad := httptest.NewRecorder()
	r.ServeHTTP(bad, httptest.NewRequest(http.MethodPost, "/client/events", strings.NewReader(`{"where":""}`)))
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("缺字段应返回 400，实际 %d", bad.Code)
	}
}

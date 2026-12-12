package archive

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	collector "github.com/bsv8/BitFSCollectorProtocol/collector"
)

// GET /v1/health：免签返回版本、状态与服务端时间；非 GET 必须拒绝。
func TestHandleHealth(t *testing.T) {
	if collector.HealthPath != "/v1/health" {
		t.Fatalf("health path = %q, want /v1/health", collector.HealthPath)
	}
	rec := httptest.NewRecorder()
	HandleHealth(rec, httptest.NewRequest(http.MethodGet, collector.HealthPath, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET health = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	var health collector.HealthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil {
		t.Fatal(err)
	}
	if health.Version != collector.SubmissionVersion || health.Status != "ok" || health.Time == "" {
		t.Fatalf("unexpected health %+v", health)
	}

	rec = httptest.NewRecorder()
	HandleHealth(rec, httptest.NewRequest(http.MethodPost, collector.HealthPath, nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST health = %d, want 405", rec.Code)
	}
}

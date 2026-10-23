package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dxhxm/rafter/internal/policy"
	"github.com/dxhxm/rafter/internal/release"
)

func newTestRouter() http.Handler {
	svc := release.NewService(policy.NewEngine(policy.Default()))
	return NewRouter("test", svc)
}

func TestHealth(t *testing.T) {
	router := newTestRouter()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("expected application/json, got %q", ct)
	}

	var body healthResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if body.Status != "ok" || body.Service != "rafter" || body.Version != "test" {
		t.Fatalf("unexpected body: %+v", body)
	}
}

func TestHealthRejectsWrongMethod(t *testing.T) {
	router := newTestRouter()

	req := httptest.NewRequest(http.MethodPost, "/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rec.Code)
	}
}

func postRelease(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/releases", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	newTestRouter().ServeHTTP(rec, req)
	return rec
}

const passBody = `{
  "repository": "example/my-app",
  "commit_sha": "0123456789abcdef0123456789abcdef01234567",
  "checks": [
    {"name": "unit-tests", "status": "passed", "required": true},
    {"name": "terraform-validation", "status": "passed", "required": true}
  ]
}`

const failBody = `{
  "repository": "example/my-app",
  "commit_sha": "0123456789abcdef0123456789abcdef01234567",
  "checks": [
    {"name": "unit-tests", "status": "failed", "required": true},
    {"name": "terraform-validation", "status": "passed", "required": true}
  ]
}`

func TestCreateReleasePass(t *testing.T) {
	rec := postRelease(t, passBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var got release.Record
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if got.Decision != release.DecisionPass || !strings.HasPrefix(got.ID, "rel-") {
		t.Fatalf("unexpected record: %+v", got)
	}
}

func TestCreateReleaseFailIsStill201(t *testing.T) {
	rec := postRelease(t, failBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("a FAIL decision must still return 201, got %d", rec.Code)
	}

	var got release.Record
	_ = json.NewDecoder(rec.Body).Decode(&got)
	if got.Decision != release.DecisionFail || len(got.Findings) != 1 {
		t.Fatalf("unexpected record: %+v", got)
	}
}

func TestCreateReleaseBadRequests(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"empty body", ``},
		{"malformed json", `{"repository": `},
		{"unknown field", `{"repository":"a/b","commit_sha":"0123456789abcdef0123456789abcdef01234567","chekcs":[]}`},
		{"wrong type", `{"repository": 5}`},
		{"missing fields", `{}`},
		{"trailing data", passBody + `{}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := postRelease(t, tt.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
			}
			var body errorResponse
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil || body.Error == "" {
				t.Fatalf("expected JSON error body, got %q", rec.Body.String())
			}
		})
	}
}

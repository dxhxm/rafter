package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dxhxm/rafter/internal/policy"
	"github.com/dxhxm/rafter/internal/release"
	"github.com/dxhxm/rafter/internal/storage"
)

// newTestRouter builds the real stack on a throwaway SQLite file.
func newTestRouter(t *testing.T) http.Handler {
	t.Helper()
	store, err := storage.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { store.Close() })

	pol := policy.Default()
	svc := release.NewService(policy.NewEngine(pol), store)
	return NewRouter("test", svc, pol)
}

func do(t *testing.T, router http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader = strings.NewReader(body)
	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func decodeRecord(t *testing.T, rec *httptest.ResponseRecorder) release.Record {
	t.Helper()
	var got release.Record
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	return got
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

func TestHealth(t *testing.T) {
	rec := do(t, newTestRouter(t), http.MethodGet, "/health", "")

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
	rec := do(t, newTestRouter(t), http.MethodPost, "/health", "")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rec.Code)
	}
}

func TestCreateReleasePass(t *testing.T) {
	rec := do(t, newTestRouter(t), http.MethodPost, "/api/v1/releases", passBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	got := decodeRecord(t, rec)
	if got.Decision != release.DecisionPass || !strings.HasPrefix(got.ID, "rel-") {
		t.Fatalf("unexpected record: %+v", got)
	}
}

func TestCreateReleaseFailIsStill201(t *testing.T) {
	rec := do(t, newTestRouter(t), http.MethodPost, "/api/v1/releases", failBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("a FAIL decision must still return 201, got %d", rec.Code)
	}
	got := decodeRecord(t, rec)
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
			rec := do(t, newTestRouter(t), http.MethodPost, "/api/v1/releases", tt.body)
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

func TestGetReleaseRoundTrip(t *testing.T) {
	router := newTestRouter(t)

	created := decodeRecord(t, do(t, router, http.MethodPost, "/api/v1/releases", failBody))

	rec := do(t, router, http.MethodGet, "/api/v1/releases/"+created.ID, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	got := decodeRecord(t, rec)
	if got.ID != created.ID || got.Decision != release.DecisionFail ||
		len(got.Findings) != 1 || got.PolicyVersion != "default-v1" {
		t.Fatalf("unexpected record: %+v", got)
	}
}

func TestGetReleaseNotFound(t *testing.T) {
	rec := do(t, newTestRouter(t), http.MethodGet, "/api/v1/releases/rel-doesnotexist", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
	var body errorResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil || body.Error != "release not found" {
		t.Fatalf("unexpected error body: %+v (err %v)", body, err)
	}
}

func TestListReleases(t *testing.T) {
	router := newTestRouter(t)

	// Empty history renders [] and not null.
	empty := do(t, router, http.MethodGet, "/api/v1/releases", "")
	if empty.Code != http.StatusOK || !strings.Contains(empty.Body.String(), `"releases":[]`) {
		t.Fatalf("expected 200 with empty list, got %d: %s", empty.Code, empty.Body.String())
	}

	var ids []string
	for _, body := range []string{passBody, failBody, passBody} {
		ids = append(ids, decodeRecord(t, do(t, router, http.MethodPost, "/api/v1/releases", body)).ID)
	}

	rec := do(t, router, http.MethodGet, "/api/v1/releases", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var list listResponse
	if err := json.NewDecoder(rec.Body).Decode(&list); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if list.Count != 3 || len(list.Releases) != 3 || list.Releases[0].ID != ids[2] {
		t.Fatalf("expected 3 releases, newest first; got %+v", list)
	}

	limited := do(t, router, http.MethodGet, "/api/v1/releases?limit=2", "")
	var two listResponse
	_ = json.NewDecoder(limited.Body).Decode(&two)
	if two.Count != 2 {
		t.Fatalf("expected 2 releases with limit=2, got %d", two.Count)
	}
}

func TestListReleasesRejectsBadLimit(t *testing.T) {
	router := newTestRouter(t)
	for _, q := range []string{"0", "abc", "-1", "1000"} {
		rec := do(t, router, http.MethodGet, "/api/v1/releases?limit="+q, "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("limit=%s: expected 400, got %d", q, rec.Code)
		}
	}
}

func TestGetPolicy(t *testing.T) {
	rec := do(t, newTestRouter(t), http.MethodGet, "/api/v1/policies", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var got policy.Policy
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if got.Version != "default-v1" || len(got.RequiredChecks) != 2 {
		t.Fatalf("unexpected policy: %+v", got)
	}
}

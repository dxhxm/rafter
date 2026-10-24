package storage

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/dxhxm/rafter/internal/release"
)

func mustOpen(t *testing.T, path string) *SQLite {
	t.Helper()
	s, err := Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func sampleRecord(id string, at time.Time) release.Record {
	return release.Record{
		ID:            id,
		Repository:    "example/my-app",
		CommitSHA:     "0123456789abcdef0123456789abcdef01234567",
		ImageDigest:   "sha256:abc",
		PolicyVersion: "default-v1",
		Checks: []release.Check{
			{Name: "unit-tests", Status: release.StatusPassed, Required: true},
		},
		Decision: release.DecisionFail,
		Findings: []release.Finding{
			{Check: "terraform-validation", Severity: "blocking",
				Message: `required check "terraform-validation" is missing`},
		},
		Message:   "One or more required checks did not pass.",
		CreatedAt: at,
	}
}

func TestSaveAndGetRoundTrip(t *testing.T) {
	s := mustOpen(t, filepath.Join(t.TempDir(), "t.db"))
	ctx := context.Background()
	want := sampleRecord("rel-1", time.Unix(1_700_000_000, 123_456_789).UTC())

	if err := s.Save(ctx, want); err != nil {
		t.Fatalf("save: %v", err)
	}
	got, err := s.Get(ctx, "rel-1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if got.ID != want.ID || got.Repository != want.Repository || got.CommitSHA != want.CommitSHA ||
		got.ImageDigest != want.ImageDigest || got.PolicyVersion != want.PolicyVersion ||
		got.Decision != want.Decision || got.Message != want.Message {
		t.Fatalf("scalar fields differ:\nwant %+v\ngot  %+v", want, got)
	}
	if !reflect.DeepEqual(got.Checks, want.Checks) || !reflect.DeepEqual(got.Findings, want.Findings) {
		t.Fatalf("checks/findings differ:\nwant %+v\ngot  %+v", want, got)
	}
	if !got.CreatedAt.Equal(want.CreatedAt) {
		t.Fatalf("created_at: want %v, got %v", want.CreatedAt, got.CreatedAt)
	}
}

func TestGetUnknownReturnsNotFound(t *testing.T) {
	s := mustOpen(t, filepath.Join(t.TempDir(), "t.db"))

	_, err := s.Get(context.Background(), "rel-missing")
	if !errors.Is(err, release.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestSaveRejectsDuplicateID(t *testing.T) {
	s := mustOpen(t, filepath.Join(t.TempDir(), "t.db"))
	ctx := context.Background()
	rec := sampleRecord("rel-1", time.Now())

	if err := s.Save(ctx, rec); err != nil {
		t.Fatalf("first save: %v", err)
	}
	if err := s.Save(ctx, rec); err == nil {
		t.Fatal("expected an error for a duplicate id")
	}
}

func TestListIsNewestFirstAndRespectsLimit(t *testing.T) {
	s := mustOpen(t, filepath.Join(t.TempDir(), "t.db"))
	ctx := context.Background()
	base := time.Unix(1_700_000_000, 0).UTC()

	for i, id := range []string{"rel-a", "rel-b", "rel-c"} {
		if err := s.Save(ctx, sampleRecord(id, base.Add(time.Duration(i)*time.Second))); err != nil {
			t.Fatalf("save %s: %v", id, err)
		}
	}

	all, err := s.List(ctx, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(all) != 3 || all[0].ID != "rel-c" || all[2].ID != "rel-a" {
		t.Fatalf("unexpected order: %+v", all)
	}

	two, err := s.List(ctx, 2)
	if err != nil || len(two) != 2 {
		t.Fatalf("limit 2: got %d records, err %v", len(two), err)
	}
}

func TestListEmptyIsNonNil(t *testing.T) {
	s := mustOpen(t, filepath.Join(t.TempDir(), "t.db"))

	recs, err := s.List(context.Background(), 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if recs == nil || len(recs) != 0 {
		t.Fatalf("expected empty non-nil slice, got %#v", recs)
	}
}

// Your testing strategy: records persist across application restarts.
func TestRecordsSurviveReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "persist.db")
	ctx := context.Background()

	first, err := Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := first.Save(ctx, sampleRecord("rel-1", time.Now())); err != nil {
		t.Fatalf("save: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	second := mustOpen(t, path)
	if _, err := second.Get(ctx, "rel-1"); err != nil {
		t.Fatalf("record missing after reopen: %v", err)
	}
}

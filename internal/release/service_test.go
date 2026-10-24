package release

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// fakeEvaluator lets us test the service without the real policy engine.
type fakeEvaluator struct{ decision string }

func (f fakeEvaluator) Evaluate(Request) Result {
	return Result{Decision: f.decision, Findings: []Finding{}, Message: "fake"}
}
func (f fakeEvaluator) PolicyVersion() string { return "test-v1" }

// fakeStore is an in-memory Store for service tests.
type fakeStore struct {
	records map[string]Record
	order   []string
	saveErr error
}

func newFakeStore() *fakeStore { return &fakeStore{records: map[string]Record{}} }

func (f *fakeStore) Save(_ context.Context, r Record) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.records[r.ID] = r
	f.order = append(f.order, r.ID)
	return nil
}

func (f *fakeStore) Get(_ context.Context, id string) (Record, error) {
	r, ok := f.records[id]
	if !ok {
		return Record{}, ErrNotFound
	}
	return r, nil
}

func (f *fakeStore) List(_ context.Context, limit int) ([]Record, error) {
	out := []Record{}
	for i := len(f.order) - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, f.records[f.order[i]])
	}
	return out, nil
}

func TestSubmitBuildsAndSavesRecord(t *testing.T) {
	store := newFakeStore()
	svc := NewService(fakeEvaluator{decision: DecisionPass}, store)
	ctx := context.Background()

	rec, err := svc.Submit(ctx, validRequest())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(rec.ID, "rel-") {
		t.Fatalf("unexpected id %q", rec.ID)
	}
	if rec.Decision != DecisionPass || rec.PolicyVersion != "test-v1" || rec.CreatedAt.IsZero() {
		t.Fatalf("unexpected record: %+v", rec)
	}
	if _, err := store.Get(ctx, rec.ID); err != nil {
		t.Fatalf("record was not saved: %v", err)
	}
}

func TestSubmitRejectsInvalidRequestAndSavesNothing(t *testing.T) {
	store := newFakeStore()
	svc := NewService(fakeEvaluator{decision: DecisionPass}, store)

	bad := validRequest()
	bad.Repository = ""
	if _, err := svc.Submit(context.Background(), bad); err == nil {
		t.Fatal("expected validation error")
	}
	if len(store.records) != 0 {
		t.Fatalf("nothing should be saved, found %d records", len(store.records))
	}
}

func TestSubmitFailsWhenStoreFails(t *testing.T) {
	store := newFakeStore()
	store.saveErr = errors.New("disk full")
	svc := NewService(fakeEvaluator{decision: DecisionPass}, store)

	_, err := svc.Submit(context.Background(), validRequest())
	if err == nil {
		t.Fatal("expected an error when the record cannot be saved")
	}
	var ve *ValidationError
	if errors.As(err, &ve) {
		t.Fatal("a storage failure must not look like a validation error")
	}
}

func TestGetUnknownReturnsNotFound(t *testing.T) {
	svc := NewService(fakeEvaluator{decision: DecisionPass}, newFakeStore())

	_, err := svc.Get(context.Background(), "rel-missing")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

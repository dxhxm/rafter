package release

import (
	"strings"
	"testing"
)

// fakeEvaluator lets us test the service without the real policy engine.
type fakeEvaluator struct{ decision string }

func (f fakeEvaluator) Evaluate(Request) Result {
	return Result{Decision: f.decision, Findings: []Finding{}, Message: "fake"}
}
func (f fakeEvaluator) PolicyVersion() string { return "test-v1" }

func TestSubmitBuildsRecord(t *testing.T) {
	svc := NewService(fakeEvaluator{decision: DecisionPass})

	rec, err := svc.Submit(validRequest())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(rec.ID, "rel-") {
		t.Fatalf("unexpected id %q", rec.ID)
	}
	if rec.Decision != DecisionPass || rec.PolicyVersion != "test-v1" {
		t.Fatalf("unexpected record: %+v", rec)
	}
	if rec.CreatedAt.IsZero() {
		t.Fatal("created_at not set")
	}
}

func TestSubmitRejectsInvalidRequest(t *testing.T) {
	svc := NewService(fakeEvaluator{decision: DecisionPass})

	bad := validRequest()
	bad.Repository = ""
	if _, err := svc.Submit(bad); err == nil {
		t.Fatal("expected validation error")
	}
}

package policy

import (
	"testing"

	"github.com/dxhxm/rafter/internal/release"
)

func req(checks ...release.Check) release.Request {
	return release.Request{
		Repository: "example/my-app",
		CommitSHA:  "0123456789abcdef0123456789abcdef01234567",
		Checks:     checks,
	}
}

func chk(name, status string, required bool) release.Check {
	return release.Check{Name: name, Status: status, Required: required}
}

func TestEvaluate(t *testing.T) {
	tests := []struct {
		name     string
		request  release.Request
		want     string
		findings int
	}{
		{
			name: "all required pass",
			request: req(
				chk("unit-tests", release.StatusPassed, true),
				chk("terraform-validation", release.StatusPassed, true),
			),
			want: release.DecisionPass, findings: 0,
		},
		{
			name: "required check failed",
			request: req(
				chk("unit-tests", release.StatusFailed, true),
				chk("terraform-validation", release.StatusPassed, true),
			),
			want: release.DecisionFail, findings: 1,
		},
		{
			name: "required check missing fails closed",
			request: req(
				chk("unit-tests", release.StatusPassed, true),
			),
			want: release.DecisionFail, findings: 1,
		},
		{
			name: "required check skipped fails closed",
			request: req(
				chk("unit-tests", release.StatusPassed, true),
				chk("terraform-validation", release.StatusSkipped, true),
			),
			want: release.DecisionFail, findings: 1,
		},
		{
			name: "policy-required check cannot be dodged with required=false",
			request: req(
				chk("unit-tests", release.StatusFailed, false),
				chk("terraform-validation", release.StatusPassed, true),
			),
			want: release.DecisionFail, findings: 1,
		},
		{
			name: "non-required failure warns",
			request: req(
				chk("unit-tests", release.StatusPassed, true),
				chk("terraform-validation", release.StatusPassed, true),
				chk("container-scan", release.StatusFailed, false),
			),
			want: release.DecisionWarn, findings: 1,
		},
		{
			name: "fail beats warn",
			request: req(
				chk("unit-tests", release.StatusFailed, true),
				chk("terraform-validation", release.StatusPassed, true),
				chk("container-scan", release.StatusFailed, false),
			),
			want: release.DecisionFail, findings: 2,
		},
		{
			name: "request-required extra check is enforced",
			request: req(
				chk("unit-tests", release.StatusPassed, true),
				chk("terraform-validation", release.StatusPassed, true),
				chk("k8s-manifests", release.StatusFailed, true),
			),
			want: release.DecisionFail, findings: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Evaluate(Default(), tt.request)
			if got.Decision != tt.want {
				t.Fatalf("decision: want %s, got %s (findings: %+v)", tt.want, got.Decision, got.Findings)
			}
			if len(got.Findings) != tt.findings {
				t.Fatalf("findings: want %d, got %d (%+v)", tt.findings, len(got.Findings), got.Findings)
			}
		})
	}
}

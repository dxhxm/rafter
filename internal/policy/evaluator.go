package policy

import (
	"fmt"
	"strings"

	"github.com/dxhxm/rafter/internal/release"
)

// Policy is the set of rules used to evaluate a release.
type Policy struct {
	Version        string   `yaml:"version" json:"version"`
	RequiredChecks []string `yaml:"required_checks" json:"required_checks"`
}

// Default returns the built-in policy. Day 03 loads this from policies/default.yaml.
func Default() Policy {
	return Policy{
		Version:        "default-v1",
		RequiredChecks: []string{"unit-tests", "terraform-validation"},
	}
}

// Evaluate applies the policy. Precedence: FAIL > WARN > PASS.
// It fails closed: a missing or skipped required check is a FAIL.
func Evaluate(p Policy, req release.Request) release.Result {
	byName := make(map[string]release.Check, len(req.Checks))
	for _, c := range req.Checks {
		byName[strings.TrimSpace(c.Name)] = c
	}

	// A check is required if the policy says so OR the request says so.
	required := make(map[string]bool)
	for _, name := range p.RequiredChecks {
		required[name] = true
	}
	for _, c := range req.Checks {
		if c.Required {
			required[strings.TrimSpace(c.Name)] = true
		}
	}

	findings := []release.Finding{}
	blocking := false

	// 1. Required checks: missing, failed or skipped all block the release.
	//    Iterate policy order first, then request-only checks, for stable output.
	for _, name := range orderedRequired(p, req, required) {
		c, found := byName[name]
		switch {
		case !found:
			blocking = true
			findings = append(findings, release.Finding{
				Check: name, Severity: "blocking",
				Message: fmt.Sprintf("required check %q is missing", name),
			})
		case c.Status == release.StatusFailed:
			blocking = true
			findings = append(findings, release.Finding{
				Check: name, Severity: "blocking",
				Message: fmt.Sprintf("required check %q failed", name),
			})
		case c.Status == release.StatusSkipped:
			blocking = true
			findings = append(findings, release.Finding{
				Check: name, Severity: "blocking",
				Message: fmt.Sprintf("required check %q was skipped", name),
			})
		}
	}

	// 2. Non-required checks that did not pass only produce warnings.
	warned := false
	for _, c := range req.Checks {
		name := strings.TrimSpace(c.Name)
		if required[name] || c.Status == release.StatusPassed {
			continue
		}
		warned = true
		findings = append(findings, release.Finding{
			Check: name, Severity: "warning",
			Message: fmt.Sprintf("non-blocking check %q is %s", name, c.Status),
		})
	}

	switch {
	case blocking:
		return release.Result{
			Decision: release.DecisionFail,
			Findings: findings,
			Message:  "One or more required checks did not pass.",
		}
	case warned:
		return release.Result{
			Decision: release.DecisionWarn,
			Findings: findings,
			Message:  "All required checks passed, but some non-blocking checks have findings.",
		}
	default:
		return release.Result{
			Decision: release.DecisionPass,
			Findings: findings,
			Message:  "All required checks passed.",
		}
	}
}

// orderedRequired lists policy-required checks first, then request-only ones.
func orderedRequired(p Policy, req release.Request, required map[string]bool) []string {
	var out []string
	seen := make(map[string]bool)
	for _, name := range p.RequiredChecks {
		out = append(out, name)
		seen[name] = true
	}
	for _, c := range req.Checks {
		name := strings.TrimSpace(c.Name)
		if required[name] && !seen[name] {
			out = append(out, name)
			seen[name] = true
		}
	}
	return out
}

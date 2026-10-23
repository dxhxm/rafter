package release

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	shaPattern  = regexp.MustCompile(`^[0-9a-fA-F]{40}$`)
	repoPattern = regexp.MustCompile(`^[A-Za-z0-9._-]+/[A-Za-z0-9._-]+$`)
)

const maxChecks = 100

// ValidationError lists every problem found in a request.
type ValidationError struct {
	Problems []string
}

func (e *ValidationError) Error() string {
	return "validation failed: " + strings.Join(e.Problems, "; ")
}

// Validate checks the request shape. It does NOT evaluate policy.
// It returns all problems at once so callers can fix them in one go.
func (r *Request) Validate() error {
	var problems []string

	if !repoPattern.MatchString(r.Repository) {
		problems = append(problems, `repository must look like "owner/name"`)
	}
	if !shaPattern.MatchString(r.CommitSHA) {
		problems = append(problems, "commit_sha must be a 40-character hex string")
	}
	if len(r.Checks) == 0 {
		problems = append(problems, "checks must contain at least one check")
	}
	if len(r.Checks) > maxChecks {
		problems = append(problems, fmt.Sprintf("checks must not contain more than %d entries", maxChecks))
	}

	seen := make(map[string]bool)
	for i, c := range r.Checks {
		name := strings.TrimSpace(c.Name)
		if name == "" {
			problems = append(problems, fmt.Sprintf("checks[%d].name is required", i))
		} else if seen[name] {
			problems = append(problems, fmt.Sprintf("checks[%d].name %q is duplicated", i, name))
		}
		seen[name] = true

		switch c.Status {
		case StatusPassed, StatusFailed, StatusSkipped:
		default:
			problems = append(problems,
				fmt.Sprintf("checks[%d].status %q is invalid: use passed, failed or skipped", i, c.Status))
		}
	}

	if len(problems) > 0 {
		return &ValidationError{Problems: problems}
	}
	return nil
}

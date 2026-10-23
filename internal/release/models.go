package release

import "time"

// Check statuses accepted by the API.
const (
	StatusPassed  = "passed"
	StatusFailed  = "failed"
	StatusSkipped = "skipped"
)

// Decisions Rafter can return.
const (
	DecisionPass = "PASS"
	DecisionWarn = "WARN"
	DecisionFail = "FAIL"
)

// Check is one validation result submitted by a pipeline.
type Check struct {
	Name     string `json:"name"`
	Status   string `json:"status"`
	Required bool   `json:"required"`
}

// Request is the body of POST /api/v1/releases.
type Request struct {
	Repository  string  `json:"repository"`
	CommitSHA   string  `json:"commit_sha"`
	ImageDigest string  `json:"image_digest,omitempty"`
	Checks      []Check `json:"checks"`
}

// Finding explains one reason behind a decision.
type Finding struct {
	Check    string `json:"check"`
	Severity string `json:"severity"` // "blocking" or "warning"
	Message  string `json:"message"`
}

// Result is what the policy engine returns.
type Result struct {
	Decision string    `json:"decision"`
	Findings []Finding `json:"findings"`
	Message  string    `json:"message"`
}

// Record is the evaluated release returned to the caller.
type Record struct {
	ID            string    `json:"release_id"`
	Repository    string    `json:"repository"`
	CommitSHA     string    `json:"commit_sha"`
	ImageDigest   string    `json:"image_digest,omitempty"`
	PolicyVersion string    `json:"policy_version"`
	Checks        []Check   `json:"checks"`
	Decision      string    `json:"decision"`
	Findings      []Finding `json:"findings"`
	Message       string    `json:"message"`
	CreatedAt     time.Time `json:"created_at"`
}

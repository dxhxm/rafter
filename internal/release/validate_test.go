package release

import (
	"errors"
	"strings"
	"testing"
)

const goodSHA = "0123456789abcdef0123456789abcdef01234567"

func validRequest() Request {
	return Request{
		Repository: "example/my-app",
		CommitSHA:  goodSHA,
		Checks: []Check{
			{Name: "unit-tests", Status: StatusPassed, Required: true},
		},
	}
}

func TestValidateAcceptsGoodRequest(t *testing.T) {
	r := validRequest()
	if err := r.Validate(); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestValidateRejectsBadInput(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Request)
		want   string
	}{
		{"missing repository", func(r *Request) { r.Repository = "" }, "repository"},
		{"bad repository format", func(r *Request) { r.Repository = "no-slash" }, "repository"},
		{"short sha", func(r *Request) { r.CommitSHA = "abc123" }, "commit_sha"},
		{"no checks", func(r *Request) { r.Checks = nil }, "at least one check"},
		{"empty check name", func(r *Request) { r.Checks[0].Name = "  " }, "name is required"},
		{"bad status", func(r *Request) { r.Checks[0].Status = "ok" }, "status"},
		{"duplicate check", func(r *Request) {
			r.Checks = append(r.Checks, Check{Name: "unit-tests", Status: StatusPassed})
		}, "duplicated"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := validRequest()
			tt.mutate(&r)

			err := r.Validate()
			var ve *ValidationError
			if !errors.As(err, &ve) {
				t.Fatalf("expected *ValidationError, got %v", err)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected error to mention %q, got %q", tt.want, err.Error())
			}
		})
	}
}

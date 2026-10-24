package policy

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writePolicy(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "policy.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write policy: %v", err)
	}
	return path
}

func TestLoadValidPolicy(t *testing.T) {
	path := writePolicy(t, "version: v9\nrequired_checks:\n  - a\n  -  b \n")

	p, err := Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Version != "v9" || !reflect.DeepEqual(p.RequiredChecks, []string{"a", "b"}) {
		t.Fatalf("unexpected policy: %+v", p)
	}
}

// Guards against policies/default.yaml drifting away from the built-in default.
func TestRepoDefaultPolicyIsValidAndMatchesBuiltIn(t *testing.T) {
	p, err := Load("../../policies/default.yaml")
	if err != nil {
		t.Fatalf("policies/default.yaml failed to load: %v", err)
	}
	if !reflect.DeepEqual(p, Default()) {
		t.Fatalf("policies/default.yaml %+v differs from Default() %+v", p, Default())
	}
}

func TestLoadRejectsBadPolicies(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{"unknown field", "version: v1\nrequired_checks: [a]\nextra: 1\n", "extra"},
		{"missing version", "required_checks: [a]\n", "version is required"},
		{"no required checks", "version: v1\nrequired_checks: []\n", "at least one"},
		{"empty check name", "version: v1\nrequired_checks: [\"  \"]\n", "is empty"},
		{"duplicate check", "version: v1\nrequired_checks: [a, a]\n", "more than once"},
		{"empty file", "", "parse policy file"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(writePolicy(t, tt.content))
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected error to mention %q, got %q", tt.want, err.Error())
			}
		})
	}
}

func TestLoadMissingFile(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "nope.yaml")); err == nil {
		t.Fatal("expected an error for a missing file")
	}
}

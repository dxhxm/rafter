package policy

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Load reads and validates a policy file. Unknown keys are rejected so a
// typo such as "requried_checks" fails at startup instead of silently
// producing a policy with no required checks.
func Load(path string) (Policy, error) {
	f, err := os.Open(path)
	if err != nil {
		return Policy{}, fmt.Errorf("open policy file: %w", err)
	}
	defer f.Close()

	dec := yaml.NewDecoder(f)
	dec.KnownFields(true)

	var p Policy
	if err := dec.Decode(&p); err != nil {
		return Policy{}, fmt.Errorf("parse policy file %s: %w", path, err)
	}
	if err := p.normalizeAndValidate(); err != nil {
		return Policy{}, fmt.Errorf("invalid policy file %s: %w", path, err)
	}
	return p, nil
}

func (p *Policy) normalizeAndValidate() error {
	p.Version = strings.TrimSpace(p.Version)
	if p.Version == "" {
		return fmt.Errorf("version is required")
	}
	if len(p.RequiredChecks) == 0 {
		return fmt.Errorf("required_checks must contain at least one check")
	}

	seen := make(map[string]bool, len(p.RequiredChecks))
	for i, name := range p.RequiredChecks {
		name = strings.TrimSpace(name)
		if name == "" {
			return fmt.Errorf("required_checks[%d] is empty", i)
		}
		if seen[name] {
			return fmt.Errorf("required_checks contains %q more than once", name)
		}
		seen[name] = true
		p.RequiredChecks[i] = name
	}
	return nil
}

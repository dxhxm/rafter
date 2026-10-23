package policy

import "github.com/dxhxm/rafter/internal/release"

// Engine adapts a Policy to the release.Evaluator interface.
type Engine struct {
	policy Policy
}

func NewEngine(p Policy) *Engine { return &Engine{policy: p} }

func (e *Engine) Evaluate(req release.Request) release.Result {
	return Evaluate(e.policy, req)
}

func (e *Engine) PolicyVersion() string { return e.policy.Version }

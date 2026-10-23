package release

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

// Evaluator turns a request into a decision. The policy package provides one.
// Defining the interface here keeps the release package free of imports from
// policy, which would otherwise create an import cycle.
type Evaluator interface {
	Evaluate(req Request) Result
	PolicyVersion() string
}

// Service holds the release use case.
type Service struct {
	evaluator Evaluator
	now       func() time.Time
}

func NewService(e Evaluator) *Service {
	return &Service{evaluator: e, now: time.Now}
}

// Submit validates and evaluates a release, then builds the record.
// Persistence is added on Day 03.
func (s *Service) Submit(req Request) (Record, error) {
	if err := req.Validate(); err != nil {
		return Record{}, err
	}

	res := s.evaluator.Evaluate(req)

	id, err := newID()
	if err != nil {
		return Record{}, fmt.Errorf("generate release id: %w", err)
	}

	return Record{
		ID:            id,
		Repository:    req.Repository,
		CommitSHA:     req.CommitSHA,
		ImageDigest:   req.ImageDigest,
		PolicyVersion: s.evaluator.PolicyVersion(),
		Checks:        req.Checks,
		Decision:      res.Decision,
		Findings:      res.Findings,
		Message:       res.Message,
		CreatedAt:     s.now().UTC(),
	}, nil
}

// newID returns an ID like "rel-3f9a1c2b7d4e".
func newID() (string, error) {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "rel-" + hex.EncodeToString(b), nil
}

package release

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

// Evaluator turns a request into a decision. The policy package provides one.
type Evaluator interface {
	Evaluate(req Request) Result
	PolicyVersion() string
}

// Service holds the release use cases.
type Service struct {
	evaluator Evaluator
	store     Store
	now       func() time.Time
}

func NewService(e Evaluator, s Store) *Service {
	return &Service{evaluator: e, store: s, now: time.Now}
}

// Submit validates, evaluates and persists a release.
// If the record cannot be saved, the call fails: Rafter never returns a
// decision that is not in its audit history.
func (s *Service) Submit(ctx context.Context, req Request) (Record, error) {
	if err := req.Validate(); err != nil {
		return Record{}, err
	}

	res := s.evaluator.Evaluate(req)

	id, err := newID()
	if err != nil {
		return Record{}, fmt.Errorf("generate release id: %w", err)
	}

	rec := Record{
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
	}

	if err := s.store.Save(ctx, rec); err != nil {
		return Record{}, fmt.Errorf("save release: %w", err)
	}
	return rec, nil
}

// Get returns one stored release, or ErrNotFound.
func (s *Service) Get(ctx context.Context, id string) (Record, error) {
	return s.store.Get(ctx, id)
}

// List returns the most recent releases, newest first.
func (s *Service) List(ctx context.Context, limit int) ([]Record, error) {
	return s.store.List(ctx, limit)
}

// newID returns an ID like "rel-3f9a1c2b7d4e".
func newID() (string, error) {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "rel-" + hex.EncodeToString(b), nil
}

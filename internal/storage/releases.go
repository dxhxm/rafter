package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/dxhxm/rafter/internal/release"
)

const selectColumns = `id, repository, commit_sha, image_digest, policy_version,
	decision, message, checks_json, findings_json, created_at`

// Save inserts a release record. IDs are unique, so a duplicate ID is an error.
func (s *SQLite) Save(ctx context.Context, rec release.Record) error {
	if rec.Checks == nil {
		rec.Checks = []release.Check{}
	}
	if rec.Findings == nil {
		rec.Findings = []release.Finding{}
	}

	checks, err := json.Marshal(rec.Checks)
	if err != nil {
		return fmt.Errorf("encode checks: %w", err)
	}
	findings, err := json.Marshal(rec.Findings)
	if err != nil {
		return fmt.Errorf("encode findings: %w", err)
	}

	_, err = s.db.ExecContext(ctx,
		`INSERT INTO releases
			(id, repository, commit_sha, image_digest, policy_version,
			 decision, message, checks_json, findings_json, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		rec.ID, rec.Repository, rec.CommitSHA, rec.ImageDigest, rec.PolicyVersion,
		rec.Decision, rec.Message, string(checks), string(findings), rec.CreatedAt.UnixNano(),
	)
	if err != nil {
		return fmt.Errorf("insert release: %w", err)
	}
	return nil
}

// Get returns one release by ID, or release.ErrNotFound.
func (s *SQLite) Get(ctx context.Context, id string) (release.Record, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT `+selectColumns+` FROM releases WHERE id = ?`, id)

	rec, err := scanRecord(row)
	if errors.Is(err, sql.ErrNoRows) {
		return release.Record{}, release.ErrNotFound
	}
	if err != nil {
		return release.Record{}, fmt.Errorf("get release: %w", err)
	}
	return rec, nil
}

// List returns up to limit releases, newest first.
func (s *SQLite) List(ctx context.Context, limit int) ([]release.Record, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+selectColumns+` FROM releases
		 ORDER BY created_at DESC, rowid DESC LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("list releases: %w", err)
	}
	defer rows.Close()

	recs := []release.Record{} // non-nil so JSON renders [] instead of null
	for rows.Next() {
		rec, err := scanRecord(rows)
		if err != nil {
			return nil, fmt.Errorf("scan release: %w", err)
		}
		recs = append(recs, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list releases: %w", err)
	}
	return recs, nil
}

// rowScanner is satisfied by both *sql.Row and *sql.Rows.
type rowScanner interface {
	Scan(dest ...any) error
}

func scanRecord(row rowScanner) (release.Record, error) {
	var (
		rec          release.Record
		checksJSON   string
		findingsJSON string
		createdAt    int64
	)
	if err := row.Scan(
		&rec.ID, &rec.Repository, &rec.CommitSHA, &rec.ImageDigest, &rec.PolicyVersion,
		&rec.Decision, &rec.Message, &checksJSON, &findingsJSON, &createdAt,
	); err != nil {
		return release.Record{}, err
	}
	if err := json.Unmarshal([]byte(checksJSON), &rec.Checks); err != nil {
		return release.Record{}, fmt.Errorf("decode checks: %w", err)
	}
	if err := json.Unmarshal([]byte(findingsJSON), &rec.Findings); err != nil {
		return release.Record{}, fmt.Errorf("decode findings: %w", err)
	}
	rec.CreatedAt = time.Unix(0, createdAt).UTC()
	return rec, nil
}

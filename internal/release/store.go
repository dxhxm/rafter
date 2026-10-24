package release

import (
	"context"
	"errors"
)

// ErrNotFound is returned when a release ID does not exist.
var ErrNotFound = errors.New("release not found")

// Store is what the release service needs from persistence. It is defined
// here, where it is used, so this package never imports the storage package.
type Store interface {
	Save(ctx context.Context, rec Record) error
	Get(ctx context.Context, id string) (Record, error)
	List(ctx context.Context, limit int) ([]Record, error)
}

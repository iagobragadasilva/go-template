package notes

import "context"

// Repository is what the service needs from storage, and nothing more. The
// service depends on this interface, not on SQLite: a test can hand it a fake
// kept in memory, and another database is one more implementation.
type Repository interface {
	// Create stores n and fills n.ID.
	Create(ctx context.Context, n *Note) error
	// List returns every note, newest first.
	List(ctx context.Context) ([]Note, error)
	// Get returns one note, or ErrNotFound.
	Get(ctx context.Context, id int64) (*Note, error)
	// Delete removes one note, or returns ErrNotFound.
	Delete(ctx context.Context, id int64) error
}

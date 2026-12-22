package notes

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/uptrace/bun"
)

// SQLiteRepository is the Repository on SQLite. It is the only file of the
// package that knows bun exists.
type SQLiteRepository struct {
	db *bun.DB
}

// NewSQLiteRepository returns a Repository that uses db.
func NewSQLiteRepository(db *bun.DB) *SQLiteRepository {
	return &SQLiteRepository{db: db}
}

// The compiler checks here that the type really implements the interface.
var _ Repository = (*SQLiteRepository)(nil)

// row is a note as the table stores it. The bun tags say how each field maps
// to a column. It is separate from Note so that a change to the table and a
// change to the API do not have to happen together.
type row struct {
	bun.BaseModel `bun:"table:notes"`

	ID        int64     `bun:",pk,autoincrement"`
	Text      string    `bun:",notnull"`
	CreatedAt time.Time `bun:",notnull"`
}

func (r row) note() Note { return Note{ID: r.ID, Text: r.Text, CreatedAt: r.CreatedAt} }

// Create implements Repository.
func (s *SQLiteRepository) Create(ctx context.Context, n *Note) error {
	r := &row{Text: n.Text, CreatedAt: n.CreatedAt}
	// INSERT INTO notes (text, created_at) VALUES (?, ?); bun fills r.ID.
	if _, err := s.db.NewInsert().Model(r).Exec(ctx); err != nil {
		return err
	}
	n.ID = r.ID
	return nil
}

// List implements Repository.
func (s *SQLiteRepository) List(ctx context.Context) ([]Note, error) {
	var rows []row
	// SELECT * FROM notes ORDER BY id DESC
	if err := s.db.NewSelect().Model(&rows).Order("id DESC").Scan(ctx); err != nil {
		return nil, err
	}
	notes := make([]Note, len(rows)) // never nil, so the API answers [] and not null
	for i, r := range rows {
		notes[i] = r.note()
	}
	return notes, nil
}

// Get implements Repository.
func (s *SQLiteRepository) Get(ctx context.Context, id int64) (*Note, error) {
	r := new(row)
	// SELECT * FROM notes WHERE id = ?   (the ? keeps the value out of the SQL text)
	err := s.db.NewSelect().Model(r).Where("id = ?", id).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	n := r.note()
	return &n, nil
}

// Delete implements Repository.
func (s *SQLiteRepository) Delete(ctx context.Context, id int64) error {
	// DELETE FROM notes WHERE id = ?
	res, err := s.db.NewDelete().Model((*row)(nil)).Where("id = ?", id).Exec(ctx)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

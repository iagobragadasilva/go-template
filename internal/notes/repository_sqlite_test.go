package notes

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/iagobragadasilva/go-template/internal/database"
)

// The real thing: a SQLite file in a temporary folder, with the migrations.
func TestSQLiteRepository(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open("file:" + filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := database.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	repo := NewSQLiteRepository(db)

	if notes, err := repo.List(ctx); err != nil || notes == nil || len(notes) != 0 {
		t.Fatalf("an empty list should be [] and not nil: %v, %v", notes, err)
	}
	now := time.Now().UTC().Truncate(time.Millisecond)
	first := &Note{Text: "first", CreatedAt: now}
	second := &Note{Text: "second", CreatedAt: now}
	if err := repo.Create(ctx, first); err != nil || first.ID == 0 {
		t.Fatalf("create should fill the id: %+v, %v", first, err)
	}
	if err := repo.Create(ctx, second); err != nil {
		t.Fatal(err)
	}

	notes, err := repo.List(ctx)
	if err != nil || len(notes) != 2 || notes[0].ID != second.ID {
		t.Fatalf("list should be newest first: %+v, %v", notes, err)
	}
	got, err := repo.Get(ctx, first.ID)
	if err != nil || got.Text != "first" || !got.CreatedAt.Equal(first.CreatedAt) {
		t.Fatalf("get: %+v, %v", got, err)
	}
	if err := repo.Delete(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Get(ctx, first.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("get after delete: %v", err)
	}
	if err := repo.Delete(ctx, first.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("delete twice: %v", err)
	}
}

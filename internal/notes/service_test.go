package notes

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// fakeRepository keeps notes in memory. Because the service depends on the
// Repository interface, its rules are tested here without any database.
type fakeRepository struct {
	notes []Note
	next  int64
}

func (f *fakeRepository) Create(_ context.Context, n *Note) error {
	f.next++
	n.ID = f.next
	f.notes = append([]Note{*n}, f.notes...)
	return nil
}

func (f *fakeRepository) List(context.Context) ([]Note, error) { return f.notes, nil }

func (f *fakeRepository) Get(_ context.Context, id int64) (*Note, error) {
	for _, n := range f.notes {
		if n.ID == id {
			return &n, nil
		}
	}
	return nil, ErrNotFound
}

func (f *fakeRepository) Delete(_ context.Context, id int64) error {
	for i, n := range f.notes {
		if n.ID == id {
			f.notes = append(f.notes[:i], f.notes[i+1:]...)
			return nil
		}
	}
	return ErrNotFound
}

func TestServiceCreate(t *testing.T) {
	ctx := context.Background()
	repo := &fakeRepository{}
	s := NewService(repo)

	n, err := s.Create(ctx, "  hello  ")
	if err != nil || n.ID != 1 || n.Text != "hello" || n.CreatedAt.IsZero() {
		t.Fatalf("create should trim and fill id and time: %+v, %v", n, err)
	}
	// The limit counts characters, not bytes: 2000 accented letters fit.
	if _, err := s.Create(ctx, strings.Repeat("é", MaxTextLength)); err != nil {
		t.Fatalf("a text at the limit should be accepted: %v", err)
	}

	for name, text := range map[string]string{
		"empty":    "",
		"spaces":   "   \n\t ",
		"too long": strings.Repeat("a", MaxTextLength+1),
	} {
		if _, err := s.Create(ctx, text); !errors.Is(err, ErrInvalidText) {
			t.Errorf("%s: got %v, want ErrInvalidText", name, err)
		}
	}
	if len(repo.notes) != 2 {
		t.Fatalf("an invalid note must not reach the repository: %d stored", len(repo.notes))
	}
}

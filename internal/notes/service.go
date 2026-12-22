package notes

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"
)

// Service holds the rules about notes. Whoever calls it (the HTTP handler
// today, a command or a scheduled job tomorrow) gets the same rules.
type Service struct {
	repo Repository
}

// NewService returns a Service that stores notes in repo.
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// Create validates the text and stores a new note.
func (s *Service) Create(ctx context.Context, text string) (*Note, error) {
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > MaxTextLength {
		return nil, ErrInvalidText
	}
	// The database keeps less precision than the clock gives. Rounding here
	// makes the note returned now equal to the one read back later.
	n := &Note{Text: text, CreatedAt: time.Now().UTC().Truncate(time.Millisecond)}
	if err := s.repo.Create(ctx, n); err != nil {
		return nil, err
	}
	return n, nil
}

// List returns every note, newest first.
func (s *Service) List(ctx context.Context) ([]Note, error) {
	return s.repo.List(ctx)
}

// Get returns one note, or ErrNotFound.
func (s *Service) Get(ctx context.Context, id int64) (*Note, error) {
	return s.repo.Get(ctx, id)
}

// Delete removes one note, or returns ErrNotFound.
func (s *Service) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

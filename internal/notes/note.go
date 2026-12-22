// Package notes is the example of this template: one subject, complete, from
// the HTTP route down to the table. Copy the package for your own subjects,
// then delete it together with its migration and the page that lists notes.
//
// The files, from the outside in:
//
//	handler.go            HTTP: reads the request, writes the answer
//	service.go            the rules: what a valid note is
//	repository.go         what the service needs from storage (an interface)
//	repository_sqlite.go  that interface on SQLite, with bun
//
// Each one receives the next through its constructor (see cmd/serve.go), so
// none of them builds its own dependencies and each can be tested alone.
package notes

import (
	"errors"
	"time"
)

// MaxTextLength is the longest text a note may have, in characters.
const MaxTextLength = 2000

var (
	// ErrNotFound means there is no note with that id.
	ErrNotFound = errors.New("note not found")
	// ErrInvalidText means the text is empty or too long.
	ErrInvalidText = errors.New("text must have between 1 and 2000 characters")
)

// Note is a note as the program sees it. It says nothing about HTTP or SQL
// beyond the names its fields take in JSON.
type Note struct {
	ID        int64     `json:"id"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

// Package api is the router of the REST API, mounted by the server at
// /api/v1. It owns no subject: each one (see the notes package) arrives
// already built and is hung on a path here.
//
// To add a subject: a field in Deps and one r.Mount line in New.
package api

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/iagobragadasilva/go-template/internal/httpjson"
	"github.com/iagobragadasilva/go-template/internal/notes"
)

// Deps is everything the API is given. Nothing is created in this package.
type Deps struct {
	Log     *slog.Logger
	Version string
	// Ping reports whether the database answers, for the health route.
	Ping func(context.Context) error

	Notes *notes.Handler
}

// New returns the handler for everything under /api/v1.
func New(d Deps) http.Handler {
	r := chi.NewRouter()
	r.NotFound(NotFound)
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		httpjson.Error(w, http.StatusMethodNotAllowed, "method_not_allowed", r.Method+" is not allowed on "+r.URL.Path)
	})

	r.Get("/health", d.health)
	r.Mount("/notes", d.Notes.Routes())
	return r
}

// NotFound answers an unknown API path. It is JSON, never the web page: a
// typo in a route must not look like a success to the caller.
func NotFound(w http.ResponseWriter, r *http.Request) {
	httpjson.Error(w, http.StatusNotFound, "not_found", "no route for "+r.Method+" "+r.URL.Path)
}

func (d Deps) health(w http.ResponseWriter, r *http.Request) {
	if err := d.Ping(r.Context()); err != nil {
		d.Log.Error("health: database", "error", err)
		httpjson.Write(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable", "version": d.Version})
		return
	}
	httpjson.Write(w, http.StatusOK, map[string]string{"status": "ok", "version": d.Version})
}

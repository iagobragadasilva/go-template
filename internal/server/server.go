// Package server puts the two halves on one address: the API under /api/v1
// and the web front end everywhere else.
package server

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/iagobragadasilva/go-template/internal/api"
	"github.com/iagobragadasilva/go-template/internal/config"
)

// Server is the HTTP server.
type Server struct {
	http *http.Server
	log  *slog.Logger
}

// New wires the routes. v1 handles /api/v1/*, site handles the rest.
func New(cfg *config.Config, log *slog.Logger, v1, site http.Handler) *Server {
	r := chi.NewRouter()
	// Middlewares run on every request, in this order.
	r.Use(middleware.RequestID) // a number for each request, to follow it in the log
	r.Use(requestLog(log))      // one log line per request
	r.Use(middleware.Recoverer) // a panic becomes a 500 instead of killing the server

	r.Route("/api", func(r chi.Router) {
		// Anything under /api that is not a known version is an API error,
		// not a page.
		r.NotFound(api.NotFound)
		r.Mount("/v1", v1)
	})
	r.NotFound(site.ServeHTTP)
	r.MethodNotAllowed(site.ServeHTTP)

	return &Server{
		log: log,
		http: &http.Server{
			Addr:              net.JoinHostPort(cfg.Address, strconv.Itoa(cfg.Port)),
			Handler:           r,
			ReadHeaderTimeout: 10 * time.Second,
			IdleTimeout:       2 * time.Minute,
		},
	}
}

// Handler is the whole site, for tests.
func (s *Server) Handler() http.Handler { return s.http.Handler }

// Run serves until ctx is cancelled, then stops taking new requests and gives
// the ones in flight up to 15 seconds to finish.
func (s *Server) Run(ctx context.Context) error {
	failed := make(chan error, 1)
	go func() { failed <- s.http.ListenAndServe() }()
	s.log.Info("server listening", "url", "http://"+s.http.Addr)

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	s.log.Info("shutting down")
	wait, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := s.http.Shutdown(wait); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// requestLog writes one line per request once it is answered.
func requestLog(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(ww, r)
			level := slog.LevelInfo
			if ww.Status() >= 500 {
				level = slog.LevelError
			}
			log.Log(r.Context(), level, "request",
				"method", r.Method, "path", r.URL.Path, "status", ww.Status(),
				"bytes", ww.BytesWritten(), "ms", time.Since(start).Milliseconds(),
				"id", middleware.GetReqID(r.Context()))
		})
	}
}

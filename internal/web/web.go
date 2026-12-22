// Package web serves the SvelteKit front end, which is compiled into the
// binary: `make build` writes it to dist/ and the line below embeds it.
package web

import (
	"embed"
	"errors"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed all:dist
var dist embed.FS

// Files is the embedded front end.
func Files() fs.FS {
	sub, _ := fs.Sub(dist, "dist")
	return sub
}

// ErrNotBuilt means dist/ holds no front end yet.
var ErrNotBuilt = errors.New("the web front end is not built: run `make build`")

// Placeholder answers in place of the front end when it is not built, which
// is normal in development: there the page comes from Vite (`make dev`).
func Placeholder() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "The web front end is not built into this binary.\n"+
			"In development open the Vite address printed by `make dev`; for the real thing run `make build`.",
			http.StatusNotFound)
	})
}

// Handler serves a single-page app from files: a path that is a file gets
// that file, anything else gets index.html, because the page itself decides
// what to show for an address like /settings.
func Handler(files fs.FS) (http.Handler, error) {
	if _, err := fs.Stat(files, "index.html"); err != nil {
		return nil, ErrNotBuilt
	}
	server := http.FileServerFS(files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if info, err := fs.Stat(files, name); name != "" && name != "index.html" && err == nil && !info.IsDir() {
			// SvelteKit names these files after their content, so a browser
			// may keep them for good; anything else is checked every time.
			if strings.HasPrefix(name, "_app/immutable/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			} else {
				w.Header().Set("Cache-Control", "no-cache")
			}
			server.ServeHTTP(w, r)
			return
		}
		// A missing file with an extension is a real 404 (a broken image must
		// not answer with the page's HTML).
		if path.Ext(name) != "" && name != "index.html" {
			http.NotFound(w, r)
			return
		}
		// index.html is never cached: it is what points at the new files
		// after an update.
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFileFS(w, r, files, "index.html")
	}), nil
}

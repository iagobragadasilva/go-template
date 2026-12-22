package server

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/iagobragadasilva/go-template/internal/api"
	"github.com/iagobragadasilva/go-template/internal/config"
	"github.com/iagobragadasilva/go-template/internal/database"
	"github.com/iagobragadasilva/go-template/internal/notes"
	"github.com/iagobragadasilva/go-template/internal/web"
)

// site starts the whole thing (real database, real routes, a fake front end)
// and returns its address.
func site(t *testing.T) string {
	t.Helper()
	db, err := database.Open("file:" + filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := database.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	front, err := web.Handler(fstest.MapFS{
		"index.html":            {Data: []byte("<html>the page</html>")},
		"robots.txt":            {Data: []byte("User-agent: *")},
		"_app/immutable/app.js": {Data: []byte("console.log(1)")},
	})
	if err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	v1 := api.New(api.Deps{
		Log:     log,
		Version: "test",
		Ping:    db.PingContext,
		Notes:   notes.NewHandler(notes.NewService(notes.NewSQLiteRepository(db)), log),
	})
	srv := httptest.NewServer(New(&config.Config{Address: "127.0.0.1", Port: 8080}, log, v1, front).Handler())
	t.Cleanup(srv.Close)
	return srv.URL
}

func do(t *testing.T, method, url, body string) (int, http.Header, string) {
	t.Helper()
	req, _ := http.NewRequest(method, url, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, res.Header, string(b)
}

// The split this template promises: /api/v1 is the API, the rest is the page.
func TestAPIAndPageShareTheAddress(t *testing.T) {
	base := site(t)

	status, hdr, body := do(t, "GET", base+"/api/v1/health", "")
	if status != 200 || !strings.Contains(body, `"status":"ok"`) || hdr.Get("Content-Type") != "application/json" {
		t.Fatalf("health: %d %q %q", status, hdr.Get("Content-Type"), body)
	}

	for _, path := range []string{"/", "/settings", "/a/deep/page"} {
		status, hdr, body := do(t, "GET", base+path, "")
		if status != 200 || body != "<html>the page</html>" || hdr.Get("Cache-Control") != "no-cache" {
			t.Errorf("%s should be the page, never cached: %d %q %q", path, status, hdr.Get("Cache-Control"), body)
		}
	}

	status, hdr, body = do(t, "GET", base+"/_app/immutable/app.js", "")
	if status != 200 || body != "console.log(1)" || !strings.Contains(hdr.Get("Cache-Control"), "immutable") {
		t.Fatalf("hashed asset should be cached for good: %d %q", status, hdr.Get("Cache-Control"))
	}
	if status, _, _ := do(t, "GET", base+"/missing.png", ""); status != 404 {
		t.Fatalf("a missing file should be 404, not the page: %d", status)
	}

	// An unknown API path is an API error, never the page.
	for _, path := range []string{"/api/v1/nope", "/api/v2/health", "/api/"} {
		status, hdr, body := do(t, "GET", base+path, "")
		if status != 404 || hdr.Get("Content-Type") != "application/json" || !strings.Contains(body, `"code":"not_found"`) {
			t.Errorf("%s: %d %q %q", path, status, hdr.Get("Content-Type"), body)
		}
	}
	if status, _, body := do(t, "PUT", base+"/api/v1/health", ""); status != 405 || !strings.Contains(body, "method_not_allowed") {
		t.Fatalf("wrong method: %d %q", status, body)
	}
}

func TestNotesThroughTheAPI(t *testing.T) {
	base := site(t) + "/api/v1/notes"

	if status, _, body := do(t, "GET", base, ""); status != 200 || strings.TrimSpace(body) != "[]" {
		t.Fatalf("empty list: %d %q", status, body)
	}
	status, _, body := do(t, "POST", base, `{"text":"  hello  "}`)
	var note struct {
		ID   int64  `json:"id"`
		Text string `json:"text"`
	}
	if err := json.Unmarshal([]byte(body), &note); err != nil || status != 201 || note.ID == 0 || note.Text != "hello" {
		t.Fatalf("create: %d %q", status, body)
	}
	if status, _, body := do(t, "GET", base+"/1", ""); status != 200 || !strings.Contains(body, `"text":"hello"`) {
		t.Fatalf("get: %d %q", status, body)
	}

	for name, c := range map[string]struct {
		method, path, body string
		status             int
		code               string
	}{
		"empty text":    {"POST", "", `{"text":"   "}`, 422, "invalid_text"},
		"not JSON":      {"POST", "", `text=hello`, 400, "invalid_body"},
		"unknown field": {"POST", "", `{"text":"a","admin":true}`, 400, "invalid_body"},
		"bad id":        {"GET", "/abc", "", 400, "invalid_id"},
		"missing":       {"GET", "/999", "", 404, "not_found"},
		"unknown path":  {"GET", "/1/extra", "", 404, "not_found"},
		"wrong method":  {"PUT", "/1", "", 405, "method_not_allowed"},
	} {
		status, _, body := do(t, c.method, base+c.path, c.body)
		if status != c.status || !strings.Contains(body, `"code":"`+c.code+`"`) {
			t.Errorf("%s: got %d %q, want %d %s", name, status, body, c.status, c.code)
		}
	}

	if status, _, _ := do(t, "DELETE", base+"/1", ""); status != 204 {
		t.Fatalf("delete: %d", status)
	}
	if status, _, _ := do(t, "DELETE", base+"/1", ""); status != 404 {
		t.Fatalf("delete twice: %d", status)
	}
}

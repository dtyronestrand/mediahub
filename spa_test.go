package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSPAHandler(t *testing.T) {
	folder := t.TempDir()
	writeFile := func(name, content string) {
		t.Helper()
		fullPath := filepath.Join(folder, name)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatalf("creating folder: %v", err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
			t.Fatalf("writing %s: %v", name, err)
		}
	}
	writeFile("index.html", "<div id=app></div>")
	writeFile("assets/app.js", "console.log('app')")

	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantBody   string
	}{
		{name: "root serves index", path: "/", wantStatus: http.StatusOK, wantBody: "<div id=app></div>"},
		{name: "page route serves index", path: "/tv", wantStatus: http.StatusOK, wantBody: "<div id=app></div>"},
		{name: "nested page route serves index", path: "/movies/603", wantStatus: http.StatusOK, wantBody: "<div id=app></div>"},
		{name: "existing asset is served", path: "/assets/app.js", wantStatus: http.StatusOK, wantBody: "console.log('app')"},
		{name: "missing asset is a 404", path: "/assets/missing.js", wantStatus: http.StatusNotFound, wantBody: "404 page not found"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, test.path, nil)
			rec := httptest.NewRecorder()

			spaHandler(folder).ServeHTTP(rec, req)

			if rec.Code != test.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, test.wantStatus)
			}
			if !strings.Contains(rec.Body.String(), test.wantBody) {
				t.Errorf("body = %q, want it to contain %q", rec.Body.String(), test.wantBody)
			}
		})
	}
}

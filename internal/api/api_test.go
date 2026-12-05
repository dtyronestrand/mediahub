package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/dtyronestrand/mediahub/internal/library"
)

func openTestLibrary(t *testing.T) *library.Library {
	t.Helper()
	lib, err := library.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("library.Open() error = %v", err)
	}
	t.Cleanup(func() {
		if err := lib.Close(); err != nil {
			t.Errorf("lib.Close() error = %v", err)
		}
	})
	return lib
}

func TestListMovies(t *testing.T) {
	lib := openTestLibrary(t)

	movies := []library.Movie{
		{
			TMDBID:    603,
			Title:     "The Matrix",
			Year:      1999,
			AddedOn:   time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC),
			Monitored: true,
		},
		{
			TMDBID:    329865,
			Title:     "Arrival",
			Year:      2016,
			AddedOn:   time.Date(2025, 4, 20, 14, 0, 0, 0, time.UTC),
			Monitored: false,
		},
	}
	for _, m := range movies {
		if err := lib.Add(m); err != nil {
			t.Fatalf("lib.Add(%q) error = %v", m.Title, err)
		}
	}

	server := NewServer(lib)
	req := httptest.NewRequest(http.MethodGet, "/api/movies", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/json")
	}

	var got []movieResponse
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decoding response: %v", err)
	}

	want := []movieResponse{
		{
			ID:        329865,
			Title:     "Arrival",
			Year:      2016,
			AddedOn:   "2025-04-20",
			Monitored: false,
		},
		{
			ID:        603,
			Title:     "The Matrix",
			Year:      1999,
			AddedOn:   "2025-03-15",
			Monitored: true,
		},
	}
	if !slices.Equal(got, want) {
		t.Errorf("GET /api/movies = %+v, want %+v", got, want)
	}
}

func TestListMoviesEmpty(t *testing.T) {
	lib := openTestLibrary(t)
	server := NewServer(lib)

	req := httptest.NewRequest(http.MethodGet, "/api/movies", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/json")
	}

	if body := strings.TrimSpace(rec.Body.String()); body != "[]" {
		t.Errorf("body = %q, want %q", body, "[]")
	}
}

package main

import (
	"bytes"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/dtyronestrand/mediahub/internal/indexer"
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

func TestCmdList(t *testing.T) {
	t.Run("empty library", func(t *testing.T) {
		lib := openTestLibrary(t)
		var out bytes.Buffer

		if err := cmdList(&out, lib); err != nil {
			t.Fatalf("cmdList() error = %v", err)
		}

		want := "No movies in the library.\n"
		if got := out.String(); got != want {
			t.Errorf("cmdList() output = %q, want %q", got, want)
		}
	})

	t.Run("one movie", func(t *testing.T) {
		lib := openTestLibrary(t)
		addedOn := time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC)
		if err := lib.Add(library.Movie{
			TMDBID:    603,
			Title:     "The Matrix",
			Year:      1999,
			AddedOn:   addedOn,
			Monitored: true,
		}); err != nil {
			t.Fatalf("lib.Add() error = %v", err)
		}

		var out bytes.Buffer
		if err := cmdList(&out, lib); err != nil {
			t.Fatalf("cmdList() error = %v", err)
		}

		want := "Movie: The Matrix (1999), TMDB ID: 603, Added: 2025-03-15T10:30:00Z, Monitored: true\n"
		if got := out.String(); got != want {
			t.Errorf("cmdList() output = %q, want %q", got, want)
		}
	})
}

func TestCmdRemove(t *testing.T) {
	t.Run("removes an existing movie", func(t *testing.T) {
		lib := openTestLibrary(t)
		if err := lib.Add(library.Movie{
			TMDBID:    603,
			Title:     "The Matrix",
			Year:      1999,
			AddedOn:   time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC),
			Monitored: true,
		}); err != nil {
			t.Fatalf("lib.Add() error = %v", err)
		}

		var out bytes.Buffer
		if err := cmdRemove(&out, lib, 603); err != nil {
			t.Fatalf("cmdRemove() error = %v", err)
		}

		want := "Removed movie with TMDB ID: 603\n"
		if got := out.String(); got != want {
			t.Errorf("cmdRemove() output = %q, want %q", got, want)
		}

		if _, err := lib.Get(603); !errors.Is(err, library.ErrMovieNotFound) {
			t.Errorf("lib.Get(603) error = %v, want %v", err, library.ErrMovieNotFound)
		}
	})

	t.Run("nonexistent ID", func(t *testing.T) {
		lib := openTestLibrary(t)
		if err := lib.Add(library.Movie{
			TMDBID:    603,
			Title:     "The Matrix",
			Year:      1999,
			AddedOn:   time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC),
			Monitored: true,
		}); err != nil {
			t.Fatalf("lib.Add() error = %v", err)
		}

		var out bytes.Buffer
		err := cmdRemove(&out, lib, 99999)
		if err == nil {
			t.Fatal("cmdRemove() succeeded, want error")
		}

		wantErr := "movie 99999 not found in library"
		if err.Error() != wantErr {
			t.Errorf("cmdRemove() error = %q, want %q", err.Error(), wantErr)
		}
		if got := out.String(); got != "" {
			t.Errorf("cmdRemove() output = %q, want empty", got)
		}

		if _, err := lib.Get(603); err != nil {
			t.Errorf("existing movie should remain in library, lib.Get(603) error = %v", err)
		}
	})
}

type stubReleaseSearcher struct {
	results   []indexer.SearchResult
	err       error
	calls     int
	lastQuery string
}

func (s *stubReleaseSearcher) Search(query string) ([]indexer.SearchResult, error) {
	s.calls++
	s.lastQuery = query
	if s.err != nil {
		return nil, s.err
	}
	return s.results, nil
}

func TestCmdReleases(t *testing.T) {
	t.Run("prints formatted releases", func(t *testing.T) {
		lib := openTestLibrary(t)
		if err := lib.Add(library.Movie{
			TMDBID:    603,
			Title:     "The Matrix",
			Year:      1999,
			AddedOn:   time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC),
			Monitored: true,
		}); err != nil {
			t.Fatalf("lib.Add() error = %v", err)
		}

		searcher := &stubReleaseSearcher{
			results: []indexer.SearchResult{
				{
					Title:     "The.Matrix.1999.1080p.BluRay.x264-SPARKS",
					SizeBytes: 8 * 1024 * 1024 * 1024,
					Seeders:   42,
				},
			},
		}

		var out bytes.Buffer
		if err := cmdReleases(&out, lib, searcher, 603); err != nil {
			t.Fatalf("cmdReleases() error = %v", err)
		}

		if searcher.calls != 1 {
			t.Errorf("searcher.Search calls = %d, want 1", searcher.calls)
		}
		if searcher.lastQuery != "The Matrix 1999" {
			t.Errorf("searcher.Search query = %q, want %q", searcher.lastQuery, "The Matrix 1999")
		}

		want := "The.Matrix.1999.1080p.BluRay.x264-SPARKS | 1080p | BluRay | H.264 | 8.0 GB | 42 seeders\n"
		if got := out.String(); got != want {
			t.Errorf("cmdReleases() output = %q, want %q", got, want)
		}
	})

	t.Run("no releases found", func(t *testing.T) {
		lib := openTestLibrary(t)
		if err := lib.Add(library.Movie{
			TMDBID:    603,
			Title:     "The Matrix",
			Year:      1999,
			AddedOn:   time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC),
			Monitored: true,
		}); err != nil {
			t.Fatalf("lib.Add() error = %v", err)
		}

		searcher := &stubReleaseSearcher{}
		var out bytes.Buffer
		if err := cmdReleases(&out, lib, searcher, 603); err != nil {
			t.Fatalf("cmdReleases() error = %v", err)
		}

		want := "No releases found for The Matrix (1999).\n"
		if got := out.String(); got != want {
			t.Errorf("cmdReleases() output = %q, want %q", got, want)
		}
	})

	t.Run("movie not in library", func(t *testing.T) {
		lib := openTestLibrary(t)
		searcher := &stubReleaseSearcher{}
		var out bytes.Buffer

		err := cmdReleases(&out, lib, searcher, 99999)
		if err == nil {
			t.Fatal("cmdReleases() succeeded, want error")
		}

		wantErr := "movie 99999 not in library"
		if err.Error() != wantErr {
			t.Errorf("cmdReleases() error = %q, want %q", err.Error(), wantErr)
		}
		if searcher.calls != 0 {
			t.Errorf("searcher.Search calls = %d, want 0", searcher.calls)
		}
		if got := out.String(); got != "" {
			t.Errorf("cmdReleases() output = %q, want empty", got)
		}
	})
}

package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/tmdb"
)

func TestListShows(t *testing.T) {
	t.Run("returns shows sorted by title", func(t *testing.T) {
		lib := openTestLibrary(t)
		addedOn := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

		shows := []library.Show{
			{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, AddedOn: addedOn, Monitored: true},
			{TMDBID: 1399, Title: "Andor", Year: 2022, AddedOn: addedOn, Monitored: false},
		}
		for _, show := range shows {
			if err := lib.AddShow(show, nil); err != nil {
				t.Fatalf("lib.AddShow(%q) error = %v", show.Title, err)
			}
		}

		server := NewServer(lib, nil, nil)
		req := httptest.NewRequest(http.MethodGet, "/api/shows", nil)
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if got := rec.Header().Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q, want %q", got, "application/json")
		}

		var got []showResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("decoding response: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("got %d shows, want 2", len(got))
		}

		if got[0].Title != "Andor" || got[0].TMDBID != 1399 || got[0].Year != 2022 || got[0].Monitored {
			t.Errorf("got[0] = %+v, want Andor (1399, 2022, monitored=false)", got[0])
		}
		if got[1].Title != "Breaking Bad" || got[1].TMDBID != 1396 || got[1].Year != 2008 || !got[1].Monitored {
			t.Errorf("got[1] = %+v, want Breaking Bad (1396, 2008, monitored=true)", got[1])
		}
		if !got[1].AddedOn.Equal(addedOn) {
			t.Errorf("got[1].AddedOn = %v, want %v", got[1].AddedOn, addedOn)
		}
	})

	t.Run("empty library returns an empty list", func(t *testing.T) {
		lib := openTestLibrary(t)
		server := NewServer(lib, nil, nil)

		req := httptest.NewRequest(http.MethodGet, "/api/shows", nil)
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if body := strings.TrimSpace(rec.Body.String()); body != "[]" {
			t.Errorf("body = %q, want %q", body, "[]")
		}
	})
}

func TestSearchShows(t *testing.T) {
	t.Run("marks shows already in the library", func(t *testing.T) {
		lib := openTestLibrary(t)
		if err := lib.AddShow(library.Show{
			TMDBID:    1396,
			Title:     "Breaking Bad",
			Year:      2008,
			Monitored: true,
		}, nil); err != nil {
			t.Fatalf("lib.AddShow() error = %v", err)
		}

		fetcher := &stubMovieFetcher{
			showSearchResults: []tmdb.Show{
				{ID: 1396, Name: "Breaking Bad", FirstAirDate: "2008-01-20"},
				{ID: 60059, Name: "Better Call Saul", FirstAirDate: "2015-02-08"},
			},
		}
		server := NewServer(lib, fetcher, nil)

		req := httptest.NewRequest(http.MethodGet, "/api/shows/search?q=breaking+bad", nil)
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d (body: %q)", rec.Code, http.StatusOK, rec.Body.String())
		}
		if fetcher.lastQuery != "breaking bad" {
			t.Errorf("fetcher.lastQuery = %q, want %q", fetcher.lastQuery, "breaking bad")
		}

		var got []searchResultResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("decoding response: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("got %d results, want 2", len(got))
		}

		want := []searchResultResponse{
			{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, InLibrary: true},
			{TMDBID: 60059, Title: "Better Call Saul", Year: 2015, InLibrary: false},
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("got[%d] = %+v, want %+v", i, got[i], want[i])
			}
		}
	})

	t.Run("missing q is a bad request", func(t *testing.T) {
		lib := openTestLibrary(t)
		fetcher := &stubMovieFetcher{}
		server := NewServer(lib, fetcher, nil)

		req := httptest.NewRequest(http.MethodGet, "/api/shows/search", nil)
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
		if fetcher.searchCalls != 0 {
			t.Errorf("fetcher.searchCalls = %d, want 0", fetcher.searchCalls)
		}
	})

	t.Run("TMDB error is a bad gateway", func(t *testing.T) {
		lib := openTestLibrary(t)
		fetcher := &stubMovieFetcher{err: errors.New("connection refused")}
		server := NewServer(lib, fetcher, nil)

		req := httptest.NewRequest(http.MethodGet, "/api/shows/search?q=breaking+bad", nil)
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadGateway {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusBadGateway)
		}
		if strings.Contains(rec.Body.String(), "connection refused") {
			t.Errorf("response body leaked internal error: %q", rec.Body.String())
		}
	})
}

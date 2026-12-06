package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/tmdb"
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

	server := NewServer(lib, nil)
	req := httptest.NewRequest(http.MethodGet, "/api/movies", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/json")
	}

	body := rec.Body.Bytes()

	var raw []map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		t.Fatalf("decoding raw response: %v", err)
	}
	for i, item := range raw {
		if _, ok := item["tmdbId"]; !ok {
			t.Errorf("movie[%d] missing json field %q: %v", i, "tmdbId", item)
		}
		if _, ok := item["id"]; ok {
			t.Errorf("movie[%d] unexpectedly has json field %q: %v", i, "id", item)
		}
	}

	var got []movieResponse
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("decoding response: %v", err)
	}

	want := []movieResponse{
		{
			TMDBID:    329865,
			Title:     "Arrival",
			Year:      2016,
			AddedOn:   time.Date(2025, 4, 20, 14, 0, 0, 0, time.UTC),
			Monitored: false,
		},
		{
			TMDBID:    603,
			Title:     "The Matrix",
			Year:      1999,
			AddedOn:   time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC),
			Monitored: true,
		},
	}
	equal := slices.EqualFunc(got, want, func(got, want movieResponse) bool {
		return got.TMDBID == want.TMDBID &&
			got.Title == want.Title &&
			got.Year == want.Year &&
			got.AddedOn.Equal(want.AddedOn) &&
			got.Monitored == want.Monitored
	})
	if !equal {
		t.Errorf("GET /api/movies = %+v, want %+v", got, want)
	}
}

func TestListMoviesEmpty(t *testing.T) {
	lib := openTestLibrary(t)
	server := NewServer(lib, nil)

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

func TestDeleteMovie(t *testing.T) {
	tests := []struct {
		name          string
		path          string
		wantStatus    int
		wantRemaining []int
	}{
		{
			name:          "removes an existing movie",
			path:          "/api/movies/841",
			wantStatus:    http.StatusNoContent,
			wantRemaining: []int{603},
		},
		{
			name:          "nonexistent ID",
			path:          "/api/movies/99999",
			wantStatus:    http.StatusNotFound,
			wantRemaining: []int{841, 603},
		},
		{
			name:          "non-numeric ID",
			path:          "/api/movies/abc",
			wantStatus:    http.StatusBadRequest,
			wantRemaining: []int{841, 603},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			lib := openTestLibrary(t)
			seed := []library.Movie{
				{
					TMDBID:    841,
					Title:     "Dune",
					Year:      1984,
					AddedOn:   time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC),
					Monitored: true,
				},
				{
					TMDBID:    603,
					Title:     "The Matrix",
					Year:      1999,
					AddedOn:   time.Date(2025, 4, 20, 14, 0, 0, 0, time.UTC),
					Monitored: true,
				},
			}
			for _, m := range seed {
				if err := lib.Add(m); err != nil {
					t.Fatalf("lib.Add(%q) error = %v", m.Title, err)
				}
			}

			server := NewServer(lib, nil)
			req := httptest.NewRequest(http.MethodDelete, tc.path, nil)
			rec := httptest.NewRecorder()
			server.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("DELETE %s status = %d, want %d", tc.path, rec.Code, tc.wantStatus)
			}

			movies, err := lib.List()
			if err != nil {
				t.Fatalf("lib.List() error = %v", err)
			}
			gotIDs := make([]int, 0, len(movies))
			for _, m := range movies {
				gotIDs = append(gotIDs, m.TMDBID)
			}
			if !slices.Equal(gotIDs, tc.wantRemaining) {
				t.Errorf("remaining movie IDs = %v, want %v", gotIDs, tc.wantRemaining)
			}
		})
	}
}

type stubMovieFetcher struct {
	movies        map[int]tmdb.Movie
	searchResults []tmdb.Movie
	err           error
	calls         int
	searchCalls   int
	lastQuery     string
}

func (f *stubMovieFetcher) GetMovie(movieID int) (tmdb.Movie, error) {
	f.calls++
	if f.err != nil {
		return tmdb.Movie{}, f.err
	}
	movie, ok := f.movies[movieID]
	if !ok {
		return tmdb.Movie{}, fmt.Errorf("movie %d: %w", movieID, tmdb.ErrMovieNotFound)
	}
	return movie, nil
}

func (f *stubMovieFetcher) SearchMovies(searchTerm string) ([]tmdb.Movie, error) {
	f.searchCalls++
	f.lastQuery = searchTerm
	if f.err != nil {
		return nil, f.err
	}
	return f.searchResults, nil
}

func TestAddMovie(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		fetcherErr     error
		wantStatus     int
		wantFetchCalls int
		wantResponse   *movieResponse
		wantLibraryIDs []int
	}{
		{
			name:           "adds a new movie",
			body:           `{"tmdbId": 603}`,
			wantStatus:     http.StatusCreated,
			wantFetchCalls: 1,
			wantResponse: &movieResponse{
				TMDBID:    603,
				Title:     "The Matrix",
				Year:      1999,
				Monitored: true,
			},
			wantLibraryIDs: []int{841, 603},
		},
		{
			name:           "duplicate movie",
			body:           `{"tmdbId": 841}`,
			wantStatus:     http.StatusConflict,
			wantFetchCalls: 1,
			wantLibraryIDs: []int{841},
		},
		{
			name:           "movie not found in TMDB",
			body:           `{"tmdbId": 99999}`,
			wantStatus:     http.StatusNotFound,
			wantFetchCalls: 1,
			wantLibraryIDs: []int{841},
		},
		{
			name:           "TMDB failure",
			body:           `{"tmdbId": 603}`,
			fetcherErr:     errors.New("connection refused"),
			wantStatus:     http.StatusBadGateway,
			wantFetchCalls: 1,
			wantLibraryIDs: []int{841},
		},
		{
			name:           "invalid JSON",
			body:           `{not json`,
			wantStatus:     http.StatusBadRequest,
			wantFetchCalls: 0,
			wantLibraryIDs: []int{841},
		},
		{
			name:           "missing tmdbId",
			body:           `{}`,
			wantStatus:     http.StatusBadRequest,
			wantFetchCalls: 0,
			wantLibraryIDs: []int{841},
		},
		{
			name:           "non-positive tmdbId",
			body:           `{"tmdbId": -5}`,
			wantStatus:     http.StatusBadRequest,
			wantFetchCalls: 0,
			wantLibraryIDs: []int{841},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			lib := openTestLibrary(t)
			if err := lib.Add(library.Movie{
				TMDBID:    841,
				Title:     "Dune",
				Year:      1984,
				AddedOn:   time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC),
				Monitored: true,
			}); err != nil {
				t.Fatalf("lib.Add(seed) error = %v", err)
			}

			fetcher := &stubMovieFetcher{
				movies: map[int]tmdb.Movie{
					603: {ID: 603, Title: "The Matrix", ReleaseDate: "1999-03-31"},
					841: {ID: 841, Title: "Dune", ReleaseDate: "1984-12-14"},
				},
				err: tc.fetcherErr,
			}

			server := NewServer(lib, fetcher)
			req := httptest.NewRequest(http.MethodPost, "/api/movies", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			server.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("POST /api/movies status = %d, want %d (body: %q)", rec.Code, tc.wantStatus, rec.Body.String())
			}
			if fetcher.calls != tc.wantFetchCalls {
				t.Errorf("fetcher.GetMovie calls = %d, want %d", fetcher.calls, tc.wantFetchCalls)
			}

			if tc.wantResponse != nil {
				if got := rec.Header().Get("Content-Type"); got != "application/json" {
					t.Errorf("Content-Type = %q, want %q", got, "application/json")
				}
				var got movieResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatalf("decoding response: %v", err)
				}
				if got.TMDBID != tc.wantResponse.TMDBID ||
					got.Title != tc.wantResponse.Title ||
					got.Year != tc.wantResponse.Year ||
					got.Monitored != tc.wantResponse.Monitored {
					t.Errorf("response = %+v, want %+v", got, *tc.wantResponse)
				}
				if got.AddedOn.IsZero() {
					t.Error("response addedOn is zero, want non-zero timestamp")
				}
			}

			movies, err := lib.List()
			if err != nil {
				t.Fatalf("lib.List() error = %v", err)
			}
			gotIDs := make([]int, 0, len(movies))
			for _, m := range movies {
				gotIDs = append(gotIDs, m.TMDBID)
			}
			if !slices.Equal(gotIDs, tc.wantLibraryIDs) {
				t.Errorf("library movie IDs = %v, want %v", gotIDs, tc.wantLibraryIDs)
			}
		})
	}
}

func TestSearchMovies(t *testing.T) {
	tests := []struct {
		name            string
		target          string
		searchResults   []tmdb.Movie
		fetcherErr      error
		wantStatus      int
		wantSearchCalls int
		wantQuery       string
		wantResults     []searchResultResponse
		wantRawBody     string
	}{
		{
			name:   "results with mixed library membership",
			target: "/api/movies/search?q=dune",
			searchResults: []tmdb.Movie{
				{ID: 841, Title: "Dune", ReleaseDate: "1984-12-14"},
				{ID: 438631, Title: "Dune", ReleaseDate: "2021-09-15"},
				{ID: 693134, Title: "Dune: Part Two", ReleaseDate: "2024-02-27"},
			},
			wantStatus:      http.StatusOK,
			wantSearchCalls: 1,
			wantQuery:       "dune",
			wantResults: []searchResultResponse{
				{TMDBID: 841, Title: "Dune", Year: 1984, InLibrary: true},
				{TMDBID: 438631, Title: "Dune", Year: 2021, InLibrary: false},
				{TMDBID: 693134, Title: "Dune: Part Two", Year: 2024, InLibrary: true},
			},
		},
		{
			name:            "missing q parameter",
			target:          "/api/movies/search",
			wantStatus:      http.StatusBadRequest,
			wantSearchCalls: 0,
		},
		{
			name:            "q is only spaces",
			target:          "/api/movies/search?q=%20%20%20",
			wantStatus:      http.StatusBadRequest,
			wantSearchCalls: 0,
		},
		{
			name:            "TMDB error",
			target:          "/api/movies/search?q=dune",
			fetcherErr:      errors.New("connection refused"),
			wantStatus:      http.StatusBadGateway,
			wantSearchCalls: 1,
			wantQuery:       "dune",
		},
		{
			name:            "zero results",
			target:          "/api/movies/search?q=nonexistent",
			searchResults:   nil,
			wantStatus:      http.StatusOK,
			wantSearchCalls: 1,
			wantQuery:       "nonexistent",
			wantRawBody:     "[]",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			lib := openTestLibrary(t)
			seed := []library.Movie{
				{
					TMDBID:    841,
					Title:     "Dune",
					Year:      1984,
					AddedOn:   time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC),
					Monitored: true,
				},
				{
					TMDBID:    693134,
					Title:     "Dune: Part Two",
					Year:      2024,
					AddedOn:   time.Date(2025, 4, 20, 14, 0, 0, 0, time.UTC),
					Monitored: true,
				},
			}
			for _, m := range seed {
				if err := lib.Add(m); err != nil {
					t.Fatalf("lib.Add(%q) error = %v", m.Title, err)
				}
			}

			fetcher := &stubMovieFetcher{
				searchResults: tc.searchResults,
				err:           tc.fetcherErr,
			}

			server := NewServer(lib, fetcher)
			req := httptest.NewRequest(http.MethodGet, tc.target, nil)
			rec := httptest.NewRecorder()
			server.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("GET %s status = %d, want %d (body: %q)", tc.target, rec.Code, tc.wantStatus, rec.Body.String())
			}
			if fetcher.searchCalls != tc.wantSearchCalls {
				t.Errorf("fetcher.SearchMovies calls = %d, want %d", fetcher.searchCalls, tc.wantSearchCalls)
			}
			if tc.wantSearchCalls > 0 && fetcher.lastQuery != tc.wantQuery {
				t.Errorf("fetcher.SearchMovies query = %q, want %q", fetcher.lastQuery, tc.wantQuery)
			}

			if tc.wantRawBody != "" {
				if got := rec.Header().Get("Content-Type"); got != "application/json" {
					t.Errorf("Content-Type = %q, want %q", got, "application/json")
				}
				if body := strings.TrimSpace(rec.Body.String()); body != tc.wantRawBody {
					t.Errorf("body = %q, want %q", body, tc.wantRawBody)
				}
			}

			if tc.wantResults != nil {
				if got := rec.Header().Get("Content-Type"); got != "application/json" {
					t.Errorf("Content-Type = %q, want %q", got, "application/json")
				}

				body := rec.Body.Bytes()

				var raw []map[string]any
				if err := json.Unmarshal(body, &raw); err != nil {
					t.Fatalf("decoding raw response: %v", err)
				}
				for i, item := range raw {
					if _, ok := item["inLibrary"]; !ok {
						t.Errorf("result[%d] missing json field %q: %v", i, "inLibrary", item)
					}
				}

				var got []searchResultResponse
				if err := json.Unmarshal(body, &got); err != nil {
					t.Fatalf("decoding response: %v", err)
				}
				if !slices.Equal(got, tc.wantResults) {
					t.Errorf("GET %s = %+v, want %+v", tc.target, got, tc.wantResults)
				}
			}
		})
	}
}

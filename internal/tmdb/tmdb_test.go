package tmdb

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestSearchMovies(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
		wantMovies []Movie
		wantErr    bool
	}{
		{
			name:       "success",
			statusCode: http.StatusOK,
			body:       `{"page": 1, "total_results": 2, "results": [{"id":1, "title": "Serial Mom", "release_date": "1994-08-13"}, {"id":2, "title": "Star Trek", "release_date": "2009-01-01"}]}`,
			wantMovies: []Movie{
				{ID: 1, Title: "Serial Mom", ReleaseDate: "1994-08-13"},
				{ID: 2, Title: "Star Trek", ReleaseDate: "2009-01-01"},
			},
		},
		{
			name:       "unauthorized",
			statusCode: http.StatusUnauthorized,
			body:       `{"status_code": 7, "status_message": "Invalid API key"}`,
			wantErr:    true,
		},
		{
			name:       "bad json",
			statusCode: http.StatusOK,
			body:       `{"results": [{"id": 1, "title": "Serial`,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				w.Write([]byte(tt.body))
			}))
			defer server.Close()

			client := NewClient("test_token")
			client.baseURL = server.URL

			movies, err := client.SearchMovies("test")
			if tt.wantErr {
				if err == nil {
					t.Fatalf("Expected an error, got nil")
				}
				if movies != nil {
					t.Errorf("Expected nil movies, got %+v", movies)
				}
				return
			}

			if err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}
			if !slices.Equal(movies, tt.wantMovies) {
				t.Errorf("SearchMovies() = %+v, want %+v", movies, tt.wantMovies)
			}
		})
	}
}

func TestSearchMoviesSendsCorrectRequest(t *testing.T) {
	var gotPath, gotQuery, gotAuth string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.Query().Get("query")
		gotAuth = r.Header.Get("Authorization")

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"page": 1, "total_results": 0, "results": []}`))
	}))
	defer server.Close()

	client := NewClient("test_token")
	client.baseURL = server.URL

	_, err := client.SearchMovies("Dune: Part Two")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if gotPath != "/search/movie" {
		t.Errorf("Expected path /search/movie, got %q", gotPath)
	}
	if gotQuery != "Dune: Part Two" {
		t.Errorf("Expected query %q, got %q", "Dune: Part Two", gotQuery)
	}
	if gotAuth != "Bearer test_token" {
		t.Errorf("Expected Authorization header %q, got %q", "Bearer test_token", gotAuth)
	}
}

func TestGetMovie(t *testing.T) {
	tests := []struct {
		name            string
		movieID         int
		statusCode      int
		body            string
		wantMovie       Movie
		wantErr         bool
		wantErrIs       error
		wantErrContains string
	}{
		{
			name:       "success",
			movieID:    603,
			statusCode: http.StatusOK,
			body:       `{"id": 603, "title": "The Matrix", "release_date": "1999-03-31"}`,
			wantMovie:  Movie{ID: 603, Title: "The Matrix", ReleaseDate: "1999-03-31"},
		},
		{
			name:            "not found",
			movieID:         999999,
			statusCode:      http.StatusNotFound,
			body:            `{"status_code": 34, "status_message": "The resource you requested could not be found."}`,
			wantErr:         true,
			wantErrIs:       ErrMovieNotFound,
			wantErrContains: "movie 999999",
		},
		{
			name:       "unauthorized",
			movieID:    603,
			statusCode: http.StatusUnauthorized,
			body:       `{"status_code": 7, "status_message": "Invalid API key"}`,
			wantErr:    true,
		},
		{
			name:       "bad json",
			movieID:    603,
			statusCode: http.StatusOK,
			body:       `{"id": 603, "title": "The Matrix`,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				w.Write([]byte(tt.body))
			}))
			defer server.Close()

			client := NewClient("test_token")
			client.baseURL = server.URL

			movie, err := client.GetMovie(tt.movieID)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("Expected an error, got nil")
				}
				if tt.wantErrIs != nil && !errors.Is(err, tt.wantErrIs) {
					t.Errorf("Expected error matching %v, got %v", tt.wantErrIs, err)
				}
				if tt.wantErrContains != "" && !strings.Contains(err.Error(), tt.wantErrContains) {
					t.Errorf("Expected error containing %q, got %q", tt.wantErrContains, err.Error())
				}
				if movie != (Movie{}) {
					t.Errorf("Expected empty movie, got %+v", movie)
				}
				return
			}

			if err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}
			if movie != tt.wantMovie {
				t.Errorf("GetMovie(%d) = %+v, want %+v", tt.movieID, movie, tt.wantMovie)
			}
		})
	}
}

func TestGetMovieSendsCorrectRequest(t *testing.T) {
	var gotMethod, gotPath, gotAuth, gotAccept string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotAccept = r.Header.Get("Accept")

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id": 603, "title": "The Matrix", "release_date": "1999-03-31"}`))
	}))
	defer server.Close()

	client := NewClient("test_token")
	client.baseURL = server.URL

	_, err := client.GetMovie(603)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if gotMethod != http.MethodGet {
		t.Errorf("Expected method %q, got %q", http.MethodGet, gotMethod)
	}
	if gotPath != "/movie/603" {
		t.Errorf("Expected path /movie/603, got %q", gotPath)
	}
	if gotAuth != "Bearer test_token" {
		t.Errorf("Expected Authorization header %q, got %q", "Bearer test_token", gotAuth)
	}
	if gotAccept != "application/json" {
		t.Errorf("Expected Accept header %q, got %q", "application/json", gotAccept)
	}
}

func TestMovieYear(t *testing.T) {
	tests := []struct {
		name        string
		releaseDate string
		want        int
	}{
		{name: "valid date", releaseDate: "2021-10-22", want: 2021},
		{name: "empty date", releaseDate: "", want: 0},
		{name: "year only", releaseDate: "2021", want: 0},
		{name: "malformed date", releaseDate: "not-a-date", want: 0},
		{name: "invalid calendar date", releaseDate: "2021-13-45", want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := Movie{ReleaseDate: tt.releaseDate}
			if got := m.Year(); got != tt.want {
				t.Errorf("Movie{ReleaseDate: %q}.Year() = %d, want %d", tt.releaseDate, got, tt.want)
			}
		})
	}
}

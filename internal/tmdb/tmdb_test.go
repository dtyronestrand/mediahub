package tmdb

import (
	"net/http"
	"net/http/httptest"
	"slices"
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

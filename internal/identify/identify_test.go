package identify

import (
	"testing"

	"github.com/dtyronestrand/mediahub/internal/tmdb"
)

func TestIdentify(t *testing.T) {
	tests := []struct {
		name         string
		release_year int
		candidates   []tmdb.Movie
		want         tmdb.Movie
	}{
		{
			name:         "exact year match",
			release_year: 2021,
			candidates: []tmdb.Movie{
				{ID: 1, Title: "Dune", ReleaseDate: "1984-10-22"},
				{ID: 2, Title: "Dune", ReleaseDate: "2021-12-14"},
			},
			want: tmdb.Movie{ID: 2, Title: "Dune", ReleaseDate: "2021-12-14"},
		},
		{
			name:         "off by one",
			release_year: 2024,
			candidates: []tmdb.Movie{
				{ID: 1, Title: "film", ReleaseDate: "2023-01-01"},
			},
			want: tmdb.Movie{ID: 1, Title: "film", ReleaseDate: "2023-01-01"},
		},
		{
			name:         "too far apart",
			release_year: 2021,
			candidates: []tmdb.Movie{
				{ID: 1, Title: "film", ReleaseDate: "2010-01-01"},
			},
			want: tmdb.Movie{},
		},
		{
			name:         "no year in release",
			release_year: 0,
			candidates: []tmdb.Movie{
				{ID: 1, Title: "Dune", ReleaseDate: "2021-12-14"},
				{ID: 2, Title: "Dune", ReleaseDate: "1984-10-22"},
			},
			want: tmdb.Movie{ID: 1, Title: "Dune", ReleaseDate: "2021-12-14"},
		},
		{
			name:         "no candidates",
			release_year: 2021,
			candidates:   []tmdb.Movie{},
			want:         tmdb.Movie{},
		},
		{
			name:         "candidate with missing date",
			release_year: 2021,
			candidates: []tmdb.Movie{
				{ID: 1, Title: "Dune", ReleaseDate: ""},
				{ID: 2, Title: "Dune", ReleaseDate: "2021-12-14"},
			},
			want: tmdb.Movie{ID: 2, Title: "Dune", ReleaseDate: "2021-12-14"}, true
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BestMatch(tt.release_year, tt.candidates)
			if got != tt.want {
				t.Errorf("BestMatch() = %v, want %v", got, tt.want)
			}
		})
	}
}

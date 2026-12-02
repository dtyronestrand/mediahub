package identify

import (
	"testing"

	"github.com/dtyronestrand/mediahub/internal/parser"
	"github.com/dtyronestrand/mediahub/internal/tmdb"
)

func TestIdentify(t *testing.T) {
	tests := []struct {
		name         string
		release_year int
		candidates   []tmdb.Movie
		want         tmdb.Movie
		wantOk       bool
	}{
		{
			name:         "exact year match",
			release_year: 2021,
			candidates: []tmdb.Movie{
				{ID: 1, Title: "Dune", ReleaseDate: "1984-10-22"},
				{ID: 2, Title: "Dune", ReleaseDate: "2021-12-14"},
			},
			want:   tmdb.Movie{ID: 2, Title: "Dune", ReleaseDate: "2021-12-14"},
			wantOk: true,
		},
		{
			name:         "off by one",
			release_year: 2024,
			candidates: []tmdb.Movie{
				{ID: 1, Title: "film", ReleaseDate: "2023-01-01"},
			},
			want:   tmdb.Movie{ID: 1, Title: "film", ReleaseDate: "2023-01-01"},
			wantOk: true,
		},
		{
			name:         "too far apart",
			release_year: 2021,
			candidates: []tmdb.Movie{
				{ID: 1, Title: "film", ReleaseDate: "2010-01-01"},
			},
			want:   tmdb.Movie{},
			wantOk: false,
		},
		{
			name:         "no year in release",
			release_year: 0,
			candidates: []tmdb.Movie{
				{ID: 1, Title: "Dune", ReleaseDate: "2021-12-14"},
				{ID: 2, Title: "Dune", ReleaseDate: "1984-10-22"},
			},
			want:   tmdb.Movie{ID: 1, Title: "Dune", ReleaseDate: "2021-12-14"},
			wantOk: true,
		},
		{
			name:         "no candidates",
			release_year: 2021,
			candidates:   []tmdb.Movie{},
			want:         tmdb.Movie{},
			wantOk:       false,
		},
		{
			name:         "candidate with missing date",
			release_year: 2021,
			candidates: []tmdb.Movie{
				{ID: 1, Title: "Dune", ReleaseDate: ""},
				{ID: 2, Title: "Dune", ReleaseDate: "2021-12-14"},
			},
			want:   tmdb.Movie{ID: 2, Title: "Dune", ReleaseDate: "2021-12-14"},
			wantOk: true,
		},
	}
	for _, tt := range tests {
		release := parser.Release{Year: tt.release_year}
		t.Run(tt.name, func(t *testing.T) {
			got, ok := BestMatch(release, tt.candidates)
			if got != tt.want {
				t.Errorf("BestMatch() = %v, want %v", got, tt.want)
			}
			if ok != tt.wantOk {
				t.Errorf("BestMatch() = %v, want %v", ok, tt.wantOk)
			}
		})
	}
}

package identify

import (
	"testing"

	"github.com/dtyronestrand/mediahub/internal/parser"
	"github.com/dtyronestrand/mediahub/internal/tmdb"
)

func TestIdentify(t *testing.T) {
	tests := []struct {
		name        string
		releaseYear int
		candidates  []tmdb.Movie
		want        tmdb.Movie
		wantOK      bool
	}{
		{
			name:        "exact year match",
			releaseYear: 2021,
			candidates: []tmdb.Movie{
				{ID: 1, Title: "Dune", ReleaseDate: "1984-10-22"},
				{ID: 2, Title: "Dune", ReleaseDate: "2021-12-14"},
			},
			want:   tmdb.Movie{ID: 2, Title: "Dune", ReleaseDate: "2021-12-14"},
			wantOK: true,
		},
		{
			name:        "off by one",
			releaseYear: 2024,
			candidates: []tmdb.Movie{
				{ID: 1, Title: "film", ReleaseDate: "2023-01-01"},
			},
			want:   tmdb.Movie{ID: 1, Title: "film", ReleaseDate: "2023-01-01"},
			wantOK: true,
		},
		{
			name:        "too far apart",
			releaseYear: 2021,
			candidates: []tmdb.Movie{
				{ID: 1, Title: "film", ReleaseDate: "2010-01-01"},
			},
			want:   tmdb.Movie{},
			wantOK: false,
		},
		{
			name:        "no year in release",
			releaseYear: 0,
			candidates: []tmdb.Movie{
				{ID: 1, Title: "Dune", ReleaseDate: "2021-12-14"},
				{ID: 2, Title: "Dune", ReleaseDate: "1984-10-22"},
			},
			want:   tmdb.Movie{ID: 1, Title: "Dune", ReleaseDate: "2021-12-14"},
			wantOK: true,
		},
		{
			name:        "no candidates",
			releaseYear: 2021,
			candidates:  []tmdb.Movie{},
			want:        tmdb.Movie{},
			wantOK:      false,
		},
		{
			name:        "candidate with missing date",
			releaseYear: 2021,
			candidates: []tmdb.Movie{
				{ID: 1, Title: "Dune", ReleaseDate: ""},
				{ID: 2, Title: "Dune", ReleaseDate: "2021-12-14"},
			},
			want:   tmdb.Movie{ID: 2, Title: "Dune", ReleaseDate: "2021-12-14"},
			wantOK: true,
		},
		{
			name:        "exact year match after close year match",
			releaseYear: 2021,
			candidates: []tmdb.Movie{
				{ID: 1, Title: "Dune", ReleaseDate: "2020-12-14"},
				{ID: 2, Title: "Dune", ReleaseDate: "2021-12-14"},
			},
			want:   tmdb.Movie{ID: 2, Title: "Dune", ReleaseDate: "2021-12-14"},
			wantOK: true,
		},
	}
	for _, tt := range tests {
		release := parser.Release{Year: tt.releaseYear}
		t.Run(tt.name, func(t *testing.T) {
			got, ok := BestMatch(release, tt.candidates)
			if got != tt.want {
				t.Errorf("BestMatch() = %v, want %v", got, tt.want)
			}
			if ok != tt.wantOK {
				t.Errorf("BestMatch() = %v, want %v", ok, tt.wantOK)
			}
		})
	}
}

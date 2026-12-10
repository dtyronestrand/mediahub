package decision

import (
	"strings"
	"testing"
	"time"

	"github.com/dtyronestrand/mediahub/internal/indexer"
	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/quality"
)

func TestNormalize(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "apostrophe and space",
			input: "Charlotte's Web",
			want:  "charlottesweb",
		},
		{
			name:  "apostrophe stripped matches plain words",
			input: "Charlottes Web",
			want:  "charlottesweb",
		},
		{
			name:  "colon and hyphens",
			input: "Spider-Man: Into the Spider-Verse",
			want:  "spidermanintothespiderverse",
		},
		{
			name:  "dots and mixed case",
			input: "SPIDER.MAN.INTO.THE.SPIDER.VERSE",
			want:  "spidermanintothespiderverse",
		},
		{
			name:  "digits preserved",
			input: "Blade Runner 2049",
			want:  "bladerunner2049",
		},
		{
			name:  "underscores and lowercase with digits",
			input: "blade_runner_2049",
			want:  "bladerunner2049",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := normalize(tt.input); got != tt.want {
				t.Errorf("normalize(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestMatchesMovie(t *testing.T) {
	dune1984 := library.Movie{
		Title: "Dune",
		Year:  1984,
	}
	spiderVerse := library.Movie{
		Title: "Spider-Man: Into the Spider-Verse",
		Year:  2018,
	}

	tests := []struct {
		name            string
		movie           library.Movie
		releaseTitle    string
		wantAccepted    bool
		wantContains    []string
		wantNotContains []string
	}{
		{
			name:         "exact title and year match",
			movie:        dune1984,
			releaseTitle: "Dune.1984.1080p.BluRay.x264-GRP",
			wantAccepted: true,
		},
		{
			name:         "normalized title punctuation match",
			movie:        spiderVerse,
			releaseTitle: "Spider.Man.Into.the.Spider.Verse.2018.1080p.BluRay.x264-GRP",
			wantAccepted: true,
		},
		{
			name:         "different movie and year rejected",
			movie:        dune1984,
			releaseTitle: "Dune.Part.Two.2024.2160p.WEB-Dl.x265-FLUX",
			wantAccepted: false,
			wantContains: []string{"year mismatch", "title mismatch"},
		},
		{
			name:            "remake with wrong year rejected on year only",
			movie:           dune1984,
			releaseTitle:    "Dune.2021.1080p.WEB-DL.x264-GRP",
			wantAccepted:    false,
			wantContains:    []string{"year mismatch"},
			wantNotContains: []string{"title mismatch"},
		},
		{
			name:            "release with no year rejected",
			movie:           dune1984,
			releaseTitle:    "Dune.1080p.BluRay.x264-GRP",
			wantAccepted:    false,
			wantContains:    []string{"year mismatch"},
			wantNotContains: []string{"title mismatch"},
		},
		{
			name:            "same year different title rejected on title only",
			movie:           dune1984,
			releaseTitle:    "The.Terminator.1984.1080p.BluRay.x264-GRP",
			wantAccepted:    false,
			wantContains:    []string{"title mismatch"},
			wantNotContains: []string{"year mismatch"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := MatchesMovie(tt.movie)
			candidate := NewCandidate(indexer.SearchResult{Title: tt.releaseTitle})
			reason := rule(candidate)

			if tt.wantAccepted && reason != "" {
				t.Fatalf("MatchesMovie(%q %d)(%q) rejected with %q, want accepted", tt.movie.Title, tt.movie.Year, tt.releaseTitle, reason)
			}
			if !tt.wantAccepted && reason == "" {
				t.Fatalf("MatchesMovie(%q %d)(%q) accepted, want rejected", tt.movie.Title, tt.movie.Year, tt.releaseTitle)
			}
			for _, substr := range tt.wantContains {
				if !strings.Contains(reason, substr) {
					t.Errorf("rejection reason %q does not contain %q", reason, substr)
				}
			}
			for _, substr := range tt.wantNotContains {
				if strings.Contains(reason, substr) {
					t.Errorf("rejection reason %q unexpectedly contains %q", reason, substr)
				}
			}
		})
	}
}

func TestQualityAllowed(t *testing.T) {
	rule := QualityAllowed(quality.DefaultProfile())

	tests := []struct {
		name         string
		quality      quality.Quality
		wantAccepted bool
	}{
		{
			name:         "lowest allowed boundary",
			quality:      quality.HDTV720p,
			wantAccepted: true,
		},
		{
			name:         "middle allowed quality",
			quality:      quality.WEBDL1080p,
			wantAccepted: true,
		},
		{
			name:         "highest allowed boundary",
			quality:      quality.Bluray1080p,
			wantAccepted: true,
		},
		{
			name:         "just below allowed boundary",
			quality:      quality.DVD,
			wantAccepted: false,
		},
		{
			name:         "just above allowed boundary",
			quality:      quality.HDTV2160p,
			wantAccepted: false,
		},
		{
			name:         "2160p BluRay rejected",
			quality:      quality.Bluray2160p,
			wantAccepted: false,
		},
		{
			name:         "unknown quality rejected",
			quality:      quality.Unknown,
			wantAccepted: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reason := rule(Candidate{Quality: tt.quality})
			if tt.wantAccepted && reason != "" {
				t.Errorf("QualityAllowed(%v) rejected with %q, want accepted", tt.quality, reason)
			}
			if !tt.wantAccepted && reason == "" {
				t.Errorf("QualityAllowed(%v) accepted, want rejected", tt.quality)
			}
		})
	}
}

func TestMinimumSeeders(t *testing.T) {
	tests := []struct {
		name         string
		min          int
		seeders      int
		wantAccepted bool
	}{
		{
			name:         "zero seeders rejected",
			min:          5,
			seeders:      0,
			wantAccepted: false,
		},
		{
			name:         "one below minimum boundary rejected",
			min:          5,
			seeders:      4,
			wantAccepted: false,
		},
		{
			name:         "exact minimum boundary accepted",
			min:          5,
			seeders:      5,
			wantAccepted: true,
		},
		{
			name:         "above minimum accepted",
			min:          5,
			seeders:      42,
			wantAccepted: true,
		},
		{
			name:         "zero minimum allows zero seeders",
			min:          0,
			seeders:      0,
			wantAccepted: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := MinimumSeeders(tt.min)
			reason := rule(Candidate{Result: indexer.SearchResult{Seeders: tt.seeders}})
			if tt.wantAccepted && reason != "" {
				t.Errorf("MinimumSeeders(%d) with %d seeders rejected with %q, want accepted", tt.min, tt.seeders, reason)
			}
			if !tt.wantAccepted && reason == "" {
				t.Errorf("MinimumSeeders(%d) with %d seeders accepted, want rejected", tt.min, tt.seeders)
			}
		})
	}
}

func TestSizeWithin(t *testing.T) {
	const (
		gib = int64(1 << 30)
		min = 1 * gib
		max = 20 * gib
	)
	rule := SizeWithin(min, max)

	tests := []struct {
		name         string
		sizeBytes    int64
		wantAccepted bool
		wantContains string
	}{
		{
			name:         "well below minimum rejected",
			sizeBytes:    500 << 20,
			wantAccepted: false,
			wantContains: "below minimum",
		},
		{
			name:         "one byte below minimum boundary rejected",
			sizeBytes:    min - 1,
			wantAccepted: false,
			wantContains: "below minimum",
		},
		{
			name:         "exact minimum boundary accepted",
			sizeBytes:    min,
			wantAccepted: true,
		},
		{
			name:         "within range accepted",
			sizeBytes:    10 * gib,
			wantAccepted: true,
		},
		{
			name:         "exact maximum boundary accepted",
			sizeBytes:    max,
			wantAccepted: true,
		},
		{
			name:         "one byte above maximum boundary rejected",
			sizeBytes:    max + 1,
			wantAccepted: false,
			wantContains: "above maximum",
		},
		{
			name:         "well above maximum rejected",
			sizeBytes:    40 * gib,
			wantAccepted: false,
			wantContains: "above maximum",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reason := rule(Candidate{Result: indexer.SearchResult{SizeBytes: tt.sizeBytes}})
			if tt.wantAccepted && reason != "" {
				t.Fatalf("SizeWithin(%d, %d) with %d bytes rejected with %q, want accepted", min, max, tt.sizeBytes, reason)
			}
			if !tt.wantAccepted {
				if reason == "" {
					t.Fatalf("SizeWithin(%d, %d) with %d bytes accepted, want rejected", min, max, tt.sizeBytes)
				}
				if tt.wantContains != "" && !strings.Contains(reason, tt.wantContains) {
					t.Errorf("rejection reason %q does not contain %q", reason, tt.wantContains)
				}
			}
		})
	}
}

func TestEvaluate(t *testing.T) {
	const gib = int64(1 << 30)

	movie := library.Movie{
		TMDBID:    841,
		Title:     "Dune",
		Year:      1984,
		Monitored: true,
	}
	rules := []Rule{
		MatchesMovie(movie),
		QualityAllowed(quality.DefaultProfile()),
		MinimumSeeders(5),
		SizeWithin(1*gib, 20*gib),
	}

	results := []indexer.SearchResult{
		{
			Title:       "Dune.1984.1080p.BluRay.x264-GROUP",
			GUID:        "https://indexer.example/details/1001",
			DownloadURL: "https://indexer.example/download/1001.torrent",
			SizeBytes:   10522669875, // ~9.8 GiB
			PublishedAt: time.Date(2026, time.March, 14, 18, 22, 5, 0, time.UTC),
			Seeders:     52,
			Peers:       60,
		},
		{
			Title:       "Dune.1984.1080p.WEB-DL.DDP5.1.H.264-FLUX",
			GUID:        "https://indexer.example/details/1002",
			DownloadURL: "https://indexer.example/download/1002.torrent",
			SizeBytes:   6442450944, // 6.0 GiB
			PublishedAt: time.Date(2026, time.January, 20, 11, 15, 0, 0, time.UTC),
			Seeders:     18,
			Peers:       22,
		},
		{
			Title:       "Dune.2021.1080p.WEB-DL.x264-GRP",
			GUID:        "https://indexer.example/details/1003",
			DownloadURL: "https://indexer.example/download/1003.torrent",
			SizeBytes:   8589934592, // 8.0 GiB
			PublishedAt: time.Date(2025, time.November, 8, 9, 40, 12, 0, time.UTC),
			Seeders:     120,
			Peers:       145,
		},
		{
			Title:       "Dune.1984.2160p.UHD.BluRay.x265-OTHER",
			GUID:        "https://indexer.example/details/1004",
			DownloadURL: "https://indexer.example/download/1004.torrent",
			SizeBytes:   40909380198, // ~38.1 GiB (above max) + 2160p (not allowed)
			PublishedAt: time.Date(2025, time.December, 2, 7, 5, 41, 0, time.UTC),
			Seeders:     11,
			Peers:       14,
		},
	}

	candidates := make([]Candidate, len(results))
	for i, res := range results {
		candidates[i] = NewCandidate(res)
	}

	decisions := Evaluate(candidates, rules)
	if len(decisions) != len(candidates) {
		t.Fatalf("Evaluate returned %d decisions, want %d", len(decisions), len(candidates))
	}

	want := []struct {
		accepted       bool
		rejectionCount int
		reasonSubstrs  []string
	}{
		{
			accepted:       true,
			rejectionCount: 0,
		},
		{
			accepted:       true,
			rejectionCount: 0,
		},
		{
			accepted:       false,
			rejectionCount: 1,
			reasonSubstrs:  []string{"year mismatch"},
		},
		{
			accepted:       false,
			rejectionCount: 2,
			reasonSubstrs:  []string{"Bluray-2160p", "above maximum"},
		},
	}

	for i, d := range decisions {
		if d.Candidate.Result.GUID != results[i].GUID {
			t.Errorf("decision[%d] GUID = %q, want %q", i, d.Candidate.Result.GUID, results[i].GUID)
		}
		if d.Accepted() != want[i].accepted {
			t.Errorf("decision[%d] (%q) Accepted() = %v, want %v (rejections: %v)",
				i, d.Candidate.Result.Title, d.Accepted(), want[i].accepted, d.Rejections)
		}
		if len(d.Rejections) != want[i].rejectionCount {
			t.Errorf("decision[%d] (%q) got %d rejections %v, want %d",
				i, d.Candidate.Result.Title, len(d.Rejections), d.Rejections, want[i].rejectionCount)
			continue
		}
		for j, substr := range want[i].reasonSubstrs {
			if !strings.Contains(d.Rejections[j], substr) {
				t.Errorf("decision[%d] rejection[%d] = %q, want substring %q", i, j, d.Rejections[j], substr)
			}
		}
	}
}

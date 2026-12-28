package decision

import (
	"slices"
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
		{
			name:  "ampersand replaced with 'and'",
			input: "Law & Order: Special Victims Unit",
			want:  "lawandorderspecialvictimsunit",
		},
		{
			name:  "ampersand with no spaces",
			input: "Tom&Jerry",
			want:  "tomandjerry",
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

func TestMatchesTitle(t *testing.T) {
	tests := []struct {
		name         string
		title        string
		alternates   []string
		releaseTitle string
		wantAccepted bool
		wantContains string
	}{
		{
			name:         "exact title match",
			title:        "Dune",
			releaseTitle: "Dune.1984.1080p.BluRay.x264-GRP",
			wantAccepted: true,
		},
		{
			name:         "same title different year still matches title",
			title:        "Dune",
			releaseTitle: "Dune.2021.1080p.WEB-DL.x264-GRP",
			wantAccepted: true,
		},
		{
			name:         "normalized punctuation match",
			title:        "Spider-Man: Into the Spider-Verse",
			releaseTitle: "Spider.Man.Into.the.Spider.Verse.2018.1080p.BluRay.x264-GRP",
			wantAccepted: true,
		},
		{
			name:         "sequel title rejected",
			title:        "Dune",
			releaseTitle: "Dune.Part.Two.2024.2160p.WEB-Dl.x265-FLUX",
			wantAccepted: false,
			wantContains: "title mismatch",
		},
		{
			name:         "different movie title rejected",
			title:        "Dune",
			releaseTitle: "The.Terminator.1984.1080p.BluRay.x264-GRP",
			wantAccepted: false,
			wantContains: "title mismatch",
		},
		{
			name:         "alternate title accepted",
			title:        "Law & Order: Special Victims Unit",
			alternates:   []string{"Law & Order: SVU"},
			releaseTitle: "Law.and.Order.SVU.S25E13.1080p.WEB.h264-GRP",
			wantAccepted: true,
		},
		{
			name:         "main title still accepted with alternates",
			title:        "Law & Order: Special Victims Unit",
			alternates:   []string{"Law & Order: SVU"},
			releaseTitle: "Law.and.Order.Special.Victims.Unit.S25E13.1080p.WEB.h264-GRP",
			wantAccepted: true,
		},
		{
			name:         "title matching neither rejected",
			title:        "Law & Order: Special Victims Unit",
			alternates:   []string{"Law & Order: SVU"},
			releaseTitle: "Law.and.Order.Organized.Crime.S04E01.1080p.WEB.h264-GRP",
			wantAccepted: false,
			wantContains: "title mismatch",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := MatchesTitle(tt.title, tt.alternates...)
			candidate := NewCandidate(indexer.SearchResult{Title: tt.releaseTitle})
			reason := rule(candidate)

			if tt.wantAccepted && reason != "" {
				t.Fatalf("MatchesTitle(%q)(%q) rejected with %q, want accepted", tt.title, tt.releaseTitle, reason)
			}
			if !tt.wantAccepted {
				if reason == "" {
					t.Fatalf("MatchesTitle(%q)(%q) accepted, want rejected", tt.title, tt.releaseTitle)
				}
				if tt.wantContains != "" && !strings.Contains(reason, tt.wantContains) {
					t.Errorf("rejection reason %q does not contain %q", reason, tt.wantContains)
				}
			}
		})
	}
}

func TestMatchesYear(t *testing.T) {
	tests := []struct {
		name         string
		year         int
		releaseTitle string
		wantAccepted bool
		wantReason   string
	}{
		{
			name:         "matching year accepted",
			year:         1984,
			releaseTitle: "Dune.1984.1080p.BluRay.x264-GRP",
			wantAccepted: true,
		},
		{
			name:         "one year before boundary rejected",
			year:         1984,
			releaseTitle: "Dune.1983.1080p.BluRay.x264-GRP",
			wantAccepted: false,
			wantReason:   "year mismatch: 1983 != 1984",
		},
		{
			name:         "one year after boundary rejected",
			year:         1984,
			releaseTitle: "Dune.1985.1080p.BluRay.x264-GRP",
			wantAccepted: false,
			wantReason:   "year mismatch: 1985 != 1984",
		},
		{
			name:         "remake year rejected",
			year:         1984,
			releaseTitle: "Dune.2021.1080p.WEB-DL.x264-GRP",
			wantAccepted: false,
			wantReason:   "year mismatch: 2021 != 1984",
		},
		{
			name:         "sequel year rejected",
			year:         1984,
			releaseTitle: "Dune.Part.Two.2024.2160p.WEB-Dl.x265-FLUX",
			wantAccepted: false,
			wantReason:   "year mismatch: 2024 != 1984",
		},
		{
			name:         "release with no year rejected",
			year:         1984,
			releaseTitle: "Dune.1080p.BluRay.x264-GRP",
			wantAccepted: false,
			wantReason:   "release name has no year",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := MatchesYear(tt.year)
			candidate := NewCandidate(indexer.SearchResult{Title: tt.releaseTitle})
			reason := rule(candidate)

			if tt.wantAccepted && reason != "" {
				t.Fatalf("MatchesYear(%d)(%q) rejected with %q, want accepted", tt.year, tt.releaseTitle, reason)
			}
			if !tt.wantAccepted && reason != tt.wantReason {
				t.Errorf("MatchesYear(%d)(%q) = %q, want %q", tt.year, tt.releaseTitle, reason, tt.wantReason)
			}
		})
	}
}

func TestQualityAllowed(t *testing.T) {
	profile := quality.DefaultProfile()
	rule := QualityAllowed(profile)

	tests := []struct {
		name         string
		quality      quality.Quality
		wantAccepted bool
		wantReason   string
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
			wantReason:   "quality DVD is not allowed by profile HD-1080p",
		},
		{
			name:         "just above allowed boundary",
			quality:      quality.HDTV2160p,
			wantAccepted: false,
			wantReason:   "quality HDTV-2160p is not allowed by profile HD-1080p",
		},
		{
			name:         "2160p BluRay rejected",
			quality:      quality.Bluray2160p,
			wantAccepted: false,
			wantReason:   "quality Bluray-2160p is not allowed by profile HD-1080p",
		},
		{
			name:         "unknown quality rejected",
			quality:      quality.Unknown,
			wantAccepted: false,
			wantReason:   "quality Unknown is not allowed by profile HD-1080p",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reason := rule(Candidate{Quality: tt.quality})
			if tt.wantAccepted && reason != "" {
				t.Errorf("QualityAllowed(%v) rejected with %q, want accepted", tt.quality, reason)
			}
			if !tt.wantAccepted && reason != tt.wantReason {
				t.Errorf("QualityAllowed(%v) = %q, want %q", tt.quality, reason, tt.wantReason)
			}
		})
	}
}

func TestMinimumSeeders(t *testing.T) {
	tests := []struct {
		name         string
		min          int
		seeders      int
		protocol     string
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
			name:         "usenet has no seeders and is accepted",
			min:          5,
			seeders:      0,
			protocol:     indexer.ProtocolUsenet,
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
			reason := rule(Candidate{Result: indexer.SearchResult{Seeders: tt.seeders, Protocol: tt.protocol}})
			if tt.wantAccepted && reason != "" {
				t.Errorf("MinimumSeeders(%d) with %d seeders rejected with %q, want accepted", tt.min, tt.seeders, reason)
			}
			if !tt.wantAccepted && reason == "" {
				t.Errorf("MinimumSeeders(%d) with %d seeders accepted, want rejected", tt.min, tt.seeders)
			}
		})
	}
}

func TestNotPreviouslyFailed(t *testing.T) {
	failed := []string{"guid-broken", "guid-also-broken"}
	tests := []struct {
		name         string
		failed       []string
		guid         string
		wantAccepted bool
	}{
		{name: "failed release rejected", failed: failed, guid: "guid-broken", wantAccepted: false},
		{name: "second failed release rejected", failed: failed, guid: "guid-also-broken", wantAccepted: false},
		{name: "other release accepted", failed: failed, guid: "guid-fine", wantAccepted: true},
		{name: "no failures accepts everything", failed: nil, guid: "guid-broken", wantAccepted: true},
		{name: "missing GUID never matches", failed: []string{""}, guid: "", wantAccepted: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reason := NotPreviouslyFailed(tt.failed)(Candidate{Result: indexer.SearchResult{GUID: tt.guid}})
			if tt.wantAccepted && reason != "" {
				t.Errorf("GUID %q rejected with %q, want accepted", tt.guid, reason)
			}
			if !tt.wantAccepted && reason != "previously failed" {
				t.Errorf("GUID %q gave %q, want %q", tt.guid, reason, "previously failed")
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
		MatchesTitle(movie.Title),
		MatchesYear(movie.Year),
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
			reasonSubstrs:  []string{"quality Bluray-2160p is not allowed by profile HD-1080p", "above maximum"},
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

func makeDecision(guid string, q quality.Quality, seeders int, sizeBytes int64, rejections ...string) Decision {
	return Decision{
		Candidate: Candidate{
			Result: indexer.SearchResult{
				GUID:      guid,
				Seeders:   seeders,
				SizeBytes: sizeBytes,
			},
			Quality: q,
		},
		Rejections: rejections,
	}
}

func decisionGUIDs(decisions []Decision) []string {
	guids := make([]string, len(decisions))
	for i, d := range decisions {
		guids[i] = d.Candidate.Result.GUID
	}
	return guids
}

func TestCompareDecisions(t *testing.T) {
	const gib = int64(1 << 30)

	tests := []struct {
		name   string
		first  Decision
		second Decision
		want   int // sign: -1 (first before second), 0 (equal), +1 (second before first)
	}{
		{
			name:   "higher quality comes first even with fewer seeders",
			first:  makeDecision("high-q", quality.Bluray1080p, 10, 8*gib),
			second: makeDecision("low-q", quality.WEBDL1080p, 200, 8*gib),
			want:   -1,
		},
		{
			name:   "lower quality comes after higher quality even with more seeders",
			first:  makeDecision("low-q", quality.WEBDL1080p, 200, 8*gib),
			second: makeDecision("high-q", quality.Bluray1080p, 10, 8*gib),
			want:   1,
		},
		{
			name:   "same quality, more seeders comes first",
			first:  makeDecision("more-seeders", quality.Bluray1080p, 50, 8*gib),
			second: makeDecision("fewer-seeders", quality.Bluray1080p, 15, 8*gib),
			want:   -1,
		},
		{
			name:   "same quality, fewer seeders comes after",
			first:  makeDecision("fewer-seeders", quality.Bluray1080p, 15, 8*gib),
			second: makeDecision("more-seeders", quality.Bluray1080p, 50, 8*gib),
			want:   1,
		},
		{
			name:   "same quality and seeders, larger size comes first",
			first:  makeDecision("larger", quality.Bluray1080p, 50, 12*gib),
			second: makeDecision("smaller", quality.Bluray1080p, 50, 6*gib),
			want:   -1,
		},
		{
			name:   "same quality and seeders, smaller size comes after",
			first:  makeDecision("smaller", quality.Bluray1080p, 50, 6*gib),
			second: makeDecision("larger", quality.Bluray1080p, 50, 12*gib),
			want:   1,
		},
		{
			name:   "equal quality, seeders, and size",
			first:  makeDecision("a", quality.Bluray1080p, 50, 8*gib),
			second: makeDecision("b", quality.Bluray1080p, 50, 8*gib),
			want:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := compareDecisions(tt.first, tt.second)
			switch {
			case tt.want < 0 && got >= 0:
				t.Errorf("compareDecisions() = %d, want < 0", got)
			case tt.want > 0 && got <= 0:
				t.Errorf("compareDecisions() = %d, want > 0", got)
			case tt.want == 0 && got != 0:
				t.Errorf("compareDecisions() = %d, want 0", got)
			}
		})
	}
}

func TestRank(t *testing.T) {
	const gib = int64(1 << 30)

	t.Run("different quality: higher quality comes first even with fewer seeders", func(t *testing.T) {
		input := []Decision{
			makeDecision("webdl-many-seeders", quality.WEBDL1080p, 200, 8*gib),
			makeDecision("bluray-few-seeders", quality.Bluray1080p, 10, 8*gib),
		}

		got := decisionGUIDs(Rank(input))
		want := []string{"bluray-few-seeders", "webdl-many-seeders"}
		if !slices.Equal(got, want) {
			t.Errorf("Rank() order = %v, want %v", got, want)
		}
	})

	t.Run("same quality, different seeders: more seeders first", func(t *testing.T) {
		input := []Decision{
			makeDecision("few-seeders", quality.Bluray1080p, 10, 8*gib),
			makeDecision("many-seeders", quality.Bluray1080p, 100, 8*gib),
		}

		got := decisionGUIDs(Rank(input))
		want := []string{"many-seeders", "few-seeders"}
		if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
			t.Errorf("Rank() order = %v, want %v", got, want)
		}
	})

	t.Run("same quality and seeders, different size: larger comes first", func(t *testing.T) {
		input := []Decision{
			makeDecision("small", quality.Bluray1080p, 50, 4*gib),
			makeDecision("large", quality.Bluray1080p, 50, 12*gib),
		}

		got := decisionGUIDs(Rank(input))
		want := []string{"large", "small"}
		if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
			t.Errorf("Rank() order = %v, want %v", got, want)
		}
	})

	t.Run("rejected decisions are left out even if they would rank highest", func(t *testing.T) {
		input := []Decision{
			makeDecision("rejected-best", quality.Bluray2160p, 500, 40*gib, "quality not allowed"),
			makeDecision("accepted-low", quality.HDTV720p, 10, 2*gib),
			makeDecision("accepted-high", quality.Bluray1080p, 30, 10*gib),
			makeDecision("rejected-other", quality.Bluray1080p, 100, 15*gib, "year mismatch"),
		}

		got := decisionGUIDs(Rank(input))
		want := []string{"accepted-high", "accepted-low"}
		if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
			t.Errorf("Rank() order = %v, want %v", got, want)
		}
	})

	t.Run("input slice is not reordered", func(t *testing.T) {
		input := []Decision{
			makeDecision("first", quality.HDTV720p, 5, 2*gib),
			makeDecision("second", quality.Bluray1080p, 50, 10*gib),
			makeDecision("third", quality.WEBDL1080p, 20, 6*gib),
		}
		originalOrder := decisionGUIDs(input)

		_ = Rank(input)

		afterOrder := decisionGUIDs(input)
		for i := range originalOrder {
			if afterOrder[i] != originalOrder[i] {
				t.Fatalf("input reordered by Rank(): got %v, want original %v", afterOrder, originalOrder)
			}
		}
	})
}

func TestBest(t *testing.T) {
	const gib = int64(1 << 30)

	t.Run("returns highest ranked accepted decision", func(t *testing.T) {
		tests := []struct {
			name     string
			input    []Decision
			wantGUID string
		}{
			{
				name: "different quality",
				input: []Decision{
					makeDecision("webdl-many-seeders", quality.WEBDL1080p, 200, 8*gib),
					makeDecision("bluray-few-seeders", quality.Bluray1080p, 10, 8*gib),
				},
				wantGUID: "bluray-few-seeders",
			},
			{
				name: "same quality, different seeders",
				input: []Decision{
					makeDecision("few-seeders", quality.Bluray1080p, 10, 8*gib),
					makeDecision("many-seeders", quality.Bluray1080p, 100, 8*gib),
				},
				wantGUID: "many-seeders",
			},
			{
				name: "same quality and seeders, different size",
				input: []Decision{
					makeDecision("small", quality.Bluray1080p, 50, 4*gib),
					makeDecision("large", quality.Bluray1080p, 50, 12*gib),
				},
				wantGUID: "large",
			},
			{
				name: "skips higher ranked rejected decision",
				input: []Decision{
					makeDecision("rejected-top", quality.Bluray2160p, 500, 40*gib, "quality not allowed"),
					makeDecision("accepted", quality.WEBDL1080p, 20, 6*gib),
				},
				wantGUID: "accepted",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				got, ok := Best(tt.input)
				if !ok {
					t.Fatalf("Best() ok = false, want true")
				}
				if got.Candidate.Result.GUID != tt.wantGUID {
					t.Errorf("Best() GUID = %q, want %q", got.Candidate.Result.GUID, tt.wantGUID)
				}
			})
		}
	})

	t.Run("empty list returns false", func(t *testing.T) {
		if got, ok := Best(nil); ok {
			t.Errorf("Best(nil) = (%+v, true), want (_, false)", got)
		}
		if got, ok := Best([]Decision{}); ok {
			t.Errorf("Best([]) = (%+v, true), want (_, false)", got)
		}
	})

	t.Run("all-rejected list returns false", func(t *testing.T) {
		input := []Decision{
			makeDecision("rejected-1", quality.Bluray1080p, 100, 10*gib, "year mismatch"),
			makeDecision("rejected-2", quality.WEBDL1080p, 50, 6*gib, "seeders below minimum"),
		}
		if got, ok := Best(input); ok {
			t.Errorf("Best(all rejected) = (%+v, true), want (_, false)", got)
		}
	})
}

func TestMovieRules(t *testing.T) {
	const (
		mib = int64(1 << 20)
		gib = int64(1 << 30)
	)

	movie := library.Movie{
		TMDBID:    603,
		Title:     "The Matrix",
		Year:      1999,
		Monitored: true,
	}
	profile := quality.DefaultProfile()
	limits := Limits{
		MinimumSeeders:   5,
		MinimumSizeBytes: 1 * gib,
		MaximumSizeBytes: 10 * gib,
	}
	rules := MovieRules(movie, profile, limits)

	t.Run("candidate passing every rule gets no rejections", func(t *testing.T) {
		candidates := NewCandidates([]indexer.SearchResult{
			{
				Title:     "The.Matrix.1999.1080p.BluRay.x264-SPARKS",
				Seeders:   50,
				SizeBytes: 8 * gib,
			},
		})

		decisions := Evaluate(candidates, rules)
		if len(decisions) != 1 {
			t.Fatalf("Evaluate returned %d decisions, want 1", len(decisions))
		}
		if !decisions[0].Accepted() {
			t.Errorf("decision rejected with %v, want no rejections", decisions[0].Rejections)
		}
	})

	t.Run("candidate breaking every rule gets 5 rejections", func(t *testing.T) {
		candidates := NewCandidates([]indexer.SearchResult{
			{
				Title:     "Dune.2021.2160p.BluRay.x265-GRP",
				Seeders:   1,
				SizeBytes: 30 * gib,
			},
		})

		decisions := Evaluate(candidates, rules)
		if len(decisions) != 1 {
			t.Fatalf("Evaluate returned %d decisions, want 1", len(decisions))
		}

		wantSubstrs := []string{
			"title mismatch",
			"year mismatch",
			"quality Bluray-2160p is not allowed by profile HD-1080p",
			"seeders 1 below minimum 5",
			"above maximum 10.0 GB",
		}
		got := decisions[0].Rejections
		if len(got) != len(wantSubstrs) {
			t.Fatalf("got %d rejections %v, want %d", len(got), got, len(wantSubstrs))
		}
		for i, want := range wantSubstrs {
			if !strings.Contains(got[i], want) {
				t.Errorf("rejection[%d] = %q, want substring %q", i, got[i], want)
			}
		}
	})

	t.Run("uses custom limits rather than defaults", func(t *testing.T) {
		candidates := NewCandidates([]indexer.SearchResult{
			{
				// Passes DefaultLimits (3 seeders, 500 MiB..20 GiB) but fails custom limits (5 seeders, 1..10 GiB).
				Title:     "The.Matrix.1999.1080p.BluRay.x264-SMALL",
				Seeders:   4,
				SizeBytes: 700 * mib,
			},
			{
				// Passes DefaultLimits max (20 GiB) but exceeds custom max (10 GiB).
				Title:     "The.Matrix.1999.1080p.BluRay.x264-LARGE",
				Seeders:   10,
				SizeBytes: 15 * gib,
			},
		})

		decisions := Evaluate(candidates, rules)
		if len(decisions) != 2 {
			t.Fatalf("Evaluate returned %d decisions, want 2", len(decisions))
		}

		wantSmall := []string{"seeders 4 below minimum 5", "below minimum 1.0 GB"}
		if len(decisions[0].Rejections) != len(wantSmall) {
			t.Fatalf("small candidate got %d rejections %v, want %d", len(decisions[0].Rejections), decisions[0].Rejections, len(wantSmall))
		}
		for i, want := range wantSmall {
			if !strings.Contains(decisions[0].Rejections[i], want) {
				t.Errorf("small rejection[%d] = %q, want substring %q", i, decisions[0].Rejections[i], want)
			}
		}

		if len(decisions[1].Rejections) != 1 || !strings.Contains(decisions[1].Rejections[0], "above maximum 10.0 GB") {
			t.Errorf("large candidate rejections = %v, want single rejection containing %q", decisions[1].Rejections, "above maximum 10.0 GB")
		}
	})
}

func TestMatchesEpisode(t *testing.T) {
	tests := []struct {
		name         string
		season       int
		episode      int
		releaseTitle string
		wantAccepted bool
		wantReason   string
	}{
		{
			name:         "matching episode accepted",
			season:       1,
			episode:      2,
			releaseTitle: "Breaking.Bad.S01E02.720p.HDTV.x264-GRP",
			wantAccepted: true,
		},
		{
			name:         "wrong episode rejected",
			season:       1,
			episode:      2,
			releaseTitle: "Breaking.Bad.S01E03.720p.HDTV.x264-GRP",
			wantAccepted: false,
			wantReason:   "episode mismatch: 3 != 2",
		},
		{
			name:         "wrong season rejected",
			season:       1,
			episode:      2,
			releaseTitle: "Breaking.Bad.S02E02.720p.HDTV.x264-GRP",
			wantAccepted: false,
			wantReason:   "season mismatch: 2 != 1",
		},
		{
			name:         "season pack rejected",
			season:       1,
			episode:      2,
			releaseTitle: "Breaking.Bad.S01.1080p.BluRay.x264-GRP",
			wantAccepted: false,
			wantReason:   "season pack, not a single episode",
		},
		{
			name:         "movie release rejected",
			season:       1,
			episode:      2,
			releaseTitle: "Breaking.Bad.2019.1080p.BluRay.x264-GRP",
			wantAccepted: false,
			wantReason:   "release name has no season or episode",
		},
		{
			name:         "specials episode accepted",
			season:       0,
			episode:      1,
			releaseTitle: "Doctor.Who.S00E01.720p.HDTV.x264-GRP",
			wantAccepted: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := MatchesEpisode(tt.season, tt.episode)
			candidate := NewCandidate(indexer.SearchResult{Title: tt.releaseTitle})
			reason := rule(candidate)

			if tt.wantAccepted && reason != "" {
				t.Fatalf("MatchesEpisode(%d, %d)(%q) rejected with %q, want accepted", tt.season, tt.episode, tt.releaseTitle, reason)
			}
			if !tt.wantAccepted && reason != tt.wantReason {
				t.Errorf("MatchesEpisode(%d, %d)(%q) = %q, want %q", tt.season, tt.episode, tt.releaseTitle, reason, tt.wantReason)
			}
		})
	}
}

func TestEpisodeRules(t *testing.T) {
	const (
		mib = int64(1 << 20)
		gib = int64(1 << 30)
	)

	show := library.Show{
		TMDBID:    1396,
		Title:     "Breaking Bad",
		Year:      2008,
		Monitored: true,
	}
	profile := quality.DefaultProfile()
	limits := DefaultEpisodeLimits()
	rules := EpisodeRules(show, 1, 2, profile, limits)

	t.Run("candidate passing every rule gets no rejections", func(t *testing.T) {
		candidates := NewCandidates([]indexer.SearchResult{
			{
				Title:     "Breaking.Bad.S01E02.1080p.BluRay.x264-GRP",
				Seeders:   50,
				SizeBytes: 900 * mib,
			},
		})

		decisions := Evaluate(candidates, rules)
		if len(decisions) != 1 {
			t.Fatalf("Evaluate returned %d decisions, want 1", len(decisions))
		}
		if !decisions[0].Accepted() {
			t.Errorf("decision rejected with %v, want no rejections", decisions[0].Rejections)
		}
	})

	t.Run("candidate breaking every rule gets 5 rejections", func(t *testing.T) {
		candidates := NewCandidates([]indexer.SearchResult{
			{
				Title:     "Better.Call.Saul.S02E05.2160p.BluRay.x265-GRP",
				Seeders:   1,
				SizeBytes: 8 * gib,
			},
		})

		decisions := Evaluate(candidates, rules)
		if len(decisions) != 1 {
			t.Fatalf("Evaluate returned %d decisions, want 1", len(decisions))
		}

		wantSubstrs := []string{
			"title mismatch",
			"season mismatch: 2 != 1",
			"quality Bluray-2160p is not allowed by profile HD-1080p",
			"seeders 1 below minimum 3",
			"above maximum 5.0 GB",
		}
		got := decisions[0].Rejections
		if len(got) != len(wantSubstrs) {
			t.Fatalf("got %d rejections %v, want %d", len(got), got, len(wantSubstrs))
		}
		for i, want := range wantSubstrs {
			if !strings.Contains(got[i], want) {
				t.Errorf("rejection[%d] = %q, want substring %q", i, got[i], want)
			}
		}
	})
}

func TestUpgradesFrom(t *testing.T) {
	profile := quality.DefaultProfile()
	tests := []struct {
		name         string
		current      quality.Quality
		candidate    quality.Quality
		wantAccepted bool
		wantContains string
	}{
		{name: "better quality accepted", current: quality.WEBRip1080p, candidate: quality.WEBDL1080p, wantAccepted: true},
		{name: "much better quality accepted", current: quality.HDTV720p, candidate: quality.Bluray1080p, wantAccepted: true},
		{name: "same quality rejected", current: quality.WEBRip1080p, candidate: quality.WEBRip1080p, wantContains: "not an upgrade over WEBRip-1080p"},
		{name: "worse quality rejected", current: quality.WEBRip1080p, candidate: quality.HDTV720p, wantContains: "not an upgrade over WEBRip-1080p"},
		{name: "file at the cutoff rejects everything", current: quality.Bluray1080p, candidate: quality.Bluray2160p, wantContains: "already meets cutoff Bluray-1080p"},
		{name: "unknown file quality can be upgraded", current: quality.Unknown, candidate: quality.HDTV720p, wantAccepted: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reason := UpgradesFrom(profile, tt.current)(Candidate{Quality: tt.candidate})
			if tt.wantAccepted && reason != "" {
				t.Errorf("%s over %s rejected with %q, want accepted", tt.candidate, tt.current, reason)
			}
			if !tt.wantAccepted && !strings.Contains(reason, tt.wantContains) {
				t.Errorf("%s over %s gave %q, want it to contain %q", tt.candidate, tt.current, reason, tt.wantContains)
			}
		})
	}
}

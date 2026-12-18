package parser

import "testing"

func TestFindEpisode(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantSeason  int
		wantEpisode int
		wantStart   int
		wantEnd     int
		wantOK      bool
	}{
		{name: "single episode", input: "Breaking.Bad.S01E02.720p.HDTV.x264-GROUP", wantSeason: 1, wantEpisode: 2, wantStart: 13, wantEnd: 19, wantOK: true},
		{name: "season pack", input: "Breaking.Bad.S01.1080p.BluRay.x264-GROUP", wantSeason: 1, wantEpisode: 0, wantStart: 13, wantEnd: 16, wantOK: true},
		{name: "lowercase", input: "the.office.s03e14.720p", wantSeason: 3, wantEpisode: 14, wantStart: 11, wantEnd: 17, wantOK: true},
		{name: "three digit episode", input: "One.Piece.S01E105.1080p", wantSeason: 1, wantEpisode: 105, wantStart: 10, wantEnd: 17, wantOK: true},
		{name: "specials", input: "Doctor.Who.S00E01.720p", wantSeason: 0, wantEpisode: 1, wantStart: 11, wantEnd: 17, wantOK: true},
		{name: "movie", input: "The.Matrix.1999.1080p.BluRay.x264-GROUP", wantOK: false},
		{name: "S inside a word", input: "Seinfeld.Super.Size.1080p", wantOK: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			season, episode, start, end, ok := findEpisode(test.input)
			if season != test.wantSeason || episode != test.wantEpisode || start != test.wantStart || end != test.wantEnd || ok != test.wantOK {
				t.Errorf("findEpisode(%q) = (%d, %d, %d, %d, %v), want (%d, %d, %d, %d, %v)",
					test.input, season, episode, start, end, ok,
					test.wantSeason, test.wantEpisode, test.wantStart, test.wantEnd, test.wantOK)
			}
		})
	}
}

func TestParseReleaseTV(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Release
	}{
		{
			name:  "single episode",
			input: "Breaking.Bad.S01E02.720p.HDTV.x264-GROUP",
			want: Release{
				Title:      "Breaking Bad",
				Resolution: "720p",
				Source:     "HDTV",
				Codec:      "H.264",
				Group:      "GROUP",
				IsTV:       true,
				Season:     1,
				Episode:    2,
			},
		},
		{
			name:  "season pack",
			input: "Breaking.Bad.S01.1080p.BluRay.x264-GROUP",
			want: Release{
				Title:      "Breaking Bad",
				Resolution: "1080p",
				Source:     "BluRay",
				Codec:      "H.264",
				Group:      "GROUP",
				IsTV:       true,
				Season:     1,
				Episode:    0,
			},
		},
		{
			name:  "year before the marker",
			input: "Doctor.Who.2005.S01E01.720p.WEB-DL.x264-GROUP",
			want: Release{
				Title:      "Doctor Who",
				Year:       2005,
				Resolution: "720p",
				Source:     "WEB-DL",
				Codec:      "H.264",
				Group:      "GROUP",
				IsTV:       true,
				Season:     1,
				Episode:    1,
			},
		},
		{
			name:  "episode title after the marker",
			input: "The.Office.US.S03E14.Ben.Franklin.720p.WEB-DL.x264-GROUP",
			want: Release{
				Title:      "The Office US",
				Resolution: "720p",
				Source:     "WEB-DL",
				Codec:      "H.264",
				Group:      "GROUP",
				IsTV:       true,
				Season:     3,
				Episode:    14,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := ParseRelease(test.input)
			if got != test.want {
				t.Errorf("ParseRelease(%q)\n got: %+v\nwant: %+v", test.input, got, test.want)
			}
		})
	}
}

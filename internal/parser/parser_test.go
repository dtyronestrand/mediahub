package parser

import "testing"

func TestParser(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Release
	}{
		{
			name:  "standard format",
			input: "The.Matrix.1999.1080p.BluRay.x264-GROUP",
			want: Release{
				Title:      "The Matrix",
				Year:       1999,
				Resolution: "1080p",
				Source:     "BluRay",
				Codec:      "H.264",
				Group:      "GROUP",
			},
		},
		{
			name:  "extra tokens",
			input: "Dune.Part.Two.2024.2160p.WEB-DL.DDP5.1.Atmos.x265-FLUX",
			want: Release{
				Title:      "Dune Part Two",
				Year:       2024,
				Resolution: "2160p",
				Source:     "WEB-DL",
				Codec:      "H.265",
				Group:      "FLUX",
			},
		},
		{
			name:  "year in title",
			input: "Blade.Runner.2049.2017.1080p.BluRay.x264-SPARKS",
			want: Release{
				Title:      "Blade Runner 2049",
				Year:       2017,
				Resolution: "1080p",
				Source:     "BluRay",
				Codec:      "H.264",
				Group:      "SPARKS",
			},
		},
		{
			name:  "lowercase",
			input: "dune.2021.720p.bluray.x264-grp",
			want: Release{
				Title:      "dune",
				Year:       2021,
				Resolution: "720p",
				Source:     "BluRay",
				Codec:      "H.264",
				Group:      "grp",
			},
		},
		{
			name:  "spaces as separators and no group",
			input: "Spirited Away 2001 1080p BluRay x265",
			want: Release{
				Title:      "Spirited Away",
				Year:       2001,
				Resolution: "1080p",
				Source:     "BluRay",
				Codec:      "H.265",
				Group:      "",
			},
		},
		{
			name:  "underscores as separators and h.264 with dot",
			input: "Inception_2010_720p_WEB-DL_h.264-TEAM",
			want: Release{
				Title:      "Inception",
				Year:       2010,
				Resolution: "720p",
				Source:     "WEB-DL",
				Codec:      "H.264",
				Group:      "TEAM",
			},
		},
		{
			name:  "title starts with year and UHD and 2160p in string",
			input: "2001.A.Space.Odyssey.1968.2160p.UHD.BluRay.REMUX.HEVC-ABC",
			want: Release{
				Title:      "2001 A Space Odyssey",
				Year:       1968,
				Resolution: "2160p",
				Source:     "BluRay",
				Codec:      "H.265",
				Group:      "ABC",
			},
		},
		{
			name:  "4K resolution",
			input: "Interstellar.2014.4K.BluRay.x265-GROUP",
			want: Release{
				Title:      "Interstellar",
				Year:       2014,
				Resolution: "2160p",
				Source:     "BluRay",
				Codec:      "H.265",
				Group:      "GROUP",
			},
		},
		{
			name:  "UHD resolution without 2160p",
			input: "Mad.Max.Fury.Road.2015.UHD.BluRay.HEVC-TEAM",
			want: Release{
				Title:      "Mad Max Fury Road",
				Year:       2015,
				Resolution: "2160p",
				Source:     "BluRay",
				Codec:      "H.265",
				Group:      "TEAM",
			},
		},
		{
			name:  "resolution in brackets",
			input: "The.Dark.Knight.2008.[1080p].BluRay.x264-GROUP",
			want: Release{
				Title:      "The Dark Knight",
				Year:       2008,
				Resolution: "1080p",
				Source:     "BluRay",
				Codec:      "H.264",
				Group:      "GROUP",
			},
		},
		{
			name:  "title is only a year",
			input: "1917.2019.1080p.BluRay.x264-GRP",
			want: Release{
				Title:      "1917",
				Year:       2019,
				Resolution: "1080p",
				Source:     "BluRay",
				Codec:      "H.264",
				Group:      "GRP",
			},
		},
		{
			name:  "parser output with parentheses and brackets",
			input: "Movie (2020) [1080p]",
			want: Release{
				Title:      "Movie",
				Year:       2020,
				Resolution: "1080p",
				Source:     "",
				Codec:      "",
				Group:      "",
			},
		},
		{
			name:  "no year",
			input: "Some.Documentary.1080p.WEB-DL-GRP",
			want: Release{
				Title:      "Some Documentary",
				Year:       0,
				Resolution: "1080p",
				Source:     "WEB-DL",
				Codec:      "",
				Group:      "GRP",
			},
		},
		{
			name:  "WEB-Rip hyphenated source",
			input: "The.Social.Network.2010.1080p.WEB-Rip.x264-GRP",
			want: Release{
				Title:      "The Social Network",
				Year:       2010,
				Resolution: "1080p",
				Source:     "WEBRip",
				Codec:      "H.264",
				Group:      "GRP",
			},
		},
		{
			name:  "source word in title",
			input: "Charlotte's.Web.2006.1080p.BluRay.x264-GRP",
			want: Release{
				Title:      "Charlotte's Web",
				Year:       2006,
				Resolution: "1080p",
				Source:     "BluRay",
				Codec:      "H.264",
				Group:      "GRP",
			},
		},
		{
			name:  "HDTV source",
			input: "Planet.Earth.2006.720p.HDTV.x264-GRP",
			want: Release{
				Title:      "Planet Earth",
				Year:       2006,
				Resolution: "720p",
				Source:     "HDTV",
				Codec:      "H.264",
				Group:      "GRP",
			},
		},
		{
			name:  "normal group",
			input: "Arrival.2016.1080p.BluRay.x264-DEMAND",
			want: Release{
				Title:      "Arrival",
				Year:       2016,
				Resolution: "1080p",
				Source:     "BluRay",
				Codec:      "H.264",
				Group:      "DEMAND",
			},
		},
		{
			name:  "ends with WEB-DL no group",
			input: "Parasite.2019.1080p.WEB-DL",
			want: Release{
				Title:      "Parasite",
				Year:       2019,
				Resolution: "1080p",
				Source:     "WEB-DL",
				Codec:      "",
				Group:      "",
			},
		},
		{
			name:  "no hyphen no group",
			input: "Whiplash.2014.1080p.BluRay.x264",
			want: Release{
				Title:      "Whiplash",
				Year:       2014,
				Resolution: "1080p",
				Source:     "BluRay",
				Codec:      "H.264",
				Group:      "",
			},
		},
		{
			name:  "group with file extension",
			input: "Ex.Machina.2014.1080p.BluRay.x264-SPARKS.mkv",
			want: Release{
				Title:      "Ex Machina",
				Year:       2014,
				Resolution: "1080p",
				Source:     "BluRay",
				Codec:      "H.264",
				Group:      "SPARKS",
			},
		},
		{
			name:  "dash separated title year and resolution",
			input: "The Movie - 2020 - 1080p",
			want: Release{
				Title:      "The Movie",
				Year:       2020,
				Resolution: "1080p",
			},
		},
		{
			name:  "curly brace separators",
			input: "Dune 1984{1080p}{Multisubs}--TBS",
			want: Release{
				Title:      "Dune",
				Year:       1984,
				Resolution: "1080p",
				Group:      "TBS",
			},
		},
		{
			name:  "space-separated H 265 codec",
			input: "Dune 1984 1080p MAX WEB-DL DDP 5 1 H 265-PiRaTeS",
			want: Release{
				Title:      "Dune",
				Year:       1984,
				Resolution: "1080p",
				Source:     "WEB-DL",
				Codec:      "H.265",
				Group:      "PiRaTeS",
			},
		},
		{
			name:  "space-separated H 264 codec",
			input: "Dune 1984 1080p WEB-DL H 264-PiRaTeS",
			want: Release{
				Title:      "Dune",
				Year:       1984,
				Resolution: "1080p",
				Source:     "WEB-DL",
				Codec:      "H.264",
				Group:      "PiRaTeS",
			},
		},
		{
			name:  "trailing uploader site tag after group",
			input: "Dune.1984.TUBI.WEB-DL.AAC.2.0.H.264-PiRaTeS[TGx]",
			want: Release{
				Title:  "Dune",
				Year:   1984,
				Source: "WEB-DL",
				Codec:  "H.264",
				Group:  "PiRaTeS",
			},
		},
		{
			name:  "trailing site tag with hyphenated source and no group",
			input: "Parasite.2019.1080p.WEB-DL[rarbg]",
			want: Release{
				Title:      "Parasite",
				Year:       2019,
				Resolution: "1080p",
				Source:     "WEB-DL",
			},
		},
		{
			name:  "source word in title without source in metadata",
			input: "Charlotte's.Web.2006.720p.x264-GRP",
			want: Release{
				Title:      "Charlotte's Web",
				Year:       2006,
				Resolution: "720p",
				Source:     "",
				Codec:      "H.264",
				Group:      "GRP",
			},
		},
		{
			name:  "DVD in title without source in metadata",
			input: "The.DVD.Murders.2012.720p.x264-GRP",
			want: Release{
				Title:      "The DVD Murders",
				Year:       2012,
				Resolution: "720p",
				Source:     "",
				Codec:      "H.264",
				Group:      "GRP",
			},
		},
		{
			// Known limitation: source before year is not parsed so title words like "Web" or "DVD" aren't stripped.
			name:  "source before year",
			input: "Dune.Dvd.1984.NL.Sub.Optional",
			want: Release{
				Title:  "Dune Dvd",
				Year:   1984,
				Source: "",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseRelease(tt.input)
			if got != tt.want {
				t.Errorf("ParseRelease(%q) = %+v, want %+v", tt.input, got, tt.want)
			}
		})
	}
}

func TestIsVideo(t *testing.T) {
	videoTests := []struct {
		input string
		want  bool
	}{
		{".mkv", true},
		{".MKV", true},
		{"mkv", true},
		{".mp3", false},
		{"", false},
	}

	for _, tt := range videoTests {
		t.Run(tt.input, func(t *testing.T) {
			if got := IsVideo(tt.input); got != tt.want {
				t.Errorf("IsVideo(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

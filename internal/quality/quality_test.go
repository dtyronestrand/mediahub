package quality

import (
	"strings"
	"testing"

	"github.com/dtyronestrand/mediahub/internal/parser"
)

func TestFromRelease(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Quality
	}{
		{
			name:  "1080p BluRay",
			input: "Dune.1984.EXTENDED.1080p.BluRay.H264.AAC-RARBG",
			want:  Bluray1080p,
		},
		{
			name:  "1080p WEB-DL",
			input: "Dune 1984 1080p MAX WEB-DL DDP 5 1 H 265-PiRaTeS",
			want:  WEBDL1080p,
		},
		{
			name:  "720p BluRay",
			input: "Dune.1984.720p.BluRay.DTS.x264-ESiR",
			want:  Bluray720p,
		},
		{
			name:  "DVDRip without resolution",
			input: "dune.1984.swesub.dvdrip-miraclecage",
			want:  DVD,
		},
		{
			name:  "no source",
			input: "Dune (1984) Extended 1080p H264 AC-3.mkv",
			want:  Unknown,
		},
		{
			name:  "no resolution",
			input: "Dune.1984.TUBI.WEB-DL.AAC.2.0.H.264-PiRaTeS[TGx]",
			want:  Unknown,
		},
		{
			name:  "2160p UHD BluRay",
			input: "Dune.1984.2160p.UHD.BluRay.x265-OTHER",
			want:  Bluray2160p,
		},
		{
			name:  "2160p WEB-DL",
			input: "Dune.Part.Two.2024.2160p.WEB-DL.DDP5.1.Atmos.x265-FLUX",
			want:  WEBDL2160p,
		},
		{
			name:  "1080p WEBRip",
			input: "Dune.1984.1080p.WEBRip.x264-RARBG",
			want:  WEBRip1080p,
		},
		{
			name:  "720p HDTV",
			input: "Dune.1984.720p.HDTV.x264-GROUP",
			want:  HDTV720p,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rel := parser.ParseRelease(tt.input)
			got := FromRelease(rel)
			if got != tt.want {
				t.Errorf("FromRelease(ParseRelease(%q)) = %v, want %v (parsed: %+v)", tt.input, got, tt.want, rel)
			}
		})
	}
}

func TestQualityOrdering(t *testing.T) {
	tests := []struct {
		name   string
		higher Quality
		lower  Quality
	}{
		{
			name:   "BluRay beats WEB-DL at same resolution",
			higher: Bluray1080p,
			lower:  WEBDL1080p,
		},
		{
			name:   "resolution beats source",
			higher: WEBDL1080p,
			lower:  Bluray720p,
		},
		{
			name:   "DVD beats Unknown",
			higher: DVD,
			lower:  Unknown,
		},
		{
			name:   "720p HDTV beats DVD",
			higher: HDTV720p,
			lower:  DVD,
		},
		{
			name:   "2160p beats 1080p across sources",
			higher: HDTV2160p,
			lower:  Bluray1080p,
		},
		{
			name:   "2160p BluRay beats 2160p WEB-DL",
			higher: Bluray2160p,
			lower:  WEBDL2160p,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !(tt.higher > tt.lower) {
				t.Errorf("expected %v (%d) > %v (%d)", tt.higher, tt.higher, tt.lower, tt.lower)
			}
		})
	}
}

func TestQualityString(t *testing.T) {
	tests := []struct {
		name    string
		quality Quality
		want    string
	}{
		{
			name:    "Unknown",
			quality: Unknown,
			want:    "Unknown",
		},
		{
			name:    "DVD",
			quality: DVD,
			want:    "DVD",
		},
		{
			name:    "Bluray-1080p",
			quality: Bluray1080p,
			want:    "Bluray-1080p",
		},
		{
			name:    "WEBDL-1080p",
			quality: WEBDL1080p,
			want:    "WEBDL-1080p",
		},
		{
			name:    "out of range value",
			quality: Quality(99),
			want:    "Quality(99)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.quality.String(); got != tt.want {
				t.Errorf("Quality(%d).String() = %q, want %q", tt.quality, got, tt.want)
			}
		})
	}
}

func TestAllQualitiesHaveNames(t *testing.T) {
	for q := Unknown; q <= Bluray2160p; q++ {
		name := q.String()
		if name == "" || strings.HasPrefix(name, "Quality(") {
			t.Errorf("quality %d has no name in qualityStrings (got %q)", int(q), name)
		}
	}
}

func TestParse(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		want      Quality
		wantFound bool
	}{
		{name: "WEBRip 1080p", input: "WEBRip-1080p", want: WEBRip1080p, wantFound: true},
		{name: "Bluray 720p", input: "Bluray-720p", want: Bluray720p, wantFound: true},
		{name: "DVD", input: "DVD", want: DVD, wantFound: true},
		{name: "Unknown by name", input: "Unknown", want: Unknown, wantFound: true},
		{name: "not a quality name", input: "Super-HD", want: Unknown, wantFound: false},
		{name: "empty", input: "", want: Unknown, wantFound: false},
		{name: "different capitals", input: "webrip-1080p", want: Unknown, wantFound: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, found := Parse(tt.input)
			if got != tt.want || found != tt.wantFound {
				t.Errorf("Parse(%q) = %v, %v; want %v, %v", tt.input, got, found, tt.want, tt.wantFound)
			}
		})
	}

	t.Run("every quality's name parses back to it", func(t *testing.T) {
		for quality := Unknown; quality <= Bluray2160p; quality++ {
			if got, found := Parse(quality.String()); !found || got != quality {
				t.Errorf("Parse(%q) = %v, %v; want %v, true", quality.String(), got, found, quality)
			}
		}
	})
}

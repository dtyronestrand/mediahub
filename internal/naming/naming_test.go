package naming

import "testing"

func TestCleanName(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "plain title unchanged", input: "Dune", want: "Dune"},
		{name: "colon and space becomes dash", input: "Mission: Impossible", want: "Mission - Impossible"},
		{name: "colon with no space", input: "10:30", want: "10-30"},
		{name: "slash replaced", input: "AC/DC: Let There Be Rock", want: "AC+DC - Let There Be Rock"},
		{name: "backslash replaced", input: `Back\Slash`, want: "Back+Slash"},
		{name: "forbidden characters removed", input: `Who? "Me" <You> *|*`, want: "Who Me You"},
		{name: "trailing dots removed", input: "What If...?", want: "What If"},
		{name: "outer spaces trimmed", input: "  Dune  ", want: "Dune"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := CleanName(test.input)
			if got != test.want {
				t.Errorf("CleanName(%q) = %q, want %q", test.input, got, test.want)
			}
		})
	}
}

func TestMovieFolder(t *testing.T) {
	tests := []struct {
		name  string
		title string
		year  int
		want  string
	}{
		{name: "plain title", title: "Dune", year: 1984, want: "Dune (1984)"},
		{name: "colon in title", title: "Mission: Impossible", year: 1996, want: "Mission - Impossible (1996)"},
		{name: "slash in title", title: "AC/DC: Let There Be Rock", year: 1980, want: "AC+DC - Let There Be Rock (1980)"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := MovieFolder(test.title, test.year)
			if got != test.want {
				t.Errorf("MovieFolder(%q, %d) = %q, want %q", test.title, test.year, got, test.want)
			}
		})
	}
}

func TestMovieFile(t *testing.T) {
	tests := []struct {
		name        string
		title       string
		year        int
		qualityName string
		extension   string
		want        string
	}{
		{name: "plain title", title: "Dune", year: 1984, qualityName: "Bluray-1080p", extension: ".mkv", want: "Dune (1984) Bluray-1080p.mkv"},
		{name: "colon in title", title: "Mission: Impossible", year: 1996, qualityName: "WEBDL-1080p", extension: ".mkv", want: "Mission - Impossible (1996) WEBDL-1080p.mkv"},
		{name: "uppercase extension lowered", title: "Dune", year: 1984, qualityName: "Bluray-1080p", extension: ".MKV", want: "Dune (1984) Bluray-1080p.mkv"},
		{name: "empty quality leaves no trailing space", title: "Dune", year: 1984, qualityName: "", extension: ".mp4", want: "Dune (1984).mp4"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := MovieFile(test.title, test.year, test.qualityName, test.extension)
			if got != test.want {
				t.Errorf("MovieFile(%q, %d, %q, %q) = %q, want %q",
					test.title, test.year, test.qualityName, test.extension, got, test.want)
			}
		})
	}
}

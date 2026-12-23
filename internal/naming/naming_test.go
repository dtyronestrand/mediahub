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

func TestShowFolder(t *testing.T) {
	if got := ShowFolder("Law & Order: Special Victims Unit", 1999); got != "Law & Order - Special Victims Unit (1999)" {
		t.Errorf("ShowFolder() = %q, want %q", got, "Law & Order - Special Victims Unit (1999)")
	}
}

func TestSeasonFolder(t *testing.T) {
	tests := []struct {
		name   string
		season int
		want   string
	}{
		{name: "single digit padded", season: 5, want: "Season 05"},
		{name: "two digits", season: 25, want: "Season 25"},
		{name: "season 0 is specials", season: 0, want: "Specials"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := SeasonFolder(test.season); got != test.want {
				t.Errorf("SeasonFolder(%d) = %q, want %q", test.season, got, test.want)
			}
		})
	}
}

func TestEpisodeFile(t *testing.T) {
	tests := []struct {
		name        string
		showTitle   string
		season      int
		episode     int
		qualityName string
		extension   string
		want        string
	}{
		{name: "plain", showTitle: "Breaking Bad", season: 5, episode: 2, qualityName: "HDTV-720p", extension: ".mkv", want: "Breaking Bad - S05E02 - HDTV-720p.mkv"},
		{name: "colon in title", showTitle: "Law & Order: Special Victims Unit", season: 25, episode: 5, qualityName: "WEBDL-1080p", extension: ".mkv", want: "Law & Order - Special Victims Unit - S25E05 - WEBDL-1080p.mkv"},
		{name: "uppercase extension lowered", showTitle: "Doctor Who", season: 0, episode: 1, qualityName: "HDTV-720p", extension: ".MP4", want: "Doctor Who - S00E01 - HDTV-720p.mp4"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := EpisodeFile(test.showTitle, test.season, test.episode, test.qualityName, test.extension)
			if got != test.want {
				t.Errorf("EpisodeFile() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestAuthorFolder(t *testing.T) {
	tests := []struct {
		name    string
		authors []string
		want    string
	}{
		{"first author only", []string{"Terry Pratchett", "Neil Gaiman"}, "Terry Pratchett"},
		{"unsafe characters cleaned", []string{"AC/DC"}, "AC+DC"},
		{"no authors", nil, "Unknown Author"},
		{"author that cleans to nothing", []string{"???"}, "Unknown Author"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := AuthorFolder(test.authors); got != test.want {
				t.Errorf("AuthorFolder(%v) = %q, want %q", test.authors, got, test.want)
			}
		})
	}
}

func TestBookFolder(t *testing.T) {
	tests := []struct {
		name  string
		title string
		year  int
		want  string
	}{
		{"title and year", "Project Hail Mary", 2021, "Project Hail Mary (2021)"},
		{"colon replaced", "Dune: Messiah", 1969, "Dune - Messiah (1969)"},
		{"unknown year", "Anonymous Pamphlet", 0, "Anonymous Pamphlet"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := BookFolder(test.title, test.year); got != test.want {
				t.Errorf("BookFolder(%q, %d) = %q, want %q", test.title, test.year, got, test.want)
			}
		})
	}
}

func TestBookFile(t *testing.T) {
	if got := BookFile("Project Hail Mary", 2021, ".EPUB"); got != "Project Hail Mary (2021).epub" {
		t.Errorf("BookFile() = %q, want %q", got, "Project Hail Mary (2021).epub")
	}
}

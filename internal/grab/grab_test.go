package grab

import (
	"path/filepath"
	"testing"

	"github.com/dtyronestrand/mediahub/internal/indexer"
	"github.com/dtyronestrand/mediahub/internal/library"
)

func TestEpisodeTag(t *testing.T) {
	tests := []struct {
		name       string
		showTMDBID int
		season     int
		episode    int
		want       string
	}{
		{name: "single digits padded", showTMDBID: 1396, season: 1, episode: 2, want: "tv-1396-s01e02"},
		{name: "specials", showTMDBID: 57243, season: 0, episode: 1, want: "tv-57243-s00e01"},
		{name: "three digit episode", showTMDBID: 37854, season: 1, episode: 105, want: "tv-37854-s01e105"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := EpisodeTag(test.showTMDBID, test.season, test.episode)
			if got != test.want {
				t.Errorf("EpisodeTag(%d, %d, %d) = %q, want %q", test.showTMDBID, test.season, test.episode, got, test.want)
			}
		})
	}
}

type stubSearcher struct {
	results   []indexer.SearchResult
	err       error
	calls     int
	lastQuery string
}

func (s *stubSearcher) SearchTV(query string) ([]indexer.SearchResult, error) {
	s.calls++
	s.lastQuery = query
	return s.results, s.err
}

type stubAdder struct {
	loginErr     error
	addErr       error
	loginCalls   int
	addCalls     int
	lastURL      string
	lastCategory string
	lastTag      string
}

func (s *stubAdder) Login() error {
	s.loginCalls++
	return s.loginErr
}

func (s *stubAdder) AddTorrent(downloadURL, category, tag string) error {
	s.addCalls++
	s.lastURL = downloadURL
	s.lastCategory = category
	s.lastTag = tag
	return s.addErr
}
func openBreakingBadLibrary(t *testing.T) *library.Library {
	t.Helper()
	lib, err := library.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("library.Open() error = %v", err)
	}
	t.Cleanup(func() { lib.Close() })
	episodes := []library.Episode{
		{SeasonNumber: 1, EpisodeNumber: 1, Title: "Pilot", Monitored: true},
		{SeasonNumber: 1, EpisodeNumber: 2, Title: "Cat's in the Bag...", Monitored: true},
	}
	if err := lib.AddShow(library.Show{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, Monitored: true}, episodes); err != nil {
		t.Fatalf("AddShow() error = %v", err)
	}
	return lib
}

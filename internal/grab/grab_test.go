package grab

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/dtyronestrand/mediahub/internal/indexer"
	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/quality"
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
func TestEpisode(t *testing.T) {
	const mib = int64(1 << 20)
	goodRelease := indexer.SearchResult{
		Title:       "Breaking.Bad.S01E02.1080p.BluRay.x264-GRP",
		GUID:        "guid-grp",
		SizeBytes:   900 * mib,
		Seeders:     40,
		DownloadURL: "https://indexer.example/download/grp?apikey=secret123",
	}

	t.Run("sends the best release and records it", func(t *testing.T) {
		lib := openBreakingBadLibrary(t)
		searcher := &stubSearcher{results: []indexer.SearchResult{goodRelease}}
		adder := &stubAdder{}

		result, err := Episode(lib, searcher, adder, quality.DefaultProfile(), 1396, 1, 2)
		if err != nil {
			t.Fatalf("Episode() error = %v", err)
		}

		if searcher.lastQuery != "Breaking Bad S01E02" {
			t.Errorf("search query = %q, want %q", searcher.lastQuery, "Breaking Bad S01E02")
		}
		if adder.loginCalls != 1 || adder.addCalls != 1 || adder.lastURL != goodRelease.DownloadURL {
			t.Errorf("Login calls = %d, AddTorrent calls = %d, url = %q; want 1 login and 1 add with the release's URL", adder.loginCalls, adder.addCalls, adder.lastURL)
		}
		if adder.lastCategory != Category || adder.lastTag != "tv-1396-s01e02" {
			t.Errorf("category = %q, tag = %q; want %q and %q", adder.lastCategory, adder.lastTag, Category, "tv-1396-s01e02")
		}
		if result.Download.ID == 0 || result.Download.ReleaseTitle != goodRelease.Title || result.Download.Quality != "Bluray-1080p" {
			t.Errorf("result.Download = %+v, want the saved GRP release at Bluray-1080p", result.Download)
		}
		if result.Candidate.Result.Seeders != 40 {
			t.Errorf("result.Candidate seeders = %d, want 40", result.Candidate.Result.Seeders)
		}

		active, found, err := lib.ActiveEpisodeDownload(1396, 1, 2)
		if err != nil {
			t.Fatalf("ActiveEpisodeDownload() error = %v", err)
		}
		if !found || active.ID != result.Download.ID {
			t.Errorf("active download = %+v (found %v), want the returned download", active, found)
		}
	})

	t.Run("skips a release that failed before", func(t *testing.T) {
		lib := openBreakingBadLibrary(t)
		failed, err := lib.AddEpisodeDownload(library.EpisodeDownload{
			ShowTMDBID:    1396,
			SeasonNumber:  1,
			EpisodeNumber: 2,
			ReleaseTitle:  goodRelease.Title,
			GUID:          goodRelease.GUID,
			Quality:       "Bluray-1080p",
			SizeBytes:     goodRelease.SizeBytes,
		})
		if err != nil {
			t.Fatalf("AddEpisodeDownload() error = %v", err)
		}
		if err := lib.UpdateEpisodeDownloadStatus(failed.ID, library.DownloadStatusFailed); err != nil {
			t.Fatalf("UpdateEpisodeDownloadStatus() error = %v", err)
		}
		otherRelease := indexer.SearchResult{
			Title:       "Breaking.Bad.S01E02.720p.WEB.x264-OTHER",
			GUID:        "guid-other",
			SizeBytes:   600 * mib,
			Seeders:     40,
			DownloadURL: "https://indexer.example/download/other?apikey=secret123",
		}
		searcher := &stubSearcher{results: []indexer.SearchResult{goodRelease, otherRelease}}
		adder := &stubAdder{}

		result, err := Episode(lib, searcher, adder, quality.DefaultProfile(), 1396, 1, 2)
		if err != nil {
			t.Fatalf("Episode() error = %v", err)
		}

		if adder.lastURL != otherRelease.DownloadURL {
			t.Errorf("sent %q, want the release that has not failed", adder.lastURL)
		}
		if result.Download.GUID != otherRelease.GUID {
			t.Errorf("recorded GUID %q, want %q", result.Download.GUID, otherRelease.GUID)
		}
	})

	t.Run("already downloading", func(t *testing.T) {
		lib := openBreakingBadLibrary(t)
		if _, err := lib.AddEpisodeDownload(library.EpisodeDownload{
			ShowTMDBID:    1396,
			SeasonNumber:  1,
			EpisodeNumber: 2,
			ReleaseTitle:  "Breaking.Bad.S01E02.720p.HDTV.x264-OLD",
			GUID:          "guid-old",
			Quality:       "HDTV-720p",
			SizeBytes:     400 * mib,
		}); err != nil {
			t.Fatalf("AddEpisodeDownload() error = %v", err)
		}
		searcher := &stubSearcher{results: []indexer.SearchResult{goodRelease}}
		adder := &stubAdder{}

		_, err := Episode(lib, searcher, adder, quality.DefaultProfile(), 1396, 1, 2)

		var already *AlreadyDownloadingError
		if !errors.As(err, &already) {
			t.Fatalf("Episode() error = %v, want *AlreadyDownloadingError", err)
		}
		if already.Query != "Breaking Bad S01E02" || already.ReleaseTitle != "Breaking.Bad.S01E02.720p.HDTV.x264-OLD" {
			t.Errorf("error fields = %+v", *already)
		}
		if searcher.calls != 0 || adder.addCalls != 0 {
			t.Errorf("search calls = %d, add calls = %d; want 0 and 0", searcher.calls, adder.addCalls)
		}
	})

	t.Run("no acceptable release", func(t *testing.T) {
		lib := openBreakingBadLibrary(t)
		wrongEpisode := goodRelease
		wrongEpisode.Title = "Breaking.Bad.S01E03.1080p.BluRay.x264-GRP"
		searcher := &stubSearcher{results: []indexer.SearchResult{wrongEpisode}}
		adder := &stubAdder{}

		_, err := Episode(lib, searcher, adder, quality.DefaultProfile(), 1396, 1, 2)

		var noRelease *NoAcceptableReleaseError
		if !errors.As(err, &noRelease) {
			t.Fatalf("Episode() error = %v, want *NoAcceptableReleaseError", err)
		}
		if noRelease.Query != "Breaking Bad S01E02" {
			t.Errorf("Query = %q, want %q", noRelease.Query, "Breaking Bad S01E02")
		}
		if adder.loginCalls != 0 || adder.addCalls != 0 {
			t.Errorf("login calls = %d, add calls = %d; want 0 and 0", adder.loginCalls, adder.addCalls)
		}
		if _, found, _ := lib.ActiveEpisodeDownload(1396, 1, 2); found {
			t.Error("a download was recorded, want none")
		}
	})

	t.Run("show not in library", func(t *testing.T) {
		lib := openBreakingBadLibrary(t)

		_, err := Episode(lib, &stubSearcher{}, &stubAdder{}, quality.DefaultProfile(), 9999, 1, 1)

		if !errors.Is(err, library.ErrShowNotFound) {
			t.Fatalf("Episode() error = %v, want ErrShowNotFound", err)
		}
	})

	t.Run("Usenet episode grab does not log in to qBittorrent", func(t *testing.T) {
		lib := openBreakingBadLibrary(t)
		usenetRelease := indexer.SearchResult{
			Title:       "Breaking.Bad.S01E02.1080p.BluRay.x264-GRP",
			GUID:        "guid-usenet",
			SizeBytes:   900 * mib,
			Protocol:    indexer.ProtocolUsenet,
			DownloadURL: "https://prowlarr.example/download/usenet",
		}
		searcher := &stubSearcher{results: []indexer.SearchResult{usenetRelease}}
		torrents := &stubAdder{loginErr: errors.New("qBittorrent offline")}
		usenet := &stubBothAdder{}

		result, err := Episode(lib, searcher, Downloaders{Torrents: torrents, Usenet: usenet}, quality.DefaultProfile(), 1396, 1, 2)
		if err != nil {
			t.Fatalf("Episode() error = %v", err)
		}
		if torrents.loginCalls != 0 || torrents.addCalls != 0 {
			t.Errorf("qBittorrent loginCalls = %d, addCalls = %d; want 0 and 0", torrents.loginCalls, torrents.addCalls)
		}
		if usenet.urlCalls != 1 || usenet.lastJob != "tv-1396-s01e02" {
			t.Errorf("SABnzbd urlCalls = %d, job = %q; want 1 call with tv-1396-s01e02", usenet.urlCalls, usenet.lastJob)
		}
		if result.Download.GUID != usenetRelease.GUID {
			t.Errorf("recorded GUID = %q, want %q", result.Download.GUID, usenetRelease.GUID)
		}
	})

	t.Run("qBittorrent failure records nothing", func(t *testing.T) {
		lib := openBreakingBadLibrary(t)
		searcher := &stubSearcher{results: []indexer.SearchResult{goodRelease}}
		adder := &stubAdder{addErr: errors.New("connection refused")}

		_, err := Episode(lib, searcher, adder, quality.DefaultProfile(), 1396, 1, 2)

		if err == nil {
			t.Fatal("Episode() error = nil, want an error")
		}
		if strings.Contains(err.Error(), "apikey") {
			t.Errorf("error leaks the download URL: %v", err)
		}
		if _, found, _ := lib.ActiveEpisodeDownload(1396, 1, 2); found {
			t.Error("a download was recorded even though qBittorrent failed")
		}
	})
}

type stubQuerySearcher struct {
	results map[string][]indexer.SearchResult
	errs    map[string]error
	queries []string
}

func (s *stubQuerySearcher) SearchTV(query string) ([]indexer.SearchResult, error) {
	s.queries = append(s.queries, query)
	return s.results[query], s.errs[query]
}

func TestSearchAll(t *testing.T) {
	longName := indexer.SearchResult{Title: "Law.and.Order.Special.Victims.Unit.S25E13.1080p.WEB-GRP", GUID: "guid-long"}
	shortName := indexer.SearchResult{Title: "Law.and.Order.SVU.S25E13.1080p.WEB-OTHER", GUID: "guid-short"}
	queries := []string{"Law and Order Special Victims Unit S25E13", "Law and Order SVU S25E13"}

	t.Run("runs every query and drops repeats", func(t *testing.T) {
		searcher := &stubQuerySearcher{results: map[string][]indexer.SearchResult{
			queries[0]: {longName},
			queries[1]: {shortName, longName},
		}}

		got, err := SearchAll(searcher, queries)
		if err != nil {
			t.Fatalf("SearchAll() error = %v", err)
		}

		if !slices.Equal(searcher.queries, queries) {
			t.Errorf("searched %q, want %q", searcher.queries, queries)
		}
		var gotGUIDs []string
		for _, result := range got {
			gotGUIDs = append(gotGUIDs, result.GUID)
		}
		if !slices.Equal(gotGUIDs, []string{"guid-long", "guid-short"}) {
			t.Errorf("GUIDs = %q, want each release once, in the order found", gotGUIDs)
		}
	})

	t.Run("releases without a GUID are all kept", func(t *testing.T) {
		noGUID := indexer.SearchResult{Title: "Law.and.Order.SVU.S25E13.720p.HDTV-X"}
		searcher := &stubQuerySearcher{results: map[string][]indexer.SearchResult{
			queries[0]: {noGUID},
			queries[1]: {noGUID},
		}}

		got, err := SearchAll(searcher, queries)
		if err != nil || len(got) != 2 {
			t.Errorf("SearchAll() = %d results, %v; want 2 and no error", len(got), err)
		}
	})

	t.Run("a failed search is an error", func(t *testing.T) {
		searcher := &stubQuerySearcher{errs: map[string]error{queries[1]: errors.New("Prowlarr down")}}

		_, err := SearchAll(searcher, queries)
		if err == nil || !strings.Contains(err.Error(), "Law and Order SVU S25E13") {
			t.Errorf("SearchAll() error = %v, want one naming the failed query", err)
		}
	})
}
func TestEpisodeUpgrades(t *testing.T) {
	const mib = int64(1 << 20)
	webRip := indexer.SearchResult{
		Title:       "Breaking.Bad.S01E02.1080p.WEBRip.x264-RIP",
		GUID:        "guid-webrip",
		SizeBytes:   900 * mib,
		Seeders:     90,
		DownloadURL: "https://indexer.example/download/webrip",
	}
	webDL := indexer.SearchResult{
		Title:       "Breaking.Bad.S01E02.1080p.WEB-DL.x264-DL",
		GUID:        "guid-webdl",
		SizeBytes:   900 * mib,
		Seeders:     10,
		DownloadURL: "https://indexer.example/download/webdl",
	}
	libraryWithFile := func(t *testing.T, fileQuality string) *library.Library {
		t.Helper()
		lib := openBreakingBadLibrary(t)
		err := lib.SaveEpisodeFile(library.EpisodeFile{ShowTMDBID: 1396, SeasonNumber: 1, EpisodeNumber: 2, Path: "/tv/s01e02.mkv", Quality: fileQuality, SizeBytes: 1})
		if err != nil {
			t.Fatalf("SaveEpisodeFile() error = %v", err)
		}
		return lib
	}

	t.Run("grabs only an upgrade over the file on disk", func(t *testing.T) {
		lib := libraryWithFile(t, "WEBRip-1080p")
		searcher := &stubSearcher{results: []indexer.SearchResult{webRip, webDL}}
		adder := &stubAdder{}

		result, err := Episode(lib, searcher, adder, quality.DefaultProfile(), 1396, 1, 2)
		if err != nil {
			t.Fatalf("Episode() error = %v", err)
		}
		if adder.lastURL != webDL.DownloadURL || result.Download.GUID != webDL.GUID {
			t.Errorf("sent %q, recorded %q; want the WEB-DL upgrade", adder.lastURL, result.Download.GUID)
		}
	})

	t.Run("nothing grabbed once the file meets the cutoff", func(t *testing.T) {
		lib := libraryWithFile(t, "Bluray-1080p")
		adder := &stubAdder{}

		_, err := Episode(lib, &stubSearcher{results: []indexer.SearchResult{webRip, webDL}}, adder, quality.DefaultProfile(), 1396, 1, 2)

		var noRelease *NoAcceptableReleaseError
		if !errors.As(err, &noRelease) {
			t.Fatalf("Episode() error = %v, want *NoAcceptableReleaseError", err)
		}
		if adder.addCalls != 0 {
			t.Errorf("add calls = %d, want 0", adder.addCalls)
		}
	})

	t.Run("uses the profile it is given", func(t *testing.T) {
		lib := libraryWithFile(t, "WEBRip-1080p")
		webRipCutoff := quality.Profile{
			Name:    "WEBRip is enough",
			Allowed: []quality.Quality{quality.WEBRip1080p, quality.WEBDL1080p},
			Cutoff:  quality.WEBRip1080p,
		}
		adder := &stubAdder{}

		_, err := Episode(lib, &stubSearcher{results: []indexer.SearchResult{webRip, webDL}}, adder, webRipCutoff, 1396, 1, 2)

		var noRelease *NoAcceptableReleaseError
		if !errors.As(err, &noRelease) {
			t.Fatalf("Episode() error = %v, want *NoAcceptableReleaseError because WEBRip-1080p meets this profile's cutoff", err)
		}
		if adder.addCalls != 0 {
			t.Errorf("add calls = %d, want 0", adder.addCalls)
		}
	})
}

package main

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/dtyronestrand/mediahub/internal/indexer"
	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/tmdb"
)

func TestTmdbToLibraryShow(t *testing.T) {
	got := tmdbToLibraryShow(tmdb.Show{ID: 1396, Name: "Breaking Bad", FirstAirDate: "2008-01-20"})
	if got.TMDBID != 1396 || got.Title != "Breaking Bad" || got.Year != 2008 || !got.Monitored {
		t.Errorf("tmdbToLibraryShow() = %+v", got)
	}
	if got.AddedOn.IsZero() {
		t.Errorf("AddedOn is zero, want the current time")
	}
}

func TestTmdbToLibraryEpisodes(t *testing.T) {
	got := tmdbToLibraryEpisodes([]tmdb.Episode{
		{SeasonNumber: 0, EpisodeNumber: 1, Name: "Good Cop Bad Cop", AirDate: "2009-02-17"},
		{SeasonNumber: 1, EpisodeNumber: 1, Name: "Pilot", AirDate: "2008-01-20"},
		{SeasonNumber: 5, EpisodeNumber: 16, Name: "Felina", AirDate: ""},
	})
	want := []library.Episode{
		{SeasonNumber: 0, EpisodeNumber: 1, Title: "Good Cop Bad Cop", AirDate: "2009-02-17", Monitored: false},
		{SeasonNumber: 1, EpisodeNumber: 1, Title: "Pilot", AirDate: "2008-01-20", Monitored: true},
		{SeasonNumber: 5, EpisodeNumber: 16, Title: "Felina", AirDate: "", Monitored: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("tmdbToLibraryEpisodes() =\n%+v\nwant\n%+v", got, want)
	}
}

type fakeShowFetcher struct {
	show     tmdb.Show
	episodes []tmdb.Episode
	err      error
}

func (f *fakeShowFetcher) GetShowWithEpisodes(showID int) (tmdb.Show, []tmdb.Episode, error) {
	return f.show, f.episodes, f.err
}

func TestCmdAddShow(t *testing.T) {
	breakingBad := fakeShowFetcher{
		show: tmdb.Show{ID: 1396, Name: "Breaking Bad", FirstAirDate: "2008-01-20"},
		episodes: []tmdb.Episode{
			{SeasonNumber: 0, EpisodeNumber: 1, Name: "Good Cop Bad Cop", AirDate: "2009-02-17"},
			{SeasonNumber: 1, EpisodeNumber: 1, Name: "Pilot", AirDate: "2008-01-20"},
			{SeasonNumber: 1, EpisodeNumber: 2, Name: "Cat's in the Bag...", AirDate: "2008-01-27"},
		},
	}

	t.Run("adds the show and its episodes", func(t *testing.T) {
		lib := openTestLibrary(t)
		var out strings.Builder
		if err := cmdAddShow(&out, lib, &breakingBad, 1396); err != nil {
			t.Fatalf("cmdAddShow() error = %v", err)
		}
		wantOutput := "Added show: Breaking Bad (2008) [TMDB ID: 1396] with 3 episodes\n"
		if out.String() != wantOutput {
			t.Errorf("output = %q, want %q", out.String(), wantOutput)
		}
		episodes, err := lib.EpisodesFor(1396)
		if err != nil {
			t.Fatalf("EpisodesFor() error = %v", err)
		}
		if len(episodes) != 3 || episodes[0].Monitored || !episodes[1].Monitored {
			t.Errorf("episodes = %+v, want 3 with the special unmonitored", episodes)
		}
	})

	t.Run("already in the library", func(t *testing.T) {
		lib := openTestLibrary(t)
		if err := cmdAddShow(io.Discard, lib, &breakingBad, 1396); err != nil {
			t.Fatalf("first cmdAddShow() error = %v", err)
		}
		err := cmdAddShow(io.Discard, lib, &breakingBad, 1396)
		if err == nil || !strings.Contains(err.Error(), "already in your library") {
			t.Errorf("second cmdAddShow() error = %v, want an 'already in your library' error", err)
		}
	})

	t.Run("TMDB fails", func(t *testing.T) {
		lib := openTestLibrary(t)
		failing := fakeShowFetcher{err: fmt.Errorf("show 9999: %w", tmdb.ErrShowNotFound)}
		err := cmdAddShow(io.Discard, lib, &failing, 9999)
		if !errors.Is(err, tmdb.ErrShowNotFound) {
			t.Errorf("cmdAddShow() error = %v, want ErrShowNotFound", err)
		}
		shows, err := lib.ListShows()
		if err != nil {
			t.Fatalf("ListShows() error = %v", err)
		}
		if len(shows) != 0 {
			t.Errorf("shows = %+v, want none", shows)
		}
	})
}

func TestCmdListShows(t *testing.T) {
	t.Run("empty library", func(t *testing.T) {
		lib := openTestLibrary(t)
		var out strings.Builder
		if err := cmdListShows(&out, lib); err != nil {
			t.Fatalf("cmdListShows() error = %v", err)
		}
		if out.String() != "No shows in the library.\n" {
			t.Errorf("output = %q", out.String())
		}
	})

	t.Run("shows with season progress", func(t *testing.T) {
		lib := openTestLibrary(t)
		err := lib.AddShow(library.Show{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, Monitored: true}, []library.Episode{
			{SeasonNumber: 0, EpisodeNumber: 1, Title: "Good Cop Bad Cop"},
			{SeasonNumber: 1, EpisodeNumber: 1, Title: "Pilot", Monitored: true},
			{SeasonNumber: 1, EpisodeNumber: 2, Title: "Cat's in the Bag...", Monitored: true},
		})
		if err != nil {
			t.Fatalf("AddShow() error = %v", err)
		}
		err = lib.SaveEpisodeFile(library.EpisodeFile{ShowTMDBID: 1396, SeasonNumber: 1, EpisodeNumber: 1, Path: "/tv/pilot.mkv", Quality: "HDTV-720p", SizeBytes: 1})
		if err != nil {
			t.Fatalf("SaveEpisodeFile() error = %v", err)
		}

		var out strings.Builder
		if err := cmdListShows(&out, lib); err != nil {
			t.Fatalf("cmdListShows() error = %v", err)
		}
		want := "Breaking Bad (2008) [TMDB ID: 1396]\n" +
			"  Specials: 0/1 on disk\n" +
			"  Season 1: 1/2 on disk\n"
		if out.String() != want {
			t.Errorf("output =\n%s\nwant\n%s", out.String(), want)
		}
	})
}

func TestCmdEpisodeReleases(t *testing.T) {
	const mib = int64(1 << 20)

	t.Run("prints decisions for the requested episode", func(t *testing.T) {
		lib := openTestLibrary(t)
		if err := lib.AddShow(library.Show{TMDBID: 1396, Title: "Breaking Bad", Year: 2008}, nil); err != nil {
			t.Fatalf("AddShow() error = %v", err)
		}
		searcher := &stubReleaseSearcher{
			results: []indexer.SearchResult{
				{Title: "Breaking.Bad.S01E02.1080p.BluRay.x264-GRP", SizeBytes: 900 * mib, Seeders: 40},
				{Title: "Breaking.Bad.S01E03.1080p.BluRay.x264-GRP", SizeBytes: 900 * mib, Seeders: 40},
			},
		}

		var out strings.Builder
		if err := cmdEpisodeReleases(&out, lib, searcher, 1396, 1, 2); err != nil {
			t.Fatalf("cmdEpisodeReleases() error = %v", err)
		}

		if searcher.lastQuery != "Breaking Bad S01E02" {
			t.Errorf("search query = %q, want %q", searcher.lastQuery, "Breaking Bad S01E02")
		}
		want := "" +
			"Releases for Breaking Bad S01E02 [profile: HD-1080p]: 2 found, 1 accepted, 1 rejected\n" +
			"\n" +
			"Accepted:\n" +
			"1. Breaking.Bad.S01E02.1080p.BluRay.x264-GRP | Bluray-1080p | 900.0 MB | 40 seeders\n" +
			"\n" +
			"Rejected:\n" +
			"- Breaking.Bad.S01E03.1080p.BluRay.x264-GRP | Bluray-1080p | 900.0 MB | 40 seeders\n" +
			"  - episode mismatch: 3 != 2\n" +
			"\n" +
			"Best: Breaking.Bad.S01E02.1080p.BluRay.x264-GRP | Bluray-1080p | 900.0 MB | 40 seeders\n"
		if out.String() != want {
			t.Errorf("output =\n%s\nwant\n%s", out.String(), want)
		}
	})

	t.Run("no results", func(t *testing.T) {
		lib := openTestLibrary(t)
		if err := lib.AddShow(library.Show{TMDBID: 1396, Title: "Breaking Bad", Year: 2008}, nil); err != nil {
			t.Fatalf("AddShow() error = %v", err)
		}
		searcher := &stubReleaseSearcher{}

		var out strings.Builder
		if err := cmdEpisodeReleases(&out, lib, searcher, 1396, 1, 2); err != nil {
			t.Fatalf("cmdEpisodeReleases() error = %v", err)
		}
		want := "No releases found for Breaking Bad S01E02.\n"
		if out.String() != want {
			t.Errorf("output = %q, want %q", out.String(), want)
		}
	})

	t.Run("show not in library", func(t *testing.T) {
		lib := openTestLibrary(t)
		searcher := &stubReleaseSearcher{}

		var out strings.Builder
		err := cmdEpisodeReleases(&out, lib, searcher, 99999, 1, 2)
		if err == nil || err.Error() != "show 99999 not in library" {
			t.Errorf("error = %v, want %q", err, "show 99999 not in library")
		}
		if searcher.calls != 0 {
			t.Errorf("searcher.Search calls = %d, want 0", searcher.calls)
		}
	})
}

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
			got := episodeTag(test.showTMDBID, test.season, test.episode)
			if got != test.want {
				t.Errorf("episodeTag(%d, %d, %d) = %q, want %q", test.showTMDBID, test.season, test.episode, got, test.want)
			}
		})
	}

	t.Run("never matches the movie tag for the same number", func(t *testing.T) {
		if episodeTag(1396, 1, 2) == movieTag(1396) {
			t.Error("episode tag equals movie tag; TMDB movie and TV IDs overlap, so they must differ")
		}
	})
}

func openBreakingBadLibrary(t *testing.T) *library.Library {
	t.Helper()
	lib := openTestLibrary(t)
	episodes := []library.Episode{
		{SeasonNumber: 1, EpisodeNumber: 1, Title: "Pilot", Monitored: true},
		{SeasonNumber: 1, EpisodeNumber: 2, Title: "Cat's in the Bag...", Monitored: true},
	}
	if err := lib.AddShow(library.Show{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, Monitored: true}, episodes); err != nil {
		t.Fatalf("AddShow() error = %v", err)
	}
	return lib
}

func TestCmdGrabEpisode(t *testing.T) {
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
		searcher := &stubReleaseSearcher{results: []indexer.SearchResult{goodRelease}}
		downloader := &stubTorrentAdder{}

		var out strings.Builder
		if err := cmdGrabEpisode(&out, lib, searcher, downloader, 1396, 1, 2); err != nil {
			t.Fatalf("cmdGrabEpisode() error = %v", err)
		}

		if searcher.lastQuery != "Breaking Bad S01E02" {
			t.Errorf("search query = %q, want %q", searcher.lastQuery, "Breaking Bad S01E02")
		}
		if downloader.addCalls != 1 || downloader.lastURL != goodRelease.DownloadURL {
			t.Errorf("AddTorrent calls = %d, url = %q; want 1 call with the release's URL", downloader.addCalls, downloader.lastURL)
		}
		if downloader.lastCategory != downloadCategory {
			t.Errorf("category = %q, want %q", downloader.lastCategory, downloadCategory)
		}
		if downloader.lastTag != "tv-1396-s01e02" {
			t.Errorf("tag = %q, want %q", downloader.lastTag, "tv-1396-s01e02")
		}
		want := "sent to qBittorrent: Breaking.Bad.S01E02.1080p.BluRay.x264-GRP | Bluray-1080p | 900.0 MB | 40 seeders\n"
		if out.String() != want {
			t.Errorf("output = %q, want %q", out.String(), want)
		}
		if strings.Contains(out.String(), "apikey") {
			t.Errorf("output contains the apikey: %q", out.String())
		}

		active, found, err := lib.ActiveEpisodeDownload(1396, 1, 2)
		if err != nil {
			t.Fatalf("ActiveEpisodeDownload() error = %v", err)
		}
		if !found {
			t.Fatal("no active download recorded for S01E02")
		}
		if active.ReleaseTitle != goodRelease.Title || active.Quality != "Bluray-1080p" || active.SizeBytes != goodRelease.SizeBytes {
			t.Errorf("recorded download = %+v, want the GRP release, Bluray-1080p, %d bytes", active, goodRelease.SizeBytes)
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
		searcher := &stubReleaseSearcher{results: []indexer.SearchResult{goodRelease}}
		downloader := &stubTorrentAdder{}

		var out strings.Builder
		if err := cmdGrabEpisode(&out, lib, searcher, downloader, 1396, 1, 2); err != nil {
			t.Fatalf("cmdGrabEpisode() error = %v", err)
		}
		want := "Breaking Bad S01E02 is already downloading: Breaking.Bad.S01E02.720p.HDTV.x264-OLD\n"
		if out.String() != want {
			t.Errorf("output = %q, want %q", out.String(), want)
		}
		if searcher.calls != 0 || downloader.addCalls != 0 {
			t.Errorf("search calls = %d, add calls = %d; want 0 and 0", searcher.calls, downloader.addCalls)
		}
	})

	t.Run("no acceptable release", func(t *testing.T) {
		lib := openBreakingBadLibrary(t)
		wrongEpisode := goodRelease
		wrongEpisode.Title = "Breaking.Bad.S01E03.1080p.BluRay.x264-GRP"
		searcher := &stubReleaseSearcher{results: []indexer.SearchResult{wrongEpisode}}
		downloader := &stubTorrentAdder{}

		var out strings.Builder
		if err := cmdGrabEpisode(&out, lib, searcher, downloader, 1396, 1, 2); err != nil {
			t.Fatalf("cmdGrabEpisode() error = %v", err)
		}
		want := "No acceptable release found for Breaking Bad S01E02\n"
		if out.String() != want {
			t.Errorf("output = %q, want %q", out.String(), want)
		}
		if downloader.loginCalls != 0 || downloader.addCalls != 0 {
			t.Errorf("login calls = %d, add calls = %d; want 0 and 0", downloader.loginCalls, downloader.addCalls)
		}
		if _, found, _ := lib.ActiveEpisodeDownload(1396, 1, 2); found {
			t.Error("a download was recorded, want none")
		}
	})
}

type fakeShowSearcher struct {
	shows     []tmdb.Show
	err       error
	lastQuery string
}

func (f *fakeShowSearcher) SearchShows(searchTerm string) ([]tmdb.Show, error) {
	f.lastQuery = searchTerm
	return f.shows, f.err
}

func TestCmdSearchShow(t *testing.T) {
	t.Run("prints matching shows", func(t *testing.T) {
		searcher := &fakeShowSearcher{
			shows: []tmdb.Show{
				{ID: 2734, Name: "Law & Order: Special Victims Unit", FirstAirDate: "1999-09-20"},
				{ID: 549, Name: "Law & Order", FirstAirDate: "1990-09-13"},
				{ID: 99999, Name: "Untitled Pilot", FirstAirDate: ""},
			},
		}

		var out strings.Builder
		if err := cmdSearchShow(&out, searcher, "Law & Order"); err != nil {
			t.Fatalf("cmdSearchShow() error = %v", err)
		}
		if searcher.lastQuery != "Law & Order" {
			t.Errorf("query = %q, want %q", searcher.lastQuery, "Law & Order")
		}
		want := "- 2734 Law & Order: Special Victims Unit (1999)\n" +
			"- 549 Law & Order (1990)\n" +
			"- 99999 Untitled Pilot\n"
		if out.String() != want {
			t.Errorf("output =\n%s\nwant\n%s", out.String(), want)
		}
	})

	t.Run("no results", func(t *testing.T) {
		searcher := &fakeShowSearcher{}

		var out strings.Builder
		if err := cmdSearchShow(&out, searcher, "nonexistent"); err != nil {
			t.Fatalf("cmdSearchShow() error = %v", err)
		}
		want := "No shows found for \"nonexistent\".\n"
		if out.String() != want {
			t.Errorf("output = %q, want %q", out.String(), want)
		}
	})

	t.Run("search fails", func(t *testing.T) {
		searchErr := errors.New("API down")
		searcher := &fakeShowSearcher{err: searchErr}

		var out strings.Builder
		err := cmdSearchShow(&out, searcher, "Breaking Bad")
		if !errors.Is(err, searchErr) {
			t.Errorf("cmdSearchShow() error = %v, want %v", err, searchErr)
		}
		if out.String() != "" {
			t.Errorf("output = %q, want empty", out.String())
		}
	})
}

package main

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dtyronestrand/mediahub/internal/indexer"
	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/qbittorrent"
)

func openTestLibrary(t *testing.T) *library.Library {
	t.Helper()
	lib, err := library.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("library.Open() error = %v", err)
	}
	t.Cleanup(func() {
		if err := lib.Close(); err != nil {
			t.Errorf("lib.Close() error = %v", err)
		}
	})
	return lib
}

func TestCmdList(t *testing.T) {
	t.Run("empty library", func(t *testing.T) {
		lib := openTestLibrary(t)
		var out bytes.Buffer

		if err := cmdList(&out, lib); err != nil {
			t.Fatalf("cmdList() error = %v", err)
		}

		want := "No movies in the library.\n"
		if got := out.String(); got != want {
			t.Errorf("cmdList() output = %q, want %q", got, want)
		}
	})

	t.Run("one movie", func(t *testing.T) {
		lib := openTestLibrary(t)
		addedOn := time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC)
		if err := lib.Add(library.Movie{
			TMDBID:    603,
			Title:     "The Matrix",
			Year:      1999,
			AddedOn:   addedOn,
			Monitored: true,
		}); err != nil {
			t.Fatalf("lib.Add() error = %v", err)
		}

		var out bytes.Buffer
		if err := cmdList(&out, lib); err != nil {
			t.Fatalf("cmdList() error = %v", err)
		}

		want := "Movie: The Matrix (1999), TMDB ID: 603, Added: 2025-03-15T10:30:00Z, Monitored: true\n"
		if got := out.String(); got != want {
			t.Errorf("cmdList() output = %q, want %q", got, want)
		}
	})
}

func TestCmdRemove(t *testing.T) {
	t.Run("removes an existing movie", func(t *testing.T) {
		lib := openTestLibrary(t)
		if err := lib.Add(library.Movie{
			TMDBID:    603,
			Title:     "The Matrix",
			Year:      1999,
			AddedOn:   time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC),
			Monitored: true,
		}); err != nil {
			t.Fatalf("lib.Add() error = %v", err)
		}

		var out bytes.Buffer
		if err := cmdRemove(&out, lib, 603); err != nil {
			t.Fatalf("cmdRemove() error = %v", err)
		}

		want := "Removed movie with TMDB ID: 603\n"
		if got := out.String(); got != want {
			t.Errorf("cmdRemove() output = %q, want %q", got, want)
		}

		if _, err := lib.Get(603); !errors.Is(err, library.ErrMovieNotFound) {
			t.Errorf("lib.Get(603) error = %v, want %v", err, library.ErrMovieNotFound)
		}
	})

	t.Run("nonexistent ID", func(t *testing.T) {
		lib := openTestLibrary(t)
		if err := lib.Add(library.Movie{
			TMDBID:    603,
			Title:     "The Matrix",
			Year:      1999,
			AddedOn:   time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC),
			Monitored: true,
		}); err != nil {
			t.Fatalf("lib.Add() error = %v", err)
		}

		var out bytes.Buffer
		err := cmdRemove(&out, lib, 99999)
		if err == nil {
			t.Fatal("cmdRemove() succeeded, want error")
		}

		wantErr := "movie 99999 not found in library"
		if err.Error() != wantErr {
			t.Errorf("cmdRemove() error = %q, want %q", err.Error(), wantErr)
		}
		if got := out.String(); got != "" {
			t.Errorf("cmdRemove() output = %q, want empty", got)
		}

		if _, err := lib.Get(603); err != nil {
			t.Errorf("existing movie should remain in library, lib.Get(603) error = %v", err)
		}
	})
}

type stubTorrentAdder struct {
	loginErr     error
	addErr       error
	loginCalls   int
	addCalls     int
	lastURL      string
	lastCategory string
	lastTag      string
}

func (s *stubTorrentAdder) Login() error {
	s.loginCalls++
	return s.loginErr
}

func (s *stubTorrentAdder) AddTorrent(downloadURL, category, tag string) error {
	s.addCalls++
	s.lastURL = downloadURL
	s.lastCategory = category
	s.lastTag = tag
	return s.addErr
}

func openMatrixLibrary(t *testing.T) *library.Library {
	t.Helper()
	lib := openTestLibrary(t)
	if err := lib.Add(library.Movie{
		TMDBID:    603,
		Title:     "The Matrix",
		Year:      1999,
		AddedOn:   time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC),
		Monitored: true,
	}); err != nil {
		t.Fatalf("lib.Add() error = %v", err)
	}
	return lib
}

func TestCmdGrab(t *testing.T) {
	const gib = int64(1 << 30)

	t.Run("sends the best release to the downloader", func(t *testing.T) {
		lib := openMatrixLibrary(t)

		searcher := &stubReleaseSearcher{
			results: []indexer.SearchResult{
				{
					Title:       "The.Matrix.1999.1080p.WEB-DL.x264-FLUX",
					SizeBytes:   6 * gib,
					Seeders:     100,
					DownloadURL: "https://indexer.example/download/flux?apikey=secret123",
				},
				{
					Title:       "The.Matrix.1999.1080p.BluRay.x264-SPARKS",
					SizeBytes:   8 * gib,
					Seeders:     42,
					DownloadURL: "https://indexer.example/download/sparks?apikey=secret123",
				},
			},
		}

		downloader := &stubTorrentAdder{}

		var out bytes.Buffer
		err := cmdGrab(&out, lib, searcher, downloader, 603)
		if err != nil {
			t.Fatalf("cmdGrab() error = %v", err)
		}

		if downloader.loginCalls != 1 {
			t.Errorf("downloader.Login calls = %d, want 1", downloader.loginCalls)
		}
		if downloader.addCalls != 1 {
			t.Errorf("downloader.AddTorrent calls = %d, want 1", downloader.addCalls)
		}
		if downloader.lastURL != "https://indexer.example/download/sparks?apikey=secret123" {
			t.Errorf("downloader.AddTorrent lastURL = %q, want %q", downloader.lastURL, "https://indexer.example/download/sparks?apikey=secret123")
		}
		if downloader.lastCategory != downloadCategory {
			t.Errorf("downloader.AddTorrent lastCategory = %q, want %q", downloader.lastCategory, downloadCategory)
		}
		if downloader.lastTag != movieTag(603) {
			t.Errorf("downloader.AddTorrent lastTag = %q, want %q", downloader.lastTag, movieTag(603))
		}
		if got := out.String(); got != "sent to qBittorrent: The.Matrix.1999.1080p.BluRay.x264-SPARKS | Bluray-1080p | 8.0 GB | 42 seeders\n" {
			t.Errorf("cmdGrab() output = %q, want %q", got, "sent to qBittorrent: The.Matrix.1999.1080p.BluRay.x264-SPARKS | Bluray-1080p | 8.0 GB | 42 seeders\n")
		}
		if strings.Contains(out.String(), "apikey") {
			t.Errorf("cmdGrab() output contains apikey: %q", out.String())
		}

		active, found, err := lib.ActiveDownload(603)
		if err != nil {
			t.Fatalf("ActiveDownload() error = %v", err)
		}
		if !found {
			t.Fatalf("ActiveDownload() found = false, want the grab to be recorded")
		}
		if active.ReleaseTitle != "The.Matrix.1999.1080p.BluRay.x264-SPARKS" {
			t.Errorf("active.ReleaseTitle = %q, want %q", active.ReleaseTitle, "The.Matrix.1999.1080p.BluRay.x264-SPARKS")
		}
		if active.Quality != "Bluray-1080p" {
			t.Errorf("active.Quality = %q, want %q", active.Quality, "Bluray-1080p")
		}
		if active.SizeBytes != 8*gib {
			t.Errorf("active.SizeBytes = %d, want %d", active.SizeBytes, 8*gib)
		}
		if active.Status != library.DownloadStatusDownloading {
			t.Errorf("active.Status = %q, want %q", active.Status, library.DownloadStatusDownloading)
		}
	})

	t.Run("already downloading", func(t *testing.T) {
		lib := openMatrixLibrary(t)
		if _, err := lib.AddDownload(library.Download{
			TMDBID:       603,
			ReleaseTitle: "The.Matrix.1999.1080p.WEB-DL.x264-FLUX",
			GUID:         "guid-flux",
			Quality:      "WEBDL-1080p",
			SizeBytes:    6 * gib,
		}); err != nil {
			t.Fatalf("AddDownload() error = %v", err)
		}

		searcher := &stubReleaseSearcher{
			results: []indexer.SearchResult{
				{
					Title:       "The.Matrix.1999.1080p.BluRay.x264-SPARKS",
					SizeBytes:   8 * gib,
					Seeders:     42,
					DownloadURL: "https://indexer.example/download/sparks?apikey=secret123",
				},
			},
		}
		downloader := &stubTorrentAdder{}

		var out bytes.Buffer
		if err := cmdGrab(&out, lib, searcher, downloader, 603); err != nil {
			t.Fatalf("cmdGrab() error = %v", err)
		}

		if searcher.calls != 0 {
			t.Errorf("searcher.Search calls = %d, want 0", searcher.calls)
		}
		if downloader.loginCalls != 0 {
			t.Errorf("downloader.Login calls = %d, want 0", downloader.loginCalls)
		}
		if downloader.addCalls != 0 {
			t.Errorf("downloader.AddTorrent calls = %d, want 0", downloader.addCalls)
		}

		want := "The Matrix (1999) is already downloading: The.Matrix.1999.1080p.WEB-DL.x264-FLUX\n"
		if got := out.String(); got != want {
			t.Errorf("cmdGrab() output = %q, want %q", got, want)
		}
	})

	t.Run("no acceptable release", func(t *testing.T) {
		lib := openMatrixLibrary(t)
		searcher := &stubReleaseSearcher{
			results: []indexer.SearchResult{
				{
					Title:       "The.Matrix.2021.1080p.WEB-DL.x264-GRP",
					SizeBytes:   6 * gib,
					Seeders:     50,
					DownloadURL: "https://indexer.example/download/grp?apikey=secret123",
				},
			},
		}
		downloader := &stubTorrentAdder{}

		var out bytes.Buffer
		err := cmdGrab(&out, lib, searcher, downloader, 603)
		if err != nil {
			t.Fatalf("cmdGrab() error = %v", err)
		}

		want := "No acceptable release found for The Matrix (1999)\n"
		if got := out.String(); got != want {
			t.Errorf("cmdGrab() output = %q, want %q", got, want)
		}
		if downloader.loginCalls != 0 {
			t.Errorf("downloader.Login calls = %d, want 0", downloader.loginCalls)
		}
		if downloader.addCalls != 0 {
			t.Errorf("downloader.AddTorrent calls = %d, want 0", downloader.addCalls)
		}
	})

	t.Run("login fails", func(t *testing.T) {
		lib := openMatrixLibrary(t)
		searcher := &stubReleaseSearcher{
			results: []indexer.SearchResult{
				{
					Title:       "The.Matrix.1999.1080p.BluRay.x264-SPARKS",
					SizeBytes:   8 * gib,
					Seeders:     42,
					DownloadURL: "https://indexer.example/download/sparks?apikey=secret123",
				},
			},
		}
		downloader := &stubTorrentAdder{loginErr: qbittorrent.ErrInvalidCredentials}

		var out bytes.Buffer
		err := cmdGrab(&out, lib, searcher, downloader, 603)
		if err == nil {
			t.Fatal("cmdGrab() succeeded, want error")
		}
		if !errors.Is(err, qbittorrent.ErrInvalidCredentials) {
			t.Errorf("cmdGrab() error = %v, want %v", err, qbittorrent.ErrInvalidCredentials)
		}
		if downloader.addCalls != 0 {
			t.Errorf("downloader.AddTorrent calls = %d, want 0", downloader.addCalls)
		}
		if got := out.String(); got != "" {
			t.Errorf("cmdGrab() output = %q, want empty", got)
		}
	})

	t.Run("add fails", func(t *testing.T) {
		lib := openMatrixLibrary(t)
		searcher := &stubReleaseSearcher{
			results: []indexer.SearchResult{
				{
					Title:       "The.Matrix.1999.1080p.BluRay.x264-SPARKS",
					SizeBytes:   8 * gib,
					Seeders:     42,
					DownloadURL: "https://indexer.example/download/sparks?apikey=secret123",
				},
			},
		}
		downloader := &stubTorrentAdder{addErr: qbittorrent.ErrTorrentRejected}

		var out bytes.Buffer
		err := cmdGrab(&out, lib, searcher, downloader, 603)
		if err == nil {
			t.Fatal("cmdGrab() succeeded, want error")
		}
		if !errors.Is(err, qbittorrent.ErrTorrentRejected) {
			t.Errorf("cmdGrab() error = %v, want %v", err, qbittorrent.ErrTorrentRejected)
		}
		if strings.Contains(err.Error(), "apikey") {
			t.Errorf("cmdGrab() error contains apikey: %q", err.Error())
		}
		if !strings.Contains(err.Error(), "The.Matrix.1999.1080p.BluRay.x264-SPARKS") {
			t.Errorf("cmdGrab() error = %q, want it to contain release title", err.Error())
		}
		if got := out.String(); got != "" {
			t.Errorf("cmdGrab() output = %q, want empty", got)
		}

		_, found, err := lib.ActiveDownload(603)
		if err != nil {
			t.Fatalf("ActiveDownload() error = %v", err)
		}
		if found {
			t.Errorf("ActiveDownload() found = true, want nothing recorded after a failed add")
		}
	})
}

type stubReleaseSearcher struct {
	results   []indexer.SearchResult
	err       error
	calls     int
	lastQuery string
}

func (s *stubReleaseSearcher) SearchTV(query string) ([]indexer.SearchResult, error) {
	return s.Search(query)
}

func (s *stubReleaseSearcher) Search(query string) ([]indexer.SearchResult, error) {
	s.calls++
	s.lastQuery = query
	if s.err != nil {
		return nil, s.err
	}
	return s.results, nil
}

func TestCmdReleases(t *testing.T) {
	const gib = int64(1 << 30)

	t.Run("prints summary, ranked accepted list, rejected list with reasons, and best", func(t *testing.T) {
		lib := openTestLibrary(t)
		if err := lib.Add(library.Movie{
			TMDBID:    603,
			Title:     "The Matrix",
			Year:      1999,
			AddedOn:   time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC),
			Monitored: true,
		}); err != nil {
			t.Fatalf("lib.Add() error = %v", err)
		}

		searcher := &stubReleaseSearcher{
			results: []indexer.SearchResult{
				{
					Title:     "The.Matrix.1999.1080p.WEB-DL.x264-FLUX",
					SizeBytes: 6 * gib,
					Seeders:   100,
				},
				{
					Title:     "The.Matrix.1999.1080p.BluRay.x264-SPARKS",
					SizeBytes: 8 * gib,
					Seeders:   42,
				},
				{
					Title:     "The.Matrix.1999.2160p.BluRay.x265-UHD",
					SizeBytes: 30 * gib,
					Seeders:   15,
				},
				{
					Title:     "The.Matrix.2021.1080p.WEB-DL.x264-GRP",
					SizeBytes: 7 * gib,
					Seeders:   1,
				},
			},
		}

		var out bytes.Buffer
		if err := cmdReleases(&out, lib, searcher, 603); err != nil {
			t.Fatalf("cmdReleases() error = %v", err)
		}

		if searcher.calls != 1 {
			t.Errorf("searcher.Search calls = %d, want 1", searcher.calls)
		}
		if searcher.lastQuery != "The Matrix 1999" {
			t.Errorf("searcher.Search query = %q, want %q", searcher.lastQuery, "The Matrix 1999")
		}

		want := "" +
			"Releases for The Matrix (1999) [profile: HD-1080p]: 4 found, 2 accepted, 2 rejected\n" +
			"\n" +
			"Accepted:\n" +
			"1. The.Matrix.1999.1080p.BluRay.x264-SPARKS | Bluray-1080p | 8.0 GB | 42 seeders\n" +
			"2. The.Matrix.1999.1080p.WEB-DL.x264-FLUX | WEBDL-1080p | 6.0 GB | 100 seeders\n" +
			"\n" +
			"Rejected:\n" +
			"- The.Matrix.1999.2160p.BluRay.x265-UHD | Bluray-2160p | 30.0 GB | 15 seeders\n" +
			"  - quality Bluray-2160p is not allowed by profile HD-1080p\n" +
			"  - size 30.0 GB above maximum 20.0 GB\n" +
			"- The.Matrix.2021.1080p.WEB-DL.x264-GRP | WEBDL-1080p | 7.0 GB | 1 seeders\n" +
			"  - year mismatch: 2021 != 1999\n" +
			"  - seeders 1 below minimum 3\n" +
			"\n" +
			"Best: The.Matrix.1999.1080p.BluRay.x264-SPARKS | Bluray-1080p | 8.0 GB | 42 seeders\n"
		if got := out.String(); got != want {
			t.Errorf("cmdReleases() output =\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("nothing accepted prints no acceptable release instead of best", func(t *testing.T) {
		lib := openTestLibrary(t)
		if err := lib.Add(library.Movie{
			TMDBID:    603,
			Title:     "The Matrix",
			Year:      1999,
			AddedOn:   time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC),
			Monitored: true,
		}); err != nil {
			t.Fatalf("lib.Add() error = %v", err)
		}

		searcher := &stubReleaseSearcher{
			results: []indexer.SearchResult{
				{
					Title:     "The.Matrix.1999.1080p.BluRay.x264-TINY",
					SizeBytes: 100 * 1024 * 1024,
					Seeders:   1,
				},
			},
		}

		var out bytes.Buffer
		if err := cmdReleases(&out, lib, searcher, 603); err != nil {
			t.Fatalf("cmdReleases() error = %v", err)
		}

		want := "" +
			"Releases for The Matrix (1999) [profile: HD-1080p]: 1 found, 0 accepted, 1 rejected\n" +
			"\n" +
			"Rejected:\n" +
			"- The.Matrix.1999.1080p.BluRay.x264-TINY | Bluray-1080p | 100.0 MB | 1 seeders\n" +
			"  - seeders 1 below minimum 3\n" +
			"  - size 100.0 MB below minimum 500.0 MB\n" +
			"\n" +
			"No acceptable release found.\n"
		if got := out.String(); got != want {
			t.Errorf("cmdReleases() output =\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("no releases found", func(t *testing.T) {
		lib := openTestLibrary(t)
		if err := lib.Add(library.Movie{
			TMDBID:    603,
			Title:     "The Matrix",
			Year:      1999,
			AddedOn:   time.Date(2025, 3, 15, 10, 30, 0, 0, time.UTC),
			Monitored: true,
		}); err != nil {
			t.Fatalf("lib.Add() error = %v", err)
		}

		searcher := &stubReleaseSearcher{}
		var out bytes.Buffer
		if err := cmdReleases(&out, lib, searcher, 603); err != nil {
			t.Fatalf("cmdReleases() error = %v", err)
		}

		want := "No releases found for The Matrix (1999).\n"
		if got := out.String(); got != want {
			t.Errorf("cmdReleases() output = %q, want %q", got, want)
		}
	})

	t.Run("movie not in library", func(t *testing.T) {
		lib := openTestLibrary(t)
		searcher := &stubReleaseSearcher{}
		var out bytes.Buffer

		err := cmdReleases(&out, lib, searcher, 99999)
		if err == nil {
			t.Fatal("cmdReleases() succeeded, want error")
		}

		wantErr := "movie 99999 not in library"
		if err.Error() != wantErr {
			t.Errorf("cmdReleases() error = %q, want %q", err.Error(), wantErr)
		}
		if searcher.calls != 0 {
			t.Errorf("searcher.Search calls = %d, want 0", searcher.calls)
		}
		if got := out.String(); got != "" {
			t.Errorf("cmdReleases() output = %q, want empty", got)
		}
	})
}

func TestFindTorrentsByTag(t *testing.T) {
	torrents := []qbittorrent.Torrent{
		{Hash: "a", Tags: "tmdb-841"},
		{Hash: "b", Tags: "favourites, tmdb-603"},
		{Hash: "c", Tags: ""},
	}

	tests := []struct {
		name      string
		tag       string
		wantFound bool
		wantHash  string
	}{
		{"only tag", "tmdb-841", true, "a"},
		{"one of several tags, after a space", "tmdb-603", true, "b"},
		{"no torrent has it", "tmdb-27205", false, ""},
		{"part of another tag doesn't match", "tmdb-84", false, ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, found := findTorrentByTag(torrents, tc.tag)
			if found != tc.wantFound {
				t.Errorf("findTorrentByTag() found = %v, want %v", found, tc.wantFound)
			}
			if got.Hash != tc.wantHash {
				t.Errorf("findTorrentByTag() hash = %q, want %q", got.Hash, tc.wantHash)
			}
		})
	}
}

type stubTorrentLister struct {
	torrents     []qbittorrent.Torrent
	loginErr     error
	torrentsErr  error
	loginCalls   int
	lastCategory string
}

func (s *stubTorrentLister) Login() error {
	s.loginCalls++
	return s.loginErr
}

func (s *stubTorrentLister) Torrents(category string) ([]qbittorrent.Torrent, error) {
	s.lastCategory = category
	if s.torrentsErr != nil {
		return nil, s.torrentsErr
	}
	return s.torrents, nil
}

func TestCmdDownloads(t *testing.T) {
	t.Run("no active downloads", func(t *testing.T) {
		lib := openTestLibrary(t)
		lister := &stubTorrentLister{}
		var out bytes.Buffer

		if err := cmdDownloads(&out, lib, lister); err != nil {
			t.Fatalf("cmdDownloads() error = %v", err)
		}
		if got := out.String(); got != "No active downloads in library.\n" {
			t.Errorf("cmdDownloads() output = %q, want %q", got, "No active downloads in library.\n")
		}
		if lister.loginCalls != 0 {
			t.Errorf("lister.Login calls = %d, want 0", lister.loginCalls)
		}
	})
	t.Run("shows progress, and notes download qBittorrent does not have", func(t *testing.T) {
		lib := openTestLibrary(t)
		if _, err := lib.AddDownload(library.Download{
			TMDBID:       841,
			ReleaseTitle: "Dune (1984) 1080p BrRip x264 - YIFY",
			GUID:         "guid-dune",
			Quality:      "Bluray-1080p",
			SizeBytes:    1_800_000_000,
			GrabbedAt:    time.Date(2026, 12, 12, 20, 0, 0, 0, time.UTC),
		}); err != nil {
			t.Fatalf("AddDownload() error = %v", err)
		}
		if _, err := lib.AddDownload(library.Download{
			TMDBID:       603,
			ReleaseTitle: "The.Matrix.1999.1080p.BluRay.x264-SPARKS",
			GUID:         "guid-matrix",
			Quality:      "Bluray-1080p",
			SizeBytes:    8_000_000_000,
			GrabbedAt:    time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC),
		}); err != nil {
			t.Fatalf("AddDownload() error = %v", err)
		}

		lister := &stubTorrentLister{
			torrents: []qbittorrent.Torrent{
				{Hash: "aaa111", Name: "Dune.1984.1080p", Progress: 0.42, State: "downloading", Tags: "tmdb-841"},
			},
		}
		var out bytes.Buffer
		if err := cmdDownloads(&out, lib, lister); err != nil {
			t.Fatalf("cmdDownloads() error = %v", err)
		}

		want := "Dune (1984) 1080p BrRip x264 - YIFY | Bluray-1080p | 42% | downloading\n" +
			"The.Matrix.1999.1080p.BluRay.x264-SPARKS | Bluray-1080p | not found in qBittorrent\n"
		if got := out.String(); got != want {
			t.Errorf("cmdDownloads() output = %q, want %q", got, want)
		}
		if lister.loginCalls != 1 {
			t.Errorf("lister.Login calls = %d, want 1", lister.loginCalls)
		}
		if lister.lastCategory != downloadCategory {
			t.Errorf("lister.Torrents category = %q, want %q", lister.lastCategory, downloadCategory)
		}
	})

	t.Run("includes episode downloads after movies", func(t *testing.T) {
		lib := openTestLibrary(t)
		if _, err := lib.AddDownload(library.Download{
			TMDBID:       603,
			ReleaseTitle: "The.Matrix.1999.1080p.BluRay.x264-SPARKS",
			GUID:         "guid-matrix",
			Quality:      "Bluray-1080p",
			SizeBytes:    8_000_000_000,
		}); err != nil {
			t.Fatalf("AddDownload() error = %v", err)
		}
		episodes := []library.Episode{
			{SeasonNumber: 5, EpisodeNumber: 1, Title: "Live Free or Die", Monitored: true},
			{SeasonNumber: 5, EpisodeNumber: 2, Title: "Madrigal", Monitored: true},
		}
		if err := lib.AddShow(library.Show{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, Monitored: true}, episodes); err != nil {
			t.Fatalf("AddShow() error = %v", err)
		}
		for _, download := range []library.EpisodeDownload{
			{ShowTMDBID: 1396, SeasonNumber: 5, EpisodeNumber: 2, ReleaseTitle: "Breaking Bad S05E02 720p HDTV x264-ORENJI", GUID: "guid-e02", Quality: "HDTV-720p", SizeBytes: 1_200_000_000, GrabbedAt: time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)},
			{ShowTMDBID: 1396, SeasonNumber: 5, EpisodeNumber: 1, ReleaseTitle: "Breaking Bad S05E01 720p HDTV x264-ORENJI", GUID: "guid-e01", Quality: "HDTV-720p", SizeBytes: 1_200_000_000, GrabbedAt: time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)},
		} {
			if _, err := lib.AddEpisodeDownload(download); err != nil {
				t.Fatalf("AddEpisodeDownload() error = %v", err)
			}
		}

		lister := &stubTorrentLister{
			torrents: []qbittorrent.Torrent{
				{Hash: "bbb222", Name: "Matrix", Progress: 1, State: "uploading", Tags: "tmdb-603"},
				{Hash: "ccc333", Name: "BB S05E02", Progress: 0.5, State: "downloading", Tags: "tv-1396-s05e02"},
			},
		}
		var out bytes.Buffer
		if err := cmdDownloads(&out, lib, lister); err != nil {
			t.Fatalf("cmdDownloads() error = %v", err)
		}

		want := "The.Matrix.1999.1080p.BluRay.x264-SPARKS | Bluray-1080p | 100% | uploading\n" +
			"Breaking Bad S05E02 720p HDTV x264-ORENJI | HDTV-720p | 50% | downloading\n" +
			"Breaking Bad S05E01 720p HDTV x264-ORENJI | HDTV-720p | not found in qBittorrent\n"
		if got := out.String(); got != want {
			t.Errorf("cmdDownloads() output =\n%s\nwant\n%s", got, want)
		}
		if lister.loginCalls != 1 {
			t.Errorf("lister.Login calls = %d, want 1", lister.loginCalls)
		}
	})
	t.Run("listing fails", func(t *testing.T) {
		lib := openTestLibrary(t)
		if _, err := lib.AddDownload(library.Download{
			TMDBID:       603,
			ReleaseTitle: "The.Matrix.1999.1080p.BluRay.x264-SPARKS",
			GUID:         "guid-matrix",
			Quality:      "Bluray-1080p",
			SizeBytes:    8_000_000_000,
			GrabbedAt:    time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC),
		}); err != nil {
			t.Fatalf("AddDownload() error = %v", err)
		}

		lister := &stubTorrentLister{torrentsErr: qbittorrent.ErrNotLoggedIn}
		var out bytes.Buffer
		err := cmdDownloads(&out, lib, lister)
		if !errors.Is(err, qbittorrent.ErrNotLoggedIn) {
			t.Errorf("cmdDownloads() error = %v, want %v", err, qbittorrent.ErrNotLoggedIn)
		}
		if got := out.String(); got != "" {
			t.Errorf("cmdDownloads() output = %q, want empty", got)
		}
	})
}

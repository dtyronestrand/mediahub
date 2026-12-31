package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/qbittorrent"
)

func addTestEpisodeDownload(t *testing.T, lib *library.Library, season int, episode int, releaseTitle string) library.EpisodeDownload {
	t.Helper()
	added, err := lib.AddEpisodeDownload(library.EpisodeDownload{
		ShowTMDBID:    1396,
		SeasonNumber:  season,
		EpisodeNumber: episode,
		ReleaseTitle:  releaseTitle,
		GUID:          "guid-" + releaseTitle,
		Quality:       "Bluray-1080p",
		SizeBytes:     500,
	})
	if err != nil {
		t.Fatalf("AddEpisodeDownload() error = %v", err)
	}
	return added
}

func TestImportEpisodeDownload(t *testing.T) {
	t.Run("imports the episode into show and season folders", func(t *testing.T) {
		lib := openBreakingBadLibrary(t)
		download, err := lib.AddEpisodeDownload(library.EpisodeDownload{
			ShowTMDBID:    1396,
			SeasonNumber:  1,
			EpisodeNumber: 2,
			ReleaseTitle:  "Breaking.Bad.S01E02.1080p.BluRay.x264-GRP",
			GUID:          "guid-breaking-bad-s01e02",
			Quality:       "Bluray-1080p",
			SizeBytes:     500,
		})
		if err != nil {
			t.Fatalf("AddEpisodeDownload() error = %v", err)
		}

		releaseFolder := filepath.Join(t.TempDir(), "Breaking.Bad.S01E02.1080p.BluRay.x264-GRP")
		writeDownloadedFile(t, filepath.Join(releaseFolder, "breaking.bad.s01e02.1080p.bluray.x264-grp.mkv"), 500)
		writeDownloadedFile(t, filepath.Join(releaseFolder, "Sample", "sample.mkv"), 50)
		tvPath := t.TempDir()

		got, err := importEpisodeDownload(lib, download, releaseFolder, tvPath)
		if err != nil {
			t.Fatalf("importEpisodeDownload() error = %v", err)
		}

		want := filepath.Join(tvPath, "Breaking Bad (2008)", "Season 01", "Breaking Bad - S01E02 - Bluray-1080p.mkv")
		if got != want {
			t.Errorf("importEpisodeDownload() = %q, want %q", got, want)
		}

		info, err := os.Stat(want)
		if err != nil {
			t.Fatalf("imported file is missing: %v", err)
		}
		if info.Size() != 500 {
			t.Errorf("imported file is %d bytes, want 500 (the episode, not the sample)", info.Size())
		}

		seasons, err := lib.SeasonProgressFor(1396)
		if err != nil {
			t.Fatalf("SeasonProgressFor() error = %v", err)
		}
		if len(seasons) != 1 || seasons[0].OnDisk != 1 {
			t.Errorf("SeasonProgressFor(1396) = %+v, want 1 season with OnDisk = 1", seasons)
		}
	})

	t.Run("upgrading an episode removes the previous file on disk", func(t *testing.T) {
		lib := openBreakingBadLibrary(t)
		tvPath := t.TempDir()
		oldPath := filepath.Join(tvPath, "Breaking Bad (2008)", "Season 01", "Breaking Bad - S01E02 - WEBDL-720p.mkv")
		writeDownloadedFile(t, oldPath, 300)
		if err := lib.SaveEpisodeFile(library.EpisodeFile{
			ShowTMDBID:    1396,
			SeasonNumber:  1,
			EpisodeNumber: 2,
			Path:          oldPath,
			Quality:       "WEBDL-720p",
			SizeBytes:     300,
		}); err != nil {
			t.Fatalf("SaveEpisodeFile() error = %v", err)
		}

		download, err := lib.AddEpisodeDownload(library.EpisodeDownload{
			ShowTMDBID:    1396,
			SeasonNumber:  1,
			EpisodeNumber: 2,
			ReleaseTitle:  "Breaking.Bad.S01E02.1080p.BluRay.x264-GRP",
			GUID:          "guid-upgrade",
			Quality:       "Bluray-1080p",
			SizeBytes:     500,
		})
		if err != nil {
			t.Fatalf("AddEpisodeDownload() error = %v", err)
		}

		newSource := filepath.Join(t.TempDir(), "Breaking.Bad.S01E02.1080p.BluRay.x264-GRP.mkv")
		writeDownloadedFile(t, newSource, 500)

		got, err := importEpisodeDownload(lib, download, newSource, tvPath)
		if err != nil {
			t.Fatalf("importEpisodeDownload() error = %v", err)
		}

		want := filepath.Join(tvPath, "Breaking Bad (2008)", "Season 01", "Breaking Bad - S01E02 - Bluray-1080p.mkv")
		if got != want {
			t.Errorf("importEpisodeDownload() = %q, want %q", got, want)
		}
		if _, err := os.Stat(want); err != nil {
			t.Errorf("expected upgraded file at %s: %v", want, err)
		}
		if _, err := os.Stat(oldPath); !os.IsNotExist(err) {
			t.Errorf("old file %s still exists after upgrade (err = %v)", oldPath, err)
		}
	})

	t.Run("show not in library", func(t *testing.T) {
		lib := openTestLibrary(t)
		download := library.EpisodeDownload{
			ShowTMDBID:    1396,
			SeasonNumber:  1,
			EpisodeNumber: 2,
			Quality:       "Bluray-1080p",
		}

		_, err := importEpisodeDownload(lib, download, t.TempDir(), t.TempDir())
		if !errors.Is(err, library.ErrShowNotFound) {
			t.Fatalf("importEpisodeDownload() error = %v, want ErrShowNotFound", err)
		}
	})
}

func TestCheckEpisodeDownloads(t *testing.T) {
	t.Run("imports finished episodes, marks them completed, leaves unfinished ones", func(t *testing.T) {
		lib := openBreakingBadLibrary(t)
		addTestEpisodeDownload(t, lib, 1, 1, "Breaking.Bad.S01E01.1080p.BluRay.x264-GRP")
		addTestEpisodeDownload(t, lib, 1, 2, "Breaking.Bad.S01E02.1080p.BluRay.x264-GRP")

		pilotFile := filepath.Join(t.TempDir(), "Breaking.Bad.S01E01.1080p.BluRay.x264-GRP.mkv")
		writeDownloadedFile(t, pilotFile, 500)
		tvPath := t.TempDir()

		lister := &stubTorrentLister{
			torrents: []qbittorrent.Torrent{
				{Name: "Breaking Bad S01E01", Progress: 1, State: "uploading", Tags: "tv-1396-s01e01", ContentPath: pilotFile},
				{Name: "Breaking Bad S01E02", Progress: 0.5, State: "downloading", Tags: "tv-1396-s01e02"},
			},
		}

		completed, err := checkEpisodeDownloads(lib, lister, tvPath)
		if err != nil {
			t.Fatalf("checkEpisodeDownloads() error = %v", err)
		}
		if len(completed) != 1 {
			t.Fatalf("completed %d downloads, want 1: %+v", len(completed), completed)
		}
		if completed[0].EpisodeNumber != 1 {
			t.Errorf("completed EpisodeNumber = %d, want 1", completed[0].EpisodeNumber)
		}

		importedFile := filepath.Join(tvPath, "Breaking Bad (2008)", "Season 01", "Breaking Bad - S01E01 - Bluray-1080p.mkv")
		if _, err := os.Stat(importedFile); err != nil {
			t.Errorf("expected imported file at %s: %v", importedFile, err)
		}

		_, pilotStillActive, err := lib.ActiveEpisodeDownload(1396, 1, 1)
		if err != nil {
			t.Fatalf("ActiveEpisodeDownload(1396, 1, 1) error = %v", err)
		}
		if pilotStillActive {
			t.Errorf("S01E01 is still downloading in the library, want completed")
		}

		_, ep2StillActive, err := lib.ActiveEpisodeDownload(1396, 1, 2)
		if err != nil {
			t.Fatalf("ActiveEpisodeDownload(1396, 1, 2) error = %v", err)
		}
		if !ep2StillActive {
			t.Errorf("S01E02 is no longer downloading in the library, want it unchanged")
		}
	})

	t.Run("no active episode downloads does not log in", func(t *testing.T) {
		lib := openTestLibrary(t)
		lister := &stubTorrentLister{}

		completed, err := checkEpisodeDownloads(lib, lister, t.TempDir())
		if err != nil {
			t.Fatalf("checkEpisodeDownloads() error = %v", err)
		}
		if len(completed) != 0 {
			t.Errorf("completed %d downloads, want 0", len(completed))
		}
		if lister.loginCalls != 0 {
			t.Errorf("Login calls = %d, want 0", lister.loginCalls)
		}
	})

	t.Run("ignores an older completed torrent when checking an upgrade download", func(t *testing.T) {
		lib := openBreakingBadLibrary(t)
		grabbedAt := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
		if _, err := lib.AddEpisodeDownload(library.EpisodeDownload{
			ShowTMDBID:    1396,
			SeasonNumber:  1,
			EpisodeNumber: 1,
			ReleaseTitle:  "Breaking.Bad.S01E01.1080p.BluRay.x264-NEW",
			GUID:          "guid-new",
			Quality:       "Bluray-1080p",
			SizeBytes:     500,
			GrabbedAt:     grabbedAt,
		}); err != nil {
			t.Fatalf("AddEpisodeDownload() error = %v", err)
		}

		oldFile := filepath.Join(t.TempDir(), "old.mkv")
		writeDownloadedFile(t, oldFile, 300)
		lister := &stubTorrentLister{
			torrents: []qbittorrent.Torrent{
				{
					Name:         "Breaking Bad S01E01 720p",
					Progress:     1,
					State:        "uploading",
					Tags:         "tv-1396-s01e01",
					ContentPath:  oldFile,
					CompletionOn: grabbedAt.Add(-time.Hour).Unix(),
				},
				{
					Name:     "Breaking Bad S01E01 1080p",
					Progress: 0.3,
					State:    "downloading",
					Tags:     "tv-1396-s01e01",
					AddedOn:  grabbedAt.Add(time.Second).Unix(),
				},
			},
		}

		completed, err := checkEpisodeDownloads(lib, lister, t.TempDir())
		if err != nil {
			t.Fatalf("checkEpisodeDownloads() error = %v", err)
		}
		if len(completed) != 0 {
			t.Errorf("completed = %+v, want none because only the old torrent finished", completed)
		}
		if _, active, _ := lib.ActiveEpisodeDownload(1396, 1, 1); !active {
			t.Error("upgrade download is no longer active")
		}
	})
}

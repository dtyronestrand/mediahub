package library

import (
	"errors"
	"slices"
	"testing"
	"time"
)

func TestAddEpisodeDownload(t *testing.T) {
	lib := openTestLibrary(t)
	pilot := Episode{SeasonNumber: 1, EpisodeNumber: 1, Title: "Pilot", AirDate: "2008-01-20", Monitored: true}
	if err := lib.AddShow(Show{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, Monitored: true}, []Episode{pilot}); err != nil {
		t.Fatalf("AddShow() error = %v", err)
	}
	download := EpisodeDownload{
		ShowTMDBID:    1396,
		SeasonNumber:  1,
		EpisodeNumber: 1,
		ReleaseTitle:  "Breaking.Bad.S01E01.720p.HDTV.x264-GRP",
		GUID:          "guid-1",
		Quality:       "HDTV-720p",
		SizeBytes:     900,
	}

	t.Run("records the download as downloading", func(t *testing.T) {
		saved, err := lib.AddEpisodeDownload(download)
		if err != nil {
			t.Fatalf("AddEpisodeDownload() error = %v", err)
		}
		if saved.ID == 0 {
			t.Error("saved.ID = 0, want the new row's ID")
		}
		if saved.Status != DownloadStatusDownloading {
			t.Errorf("saved.Status = %q, want %q", saved.Status, DownloadStatusDownloading)
		}
		if saved.GrabbedAt.IsZero() {
			t.Error("saved.GrabbedAt is zero, want it filled in")
		}
	})

	t.Run("second grab of the same episode is refused", func(t *testing.T) {
		_, err := lib.AddEpisodeDownload(download)
		if !errors.Is(err, ErrEpisodeAlreadyDownloading) {
			t.Fatalf("AddEpisodeDownload() error = %v, want ErrEpisodeAlreadyDownloading", err)
		}
		if got := countRows(t, lib, "SELECT COUNT(*) FROM episode_downloads"); got != 1 {
			t.Errorf("episode_downloads = %d, want 1", got)
		}
	})

	t.Run("episode not in the library is refused", func(t *testing.T) {
		missing := download
		missing.EpisodeNumber = 99
		_, err := lib.AddEpisodeDownload(missing)
		if err == nil {
			t.Fatal("AddEpisodeDownload() for S01E99 succeeded, want a foreign key error")
		}
		if errors.Is(err, ErrEpisodeAlreadyDownloading) {
			t.Errorf("error = %v, should not be ErrEpisodeAlreadyDownloading", err)
		}
	})
}

func TestActiveEpisodeDownload(t *testing.T) {
	lib := openTestLibrary(t)
	episodes := []Episode{
		{SeasonNumber: 1, EpisodeNumber: 1, Title: "Pilot", Monitored: true},
		{SeasonNumber: 1, EpisodeNumber: 2, Title: "Cat's in the Bag...", Monitored: true},
	}
	if err := lib.AddShow(Show{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, Monitored: true}, episodes); err != nil {
		t.Fatalf("AddShow() error = %v", err)
	}
	saved, err := lib.AddEpisodeDownload(EpisodeDownload{
		ShowTMDBID:    1396,
		SeasonNumber:  1,
		EpisodeNumber: 1,
		ReleaseTitle:  "Breaking.Bad.S01E01.720p.HDTV.x264-GRP",
		GUID:          "guid-1",
		Quality:       "HDTV-720p",
		SizeBytes:     900,
	})
	if err != nil {
		t.Fatalf("AddEpisodeDownload() error = %v", err)
	}

	t.Run("episode with an active download", func(t *testing.T) {
		got, found, err := lib.ActiveEpisodeDownload(1396, 1, 1)
		if err != nil {
			t.Fatalf("ActiveEpisodeDownload() error = %v", err)
		}
		if !found {
			t.Fatal("found = false, want true")
		}
		if got.ID != saved.ID || got.ReleaseTitle != saved.ReleaseTitle || got.Status != DownloadStatusDownloading {
			t.Errorf("ActiveEpisodeDownload() = %+v, want ID %d, %q, downloading", got, saved.ID, saved.ReleaseTitle)
		}
	})

	t.Run("episode with no download", func(t *testing.T) {
		_, found, err := lib.ActiveEpisodeDownload(1396, 1, 2)
		if err != nil {
			t.Fatalf("ActiveEpisodeDownload() error = %v", err)
		}
		if found {
			t.Error("found = true for S01E02, want false")
		}
	})

	t.Run("finished downloads don't count", func(t *testing.T) {
		if _, err := lib.database.Exec(`UPDATE episode_downloads SET status = 'completed' WHERE id = ?`, saved.ID); err != nil {
			t.Fatalf("marking download completed: %v", err)
		}
		_, found, err := lib.ActiveEpisodeDownload(1396, 1, 1)
		if err != nil {
			t.Fatalf("ActiveEpisodeDownload() error = %v", err)
		}
		if found {
			t.Error("found = true after the download completed, want false")
		}
	})
}

func TestActiveEpisodeDownloads(t *testing.T) {
	lib := openTestLibrary(t)
	episodes := []Episode{
		{SeasonNumber: 1, EpisodeNumber: 1, Title: "Pilot", Monitored: true},
		{SeasonNumber: 1, EpisodeNumber: 2, Title: "Cat's in the Bag...", Monitored: true},
		{SeasonNumber: 1, EpisodeNumber: 3, Title: "...And the Bag's in the River", Monitored: true},
	}
	if err := lib.AddShow(Show{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, Monitored: true}, episodes); err != nil {
		t.Fatalf("AddShow() error = %v", err)
	}

	t.Run("none yet", func(t *testing.T) {
		got, err := lib.ActiveEpisodeDownloads()
		if err != nil {
			t.Fatalf("ActiveEpisodeDownloads() error = %v", err)
		}
		if len(got) != 0 {
			t.Errorf("ActiveEpisodeDownloads() = %+v, want none", got)
		}
	})

	t.Run("only active ones, oldest grab first", func(t *testing.T) {
		start := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
		for _, download := range []EpisodeDownload{
			{ShowTMDBID: 1396, SeasonNumber: 1, EpisodeNumber: 3, ReleaseTitle: "E03", GUID: "g3", Quality: "HDTV-720p", SizeBytes: 1, GrabbedAt: start},
			{ShowTMDBID: 1396, SeasonNumber: 1, EpisodeNumber: 1, ReleaseTitle: "E01", GUID: "g1", Quality: "HDTV-720p", SizeBytes: 1, GrabbedAt: start.Add(2 * time.Hour)},
			{ShowTMDBID: 1396, SeasonNumber: 1, EpisodeNumber: 2, ReleaseTitle: "E02", GUID: "g2", Quality: "HDTV-720p", SizeBytes: 1, GrabbedAt: start.Add(time.Hour)},
		} {
			if _, err := lib.AddEpisodeDownload(download); err != nil {
				t.Fatalf("AddEpisodeDownload(%s) error = %v", download.ReleaseTitle, err)
			}
		}
		if _, err := lib.database.Exec(`UPDATE episode_downloads SET status = 'completed' WHERE release_title = 'E02'`); err != nil {
			t.Fatalf("marking E02 completed: %v", err)
		}

		got, err := lib.ActiveEpisodeDownloads()
		if err != nil {
			t.Fatalf("ActiveEpisodeDownloads() error = %v", err)
		}
		var titles []string
		for _, download := range got {
			titles = append(titles, download.ReleaseTitle)
		}
		want := []string{"E03", "E01"}
		if !slices.Equal(titles, want) {
			t.Errorf("titles = %v, want %v", titles, want)
		}
	})
}

func TestUpdateEpisodeDownloadStatus(t *testing.T) {
	lib := openTestLibrary(t)
	pilot := Episode{SeasonNumber: 1, EpisodeNumber: 1, Title: "Pilot", AirDate: "2008-01-20", Monitored: true}
	if err := lib.AddShow(Show{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, Monitored: true}, []Episode{pilot}); err != nil {
		t.Fatalf("AddShow() error = %v", err)
	}
	download := EpisodeDownload{
		ShowTMDBID:    1396,
		SeasonNumber:  1,
		EpisodeNumber: 1,
		ReleaseTitle:  "Breaking.Bad.S01E01.720p.HDTV.x264-GRP",
		GUID:          "guid-1",
		Quality:       "HDTV-720p",
		SizeBytes:     900,
	}

	t.Run("completed download lets the episode be grabbed again", func(t *testing.T) {
		first, err := lib.AddEpisodeDownload(download)
		if err != nil {
			t.Fatalf("AddEpisodeDownload() error = %v", err)
		}
		if err := lib.UpdateEpisodeDownloadStatus(first.ID, DownloadStatusCompleted); err != nil {
			t.Fatalf("UpdateEpisodeDownloadStatus() error = %v", err)
		}
		_, found, err := lib.ActiveEpisodeDownload(1396, 1, 1)
		if err != nil {
			t.Fatalf("ActiveEpisodeDownload() error = %v", err)
		}
		if found {
			t.Fatal("found = true after completing the download, want false")
		}
		second, err := lib.AddEpisodeDownload(download)
		if err != nil {
			t.Fatalf("second AddEpisodeDownload() error = %v", err)
		}
		if second.ID == first.ID {
			t.Errorf("second.ID = %d, want a new row ID distinct from %d", second.ID, first.ID)
		}
	})

	t.Run("unknown ID returns ErrDownloadNotFound", func(t *testing.T) {
		err := lib.UpdateEpisodeDownloadStatus(999, DownloadStatusCompleted)
		if !errors.Is(err, ErrDownloadNotFound) {
			t.Fatalf("UpdateEpisodeDownloadStatus(999) error = %v, want ErrDownloadNotFound", err)
		}
	})
}

func TestFailedEpisodeGUIDs(t *testing.T) {
	lib := openTestLibrary(t)
	episodes := []Episode{
		{SeasonNumber: 1, EpisodeNumber: 1, Title: "Pilot", Monitored: true},
		{SeasonNumber: 1, EpisodeNumber: 2, Title: "Cat's in the Bag...", Monitored: true},
	}
	if err := lib.AddShow(Show{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, Monitored: true}, episodes); err != nil {
		t.Fatalf("AddShow() error = %v", err)
	}
	record := func(episode int, guid string, status DownloadStatus) {
		t.Helper()
		saved, err := lib.AddEpisodeDownload(EpisodeDownload{
			ShowTMDBID:    1396,
			SeasonNumber:  1,
			EpisodeNumber: episode,
			ReleaseTitle:  "release-" + guid,
			GUID:          guid,
			Quality:       "WEBDL-1080p",
			SizeBytes:     900,
		})
		if err != nil {
			t.Fatalf("AddEpisodeDownload(%q) error = %v", guid, err)
		}
		if status != DownloadStatusDownloading {
			if err := lib.UpdateEpisodeDownloadStatus(saved.ID, status); err != nil {
				t.Fatalf("UpdateEpisodeDownloadStatus(%q) error = %v", guid, err)
			}
		}
	}

	record(1, "guid-failed-1", DownloadStatusFailed)
	record(1, "guid-failed-2", DownloadStatusFailed)
	record(1, "guid-completed", DownloadStatusCompleted)
	record(1, "guid-downloading", DownloadStatusDownloading)
	record(2, "guid-other-episode", DownloadStatusFailed)

	t.Run("only that episode's failed downloads", func(t *testing.T) {
		got, err := lib.FailedEpisodeGUIDs(1396, 1, 1)
		if err != nil {
			t.Fatalf("FailedEpisodeGUIDs() error = %v", err)
		}
		slices.Sort(got)
		want := []string{"guid-failed-1", "guid-failed-2"}
		if !slices.Equal(got, want) {
			t.Errorf("FailedEpisodeGUIDs() = %v, want %v", got, want)
		}
	})

	t.Run("no failures", func(t *testing.T) {
		got, err := lib.FailedEpisodeGUIDs(1396, 2, 5)
		if err != nil || len(got) != 0 {
			t.Errorf("FailedEpisodeGUIDs() = %v, %v; want none", got, err)
		}
	})
}

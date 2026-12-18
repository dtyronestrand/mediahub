package library

import (
	"errors"
	"testing"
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

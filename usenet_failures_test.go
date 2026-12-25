package main

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/dtyronestrand/mediahub/internal/sabnzbd"
)

func TestMarkFailedUsenetDownloads(t *testing.T) {
	failedJob := func(name string, at time.Time) sabnzbd.Job {
		return sabnzbd.Job{Name: name, Category: "mediahub", Status: sabnzbd.StatusFailed, FailMessage: "Repair failed, not enough repair blocks (5 short)", Completed: at.Unix()}
	}
	later := time.Now().Add(time.Hour)

	t.Run("marks the matching episode download failed", func(t *testing.T) {
		lib := openBreakingBadLibrary(t)
		addTestEpisodeDownload(t, lib, 1, 1, "Breaking.Bad.S01E01.1080p.WEB-GRP")
		addTestEpisodeDownload(t, lib, 1, 2, "Breaking.Bad.S01E02.1080p.WEB-GRP")
		usenet := &stubUsenetHistory{jobs: []sabnzbd.Job{failedJob("tv-1396-s01e01", later)}}

		marked, err := markFailedUsenetDownloads(lib, usenet)
		if err != nil {
			t.Fatalf("markFailedUsenetDownloads() error = %v", err)
		}
		if len(marked) != 1 || !strings.Contains(marked[0], "Breaking.Bad.S01E01") || !strings.Contains(marked[0], "5 short") {
			t.Errorf("marked = %q, want the S01E01 release with SABnzbd's reason", marked)
		}
		active, err := lib.ActiveEpisodeDownloads()
		if err != nil {
			t.Fatalf("ActiveEpisodeDownloads() error = %v", err)
		}
		if len(active) != 1 || active[0].EpisodeNumber != 2 {
			t.Errorf("active downloads = %+v, want only S01E02 left", active)
		}
	})

	t.Run("marks movie and book downloads failed", func(t *testing.T) {
		lib := openBooksLibrary(t)
		addTestMovie(t, lib, 603, "The Matrix", 1999)
		movie := addTestDownload(t, lib, 603, "The.Matrix.1999.1080p.BluRay-GRP")
		addTestBookDownload(t, lib, 427578, "Project Hail Mary by Andy Weir EPUB")
		usenet := &stubUsenetHistory{jobs: []sabnzbd.Job{
			failedJob("tmdb-603", movie.GrabbedAt.Add(time.Hour)),
			failedJob("book-427578", later),
		}}

		marked, err := markFailedUsenetDownloads(lib, usenet)
		if err != nil {
			t.Fatalf("markFailedUsenetDownloads() error = %v", err)
		}
		if len(marked) != 2 {
			t.Errorf("marked = %q, want the movie and the book", marked)
		}
		movies, _ := lib.ActiveDownloads()
		books, _ := lib.ActiveBookDownloads()
		if len(movies) != 0 || len(books) != 0 {
			t.Errorf("active movies = %d, books = %d; want none", len(movies), len(books))
		}
	})

	t.Run("an old failure does not fail a newer grab", func(t *testing.T) {
		lib := openBreakingBadLibrary(t)
		addTestEpisodeDownload(t, lib, 1, 1, "Breaking.Bad.S01E01.720p.WEB-OTHER")
		usenet := &stubUsenetHistory{jobs: []sabnzbd.Job{failedJob("tv-1396-s01e01", time.Now().Add(-time.Hour))}}

		marked, err := markFailedUsenetDownloads(lib, usenet)
		if err != nil || len(marked) != 0 {
			t.Errorf("markFailedUsenetDownloads() = %q, %v; want nothing marked", marked, err)
		}
		active, _ := lib.ActiveEpisodeDownloads()
		if len(active) != 1 {
			t.Errorf("active downloads = %d, want the new grab still downloading", len(active))
		}
	})

	t.Run("completed jobs are not failures", func(t *testing.T) {
		lib := openBreakingBadLibrary(t)
		addTestEpisodeDownload(t, lib, 1, 1, "Breaking.Bad.S01E01.1080p.WEB-GRP")
		done := failedJob("tv-1396-s01e01", later)
		done.Status = sabnzbd.StatusCompleted
		usenet := &stubUsenetHistory{jobs: []sabnzbd.Job{done}}

		if marked, err := markFailedUsenetDownloads(lib, usenet); err != nil || len(marked) != 0 {
			t.Errorf("markFailedUsenetDownloads() = %q, %v; want nothing marked", marked, err)
		}
	})

	t.Run("SABnzbd unreachable", func(t *testing.T) {
		usenet := &stubUsenetHistory{err: errors.New("connection refused")}

		if _, err := markFailedUsenetDownloads(openBreakingBadLibrary(t), usenet); err == nil {
			t.Error("markFailedUsenetDownloads() error = nil, want SABnzbd's error")
		}
	})
}

func TestLatestFailedJobs(t *testing.T) {
	jobs := []sabnzbd.Job{
		{Name: "tv-1396-s01e01", Status: sabnzbd.StatusFailed, Completed: 300, FailMessage: "newest"},
		{Name: "tv-1396-s01e01", Status: sabnzbd.StatusFailed, Completed: 100, FailMessage: "oldest"},
		{Name: "tv-1396-s01e02", Status: sabnzbd.StatusCompleted, Completed: 200},
	}

	got := latestFailedJobs(jobs)

	if len(got) != 1 || got["tv-1396-s01e01"].FailMessage != "newest" {
		t.Errorf("latestFailedJobs() = %+v, want only the newest S01E01 failure", got)
	}
}

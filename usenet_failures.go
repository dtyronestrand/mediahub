package main

import (
	"fmt"
	"log"
	"time"

	"github.com/dtyronestrand/mediahub/internal/grab"
	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/sabnzbd"
)

func latestFailedJobs(jobs []sabnzbd.Job) map[string]sabnzbd.Job {
	failed := make(map[string]sabnzbd.Job)
	for _, job := range jobs {
		if job.Status != sabnzbd.StatusFailed {
			continue
		}
		if existing, found := failed[job.Name]; found && existing.Completed >= job.Completed {
			continue
		}
		failed[job.Name] = job
	}
	return failed
}

func failedSince(failed map[string]sabnzbd.Job, tag string, grabbedAt time.Time) (sabnzbd.Job, bool) {
	job, found := failed[tag]
	if !found {
		return sabnzbd.Job{}, false
	}
	if time.Unix(job.Completed, 0).Before(grabbedAt.Truncate(time.Second)) {
		return sabnzbd.Job{}, false
	}
	return job, true
}

func markFailedUsenetDownloads(lib *library.Library, usenet usenetHistory) ([]string, error) {
	jobs, err := usenet.History(downloadCategory)
	if err != nil {
		return nil, fmt.Errorf("reading SABnzbd history: %w", err)
	}
	failed := latestFailedJobs(jobs)
	if len(failed) == 0 {
		return nil, nil
	}

	var marked []string

	movies, err := lib.ActiveDownloads()
	if err != nil {
		return marked, fmt.Errorf("getting active movie downloads: %w", err)
	}
	for _, download := range movies {
		job, found := failedSince(failed, movieTag(download.TMDBID), download.GrabbedAt)
		if !found {
			continue
		}
		if err := lib.UpdateDownloadStatus(download.ID, library.DownloadStatusFailed); err != nil {
			return marked, fmt.Errorf("marking %q failed: %w", download.ReleaseTitle, err)
		}
		marked = append(marked, fmt.Sprintf("%s (%s)", download.ReleaseTitle, job.FailMessage))
	}

	episodes, err := lib.ActiveEpisodeDownloads()
	if err != nil {
		return marked, fmt.Errorf("getting active episode downloads: %w", err)
	}
	for _, download := range episodes {
		tag := grab.EpisodeTag(download.ShowTMDBID, download.SeasonNumber, download.EpisodeNumber)
		job, found := failedSince(failed, tag, download.GrabbedAt)
		if !found {
			continue
		}
		if err := lib.UpdateEpisodeDownloadStatus(download.ID, library.DownloadStatusFailed); err != nil {
			return marked, fmt.Errorf("marking %q failed: %w", download.ReleaseTitle, err)
		}
		marked = append(marked, fmt.Sprintf("%s (%s)", download.ReleaseTitle, job.FailMessage))
	}

	books, err := lib.ActiveBookDownloads()
	if err != nil {
		return marked, fmt.Errorf("getting active book downloads: %w", err)
	}
	for _, download := range books {
		job, found := failedSince(failed, grab.BookTag(download.BookHardcoverID), download.GrabbedAt)
		if !found {
			continue
		}
		if err := lib.UpdateBookDownloadStatus(download.ID, library.DownloadStatusFailed); err != nil {
			return marked, fmt.Errorf("marking %q failed: %w", download.ReleaseTitle, err)
		}
		marked = append(marked, fmt.Sprintf("%s (%s)", download.ReleaseTitle, job.FailMessage))
	}

	return marked, nil
}

func logUsenetFailures(lib *library.Library, usenet usenetHistory) {
	marked, err := markFailedUsenetDownloads(lib, usenet)
	for _, description := range marked {
		log.Printf("download failed in SABnzbd: %s", description)
	}
	if err != nil {
		log.Printf("checking SABnzbd failures: %v", err)
	}
}

package main

import (
	"log"

	"github.com/dtyronestrand/mediahub/internal/qbittorrent"
	"github.com/dtyronestrand/mediahub/internal/sabnzbd"
)

type usenetHistory interface {
	History(category string) ([]sabnzbd.Job, error)
}

type combinedLister struct {
	torrents torrentLister
	usenet   usenetHistory
	paths    pathMapping
}

func (l combinedLister) Login() error {
	return l.torrents.Login()
}

func (l combinedLister) Torrents(category string) ([]qbittorrent.Torrent, error) {
	torrents, err := l.torrents.Torrents(category)
	if err != nil {
		return nil, err
	}
	if l.usenet == nil {
		return torrents, nil
	}

	jobs, err := l.usenet.History(category)
	if err != nil {
		log.Printf("reading SABnzbd history: %v", err)
		return torrents, nil
	}

	for _, job := range jobs {
		if job.Status != sabnzbd.StatusCompleted {
			continue
		}
		torrents = append(torrents, qbittorrent.Torrent{
			Name:         job.Name,
			Hash:         job.ID,
			Category:     job.Category,
			Tags:         job.Name,
			Progress:     1,
			ContentPath:  l.paths.translate(job.Storage),
			CompletionOn: job.Completed,
		})
	}
	return torrents, nil
}

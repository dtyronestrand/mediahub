package main

import (
	"fmt"

	"github.com/dtyronestrand/mediahub/internal/library"
)

func checkDownloads(lib *library.Library, lister torrentLister) ([]library.Download, error) {
	downloads, err := lib.ActiveDownloads()
	if err != nil {
		return nil, fmt.Errorf("getting active downloads from library: %w", err)
	}
	if len(downloads) == 0 {
		return nil, nil
	}

	if err := lister.Login(); err != nil {
		return nil, fmt.Errorf("logging into qBittorrent: %w", err)
	}
	torrents, err := lister.Torrents(downloadCategory)
	if err != nil {
		return nil, fmt.Errorf("getting torrents from qBittorrent: %w", err)
	}

	var completed []library.Download
	for _, download := range downloads {
		torrent, found := findTorrentByTag(torrents, movieTag(download.TMDBID))
		if !found {
			continue
		}
		if torrent.Progress < 1 {
			continue
		}

		err := lib.UpdateDownloadStatus(download.ID, library.DownloadStatusCompleted)
		if err != nil {
			return completed, fmt.Errorf("marking %q completed: %w", download.ReleaseTitle, err)
		}
		download.Status = library.DownloadStatusCompleted
		completed = append(completed, download)
	}
	return completed, nil
}

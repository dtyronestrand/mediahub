package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/dtyronestrand/mediahub/internal/grab"
	"github.com/dtyronestrand/mediahub/internal/importer"
	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/naming"
)

func importEpisodeDownload(lib *library.Library, download library.EpisodeDownload, contentPath string, tvPath string) (string, error) {
	show, err := lib.GetShow(download.ShowTMDBID)
	if err != nil {
		return "", fmt.Errorf("looking up show %d: %w", download.ShowTMDBID, err)
	}
	existingFile, hadExistingFile, err := lib.EpisodeFileFor(show.TMDBID, download.SeasonNumber, download.EpisodeNumber)
	if err != nil {
		return "", fmt.Errorf("checking existing episode file: %w", err)
	}
	sourcePath, err := importer.FindMovieFile(contentPath)
	if err != nil {
		return "", err
	}
	destinationPath := filepath.Join(
		tvPath,
		naming.ShowFolder(show.Title, show.Year),
		naming.SeasonFolder(download.SeasonNumber),
		naming.EpisodeFile(show.Title, download.SeasonNumber, download.EpisodeNumber, download.Quality, filepath.Ext(sourcePath)),
	)
	if err := importer.ImportFile(sourcePath, destinationPath); err != nil {
		return "", err
	}

	info, err := os.Stat(destinationPath)
	if err != nil {
		return "", fmt.Errorf("checking imported file: %w", err)
	}
	err = lib.SaveEpisodeFile(library.EpisodeFile{
		ShowTMDBID:    show.TMDBID,
		SeasonNumber:  download.SeasonNumber,
		EpisodeNumber: download.EpisodeNumber,
		Quality:       download.Quality,
		Path:          destinationPath,
		SizeBytes:     info.Size(),
		ImportedAt:    time.Now(),
	})
	if err != nil {
		return "", fmt.Errorf("saving episode file: %w", err)
	}
	if hadExistingFile && existingFile.Path != "" && existingFile.Path != destinationPath {
		if err := os.Remove(existingFile.Path); err != nil && !os.IsNotExist(err) {
			log.Printf("removing replaced episode file %s: %v", existingFile.Path, err)
		}
	}
	return destinationPath, nil

}

func checkEpisodeDownloads(lib *library.Library, lister torrentLister, tvPath string) ([]library.EpisodeDownload, error) {
	downloads, err := lib.ActiveEpisodeDownloads()
	if err != nil {
		return nil, fmt.Errorf("getting active episode downloads from library: %w", err)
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

	var completed []library.EpisodeDownload
	for _, download := range downloads {
		tag := grab.EpisodeTag(download.ShowTMDBID, download.SeasonNumber, download.EpisodeNumber)
		torrent, found := findCompletedTorrentByTag(torrents, tag, download.GrabbedAt)
		if !found {
			continue
		}
		importedPath, err := importEpisodeDownload(lib, download, torrent.ContentPath, tvPath)
		if err != nil {
			log.Printf("importing %q: %v", download.ReleaseTitle, err)
			continue
		}
		log.Printf("imported %s to %s", download.ReleaseTitle, importedPath)
		err = lib.UpdateEpisodeDownloadStatus(download.ID, library.DownloadStatusCompleted)
		if err != nil {
			return completed, fmt.Errorf("marking %q completed: %w", download.ReleaseTitle, err)
		}
		download.Status = library.DownloadStatusCompleted
		completed = append(completed, download)
	}
	return completed, nil
}

func logEpisodeDownloadCheck(lib *library.Library, lister torrentLister, tvPath string) {
	completed, err := checkEpisodeDownloads(lib, lister, tvPath)
	for _, download := range completed {
		log.Printf("episode download finished: %s", download.ReleaseTitle)
	}
	if err != nil {
		log.Printf("checking episode downloads: %v", err)
	}
}

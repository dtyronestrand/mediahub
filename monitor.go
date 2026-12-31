package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/dtyronestrand/mediahub/internal/importer"
	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/naming"
)

const downloadCheckInterval = 1 * time.Minute

func checkDownloads(lib *library.Library, lister torrentLister, moviesPath string) ([]library.Download, error) {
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
		torrent, found := findCompletedTorrentByTag(torrents, movieTag(download.TMDBID), download.GrabbedAt)
		if !found {
			continue
		}
		importedPath, err := importDownload(lib, download, torrent.ContentPath, moviesPath)
		if err != nil {
			log.Printf("importing %q: %v", download.ReleaseTitle, err)
			continue
		}
		log.Printf("imported %s to %s", download.ReleaseTitle, importedPath)

		err = lib.UpdateDownloadStatus(download.ID, library.DownloadStatusCompleted)
		if err != nil {
			return completed, fmt.Errorf("marking %q completed: %w", download.ReleaseTitle, err)
		}
		download.Status = library.DownloadStatusCompleted
		completed = append(completed, download)
	}
	return completed, nil
}

func monitorDownloads(ctx context.Context, interval time.Duration, check func()) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			check()
		}
	}
}

func logDownloadCheck(lib *library.Library, lister torrentLister, moviesPath string) {
	completed, err := checkDownloads(lib, lister, moviesPath)
	for _, download := range completed {
		log.Printf("download finished: %s", download.ReleaseTitle)
	}
	if err != nil {
		log.Printf("checking downloads: %v", err)
	}
}

func importDownload(lib *library.Library, download library.Download, contentPath string, moviesPath string) (string, error) {
	movie, err := lib.Get(download.TMDBID)
	if err != nil {
		return "", fmt.Errorf("looking up movie %d: %w", download.TMDBID, err)
	}

	existingFile, hadExistingFile, err := lib.MovieFileFor(movie.TMDBID)
	if err != nil {
		return "", fmt.Errorf("checking existing movie file: %w", err)
	}

	sourcePath, err := importer.FindMovieFile(contentPath)
	if err != nil {
		return "", err
	}

	destinationPath := filepath.Join(
		moviesPath,
		naming.MovieFolder(movie.Title, movie.Year),
		naming.MovieFile(movie.Title, movie.Year, download.Quality, filepath.Ext(sourcePath)),
	)
	if err := importer.ImportFile(sourcePath, destinationPath); err != nil {
		return "", err
	}

	info, err := os.Stat(destinationPath)
	if err != nil {
		return "", fmt.Errorf("checking imported file: %w", err)
	}
	err = lib.SaveMovieFile(library.MovieFile{
		TMDBID:     movie.TMDBID,
		Path:       destinationPath,
		Quality:    download.Quality,
		SizeBytes:  info.Size(),
		ImportedAt: time.Now(),
	})
	if err != nil {
		return "", fmt.Errorf("saving movie file: %w", err)
	}
	if hadExistingFile && existingFile.Path != "" && existingFile.Path != destinationPath {
		if err := os.Remove(existingFile.Path); err != nil && !os.IsNotExist(err) {
			log.Printf("removing replaced movie file %s: %v", existingFile.Path, err)
		}
	}
	return destinationPath, nil
}

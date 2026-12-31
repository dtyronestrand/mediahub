package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/dtyronestrand/mediahub/internal/grab"
	"github.com/dtyronestrand/mediahub/internal/importer"
	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/naming"
)

func importBookDownload(lib *library.Library, download library.BookDownload, contentPath string, booksPath string) (string, error) {
	book, err := lib.GetBook(download.BookHardcoverID)
	if err != nil {
		return "", fmt.Errorf("looking up book %d: %w", download.BookHardcoverID, err)
	}
	sourcePath, err := importer.FindEbookFile(contentPath)
	if err != nil {
		return "", err
	}
	extension := filepath.Ext(sourcePath)
	destinationPath := filepath.Join(
		booksPath,
		naming.AuthorFolder(book.Authors),
		naming.BookFolder(book.Title, book.Year),
		naming.BookFile(book.Title, book.Year, extension),
	)
	if err := importer.ImportFile(sourcePath, destinationPath); err != nil {
		return "", err
	}
	info, err := os.Stat(destinationPath)
	if err != nil {
		return "", fmt.Errorf("checking imported file: %w", err)
	}
	err = lib.SaveBookFile(library.BookFile{
		BookHardcoverID: book.HardcoverID,
		Path:            destinationPath,
		Format:          strings.TrimPrefix(strings.ToLower(extension), "."),
		SizeBytes:       info.Size(),
		ImportedAt:      time.Now(),
	})
	if err != nil {
		return "", fmt.Errorf("saving book file: %w", err)
	}
	return destinationPath, nil
}

func checkBookDownloads(lib *library.Library, lister torrentLister, booksPath string) ([]library.BookDownload, error) {
	downloads, err := lib.ActiveBookDownloads()
	if err != nil {
		return nil, fmt.Errorf("getting active book downloads from library: %w", err)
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

	var completed []library.BookDownload
	for _, download := range downloads {
		torrent, found := findCompletedTorrentByTag(torrents, grab.BookTag(download.BookHardcoverID), download.GrabbedAt)
		if !found {
			continue
		}
		importedPath, err := importBookDownload(lib, download, torrent.ContentPath, booksPath)
		if err != nil {
			log.Printf("importing %q: %v", download.ReleaseTitle, err)
			continue
		}
		log.Printf("imported %s to %s", download.ReleaseTitle, importedPath)
		if err := lib.UpdateBookDownloadStatus(download.ID, library.DownloadStatusCompleted); err != nil {
			return completed, fmt.Errorf("marking %q completed: %w", download.ReleaseTitle, err)
		}
		download.Status = library.DownloadStatusCompleted
		completed = append(completed, download)
	}
	return completed, nil
}

func logBookDownloadCheck(lib *library.Library, lister torrentLister, booksPath string) {
	completed, err := checkBookDownloads(lib, lister, booksPath)
	for _, download := range completed {
		log.Printf("book download finished: %s", download.ReleaseTitle)
	}
	if err != nil {
		log.Printf("checking book downloads: %v", err)
	}
}

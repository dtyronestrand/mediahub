package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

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

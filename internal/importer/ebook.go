package importer

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
)

var ErrNoEbookFile = errors.New("importer: no ebook file found")

var ebookExtensions = []string{".epub", ".azw3", ".mobi"}

func FindEbookFile(contentPath string) (string, error) {
	found := make(map[string]string)

	err := filepath.WalkDir(contentPath, func(currentPath string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		extension := strings.ToLower(filepath.Ext(currentPath))
		if _, seen := found[extension]; !seen {
			found[extension] = currentPath
		}
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("searching %s for an ebook file: %w", contentPath, err)
	}
	for _, extension := range ebookExtensions {
		if path, ok := found[extension]; ok {
			return path, nil
		}
	}
	return "", fmt.Errorf("searching %s: %w", contentPath, ErrNoEbookFile)
}

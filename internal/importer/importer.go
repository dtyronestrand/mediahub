package importer

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
)

var ErrNoVideoFile = errors.New("importer: no video file found")

var videoExtensions = map[string]bool{
	".mkv": true,
	".mp4": true,
	".avi": true,
	".m4v": true,
}

func FindMovieFile(contentPath string) (string, error) {
	var largestPath string
	var largestSize int64

	err := filepath.WalkDir(contentPath, func(currentPath string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		extension := strings.ToLower(filepath.Ext(currentPath))
		if !videoExtensions[extension] {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Size() > largestSize {
			largestSize = info.Size()
			largestPath = currentPath
		}
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("searching %s for a video file: %w", contentPath, err)
	}
	if largestPath == "" {
		return "", fmt.Errorf("searching %s: %w", contentPath, ErrNoVideoFile)
	}
	return largestPath, nil
}

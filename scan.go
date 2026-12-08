package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"strconv"
	"time"

	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/parser"
	"github.com/dtyronestrand/mediahub/internal/tmdb"
)

type VideoFile struct {
	Name    string
	Size    int64
	Release parser.Release
}

func printRelease(out io.Writer, rel parser.Release) {
	year := ""
	if rel.Year != 0 {
		year = strconv.Itoa(rel.Year)
	}
	fmt.Fprintf(out, "Title:      %s\n", rel.Title)
	fmt.Fprintf(out, "Year:       %s\n", year)
	fmt.Fprintf(out, "Resolution: %s\n", rel.Resolution)
	fmt.Fprintf(out, "Source:     %s\n", rel.Source)
	fmt.Fprintf(out, "Codec:      %s\n", rel.Codec)
	fmt.Fprintf(out, "Group:      %s\n", rel.Group)
}
func totalSize(files []VideoFile) int64 {
	var total int64
	for _, file := range files {
		total += file.Size
	}
	return total
}

func addMovieToLibrary(lib *library.Library, movie tmdb.Movie) error {
	if err := lib.Add(tmdbToLibraryMovie(movie)); err != nil {
		if errors.Is(err, library.ErrAlreadyExists) {
			return fmt.Errorf("%s (%d) is already in your library", movie.Title, movie.Year())
		}
		return fmt.Errorf("adding movie to library: %w", err)
	}
	return nil
}

func tmdbToLibraryMovie(tmdbMovie tmdb.Movie) library.Movie {
	return library.Movie{
		TMDBID:    tmdbMovie.ID,
		Title:     tmdbMovie.Title,
		Year:      tmdbMovie.Year(),
		AddedOn:   time.Now(),
		Monitored: true,
	}
}

func scanVideoFolder(folder string, minimumSize int64) ([]VideoFile, error) {
	var files []VideoFile
	err := filepath.WalkDir(folder, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if path == folder {
				return err
			}
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {

			return nil
		}
		if info.Size() < minimumSize {
			return nil
		}
		if !parser.IsVideo(filepath.Ext(d.Name())) {
			return nil
		}
		relPath, err := filepath.Rel(folder, path)
		if err != nil {
			return err
		}
		files = append(files, VideoFile{
			Name:    relPath,
			Size:    info.Size(),
			Release: parser.ParseRelease(d.Name()),
		})
		return nil
	})

	return files, err
}

func humanSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

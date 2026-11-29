package main

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Movie struct {
	Title     string
	Year      int
	Path      string
	Monitored bool
}

type FileInfo struct {
	Name string
	Size string
}

var videoExtensions = map[string]struct{}{
	"mp4": {},
	"mkv": {},
	"avi": {},
	"mov": {},
	"flv": {},
}

func main() {
	fmt.Println("MediaHub is running...")
	var minimumSize int64
	flag.Int64Var(&minimumSize, "m", 0, "Minimum file size in bytes to consider as a video")
	flag.Parse()

	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <video_folder>\n", os.Args[0])
		os.Exit(1)
	}

	videoFolder := os.Args[1]
	files, err := scanVideoFolder(videoFolder, minimumSize)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error scanning video folder: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Found %d video files in %q\n", len(files), videoFolder)
	for _, file := range files {
		fmt.Printf("- %s (%s )\n", file.Name, file.Size)
	}

}

func (m *Movie) Describe() string {
	return fmt.Sprintf("%s (%d)", m.Title, m.Year)
}

func (m *Movie) Monitor() {
	m.Monitored = true

}

func (m *Movie) Unmonitor() {
	m.Monitored = false

}

func NewMovie(title, yearStr, path string) (*Movie, error) {
	if title == "" {
		return nil, errors.New("title cannot be empty")
	}
	year, err := parseYear(yearStr)
	if err != nil {
		return nil, fmt.Errorf("invalid year: %w", err)
	}
	if !isVideo(filepath.Ext(path)) {
		return nil, fmt.Errorf("file %q is not a recognized video format", path)
	}
	return &Movie{
		Title: title,
		Year:  year,
		Path:  path,
	}, nil
}
func isVideo(ext string) bool {

	ext = strings.ToLower(strings.TrimPrefix(ext, "."))
	_, ok := videoExtensions[ext]
	return ok
}

func parseYear(s string) (int, error) {
	year, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid year format: %w", err)
	}
	if year < 1888 {
		return 0, fmt.Errorf("year %d is before the first known film", year)
	}
	return year, nil
}

func monitored(movies []*Movie) []*Movie {
	var result []*Movie
	for _, m := range movies {
		if m != nil && m.Monitored {
			result = append(result, m)
		}
	}
	return result
}

func scanVideoFolder(folder string, minimumSize int64) ([]FileInfo, error) {
	var files []FileInfo
	err := filepath.WalkDir(folder, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error accessing %q: %v\n", path, err)
			return err
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting info for %q: %v\n", path, err)
			return err
		}
		if info.Size() < minimumSize {
			return nil
		}
		if !isVideo(filepath.Ext(d.Name())) {
			return nil
		}
		files = append(files, FileInfo{
			Name: d.Name(),
			Size: humanSize(info.Size()),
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

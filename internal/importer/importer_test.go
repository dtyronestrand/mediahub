package importer

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestFile(t *testing.T, path string, sizeBytes int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("creating folder for %s: %v", path, err)
	}
	content := []byte(strings.Repeat("x", sizeBytes))
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
}

func TestFindMovieFile(t *testing.T) {
	t.Run("single file download", func(t *testing.T) {
		downloadFolder := t.TempDir()
		moviePath := filepath.Join(downloadFolder, "Dune.1984.1080p.BluRay.mkv")
		writeTestFile(t, moviePath, 100)

		got, err := FindMovieFile(moviePath)
		if err != nil {
			t.Fatalf("FindMovieFile() error = %v", err)
		}
		if got != moviePath {
			t.Errorf("FindMovieFile() = %q, want %q", got, moviePath)
		}
	})

	t.Run("folder with sample, subtitles and extras picks the largest video", func(t *testing.T) {
		releaseFolder := filepath.Join(t.TempDir(), "Dune.1984.1080p.BluRay")
		moviePath := filepath.Join(releaseFolder, "Dune.1984.1080p.BluRay.MKV")
		writeTestFile(t, moviePath, 500)
		writeTestFile(t, filepath.Join(releaseFolder, "Sample", "dune-sample.mkv"), 50)
		writeTestFile(t, filepath.Join(releaseFolder, "Dune.1984.en.srt"), 20)
		writeTestFile(t, filepath.Join(releaseFolder, "RARBG.txt"), 900)

		got, err := FindMovieFile(releaseFolder)
		if err != nil {
			t.Fatalf("FindMovieFile() error = %v", err)
		}
		if got != moviePath {
			t.Errorf("FindMovieFile() = %q, want %q", got, moviePath)
		}
	})

	t.Run("folder with no video files", func(t *testing.T) {
		releaseFolder := t.TempDir()
		writeTestFile(t, filepath.Join(releaseFolder, "readme.txt"), 10)

		_, err := FindMovieFile(releaseFolder)
		if !errors.Is(err, ErrNoVideoFile) {
			t.Fatalf("FindMovieFile() error = %v, want ErrNoVideoFile", err)
		}
	})

	t.Run("path that does not exist", func(t *testing.T) {
		missingPath := filepath.Join(t.TempDir(), "gone")

		_, err := FindMovieFile(missingPath)
		if !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("FindMovieFile() error = %v, want fs.ErrNotExist", err)
		}
	})
}

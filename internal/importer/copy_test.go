package importer

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func assertFileSize(t *testing.T, path string, wantBytes int64) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat(%s) error = %v", path, err)
	}
	if info.Size() != wantBytes {
		t.Errorf("%s is %d bytes, want %d", path, info.Size(), wantBytes)
	}
}

func TestCopyFile(t *testing.T) {
	folder := t.TempDir()
	sourcePath := filepath.Join(folder, "source.mkv")
	destinationPath := filepath.Join(folder, "destination.mkv")
	writeTestFile(t, sourcePath, 1234)

	if err := copyFile(sourcePath, destinationPath); err != nil {
		t.Fatalf("copyFile() error = %v", err)
	}
	assertFileSize(t, destinationPath, 1234)
	assertFileSize(t, sourcePath, 1234)

	_, err := os.Stat(destinationPath + ".partial")
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("partial file was left behind, Stat error = %v", err)
	}
}

func TestImportFile(t *testing.T) {
	t.Run("creates library folders and keeps the original", func(t *testing.T) {
		sourcePath := filepath.Join(t.TempDir(), "Dune.1984.1080p.BluRay.mkv")
		writeTestFile(t, sourcePath, 500)
		destinationPath := filepath.Join(t.TempDir(), "Movies", "Dune (1984)", "Dune (1984) Bluray-1080p.mkv")

		if err := ImportFile(sourcePath, destinationPath); err != nil {
			t.Fatalf("ImportFile() error = %v", err)
		}
		assertFileSize(t, destinationPath, 500)
		assertFileSize(t, sourcePath, 500)
	})

	t.Run("refuses to overwrite an existing file", func(t *testing.T) {
		sourcePath := filepath.Join(t.TempDir(), "new.mkv")
		writeTestFile(t, sourcePath, 500)
		destinationPath := filepath.Join(t.TempDir(), "Dune (1984) Bluray-1080p.mkv")
		writeTestFile(t, destinationPath, 300)

		err := ImportFile(sourcePath, destinationPath)
		if !errors.Is(err, fs.ErrExist) {
			t.Fatalf("ImportFile() error = %v, want fs.ErrExist", err)
		}
		assertFileSize(t, destinationPath, 300)
	})

	t.Run("missing source", func(t *testing.T) {
		sourcePath := filepath.Join(t.TempDir(), "gone.mkv")
		destinationPath := filepath.Join(t.TempDir(), "Dune (1984).mkv")

		err := ImportFile(sourcePath, destinationPath)
		if !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("ImportFile() error = %v, want fs.ErrNotExist", err)
		}
	})
}

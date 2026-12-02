package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/dtyronestrand/mediahub/internal/parser"
)

func TestYearParsing(t *testing.T) {
	yearTests := []struct {
		input   string
		wantErr bool
	}{
		{"2021", false},
		{"abc", true},
		{"1850", true},
		{"", true},
	}

	for _, tt := range yearTests {
		t.Run(tt.input, func(t *testing.T) {
			_, err := parseYear(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseYear(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestNewMovie(t *testing.T) {
	movieTests := []struct {
		name    string
		title   string
		year    string
		path    string
		wantErr bool
	}{
		{"empty title", "", "2010", "inception.mkv", true},
		{"bad year", "South Park", "nineteen ninety-nine", "south_park.mp4", true},
		{"not a video", "The Matrix", "1999", "the_matrix.txt", true},
		{"formatted correctly", "Interstellar", "2014", "interstellar.avi", false},
	}

	for _, tt := range movieTests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewMovie(tt.title, tt.year, tt.path)
			if (err != nil) != tt.wantErr {
				t.Errorf("newMovie(%q, %q, %q) error = %v", tt.title, tt.year, tt.path, err)
			}
		})
	}
}
func TestSizeFormat(t *testing.T) {
	tests := []struct {
		name  string
		bytes int64
		want  string
	}{
		{name: "zero", bytes: 0, want: "0 B"},
		{name: "single byte", bytes: 1, want: "1 B"},
		{name: "close to 1 KB", bytes: 1023, want: "1023 B"},
		{name: "1 KB exact", bytes: 1024, want: "1.0 KB"},
		{name: "fractional KB", bytes: 1536, want: "1.5 KB"},
		{name: "rounding up", bytes: 1588, want: "1.6 KB"},
		{name: "rounding down", bytes: 1572, want: "1.5 KB"},
		{name: "1 MB", bytes: 1048576, want: "1.0 MB"},
		{name: "fractional MB", bytes: 1572864, want: "1.5 MB"},
		{name: "1 GB", bytes: 1073741824, want: "1.0 GB"},
		{name: "1 TB", bytes: 1099511627776, want: "1.0 TB"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := humanSize(tt.bytes)
			if got != tt.want {
				t.Errorf("humanSize(%d) = %q, want %q", tt.bytes, got, tt.want)
			}
		})
	}
}
func TestMonitor(t *testing.T) {
	movie := &Movie{Title: "Inception", Year: 2010, Path: "/path/to/inception.mp4", Monitored: false}
	movie.Monitor()
	if !movie.Monitored {
		t.Errorf("Monitor() failed, expected Monitored to be true")
	}
}

func TestScanVideoFolder(t *testing.T) {
	dir := t.TempDir()
	nestedDir := filepath.Join(dir, "nested")
	if err := os.Mkdir(nestedDir, 0o755); err != nil {
		t.Fatalf("failed to create nested dir: %v", err)
	}

	testFiles := map[string]int{
		filepath.Join(dir, "movie.mp4"):      2048,
		filepath.Join(dir, "small.mkv"):      100,
		filepath.Join(dir, "notes.txt"):      2048,
		filepath.Join(nestedDir, "clip.MOV"): 1024,
	}
	for path, size := range testFiles {
		if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
			t.Fatalf("failed to create test file %q: %v", path, err)
		}
	}

	t.Run("all videos including nested", func(t *testing.T) {
		got, err := scanVideoFolder(dir, 0)
		if err != nil {
			t.Fatalf("scanVideoFolder() unexpected error: %v", err)
		}
		want := []VideoFile{
			{Name: "movie.mp4", Size: 2048, Release: parser.Release{Title: "movie"}},
			{Name: filepath.Join("nested", "clip.MOV"), Size: 1024, Release: parser.Release{Title: "clip"}},
			{Name: "small.mkv", Size: 100, Release: parser.Release{Title: "small"}},
		}
		if !slices.Equal(got, want) {
			t.Errorf("scanVideoFolder() = %+v, want %+v", got, want)
		}
	})

	t.Run("filters files below minimum size", func(t *testing.T) {
		got, err := scanVideoFolder(dir, 1024)
		if err != nil {
			t.Fatalf("scanVideoFolder() unexpected error: %v", err)
		}
		want := []VideoFile{
			{Name: "movie.mp4", Size: 2048, Release: parser.Release{Title: "movie"}},
			{Name: filepath.Join("nested", "clip.MOV"), Size: 1024, Release: parser.Release{Title: "clip"}},
		}
		if !slices.Equal(got, want) {
			t.Errorf("scanVideoFolder() = %+v, want %+v", got, want)
		}
	})

	t.Run("parses release fields from filenames", func(t *testing.T) {
		releaseDir := t.TempDir()
		subDir := filepath.Join(releaseDir, "movies")
		if err := os.Mkdir(subDir, 0o755); err != nil {
			t.Fatalf("failed to create subdir: %v", err)
		}
		filePath := filepath.Join(subDir, "The.Matrix.1999.1080p.BluRay.x264-GROUP.mkv")
		if err := os.WriteFile(filePath, make([]byte, 4096), 0o644); err != nil {
			t.Fatalf("failed to create test file: %v", err)
		}

		got, err := scanVideoFolder(releaseDir, 0)
		if err != nil {
			t.Fatalf("scanVideoFolder() unexpected error: %v", err)
		}
		want := []VideoFile{
			{
				Name: filepath.Join("movies", "The.Matrix.1999.1080p.BluRay.x264-GROUP.mkv"),
				Size: 4096,
				Release: parser.Release{
					Title:      "The Matrix",
					Year:       1999,
					Resolution: "1080p",
					Source:     "BluRay",
					Codec:      "H.264",
					Group:      "GROUP",
				},
			},
		}
		if !slices.Equal(got, want) {
			t.Errorf("scanVideoFolder() = %+v, want %+v", got, want)
		}
	})

	t.Run("empty directory", func(t *testing.T) {
		emptyDir := t.TempDir()
		got, err := scanVideoFolder(emptyDir, 0)
		if err != nil {
			t.Fatalf("scanVideoFolder() unexpected error: %v", err)
		}
		if len(got) != 0 {
			t.Errorf("scanVideoFolder() = %+v, want empty slice", got)
		}
	})

	t.Run("non-existent directory", func(t *testing.T) {
		missingDir := filepath.Join(t.TempDir(), "does-not-exist")
		_, err := scanVideoFolder(missingDir, 0)
		if err == nil {
			t.Errorf("scanVideoFolder() expected error for missing directory, got nil")
		}
	})

	t.Run("unreadable root directory returns error", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("running as root; chmod 0000 does not restrict access")
		}
		unreadableRoot := t.TempDir()
		if err := os.Chmod(unreadableRoot, 0o000); err != nil {
			t.Fatalf("failed to chmod root dir: %v", err)
		}
		t.Cleanup(func() {
			_ = os.Chmod(unreadableRoot, 0o755)
		})

		_, err := scanVideoFolder(unreadableRoot, 0)
		if err == nil {
			t.Errorf("scanVideoFolder() expected error for unreadable root directory, got nil")
		}
	})

	t.Run("skips unreadable subfolder and keeps going", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("running as root; chmod 0000 does not restrict access")
		}
		root := t.TempDir()
		lockedDir := filepath.Join(root, "locked")
		readableDir := filepath.Join(root, "readable")
		if err := os.Mkdir(lockedDir, 0o755); err != nil {
			t.Fatalf("failed to create locked dir: %v", err)
		}
		if err := os.Mkdir(readableDir, 0o755); err != nil {
			t.Fatalf("failed to create readable dir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(lockedDir, "secret.mp4"), make([]byte, 1024), 0o644); err != nil {
			t.Fatalf("failed to create locked video: %v", err)
		}
		if err := os.WriteFile(filepath.Join(readableDir, "visible.mp4"), make([]byte, 2048), 0o644); err != nil {
			t.Fatalf("failed to create readable video: %v", err)
		}
		if err := os.WriteFile(filepath.Join(root, "root.mkv"), make([]byte, 512), 0o644); err != nil {
			t.Fatalf("failed to create root video: %v", err)
		}
		if err := os.Chmod(lockedDir, 0o000); err != nil {
			t.Fatalf("failed to chmod locked dir: %v", err)
		}
		t.Cleanup(func() {
			_ = os.Chmod(lockedDir, 0o755)
		})

		got, err := scanVideoFolder(root, 0)
		if err != nil {
			t.Fatalf("scanVideoFolder() unexpected error: %v", err)
		}
		want := []VideoFile{
			{Name: filepath.Join("readable", "visible.mp4"), Size: 2048, Release: parser.Release{Title: "visible"}},
			{Name: "root.mkv", Size: 512, Release: parser.Release{Title: "root"}},
		}
		if !slices.Equal(got, want) {
			t.Errorf("scanVideoFolder() = %+v, want %+v", got, want)
		}
	})
}

func TestTotalSize(t *testing.T) {
	tests := []struct {
		name  string
		files []VideoFile
		want  int64
	}{
		{name: "empty", files: nil, want: 0},
		{name: "single file", files: []VideoFile{{Name: "a.mp4", Size: 1024}}, want: 1024},
		{name: "multiple files", files: []VideoFile{
			{Name: "a.mp4", Size: 2048},
			{Name: "b.mkv", Size: 1024},
			{Name: "c.mov", Size: 100},
		}, want: 3172},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := totalSize(tt.files); got != tt.want {
				t.Errorf("totalSize() = %d, want %d", got, tt.want)
			}
		})
	}
}

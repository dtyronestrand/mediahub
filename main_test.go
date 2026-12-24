package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/dtyronestrand/mediahub/internal/library"
	"github.com/dtyronestrand/mediahub/internal/parser"
	"github.com/dtyronestrand/mediahub/internal/tmdb"
)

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

func TestAddMovieToLibraryDuplicate(t *testing.T) {
	lib, err := library.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("library.Open() error = %v", err)
	}
	t.Cleanup(func() {
		if err := lib.Close(); err != nil {
			t.Errorf("lib.Close() error = %v", err)
		}
	})

	movie := tmdb.Movie{
		ID:          27205,
		Title:       "Inception",
		ReleaseDate: "2010-07-16",
	}

	if err := addMovieToLibrary(lib, movie); err != nil {
		t.Fatalf("first addMovieToLibrary() error = %v", err)
	}

	err = addMovieToLibrary(lib, movie)
	if err == nil {
		t.Fatal("second addMovieToLibrary() succeeded, want error")
	}
	want := "Inception (2010) is already in your library"
	if err.Error() != want {
		t.Errorf("addMovieToLibrary() error = %q, want %q", err.Error(), want)
	}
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

func TestGetConfig(t *testing.T) {
	unsetEnv := func(t *testing.T, key string) {
		t.Helper()
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("os.Unsetenv(%q) error = %v", key, err)
		}
	}

	t.Run("from environment variables without .env file", func(t *testing.T) {
		t.Chdir(t.TempDir())
		unsetEnv(t, "ENV_FILE")
		t.Setenv("TMDB_TOKEN", "cli-token")
		t.Setenv("PROWLARR_URL", "http://indexer.local")
		t.Setenv("PROWLARR_API_KEY", "indexer-key")

		got, err := getConfig()
		if err != nil {
			t.Fatalf("getConfig() unexpected error: %v", err)
		}
		want := Config{
			TMDBToken:      "cli-token",
			ProwlarrURL:    "http://indexer.local",
			ProwlarrAPIKey: "indexer-key",
		}
		if got != want {
			t.Errorf("getConfig() = %+v, want %+v", got, want)
		}
	})

	t.Run("environment variable overrides .env file", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("TMDB_TOKEN=dotenv-token\nPROWLARR_URL=http://dotenv.local\n"), 0o644); err != nil {
			t.Fatalf("failed to write .env: %v", err)
		}
		unsetEnv(t, "ENV_FILE")
		t.Setenv("TMDB_TOKEN", "cli-token")
		unsetEnv(t, "PROWLARR_URL")
		unsetEnv(t, "PROWLARR_API_KEY")

		got, err := getConfig()
		if err != nil {
			t.Fatalf("getConfig() unexpected error: %v", err)
		}
		want := Config{
			TMDBToken:      "cli-token",
			ProwlarrURL:    "http://dotenv.local",
			ProwlarrAPIKey: "",
		}
		if got != want {
			t.Errorf("getConfig() = %+v, want %+v", got, want)
		}
	})

	t.Run("falls back to default .env file", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("TMDB_TOKEN=dotenv-token\nPROWLARR_URL=http://dotenv.local\nPROWLARR_API_KEY=dotenv-key\n"), 0o644); err != nil {
			t.Fatalf("failed to write .env: %v", err)
		}
		unsetEnv(t, "ENV_FILE")
		unsetEnv(t, "TMDB_TOKEN")
		unsetEnv(t, "PROWLARR_URL")
		unsetEnv(t, "PROWLARR_API_KEY")

		got, err := getConfig()
		if err != nil {
			t.Fatalf("getConfig() unexpected error: %v", err)
		}
		want := Config{
			TMDBToken:      "dotenv-token",
			ProwlarrURL:    "http://dotenv.local",
			ProwlarrAPIKey: "dotenv-key",
		}
		if got != want {
			t.Errorf("getConfig() = %+v, want %+v", got, want)
		}
	})

	t.Run("falls back to ENV_FILE", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		customEnv := filepath.Join(dir, "custom.env")
		if err := os.WriteFile(customEnv, []byte("TMDB_TOKEN=custom-token\n"), 0o644); err != nil {
			t.Fatalf("failed to write custom.env: %v", err)
		}
		t.Setenv("ENV_FILE", customEnv)
		unsetEnv(t, "TMDB_TOKEN")
		unsetEnv(t, "PROWLARR_URL")
		unsetEnv(t, "PROWLARR_API_KEY")

		got, err := getConfig()
		if err != nil {
			t.Fatalf("getConfig() unexpected error: %v", err)
		}
		want := Config{TMDBToken: "custom-token"}
		if got != want {
			t.Errorf("getConfig() = %+v, want %+v", got, want)
		}
	})

	t.Run("errors when ENV_FILE does not exist", func(t *testing.T) {
		dir := t.TempDir()
		t.Chdir(dir)
		t.Setenv("ENV_FILE", filepath.Join(dir, "missing.env"))
		unsetEnv(t, "TMDB_TOKEN")
		unsetEnv(t, "PROWLARR_URL")
		unsetEnv(t, "PROWLARR_API_KEY")

		if _, err := getConfig(); err == nil {
			t.Fatal("getConfig() succeeded, want error")
		}
	})

	t.Run("reads the SABnzbd settings", func(t *testing.T) {
		t.Chdir(t.TempDir())
		unsetEnv(t, "ENV_FILE")
		unsetEnv(t, "TMDB_TOKEN")
		unsetEnv(t, "PROWLARR_URL")
		unsetEnv(t, "PROWLARR_API_KEY")
		t.Setenv("SABNZBD_URL", "http://localhost:8085")
		t.Setenv("SABNZBD_API_KEY", "sab-key")

		got, err := getConfig()
		if err != nil {
			t.Fatalf("getConfig() unexpected error: %v", err)
		}
		want := Config{SABnzbdURL: "http://localhost:8085", SABnzbdAPIKey: "sab-key"}
		if got != want {
			t.Errorf("getConfig() = %+v, want %+v", got, want)
		}
	})

	t.Run("returns empty config when variables are not set anywhere", func(t *testing.T) {
		t.Chdir(t.TempDir())
		unsetEnv(t, "ENV_FILE")
		unsetEnv(t, "TMDB_TOKEN")
		unsetEnv(t, "PROWLARR_URL")
		unsetEnv(t, "PROWLARR_API_KEY")

		got, err := getConfig()
		if err != nil {
			t.Fatalf("getConfig() unexpected error: %v", err)
		}
		if got != (Config{}) {
			t.Errorf("getConfig() = %+v, want zero Config", got)
		}
	})
}

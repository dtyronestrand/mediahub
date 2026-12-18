package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTVPath(t *testing.T) {
	emptyEnvFile := filepath.Join(t.TempDir(), "empty.env")
	if err := os.WriteFile(emptyEnvFile, nil, 0o600); err != nil {
		t.Fatalf("writing empty env file: %v", err)
	}
	t.Setenv("ENV_FILE", emptyEnvFile)

	t.Run("set", func(t *testing.T) {
		t.Setenv("TV_PATH", "/home/kramer/TV")
		got, err := tvPath()
		if err != nil {
			t.Fatalf("tvPath() error = %v", err)
		}
		if got != "/home/kramer/TV" {
			t.Errorf("tvPath() = %q, want %q", got, "/home/kramer/TV")
		}
	})

	t.Run("not set", func(t *testing.T) {
		t.Setenv("TV_PATH", "")
		_, err := tvPath()
		if err == nil || err.Error() != "TV_PATH environment variable must be set" {
			t.Errorf("tvPath() error = %v, want %q", err, "TV_PATH environment variable must be set")
		}
	})
}

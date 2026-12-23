package importer

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func writeFiles(t *testing.T, root string, names ...string) {
	t.Helper()
	for _, name := range names {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("creating folder for %s: %v", name, err)
		}
		if err := os.WriteFile(path, []byte("ebook"), 0o644); err != nil {
			t.Fatalf("writing %s: %v", name, err)
		}
	}
}

func TestFindEbookFile(t *testing.T) {
	tests := []struct {
		name  string
		files []string
		want  string
	}{
		{"single epub", []string{"Project Hail Mary.epub"}, "Project Hail Mary.epub"},
		{"epub preferred over other formats", []string{"book/Project Hail Mary.mobi", "book/Project Hail Mary.azw3", "book/Project Hail Mary.epub"}, "book/Project Hail Mary.epub"},
		{"azw3 preferred over mobi", []string{"Project Hail Mary.mobi", "Project Hail Mary.azw3"}, "Project Hail Mary.azw3"},
		{"uppercase extension", []string{"PROJECT HAIL MARY.EPUB"}, "PROJECT HAIL MARY.EPUB"},
		{"ignores other files", []string{"cover.jpg", "info.nfo", "Project Hail Mary.mobi"}, "Project Hail Mary.mobi"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			writeFiles(t, root, test.files...)

			got, err := FindEbookFile(root)

			if err != nil {
				t.Fatalf("FindEbookFile() error = %v", err)
			}
			if want := filepath.Join(root, test.want); got != want {
				t.Errorf("FindEbookFile() = %q, want %q", got, want)
			}
		})
	}

	t.Run("content path is the file itself", func(t *testing.T) {
		root := t.TempDir()
		writeFiles(t, root, "Project Hail Mary.epub")
		file := filepath.Join(root, "Project Hail Mary.epub")

		got, err := FindEbookFile(file)

		if err != nil || got != file {
			t.Errorf("FindEbookFile(file) = %q, %v, want %q, nil", got, err, file)
		}
	})

	t.Run("no ebook", func(t *testing.T) {
		root := t.TempDir()
		writeFiles(t, root, "Project Hail Mary.pdf", "cover.jpg")

		_, err := FindEbookFile(root)

		if !errors.Is(err, ErrNoEbookFile) {
			t.Errorf("FindEbookFile() error = %v, want ErrNoEbookFile", err)
		}
	})
}

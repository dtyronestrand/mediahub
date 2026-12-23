package library

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestAddBook(t *testing.T) {
	t.Run("saves the book and its authors in order", func(t *testing.T) {
		lib := openTestLibrary(t)
		addedOn := time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC)

		err := lib.AddBook(Book{
			HardcoverID: 12345,
			Title:       "Good Omens",
			Subtitle:    "The Nice and Accurate Prophecies of Agnes Nutter, Witch",
			Authors:     []string{"Terry Pratchett", "Neil Gaiman"},
			Year:        1990,
			Slug:        "good-omens",
			AddedOn:     addedOn,
			Monitored:   true,
		})
		if err != nil {
			t.Fatalf("AddBook() error = %v", err)
		}

		var title string
		var year int
		if err := lib.database.QueryRow("SELECT title, year FROM books WHERE hardcover_id = ?", 12345).Scan(&title, &year); err != nil {
			t.Fatalf("reading book row: %v", err)
		}
		if title != "Good Omens" || year != 1990 {
			t.Errorf("book row = (%q, %d), want (%q, %d)", title, year, "Good Omens", 1990)
		}

		rows, err := lib.database.Query("SELECT name FROM book_authors WHERE book_hardcover_id = ? ORDER BY position", 12345)
		if err != nil {
			t.Fatalf("reading author rows: %v", err)
		}
		defer rows.Close()
		var authors []string
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				t.Fatalf("scanning author: %v", err)
			}
			authors = append(authors, name)
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("iterating authors: %v", err)
		}
		if len(authors) != 2 || authors[0] != "Terry Pratchett" || authors[1] != "Neil Gaiman" {
			t.Errorf("authors = %v, want [Terry Pratchett Neil Gaiman]", authors)
		}
	})

	t.Run("adding the same book twice", func(t *testing.T) {
		lib := openTestLibrary(t)
		book := Book{HardcoverID: 427578, Title: "Project Hail Mary", Authors: []string{"Andy Weir"}, Year: 2021, Slug: "project-hail-mary", Monitored: true}
		if err := lib.AddBook(book); err != nil {
			t.Fatalf("first AddBook() error = %v", err)
		}

		err := lib.AddBook(book)

		if !errors.Is(err, ErrBookAlreadyExists) {
			t.Errorf("second AddBook() error = %v, want ErrBookAlreadyExists", err)
		}
	})

	t.Run("a failed author insert saves nothing", func(t *testing.T) {
		lib := openTestLibrary(t)
		if _, err := lib.database.Exec("CREATE TRIGGER reject_author BEFORE INSERT ON book_authors BEGIN SELECT RAISE(ABORT, 'no authors allowed'); END"); err != nil {
			t.Fatalf("creating trigger: %v", err)
		}

		err := lib.AddBook(Book{HardcoverID: 1, Title: "Broken", Authors: []string{"Somebody"}, Slug: "broken"})
		if err == nil {
			t.Fatal("AddBook() error = nil, want an error")
		}

		var count int
		if err := lib.database.QueryRow("SELECT COUNT(*) FROM books").Scan(&count); err != nil {
			t.Fatalf("counting books: %v", err)
		}
		if count != 0 {
			t.Errorf("books rows = %d, want 0 (the transaction should have rolled back)", count)
		}
	})
}

func TestGetBook(t *testing.T) {
	t.Run("returns the book with its authors", func(t *testing.T) {
		lib := openTestLibrary(t)
		addedOn := time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC)
		want := Book{
			HardcoverID: 12345,
			Title:       "Good Omens",
			Subtitle:    "The Nice and Accurate Prophecies of Agnes Nutter, Witch",
			Authors:     []string{"Terry Pratchett", "Neil Gaiman"},
			Year:        1990,
			Slug:        "good-omens",
			AddedOn:     addedOn,
			Monitored:   true,
		}
		if err := lib.AddBook(want); err != nil {
			t.Fatalf("AddBook() error = %v", err)
		}

		got, err := lib.GetBook(12345)
		if err != nil {
			t.Fatalf("GetBook() error = %v", err)
		}
		if !got.AddedOn.Equal(want.AddedOn) {
			t.Errorf("AddedOn = %v, want %v", got.AddedOn, want.AddedOn)
		}
		got.AddedOn = want.AddedOn
		if !reflect.DeepEqual(got, want) {
			t.Errorf("GetBook() = %+v, want %+v", got, want)
		}
	})

	t.Run("unknown book", func(t *testing.T) {
		lib := openTestLibrary(t)

		_, err := lib.GetBook(999)

		if !errors.Is(err, ErrBookNotFound) {
			t.Errorf("GetBook() error = %v, want ErrBookNotFound", err)
		}
	})
}

func TestListBooks(t *testing.T) {
	t.Run("lists books by title, each with its own authors", func(t *testing.T) {
		lib := openTestLibrary(t)
		books := []Book{
			{HardcoverID: 427578, Title: "Project Hail Mary", Authors: []string{"Andy Weir"}, Year: 2021, Slug: "project-hail-mary"},
			{HardcoverID: 12345, Title: "Good Omens", Authors: []string{"Terry Pratchett", "Neil Gaiman"}, Year: 1990, Slug: "good-omens"},
			{HardcoverID: 1, Title: "Anonymous Pamphlet", Slug: "anonymous-pamphlet"},
		}
		for _, book := range books {
			if err := lib.AddBook(book); err != nil {
				t.Fatalf("AddBook(%q) error = %v", book.Title, err)
			}
		}

		got, err := lib.ListBooks()
		if err != nil {
			t.Fatalf("ListBooks() error = %v", err)
		}

		if len(got) != 3 {
			t.Fatalf("ListBooks() returned %d books, want 3", len(got))
		}
		wantTitles := []string{"Anonymous Pamphlet", "Good Omens", "Project Hail Mary"}
		for i, title := range wantTitles {
			if got[i].Title != title {
				t.Errorf("book %d title = %q, want %q", i, got[i].Title, title)
			}
		}
		if len(got[0].Authors) != 0 {
			t.Errorf("Anonymous Pamphlet authors = %v, want none", got[0].Authors)
		}
		if !reflect.DeepEqual(got[1].Authors, []string{"Terry Pratchett", "Neil Gaiman"}) {
			t.Errorf("Good Omens authors = %v, want [Terry Pratchett Neil Gaiman]", got[1].Authors)
		}
		if !reflect.DeepEqual(got[2].Authors, []string{"Andy Weir"}) {
			t.Errorf("Project Hail Mary authors = %v, want [Andy Weir]", got[2].Authors)
		}
	})

	t.Run("empty library", func(t *testing.T) {
		lib := openTestLibrary(t)

		got, err := lib.ListBooks()

		if err != nil {
			t.Fatalf("ListBooks() error = %v", err)
		}
		if len(got) != 0 {
			t.Errorf("ListBooks() = %v, want none", got)
		}
	})
}

func TestBookFiles(t *testing.T) {
	t.Run("returns files by book ID", func(t *testing.T) {
		lib := openLibraryWithBooks(t, 427578, 12345)
		importedAt := time.Date(2026, 12, 23, 15, 23, 17, 0, time.UTC)
		want := BookFile{BookHardcoverID: 427578, Path: "/books/Andy Weir/Project Hail Mary (2021)/Project Hail Mary (2021).epub", Format: "epub", SizeBytes: 9000000, ImportedAt: importedAt}
		if err := lib.SaveBookFile(want); err != nil {
			t.Fatalf("SaveBookFile() error = %v", err)
		}

		files, err := lib.BookFiles()
		if err != nil {
			t.Fatalf("BookFiles() error = %v", err)
		}

		if len(files) != 1 {
			t.Fatalf("BookFiles() returned %d files, want 1", len(files))
		}
		got, ok := files[427578]
		if !ok {
			t.Fatal("no file for book 427578")
		}
		if got.Path != want.Path || got.Format != "epub" || got.SizeBytes != 9000000 || !got.ImportedAt.Equal(importedAt) {
			t.Errorf("files[427578] = %+v, want %+v", got, want)
		}
		if _, ok := files[12345]; ok {
			t.Error("files has an entry for book 12345, which has no file")
		}
	})

	t.Run("no files", func(t *testing.T) {
		files, err := openLibraryWithBooks(t, 427578).BookFiles()

		if err != nil {
			t.Fatalf("BookFiles() error = %v", err)
		}
		if len(files) != 0 {
			t.Errorf("BookFiles() = %v, want empty", files)
		}
	})
}

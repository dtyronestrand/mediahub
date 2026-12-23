package library

import (
	"errors"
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

package library

import (
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

const createBooksTable = `
CREATE TABLE IF NOT EXISTS books (
hardcover_id INTEGER PRIMARY KEY,
title TEXT NOT NULL,
subtitle TEXT NOT NULL,
year INTEGER NOT NULL,
slug TEXT NOT NULL,
added_at DATETIME NOT NULL,
monitored BOOLEAN NOT NULL
)`

const createBookAuthorsTable = `
CREATE TABLE IF NOT EXISTS book_authors (
book_hardcover_id INTEGER NOT NULL REFERENCES books(hardcover_id) ON DELETE CASCADE,
position INTEGER NOT NULL,
name TEXT NOT NULL,
PRIMARY KEY (book_hardcover_id, position)
)`

type Book struct {
	HardcoverID int
	Title       string
	Subtitle    string
	Authors     []string
	Year        int
	Slug        string
	AddedOn     time.Time
	Monitored   bool
}

func (l *Library) AddBook(book Book) error {
	if book.AddedOn.IsZero() {
		book.AddedOn = time.Now()
	}
	transaction, err := l.database.Begin()
	if err != nil {
		return fmt.Errorf("starting transaction: %w", err)
	}
	defer transaction.Rollback()

	_, err = transaction.Exec(
		"INSERT INTO books (hardcover_id, title, subtitle, year, slug, added_at, monitored) VALUES (?, ?, ?, ?, ?, ?, ?)",
		book.HardcoverID, book.Title, book.Subtitle, book.Year, book.Slug, book.AddedOn, book.Monitored,
	)
	if err != nil {
		var sqliteErr *sqlite.Error
		if errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY {
			return fmt.Errorf("adding book with Hardcover ID %d: %w", book.HardcoverID, ErrBookAlreadyExists)
		}
		return fmt.Errorf("adding book: %w", err)
	}
	for position, name := range book.Authors {
		_, err = transaction.Exec(
			"INSERT INTO book_authors (book_hardcover_id, position, name) VALUES (?, ?, ?)",
			book.HardcoverID, position, name,
		)
		if err != nil {
			return fmt.Errorf("adding author %q of book %d: %w", name, book.HardcoverID, err)
		}

	}
	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("committing book %d: %w", book.HardcoverID, err)
	}
	return nil
}

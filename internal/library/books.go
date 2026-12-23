package library

import (
	"database/sql"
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

func (l *Library) GetBook(hardcoverID int) (Book, error) {
	var book Book
	err := l.database.QueryRow(
		"SELECT hardcover_id, title, subtitle, year, slug, added_at, monitored FROM books WHERE hardcover_id = ?",
		hardcoverID,
	).Scan(&book.HardcoverID, &book.Title, &book.Subtitle, &book.Year, &book.Slug, &book.AddedOn, &book.Monitored)
	if errors.Is(err, sql.ErrNoRows) {
		return Book{}, fmt.Errorf("book %d: %w", hardcoverID, ErrBookNotFound)
	}
	if err != nil {
		return Book{}, fmt.Errorf("getting book %d: %w", hardcoverID, err)
	}

	book.Authors, err = l.bookAuthors(hardcoverID)
	if err != nil {
		return Book{}, err
	}
	return book, nil
}
func (l *Library) ListBooks() ([]Book, error) {
	rows, err := l.database.Query("SELECT hardcover_id, title, subtitle, year, slug, added_at, monitored FROM books ORDER BY title")
	if err != nil {
		return nil, fmt.Errorf("querying books: %w", err)
	}
	defer rows.Close()

	var books []Book
	for rows.Next() {
		var book Book
		if err := rows.Scan(&book.HardcoverID, &book.Title, &book.Subtitle, &book.Year, &book.Slug, &book.AddedOn, &book.Monitored); err != nil {
			return nil, fmt.Errorf("scanning book: %w", err)
		}
		books = append(books, book)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating books: %w", err)
	}
	authors, err := l.allBookAuthors()
	if err != nil {
		return nil, err
	}
	for i := range books {
		books[i].Authors = authors[books[i].HardcoverID]
	}
	return books, nil
}
func (l *Library) allBookAuthors() (map[int][]string, error) {
	rows, err := l.database.Query("SELECT book_hardcover_id, name FROM book_authors ORDER BY book_hardcover_id, position")
	if err != nil {
		return nil, fmt.Errorf("querying book authors: %w", err)
	}
	defer rows.Close()

	authors := make(map[int][]string)
	for rows.Next() {
		var bookID int
		var name string
		if err := rows.Scan(&bookID, &name); err != nil {
			return nil, fmt.Errorf("scanning book author: %w", err)
		}
		authors[bookID] = append(authors[bookID], name)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating book authors: %w", err)
	}
	return authors, nil
}

func (l *Library) bookAuthors(hardcoverID int) ([]string, error) {
	rows, err := l.database.Query("SELECT name FROM book_authors WHERE book_hardcover_id = ? ORDER BY position", hardcoverID)
	if err != nil {
		return nil, fmt.Errorf("querying authors of book %d: %w", hardcoverID, err)
	}
	defer rows.Close()

	var authors []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("scanning author of book %d: %w", hardcoverID, err)
		}
		authors = append(authors, name)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating authors of book %d: %w", hardcoverID, err)
	}
	return authors, nil
}

func (b Book) SearchQuery() string {
	if len(b.Authors) == 0 {
		return b.Title
	}
	return b.Authors[0] + " " + b.Title
}

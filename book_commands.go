package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/dtyronestrand/mediahub/internal/hardcover"
)

type bookSearcher interface {
	SearchBooks(searchTerm string) ([]hardcover.Book, error)
}

func cmdSearchBook(out io.Writer, searcher bookSearcher, query string) error {
	books, err := searcher.SearchBooks(query)
	if err != nil {
		return fmt.Errorf("searching for books: %w", err)
	}
	if len(books) == 0 {
		fmt.Fprintf(out, "No books found for %q.\n", query)
		return nil
	}
	for _, book := range books {
		fmt.Fprintln(out, formatBookLine(book))
	}
	return nil
}

func formatBookLine(book hardcover.Book) string {
	var line strings.Builder
	fmt.Fprintf(&line, "- %d %s", book.ID, book.Title)
	if book.ReleaseYear != 0 {
		fmt.Fprintf(&line, " (%d)", book.ReleaseYear)
	}
	if len(book.AuthorNames) > 0 {
		fmt.Fprintf(&line, " by %s", strings.Join(book.AuthorNames, ", "))
	}
	if !book.HasEbook {
		line.WriteString(" [no ebook]")
	}
	return line.String()
}

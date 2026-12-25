package main

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/dtyronestrand/mediahub/internal/decision"
	"github.com/dtyronestrand/mediahub/internal/grab"
	"github.com/dtyronestrand/mediahub/internal/hardcover"
	"github.com/dtyronestrand/mediahub/internal/indexer"
	"github.com/dtyronestrand/mediahub/internal/library"
)

type bookSearcher interface {
	SearchBooks(searchTerm string) ([]hardcover.Book, error)
}

type ebookSearcher interface {
	SearchBooks(query string) ([]indexer.SearchResult, error)
}

type bookFetcher interface {
	GetBook(bookID int) (hardcover.Book, error)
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

func cmdAddBook(out io.Writer, lib *library.Library, fetcher bookFetcher, hardcoverID int) error {
	hardcoverBook, err := fetcher.GetBook(hardcoverID)
	if err != nil {
		if errors.Is(err, hardcover.ErrBookNotFound) {
			return fmt.Errorf("no book with Hardcover ID %d", hardcoverID)
		}
		return fmt.Errorf("getting book from Hardcover: %w", err)
	}
	book := library.BookFromHardcover(hardcoverBook)
	if err := lib.AddBook(book); err != nil {
		if errors.Is(err, library.ErrBookAlreadyExists) {
			return fmt.Errorf("%s is already in your library", book.Title)
		}
		return fmt.Errorf("adding book to library: %w", err)
	}
	fmt.Fprintf(out, "Added book: %s [Hardcover ID: %d]\n", describeBook(book), book.HardcoverID)
	if !hardcoverBook.HasEbook {
		fmt.Fprintln(out, "Note: Hardcover lists no ebook edition for this book.")
	}
	return nil
}

func cmdListBooks(out io.Writer, lib *library.Library) error {
	books, err := lib.ListBooks()
	if err != nil {
		return fmt.Errorf("listing books: %w", err)
	}
	if len(books) == 0 {
		fmt.Fprintln(out, "No books in the library.")
		return nil
	}

	for _, book := range books {
		fmt.Fprintf(out, "%s [Hardcover ID: %d]\n", describeBook(book), book.HardcoverID)
	}
	return nil
}

func describeBook(book library.Book) string {
	var text strings.Builder
	text.WriteString(book.Title)
	if book.Year != 0 {
		fmt.Fprintf(&text, " (%d)", book.Year)
	}
	if len(book.Authors) > 0 {
		fmt.Fprintf(&text, " by %s", strings.Join(book.Authors, ", "))
	}
	return text.String()
}

func cmdBookReleases(out io.Writer, lib *library.Library, searcher ebookSearcher, hardcoverID int) error {
	book, err := lib.GetBook(hardcoverID)
	if err != nil {
		if errors.Is(err, library.ErrBookNotFound) {
			return fmt.Errorf("book %d not in library", hardcoverID)
		}
		return fmt.Errorf("getting book from library: %w", err)
	}

	query := book.SearchQuery()
	results, err := searcher.SearchBooks(query)
	if err != nil {
		return fmt.Errorf("searching for releases: %w", err)
	}
	if len(results) == 0 {
		fmt.Fprintf(out, "No releases found for %q.\n", query)
		return nil
	}
	failedGUIDs, err := lib.FailedBookGUIDs(hardcoverID)
	if err != nil {
		return fmt.Errorf("checking for failed downloads: %w", err)
	}
	candidates := decision.NewCandidates(results)
	rules := decision.BookRules(book, decision.DefaultBookLimits())
	rules = append(rules, decision.NotPreviouslyFailed(failedGUIDs))
	decisions := decision.Evaluate(candidates, rules)
	printReleaseDecisions(out, query, decisions, formatBookCandidate)
	return nil
}
func formatBookCandidate(candidate decision.Candidate) string {
	return fmt.Sprintf("%s | %s | %d seeders",
		candidate.Result.Title,
		humanSize(candidate.Result.SizeBytes),
		candidate.Result.Seeders,
	)
}

func cmdGrabBook(out io.Writer, lib *library.Library, searcher ebookSearcher, downloader torrentAdder, hardcoverID int) error {
	result, err := grab.Book(lib, searcher, downloader, hardcoverID)
	var already *grab.AlreadyDownloadingError
	var noRelease *grab.NoAcceptableReleaseError
	switch {
	case errors.Is(err, library.ErrBookNotFound):
		return fmt.Errorf("book %d not in library", hardcoverID)
	case errors.As(err, &already):
		fmt.Fprintf(out, "%s is already downloading: %s\n", already.Query, already.ReleaseTitle)
		return nil
	case errors.As(err, &noRelease):
		fmt.Fprintf(out, "No acceptable release found for %s\n", noRelease.Query)
		return nil
	case err != nil:
		return err
	}
	fmt.Fprintf(out, "Sent to %s: %s\n", grab.ClientName(result.Candidate.Result), formatBookCandidate(result.Candidate))
	return nil
}

package grab

import (
	"fmt"

	"github.com/dtyronestrand/mediahub/internal/decision"
	"github.com/dtyronestrand/mediahub/internal/indexer"
	"github.com/dtyronestrand/mediahub/internal/library"
)

func BookTag(hardcoverID int) string {
	return fmt.Sprintf("book-%d", hardcoverID)
}

type BookSearcher interface {
	SearchBooks(query string) ([]indexer.SearchResult, error)
}

type BookResult struct {
	Download  library.BookDownload
	Candidate decision.Candidate
}

func Book(lib *library.Library, searcher BookSearcher, adder Adder, hardcoverID int) (BookResult, error) {
	book, err := lib.GetBook(hardcoverID)
	if err != nil {
		return BookResult{}, fmt.Errorf("getting book from library: %w", err)
	}
	query := book.SearchQuery()

	active, found, err := lib.ActiveBookDownload(hardcoverID)
	if err != nil {
		return BookResult{}, fmt.Errorf("checking for active downloads: %w", err)
	}
	if found {
		return BookResult{}, &AlreadyDownloadingError{Query: book.Title, ReleaseTitle: active.ReleaseTitle}
	}
	results, err := searcher.SearchBooks(query)
	if err != nil {
		return BookResult{}, fmt.Errorf("searching for releases: %w", err)
	}
	failedGUIDs, err := lib.FailedBookGUIDs(hardcoverID)
	if err != nil {
		return BookResult{}, fmt.Errorf("checking for failed downloads: %w", err)
	}
	candidates := decision.NewCandidates(results)
	rules := decision.BookRules(book, decision.DefaultBookLimits())
	rules = append(rules, decision.NotPreviouslyFailed(failedGUIDs))
	best, ok := decision.Best(decision.Evaluate(candidates, rules))
	if !ok {
		return BookResult{}, &NoAcceptableReleaseError{Query: query}
	}
	release := best.Candidate.Result
	if err := Send(adder, release, BookTag(hardcoverID)); err != nil {
		return BookResult{}, err
	}
	saved, err := lib.AddBookDownload(library.BookDownload{
		BookHardcoverID: hardcoverID,
		ReleaseTitle:    release.Title,
		GUID:            release.GUID,
		SizeBytes:       release.SizeBytes,
	})
	if err != nil {
		return BookResult{}, fmt.Errorf("recording book download: %w", err)
	}
	return BookResult{Download: saved, Candidate: best.Candidate}, nil
}

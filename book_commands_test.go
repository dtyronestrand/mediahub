package main

import (
	"errors"
	"strings"
	"testing"

	"github.com/dtyronestrand/mediahub/internal/hardcover"
)

type fakeBookSearcher struct {
	books     []hardcover.Book
	err       error
	lastQuery string
}

func (f *fakeBookSearcher) SearchBooks(searchTerm string) ([]hardcover.Book, error) {
	f.lastQuery = searchTerm
	return f.books, f.err
}

func TestFormatBookLine(t *testing.T) {
	tests := []struct {
		name string
		book hardcover.Book
		want string
	}{
		{
			name: "everything known",
			book: hardcover.Book{ID: 427578, Title: "Project Hail Mary", ReleaseYear: 2021, AuthorNames: []string{"Andy Weir"}, HasEbook: true},
			want: "- 427578 Project Hail Mary (2021) by Andy Weir",
		},
		{
			name: "several authors",
			book: hardcover.Book{ID: 1, Title: "Good Omens", ReleaseYear: 1990, AuthorNames: []string{"Neil Gaiman", "Terry Pratchett"}, HasEbook: true},
			want: "- 1 Good Omens (1990) by Neil Gaiman, Terry Pratchett",
		},
		{
			name: "no year, no authors, no ebook",
			book: hardcover.Book{ID: 2, Title: "Untitled Draft"},
			want: "- 2 Untitled Draft [no ebook]",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := formatBookLine(test.book)
			if got != test.want {
				t.Errorf("formatBookLine() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestCmdSearchBook(t *testing.T) {
	t.Run("prints one line per book", func(t *testing.T) {
		searcher := &fakeBookSearcher{
			books: []hardcover.Book{
				{ID: 427578, Title: "Project Hail Mary", ReleaseYear: 2021, AuthorNames: []string{"Andy Weir"}, HasEbook: true},
				{ID: 510288, Title: "Summary of Project Hail Mary", ReleaseYear: 2021, AuthorNames: []string{"Alexander Cooper"}},
			},
		}

		var out strings.Builder
		if err := cmdSearchBook(&out, searcher, "project hail mary"); err != nil {
			t.Fatalf("cmdSearchBook() error = %v", err)
		}
		if searcher.lastQuery != "project hail mary" {
			t.Errorf("query = %q, want %q", searcher.lastQuery, "project hail mary")
		}
		want := "- 427578 Project Hail Mary (2021) by Andy Weir\n" +
			"- 510288 Summary of Project Hail Mary (2021) by Alexander Cooper [no ebook]\n"
		if out.String() != want {
			t.Errorf("output =\n%s\nwant\n%s", out.String(), want)
		}
	})

	t.Run("no results", func(t *testing.T) {
		var out strings.Builder
		if err := cmdSearchBook(&out, &fakeBookSearcher{}, "nonexistent"); err != nil {
			t.Fatalf("cmdSearchBook() error = %v", err)
		}
		want := "No books found for \"nonexistent\".\n"
		if out.String() != want {
			t.Errorf("output = %q, want %q", out.String(), want)
		}
	})

	t.Run("search fails", func(t *testing.T) {
		searchErr := errors.New("API down")

		var out strings.Builder
		err := cmdSearchBook(&out, &fakeBookSearcher{err: searchErr}, "anything")
		if !errors.Is(err, searchErr) {
			t.Errorf("cmdSearchBook() error = %v, want %v", err, searchErr)
		}
		if out.String() != "" {
			t.Errorf("output = %q, want empty", out.String())
		}
	})
}

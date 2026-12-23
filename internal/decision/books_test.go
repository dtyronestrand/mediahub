package decision

import (
	"testing"

	"github.com/dtyronestrand/mediahub/internal/indexer"
	"github.com/dtyronestrand/mediahub/internal/library"
)

func bookCandidate(name string) Candidate {
	return Candidate{Result: indexer.SearchResult{Title: name}}
}

func TestNameContainsTitle(t *testing.T) {
	tests := []struct {
		name        string
		title       string
		releaseName string
		wantReject  bool
	}{
		{"exact words", "Project Hail Mary", "Project Hail Mary by Andy Weir EPUB", false},
		{"different punctuation and case", "Project Hail Mary", "andy.weir-project.hail.mary.2021.epub", false},
		{"apostrophe dropped in release", "Ender's Game", "Orson Scott Card - Enders Game (EPUB)", false},
		{"curly apostrophe dropped in release", "Ender’s Game", "Orson Scott Card - Enders Game (EPUB)", false},
		{"ampersand written as and", "Pride & Prejudice", "Jane Austen - Pride and Prejudice [epub]", false},
		{"different book", "Project Hail Mary", "The Martian by Andy Weir EPUB", true},
		{"short title only matches whole words", "It", "Little Women EPUB", true},
		{"short title as a whole word", "It", "Stephen King - It (1986) EPUB", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			reason := NameContainsTitle(test.title)(bookCandidate(test.releaseName))
			if (reason != "") != test.wantReject {
				t.Errorf("NameContainsTitle(%q) on %q = %q, want rejected = %v", test.title, test.releaseName, reason, test.wantReject)
			}
		})
	}
}

func TestNameContainsAuthor(t *testing.T) {
	tests := []struct {
		name        string
		authors     []string
		releaseName string
		wantReject  bool
	}{
		{"surname present", []string{"Andy Weir"}, "Project Hail Mary by Andy Weir EPUB", false},
		{"initials written differently", []string{"J.R.R. Tolkien"}, "JRR Tolkien - The Hobbit EPUB", false},
		{"second author is enough", []string{"Terry Pratchett", "Neil Gaiman"}, "Neil Gaiman - Good Omens EPUB", false},
		{"no author in name", []string{"Andy Weir"}, "Project Hail Mary EPUB", true},
		{"book with no authors", nil, "Anonymous Pamphlet EPUB", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			reason := NameContainsAuthor(test.authors)(bookCandidate(test.releaseName))
			if (reason != "") != test.wantReject {
				t.Errorf("NameContainsAuthor(%v) on %q = %q, want rejected = %v", test.authors, test.releaseName, reason, test.wantReject)
			}
		})
	}
}

func TestHasEbookFormat(t *testing.T) {
	tests := []struct {
		releaseName string
		wantReject  bool
	}{
		{"Project Hail Mary by Andy Weir EPUB", false},
		{"Project Hail Mary by Andy Weir AZW3", false},
		{"Andy.Weir-Project.Hail.Mary.mobi", false},
		{"Project Hail Mary by Andy Weir PDF", true},
		{"Project Hail Mary by Andy Weir", true},
		{"Project Hail Mary by Andy Weir EPUBS-Group", true},
	}
	for _, test := range tests {
		t.Run(test.releaseName, func(t *testing.T) {
			reason := HasEbookFormat(EbookFormats)(bookCandidate(test.releaseName))
			if (reason != "") != test.wantReject {
				t.Errorf("HasEbookFormat() on %q = %q, want rejected = %v", test.releaseName, reason, test.wantReject)
			}
		})
	}
}

func TestBookRules(t *testing.T) {
	book := library.Book{Title: "Project Hail Mary", Authors: []string{"Andy Weir"}}
	rules := BookRules(book, DefaultBookLimits())
	candidates := []Candidate{
		{Result: indexer.SearchResult{Title: "Project Hail Mary by Andy Weir EPUB", SizeBytes: 9 * 1024 * 1024, Seeders: 120}},
		{Result: indexer.SearchResult{Title: "Project Hail Mary by Andy Weir AZW3", SizeBytes: 4 * 1024 * 1024, Seeders: 128}},
		{Result: indexer.SearchResult{Title: "Project Hail Mary by Andy Weir PDF", SizeBytes: 12 * 1024 * 1024, Seeders: 300}},
		{Result: indexer.SearchResult{Title: "The Martian by Andy Weir EPUB", SizeBytes: 3 * 1024 * 1024, Seeders: 90}},
		{Result: indexer.SearchResult{Title: "Project Hail Mary by Andy Weir EPUB", SizeBytes: 9 * 1024 * 1024, Seeders: 0}},
	}

	decisions := Evaluate(candidates, rules)

	wantAccepted := []bool{true, true, false, false, false}
	for i, d := range decisions {
		if d.Accepted() != wantAccepted[i] {
			t.Errorf("%q (%d seeders) accepted = %v, want %v (rejections: %v)", d.Candidate.Result.Title, d.Candidate.Result.Seeders, d.Accepted(), wantAccepted[i], d.Rejections)
		}
	}

	best, ok := Best(decisions)
	if !ok {
		t.Fatal("Best() found nothing, want the AZW3 release")
	}
	if best.Candidate.Result.Title != "Project Hail Mary by Andy Weir AZW3" {
		t.Errorf("Best() = %q, want the AZW3 release (most seeders)", best.Candidate.Result.Title)
	}
}

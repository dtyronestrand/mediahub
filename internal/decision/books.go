package decision

import (
	"fmt"
	"strings"
	"unicode"
)

func NameContainsTitle(title string) Rule {
	return func(candidate Candidate) string {
		if !containsWords(candidate.Result.Title, title) {
			return fmt.Sprintf("title %q not in release name", title)
		}
		return ""
	}
}

func NameContainsAuthor(authors []string) Rule {
	return func(candidate Candidate) string {
		if len(authors) == 0 {
			return ""
		}
		for _, author := range authors {
			if containsWords(candidate.Result.Title, surname(author)) {
				return ""
			}
		}
		return fmt.Sprintf("no author in release name (looked for %s)", strings.Join(authors, ", "))
	}
}

var EbookFormats = []string{"epub", "azw3", "mobi"}

func HasEbookFormat(formats []string) Rule {
	return func(candidate Candidate) string {
		for _, format := range formats {
			if containsWords(candidate.Result.Title, format) {
				return ""
			}
		}
		return fmt.Sprintf("no ebook format in release name (looked for %s)", strings.Join(formats, ", "))
	}
}

var wordCleaner = strings.NewReplacer("&", " and ", "'", "", "’", "")

func words(text string) string {
	text = strings.ToLower(wordCleaner.Replace(text))
	fields := strings.FieldsFunc(text, func(character rune) bool {
		return !unicode.IsLetter(character) && !unicode.IsDigit(character)
	})
	return " " + strings.Join(fields, " ") + " "
}

func containsWords(name, phrase string) bool {
	return strings.Contains(words(name), words(phrase))
}

func surname(author string) string {
	fields := strings.Fields(words(author))
	if len(fields) == 0 {
		return author
	}
	return fields[len(fields)-1]
}

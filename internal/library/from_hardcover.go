package library

import (
	"time"

	"github.com/dtyronestrand/mediahub/internal/hardcover"
)

func BookFromHardcover(hardcoverBook hardcover.Book) Book {
	return Book{
		HardcoverID: hardcoverBook.ID,
		Title:       hardcoverBook.Title,
		Subtitle:    hardcoverBook.Subtitle,
		Authors:     hardcoverBook.AuthorNames,
		Year:        hardcoverBook.ReleaseYear,
		Slug:        hardcoverBook.Slug,
		AddedOn:     time.Now(),
		Monitored:   true,
	}
}

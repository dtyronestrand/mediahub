package naming

import (
	"fmt"
	"strings"
)

var unsafeCharacters = strings.NewReplacer(
	": ", " - ",
	":", "-",
	"/", "+",
	"\\", "+",
	"*", "",
	"?", "",
	"\"", "",
	"<", "",
	">", "",
	"|", "",
)

func CleanName(name string) string {
	cleaned := unsafeCharacters.Replace(name)
	cleaned = strings.TrimRight(cleaned, ". ")
	return strings.TrimSpace(cleaned)
}

func MovieFolder(title string, year int) string {
	return CleanName(fmt.Sprintf("%s (%d)", title, year))
}

func MovieFile(title string, year int, qualitName string, extension string) string {
	baseName := CleanName(fmt.Sprintf("%s (%d) %s", title, year, qualitName))
	return baseName + strings.ToLower(extension)
}

func ShowFolder(title string, year int) string {
	return CleanName(fmt.Sprintf("%s (%d)", title, year))
}

func SeasonFolder(season int) string {
	if season == 0 {
		return "Specials"
	}
	return fmt.Sprintf("Season %02d", season)
}

func EpisodeFile(showTitle string, season int, episode int, qualityName string, extension string) string {
	baseName := CleanName(fmt.Sprintf("%s - S%02dE%02d - %s", showTitle, season, episode, qualityName))
	return baseName + strings.ToLower(extension)
}

const UnknownAuthor = "Unknown Author"

func AuthorFolder(authors []string) string {
	if len(authors) == 0 {
		return UnknownAuthor
	}
	name := CleanName(authors[0])
	if name == "" {
		return UnknownAuthor
	}
	return name
}

func BookFolder(title string, year int) string {
	if year == 0 {
		return CleanName(title)
	}
	return CleanName(fmt.Sprintf("%s (%d)", title, year))
}

func BookFile(title string, year int, extension string) string {
	return BookFolder(title, year) + strings.ToLower(extension)
}

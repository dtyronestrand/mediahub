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

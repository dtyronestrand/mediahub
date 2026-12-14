package naming

import "strings"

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

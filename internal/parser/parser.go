package parser

import (
	"regexp"
	"strings"
)

type Release struct {
	Title      string
	Year       int
	Resolution string
	Source     string
	Codec      string
	Group      string
}

var resRegex = regexp.MustCompile(`(?i)(?:^|[._\s])(\d+p)(?:$|[._\s-])`)

func ParseRelease(name string) Release {
	var rel Release
	if match := resRegex.FindStringSubmatch(name); len(match) > 1 {
		rel.Resolution = strings.ToLower(match[1])
	}
	return rel
}

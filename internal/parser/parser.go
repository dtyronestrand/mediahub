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

var resRegex = regexp.MustCompile(`(?i)(?:^|[\[._\s])(\d+p|4k|uhd)(?:$|[._\s\]-])`)

func ParseRelease(name string) Release {
	var rel Release
	if match := resRegex.FindStringSubmatch(name); len(match) > 1 {
		res := strings.ToLower(match[1])
		switch res {
		case "4k", "uhd":
			res = "2160p"
		}
		rel.Resolution = res
	}
	return rel
}

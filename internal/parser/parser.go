package parser

import (
	"regexp"
	"strconv"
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
var yearRegex = regexp.MustCompile(`.*[._\s(\[]((?:19|20)\d{2})(?:$|[._\s)\]-])`)

func ParseRelease(name string) Release {
	var rel Release
	if matchRes := resRegex.FindStringSubmatch(name); len(matchRes) > 1 {
		res := strings.ToLower(matchRes[1])
		switch res {
		case "4k", "uhd":
			res = "2160p"
		}
		rel.Resolution = res
	}
	if matchYear := yearRegex.FindStringSubmatch(name); len(matchYear) > 1 {
		if year, err := strconv.Atoi(matchYear[1]); err == nil {
			rel.Year = year
		}
	}
	return rel
}

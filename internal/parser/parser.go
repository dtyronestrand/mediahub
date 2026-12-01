package parser

import (
	"regexp"
	"slices"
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

var codecAliases = map[string]string{
	"h264":  "H.264",
	"h.264": "H.264",
	"x264":  "H.264",
	"avc":   "H.264",
	"h265":  "H.265",
	"h.265": "H.265",
	"x265":  "H.265",
	"hevc":  "H.265",
	"av1":   "AV1",
}
var sourceAliases = map[string]string{
	"bluray":  "BluRay",
	"blu-ray": "BluRay",
	"bdrip":   "BluRay",
	"brrip":   "BluRay",
	"webrip":  "WEBRip",
	"web-dl":  "WEB-DL",
	"webdl":   "WEB-DL",
	"web.dl":  "WEB-DL",
	"web":     "WEB-DL",
	"web-rip": "WEBRip",
	"dvdrip":  "DVD",
	"dvd":     "DVD",
	"hdtv":    "HDTV",
}

const before = `(?:^|[._\s(\[])`
const after = `(?:$|[._\s)\]-])`

var resRegex = regexp.MustCompile(`(?i)` + before + `(\d+p|4k|uhd)` + after)
var yearRegex = regexp.MustCompile(`.*[._\s(\[]((?:19|20)\d{2})` + after)
var sourceRegex = aliasRegex(sourceAliases)
var codecRegex = aliasRegex(codecAliases)

func ParseRelease(name string) Release {
	var rel Release
	meta := name

	if loc := yearRegex.FindStringSubmatchIndex(name); len(loc) > 3 {
		yearStr := name[loc[2]:loc[3]]
		if year, err := strconv.Atoi(yearStr); err == nil {
			rel.Year = year
		}
		meta = name[loc[3]:]
	}

	if loc := resRegex.FindStringSubmatchIndex(meta); len(loc) > 3 {
		res := strings.ToLower(meta[loc[2]:loc[3]])
		switch res {
		case "4k", "uhd":
			res = "2160p"
		}
		rel.Resolution = res

		if rel.Year == 0 {
			meta = meta[loc[3]:]
		}
	}

	if matchSource := sourceRegex.FindStringSubmatch(meta); len(matchSource) > 1 {
		rel.Source = sourceAliases[strings.ToLower(matchSource[1])]
	}
	if matchCodec := codecRegex.FindStringSubmatch(meta); len(matchCodec) > 1 {
		rel.Codec = codecAliases[strings.ToLower(matchCodec[1])]
	}
	return rel
}

func aliasRegex(aliases map[string]string) *regexp.Regexp {
	var patterns []string
	for alias := range aliases {
		patterns = append(patterns, regexp.QuoteMeta(alias))
	}
	slices.SortFunc(patterns, func(a, b string) int {
		return len(b) - len(a)
	})
	return regexp.MustCompile(`(?i)` + before + `(` + strings.Join(patterns, "|") + `)` + after)
}

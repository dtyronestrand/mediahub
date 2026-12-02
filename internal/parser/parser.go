package parser

import (
	"path/filepath"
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

// .* is greedy, so it captures the last year like number in the name, skipping years in the title
// before is not used in the year regex to ensure titles that are only years stay in the title (i.e. 2012)
var yearRegex = regexp.MustCompile(`.*[._\s(\[]((?:19|20)\d{2})` + after)
var sourceRegex = aliasRegex(sourceAliases)
var codecRegex = aliasRegex(codecAliases)
var groupRegex = regexp.MustCompile(`-([A-Za-z0-9]+)$`)

func ParseRelease(name string) Release {
	var rel Release

	if ext := filepath.Ext(name); IsVideo(ext) {
		name = strings.TrimSuffix(name, ext)
	}
	titleEnd := len(name)
	meta := name
	if loc := yearRegex.FindStringSubmatchIndex(name); len(loc) > 3 {
		yearStr := name[loc[2]:loc[3]]
		if year, err := strconv.Atoi(yearStr); err == nil {
			rel.Year = year
		}
		meta = name[loc[3]:]
		titleEnd = loc[2]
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
			titleEnd = loc[2]
		}
	}

	sourceEnd := 0
	if loc := sourceRegex.FindStringSubmatchIndex(meta); len(loc) > 3 {
		rel.Source = sourceAliases[strings.ToLower(meta[loc[2]:loc[3]])]
		sourceEnd = loc[3]
	}

	if matchCodec := codecRegex.FindStringSubmatch(meta); len(matchCodec) > 1 {
		rel.Codec = codecAliases[strings.ToLower(matchCodec[1])]
	}

	if loc := groupRegex.FindStringSubmatchIndex(meta); len(loc) > 3 && loc[0] >= sourceEnd {
		rel.Group = meta[loc[2]:loc[3]]
	}

	rel.Title = formatTitle(name[:titleEnd])
	return rel
}

var videoExtensions = map[string]struct{}{
	"mp4": {},
	"mkv": {},
	"avi": {},
	"mov": {},
	"flv": {},
}

func IsVideo(ext string) bool {
	ext = strings.ToLower(strings.TrimPrefix(ext, "."))
	_, ok := videoExtensions[ext]
	return ok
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

func formatTitle(title string) string {
	title = strings.TrimRight(title, "._([-")
	replacer := strings.NewReplacer(".", " ", "_", " ")
	title = strings.Join(strings.Fields(replacer.Replace(title)), " ")
	return title
}

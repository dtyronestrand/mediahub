package parser

import (
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Known limitations: Source word in title with no resolution or year in name will get mixed up
// Groupnames with hyphens not parsed correctly
// REMUX, HDR, audio, and PROPER/REPACk aren't parsed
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
	"h 264": "H.264",
	"x264":  "H.264",
	"avc":   "H.264",
	"h265":  "H.265",
	"h.265": "H.265",
	"h 265": "H.265",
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

const before = `(?:^|[._\s()\[\]{}])`
const after = `(?:$|[._\s()\[\]{}-])`

var resRegex = regexp.MustCompile(`(?i)` + before + `(\d+p|4k|uhd)` + after)

// .* is greedy, so it captures the last year like number in the name, skipping years in the title
// before is not used in the year regex to ensure titles that are only years stay in the title (i.e. 2012)
var yearRegex = regexp.MustCompile(`.*[._\s()\[\]{}]((?:19|20)\d{2})` + after)
var sourceRegex = aliasRegex(sourceAliases)
var codecRegex = aliasRegex(codecAliases)
var groupRegex = regexp.MustCompile(`-([A-Za-z0-9]+)(?:\s*\[[^\]]*\])*$`)

func ParseRelease(name string) Release {
	var rel Release

	name = stripVideoExt(name)
	titleEnd := len(name)
	metaStart := 0

	if year, start, end, ok := findYear(name); ok {
		rel.Year = year
		titleEnd = start
		metaStart = end
	}

	if res, start, end, ok := findResolution(name); ok {
		rel.Resolution = res
		if start < titleEnd {
			titleEnd = start
			metaStart = end
		}
	}

	meta := name[metaStart:]
	source, sourceStart, sourceEnd := findSource(meta)
	if source != "" {
		rel.Source = source
		if absStart := metaStart + sourceStart; absStart > 0 && absStart < titleEnd {
			titleEnd = absStart
		}
	} else if src, start, _ := findSource(name[:titleEnd]); src != "" && start > 0 {
		rel.Source = src
		titleEnd = start
	}

	rel.Codec = findCodec(meta)
	rel.Group = findGroup(meta, sourceEnd)
	rel.Title = formatTitle(name[:titleEnd])

	return rel
}

func stripVideoExt(name string) string {
	if ext := filepath.Ext(name); IsVideo(ext) {
		return strings.TrimSuffix(name, ext)
	}
	return name
}

func findYear(name string) (year, start, end int, ok bool) {
	loc := yearRegex.FindStringSubmatchIndex(name)
	if len(loc) < 4 {
		return 0, 0, 0, false
	}
	year, err := strconv.Atoi(name[loc[2]:loc[3]])
	if err != nil {
		return 0, 0, 0, false
	}
	return year, loc[2], loc[3], true
}

func findResolution(name string) (res string, start, end int, ok bool) {
	loc := resRegex.FindStringSubmatchIndex(name)
	if len(loc) < 4 {
		return "", 0, 0, false
	}
	res = strings.ToLower(name[loc[2]:loc[3]])
	switch res {
	case "4k", "uhd":
		res = "2160p"
	}
	return res, loc[2], loc[3], true
}

func findSource(s string) (source string, start, end int) {
	loc := sourceRegex.FindStringSubmatchIndex(s)
	if len(loc) < 4 {
		return "", 0, 0
	}
	return sourceAliases[strings.ToLower(s[loc[2]:loc[3]])], loc[2], loc[3]
}

func findCodec(meta string) string {
	match := codecRegex.FindStringSubmatch(meta)
	if len(match) < 2 {
		return ""
	}
	return codecAliases[strings.ToLower(match[1])]
}

func findGroup(meta string, minStart int) string {
	loc := groupRegex.FindStringSubmatchIndex(meta)
	if len(loc) < 4 || loc[0] < minStart {
		return ""
	}
	return meta[loc[2]:loc[3]]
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
	title = strings.TrimRight(title, " ._-([{")
	replacer := strings.NewReplacer(".", " ", "_", " ")
	title = strings.Join(strings.Fields(replacer.Replace(title)), " ")
	return title
}

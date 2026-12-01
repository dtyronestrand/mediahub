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
}
var resRegex = regexp.MustCompile(`(?i)(?:^|[\[._\s])(\d+p|4k|uhd)(?:$|[._\s\]-])`)
var yearRegex = regexp.MustCompile(`.*[._\s(\[]((?:19|20)\d{2})(?:$|[._\s)\]-])`)
var sourceRegex = regexp.MustCompile(`(?i)(?:^|[._\s(\[])(blu-ray|bluray|bdrip|brrip|web-dl|web\.dl|webdl|web-rip|webrip|web|dvdrip|dvd)(?:$|[._\s)\]-])`)
var codecRegex = regexp.MustCompile(`(?i)(?:^|[._\s(\[])(h264|h\.264|x264|avc|h265|h\.265|x265|hevc|av1)(?:$|[._\s)\]-])`)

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
	if matchSource := sourceRegex.FindStringSubmatch(name); len(matchSource) > 1 {
		rel.Source = sourceAliases[strings.ToLower(matchSource[1])]
	}
	if matchCodec := codecRegex.FindStringSubmatch(name); len(matchCodec) > 1 {
		rel.Codec = codecAliases[strings.ToLower(matchCodec[1])]
	}
	return rel
}

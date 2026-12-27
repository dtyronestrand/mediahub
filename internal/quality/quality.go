package quality

import (
	"strconv"

	"github.com/dtyronestrand/mediahub/internal/parser"
)

type Quality int

type resolutionAndSource struct {
	resolution string
	source     string
}

var qualityByResolutionAndSource = map[resolutionAndSource]Quality{
	{resolution: "720p", source: "HDTV"}:   HDTV720p,
	{resolution: "720p", source: "WEBRip"}: WEBRip720p,
	{resolution: "720p", source: "WEB-DL"}: WEBDL720p,
	{resolution: "720p", source: "BluRay"}: Bluray720p,

	{resolution: "1080p", source: "HDTV"}:   HDTV1080p,
	{resolution: "1080p", source: "WEBRip"}: WEBRip1080p,
	{resolution: "1080p", source: "WEB-DL"}: WEBDL1080p,
	{resolution: "1080p", source: "BluRay"}: Bluray1080p,

	{resolution: "2160p", source: "HDTV"}:   HDTV2160p,
	{resolution: "2160p", source: "WEBRip"}: WEBRip2160p,
	{resolution: "2160p", source: "WEB-DL"}: WEBDL2160p,
	{resolution: "2160p", source: "BluRay"}: Bluray2160p,
}

const (
	Unknown Quality = iota
	DVD
	HDTV720p
	WEBRip720p
	WEBDL720p
	Bluray720p
	HDTV1080p
	WEBRip1080p
	WEBDL1080p
	Bluray1080p
	HDTV2160p
	WEBRip2160p
	WEBDL2160p
	Bluray2160p
)

var qualityStrings = map[Quality]string{
	Unknown:     "Unknown",
	DVD:         "DVD",
	HDTV720p:    "HDTV-720p",
	WEBRip720p:  "WEBRip-720p",
	WEBDL720p:   "WEBDL-720p",
	Bluray720p:  "Bluray-720p",
	HDTV1080p:   "HDTV-1080p",
	WEBRip1080p: "WEBRip-1080p",
	WEBDL1080p:  "WEBDL-1080p",
	Bluray1080p: "Bluray-1080p",
	HDTV2160p:   "HDTV-2160p",
	WEBRip2160p: "WEBRip-2160p",
	WEBDL2160p:  "WEBDL-2160p",
	Bluray2160p: "Bluray-2160p",
}

func (q Quality) String() string {
	if str, ok := qualityStrings[q]; ok {
		return str
	}
	return "Quality(" + strconv.Itoa(int(q)) + ")"
}

func FromRelease(release parser.Release) Quality {
	if release.Source == "DVD" {
		return DVD
	}
	key := resolutionAndSource{
		resolution: release.Resolution,
		source:     release.Source,
	}
	result, found := qualityByResolutionAndSource[key]
	if !found {
		return Unknown
	}
	return result
}

func Parse(name string) (Quality, bool) {
	for quality, qualityName := range qualityStrings {
		if qualityName == name {
			return quality, true
		}
	}
	return Unknown, false
}

package grab

import "fmt"

const Category = "mediahub"

func EpisodeTag(showTMDBID, season, episode int) string {
	return fmt.Sprintf("tv-%d-s%02de%02d", showTMDBID, season, episode)
}

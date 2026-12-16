package library

import "time"

const createShowsTable = `
CREATE TABLE IF NOT EXISTS shows (
	tmdb_id INTEGER PRIMARY KEY,
	title TEXT NOT NULL,
	year INTEGER NOT NULL,
	added_at DATETIME NOT NULL,
	monitored BOOLEAN NOT NULL
)
`
const createEpisodesTable = `
CREATE TABLE IF NOT EXISTS episodes (
	show_tmdb_id INTEGER NOT NULL REFERENCES shows(tmdb_id) ON DELETE CASCADE,
	season_number INTEGER NOT NULL,
	episode_number INTEGER NOT NULL,
	title TEXT NOT NULL,
	air_date TEXT,
	monitored BOOLEAN NOT NULL,
	PRIMARY KEY (show_tmdb_id, season_number, episode_number)
)
`

type Episode struct {
	ShowTMDBID    int
	SeasonNumber  int
	EpisodeNumber int
	Title         string
	AirDate       string
	Monitored     bool
}

type Show struct {
	TMDBID    int
	Title     string
	Year      int
	AddedOn   time.Time
	Monitored bool
}

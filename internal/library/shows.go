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

type Show struct {
	TMDBID    int
	Title     string
	Year      int
	AddedOn   time.Time
	Monitored bool
}

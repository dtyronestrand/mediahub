package library

import (
	"testing"
	"time"
)

func TestEpisodesForeignKey(t *testing.T) {
	lib := openTestLibrary(t)

	// 1. An episode for a show that doesn't exist must be refused.
	_, err := lib.database.Exec(
		`INSERT INTO episodes (show_tmdb_id, season_number, episode_number, title, air_date, monitored)
		VALUES (1396, 1, 1, 'Pilot', '2008-01-20', 1)`,
	)
	if err == nil {
		t.Fatal("inserting an episode for a missing show succeeded, want a foreign key error")
	}

	// 2. Once the show exists, the same insert works.
	_, err = lib.database.Exec(
		`INSERT INTO shows (tmdb_id, title, year, added_at, monitored) VALUES (1396, 'Breaking Bad', 2008, ?, 1)`,
		time.Now().UTC(),
	)
	if err != nil {
		t.Fatalf("inserting show: %v", err)
	}
	_, err = lib.database.Exec(
		`INSERT INTO episodes (show_tmdb_id, season_number, episode_number, title, air_date, monitored)
		VALUES (1396, 1, 1, 'Pilot', '2008-01-20', 1)`,
	)
	if err != nil {
		t.Fatalf("inserting episode for an existing show: %v", err)
	}

	// 3. Deleting the show deletes its episodes (ON DELETE CASCADE).
	_, err = lib.database.Exec(`DELETE FROM shows WHERE tmdb_id = 1396`)
	if err != nil {
		t.Fatalf("deleting show: %v", err)
	}
	var remaining int
	err = lib.database.QueryRow(`SELECT COUNT(*) FROM episodes WHERE show_tmdb_id = 1396`).Scan(&remaining)
	if err != nil {
		t.Fatalf("counting episodes: %v", err)
	}
	if remaining != 0 {
		t.Errorf("%d episodes left after deleting the show, want 0 (ON DELETE CASCADE)", remaining)
	}
}

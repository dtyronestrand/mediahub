package library

import (
	"errors"
	"testing"
	"time"
)

func countRows(t *testing.T, lib *Library, query string, args ...any) int {
	t.Helper()
	var count int
	if err := lib.database.QueryRow(query, args...).Scan(&count); err != nil {
		t.Fatalf("counting rows: %v", err)
	}
	return count
}

func TestAddShow(t *testing.T) {
	breakingBad := Show{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, Monitored: true}
	pilot := Episode{SeasonNumber: 1, EpisodeNumber: 1, Title: "Pilot", AirDate: "2008-01-20", Monitored: true}
	catsInTheBag := Episode{SeasonNumber: 1, EpisodeNumber: 2, Title: "Cat's in the Bag...", AirDate: "2008-01-27", Monitored: true}
	unaired := Episode{SeasonNumber: 6, EpisodeNumber: 1, Title: "TBA", AirDate: "", Monitored: true}

	t.Run("saves the show and all its episodes", func(t *testing.T) {
		lib := openTestLibrary(t)
		if err := lib.AddShow(breakingBad, []Episode{pilot, catsInTheBag, unaired}); err != nil {
			t.Fatalf("AddShow() error = %v", err)
		}
		if got := countRows(t, lib, "SELECT COUNT(*) FROM shows WHERE tmdb_id = 1396"); got != 1 {
			t.Errorf("shows = %d, want 1", got)
		}
		if got := countRows(t, lib, "SELECT COUNT(*) FROM episodes WHERE show_tmdb_id = 1396"); got != 3 {
			t.Errorf("episodes = %d, want 3", got)
		}
		if got := countRows(t, lib, "SELECT COUNT(*) FROM episodes WHERE air_date IS NULL"); got != 1 {
			t.Errorf("episodes with NULL air_date = %d, want 1 (the unaired one)", got)
		}
	})

	t.Run("adding the same show twice", func(t *testing.T) {
		lib := openTestLibrary(t)
		if err := lib.AddShow(breakingBad, []Episode{pilot}); err != nil {
			t.Fatalf("first AddShow() error = %v", err)
		}
		err := lib.AddShow(breakingBad, []Episode{pilot, catsInTheBag})
		if !errors.Is(err, ErrShowAlreadyExists) {
			t.Fatalf("second AddShow() error = %v, want ErrShowAlreadyExists", err)
		}
		if got := countRows(t, lib, "SELECT COUNT(*) FROM episodes"); got != 1 {
			t.Errorf("episodes = %d, want 1 (second add must change nothing)", got)
		}
	})

	t.Run("a bad episode saves nothing at all", func(t *testing.T) {
		lib := openTestLibrary(t)
		err := lib.AddShow(breakingBad, []Episode{pilot, catsInTheBag, pilot})
		if err == nil {
			t.Fatal("AddShow() with a duplicate episode succeeded, want an error")
		}
		if got := countRows(t, lib, "SELECT COUNT(*) FROM shows"); got != 0 {
			t.Errorf("shows = %d, want 0 (rolled back)", got)
		}
		if got := countRows(t, lib, "SELECT COUNT(*) FROM episodes"); got != 0 {
			t.Errorf("episodes = %d, want 0 (rolled back)", got)
		}
	})
}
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

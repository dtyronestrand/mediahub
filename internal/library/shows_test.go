package library

import (
	"errors"
	"fmt"
	"slices"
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

func TestEpisodesFor(t *testing.T) {
	lib := openTestLibrary(t)
	breakingBad := Show{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, Monitored: true}
	episodesOutOfOrder := []Episode{
		{SeasonNumber: 2, EpisodeNumber: 1, Title: "Seven Thirty-Seven", AirDate: "2009-03-08", Monitored: true},
		{SeasonNumber: 1, EpisodeNumber: 2, Title: "Cat's in the Bag...", AirDate: "2008-01-27", Monitored: true},
		{SeasonNumber: 1, EpisodeNumber: 1, Title: "Pilot", AirDate: "2008-01-20", Monitored: true},
		{SeasonNumber: 6, EpisodeNumber: 1, Title: "TBA", AirDate: "", Monitored: false},
	}
	if err := lib.AddShow(breakingBad, episodesOutOfOrder); err != nil {
		t.Fatalf("AddShow() error = %v", err)
	}

	got, err := lib.EpisodesFor(1396)
	if err != nil {
		t.Fatalf("EpisodesFor() error = %v", err)
	}

	want := []Episode{
		{ShowTMDBID: 1396, SeasonNumber: 1, EpisodeNumber: 1, Title: "Pilot", AirDate: "2008-01-20", Monitored: true},
		{ShowTMDBID: 1396, SeasonNumber: 1, EpisodeNumber: 2, Title: "Cat's in the Bag...", AirDate: "2008-01-27", Monitored: true},
		{ShowTMDBID: 1396, SeasonNumber: 2, EpisodeNumber: 1, Title: "Seven Thirty-Seven", AirDate: "2009-03-08", Monitored: true},
		{ShowTMDBID: 1396, SeasonNumber: 6, EpisodeNumber: 1, Title: "TBA", AirDate: "", Monitored: false},
	}
	if !slices.Equal(got, want) {
		t.Errorf("EpisodesFor() =\n%+v\nwant\n%+v", got, want)
	}

	none, err := lib.EpisodesFor(9999)
	if err != nil {
		t.Fatalf("EpisodesFor(unknown show) error = %v", err)
	}
	if len(none) != 0 {
		t.Errorf("EpisodesFor(unknown show) = %+v, want none", none)
	}
}

func TestListShows(t *testing.T) {
	lib := openTestLibrary(t)
	addedOn := time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC)
	for _, show := range []Show{
		{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, AddedOn: addedOn, Monitored: true},
		{TMDBID: 1399, Title: "Game of Thrones", Year: 2011, AddedOn: addedOn, Monitored: false},
		{TMDBID: 60059, Title: "Better Call Saul", Year: 2015, AddedOn: addedOn, Monitored: true},
	} {
		if err := lib.AddShow(show, nil); err != nil {
			t.Fatalf("AddShow(%q) error = %v", show.Title, err)
		}
	}

	got, err := lib.ListShows()
	if err != nil {
		t.Fatalf("ListShows() error = %v", err)
	}
	var titles []string
	for _, show := range got {
		titles = append(titles, show.Title)
	}
	wantTitles := []string{"Better Call Saul", "Breaking Bad", "Game of Thrones"}
	if !slices.Equal(titles, wantTitles) {
		t.Errorf("titles = %v, want %v", titles, wantTitles)
	}
	if !got[0].AddedOn.Equal(addedOn) || got[2].Monitored {
		t.Errorf("fields not round-tripped: %+v", got)
	}
}

func TestEpisodeFilesForeignKey(t *testing.T) {
	lib := openTestLibrary(t)
	pilot := Episode{SeasonNumber: 1, EpisodeNumber: 1, Title: "Pilot", AirDate: "2008-01-20", Monitored: true}
	if err := lib.AddShow(Show{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, Monitored: true}, []Episode{pilot}); err != nil {
		t.Fatalf("AddShow() error = %v", err)
	}
	insertFile := `INSERT INTO episode_files
		(show_tmdb_id, season_number, episode_number, path, quality, size_bytes, imported_at)
		VALUES (1396, ?, ?, '/tv/file.mkv', 'HDTV-720p', 1000, ?)`

	_, err := lib.database.Exec(insertFile, 1, 2, time.Now().UTC())
	if err == nil {
		t.Fatal("inserting a file for S01E02, which isn't in the episodes table, succeeded; want a foreign key error")
	}

	_, err = lib.database.Exec(insertFile, 1, 1, time.Now().UTC())
	if err != nil {
		t.Fatalf("inserting a file for S01E01: %v", err)
	}

	_, err = lib.database.Exec(`DELETE FROM shows WHERE tmdb_id = 1396`)
	if err != nil {
		t.Fatalf("deleting show: %v", err)
	}
	if got := countRows(t, lib, "SELECT COUNT(*) FROM episode_files"); got != 0 {
		t.Errorf("episode_files = %d after deleting the show, want 0 (cascade show -> episodes -> files)", got)
	}
}

func TestSaveEpisodeFile(t *testing.T) {
	lib := openTestLibrary(t)
	pilot := Episode{SeasonNumber: 1, EpisodeNumber: 1, Title: "Pilot", AirDate: "2008-01-20", Monitored: true}
	if err := lib.AddShow(Show{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, Monitored: true}, []Episode{pilot}); err != nil {
		t.Fatalf("AddShow() error = %v", err)
	}

	first := EpisodeFile{ShowTMDBID: 1396, SeasonNumber: 1, EpisodeNumber: 1, Path: "/tv/old.mkv", Quality: "HDTV-720p", SizeBytes: 700}
	if err := lib.SaveEpisodeFile(first); err != nil {
		t.Fatalf("first SaveEpisodeFile() error = %v", err)
	}
	better := EpisodeFile{ShowTMDBID: 1396, SeasonNumber: 1, EpisodeNumber: 1, Path: "/tv/new.mkv", Quality: "Bluray-1080p", SizeBytes: 2000}
	if err := lib.SaveEpisodeFile(better); err != nil {
		t.Fatalf("second SaveEpisodeFile() error = %v", err)
	}

	if got := countRows(t, lib, "SELECT COUNT(*) FROM episode_files"); got != 1 {
		t.Errorf("episode_files = %d, want 1 (the second save replaces the first)", got)
	}
	var path, quality string
	var sizeBytes int64
	err := lib.database.QueryRow(
		`SELECT path, quality, size_bytes FROM episode_files
		WHERE show_tmdb_id = 1396 AND season_number = 1 AND episode_number = 1`,
	).Scan(&path, &quality, &sizeBytes)
	if err != nil {
		t.Fatalf("reading episode file: %v", err)
	}
	if path != "/tv/new.mkv" || quality != "Bluray-1080p" || sizeBytes != 2000 {
		t.Errorf("file = %s %s %d, want /tv/new.mkv Bluray-1080p 2000", path, quality, sizeBytes)
	}

	missing := EpisodeFile{ShowTMDBID: 1396, SeasonNumber: 9, EpisodeNumber: 9, Path: "/tv/x.mkv", Quality: "HDTV-720p", SizeBytes: 1}
	if err := lib.SaveEpisodeFile(missing); err == nil {
		t.Error("SaveEpisodeFile() for an episode not in the library succeeded, want a foreign key error")
	}
}

func TestSeasonProgressFor(t *testing.T) {
	lib := openTestLibrary(t)
	episodes := []Episode{
		{SeasonNumber: 1, EpisodeNumber: 1, Title: "Pilot", Monitored: true},
		{SeasonNumber: 1, EpisodeNumber: 2, Title: "Cat's in the Bag...", Monitored: true},
		{SeasonNumber: 1, EpisodeNumber: 3, Title: "...And the Bag's in the River", Monitored: true},
		{SeasonNumber: 2, EpisodeNumber: 1, Title: "Seven Thirty-Seven", Monitored: true},
		{SeasonNumber: 2, EpisodeNumber: 2, Title: "Grilled", Monitored: true},
	}
	if err := lib.AddShow(Show{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, Monitored: true}, episodes); err != nil {
		t.Fatalf("AddShow() error = %v", err)
	}
	if err := lib.AddShow(Show{TMDBID: 60059, Title: "Better Call Saul", Year: 2015, Monitored: true}, []Episode{
		{SeasonNumber: 1, EpisodeNumber: 1, Title: "Uno", Monitored: true},
	}); err != nil {
		t.Fatalf("AddShow(other show) error = %v", err)
	}
	for _, file := range []EpisodeFile{
		{ShowTMDBID: 1396, SeasonNumber: 1, EpisodeNumber: 1, Path: "/tv/s01e01.mkv", Quality: "HDTV-720p", SizeBytes: 1},
		{ShowTMDBID: 1396, SeasonNumber: 1, EpisodeNumber: 3, Path: "/tv/s01e03.mkv", Quality: "HDTV-720p", SizeBytes: 1},
		{ShowTMDBID: 60059, SeasonNumber: 1, EpisodeNumber: 1, Path: "/tv/uno.mkv", Quality: "HDTV-720p", SizeBytes: 1},
	} {
		if err := lib.SaveEpisodeFile(file); err != nil {
			t.Fatalf("SaveEpisodeFile() error = %v", err)
		}
	}

	got, err := lib.SeasonProgressFor(1396)
	if err != nil {
		t.Fatalf("SeasonProgressFor() error = %v", err)
	}
	want := []SeasonProgress{
		{SeasonNumber: 1, EpisodeCount: 3, OnDisk: 2},
		{SeasonNumber: 2, EpisodeCount: 2, OnDisk: 0},
	}
	if !slices.Equal(got, want) {
		t.Errorf("SeasonProgressFor() = %+v, want %+v", got, want)
	}
}

func TestEpisodeSearchQuery(t *testing.T) {
	tests := []struct {
		name    string
		show    Show
		season  int
		episode int
		want    string
	}{
		{name: "single digits get a leading zero", show: Show{Title: "Breaking Bad"}, season: 1, episode: 2, want: "Breaking Bad S01E02"},
		{name: "two digit numbers", show: Show{Title: "The Office"}, season: 3, episode: 14, want: "The Office S03E14"},
		{name: "specials season", show: Show{Title: "Doctor Who"}, season: 0, episode: 1, want: "Doctor Who S00E01"},
		{name: "three digit episode", show: Show{Title: "One Piece"}, season: 1, episode: 105, want: "One Piece S01E105"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := test.show.EpisodeSearchQuery(test.season, test.episode)
			if got != test.want {
				t.Errorf("EpisodeSearchQuery(%d, %d) = %q, want %q", test.season, test.episode, got, test.want)
			}
		})
	}
}

func TestEpisodeDownloadsTable(t *testing.T) {
	lib := openTestLibrary(t)
	pilot := Episode{SeasonNumber: 1, EpisodeNumber: 1, Title: "Pilot", AirDate: "2008-01-20", Monitored: true}
	if err := lib.AddShow(Show{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, Monitored: true}, []Episode{pilot}); err != nil {
		t.Fatalf("AddShow() error = %v", err)
	}
	insertDownload := `INSERT INTO episode_downloads
		(show_tmdb_id, season_number, episode_number, release_title, guid, quality, size_bytes, status, grabbed_at)
		VALUES (1396, ?, ?, 'Breaking.Bad.S01E01.720p.HDTV.x264-GRP', 'guid-1', 'HDTV-720p', 1000, ?, ?)`

	t.Run("episode must exist", func(t *testing.T) {
		_, err := lib.database.Exec(insertDownload, 1, 2, "downloading", time.Now().UTC())
		if err == nil {
			t.Fatal("inserting a download for S01E02, which isn't in the episodes table, succeeded; want a foreign key error")
		}
	})

	t.Run("only one active download per episode", func(t *testing.T) {
		if _, err := lib.database.Exec(insertDownload, 1, 1, "downloading", time.Now().UTC()); err != nil {
			t.Fatalf("first active download: %v", err)
		}
		if _, err := lib.database.Exec(insertDownload, 1, 1, "downloading", time.Now().UTC()); err == nil {
			t.Fatal("second active download for S01E01 succeeded; want a unique index error")
		}
		if _, err := lib.database.Exec(insertDownload, 1, 1, "failed", time.Now().UTC()); err != nil {
			t.Fatalf("a failed download alongside the active one should be allowed: %v", err)
		}
	})

	t.Run("deleting the show removes its downloads", func(t *testing.T) {
		if _, err := lib.database.Exec(`DELETE FROM shows WHERE tmdb_id = 1396`); err != nil {
			t.Fatalf("deleting show: %v", err)
		}
		if got := countRows(t, lib, "SELECT COUNT(*) FROM episode_downloads"); got != 0 {
			t.Errorf("episode_downloads = %d after deleting the show, want 0", got)
		}
	})
}

func TestEpisodesWithFilesFor(t *testing.T) {
	lib := openTestLibrary(t)

	breakingBadEpisodes := []Episode{
		{SeasonNumber: 2, EpisodeNumber: 1, Title: "Seven Thirty-Seven", AirDate: "2009-03-08", Monitored: true},
		{SeasonNumber: 1, EpisodeNumber: 2, Title: "Cat's in the Bag...", AirDate: "2008-01-27", Monitored: true},
		{SeasonNumber: 1, EpisodeNumber: 1, Title: "Pilot", AirDate: "", Monitored: false},
	}
	if err := lib.AddShow(Show{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, Monitored: true}, breakingBadEpisodes); err != nil {
		t.Fatalf("AddShow(Breaking Bad) error = %v", err)
	}

	if err := lib.AddShow(Show{TMDBID: 60059, Title: "Better Call Saul", Year: 2015, Monitored: true}, []Episode{
		{SeasonNumber: 1, EpisodeNumber: 1, Title: "Uno", Monitored: true},
	}); err != nil {
		t.Fatalf("AddShow(Better Call Saul) error = %v", err)
	}

	importedAt := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	savedFile := EpisodeFile{
		ShowTMDBID:    1396,
		SeasonNumber:  1,
		EpisodeNumber: 2,
		ImportedAt:    importedAt,
		Path:          "/tv/Breaking Bad (2008)/Season 01/Breaking Bad - S01E02 - Bluray-1080p.mkv",
		Quality:       "Bluray-1080p",
		SizeBytes:     500,
	}
	if err := lib.SaveEpisodeFile(savedFile); err != nil {
		t.Fatalf("SaveEpisodeFile() error = %v", err)
	}

	got, err := lib.EpisodesWithFilesFor(1396)
	if err != nil {
		t.Fatalf("EpisodesWithFilesFor() error = %v", err)
	}

	var gotCodes []string
	for _, entry := range got {
		gotCodes = append(gotCodes, fmt.Sprintf("S%02dE%02d", entry.Episode.SeasonNumber, entry.Episode.EpisodeNumber))
	}
	wantCodes := []string{"S01E01", "S01E02", "S02E01"}
	if !slices.Equal(gotCodes, wantCodes) {
		t.Fatalf("episode codes = %v, want %v", gotCodes, wantCodes)
	}

	pilot := got[0]
	if pilot.Episode.Title != "Pilot" {
		t.Errorf("got[0].Episode.Title = %q, want %q", pilot.Episode.Title, "Pilot")
	}
	if pilot.Episode.AirDate != "" {
		t.Errorf("got[0].Episode.AirDate = %q, want empty string", pilot.Episode.AirDate)
	}
	if pilot.Episode.Monitored {
		t.Errorf("got[0].Episode.Monitored = true, want false")
	}
	if pilot.File != nil {
		t.Errorf("got[0].File = %+v, want nil", pilot.File)
	}

	s01e02 := got[1]
	if s01e02.File == nil {
		t.Fatal("got[1].File = nil, want saved file")
	}
	if s01e02.File.Path != savedFile.Path {
		t.Errorf("got[1].File.Path = %q, want %q", s01e02.File.Path, savedFile.Path)
	}
	if s01e02.File.Quality != savedFile.Quality {
		t.Errorf("got[1].File.Quality = %q, want %q", s01e02.File.Quality, savedFile.Quality)
	}
	if s01e02.File.SizeBytes != savedFile.SizeBytes {
		t.Errorf("got[1].File.SizeBytes = %d, want %d", s01e02.File.SizeBytes, savedFile.SizeBytes)
	}
	if !s01e02.File.ImportedAt.Equal(importedAt) {
		t.Errorf("got[1].File.ImportedAt = %v, want %v", s01e02.File.ImportedAt, importedAt)
	}

	if got[2].File != nil {
		t.Errorf("got[2].File = %+v, want nil", got[2].File)
	}
}

func TestShowAlternateTitles(t *testing.T) {
	t.Run("saved with the show and loaded by GetShow", func(t *testing.T) {
		lib := openTestLibrary(t)
		show := Show{
			TMDBID:          2734,
			Title:           "Law & Order: Special Victims Unit",
			Year:            1999,
			Monitored:       true,
			AlternateTitles: []string{"Law & Order: SVU", "SVU", "SVU"},
		}
		if err := lib.AddShow(show, nil); err != nil {
			t.Fatalf("AddShow() error = %v", err)
		}

		got, err := lib.GetShow(2734)
		if err != nil {
			t.Fatalf("GetShow() error = %v", err)
		}
		want := []string{"Law & Order: SVU", "SVU"}
		if !slices.Equal(got.AlternateTitles, want) {
			t.Errorf("AlternateTitles = %q, want %q", got.AlternateTitles, want)
		}
	})

	t.Run("a show without any", func(t *testing.T) {
		lib := openTestLibrary(t)
		if err := lib.AddShow(Show{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, Monitored: true}, nil); err != nil {
			t.Fatalf("AddShow() error = %v", err)
		}

		got, err := lib.GetShow(1396)
		if err != nil {
			t.Fatalf("GetShow() error = %v", err)
		}
		if len(got.AlternateTitles) != 0 {
			t.Errorf("AlternateTitles = %q, want none", got.AlternateTitles)
		}
	})

	t.Run("each show keeps its own", func(t *testing.T) {
		lib := openTestLibrary(t)
		if err := lib.AddShow(Show{TMDBID: 2734, Title: "Law & Order: Special Victims Unit", Year: 1999, AlternateTitles: []string{"SVU"}}, nil); err != nil {
			t.Fatalf("AddShow(SVU) error = %v", err)
		}
		if err := lib.AddShow(Show{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, AlternateTitles: []string{"BB"}}, nil); err != nil {
			t.Fatalf("AddShow(Breaking Bad) error = %v", err)
		}

		got, err := lib.GetShow(1396)
		if err != nil {
			t.Fatalf("GetShow() error = %v", err)
		}
		if !slices.Equal(got.AlternateTitles, []string{"BB"}) {
			t.Errorf("AlternateTitles = %q, want only Breaking Bad's", got.AlternateTitles)
		}
	})
}

func TestSetShowAlternateTitles(t *testing.T) {
	lib := openTestLibrary(t)
	if err := lib.AddShow(Show{TMDBID: 2734, Title: "Law & Order: Special Victims Unit", Year: 1999, AlternateTitles: []string{"Old Title"}}, nil); err != nil {
		t.Fatalf("AddShow() error = %v", err)
	}

	t.Run("replaces the saved titles", func(t *testing.T) {
		if err := lib.SetShowAlternateTitles(2734, []string{"SVU", "Law & Order: SVU", "SVU"}); err != nil {
			t.Fatalf("SetShowAlternateTitles() error = %v", err)
		}
		show, err := lib.GetShow(2734)
		if err != nil {
			t.Fatalf("GetShow() error = %v", err)
		}
		want := []string{"Law & Order: SVU", "SVU"}
		if !slices.Equal(show.AlternateTitles, want) {
			t.Errorf("AlternateTitles = %q, want %q", show.AlternateTitles, want)
		}
	})

	t.Run("an empty list clears them", func(t *testing.T) {
		if err := lib.SetShowAlternateTitles(2734, nil); err != nil {
			t.Fatalf("SetShowAlternateTitles() error = %v", err)
		}
		show, err := lib.GetShow(2734)
		if err != nil {
			t.Fatalf("GetShow() error = %v", err)
		}
		if len(show.AlternateTitles) != 0 {
			t.Errorf("AlternateTitles = %q, want none", show.AlternateTitles)
		}
	})
}

func TestShowSearchTitles(t *testing.T) {
	lib := openTestLibrary(t)
	show := Show{
		TMDBID:          2734,
		Title:           "Law & Order: Special Victims Unit",
		Year:            1999,
		AlternateTitles: []string{"La Ley y el Orden: UVE", "Law & Order: SVU"},
		SearchTitles:    []string{"Law and Order SVU", "Law & Order: SVU"},
	}
	if err := lib.AddShow(show, nil); err != nil {
		t.Fatalf("AddShow() error = %v", err)
	}

	t.Run("saved with the show and loaded by GetShow", func(t *testing.T) {
		got, err := lib.GetShow(2734)
		if err != nil {
			t.Fatalf("GetShow() error = %v", err)
		}
		want := []string{"Law & Order: SVU", "Law and Order SVU"}
		if !slices.Equal(got.SearchTitles, want) {
			t.Errorf("SearchTitles = %q, want %q", got.SearchTitles, want)
		}
		if len(got.AlternateTitles) != 2 {
			t.Errorf("AlternateTitles = %q, want the 2 alternate titles kept separately", got.AlternateTitles)
		}
	})

	t.Run("replaced without touching the alternate titles", func(t *testing.T) {
		if err := lib.SetShowSearchTitles(2734, []string{"SVU"}); err != nil {
			t.Fatalf("SetShowSearchTitles() error = %v", err)
		}
		got, err := lib.GetShow(2734)
		if err != nil {
			t.Fatalf("GetShow() error = %v", err)
		}
		if !slices.Equal(got.SearchTitles, []string{"SVU"}) {
			t.Errorf("SearchTitles = %q, want [SVU]", got.SearchTitles)
		}
		if len(got.AlternateTitles) != 2 {
			t.Errorf("AlternateTitles = %q, want them unchanged", got.AlternateTitles)
		}
	})
}

func TestEpisodeSearchQueries(t *testing.T) {
	t.Run("main title first, then each different search title", func(t *testing.T) {
		show := Show{
			Title:        "Law & Order: Special Victims Unit",
			SearchTitles: []string{"Law & Order: SVU", "Law and Order Special Victims Unit", "Law and Order SVU", "law and order svu"},
		}

		got := show.EpisodeSearchQueries(25, 13)

		want := []string{"Law and Order Special Victims Unit S25E13", "Law and Order SVU S25E13"}
		if !slices.Equal(got, want) {
			t.Errorf("EpisodeSearchQueries() = %q, want %q", got, want)
		}
	})

	t.Run("no search titles", func(t *testing.T) {
		show := Show{Title: "Breaking Bad"}

		got := show.EpisodeSearchQueries(1, 2)

		if !slices.Equal(got, []string{"Breaking Bad S01E02"}) {
			t.Errorf("EpisodeSearchQueries() = %q, want just the main title", got)
		}
	})
}

func TestEpisodeFileFor(t *testing.T) {
	lib := openTestLibrary(t)
	episodes := []Episode{
		{SeasonNumber: 1, EpisodeNumber: 1, Title: "Pilot", Monitored: true},
		{SeasonNumber: 1, EpisodeNumber: 2, Title: "Cat's in the Bag...", Monitored: true},
	}
	if err := lib.AddShow(Show{TMDBID: 1396, Title: "Breaking Bad", Year: 2008, Monitored: true}, episodes); err != nil {
		t.Fatalf("AddShow() error = %v", err)
	}
	saved := EpisodeFile{ShowTMDBID: 1396, SeasonNumber: 1, EpisodeNumber: 1, Path: "/tv/pilot.mkv", Quality: "WEBRip-1080p", SizeBytes: 1600}
	if err := lib.SaveEpisodeFile(saved); err != nil {
		t.Fatalf("SaveEpisodeFile() error = %v", err)
	}

	t.Run("episode with a file", func(t *testing.T) {
		got, found, err := lib.EpisodeFileFor(1396, 1, 1)
		if err != nil {
			t.Fatalf("EpisodeFileFor() error = %v", err)
		}
		if !found {
			t.Fatal("EpisodeFileFor() found = false, want true")
		}
		if got.Path != saved.Path || got.Quality != saved.Quality || got.SizeBytes != saved.SizeBytes || got.EpisodeNumber != 1 {
			t.Errorf("EpisodeFileFor() = %+v, want the saved pilot file", got)
		}
		if got.ImportedAt.IsZero() {
			t.Error("ImportedAt is zero, want the time it was saved")
		}
	})

	t.Run("episode without a file", func(t *testing.T) {
		_, found, err := lib.EpisodeFileFor(1396, 1, 2)
		if err != nil || found {
			t.Errorf("EpisodeFileFor() found = %v, error = %v; want not found and no error", found, err)
		}
	})
}

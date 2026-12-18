# Future improvements

Ideas noticed while building mediahub that are deliberately not done yet.
Each entry says where it came from, so it still makes sense months from now.
Delete an entry (or move it to "Done") when it's implemented.

## Release ranking (`internal/decision`)

### Seeders outrank size, so small encodes win
- **Noticed:** Phase 6 Step 4, `-releases 841` (Dune 1984).
- **What happens:** `compareDecisions` compares quality, then seeders, then size.
  Best pick was YIFY (1.8 GB, 197 seeders) over Tigole (9.9 GB, 62 seeders)
  and Koch (13.7 GB, 17 seeders). All three are "Bluray-1080p", but the small
  encode is noticeably lower picture quality.
- **Why:** seeders answer "will this download?", not "is this better?".
- **Options:**
  1. Seeder buckets: treat >= N seeders (e.g. 10) as "healthy"; compare
     healthy vs not, then size. Tigole would win.
  2. Size before seeders: swap the tie-breakers. Koch would win, but a huge
     release with 3 seeders could beat a well-seeded one.
  3. Preferred size per quality (e.g. ~10 GB for 1080p): prefer the release
     closest to the target. Closest to how Radarr does it; most work.
- **Touches:** only `compareDecisions` and `TestCompareDecisions` / `TestRank`.

## Parsing and quality (`internal/parser`, `internal/quality`)

### Resolution but no source -> Unknown
- **Example:** `Dune (1984) Extended 1080p H264 AC-3.mkv` (89 seeders), rejected
  as Unknown quality.
- **Current behaviour is intentional:** guessing a source caused the
  "Charlotte's Web" bug, so we don't guess.
- **Possible approach:** an explicit, opt-in fallback quality (e.g. treat
  "1080p with no source" as a low-ranked 1080p) rather than guessing in the parser.

### Source but no resolution -> Unknown
- **Example:** `[Kyle MacLachlan] BluRay H264`.
- Same trade-off as above.

### Edition tags end up in the title
- **Example:** `Dune Extended Edition - Sci-Fi` is rejected as a title mismatch.
- **Idea:** recognise editions (Extended, Director's Cut, Theatrical, Remastered,
  ...) as their own `Release` field, strip them from the title, and maybe let
  the profile prefer or reject editions.

### Known limitation: "Dvd" after the title, before the year
- **Example:** `Dune.Dvd.1984` parses with title `Dune Dvd`.
- Documented by a test in `internal/parser`. Fixing it risks breaking titles
  that really contain the word (e.g. *The DVD Murders*).

## New decision rules

### Rejected words / fanedits
- **Noticed:** fanedits of Dune pass the title match.
- **Idea:** a `RejectsWords(words []string) Rule` that rejects releases whose
  name contains any listed word (fanedit, cam, telesync, ...). Fits the
  existing `Rule` closure pattern.

### Alternative Titles
- Match TMDB alternative titles (e.g. Law and Order SVU)
## Configuration

### Hard-coded profile and limits
- `cmdReleases` and `cmdGrab` (in `commands.go`) and the release handler in
  `internal/api/api.go` all call `quality.DefaultProfile()` and
  `decision.DefaultLimits()` directly.
- **Later:** load them from config / the database so they can be changed
  without recompiling (and per movie, like Radarr's profiles).

### Hard-coded timings
- **Noticed:** Phase 7 Step 4.
- `downloadCheckInterval` (1 minute, in `monitor.go`) and the 5-second
  shutdown deadline in `cmdServe` are constants in code.
- **Later:** read them from settings alongside the profile and limits.

## Downloads (`monitor.go`, `internal/library`)

### Failed imports retry forever, once a minute
- A permanent failure, such as the library file already existing (fs.ErrExist), logs  the same error every minute. After a few tries, the download should be marked failed.
### No disk scan
- If a library file is deleted, its movie_files row stays, and nothing re-imports it, because the download is already completed. A disk scan could os.Stat each movie_files path and remove rows whose file is gone
### Upgrades
- SaveMovieFile already replaces the row, but ImportFile refuses to overwrite an existing file. An upgrade needs to remove or replace the old file first, using the IsUpgrade logic from Phase 6.
### The download checker isn't waited for at shutdown
- **Noticed:** Phase 7 Step 4.
- `cmdServe` waits for the web server to finish shutting down
  (`shutdownFinished`), but not for the `monitorDownloads` goroutine.
- If Ctrl+C lands exactly while a check is updating a row, the program can
  exit (and `run()` close the database) before the update finishes.
- **Harmless today:** the row just stays `downloading` and the next run marks
  it again.
- **Fix:** the same pattern as `shutdownFinished`: a channel the monitor
  goroutine closes when `monitorDownloads` returns, and `cmdServe` waits on it.

### `DownloadStatusFailed` is never set
- The status exists in `downloads.go`, but nothing marks a download failed.
- **Idea:** in `checkDownloads`, treat qBittorrent states such as `error` and
  `missingFiles` (or "not found in qBittorrent" for a long time) as failed,
  so the movie can be grabbed again.

### Torrents added before tagging show as "not found"
- **Noticed:** Phase 7 Step 3. Torrents sent before `AddTorrent` took a tag
  have no `tmdb-<id>` tag, so `-downloads` and the checker can't match them.
- **Workaround:** add the tag by hand in qBittorrent.
- **Idea:** fall back to matching by name if no tag matches.

### Mediahub doesn't notice when a library file is deleted or goes missing
- A disk scan could check each movie_files path with os.Stat and remove rows whose    file is gone.

## Code structure

### `cmdReleases` and `cmdGrab` repeat the same steps
- **Noticed:** Phase 7 Step 2.
- Both get the movie, search the indexer, then build candidates, rules and
  decisions.
- **Idea:** one helper (e.g. `evaluateReleases(lib, searcher, tmdbID)`)
  that returns the movie and its decisions; both commands call it.

## Web UI (`web/`, `internal/api`)

### Frontend files are served from disk, relative to the working directory
- **Noticed:** Phase 9.6.
- `webFolder = "web/dist"` only works when mediahub runs from the project
  root, after `npm run build`.
- **Idea (Phase 12):** `//go:embed` the built files into the binary so the
  Windows build is a single .exe.

### `/assets/` shows a directory listing
- `http.FileServer` lists folders that have no index.html. Harmless (the
  files are public anyway), but a small wrapper could return 404 for paths
  ending in `/` other than `/`.



### No download progress percentage
- The Downloads panel shows what's downloading, not how far along it is.
- **Idea:** give `api.Server` the qBittorrent client and add each torrent's
  `Progress` to `downloadResponse` (matched by tag, as `checkDownloads` does).

### Polling instead of push
- The Downloads panel asks every 5 seconds. Fine for one user on a LAN.
- **Idea:** Server-Sent Events (`text/event-stream`) so Go pushes changes.

### No way to remove a movie or grab a release from the UI
- `DELETE /api/movies/{tmdbId}` and `GET /api/movies/{tmdbId}/releases`
  exist in Go, but no buttons call them yet.

## Code polish (small, optional)





## Done
- `commands.go`: add a blank line between the end of `findTorrentByTag` and
  `func cmdParse`.
- `cmdReleases` calls `decision.Rank` and then `decision.Best` (which ranks
  again). It could use `accepted[0]` when `len(accepted) > 0`. Not a
  performance issue at ~40 releases.
  - `TestRank`: replace `len(got) != len(want) || got[0] != want[0] || got[1] != want[1]`
  with `!slices.Equal(got, want)` so the check works for any length.
- `compareDecisions`: the last tie-breaker could be
  `return cmp.Compare(second...SizeBytes, first...SizeBytes)` instead of an `if`
  followed by `return 0`. Purely style.
  ### One query per movie in `GET /api/movies`
- `handleListMovies` calls `MovieFileFor` once per movie (the "N+1" pattern).
- **Idea:** a single `SELECT ... FROM movies LEFT JOIN movie_files USING (tmdb_id)`.
  Fine at hundreds of movies; worth doing before thousands.
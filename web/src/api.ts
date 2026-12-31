export interface MovieFile {
  path: string;
  quality: string;
  sizeBytes: number;
  importedAt: string;
}

export interface Movie {
  tmdbId: number;
  title: string;
  year: number;
  addedOn: string;
  monitored: boolean;
  file: MovieFile | null;
}

export interface AddMovieRequest {
  tmdbId: number;
}

export interface TitleSearchResult {
  title: string;
  year: number;
  inLibrary: boolean;
}

export interface SearchResult {
  tmdbId: number;
  title: string;
  year: number;
  inLibrary: boolean;
}

export interface Download {
  id: number;
  tmdbId: number;
  releaseTitle: string;
  quality: string;
  sizeBytes: number;
  grabbedAt: string;
}
export type AddMovieResult = "added" | "already-in-library";

export async function searchMovies(query: string): Promise<SearchResult[]> {
  const response = await fetch(`/api/search?q=${encodeURIComponent(query)}`);
  if (!response.ok) {
    throw new Error(
      `Searching failed: ${response.status} ${response.statusText}`,
    );
  }
  return (await response.json()) as SearchResult[];
}
export async function fetchMovies(): Promise<Movie[]> {
  const response = await fetch("/api/movies");
  if (!response.ok) {
    throw new Error(
      `Loading movies failed: ${response.status} ${response.statusText}`,
    );
  }
  return (await response.json()) as Movie[];
}

export async function fetchDownloads(): Promise<Download[]> {
  const response = await fetch("/api/downloads")
  if(!response.ok) {
    throw new Error(`Loading downloads failed: ${response.status} ${response.statusText}`)
  }
  return (await response.json()) as Download[]
}

export async function addMovie(tmdbId: number): Promise<AddMovieResult> {
  const requestBody: AddMovieRequest = { tmdbId: tmdbId };
  const response = await fetch("/api/movies", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(requestBody),
  });
  if (response.status === 409) {
    return "already-in-library";
  }
  if (!response.ok) {
    const message = await response.text();
    throw new Error(`Adding movie failed: ${message || response.statusText}`);
  }
  return "added";
}

export interface Show {
  tmdbId: number;
  title: string;
  year: number;
  addedOn: string;
  monitored: boolean;
}

export interface EpisodeFile {
  path: string;
  quality: string;
  sizeBytes: number;
  importedAt: string;
}

export interface Episode {
  episodeNumber: number;
  title: string;
  airDate: string;
  monitored: boolean;
  file: EpisodeFile | null;
}

export interface Season {
  seasonNumber: number;
  episodes: Episode[];
}

export interface ShowDetail extends Show {
  seasons: Season[];
}

export interface AddShowRequest {
  tmdbId: number;
}

export type AddShowResult = "added" | "already-in-library";

export async function fetchShows(): Promise<Show[]> {
  const response = await fetch("/api/shows")
  if(!response.ok) {
    throw new Error(`Loading shows failed: ${response.status} ${response.statusText}`)
  }
  return (await response.json()) as Show[];
}

export async function searchShows(query: string): Promise<SearchResult[]> {
  const response = await fetch(`/api/shows/search?q=${encodeURIComponent(query)}`);
  if (!response.ok) {
    throw new Error(
      `Searching shows failed: ${response.status} ${response.statusText}`,
    );
  }
  return (await response.json()) as SearchResult[];
}

export async function addShow(tmdbId: number): Promise<AddShowResult> {
  const requestBody: AddShowRequest = { tmdbId: tmdbId };
  const response = await fetch("/api/shows", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(requestBody),
  });
  if (response.status === 409) {
    return "already-in-library";
  }
  if (!response.ok) {
    const message = await response.text();
    throw new Error(`Adding show failed: ${message || response.statusText}`);
  }
  return "added";
}

export async function fetchShow(tmdbId: number, signal?: AbortSignal): Promise<ShowDetail> {
  const response = await fetch(`/api/shows/${tmdbId}`, { signal })
  if(!response.ok) {
    throw new Error(`Loading show failed: ${response.status} ${response.statusText}`)
  }
  return (await response.json()) as ShowDetail;
}

export interface EpisodeDownload {
  id: number;
  showTmdbId: number;
  seasonNumber: number;
  episodeNumber: number;
  releaseTitle: string;
  quality: string;
  sizeBytes: number;
  grabbedAt: string;
}

export async function fetchEpisodeDownloads(): Promise<EpisodeDownload[]> {
  const response = await fetch("/api/episode-downloads")
  if(!response.ok) {
    throw new Error(`Loading episode downloads failed: ${response.status} ${response.statusText}`)
  }
  return (await response.json()) as EpisodeDownload[]
}

export interface DownloadRow {
  id: number;
  releaseTitle: string;
  quality?: string;
  sizeBytes: number;
  grabbedAt: string;

}

export async function grabEpisode (
  showTmdbId: number,
  seasonNumber: number,
  episodeNumber: number
): Promise<EpisodeDownload>{
  const response = await fetch(
    `/api/shows/${showTmdbId}/seasons/${seasonNumber}/episodes/${episodeNumber}/grab`,
    {
      method: "POST",
    }
  )
  if(!response.ok) {
    const message = (await response.text()).trim();
    throw new Error(message ||`Grab failed: ${response.status} ${response.statusText}`)
  }
  return (await response.json()) as EpisodeDownload;
}

export interface Book {
  hardcoverId: number;
  title: string;
  subtitle: string;
  authors: string[];
  year: number;
  addedOn: string;
  monitored: boolean;
  onDisk: boolean;
  format?: string;
}

export interface BookSearchResult {
  hardcoverId: number;
  title: string;
  subtitle: string;
  authors: string[];
  year: number;
  hasEbook: boolean;
  inLibrary: boolean;
}

export interface AddBookRequest {
  hardcoverId: number;
}

export type AddBookResult = "added" | "already-in-library";

export interface BookDownload {
  id: number;
  bookHardcoverId: number;
  bookTitle: string;
  releaseTitle: string;
   sizeBytes: number;
  grabbedAt: string;
}

export async function fetchBooks(): Promise<Book[]> {
  const response = await fetch("/api/books")
  if(!response.ok) {
    throw new Error(`Loading books failed: ${response.status} ${response.statusText}`)
  }
  return (await response.json()) as Book[];
}

export async function searchBooks(query: string): Promise<BookSearchResult[]> {
  const response = await fetch(`/api/books/search?q=${encodeURIComponent(query)}`);
  if (!response.ok) {
    const message = (await response.text()).trim();
    throw new Error(
      message || `Searching books failed: ${response.status} ${response.statusText}`,
    );
  }
  return (await response.json()) as BookSearchResult[];
}

export async function addBook(hardcoverId: number): Promise<AddBookResult> {
  const requestBody: AddBookRequest = { hardcoverId: hardcoverId };
  const response = await fetch("/api/books", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(requestBody),
  });
  if (response.status === 409) {
    return "already-in-library";
  }
  if (!response.ok) {
    const message = (await response.text()).trim();
    throw new Error(`Adding book failed: ${message || response.statusText}`);
  }
  return "added";
}

export async function fetchBookDownloads(): Promise<BookDownload[]> {
  const response = await fetch("/api/book-downloads")
  if(!response.ok) {
    throw new Error(`Loading book downloads failed: ${response.status} ${response.statusText}`)
  }
  return (await response.json()) as BookDownload[]
}

export async function grabBook(hardcoverId: number): Promise<BookDownload>{
  const response = await fetch(
    `/api/books/${hardcoverId}/grab`,
    {
      method: "POST",
    }
  )
  if(!response.ok) {
    const message = (await response.text()).trim();
    throw new Error(message ||`Grab failed: ${response.status} ${response.statusText}`)
  }
  return (await response.json()) as BookDownload;
}
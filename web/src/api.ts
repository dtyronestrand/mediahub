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

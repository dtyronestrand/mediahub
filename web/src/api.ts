export interface MovieFile {
    path: string;
    quality: string;
    sizeBytes: number;
    importedAt: string
}

export interface Movie {
    tmdbId: number;
    title: string;
    year: number;
    addedOn: string;
    monitored: boolean;
    file: MovieFile | null;
}

export interface SearchResult {
    tmdbId: number;
    title: string;
    year: number;
    inLibrary: boolean;
}

export async function searchMovies(query: string): Promise<SearchResult[]> {
    const response = await fetch(`/api/search?q=${encodeURIComponent(query)}`)
    if (!response.ok) {
        throw new Error(`Searching failed: ${response.status} ${response.statusText}`)
    }
    return (await response.json()) as SearchResult[]
}
export async function fetchMovies(): Promise<Movie[]> {
    const response = await fetch('/api/movies')
    if (!response.ok) {
        throw new Error(`Loading movies failed: ${response.status} ${response.statusText}`)
    }
return (await response.json()) as Movie[]
}
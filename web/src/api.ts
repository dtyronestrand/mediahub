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

export async function fetchMovies(): Promise<Movie[]> {
    const response = await fetch('/api/movies')
    if (!response.ok) {
        throw new Error(`Loading movies failed: ${response.status} ${response.statusText}`)
    }
return (await response.json()) as Movie[]
}
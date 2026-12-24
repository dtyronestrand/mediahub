<template>
  <h1>Movies</h1>
  <TitleSearch
    placeholder="Search for a movie..."
    :search="searchMovies"
    :result-id="(result) => result.tmdbId"
    :add="addMovie"
    @added="loadMovies"
    />
    <Loader v-if="loading && movies.length === 0"/>

    <p v-else-if="error" class="status-line is-error">Library not loaded: {{ error }}</p>
    <p v-else-if="movies.length === 0" class="status-line">No movies in library</p>
    <MoviesTable v-else :movies="movies"/>
    <DownloadPanel :load="fetchDownloads" @finished="loadMovies"/>
</template>

<script setup lang="ts">
import { onMounted, ref } from "vue";
import { fetchDownloads, fetchMovies, searchMovies, addMovie} from "@/api";
import type { Movie } from "@/api";
import MoviesTable from "@/components/MoviesTable.vue";
import TitleSearch from "@/components/TitleSearch.vue";
import DownloadPanel from "@/components/DownloadPanel.vue";
import Loader from "@/components/Loader.vue";


const loading = ref(false);
const movies = ref<Movie[]>([]);
const error = ref<string | null>(null);

async function loadMovies() {
  loading.value = true;
  error.value = null;
  try {
    movies.value = await fetchMovies();
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err);
  } finally {
    loading.value = false;
  }
}

onMounted(loadMovies);
</script>

<style scoped>

</style>
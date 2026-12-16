<script setup lang="ts">
import { onMounted, ref } from "vue";
import { fetchMovies } from "@/api";
import type { Movie } from "@/api";
import Loader from "@/components/Loader.vue";
import MovieSearch from "@/components/MovieSearch.vue";
import MoviesTable from "@/components/MoviesTable.vue";
import DownloadPanel from "@/components/DownloadPanel.vue";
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

<template>
  <Loader v-if="loading && movies.length === 0" />
  <p v-else-if="error">Couldn't load library: {{ error }}</p>
  <p v-else-if="movies.length === 0">No movies yet</p>
  <MoviesTable v-else :movies="movies" />
  <MovieSearch @added="loadMovies" />
  <DownloadPanel @finished="loadMovies" />
</template>

<style scoped></style>

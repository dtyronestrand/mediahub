<script setup lang="ts">
import { onMounted, ref } from "vue";
import { fetchMovies, fetchShows, addMovie, addShow, searchMovies, searchShows } from "@/api";
import type { Movie, Show } from "@/api";
import Loader from "@/components/Loader.vue";
import TitleSearch from "@/components/TitleSearch.vue";
import MoviesTable from "@/components/MoviesTable.vue";
import ShowsTable from "@/components/ShowsTable.vue";
import DownloadPanel from "@/components/DownloadPanel.vue";
import ShowDetail from "@/components/ShowDetail.vue";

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

const showsLoading = ref(false);
const shows = ref<Show[]>([]);
const showsError = ref<string | null>(null);

async function loadShows() {
  showsLoading.value = true;
  showsError.value = null;
  try {
    shows.value = await fetchShows();
  } catch (err) {
    showsError.value = err instanceof Error ? err.message : String(err);
  } finally {
    showsLoading.value = false;
  }
}

const selectedShowId = ref<number | null>(null);

onMounted(loadMovies);
onMounted(loadShows);
</script>

<template>
  <Loader v-if="loading && movies.length === 0" />
  <p v-else-if="error">Couldn't load library: {{ error }}</p>
  <p v-else-if="movies.length === 0">No movies yet</p>
  <MoviesTable v-else :movies="movies" />
  <TitleSearch 
    placeholder="Search for a movie..."
    :search="searchMovies"
    :add="addMovie"
    @added="loadMovies"
  />
  <DownloadPanel @finished="loadMovies" />
  <h2>TV</h2>
  <Loader v-if="showsLoading && shows.length === 0"/>
  <p v-else-if="showsError">Couldn't load shows: {{ showsError }}</p>
  <p v-else-if="shows.length === 0">No shows yet</p>
  <ShowsTable v-else :shows="shows" @select="selectedShowId = $event" />
  <ShowDetail v-if="selectedShowId !== null" :tmdb-id="selectedShowId" @close="selectedShowId = null"/>
  <TitleSearch 
    placeholder="Search for a show..."
    :search="searchShows"
    :add="addShow"
    @added="loadShows"
  />
</template>

<style scoped></style>

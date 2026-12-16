<script setup lang="ts">
import { onMounted,ref } from 'vue'
import { fetchMovies } from '@/api'
import type { Movie } from '@/api'
import Loader from '@/components/Loader.vue'
import MovieSearch from '@/components/MovieSearch.vue'
import MoviesTable from '@/components/MoviesTable.vue'
const loading = ref(false)
const movies = ref<Movie[]>([])
const error = ref<string | null>(null)
onMounted(async () => {
  loading.value = true
  try {
    const res = await fetchMovies()
    movies.value = res
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
  } finally {
    loading.value = false

  }
  
})
</script>

<template>
  
<Loader v-if="loading" />
<p v-else-if="error">Couldn't load library: {{ error }}</p>
<p v-else-if="movies.length === 0">No movies yet</p>  
<MoviesTable v-else :movies="movies" />
<MovieSearch />
</template>

<style scoped></style>

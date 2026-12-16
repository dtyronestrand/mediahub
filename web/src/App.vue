<script setup lang="ts">
import { onMounted,ref } from 'vue'
import { fetchMovies } from '@/api'
import type { Movie } from '@/api'
import Loader from '@/components/Loader.vue'
import MoviesTable from '@/components/MoviesTable.vue'
const loading = ref(false)
const movies = ref<Movie[]>([])
const error = ref<unknown>(null)
onMounted(async () => {
  loading.value = true
  try {
    const res = await fetchMovies()
    movies.value = res
  } catch (err) {
    error.value = err
  } finally {
    loading.value = false

  }
  
})
</script>

<template>
<template v-if="loading">
  <Loader />
</template>
<template v-if="movies">
<MoviesTable :movies="movies" />
</template>
<template v-if="error">
  <p>Error: {{ error }}</p>
</template>
<template v-if="!movies">
  <p>No movies yet</p>
</template>
</template>

<style scoped></style>

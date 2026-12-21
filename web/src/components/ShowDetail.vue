<template>
   <section class="show-detail">
    <button type="button" @click="emit('close')">
        <X/>
    </button>
<Loader v-if="loading"/>
<p v-else-if="error">Couldn't load show: {{ error }}</p>
<template v-else-if="show">
    <h3>{{ show.title }} ({{ show.year }})</h3>
    <p v-if="show.seasons.length === 0">No episodes yet</p>
    <ul v-else>
        <li v-for="season in show.seasons" :key="season.seasonNumber">
            {{ seasonLabel(season.seasonNumber) }}:
            {{ onDiskCount(season) }} of {{ season.episodes.length}} on disk }}
        </li>
    </ul>
</template>
</section>
</template>

<script setup lang="ts">
import {ref, watch} from "vue";
import {fetchShow} from "@/api";
import type {Season, ShowDetail} from "@/api";
import {X} from 'lucide-vue-next';
import Loader from "./Loader.vue";

const props = defineProps<{
    tmdbId: number;
}>();

const emit = defineEmits<{
    close: [];  
}>();

const show = ref<ShowDetail | null>(null);
const loading = ref(false);
const error = ref<string | null>(null);

async function loadShow(tmdbId: number) {
    loading.value = true;
    error.value = null;
    try {
        show.value = await fetchShow(tmdbId);
    } catch (err) {
        show.value = null;
        error.value = err instanceof Error ? err.message : String(err);
    } finally {
        loading.value = false;
    }
}

watch(() => props.tmdbId, loadShow, { immediate: true });

function seasonLabel(seasonNumber: number): string {
    return seasonNumber === 0 ? "Specials" : `Season ${seasonNumber}`;
}

function onDiskCount(season: Season): number {
    return season.episodes.filter((episodes) => episodes.file !== null).length;
}

</script>

<style scoped>
.show-detail {
    color: var(--ink);
    padding: var(--space-4);
}

</style>
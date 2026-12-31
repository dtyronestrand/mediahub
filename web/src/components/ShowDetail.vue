<template>
  <section class="show-detail" aria-labelledby="show-detail-title">
    <div class="detail-head">
      <div class="lcars-text-bar">
        <h2 id="show-detail-title">{{ show ? `${show.title} (${show.year})` : "Show detail" }}</h2>
      </div>
      <button type="button" class="close-button" @click="emit('close')">Close</button>
    </div>
    <Loader v-if="loading && show === null" />
    <p v-else-if="error" class="status-line is-error">Show not loaded: {{ error }}</p>
    <template v-else-if="show">
      <p v-if="show.seasons.length === 0" class="status-line">No episodes yet</p>
      <ul v-else class="lcars-list">
        <li
          v-for="season in show.seasons"
          :key="season.seasonNumber"
          :class="isComplete(season) ? 'bullet-lawn' : 'bullet-tangerine'"
        >
        <details>
            <summary>{{ seasonLine(season) }}</summary>
            <SeasonEpisodes
              :show-tmdb-id="show.tmdbId"
              :episodes="season.episodes"
              :season-number="season.seasonNumber"
              @grabbed="emit('grabbed')"
            />
        </details>
        </li>
      </ul>
    </template>
  </section>
</template>

<script setup lang="ts">
import { onUnmounted, ref, watch } from "vue";
import { fetchShow } from "@/api";
import type { Season, ShowDetail } from "@/api";
import Loader from "./Loader.vue";
import SeasonEpisodes from "./SeasonEpisodes.vue";
const props = defineProps<{
    tmdbId: number;
    refreshKey?: number;
}>();

const emit = defineEmits<{
    close: [];
    grabbed: [];
}>();

const show = ref<ShowDetail | null>(null);
const loading = ref(false);
const error = ref<string | null>(null);
let activeController: AbortController | null = null;
let latestRequestId = 0;

async function loadShow(tmdbId: number) {
    activeController?.abort();
    const controller = new AbortController();
    activeController = controller;
    const requestId = ++latestRequestId;

    loading.value = true;
    error.value = null;
    try {
        const fetched = await fetchShow(tmdbId, controller.signal);
        if (requestId !== latestRequestId) {
            return;
        }
        show.value = fetched;
    } catch (err) {
        if (controller.signal.aborted || requestId !== latestRequestId) {
            return;
        }
        show.value = null;
        error.value = err instanceof Error ? err.message : String(err);
    } finally {
        if (requestId === latestRequestId) {
            loading.value = false;
        }
    }
}

onUnmounted(() => {
    activeController?.abort();
});

watch(
    () => [props.tmdbId, props.refreshKey] as const, 
    ([tmdbId], previous) => {
    if (previous === undefined || previous[0] !== tmdbId) {
        show.value = null;
    }
    loadShow(tmdbId);
}, { immediate: true })

function seasonLabel(seasonNumber: number): string {
    return seasonNumber === 0 ? "Specials" : `Season ${seasonNumber}`;
}

function onDiskCount(season: Season): number {
    return season.episodes.filter((episode) => episode.file !== null).length;
}

function seasonLine(season: Season): string {
    const line = `${seasonLabel(season.seasonNumber)} • ${onDiskCount(season)} of ${season.episodes.length} on disk`;
    return isComplete(season) ? `${line}, complete` : line;
}

function isComplete(season: Season): boolean {
    return season.episodes.length > 0 && onDiskCount(season) === season.episodes.length;
}

</script>

<style scoped>
.lcars-list summary {
    cursor: pointer;
}

.lcars-list summary:focus-visible {
    outline: 3px solid var(--moonbeam);
    outline-offset: 3px;
}

.detail-head {
  display: flex;
  align-items: center;
  gap: 0.35rem;
}

.detail-head .lcars-text-bar {
  flex: 1;
  min-width: 0;
}

/* Small pill in the bar's line; black bold label at bottom right */
.close-button {
  display: flex;
  flex: none;
  align-items: flex-end;
  justify-content: flex-end;
  width: 7rem;
  height: 40px;
  padding: 0 1.1rem 0.35rem;
  border: 0;
  border-radius: var(--radius-pill);
  background-color: var(--button-color);
  color: var(--black);
  font: inherit;
  font-size: 0.875rem;
  font-weight: bold;
  line-height: 1.175;
  text-transform: uppercase;
  cursor: pointer;
}

.close-button:hover {
  filter: brightness(115%);
}

.close-button:active {
  filter: brightness(85%);
}

.close-button:focus-visible {
  outline: 3px solid var(--moonbeam);
  outline-offset: 3px;
}

/* The text bar must hold one line: clip long titles */
.detail-head h2 {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>

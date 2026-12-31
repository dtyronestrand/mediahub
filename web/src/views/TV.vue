<template>
  <h1>TV</h1>
  <TitleSearch
 placeholder="Search for a TV show..."
 :result-id="(result) => result.tmdbId"
 :search="searchShows"
 :add="addShow"
 @added="loadShows"
 />
    <Loader v-if="showsLoading && shows.length === 0"/>
    <p v-else-if="showsError" class="status-line is-error">Library not loaded: {{ showsError }}</p>
    <p v-else-if="shows.length === 0" class="status-line">No shows in library</p>
    <ShowsTable v-else :shows="shows" @select="selectedShowId = $event"/>
    <ShowDetail
      v-if="selectedShowId !== null"
      :tmdb-id="selectedShowId"
      :refresh-key="showRefreshKey"
      @close="selectedShowId = null"
      @grabbed="downloadsRefreshKey++"
    />
    <DownloadPanel
      :load="fetchEpisodeDownloads"
      label-header="Episode"
      :label="episodeLabel"
      :refresh-key="downloadsRefreshKey"
      @finished="showRefreshKey++"
    />
</template>
<script setup lang="ts">
import { onMounted, ref} from "vue";
import { fetchShows, searchShows, addShow, fetchEpisodeDownloads } from "@/api";
import type { EpisodeDownload, Show } from "@/api";
import {formatEpisodeCode} from "@/format";
import TitleSearch from "@/components/TitleSearch.vue";
import ShowsTable from "@/components/ShowsTable.vue";
import ShowDetail from "@/components/ShowDetail.vue";
import DownloadPanel from "@/components/DownloadPanel.vue";
import Loader from "@/components/Loader.vue";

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
const showRefreshKey = ref(0);
const downloadsRefreshKey = ref(0);
function episodeLabel(download: EpisodeDownload): string {
    return formatEpisodeCode(download.seasonNumber, download.episodeNumber);
}

onMounted(loadShows);
</script>

<style scoped>

</style>
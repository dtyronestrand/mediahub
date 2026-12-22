<template>
    <div class="lcars-table-wrapper">
        <table class="lcars-table">
            <thead>
                <tr>
                    <th>Episode</th>
                    <th>Title</th>
                    <th>Aired</th>
                    <th>Status</th>
                    <th>Quality</th>
                    <th>Action</th>
                </tr>
            </thead>
            <tbody>
                <tr v-for="episode in episodes" :key="episode.episodeNumber">
                <td>{{ episodeCode(episode) }}</td>
                <td>{{ episode.title }}</td>
                <td>{{ episode.airDate || "---"}}</td>
                <td>
                    <span class="status-pill" :class="statusClass(episode)">
                        {{ statusText(episode) }}
                    </span>
                </td>
                <td>{{ episode.file ? episode.file.quality : "---" }}</td>
                <td><span v-if="grabResults[episode.episodeNumber]" :class="{'grab-error': grabResults[episode.episodeNumber]?.failed}"">{{ grabResults[episode.episodeNumber]?.message }}</span><button v-else-if="canGrab(episode)" type="button" class="row-action" :disabled="grabbingEpisode !== null" @click="grab(episode)">{{ grabbingEpisode === episode.episodeNumber ? "Grabbing..." : "Grab" }}</button></td>
                </tr>
            </tbody>
        </table>

    </div>
</template>

<script setup lang="ts">
import {ref} from "vue";
import {grabEpisode} from "@/api";
import type {Episode} from "@/api";

const props = defineProps<{
    showTmdbId: number;
    seasonNumber: number;
    episodes: Episode[];
}>();

const grabbingEpisode = ref<number | null>(null);

interface GrabResult {
    message: string;
    failed: boolean;
}

const grabResults = ref<Record<number, GrabResult>>({});

function canGrab(episode: Episode): boolean {
    return episode.file === null && episode.monitored;
}

async function grab(episode: Episode) {
    grabbingEpisode.value = episode.episodeNumber;
    try {
        const download = await grabEpisode(props.showTmdbId, props.seasonNumber, episode.episodeNumber);
        grabResults.value[episode.episodeNumber] = {message: `Sent: ${download.quality}`, failed: false};
    }catch (err) {
        const message = err instanceof Error ? err.message : String(err);
        grabResults.value[episode.episodeNumber] = {message, failed: true};
    }finally {
        grabbingEpisode.value = null;
    }
}
function twoDigits(value: number): string {
    return String(value).padStart(2, "0");
}

function episodeCode(episode: Episode): string {
    return `S${twoDigits(props.seasonNumber)}E${twoDigits(episode.episodeNumber)}`;
}

function statusText(episode: Episode): string {
    if (episode.file !== null) {
        return "On disk";
    }
    return episode.monitored ? "Missing" : "Not monitored"
}

function statusClass(episode: Episode): string {
    if (episode.file !== null) {
        return "is-ok";
    }
    return episode.monitored ? "is-attention" : "is-idle";
}
</script>

<style scoped>
.grab-error {
    color: var(--tangerine);
}
</style>
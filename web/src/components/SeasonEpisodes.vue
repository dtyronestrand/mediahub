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
                <td>
                    <div class="action-cell">
                        <span
                            v-if="grabResults[episode.episodeNumber]"
                            :class="{ 'grab-error': grabResults[episode.episodeNumber]?.failed }"
                        >
                            {{ grabResults[episode.episodeNumber]?.message }}
                        </span>
                        <button
                            v-if="canGrab(episode) && (!grabResults[episode.episodeNumber] || grabResults[episode.episodeNumber]?.failed)"
                            type="button"
                            class="row-action"
                            :disabled="grabbingEpisode !== null"
                            @click="grab(episode)"
                        >
                            {{ actionLabel(episode) }}
                        </button>
                    </div>
                </td>
                </tr>
            </tbody>
        </table>

    </div>
</template>

<script setup lang="ts">
import { ref, watch } from "vue";
import { grabEpisode } from "@/api";
import type { Episode } from "@/api";

const props = defineProps<{
    showTmdbId: number;
    seasonNumber: number;
    episodes: Episode[];
}>();

const emit = defineEmits<{
    grabbed: [];
}>();

const grabbingEpisode = ref<number | null>(null);

interface GrabResult {
    message: string;
    failed: boolean;
}

const grabResults = ref<Record<number, GrabResult>>({});

watch(
    () => [props.showTmdbId, props.seasonNumber] as const,
    () => {
        grabResults.value = {};
        grabbingEpisode.value = null;
    },
);

watch(
    () => props.episodes.map((episode) => `${episode.episodeNumber}:${episode.file?.path ?? ""}`).join("|"),
    () => {
        for (const episode of props.episodes) {
            const result = grabResults.value[episode.episodeNumber];
            if (result && !result.failed) {
                delete grabResults.value[episode.episodeNumber];
            }
        }
    },
);

function canGrab(episode: Episode): boolean {
    return episode.monitored;
}

function actionLabel(episode: Episode): string {
    if (grabbingEpisode.value === episode.episodeNumber) {
        return "Grabbing...";
    }
    if (grabResults.value[episode.episodeNumber]?.failed) {
        return "Retry";
    }
    return episode.file !== null ? "Upgrade" : "Grab";
}

async function grab(episode: Episode) {
    grabbingEpisode.value = episode.episodeNumber;
    delete grabResults.value[episode.episodeNumber];
    try {
        const download = await grabEpisode(props.showTmdbId, props.seasonNumber, episode.episodeNumber);
        grabResults.value[episode.episodeNumber] = { message: `Sent: ${download.quality}`, failed: false };
        emit("grabbed");
    } catch (err) {
        const message = err instanceof Error ? err.message : String(err);
        grabResults.value[episode.episodeNumber] = { message, failed: true };
    } finally {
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
.action-cell {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    flex-wrap: wrap;
}

.grab-error {
    color: var(--tangerine);
}
</style>
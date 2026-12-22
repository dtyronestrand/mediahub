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
                </tr>
            </tbody>
        </table>

    </div>
</template>

<script setup lang="ts">
import type {Episode} from "@/api";

const props = defineProps<{
    seasonNumber: number;
    episodes: Episode[];
}>();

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

</style>
<template>
    <div class="movies-table-wrapper">
        <table class="movies-table">
            <thead>
                <tr v-for="headerGroup in table.getHeaderGroups()" :key="headerGroup.id">
                    <th
                        v-for="header in headerGroup.headers"
                        :key="header.id"
                        :colspan="header.colSpan"
                        class="lc-caption"
                    >
                        <FlexRender v-if="!header.isPlaceholder" :header="header" />
                    </th>
                </tr>
            </thead>
            <tbody>
                <tr v-for="row in table.getRowModel().rows" :key="row.id">
                    <td v-for="cell in row.getAllCells()" :key="cell.id" class="lc-data">
                        <FlexRender :cell="cell" />
                    </td>
                </tr>
            </tbody>
        </table>
    </div>
</template>

<script setup lang="ts">
import { computed, h } from 'vue'
import {
    FlexRender,
    createColumnHelper,
    tableFeatures,
    useTable,
} from '@tanstack/vue-table'
import type { Movie } from '@/api'
import { formatSize } from '@/format'

const props = defineProps<{
    movies: Movie[]
}>()


const features = tableFeatures({})
const columnHelper = createColumnHelper<typeof features, Movie>()

const columns = columnHelper.columns([
    columnHelper.accessor('title', {
        header: 'Title',
        cell: (info) => `${info.getValue()} ($(info.row.original.year))`,
    }),
    columnHelper.accessor((row) => (row.file === null ? 'Missing' : 'On Disk'), {
        id: 'status',
        header: 'Status',
        cell: (info) => {
            const status = info.getValue()
            const isOnDisk = status === 'On Disk'
            return h(
                'span',
                {
                    class: [
                        'status-badge',
                        'lc-caption',
                        isOnDisk ? 'status-on-disk' : 'status-missing',
                    ],
                },
                status,
            )
        },
    }),
    columnHelper.accessor((row) => row.file?.quality ?? null, {
        id: 'quality',
        header: 'Quality',
        cell: (info) => info.getValue() ?? '---',
    }),
    columnHelper.accessor((row) => row.file?.sizeBytes ?? null, {
        id: 'size',
        header: 'Size',
        cell: (info) => {
            const sizeBytes = info.getValue()
            return sizeBytes === null ? '---' : formatSize(sizeBytes)
        },
    }),
])

const table = useTable({
    features,
    data: computed(() => props.movies),
    columns,
    getRowId: (row: Movie) => String(row.tmdbId),
})
</script>

<style scoped>
.movies-table-wrapper {
    width: 100%;
    overflow-x: auto;
}

.movies-table {
    width: 100%;
    border-collapse: separate;
    border-spacing: var(--space-1);
    background: var(--ground);
}

.movies-table th {
    background: var(--nav-c);
    color: var(--ink-on-color);
    text-transform: uppercase;
    text-align: left;
    padding: var(--space-2) var(--space-3);
}

.movies-table th:first-child {
    border-radius: var(--radius-pill) 0 0 var(--radius-pill);
    padding-left: var(--space-6);
}

.movies-table th:last-child {
    border-radius: 0 var(--radius-pill) var(--radius-pill) 0;
    padding-right: var(--space-6);
}

.movies-table td {
    background: var(--surface-100);
    color: var(--ink);
    height: var(--row-height);
    padding: 0 var(--space-3);
    font-variant-numeric: tabular-nums;
}

.movies-table tbody tr:hover td {
    background: var(--surface-200);
}

.movies-table :deep(.status-badge) {
    display: inline-block;
    padding: 3px var(--space-3);
    border-radius: var(--radius-pill);
    color: var(--ink-on-color);
    text-transform: uppercase;
}

.movies-table :deep(.status-on-disk) {
    background: var(--signal-ok);
}

.movies-table :deep(.status-missing) {
    background: var(--signal-danger);
}
</style>
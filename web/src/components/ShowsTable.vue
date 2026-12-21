<template>
    <div class="show-table-wrapper">
<table class="show-table">
    <thead>
        <tr v-for="headerGroup in table.getHeaderGroups()"
            :key="headerGroup.id">
            <th v-for="header in headerGroup.headers"
                :key="header.id"
                :colspan="header.colSpan">
                <FlexRender :render="header.column.columnDef.header" :props="header.getContext()" />
            </th>
        </tr>
    </thead>
    <tbody>
        <tr v-for="row in table.getRowModel().rows"
            :key="row.id">
            <td v-for="cell in row.getAllCells()"
                :key="cell.id">
                <FlexRender :render="cell.column.columnDef.cell" :props="cell.getContext()" />
            </td>
        </tr>
    </tbody>
    </table>
    </div>
</template>

<script setup lang="ts">
import type { Show } from "@/api";
import { computed, h } from "vue";
import {
  FlexRender,
  createColumnHelper,
  tableFeatures,
  useTable,
} from "@tanstack/vue-table";

const props = defineProps<{
  shows: Show[];
}>();

const emit = defineEmits<{
    select: [tmdbId: number];
}>();

const features = tableFeatures({});
const columnHelper = createColumnHelper<typeof features, Show>();

const columns = columnHelper.columns([
    columnHelper.accessor("title", {
        header: "Title",
        cell: (info) => {
            const show = info.row.original;
            return h(
            "button",
            {
                type:"button",
                class: "show-title-button",
                onClick: () => emit("select", show.tmdbId),
            },
            `${info.getValue()} (${info.row.original.year})`,
            );
        },
    }),
    columnHelper.accessor((row) => row.monitored ? "Yes" : "No", {
        id: "monitored",
        header: "Monitored",
        cell: (info) => {
            const monitored = info.getValue();
            const isMonitored = monitored === "Yes";
            return h(
                "span",
                {
                    class: [
                        "monitored-badge",
                        "lc-caption",
                        isMonitored ? "status-monitored" : "status-unmonitored",
                    ],
                },
                monitored,
            );
        },
    }),
])

const table = useTable({
  features,
  data: computed(() => props.shows),
  columns,
  getRowId: (row: Show) => String(row.tmdbId),
});
</script>

<style scoped>
.show-table-wrapper {
  width: 100%;
  overflow-x: auto;
}

.show-table {
  width: 100%;
  border-collapse: separate;
  border-spacing: var(--space-1);
  background: var(--ground);
}

.show-table th {
  background: var(--nav-c);
  color: var(--ink-on-color);
  text-transform: uppercase;
  text-align: left;
  padding: var(--space-2) var(--space-3);
}

.show-table th:first-child {
  border-radius: var(--radius-pill) 0 0 var(--radius-pill);
  padding-left: var(--space-6);
}

.show-table th:last-child {
  border-radius: 0 var(--radius-pill) var(--radius-pill) 0;
  padding-right: var(--space-6);
}

.show-table td {
  background: var(--surface-100);
  color: var(--ink);
  height: var(--row-height);
  padding: 0 var(--space-3);
  font-variant-numeric: tabular-nums;
}

.show-table tbody tr:hover td {
  background: var(--surface-200);
}

.show-table :deep(.monitored-badge) {
  display: inline-block;
  padding: 3px var(--space-3);
  border-radius: var(--radius-pill);
  color: var(--ink-on-color);
  text-transform: uppercase;
}

.show-table :deep(.status-monitored) {
  background: var(--signal-ok);
}

.show-table :deep(.status-unmonitored) {
  background: var(--signal-danger);
}

.show-table :deep(.show-title-button) {
  background: none;
  border: 0;
  color: inherit;
  font: inherit;
  text-align: left;
  padding: 0;
  cursor: pointer;
}

.show-table :deep(.show-title-button:hover) {
  text-decoration: underline;
}

.show-table :deep(.show-title-button:focus-visible) {
  outline: 2px solid var(--focus);
  outline-offset: 2px;
}


</style>
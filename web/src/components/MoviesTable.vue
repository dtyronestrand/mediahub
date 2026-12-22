<template>
  <div class="lcars-table-wrapper">
    <table class="lcars-table">
      <thead>
        <tr
          v-for="headerGroup in table.getHeaderGroups()"
          :key="headerGroup.id"
        >
          <th
            v-for="header in headerGroup.headers"
            :key="header.id"
            :colspan="header.colSpan"
          >
            <FlexRender v-if="!header.isPlaceholder" :header="header" />
          </th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="row in table.getRowModel().rows" :key="row.id">
          <td v-for="cell in row.getAllCells()" :key="cell.id">
            <FlexRender :cell="cell" />
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup lang="ts">
import { computed, h } from "vue";
import {
  FlexRender,
  createColumnHelper,
  tableFeatures,
  useTable,
} from "@tanstack/vue-table";
import type { Movie } from "@/api";
import { formatSize } from "@/format";

const props = defineProps<{
  movies: Movie[];
}>();

const features = tableFeatures({});
const columnHelper = createColumnHelper<typeof features, Movie>();

const columns = columnHelper.columns([
  columnHelper.accessor("title", {
    header: "Title",
    cell: (info) => `${info.getValue()} (${info.row.original.year})`,
  }),
  columnHelper.accessor((row) => (row.file === null ? "Missing" : "On Disk"), {
    id: "status",
    header: "Status",
    cell: (info) => {
      const status = info.getValue();
      const isOnDisk = status === "On Disk";
      return h(
        "span",
        {
          class: ["status-pill", isOnDisk ? "is-ok" : "is-attention"],
        },
        status,
      );
    },
  }),
  columnHelper.accessor((row) => row.file?.quality ?? null, {
    id: "quality",
    header: "Quality",
    cell: (info) => info.getValue() ?? "---",
  }),
  columnHelper.accessor((row) => row.file?.sizeBytes ?? null, {
    id: "size",
    header: "Size",
    cell: (info) => {
      const sizeBytes = info.getValue();
      return sizeBytes === null ? "---" : formatSize(sizeBytes);
    },
  }),
]);

const table = useTable({
  features,
  data: computed(() => props.movies),
  columns,
  getRowId: (row: Movie) => String(row.tmdbId),
});
</script>

<template>
  <div class="lcars-table-wrapper">
    <table class="lcars-table">
      <thead>
        <tr v-for="headerGroup in table.getHeaderGroups()" :key="headerGroup.id">
          <th v-for="header in headerGroup.headers" :key="header.id" :colspan="header.colSpan">
            <FlexRender :render="header.column.columnDef.header" :props="header.getContext()" />
          </th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="row in table.getRowModel().rows" :key="row.id">
          <td v-for="cell in row.getAllCells()" :key="cell.id">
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
          type: "button",
          class: "row-action",
          onClick: () => emit("select", show.tmdbId),
        },
        `${info.getValue()} (${show.year})`,
      );
    },
  }),
  columnHelper.accessor((row) => (row.monitored ? "Monitored" : "Not monitored"), {
    id: "monitored",
    header: "Monitored",
    cell: (info) =>
      h(
        "span",
        { class: ["status-pill", info.row.original.monitored ? "is-ok" : "is-idle"] },
        info.row.original.monitored ? "Yes" : "No",
      ),
  }),
]);

const table = useTable({
  features,
  data: computed(() => props.shows),
  columns,
  getRowId: (row: Show) => String(row.tmdbId),
});
</script>

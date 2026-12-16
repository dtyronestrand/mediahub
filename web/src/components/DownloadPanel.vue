<template>
  <h1>Downloads</h1>
  <Loader v-if="!loadedOnce" />
  <template v-else>

      <p v-if="error">Couldn't refresh downloads: {{ error }}</p>
      <p v-if="downloads.length === 0 && !error">Nothing downloading.</p>
      <div v-else-if="downloads.length > 0" class="downloads-table-wrapper">
          <table class="downloads-table">
              <thead>
                  <tr
                  v-for="headerGroup in table.getHeaderGroups()"
          :key="headerGroup.id"
        >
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
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from "vue";
import {
  FlexRender,
  createColumnHelper,
  tableFeatures,
  useTable,
} from "@tanstack/vue-table";
import { fetchDownloads, type Download } from "@/api";
import { formatSize } from "@/format";
import Loader from "./Loader.vue";

const emit = defineEmits<{
    finished: []
}>();

const downloads = ref<Download[]>([]);
const error = ref<string | null>(null);
const loadedOnce = ref(false);
let timerId: ReturnType<typeof setInterval> | undefined = undefined;
let requestInFlight = false;

const features = tableFeatures({});
const columnHelper = createColumnHelper<typeof features, Download>();

const columns = columnHelper.columns([
  columnHelper.accessor("releaseTitle", {
    header: "Release Title",
    cell: (info) => info.getValue(),
  }),
  columnHelper.accessor("quality", {
    header: "Quality",
    cell: (info) => info.getValue(),
  }),
  columnHelper.accessor("sizeBytes", {
    header: "Size",
    cell: (info) => formatSize(info.getValue()),
  }),
  columnHelper.accessor("grabbedAt", {
    header: "Grabbed",
    cell: (info) => new Date(info.getValue()).toLocaleString(),
  }),
]);

const table = useTable({
  features,
  data: computed(() => downloads.value),
  columns,
  getRowId: (row: Download) => String(row.id),
});

async function loadDownloads() {
  if (requestInFlight) {
    return;
  }
  requestInFlight = true;
  try {
    const latest: Download[] = await fetchDownloads();
    const latestIds: Set<number> = new Set(latest.map((download) => download.id));
        const someFinished: boolean = downloads.value.some( (download) => !latestIds.has(download.id),);

    downloads.value = latest;
    error.value = null;
    if (someFinished) {
        emit("finished");
    }
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err);
  } finally {
    requestInFlight = false;
    loadedOnce.value = true;
  }
}

onMounted(() => {
  loadDownloads();
  timerId = setInterval(loadDownloads, 5000);
});

onUnmounted(() => {
  clearInterval(timerId);
});
</script>

<style scoped>
h1, p {
  padding: 0 1rem;
}
.downloads-table-wrapper {
  width: 100%;
  overflow-x: auto;
}

.downloads-table {
  width: 100%;
  border-collapse: separate;
  border-spacing: var(--space-1);
  background: var(--ground);
}

.downloads-table th {
  background: var(--nav-c);
  color: var(--ink-on-color);
  text-transform: uppercase;
  text-align: left;
  padding: var(--space-2) var(--space-3);
}

.downloads-table th:first-child {
  border-radius: var(--radius-pill) 0 0 var(--radius-pill);
  padding-left: var(--space-6);
}

.downloads-table th:last-child {
  border-radius: 0 var(--radius-pill) var(--radius-pill) 0;
  padding-right: var(--space-6);
}

.downloads-table td {
  background: var(--surface-100);
  color: var(--ink);
  height: var(--row-height);
  padding: 0 var(--space-3);
  font-variant-numeric: tabular-nums;
}

.downloads-table tbody tr:hover td {
  background: var(--surface-200);
}
</style>
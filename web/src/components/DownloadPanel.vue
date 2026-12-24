<template>
  <!-- Polling runs while hidden; the panel appears only while something is downloading. -->
  <section v-if="downloads.length > 0" class="downloads" aria-labelledby="downloads-title">
    <div class="lcars-text-bar">
      <h2 id="downloads-title">Downloads</h2>
    </div>
    <p v-if="error" class="status-line is-error">Downloads not refreshed: {{ error }}</p>
    <div class="lcars-table-wrapper">
        <table class="lcars-table">
          <thead>
            <tr v-for="headerGroup in table.getHeaderGroups()" :key="headerGroup.id">
              <th v-for="header in headerGroup.headers" :key="header.id" :colspan="header.colSpan">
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
  </section>
</template>

<script setup lang="ts" generic="T extends DownloadRow">
import { computed, onMounted, onUnmounted, ref, type Ref } from "vue";
import {
  FlexRender,
  createColumnHelper,
  tableFeatures,
  useTable,
} from "@tanstack/vue-table";
import type {DownloadRow} from "@/api";
import { formatSize } from "@/format";

const props = defineProps<{
  load: ()=> Promise<T[]>;
  labelHeader?: string;
  label?: (download: T) => string;
  hideQuality?: boolean;
}>();

const emit = defineEmits<{
    finished: []
}>();

const downloads = ref<T[]>([]) as Ref<T[]>

const error = ref<string | null>(null);
let timerId: ReturnType<typeof setInterval> | undefined = undefined;
let requestInFlight = false;

const features = tableFeatures({});
const columnHelper = createColumnHelper<typeof features, T>();

const qualityColumns = props.hideQuality ? [] : columnHelper.columns([
  columnHelper.accessor((row) => row.quality, {
    header: "Quality",
    cell: (info) => info.getValue() ?? "---",
  }),
]);
const sharedColumns =columnHelper.columns([
  columnHelper.accessor((row) => row.releaseTitle, {
    header: "Release Title",
    cell: (info) => info.getValue(),
  }),
  ...qualityColumns,
  columnHelper.accessor((row)=>row.sizeBytes, {
    header: "Size",
    cell: (info) => formatSize(info.getValue()),
  }),
  columnHelper.accessor((row)=>row.grabbedAt, {
    header: "Grabbed",
    cell: (info) => new Date(info.getValue()).toLocaleString(),
  }),
]);
const label =props.label;
const columns = label
? columnHelper.columns([
  columnHelper.accessor((row)=>label(row), {
    id: "label",
    header: props.labelHeader ?? "Item",
    cell: (info) => info.getValue(),
  }),
  ...sharedColumns,
])
: columnHelper.columns(sharedColumns);

const table = useTable({
  features,
  data: computed(() => downloads.value),
  columns,
  getRowId: (row: T) => String(row.id),
});

async function loadDownloads() {
  if (requestInFlight) {
    return;
  }
  requestInFlight = true;
  try {
    const latest: T[] = await props.load();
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

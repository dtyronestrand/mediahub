<template>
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
</template>

<script setup lang="ts">
import { grabBook } from "@/api";
import type { Book } from "@/api";
import { computed, h, ref } from "vue";
import {
    FlexRender,
    createColumnHelper,
    tableFeatures,
    useTable,
} from "@tanstack/vue-table";

const props = defineProps<{
    books: Book[];
}>();

const emit = defineEmits<{
    grabbed: [];
}>();

interface GrabResult {
    message: string;
    failed: boolean;
}

const grabbingId = ref<number | null>(null);
const grabResults = ref<Record<number, GrabResult>>({});

async function grab(book: Book) {
    grabbingId.value = book.hardcoverId;
    delete grabResults.value[book.hardcoverId];
    try {
        await grabBook(book.hardcoverId);
        grabResults.value[book.hardcoverId] = { message: "sent", failed: false };
        emit("grabbed");
    } catch (error) {
        const message = error instanceof Error ? error.message : String(error);
        grabResults.value[book.hardcoverId] = { message, failed: true };
    } finally {
        grabbingId.value = null;
    }
}

function actionCell(book: Book) {
    if (book.onDisk) {
        return "---";
    }
    const result = grabResults.value[book.hardcoverId];
    if (result && !result.failed) {
        return h("span", result.message);
    }
    const button = h(
        "button",
        {
            type: "button",
            class: "row-action",
            disabled: grabbingId.value !== null,
            onClick: () => grab(book),
        },
        grabbingId.value === book.hardcoverId
            ? "Grabbing..."
            : result?.failed
              ? "Retry"
              : "Grab",
    );
    if (result?.failed) {
        return h("div", { class: "action-cell" }, [
            h("span", { class: "grab-error" }, result.message),
            button,
        ]);
    }
    return button;
}
const features = tableFeatures({});
const columnHelper = createColumnHelper<typeof features, Book>();

const columns = columnHelper.columns([
    columnHelper.accessor("title", {
        header: "Title",
        cell: (info) => {
            const book = info.row.original;
            return book.year !== 0 ? `${info.getValue()} (${book.year})` : info.getValue();
        },
    }),
    columnHelper.accessor((row)=> row.authors.join(", "), {
        id: "authors",
        header: "Authors",
        cell: (info) => info.getValue() || "Unknown author",
    }),
    columnHelper.accessor((row) => (row.onDisk ? "On disk" : "Missing"), {
        id: "file",
        header: "File",
        cell: (info) =>{
            const book = info.row.original;
            return h(
                "span",
                {class: ["status-pill", book.onDisk? "is-ok" : "is-idle"]},
                book.onDisk ? (book.format ?? "On disk") : "Missing",
            );
        },
    }),
    columnHelper.display({
        id: "action",
        header: "Action",
        cell: (info) => actionCell(info.row.original),
    }),
]);

const table = useTable({
    features,
    data: computed(() => props.books),
    columns,
    getRowId: (row:Book) => String(row.hardcoverId),
})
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
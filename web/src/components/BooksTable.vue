<template>
    <div class="lcars-table-wrapper">
        <table class="lcars-table">
            <thead>
                <tr v-for="headerGroup in table.getHeaderGroups()" :key="headerGroup.id">
                    <th v-for="header in headerGroup.headers" :key="header.id" :colspan="header.colSpan">
                        <FlexRender :render="header.column.columnDef.header" :props="header.getContext()"/>
                    </th>
                </tr>
            </thead>
            <tbody>
                <tr v-for="row in table.getRowModel().rows" :key="row.id">
                    <td v-for="cell in row.getAllCells()" :key="cell.id">
                        <FlexRender :render="cell.column.columnDef.cell" :props="cell.getContext()"/>
                    </td>
                </tr>
            </tbody>
        </table>

    </div>
</template>

<script setup lang="ts">
import type {Book} from "@/api";
import {computed, h} from "vue";
import {
    FlexRender,
    createColumnHelper,
    tableFeatures,
    useTable,
} from "@tanstack/vue-table";

const props = defineProps<{
    books: Book[];
}>();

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
]);

const table = useTable({
    features,
    data: computed(() => props.books),
    columns,
    getRowId: (row:Book) => String(row.hardcoverId),
})
</script>

<style scoped>

</style>
<template>
    <h1>
Books
    </h1>
    <TitleSearch
        placeholder="Search for a book..."
        :search="searchBooks"
        :result-id="(result) => result.hardcoverId"
        :add="addBook"
        @added="loadBooks"
    >
    <template #details="{result}">
        <span v-if="result.authors.length > 0" class="result-authors">by {{ result.authors.join(", ") }}</span>
        <span v-if="!result.hasEbook" class="no-ebook">No ebook edition</span>
    </template>
    </TitleSearch>
    <Loader v-if="booksLoading && books.length === 0"/>
    <p v-else-if="booksError" class="status-line is-error">Library not loaded: {{ booksError }}</p>
<p v-else-if="books.length === 0" class="status-line">No books in library</p>
    <BooksTable v-else :books="books" @grabbed="downloadsRefreshKey++"/>
    <DownloadPanel
    :load="fetchBookDownloads"
    label-header="Book"
    :label="(download) => download.bookTitle"
    :refresh-key="downloadsRefreshKey"
    hide-quality
    @finished="loadBooks"
    />
</template>

<script setup lang="ts">
import {onMounted, ref} from "vue";
import {fetchBooks, searchBooks, addBook, fetchBookDownloads} from "@/api";
import type {Book} from "@/api";
import BooksTable from "@/components/BooksTable.vue";
import Loader from "@/components/Loader.vue";
import TitleSearch from "@/components/TitleSearch.vue";
import DownloadPanel from "@/components/DownloadPanel.vue";

const booksLoading = ref(false);
const books = ref<Book[]>([]);  
const booksError = ref<string | null>(null);
const downloadsRefreshKey = ref(0);

async function loadBooks() {
    booksLoading.value = true;
    booksError.value = null;
    try {
        books.value = await fetchBooks();
    } catch (err) {
        booksError.value = err instanceof Error ? err.message : String(err);
    } finally {
        booksLoading.value = false;
    }
}

onMounted(() => {
    loadBooks();
});

</script>

<style scoped>
.result-authors {
    margin-left: 0.5rem;
    color: var(--moonbeam);
}

.no-ebook {
    display: block;
    color: var(--tangerine);
    font-size: 0.8rem;
    text-transform: uppercase;
}
</style>
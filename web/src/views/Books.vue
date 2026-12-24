<template>
    <h1>
Books
    </h1>
    <Loader v-if="booksLoading && BooksTable.length === 0"/>
    <p v-else-if="booksError" class="status-line is-error">Library not loaded: {{ booksError }}</p>
<p v-else-if="books.length === 0" class="status-line">No books in library</p>
    <BooksTable v-else :books="books"/>
</template>

<script setup lang="ts">
import {onMounted, ref} from "vue";
import {fetchBooks} from "@/api";
import type {Book} from "@/api";
import BooksTable from "@/components/BooksTable.vue";
import Loader from "@/components/Loader.vue";

const booksLoading = ref(false);
const books = ref<Book[]>([]);  
const booksError = ref<string | null>(null);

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

</style>
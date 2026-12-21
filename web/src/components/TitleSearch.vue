<template>
  <div>
    <form
      class="search"
      role="search"
      :aria-busy="searching ? 'true' : undefined"
      @submit.prevent="runSearch"
    >
      <input
        v-model="query"
        class="search-input"
        type="search"
        :disabled="searching"
        autocomplete="off"
        spellcheck="false"
        :placeholder="props.placeholder"
        @keydown.esc.prevent="onEscape"
      />
      <button
        type="submit"
        class="search-button"
        :class="{ 'is-busy': searching }"
        :disabled="searching || !trimmedQuery"
      >
        Search
      </button>
    </form>
    <Loader v-if="searching" />
    <p v-else-if="error">Error: {{ error }}</p>
    <p v-else-if="results.length === 0 && searchedFor">
      No results found for "{{ searchedFor }}"
    </p>
    <ul v-else-if="results.length > 0">
      <li v-for="result in results" :key="result.tmdbId" class="search-result">
        {{ result.title }}
        <template v-if="result.year !== 0">({{ result.year }})</template>
        <span
          v-if="result.inLibrary"
          class="status-badge lc-caption status-in-library"
        >
          In Library
        </span>
        <button
          v-else
          type="button"
          @click="addResult(result)"
          :disabled="addingId !== null"
        >
          {{ addingId === result.tmdbId ? "Adding..." : "Add" }}
        </button>
      </li>
    </ul>
    <p v-if="addError">{{ addError }}</p>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import type {SearchResult } from "@/api";
import Loader from "./Loader.vue";

const props = defineProps<{
  placeholder: string;
  search: (query: string) => Promise<SearchResult[]>;
  add: (tmdbId: number) => Promise<unknown>;
}>();
const emit = defineEmits<{
  added: [];
}>();

const addingId = ref<number | null>(null);
const addError = ref<string | null>(null);
const query = ref("");
const results = ref<SearchResult[]>([]);
const searching = ref(false);
const error = ref<string | null>(null);
const searchedFor = ref<string | null>(null);

const trimmedQuery = computed(() => query.value.trim());
async function addResult(result: SearchResult) {
  addingId.value = result.tmdbId;
  addError.value = null;
  try {
    await props.add(result.tmdbId);
    result.inLibrary = true;
    emit("added");
  } catch (err) {
    addError.value = err instanceof Error ? err.message : String(err);
  } finally {
    addingId.value = null;
  }
}
async function runSearch() {
  if (searching.value || !trimmedQuery.value) {
    return;
  }

  const currentQuery = trimmedQuery.value;
  searching.value = true;
  error.value = null;

  try {
    results.value = await props.search(currentQuery);
    searchedFor.value = currentQuery;
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err);
  } finally {
    searching.value = false;
  }
}

function onEscape() {
  if (!query.value) {
    return;
  }
  query.value = "";
  results.value = [];
  searchedFor.value = null;
  error.value = null;
}
</script>

<style scoped>
.search-result {
  color: var(--ink);
}

.status-badge {
  display: inline-block;
  padding: 3px var(--space-3);
  border-radius: var(--radius-pill);
  color: var(--ink-on-color);
  text-transform: uppercase;
  margin-left: var(--space-2);
}

.status-in-library {
  background: var(--signal-ok);
}

.search {
  display: flex;
  align-items: stretch;
  gap: var(--space-1);
  width: 100%;
  min-height: var(--control-height);
  font-family: var(--font-display);
  text-transform: uppercase;
  letter-spacing: 0.6rem;
  padding: var(--space-4);
}

.search-input {
  flex: 1 1 auto;
  min-width: 0;
  margin: 0;
  padding: 0 var(--space-4);
  border: 0;
  border-block: 0.375rem solid var(--nav-a);
  border-radius: var(--radius-none);
  background: var(--surface-100);
  color: var(--ink);
  font: inherit;
  font-size: 1.25rem;
  letter-spacing: inherit;
  text-transform: inherit;
  -webkit-appearance: none;
  appearance: none;
  transition: border-color 150ms ease;
}

.search-input::placeholder {
  color: var(--ink-muted);
  opacity: 1;
}

.search-input::-webkit-search-cancel-button,
.search-input::-webkit-search-decoration {
  -webkit-appearance: none;
  appearance: none;
}

.search-input:focus {
  outline: none;
  border-color: var(--nav-c);
}

.search-input:focus-visible {
  outline: 2px solid var(--focus);
  outline-offset: 1px;
}

.search-input:disabled {
  cursor: not-allowed;
  opacity: 0.5;
}

/* Right endcap button: rounded on the right, text bottom-right */
.search-button {
  display: flex;
  flex: 0 0 auto;
  align-items: flex-end;
  justify-content: flex-end;
  min-width: 8rem;
  margin: 0;
  padding: 0 var(--space-6) 0.35rem var(--space-4);
  border: 0;
  border-radius: 0 var(--radius-pill) var(--radius-pill) 0;
  background: var(--frame);
  color: var(--ink-on-color);
  font: inherit;
  font-size: 1.125rem;
  letter-spacing: inherit;
  text-transform: inherit;
  line-height: 1;
  cursor: pointer;
  transition: background-color 150ms ease;
}

.search-button:hover:not(:disabled):not(.is-busy) {
  background: var(--nav-c);
}

.search-button:active:not(:disabled):not(.is-busy) {
  background: var(--nav-b);
}

.search-button:focus-visible {
  outline: 2px solid var(--focus);
  outline-offset: 2px;
}

.search-button:disabled:not(.is-busy) {
  cursor: not-allowed;
  background: var(--surface-300);
}

/* Busy: blinking "SCANNING" panel */
.search-button.is-busy {
  cursor: progress;
  animation: lcars-blink 1s steps(2, jump-none) infinite;
}

@keyframes lcars-blink {
  from {
    background: var(--frame);
  }
  to {
    background: var(--signal-info);
  }
}

/* Narrow screens: tighten the endcap so the field keeps room */
@media (max-width: 30rem) {
  .search-button {
    min-width: 0;
    padding-right: var(--space-4);
  }
}

@media (prefers-reduced-motion: reduce) {
  .search-input,
  .search-button {
    transition: none;
  }
  .search-button.is-busy {
    animation: none;
    background: var(--signal-info);
  }
}

/* Windows High Contrast / forced colors: keep segment edges visible */
@media (forced-colors: active) {
  .search-button {
    border: 1px solid CanvasText;
  }
}
</style>

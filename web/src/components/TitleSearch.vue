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
    <p v-else-if="error" class="message message-error">Error: {{ error }}</p>
    <p v-else-if="results.length === 0 && searchedFor" class="message">
      No results found for "{{ searchedFor }}"
    </p>
    <ul v-else-if="results.length > 0" class="search-results">
      <li v-for="result in results" :key="props.resultId(result)" class="search-result">
        <span class="result-title">
          {{ result.title }}
          <template v-if="result.year !== 0">({{ result.year }})</template>
          <slot name="details" :result="result"></slot>
        </span>
        <span v-if="result.inLibrary" class="status-badge">
          In Library
        </span>
        <button
          v-else
          type="button"
          class="add-button"
          :class="{ 'is-busy': addingId === props.resultId(result) }"
          @click="addResult(result)"
          :disabled="addingId !== null"
        >
          {{ addingId === props.resultId(result) ? "Adding..." : "Add" }}
        </button>
      </li>
    </ul>
    <p v-if="addError" class="message message-error">{{ addError }}</p>
  </div>
</template>

<script setup lang="ts" generic="T extends TitleSearchResult">
import { computed, ref } from "vue";
import type {Ref} from "vue";
import type {TitleSearchResult } from "@/api";
import Loader from "./Loader.vue";

const props = defineProps<{
  placeholder: string;
  search: (query: string) => Promise<T[]>;
  add: (id: number) => Promise<unknown>;
  resultId: (result: T) => number;
}>();
defineSlots<{
  details?(props: {result:T}): unknown;
}>();

const emit = defineEmits<{
  added: [];
}>();

const addingId = ref<number | null>(null);
const addError = ref<string | null>(null);
const query = ref("");
const results = ref([]) as Ref<T[]>;
const searching = ref(false);
const error = ref<string | null>(null);
const searchedFor = ref<string | null>(null);

const trimmedQuery = computed(() => query.value.trim());
async function addResult(result: T) {
  const id = props.resultId(result);
  addingId.value = id;
  addError.value = null;
  try {
    await props.add(id);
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
/* Nemesis Blue. Needs the design system's tokens and the Antonio font. */

/* Search bar: midnight cap, black field between evening bars, flat-side button */
.search {
  display: flex;
  align-items: stretch;
  gap: 0.35rem;
  width: 100%;
  height: var(--flatside-height);
}

.search::before {
  content: "";
  flex: 0 0 2rem;
  background-color: var(--midnight);
  border-radius: var(--radius-flatside) 0 0 var(--radius-flatside);
}

.search-input {
  flex: 1 1 auto;
  min-width: 0;
  margin: 0;
  padding: 0 0.75rem;
  border: 0;
  border-block: 0.35rem solid var(--evening);
  border-radius: 0;
  background-color: var(--black);
  color: var(--moonbeam);
  font: inherit;
  font-size: 1.25rem;
  line-height: 1.2;
  text-transform: uppercase;
  -webkit-appearance: none;
  appearance: none;
}

.search-input::placeholder {
  color: var(--font-color);
  opacity: 1;
}

.search-input::-webkit-search-cancel-button,
.search-input::-webkit-search-decoration {
  -webkit-appearance: none;
  appearance: none;
}

.search-input:focus {
  outline: 3px solid var(--moonbeam);
  outline-offset: 3px;
}

.search-input:disabled {
  cursor: not-allowed;
  opacity: var(--smoke-glass);
}

/* Buttons: black bold capitals, set bottom right */
.search-button,
.add-button {
  display: flex;
  flex: 0 0 auto;
  align-items: flex-end;
  justify-content: flex-end;
  margin: 0;
  border: 0;
  background-color: var(--button-color);
  color: var(--black);
  font: inherit;
  font-weight: bold;
  line-height: 1.175;
  text-transform: uppercase;
  cursor: pointer;
}

.search-button {
  min-width: 8rem;
  padding: 0 1rem 0.5rem;
  border-radius: 0 var(--radius-flatside) var(--radius-flatside) 0;
}

.search-button:hover,
.add-button:hover {
  filter: brightness(115%);
}

.search-button:active,
.add-button:active {
  filter: brightness(85%);
}

.search-button:focus-visible,
.add-button:focus-visible {
  outline: 3px solid var(--moonbeam);
  outline-offset: 3px;
}

.search-button:disabled,
.add-button:disabled {
  cursor: not-allowed;
  filter: none;
}

.search-button:disabled:not(.is-busy),
.add-button:disabled:not(.is-busy) {
  opacity: var(--smoke-glass);
}

/* Busy: hard-cut blink */
.search-button.is-busy,
.add-button.is-busy {
  cursor: progress;
  animation: busy-blink 1s steps(2, jump-none) infinite;
}

@keyframes busy-blink {
  from {
    background-color: var(--button-color);
  }
  to {
    background-color: var(--moonbeam);
  }
}

/* Status lines */
.message {
  margin-block: var(--block-space);
  color: var(--font-color);
  text-transform: uppercase;
}

.message-error {
  color: var(--tangerine);
}

/* Results */
.search-results {
  display: grid;
  gap: 0.6rem;
  margin: var(--block-space) 0;
  padding: 0;
  list-style: none;
}

.search-result {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  color: var(--font-color);
}

.search-result::before {
  content: "";
  flex: 0 0 34px;
  height: 18px;
  border-radius: 50%;
  background-color: var(--evening);
}

.result-title {
  flex: 1 1 auto;
  min-width: 0;
  line-height: 1.2;
  overflow-wrap: anywhere;
}

/* The badge and the Add button share one footprint so the column lines up */
.add-button,
.status-badge {
  width: 7rem;
  height: 2.25rem;
  padding: 0 1.1rem 0.35rem;
  border-radius: var(--radius-pill);
  font-size: 0.875rem;
}

.status-badge {
  display: flex;
  flex: 0 0 auto;
  align-items: flex-end;
  justify-content: flex-end;
  background-color: var(--lawn);
  color: var(--black);
  font-weight: bold;
  line-height: 1.175;
  text-transform: uppercase;
  white-space: nowrap;
}

/* Narrow screens: tighten the ends so the field keeps room */
@media (width <= 540px) {
  .search {
    height: 3rem;
  }
  .search::before {
    flex-basis: 1.25rem;
  }
  .search-input {
    padding-inline: 0.5rem;
    font-size: 1rem;
  }
  .search-button {
    min-width: 0;
    padding-left: 0.75rem;
  }
  .search-result {
    gap: 0.5rem;
  }
  .search-result::before {
    flex-basis: 20px;
    height: 12px;
  }
  .add-button,
  .status-badge {
    width: 6rem;
    padding-inline: 0.9rem;
  }
}

@media (prefers-reduced-motion: reduce) {
  .search-button.is-busy,
  .add-button.is-busy {
    animation: none;
  }
}

/* Windows High Contrast / forced colors: keep segment edges visible */
@media (forced-colors: active) {
  .search-button,
  .add-button,
  .status-badge {
    border: 1px solid CanvasText;
  }
}
</style>
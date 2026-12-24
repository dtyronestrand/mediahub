<script setup lang="ts">
const libraries = [
  { name: 'Movies', detail: 'Films and collections', to: '/movies', side: 'start' },
  { name: 'Books', detail: 'Volumes, authors and genres', to: '/books', side: 'middle' },
  { name: 'TV', detail: 'Series, seasons and episodes', to: '/tv', side: 'end' },
]
</script>

<!-- One oversized LCARS bar, split in two: each half, cap included, is a link. -->
<template>
  <div class="picker">
    <ul>
      <li v-for="library in libraries" :key="library.to">
        <RouterLink :to="library.to" class="choice" :class="library.side">
          <span class="cap" aria-hidden="true"></span>
          <span class="body">
            <span class="name">{{ library.name }}</span>
            <span class="detail">{{ library.detail }}</span>
          </span>
        </RouterLink>
      </li>
    </ul>
  </div>
</template>

<style scoped>
.picker {
  --gap: 0.35rem;
  container-type: inline-size;
}

ul {
  --choice-height: clamp(110px, 13.5cqi, 190px);
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: var(--gap);
  list-style: none;
}

.choice {
  display: flex;
  gap: var(--gap);
  height: var(--choice-height);
  text-decoration: none;
  text-transform: uppercase;
  font-weight: bold;
  color: var(--black);
}

.cap {
  flex: none;
  width: calc(var(--choice-height) / 2);
}

.body {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  justify-content: flex-end;
  align-items: flex-end;
  padding: 0.75rem;
  text-align: right;
}

.name {
  font-size: min(5.25cqi, 4.5rem);
  line-height: 1;
  margin-bottom: 0.35rem;
}

.detail {
  line-height: 1.175;
}

.start {
  border-radius: var(--radius-pill) 0 0 var(--radius-pill);
}

.start .cap {
  border-radius: var(--radius-pill) 0 0 var(--radius-pill);
  background-color: var(--evening);
}

.start .body {
  background-color: var(--cool);
}

.end {
  flex-direction: row-reverse;
  border-radius: 0 var(--radius-pill) var(--radius-pill) 0;
}

.end .cap {
  border-radius: 0 var(--radius-pill) var(--radius-pill) 0;
  background-color: var(--sand);
}

.end .body {
  background-color: var(--tangerine);
}
.middle {
  border-radius: 0;
}
.middle .cap {
display: none;
}
.middle .body {
  background-color: var(--midnight);
}
/* Narrow: stack the halves, both capped on the open right side. */
@container (width <= 760px) {
  ul {
    --choice-height: 75px;
    grid-template-columns: minmax(0, 1fr);
  }

  .choice {
    flex-direction: row-reverse;
  }

  .choice,
  .choice .cap {
    border-radius: 0 var(--radius-pill) var(--radius-pill) 0;
  }

  .body {
    padding: 0.5rem 0.75rem;
  }

  .name {
    font-size: min(10cqi, 2rem);
  }

  .detail {
    font-size: 0.85rem;
  }
}
</style>

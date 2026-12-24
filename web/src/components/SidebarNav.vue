<script setup lang="ts">
const items = [
  { label: 'Home', to: '/' },
  { label: 'Movies', to: '/movies' },
  { label: 'TV', to: '/tv' },
  { label: 'Books', to: '/books' },
  { label: 'Search', to: '/search' },
  { label: 'Settings', to: '/settings' },
]
</script>

<template>
  <nav class="sidebar-nav" aria-label="Main">
    <RouterLink v-for="item in items" :key="item.to" :to="item.to" class="sidebar-button">
      {{ item.label }}
    </RouterLink>
  </nav>
</template>

<style scoped>
/* The design system styles every nav as a block of pills; this one is a column. */
.sidebar-nav {
  flex-direction: column;
  flex-wrap: nowrap;
  gap: 0;
  width: var(--lfw);
  padding: 0;
}

/* RouterLink sets aria-current="page" on the active link. */
.sidebar-button[aria-current='page'] {
  background-color: var(--moonbeam);
}

@media (width <= 540px) {
  .sidebar-button {
    min-height: 48px;
    padding-inline: 0.3rem;
    font-size: 0.8rem;
    word-break: normal;
  }
}
</style>

<!-- LCARS busy indicator: segments light in sequence with hard cuts, beside a status line. -->
<template>
  <div class="loader" role="status">
    <div class="segments" aria-hidden="true">
      <span v-for="n in 6" :key="n" class="segment" :style="{ '--i': n - 1 }"></span>
    </div>
    <span class="label">Loading</span>
  </div>
</template>

<script setup lang="ts"></script>

<style scoped>
.loader {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  margin-block: var(--block-space);
}

.segments {
  display: flex;
  gap: 0.25rem;
  height: 1.25rem;
}

.segment {
  width: 2rem;
  background-color: var(--midnight);
  animation: segment-step 1.2s steps(1, end) infinite;
  animation-delay: calc(var(--i) * 0.2s);
}

.segment:first-child {
  border-radius: var(--radius-pill) 0 0 var(--radius-pill);
}

.segment:last-child {
  border-radius: 0 var(--radius-pill) var(--radius-pill) 0;
}

.label {
  color: var(--font-color);
  text-transform: uppercase;
}

@keyframes segment-step {
  0% {
    background-color: var(--moonbeam);
  }
  17% {
    background-color: var(--midnight);
  }
}

@media (prefers-reduced-motion: reduce) {
  .segment {
    animation: none;
    background-color: var(--evening);
  }
}
</style>

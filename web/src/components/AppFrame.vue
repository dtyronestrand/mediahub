<script setup lang="ts">
import DataCascade from './DataCascade.vue'
import SidebarNav from './SidebarNav.vue'
</script>

<!-- The Nemesis Blue StandardFrame: two mirrored frames around the page content. -->
<template>
  <section id="column-3" class="wrap-standard">
    <div class="wrap">
      <div class="left-frame-top" aria-hidden="true">
        <div class="panel-1">01<span class="hop">-262000</span></div>
        <div class="panel-2">02<span class="hop">-1895</span></div>
        <div class="panel-22"></div>
      </div>
      <div class="right-frame-top">
        <div class="banner"><RouterLink to="/">Media manager</RouterLink></div>
        <DataCascade />
        <div class="bar-panel first-bar-panel">
          <div v-for="n in 5" :key="n" :class="`bar-${n}`"></div>
        </div>
      </div>
    </div>

    <div id="gap" class="wrap lower">
      <div class="left-frame">
        <div>
          <div class="panel-3" aria-hidden="true"></div>
          <SidebarNav />
        </div>
        <div class="panel-7" aria-hidden="true">07<span class="hop">-081940</span></div>
      </div>
      <div class="right-frame">
        <div class="bar-panel">
          <div v-for="n in 5" :key="n" :class="`bar-${n + 5}`"></div>
        </div>
        <main><slot /></main>
        <footer>
          <!-- Attribution required by the template's author. Do not remove. -->
          LCARS Inspired Website Template by
          <a href="https://www.thelcars.com">www.TheLCARS.com</a>
        </footer>
      </div>
    </div>
  </section>
</template>

<style scoped>
#column-3 {
  display: flex;
  flex-direction: column;
  min-height: calc(100vh - 10px);
}

.wrap {
  width: 100%;
}

/* The lower frame runs to the bottom of the screen on short pages. */
.lower {
  flex: 1;
}

.right-frame-top,
.right-frame {
  min-width: 0;
}

.right-frame {
  display: flex;
  flex-direction: column;
}

main {
  flex: 1;
}

.panel-3 {
  border-bottom: var(--panel-border);
}

.panel-7 {
  align-items: flex-end;
  height: 5rem;
}
</style>

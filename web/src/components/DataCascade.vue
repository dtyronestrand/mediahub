<script setup lang="ts">
// Atmosphere only, never real data. Each column needs nine rows.
const rowClasses = [1, 1, 2, 3, 3, 4, 5, 6, 7]
const columns = [
  '93 1853 24109 7 7024 322 4149 86 05',
  '21509 68417 80 2048 319825 46233 05 2014 30986',
  '585101 25403 31219 752 0000 21048 293612 534082 206',
  '2107853 12201972 24487255 30412 98 4024161 888 35045462 41520257',
  '33 56 04 69 41 15 25 65 21',
  '0223 688 28471 21366 8654 31 1984 272 21854',
  '633 51166 41699 6188 15033 21094 32881 26083 2143',
  '406822 81205 91007 38357 0000 2041 312 57104 00708',
  '12073 688 21982 20254 55 38447 26921 285 30102',
  '21604 15421 25 3808 582031 62311 85799 87 6895',
  '72112 101088 604122 126523 86801 8447 210486 LV426 220655',
  '272448 296520 339048 31802 0000 672304 581131 338 70104',
].map((column) => column.split(' '))
</script>

<template>
  <div class="data-cascade-button-group" aria-hidden="true">
    <div class="data-cascade-wrapper">
      <div v-for="(column, c) in columns" :key="c" class="data-column">
        <div v-for="(value, r) in column" :key="r" :class="`dc-row-${rowClasses[r]}`">
          {{ value }}
        </div>
      </div>
    </div>
  </div>
</template>

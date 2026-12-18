<template>
  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
    <path v-if="icon === 'star'" d="m12 2 3.1 6.3 6.9 1-5 4.9 1.2 6.8-6.2-3.2L5.8 21 7 14.2 2 9.3l6.9-1Z" />
    <path v-else-if="icon === 'shield'" d="M12 2 3.5 5v6c0 5 4 9 8.5 11 4.5-2 8.5-6 8.5-11V5L12 2Zm-4 10 3 3 5-6" />
    <path v-else-if="icon === 'diamond'" d="m2 9 5-6h10l5 6-10 12L2 9Zm0 0h20M9 3 7 9l5 12 5-12-2-6" />
    <path v-else d="m2 6 5.5 4L12 3l4.5 7L22 6l-3 11H5L2 6Zm3.5 14h13" />
  </svg>
</template>
<script setup lang="ts">
defineProps<{ icon?: string }>()
</script>

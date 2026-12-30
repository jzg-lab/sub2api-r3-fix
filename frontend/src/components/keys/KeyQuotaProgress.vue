<template>
  <div class="mt-1.5">
    <div class="flex flex-wrap items-center gap-x-1.5">
      <span class="text-gray-500 dark:text-gray-400">{{ label }}</span>
      <span class="font-medium tabular-nums" :class="full ? 'text-red-500' : warning ? 'text-yellow-500' : 'text-gray-900 dark:text-white'">
        <slot />
      </span>
    </div>
    <div role="progressbar" :aria-label="label" :aria-valuenow="percent" class="mt-1 h-1.5 w-full overflow-hidden rounded-full bg-gray-200 dark:bg-dark-600">
      <div class="h-full rounded-full transition-all"
        :class="full ? 'bg-red-500' : warning ? 'bg-yellow-500' : activity ? 'bg-emerald-500' : 'bg-primary-500'"
        :style="{ width: percent + '%' }" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{ used: number; total: number; label: string; activity?: boolean }>()
const percent = computed(() => props.total > 0 ? Math.min(100, Math.max(0, props.used / props.total * 100)) : 0)
const full = computed(() => percent.value >= 100)
const warning = computed(() => percent.value >= 80)
</script>

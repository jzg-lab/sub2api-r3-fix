<template>
  <div class="space-y-2.5">
    <p class="text-xs text-emerald-700 dark:text-emerald-300">{{ meteringText(item.metering, t) }}</p>
    <div class="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1">
      <div class="break-words tabular-nums">
        <strong class="text-lg font-semibold">{{ amount(item.usable) }}</strong>
        <span class="text-sm text-gray-500 dark:text-dark-300"> / {{ amount(item.granted) }} Token</span>
      </div>
      <span class="badge" :class="item.state === 'active' ? 'badge-success' : 'badge-gray'">
        {{ t('activities.benefit.state.' + item.state) }}
      </span>
    </div>
    <div v-if="item.granted" class="flex h-2 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700" aria-hidden="true">
      <div v-for="part in parts" :key="part.key" :class="part.color" :style="{ width: part.n / item.granted * 100 + '%' }" />
    </div>
    <div class="flex flex-wrap gap-x-3 gap-y-1 text-xs text-gray-500 dark:text-dark-300">
      <span v-for="part in parts" :key="part.key" class="inline-flex items-center gap-1.5">
        <span class="h-2 w-2 rounded-full" :class="part.color" />
        {{ t('activities.benefit.' + part.key) }} {{ amount(part.n) }}
      </span>
    </div>
    <p v-if="item.next_expiry" class="text-xs leading-5 text-gray-500 dark:text-dark-300">
      {{ t('activities.benefit.next', { n: amount(item.expiring), time: displayTime(item.next_expiry) }) }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ActivityBenefit } from '@/api/activities'
import { displayTime, meteringText } from './format'
const props = defineProps<{ item: ActivityBenefit }>()
const { t, locale } = useI18n()
const amount = (n: number) => n.toLocaleString(locale.value)
const parts = computed(() => {
  const { usable, granted, used, frozen, held } = props.item
  return [
    { key: 'usable', n: usable, color: 'bg-emerald-500' },
    { key: 'used', n: used, color: 'bg-primary-500' },
    { key: 'frozen', n: frozen, color: 'bg-amber-400' },
    { key: 'held', n: held, color: 'bg-violet-400' },
    { key: 'expired', n: granted - used - frozen - held - usable, color: 'bg-gray-300 dark:bg-dark-500' }
  ].filter(part => part.n > 0)
})
</script>

<template>
  <fieldset :disabled="locked" class="card min-w-0 space-y-4 p-5">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <h2>{{ t('activities.meter.title') }}</h2>
      <select class="input !w-auto" :aria-label="t('activities.meter.title')" :value="rates ? 'weighted' : 'raw'"
        @change="rates = ($event.target as HTMLSelectElement).value === 'raw' ? undefined : { ...baseRates }">
        <option value="raw">{{ t('activities.meter.raw') }}</option>
        <option value="weighted">{{ t('activities.meter.weighted') }}</option>
      </select>
    </div>
    <div v-if="rates" class="grid grid-cols-2 gap-3 sm:grid-cols-4">
      <label v-for="key in fields" :key="key">{{ t('activities.meter.' + key) }} ×
        <input :data-rate="key" :value="rates[key] ? rates[key] / 10000 : ''" type="number" class="input"
          min="0.0001" max="100" step="0.0001" required @input="setRate(key, $event)" />
      </label>
    </div>
    <div class="space-y-1 rounded-lg bg-gray-50 p-3 text-sm leading-6 dark:bg-dark-900">
      <p class="font-medium">{{ meteringText(rates, t) }}</p>
      <p>{{ t('activities.meter.preview', { n: due.toLocaleString(locale) }) }}</p>
      <p class="text-xs text-gray-500 dark:text-dark-300">{{ t('activities.meter.pool', { n: pair.toLocaleString(locale) }) }}</p>
    </div>
  </fieldset>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ActivityTokenRates } from '@/types'
import { baseRates, meteringText } from './format'

defineProps<{ locked: boolean; pair: number }>()
const rates = defineModel<ActivityTokenRates>()
const { t, locale } = useI18n()
const fields = ['input', 'output', 'cache_write', 'cache_read'] as const
const due = computed(() => {
  const r = rates.value ?? baseRates
  return Math.ceil((10000 * r.input + 2000 * r.output + 80000 * r.cache_read) / 10000)
})
function setRate(key: keyof ActivityTokenRates, event: Event) {
  const input = event.target as HTMLInputElement
  // Leave intermediate decimal input (e.g. "0.") alone. The form validates before saving.
  if (!rates.value || !input.validity.valid) return
  const rate = Math.round(input.valueAsNumber * 10000)
  if (rate !== rates.value[key]) rates.value = { ...rates.value, [key]: rate }
}
</script>

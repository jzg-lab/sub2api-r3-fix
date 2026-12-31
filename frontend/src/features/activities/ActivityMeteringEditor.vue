<template>
  <fieldset class="card min-w-0 space-y-4 p-5">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <h2>{{ t('activities.meter.title') }}</h2>
      <select class="input !w-auto" :aria-label="t('activities.meter.title')" :value="tiered ? 'tiers' : threshold ? 'threshold' : rates ? 'weighted' : 'raw'"
        @change="selectMode(($event.target as HTMLSelectElement).value)">
        <option value="raw">{{ t('activities.meter.raw') }}</option>
        <option value="tiers">{{ t('activities.meter.tiers') }}</option>
        <option value="threshold">{{ t('activities.meter.threshold') }}</option>
        <option value="weighted">{{ t('activities.meter.weighted') }}</option>
      </select>
    </div>
    <template v-if="tiered">
      <div v-for="(tier, i) in tiered.cache_tiers" :key="i" class="grid grid-cols-2 gap-3">
        <label>{{ t('activities.meter.cache_threshold') }} ≥
          <input :data-rate="'threshold-' + i" :value="tier.threshold / 100" type="number" class="input"
            :min="((tiered.cache_tiers[i + 1]?.threshold ?? 0) + 1) / 100"
            :max="((tiered.cache_tiers[i - 1]?.threshold ?? 10001) - 1) / 100" step="0.01" required
            @input="setTier(i, 'threshold', $event)" />
        </label>
        <label>{{ t('activities.meter.tierRate') }} ×
          <input :data-rate="'rate-' + i" :value="tier.rate / 10000" type="number" class="input"
            :min="(tiered.cache_tiers[i - 1]?.rate ?? 1) / 10000"
            :max="(tiered.cache_tiers[i + 1]?.rate ?? tiered.below_rate) / 10000" step="0.0001" required
            @input="setTier(i, 'rate', $event)" />
        </label>
      </div>
      <label class="block">{{ t('activities.meter.fallback') }} ×
        <input data-rate="below_rate" :value="tiered.below_rate / 10000" type="number" class="input"
          :min="tiered.cache_tiers[3].rate / 10000" max="100" step="0.0001" required @input="setRate('below_rate', $event)" />
      </label>
      <p class="input-hint">{{ t('activities.meter.tierHint') }}</p>
    </template>
    <template v-else-if="threshold">
      <div class="grid gap-3 sm:grid-cols-3">
        <label>{{ t('activities.meter.cache_threshold') }}
          <input data-rate="cache_threshold" :value="threshold.cache_threshold / 100" type="number" class="input"
            min="0.01" max="100" step="0.01" required @input="setRate('cache_threshold', $event)" />
        </label>
        <label v-for="key in thresholdFields" :key="key">{{ t('activities.meter.' + key) }} ×
          <input :data-rate="key" :value="threshold[key] / 10000" type="number" class="input"
            min="0.0001" :max="key === 'hit_rate' ? threshold.below_rate / 10000 : 100" step="0.0001" required @input="setRate(key, $event)" />
        </label>
      </div>
      <p class="input-hint">{{ t('activities.meter.thresholdHint') }}</p>
    </template>
    <div v-else-if="rates && 'input' in rates" class="grid grid-cols-2 gap-3 sm:grid-cols-4">
      <label v-for="key in fields" :key="key">{{ t('activities.meter.' + key) }} ×
        <input :data-rate="key" :value="rates[key] ? rates[key] / 10000 : ''" type="number" class="input"
          min="0.0001" max="100" step="0.0001" required @input="setRate(key, $event)" />
      </label>
    </div>
    <div class="space-y-1 rounded-lg bg-gray-50 p-3 text-sm leading-6 dark:bg-dark-900">
      <p class="font-medium">{{ meteringText(rates, t) }}</p>
      <template v-if="threshold || tiered">
        <p v-if="threshold">{{ t('activities.meter.thresholdPreview', { hit: threshold.hit_rate.toLocaleString(locale), below: threshold.below_rate.toLocaleString(locale) }) }}</p>
        <p class="text-xs text-gray-500 dark:text-dark-300">{{ t('activities.meter.ratio') }}</p>
      </template>
      <p v-else>{{ t('activities.meter.preview', { n: due.toLocaleString(locale) }) }}</p>
      <p class="text-xs text-gray-500 dark:text-dark-300">{{ t('activities.meter.pool', { n: pair.toLocaleString(locale) }) }}</p>
    </div>
  </fieldset>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ActivityTokenRates } from '@/types'
import { baseRates, meteringText } from './format'

defineProps<{ pair: number }>()
const rates = defineModel<ActivityTokenRates>()
const { t, locale } = useI18n()
const fields = ['input', 'output', 'cache_write', 'cache_read'] as const
const thresholdFields = ['below_rate', 'hit_rate'] as const
const threshold = computed(() => rates.value && 'cache_threshold' in rates.value ? rates.value : undefined)
const tiered = computed(() => rates.value && 'cache_tiers' in rates.value ? rates.value : undefined)
function setTier(index: number, field: 'threshold' | 'rate', event: Event) {
  const input = event.target as HTMLInputElement
  if (!tiered.value || !Number.isFinite(input.valueAsNumber) || input.validity.stepMismatch) return
  const value = Math.round(input.valueAsNumber * (field === 'threshold' ? 100 : 10000))
  tiered.value.cache_tiers[index][field] = value
}
function selectMode(mode: string) {
  if (mode === 'tiers') {
    rates.value = { cache_tiers: [9000, 8000, 7000, 6000].map((threshold, i) => ({ threshold, rate: (i + 1) * 10000 })), below_rate: 50000 }
    return
  }
  rates.value = mode === 'threshold' ? { cache_threshold: 8000, below_rate: 20000, hit_rate: 10000 }
    : mode === 'weighted' ? { ...baseRates } : undefined
}
const due = computed(() => {
  const r = rates.value && 'input' in rates.value ? rates.value : baseRates
  return Math.ceil((10000 * r.input + 2000 * r.output + 80000 * r.cache_read) / 10000)
})
function setRate(key: typeof fields[number] | typeof thresholdFields[number] | 'cache_threshold', event: Event) {
  const input = event.target as HTMLInputElement
  // Leave intermediate decimal input (e.g. "0.") alone. The form validates before saving.
  if (!rates.value) return
  // The other multiplier can change this field's max before the form is submitted.
  if (!input.validity.valid && !(tiered.value && input.validity.rangeUnderflow && !input.validity.stepMismatch) && !(key === 'hit_rate' && input.validity.rangeOverflow && !input.validity.stepMismatch)) return
  const rate = Math.round(input.valueAsNumber * (key === 'cache_threshold' ? 100 : 10000))
  rates.value = { ...rates.value, [key]: rate }
}
</script>

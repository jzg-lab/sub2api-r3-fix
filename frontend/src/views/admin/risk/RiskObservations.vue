<template>
  <section class="card space-y-3 p-4 text-xs leading-5 text-slate-600 dark:text-dark-200" :aria-label="t('callRisk.history')">
    <p v-if="failed" role="alert">{{ t('callRisk.historyError') }}</p>
    <p v-else-if="!days" role="status">{{ t('callRisk.loading') }}</p>
    <template v-else>
      <div class="flex flex-wrap items-center justify-between gap-2">
        <h3 class="text-sm font-semibold text-slate-900 dark:text-white">{{ t('callRisk.observed', { n: sampled.length }) }}</h3>
        <div class="flex items-center gap-3">
          <span><i class="bg-rose-500" />{{ t('callRisk.high') }}</span>
          <span><i class="bg-amber-400" />{{ t('callRisk.medium') }}</span>
        </div>
      </div>
      <div class="grid grid-cols-7 gap-1.5 text-center tabular-nums">
        <button v-for="day in days" :key="day.date" type="button" :aria-pressed="selected === day"
          :aria-label="day.sampled_at ? sampleLabel(day) : day.date + ' ' + t('callRisk.missingDay')" :disabled="!day.sampled_at"
          class="min-w-0 rounded-lg px-0.5 py-1 enabled:hover:bg-slate-100 dark:enabled:hover:bg-dark-700"
          @click="selected = day">
          <b>{{ day.sampled_at ? day.high + day.medium : '—' }}</b>
          <span class="mx-auto my-1 flex h-14 max-w-10 flex-col justify-end overflow-hidden rounded bg-slate-100 dark:bg-dark-700">
            <span class="bg-rose-500" :style="{ height: (day.high * 100 / max) + '%' }" />
            <span class="bg-amber-400" :style="{ height: (day.medium * 100 / max) + '%' }" />
          </span>
          {{ day.date.slice(5) }}
        </button>
      </div>
      <p v-if="selected" class="font-medium text-slate-800 dark:text-dark-50" aria-live="polite">{{ sampleLabel(selected) }}</p>
      <p>{{ t('callRisk.historyHint') }}</p>
    </template>
  </section>
</template>
<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { getCallRiskObservations, type CallRiskFilter, type CallRiskObservation } from '@/api/admin/callRisk'
import { displayTime } from '@/features/activities/format'

const props = defineProps<{ params: CallRiskFilter }>()
const { t } = useI18n()
const days = ref<CallRiskObservation[]>()
const selected = ref<CallRiskObservation>()
const failed = ref(false)
const sampled = computed(() => days.value?.filter(d => d.sampled_at) ?? [])
const max = computed(() => Math.max(1, ...sampled.value.map(d => d.high + d.medium)))
const sampleLabel = (day: CallRiskObservation) => t('callRisk.sample', { ...day, date: displayTime(day.sampled_at || '') })
const request = new AbortController()
onMounted(async () => {
  try {
    days.value = await getCallRiskObservations(props.params, request.signal)
    selected.value = sampled.value[sampled.value.length - 1]
  } catch {
    failed.value = !request.signal.aborted
  }
})
onBeforeUnmount(() => request.abort())
</script>
<style scoped>
i { @apply mr-1.5 inline-block h-2 w-2 rounded-sm; }
button[aria-pressed=true] { @apply bg-primary-50 ring-1 ring-primary-300 dark:bg-primary-950/40 dark:ring-primary-700; }
</style>

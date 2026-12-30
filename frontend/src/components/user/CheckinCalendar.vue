<template>
  <section class="card p-4 sm:p-6">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <h2 class="text-lg font-semibold">{{ t('dashboard.checkin.calendar') }}</h2>
      <div class="flex items-center gap-1 text-sm">
        <button class="btn btn-ghost btn-icon" :aria-label="t('dashboard.checkin.prev')" @click="offset--"><Icon name="chevronLeft" size="sm" /></button>
        <span>{{ monthLabel }}</span>
        <button class="btn btn-ghost btn-icon" :disabled="offset === 0" :aria-label="t('dashboard.checkin.next')" @click="offset++"><Icon name="chevronRight" size="sm" /></button>
      </div>
    </div>
    <p v-if="failed" role="alert" class="py-3 text-sm">{{ t('dashboard.checkin.loadError') }} <button class="underline" @click="retry++">{{ t('common.refresh') }}</button></p>
    <p v-else class="mt-2 min-h-5 text-sm text-gray-500 dark:text-gray-400" aria-live="polite">
      {{ records ? t('dashboard.checkin.monthStats', { days: records.length, amount: '$' + total.toFixed(2) }) : t('common.loading') }}
    </p>
    <div class="mt-4 grid grid-cols-7 gap-1 text-center">
      <span v-for="d in 7" :key="'w'+d" class="pb-2 text-xs text-gray-500">{{ weekday(d) }}</span>
      <span v-for="d in leading" :key="'b'+d" aria-hidden="true"></span>
      <button v-for="cell in cells" :key="cell.date" type="button" :aria-current="cell.date === today ? 'date' : undefined"
        :aria-label="cell.date" :aria-pressed="selected === cell.date"
        :disabled="busy || !ready || !cell.open" @click="selected = cell.date"
        class="makeup-day flex min-h-12 min-w-0 flex-col items-center justify-center rounded-lg text-sm tabular-nums"
        :class="[
          cell.date === today && 'ring-1 ring-inset ring-primary-500',
          selected === cell.date ? 'bg-primary-700 text-white' :
          cell.open && ready ? 'bg-primary-50 font-semibold text-primary-700 hover:bg-primary-100 dark:bg-primary-900/40 dark:text-primary-200' :
          cell.reward !== undefined ? 'text-emerald-700 dark:text-emerald-300' : 'text-gray-500 dark:text-gray-400'
        ]">
        {{ cell.day }}
        <small v-if="cell.reward !== undefined" class="max-w-full break-all text-[10px] font-medium">+${{ cell.reward.toFixed(2) }}</small>
        <small v-else-if="cell.open" class="text-[10px]">{{ t(ready ? 'dashboard.checkin.available' : 'dashboard.checkin.missed') }}</small>
      </button>
    </div>
    <slot v-if="offset === 0" />
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { getCheckinMonth, type DailyCheckin } from '@/api/user'

const props = defineProps<{ state: DailyCheckin; ready: boolean; busy: boolean }>()
const selected = defineModel<string>('selected', { required: true })
const { t, locale } = useI18n()
const offset = ref(0)
const retry = ref(0)
const records = ref<Awaited<ReturnType<typeof getCheckinMonth>>>()
const failed = ref(false)
// The instant just before the next Beijing midnight is on today's UTC calendar date.
const today = computed(() => props.state.today || new Date(Date.parse(props.state.next_day) - 1).toISOString().slice(0, 10))
const first = computed(() => {
  const base = new Date(today.value.slice(0, 7) + '-01T00:00:00Z')
  base.setUTCMonth(base.getUTCMonth() + offset.value)
  return base
})
const month = computed(() => first.value.toISOString().slice(0, 7))
const monthLabel = computed(() => first.value.toLocaleDateString(locale.value, { year: 'numeric', month: 'long', timeZone: 'UTC' }))
const weekday = (n: number) => new Date(Date.UTC(2024, 0, n)).toLocaleDateString(locale.value, { weekday: 'short', timeZone: 'UTC' })
const leading = computed(() => (first.value.getUTCDay() + 6) % 7)
const cells = computed(() => {
  const end = new Date(first.value)
  end.setUTCMonth(end.getUTCMonth() + 1, 0)
  const rewards = new Map(records.value?.map(row => [row.day, row.reward]))
  return Array.from({ length: end.getUTCDate() }, (_, i) => {
    const date = month.value + '-' + String(i + 1).padStart(2, '0')
    const open = offset.value === 0 && date <= today.value && !rewards.has(date) && props.state.makeup_days?.includes(date)
    return { day: i + 1, date, reward: rewards.get(date), open }
  })
})
const total = computed(() => (records.value ?? []).reduce((sum, row) => sum + row.reward, 0))
watch(month, () => { selected.value = '' })
watch([month, () => props.state.checked_in, () => props.state.makeup?.day, retry], async ([selected], _, onCleanup) => {
  let active = true
  onCleanup(() => { active = false })
  failed.value = false
  records.value = undefined
  try {
    const days = await getCheckinMonth(selected)
    if (active) records.value = days
  } catch { if (active) failed.value = true }
}, { immediate: true })
</script>

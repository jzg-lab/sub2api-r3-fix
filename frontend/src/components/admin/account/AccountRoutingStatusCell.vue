<template>
  <span v-if="!status || status.state === 'unknown'" class="text-xs text-gray-500">{{ label('unknown') }}</span>
  <div v-else class="min-w-28 space-y-1 text-xs tabular-nums" :title="summary">
    <span v-if="status.trial_cooldown_seconds" class="font-medium text-amber-700 dark:text-amber-400">
      {{ label('trialCooling', { n: Math.ceil(status.trial_cooldown_seconds / 60) }) }}
    </span>
    <span v-else-if="status.trial_skip_reason" class="font-medium text-gray-600 dark:text-dark-300">
      {{ label(status.trial_skip_reason === 'priority' ? 'lowerPriority' : 'noRateGain') }}
    </span>
    <span v-else-if="status.trial_rank" class="font-medium text-primary-700 dark:text-primary-300">
      {{ label(status.trial_rank > 1 ? 'queued' : 'trialFirst', { rank: status.trial_rank }) }}
    </span>
    <span v-else class="font-medium" :class="colors[status.state]">{{ label(status.state, { rank: status.rank ?? 0 }) }}</span>
    <div class="text-gray-500 dark:text-dark-300">
      <template v-if="status.state === 'observing'">{{ progress }}</template>
      <template v-else-if="status.state === 'rechecking'">{{ label('needsLiveSuccess') }}</template>
      <template v-else-if="status.state === 'warming'">{{ label('followups', { n: visits, total: target }) }}</template>
      <template v-else-if="status.state === 'backup'">
        <div v-for="reason in status.reasons" :key="reason">
          {{ reason === 'cache' && showFollowups ? sampleRate : reasonText[reason] }}
        </div>
      </template>
      <template v-else-if="status.state === 'qualified'">{{ label('priority') }} {{ priority }} · {{ status.rate }}×</template>
      <template v-else>{{ label(status.unavailable_reason || 'paused') }}</template>
    </div>
    <div v-if="showFollowups && !status.reasons?.includes('cache')" class="text-gray-500 dark:text-dark-300">
      {{ sampleRate }}
      <span v-if="status.stats.filtered_followups">{{ label('excludedCount', { n: status.stats.filtered_followups }) }}</span>
    </div>
    <div v-if="incidents.length" class="space-y-0.5 text-amber-700 dark:text-amber-300">
      <div>{{ label('minutes', { n: rule.window_minutes }) }}</div>
      <div v-for="item in incidents" :key="item">{{ item }}</div>
    </div>
    <div v-if="status.stats.cache_filtered" class="text-amber-700 dark:text-amber-300">
      {{ label('filteredCacheRouting', { raw: formatPct(status.stats.raw_cache_hit_rate), filtered: formatPct(status.stats.cache_hit_rate) }) }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AccountRoutingRule, AccountRoutingStatus } from '@/api/admin/accounts'

const props = defineProps<{ rule: AccountRoutingRule; status?: AccountRoutingStatus; priority: number }>()
const { t } = useI18n()
const label = (key: string, values: Record<string, number | string> = {}) => t(`admin.accounts.routing.${key}`, values)
const formatPct = (value: number | null | undefined) => value == null ? '—' : `${(value * 100).toFixed(1)}%`
const showFollowups = computed(() => props.rule.trial_enabled && props.rule.min_cache_pct > 0 && props.status?.state !== 'unavailable')
const progress = computed(() => {
  const stats = props.status?.stats
  const n = props.rule.trial_enabled ? Math.max(stats?.trial_attempts ?? 0, stats?.attempts ?? 0) : stats?.attempts ?? 0
  return label(props.rule.trial_enabled ? 'trialProgress' : 'liveProgress', { n, total: props.rule.min_attempts })
})
const target = computed(() => props.status?.followup_target ?? props.rule.min_followup_samples)
const visits = computed(() => {
  const stats = props.status?.stats
  return target.value > 50 ? stats?.trial_followups ?? 0 : stats?.followup_samples ?? 0
})
const sampleRate = computed(() => {
  const stats = props.status?.stats
  const key = props.status?.state === 'warming' && target.value <= 50 ? 'warmingRate' : 'sampleRate'
  return label(key, { n: stats?.followup_samples ?? 0, pct: formatPct(stats?.followup_cache_hit_rate) })
})
const incidents = computed(() => {
  const stats = props.status?.stats
  if (!stats) return []
  return (['queue_rejected', 'upstream_429', 'stream_failures', 'timeouts'] as const)
    .filter(key => stats[key])
    .map(key => label(key, { n: stats[key] ?? 0 }))
})
const colors = {
  qualified: 'text-emerald-700 dark:text-emerald-400',
  observing: 'text-gray-600 dark:text-dark-300',
  warming: 'text-primary-700 dark:text-primary-300',
  rechecking: 'text-primary-700 dark:text-primary-300',
  backup: 'text-amber-700 dark:text-amber-400',
  unavailable: 'text-red-600 dark:text-red-400'
}
const reasonText = computed(() => {
  const stats = props.status?.stats
  const fmt = (val: number | null | undefined, multiplier: number, unit: string) =>
    val == null ? '—' : (val * multiplier).toFixed(2) + unit
  return {
    ttft: stats?.ttft_avg_ms == null ? label('noTiming') : label('max_ttft_seconds') + ' ' + fmt(stats.ttft_avg_ms, 0.001, 's'),
    congestion: label('congestion') + ' ' + fmt(stats?.admission_success_rate, 100, '%'),
    success: label('min_success_pct') + ' ' + fmt(stats?.success_rate, 100, '%'),
    cache: props.rule.trial_enabled
      ? label('followupRate') + ' ' + fmt(stats?.followup_cache_hit_rate, 100, '%')
      : label('min_cache_pct') + ' ' + fmt(stats?.cache_hit_rate, 100, '%')
  }
})
const summary = computed(() => {
  const { ttft, success, cache, congestion } = reasonText.value
  const metrics = props.status?.stats.ttft_avg_ms == null ? [success] : [ttft, success]
  if (props.status?.stats.admission_success_rate != null) metrics.push(congestion)
  const rate = props.status?.stats.cache_hit_rate
  if (props.rule.trial_enabled) {
    if (rate != null) metrics.push(label('overallRate') + ' ' + (rate * 100).toFixed(2) + '%')
    metrics.push(progress.value)
    if (showFollowups.value) metrics.push(label('recentFollowups', { n: props.status?.stats.followup_samples ?? 0 }), cache)
  } else {
    metrics.push(cache)
  }
  return [label('minutes', { n: props.rule.window_minutes }), ...metrics].join(' · ')
})
</script>

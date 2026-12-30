<template>
  <section class="reward-summary" :aria-label="t('activities.myProgress')">
    <header class="flex items-center justify-between gap-x-3">
      <div class="flex min-w-0 flex-wrap items-center gap-x-2.5 gap-y-1">
        <h3 class="font-semibold">{{ history ? entry.title : t('activities.progress') }}</h3>
        <span class="badge" :class="badge">{{ t(verificationLabel(summary, entry.phase)) }}</span>
      </div>
      <button class="detail-link" :class="{ actionable: summary.can_unlock || summary.usable }" @click="emit('open')">
        {{ t('activities.' + action) }}<Icon name="chevronRight" size="sm" />
      </button>
    </header>
    <p v-if="history" class="group-name muted">{{ entry.group_name }}</p>
    <p v-if="history && entry.metering_changed_at" class="mt-2 text-sm">
      {{ t('activities.meterUpdated', { time: displayTime(entry.metering_changed_at) }) }}
      {{ meteringText(entry.metering, t) }}
    </p>
    <p v-if="summary.frozen" class="mt-3 flex items-center gap-2 text-sm text-amber-800 dark:text-amber-300">
      <Icon name="lock" size="sm" />{{ t('activities.freezeNotice.summary', { n: tokens(summary.frozen, locale) }) }}
    </p>
    <div class="balance">
      <div>
        <p class="muted">{{ t('activities.availableNow') }}</p>
        <p class="amount"><strong>{{ summary.usable.toLocaleString(locale) }}</strong> Token</p>
      </div>
      <dl v-if="metrics.length" class="amounts">
        <div v-for="key in metrics" :key="key">
          <dt class="muted">{{ t('activities.' + (key === 'waiting' ? 'grant.waiting' : key)) }}</dt>
          <dd :title="summary[key].toLocaleString(locale)">{{ tokens(summary[key], locale) }}</dd>
        </div>
      </dl>
      <p v-else-if="note" class="muted leading-5">{{ note }}</p>
    </div>
    <p v-if="metrics.length && note" class="note muted"><Icon name="clock" size="xs" />{{ note }}</p>
    <InviteProgress v-if="campaign || summary.invited || summary.pending" class="ladder" :campaign="campaign" :progress="summary" />
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { Activity, ActivityRewardEntry, ActivityRewardSummary } from '@/api/activities'
import Icon from '@/components/icons/Icon.vue'
import { displayTime, meteringText, tokens, verificationLabel } from './format'
import InviteProgress from './InviteProgress.vue'

const props = defineProps<{
  entry: ActivityRewardEntry
  summary: ActivityRewardSummary
  campaign?: Activity
  history?: boolean
}>()
const emit = defineEmits<{ open: [] }>()
const { t, locale } = useI18n()
const metrics = computed(() => {
  const keys: ('granted' | 'waiting' | 'used')[] = []
  if (props.summary.granted) keys.push('granted', 'used')
  if (props.summary.waiting) keys.push('waiting')
  return keys
})
const action = computed(() => props.summary.can_unlock ? 'verifyNow' : props.summary.usable ? 'useReward' : 'rewardDetails')
const badge = computed(() => {
  if (props.summary.state === 'pending' && !props.summary.can_unlock) return 'badge-gray'
  if (props.summary.state === 'approved') return 'badge-success'
  return props.summary.state === 'rejected' ? 'badge-danger' : 'badge-warning'
})
const note = computed(() => {
  const { summary: s, campaign, entry } = props
  const reward = campaign && tokens(campaign.rules.newcomer.tokens, locale.value)
  if (s.state === 'review') {
    if (s.newcomer_applied && reward) return t('activities.newcomerReview', { amount: reward })
    return t(s.pending && !s.waiting ? 'activities.bothPending' : 'activities.reviewing')
  }
  if (s.can_unlock) {
    if (s.newcomer && reward && entry.phase !== 'ended') {
      return t('activities.newcomerClaim', { time: displayTime(entry.ends_at), amount: reward })
    }
    if (s.waiting || entry.phase === 'ended') return t('activities.claimBy', { time: displayTime(s.deadline) })
    return t('activities.pendingUnlock')
  }
  if (s.next_expiry) return t('activities.nearestExpiry', { time: displayTime(s.next_expiry) })
  if (s.frozen) return ''
  return t(s.granted ? 'activities.noTokens' : 'activities.noPayout')
})
</script>

<style scoped>
.reward-summary {
  @apply min-w-0 bg-white text-sm text-gray-900 dark:bg-dark-800 dark:text-dark-50;
  container-type: inline-size;
  padding: clamp(18px, 2.4vw, 30px);
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
h3 { font-size: 1.05rem; }
.muted { @apply text-gray-600 dark:text-dark-300; font-size: .8125rem; }
.detail-link {
  @apply inline-flex shrink-0 items-center gap-1 rounded-lg font-medium text-primary-700 hover:underline focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 dark:text-primary-300;
  min-height: 36px;
}
.detail-link.actionable { @apply bg-primary-50 px-3 hover:bg-primary-100 hover:no-underline dark:bg-primary-900/40 dark:hover:bg-primary-900/70; }
.balance, .amounts { display: flex; align-items: center; flex-wrap: wrap; gap: 12px 6%; }
.balance { margin-top: .9rem; }
.balance > div { min-width: 26%; }
.balance > p { flex: 1 1 11rem; }
.amounts { flex: 1 1 auto; gap: 12px 14%; }
.amounts dd { margin-top: .25rem; font-size: 1.1rem; font-weight: 600; }
.amount { font-size: .85rem; white-space: normal; }
.amount strong { font-size: clamp(1.35rem, 5.4cqw, 1.95rem); line-height: 1.25; letter-spacing: -.025em; }
.note { display: flex; align-items: center; gap: .35rem; margin-top: .4rem; }
.note :deep(svg) { flex-shrink: 0; }
.ladder { @apply border-t border-gray-200 dark:border-dark-600; margin-top: 1rem; padding-top: .9rem; }
@container (max-width: 400px) {
  .balance { margin-top: .65rem; gap: .4rem 1rem; }
  .amounts { gap: .35rem 1.1rem; }
  .balance > p { flex-basis: 100%; }
  .amounts dd { margin-top: 0; font-size: .975rem; }
  .detail-link { min-height: 40px; }
}
@container (max-width: 285px) {
  .note { font-size: .75rem; }
  .balance { gap: .45rem; }
  .amounts { flex-basis: 100%; }
  .amounts > div { display: flex; align-items: baseline; gap: .25rem; }
  .amounts dd { font-size: .85rem; }
}
</style>

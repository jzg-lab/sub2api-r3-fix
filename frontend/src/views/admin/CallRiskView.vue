<template>
  <AppLayout>
    <div class="risk mx-auto max-w-[1480px] space-y-5">
      <h1 class="text-lg font-semibold md:hidden">{{ t('callRisk.title') }}</h1>
      <header class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex min-w-0 flex-wrap items-center gap-2">
          <div v-if="!auth.isSimpleMode" class="tabs">
            <button v-for="name in scopes" :key="name" :aria-pressed="scope === name" @click="setScope(name)">
              {{ t('callRisk.' + name) }}
            </button>
          </div>
          <select v-if="!auth.isSimpleMode" v-model="group" :aria-label="t('callRisk.group')" class="input selector" @change="changeGroup">
            <option :value="0">{{ t('callRisk.allGroups') }}</option>
            <option v-for="g in groups" :key="g.id" :value="g.id">{{ g.name }} · #{{ g.id }}</option>
          </select>
          <select v-if="scope === 'activity'" v-model="campaign" :aria-label="t('callRisk.period')" class="input selector" @change="load">
            <option :value="0">{{ t('callRisk.allCampaigns') }}</option>
            <option v-if="campaign && !matching.some(c => c.id === campaign)" :value="campaign">{{ t('callRisk.campaign', { id: campaign }) }}</option>
            <option v-for="c in matching" :key="c.id" :value="c.id">{{ c.title }} · #{{ c.id }}</option>
          </select>
        </div>
        <div class="flex flex-wrap items-center gap-3">
          <span class="hint inline-flex items-center gap-1.5"><Icon name="clock" size="sm" />{{ t('callRisk.window') }}</span>
          <button class="btn btn-secondary btn-sm" :disabled="busy || compliance.shouldShow" @click="refresh">
            <Icon name="refresh" size="sm" :class="{ 'animate-spin': busy }" />{{ t('callRisk.refresh') }}
          </button>
        </div>
      </header>
      <p v-if="optionError" class="warn" role="status">{{ t('callRisk.missingOptions') }}</p>
      <p v-if="problem" role="alert" class="warn">
        {{ t('callRisk.' + problem) }}
        <button class="ml-1 underline" @click="refresh">{{ t('callRisk.retry') }}</button>
      </p>
      <div v-else-if="!report" role="status" class="card px-4 py-16 text-center text-sm">{{ t('callRisk.loading') }}</div>
      <template v-else>
        <section class="summary card" :aria-label="t('callRisk.summary')">
          <div>
            <p><Icon name="exclamationTriangle" size="sm" />{{ t('callRisk.priority') }}</p>
            <strong :class="{ 'text-rose-600 dark:text-rose-400': report.clusters }">{{ number(report.clusters) }}</strong>
            <span class="hint">{{ t('callRisk.clusters') }}</span>
          </div>
          <div>
            <p><Icon name="eye" size="sm" />{{ t('callRisk.watching') }}</p>
            <strong :class="{ 'text-amber-700 dark:text-amber-300': watchCount }">{{ number(watchCount) }}</strong>
            <span class="hint">{{ t('callRisk.observationHint', { shared: report.shared, spread: report.spread }) }}</span>
          </div>
          <div>
            <p><Icon name="users" size="sm" />{{ t('callRisk.flagged') }}</p>
            <strong>{{ number(report.flagged_users) }}</strong>
            <span class="hint">{{ t('callRisk.flaggedHint', { n: number(report.users) }) }}</span>
          </div>
          <div>
            <p><Icon name="globe" size="sm" />{{ t('callRisk.covered') }}</p>
            <strong>{{ report.requests ? percent(eligible, report.requests) : '—' }}</strong>
            <span class="hint">{{ t('callRisk.sourceRatio', { n: number(eligible), total: number(report.requests) }) }}</span>
          </div>
        </section>

        <div class="flex flex-wrap items-center justify-between gap-2">
          <p class="hint flex flex-wrap gap-x-3">
            <span>{{ t('callRisk.usage', { requests: number(report.requests), tokens: compact(report.tokens) }) }}</span>
            <span>{{ t('callRisk.sourceCount', { n: number(report.sources) }) }}</span>
            <span>{{ t('callRisk.updated', { time: displayTime(report.as_of) }) }}</span>
          </p>
          <button :aria-expanded="showRules" class="link inline-flex items-center gap-1" @click="showRules = !showRules">
            <Icon name="infoCircle" size="sm" />{{ t('callRisk.rules') }}<Icon :name="showRules ? 'chevronUp' : 'chevronDown'" size="xs" />
          </button>
        </div>
        <aside v-if="showRules" class="card space-y-2 p-4 text-sm leading-6">
          <p v-for="kind in kinds" :key="kind"><b class="mr-2">{{ t('callRisk.' + kind) }}</b>{{ t('callRisk.why.' + kind) }}</p>
          <p class="hint">{{ t('callRisk.limits') }}</p>
        </aside>
        <div v-if="eligible < report.requests" :class="report.proxy_requests || eligible * 5 < report.requests * 4 ? 'warn' : 'hint'"
          class="flex items-start gap-2" role="status">
          <Icon name="infoCircle" size="sm" class="mt-0.5 shrink-0" />
          <div>
            <p v-if="report.proxy_requests">{{ t('callRisk.proxy', { n: number(report.proxy_requests) }) }}</p>
            <p v-if="report.verified < report.requests">{{ t('callRisk.partial', { n: number(report.requests - report.verified) }) }}</p>
          </div>
        </div>
        <div v-if="!report.signals.length" class="card flex flex-col items-center px-6 py-14 text-center" role="status">
          <Icon :name="empty === 'quiet' ? 'checkCircle' : 'globe'" size="xl" class="mb-3 text-gray-400" />
          <h2 class="font-semibold">{{ t('callRisk.' + empty) }}</h2>
          <p class="hint mt-2 max-w-lg">{{ t('callRisk.' + empty + 'Hint') }}</p>
        </div>
        <div v-else class="grid items-start gap-4 min-[1150px]:grid-cols-[minmax(17rem,0.82fr)_minmax(0,1.5fr)]">
          <section class="card min-w-0 overflow-hidden">
            <div class="flex flex-wrap items-center justify-between gap-2 p-4">
              <h2 class="font-semibold">{{ t('callRisk.queue') }}</h2>
              <select v-model="filter" :aria-label="t('callRisk.queue')" class="input !w-auto !py-1.5 !text-xs" @change="selectedIndex = 0">
                <option v-for="tab in filters" :key="tab" :value="tab">{{ t('callRisk.' + tab) }}</option>
              </select>
            </div>
            <p v-if="report.signals.length < report.clusters + watchCount" class="hint px-4 pb-3">{{ t('callRisk.truncated', { total: report.clusters + watchCount, shown: report.signals.length }) }}</p>
            <p v-if="!visible.length" class="hint px-4 pb-6">{{ t('callRisk.noMatch') }}</p>
            <div class="max-h-64 overflow-y-auto min-[1150px]:max-h-[38rem]">
              <button v-for="(row, index) in visible" :key="index" class="signal" :aria-pressed="index === selectedIndex" @click="select(index)">
                <span class="flex flex-wrap items-center justify-between gap-2">
                  <span class="severity" :class="{ urgent: priority(row) }">{{ t(priority(row) ? 'callRisk.priority' : 'callRisk.watching') }}</span>
                  <span class="hint tabular-nums">{{ shortTime(row.last_at) }}</span>
                </span>
                <span class="mt-2 block font-semibold">{{ t('callRisk.' + row.kind) }}</span>
                <span v-if="row.campaign_id" class="mt-1 block truncate text-xs">{{ campaignName(row.campaign_id) }}</span>
                <span class="hint mt-1 flex flex-wrap items-center gap-x-2">
                  <span>{{ row.kind === 'many_sources' ? user(row.evidence[0].user_id) : origin(row.evidence[0].source) }}</span>
                  <span>{{ t(row.kind === 'many_sources' ? 'callRisk.networks' : 'callRisk.accounts', { n: row.count }) }}</span>
                  <span class="font-medium tabular-nums">{{ compact(row.tokens) }} Token</span>
                </span>
              </button>
            </div>
          </section>
          <section v-if="selected" ref="detail" class="card min-w-0 scroll-mt-24 space-y-4 p-4 sm:p-5" :aria-label="t('callRisk.selected')">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex flex-wrap items-center gap-2">
                <span class="severity" :class="{ urgent: priority(selected) }">{{ t(priority(selected) ? 'callRisk.priority' : 'callRisk.watching') }}</span>
                <h2 class="font-semibold">{{ t('callRisk.' + selected.kind) }}</h2>
              </div>
              <button v-if="selected.campaign_id && campaign !== selected.campaign_id" class="link" @click="focusCampaign(selected.campaign_id)">
                {{ t('callRisk.campaignCalls') }} →
              </button>
            </div>
            <div class="space-y-2 rounded-xl bg-gray-50 p-3 text-sm leading-6 dark:bg-dark-800">
              <p v-if="selected.campaign_id" class="flex flex-wrap items-center gap-x-3 font-medium">
                <span class="break-words">{{ campaignName(selected.campaign_id) }}</span>
                <RouterLink v-if="selected.inviter_id" class="link" :to="rewards(selected.campaign_id, selected.inviter_id)">
                  {{ t('callRisk.invitedBy', { id: selected.inviter_id }) }} ↗
                </RouterLink>
              </p>
              <p>{{ t('callRisk.why.' + selected.kind) }}</p>
              <p v-if="selected.also_shared" class="hint">{{ t('callRisk.alsoShared') }}</p>
              <p class="hint">{{ t('callRisk.next.' + selected.kind) }}</p>
            </div>
            <div class="flex flex-wrap gap-x-8 gap-y-3">
              <div v-for="stat in details" :key="stat.label">
                <span class="hint block">{{ t('callRisk.' + stat.label) }}</span>
                <strong class="text-base font-semibold tabular-nums">{{ stat.value }}</strong>
              </div>
            </div>
            <div>
              <h3 class="font-semibold">{{ t('callRisk.evidence') }}</h3>
              <p class="hint mt-1">{{ t('callRisk.shares') }}</p>
              <p v-if="selected.campaign_id" class="hint">{{ t('callRisk.periodHint') }}</p>
            </div>
            <figure v-if="timeline" class="space-y-1.5 rounded-lg border border-gray-100 px-3 py-2 dark:border-dark-700">
              <figcaption class="hint">{{ t('callRisk.interval') }}</figcaption>
              <div v-for="span in timeline.spans" :key="span.label" class="timeline">
                <span class="text-xs tabular-nums">{{ span.label }}</span>
                <div class="relative h-2.5 overflow-hidden rounded-sm bg-gray-100 dark:bg-dark-700">
                  <div class="absolute h-full min-w-0.5 rounded-sm bg-teal-500" :style="span.style" />
                </div>
              </div>
              <div class="timeline hint tabular-nums">
                <div class="col-start-2 flex justify-between gap-1">
                  <span>{{ shortTime(timeline.start) }}</span><span>{{ shortTime(timeline.end) }}</span>
                </div>
              </div>
            </figure>
            <p v-if="selected.evidence.length < selected.count" class="hint">{{ t('callRisk.truncated', { total: selected.count, shown: selected.evidence.length }) }}</p>
            <ol class="divide-y divide-gray-100 dark:divide-dark-700">
              <li v-for="row in selected.evidence" :key="row.user_id + row.source" class="space-y-2 py-3 first:pt-0 last:pb-0">
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <div class="flex flex-wrap items-center gap-x-3">
                    <b class="font-semibold">{{ user(row.user_id) }}</b>
                    <span class="hint font-mono">{{ origin(row.source) }}</span>
                  </div>
                  <div class="flex gap-3">
                    <RouterLink class="link" :to="usage(row.user_id, selected.campaign_id)">{{ t('callRisk.logs') }} ↗</RouterLink>
                    <RouterLink v-if="selected.campaign_id" class="link" :to="rewards(selected.campaign_id, row.user_id)">{{ t('callRisk.review') }} ↗</RouterLink>
                  </div>
                </div>
                <div class="hint flex flex-wrap items-center justify-between gap-x-2">
                  <span>{{ t('callRisk.accountBreakdown', { keys: row.keys, calls: number(row.requests), recent: number(row.recent) }) }}</span>
                  <span class="tabular-nums">{{ shortTime(row.first_at) }} – {{ shortTime(row.last_at) }}</span>
                </div>
                <div class="flex flex-wrap items-center gap-3 tabular-nums">
                  <div class="h-1.5 min-w-12 flex-1 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700">
                    <div class="h-full rounded-full bg-sky-500" :style="{ width: percent(row.tokens, row.total_tokens) }" />
                  </div>
                  <span class="hint">{{ t('callRisk.tokenRatio', { used: number(row.tokens), total: number(row.total_tokens) }) }}</span>
                  <b class="text-xs">{{ percent(row.tokens, row.total_tokens) }}</b>
                </div>
              </li>
            </ol>
          </section>
        </div>
        <p v-if="!showRules" class="hint">{{ t('callRisk.limits') }}</p>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import { useAuthStore } from '@/stores/auth'
import { useAdminComplianceStore } from '@/stores/adminCompliance'
import { getAllIncludingInactive } from '@/api/admin/groups'
import { activityAPI, type Activity } from '@/api/activities'
import { getCallRisk, type CallRiskReport, type CallSignal } from '@/api/admin/callRisk'
import { displayTime } from '@/features/activities/format'

const { t, locale } = useI18n()
const auth = useAuthStore()
const compliance = useAdminComplianceStore()
const route = useRoute()
const scopes = ['all', 'activity'] as const
const filters = ['allSignals', 'onlyPriority', 'onlyWatch'] as const
const kinds = ['invite_cluster', 'shared_source', 'many_sources'] as const
const groups = ref<{ id: number; name: string }[]>([])
const campaigns = ref<Activity[]>([])
const scope = ref<typeof scopes[number]>('all')
const filter = ref<typeof filters[number]>('allSignals')
const group = ref(0)
const campaign = ref(0)
const busy = ref(false)
const showRules = ref(false)
const problem = ref('')
const optionError = ref(false)
const report = ref<CallRiskReport>()
const detail = ref<HTMLElement>()
const selectedIndex = ref(0)
const matching = computed(() => campaigns.value.filter(item => !group.value || group.value === item.group_id))
const priority = (s: CallSignal) => s.kind === 'invite_cluster'
const watchCount = computed(() => (report.value?.shared ?? 0) + (report.value?.spread ?? 0))
const eligible = computed(() => (report.value?.verified ?? 0) - (report.value?.proxy_requests ?? 0))
const empty = computed(() => !report.value?.requests ? 'noTraffic' : !eligible.value ? 'noCoverage' : 'quiet')
const visible = computed(() => (report.value?.signals ?? []).filter(s =>
  filter.value === 'allSignals' || priority(s) === (filter.value === 'onlyPriority')))
const selected = computed(() => visible.value[selectedIndex.value])
const timeline = computed(() => {
  const rows = selected.value?.evidence
  if (!rows || rows.length > 12) return
  const start = Math.min(...rows.map(row => Date.parse(row.first_at)))
  const end = Math.max(...rows.map(row => Date.parse(row.last_at)))
  if (!(end > start)) return
  const span = end - start
  return {
    start: new Date(start).toISOString(),
    end: new Date(end).toISOString(),
    spans: rows.slice().reverse().map(row => ({
      label: selected.value?.kind === 'many_sources' ? row.source : '#' + row.user_id,
      style: {
        left: Math.min(99, 100 * (Date.parse(row.first_at) - start) / span) + '%',
        width: 100 * (Date.parse(row.last_at) - Date.parse(row.first_at)) / span + '%'
      }
    }))
  }
})
const number = (v: number) => v.toLocaleString(locale.value)
const compact = (v: number) => new Intl.NumberFormat(locale.value, { notation: 'compact', maximumFractionDigits: 2 }).format(v)
const percent = (v: number, total: number) => total ? (100 * v / total).toFixed(1).replace(/\.0$/, '') + '%' : '0%'
const shortTime = (date: string) => displayTime(date).slice(5)
const user = (id: number) => t('callRisk.user', { id })
const origin = (tag: string) => t('callRisk.source', { tag })
const campaignName = (id: number) => {
  const title = campaigns.value.find(c => c.id === id)?.title
  return title ? title + ' · #' + id : t('callRisk.campaign', { id })
}
const details = computed(() => selected.value ? [
  { label: 'amount', value: compact(selected.value.tokens) + ' Token' },
  { label: 'requests', value: number(selected.value.requests) },
  { label: 'recent', value: shortTime(selected.value.last_at) }
] : [])
const rewards = (id: number, uid: number) => ({ path: '/admin/activities', query: { campaign: id, user_id: uid } })
function usage(uid: number, id?: number) {
  const groupID = group.value || campaigns.value.find(c => c.id === id)?.group_id
  return { path: '/admin/usage', query: { user_id: uid, group_id: groupID || undefined, billing_type: id || scope.value === 'activity' ? 2 : undefined } }
}
function select(index: number) {
  selectedIndex.value = index
  void nextTick(() => {
    if (window.innerWidth < 1150) detail.value?.scrollIntoView({ block: 'start' })
  })
}
function setScope(value: typeof scopes[number]) {
  if (scope.value === value) return
  scope.value = value
  campaign.value = 0
  void load()
}
function focusCampaign(id: number) {
  scope.value = 'activity'
  campaign.value = id
  void load()
}
function changeGroup() {
  if (!matching.value.some(c => c.id === campaign.value)) campaign.value = 0
  void load()
}

let controller: AbortController | undefined
async function load() {
  controller?.abort()
  if (compliance.shouldShow) return
  const request = new AbortController()
  controller = request
  busy.value = true
  problem.value = ''
  report.value = undefined
  selectedIndex.value = 0
  filter.value = 'allSignals'
  try {
    const data = await getCallRisk({
      scope: scope.value, group_id: group.value || undefined, campaign_id: campaign.value || undefined
    }, request.signal)
    if (!request.signal.aborted) report.value = data
  } catch (error) {
    if (!request.signal.aborted) problem.value = (error as { reason?: string })?.reason === 'CALL_RISK_TOO_BROAD' ? 'narrow' : 'error'
  } finally {
    if (!request.signal.aborted) busy.value = false
  }
}
async function refresh() {
  if (compliance.shouldShow) return
  void load()
  if (auth.isSimpleMode) return
  const [g, c] = await Promise.allSettled([getAllIncludingInactive(), activityAPI.admin()])
  optionError.value = g.status === 'rejected' || c.status === 'rejected'
  if (g.status === 'fulfilled') groups.value = g.value
  if (c.status === 'fulfilled') campaigns.value = c.value.items.filter(item => item.state !== 'draft')
}
watch([() => route.query.campaign, () => compliance.shouldShow], ([raw, blocked]) => {
  if (blocked) {
    controller?.abort()
    report.value = undefined
    return
  }
  const id = Number(raw)
  campaign.value = !auth.isSimpleMode && Number.isSafeInteger(id) && id > 0 ? id : 0
  scope.value = campaign.value || (!auth.isSimpleMode && route.query.scope === 'activity') ? 'activity' : 'all'
  group.value = 0
  void refresh()
}, { immediate: true })
onBeforeUnmount(() => controller?.abort())
</script>

<style scoped>
.risk { @apply text-sm text-gray-900 dark:text-dark-100; }
.hint { @apply text-xs leading-5 text-gray-500 dark:text-dark-300; }
.link { @apply text-xs font-medium text-primary-700 hover:underline dark:text-primary-300; }
.warn { @apply rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm leading-6 text-amber-900 dark:border-amber-800 dark:bg-amber-950/30 dark:text-amber-200; }
.tabs { @apply inline-flex gap-1 rounded-xl bg-gray-100 p-1 dark:bg-dark-800; }
.tabs button { @apply rounded-lg px-3 py-1.5 text-sm font-medium text-gray-600 dark:text-dark-300; }
.tabs button[aria-pressed=true] { @apply bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white; }
.selector { width: auto; max-width: min(100%, 16rem); }
.timeline { display: grid; grid-template-columns: 5.5rem minmax(0, 1fr); gap: .5rem; align-items: center; }
.summary { @apply grid grid-cols-2 overflow-hidden xl:grid-cols-4; }
.summary > div { @apply min-w-0 px-4 py-4 sm:px-5 sm:py-5; }
.summary > div + div { @apply border-gray-100 dark:border-dark-700; }
.summary > div:nth-child(even) { @apply border-l; }
.summary > div:nth-child(n+3) { @apply border-t xl:border-l xl:border-t-0; }
.summary p { @apply flex items-center gap-1.5 text-xs font-medium text-gray-600 dark:text-dark-200 sm:text-sm; }
.summary strong { @apply mb-1 mt-2 block text-2xl font-semibold tabular-nums sm:text-3xl; }
.signal { @apply block w-full border-t border-gray-100 p-4 text-left hover:bg-gray-50 dark:border-dark-700 dark:hover:bg-dark-800; }
.signal[aria-pressed=true] { @apply bg-primary-50 shadow-[inset_3px_0_0_0_currentColor] shadow-primary-500 dark:bg-primary-900/20; }
.severity { @apply inline-flex rounded-md bg-amber-50 px-2 py-1 text-xs font-medium text-amber-800 dark:bg-amber-900/40 dark:text-amber-200; }
.severity.urgent { @apply bg-rose-50 text-rose-700 dark:bg-rose-900/40 dark:text-rose-300; }
@media (max-width: 520px) {
  .summary > div { padding: .75rem; }
  .summary strong { font-size: 1.375rem; line-height: 1.6rem; }
  .selector { max-width: 100%; }
  .timeline .col-start-2 { grid-column: 1 / -1; }
}
</style>

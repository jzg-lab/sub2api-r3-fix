<template>
  <AppLayout>
    <div class="risk mx-auto max-w-[1480px] space-y-3">
      <header class="flex flex-wrap items-center justify-between gap-3">
        <nav v-if="!auth.isSimpleMode" class="tabs" :aria-label="t('callRisk.title')">
          <RouterLink v-for="name in scopes" :key="name" :to="{ path: paths[name] }" :aria-current="scope === name ? 'page' : undefined">
            <Icon :name="name === 'activity' ? 'gift' : 'chartBar'" size="sm" />{{ t('callRisk.' + name) }}
          </RouterLink>
        </nav>
        <h1 v-else class="text-lg font-semibold">{{ t('callRisk.daily') }}</h1>
        <div class="tools flex min-w-0 flex-wrap items-center gap-2">
          <select v-if="!auth.isSimpleMode" v-model="group" :aria-label="t('callRisk.group')" class="input selector" @change="changeGroup">
            <option :value="0">{{ t('callRisk.allGroups') }}</option>
            <option v-for="g in groups" :key="g.id" :value="g.id">{{ g.name }} · #{{ g.id }}</option>
          </select>
          <select v-if="activity" v-model="campaign" :aria-label="t('callRisk.period')" class="input selector" @change="load()">
            <option :value="0">{{ t('callRisk.allCampaigns') }}</option>
            <option v-if="campaign && !matching.some(c => c.id === campaign)" :value="campaign">{{ t('callRisk.campaign', { id: campaign }) }}</option>
            <option v-for="c in matching" :key="c.id" :value="c.id">{{ c.title }} · #{{ c.id }}</option>
          </select>
          <button type="button" class="btn btn-secondary btn-sm" :disabled="busy || compliance.shouldShow" @click="refresh">
            <Icon name="refresh" size="sm" :class="{ 'animate-spin': busy }" />{{ t('callRisk.refresh') }}
          </button>
        </div>
      </header>
      <p v-if="optionError" class="warn" role="status">{{ t('callRisk.missingOptions') }}</p>
      <p v-if="notice" role="status" class="success"><Icon name="checkCircle" size="sm" />{{ notice }}</p>
      <p v-if="problem" role="alert" class="warn">
        {{ t('callRisk.' + problem) }}
        <button class="ml-1 underline" @click="refresh">{{ t('callRisk.retry') }}</button>
      </p>
      <div v-else-if="!report" role="status" class="card px-4 py-16 text-center">{{ t('callRisk.loading') }}</div>
      <template v-else>
        <section class="summary card" :aria-label="t('callRisk.summary')">
          <div class="stat">
            <span class="label"><i class="dot urgent-dot" />{{ t('callRisk.high') }}</span>
            <strong :class="{ 'urgent-text': report.queue.high }">{{ number(report.queue.high) }}</strong>
            <span class="hint">{{ t(activity ? 'callRisk.highHint' : 'callRisk.overlap') }}</span>
          </div>
          <div class="stat">
            <span class="label"><i class="dot watch-dot" />{{ t('callRisk.medium') }}</span>
            <strong>{{ number(report.queue.medium) }}</strong>
            <span class="hint">{{ t(activity ? 'callRisk.mediumHint' : 'callRisk.oneKey') }}</span>
          </div>
          <div class="stat">
            <span class="label"><Icon name="users" size="sm" />{{ t('callRisk.flagged') }}</span>
            <strong>{{ number(report.flagged_users) }} <small>/ {{ number(report.users) }}</small></strong>
            <div class="ratio-line" aria-hidden="true"><i :style="{ width: percent(report.flagged_users, report.users) }" /></div>
          </div>
          <div class="stat">
            <span class="label"><Icon name="bolt" size="sm" />{{ t('callRisk.volume') }}</span>
            <strong :title="number(report.tokens)">{{ compact(report.tokens) }} <small>Token</small></strong>
            <span class="hint">{{ t('callRisk.calls', { n: number(report.requests) }) }}</span>
          </div>
          <div class="stat coverage">
            <svg viewBox="0 0 42 42" aria-hidden="true">
              <circle cx="21" cy="21" r="17" pathLength="100" />
              <circle class="actual" cx="21" cy="21" r="17" pathLength="100" :stroke-dasharray="(report.requests ? 100 * eligible / report.requests : 0) + ' 100'" transform="rotate(-90 21 21)" />
            </svg>
            <div>
              <span class="label">{{ t('callRisk.covered') }}</span>
              <strong>{{ report.requests ? percent(eligible, report.requests) : '—' }}</strong>
              <span class="hint">{{ t('callRisk.sourceRatio', { n: number(eligible), total: number(report.requests) }) }}</span>
            </div>
          </div>
        </section>

        <div class="flex flex-wrap items-center justify-between gap-2">
          <nav class="inbox" :aria-label="t('callRisk.queue')">
            <button v-for="name in queues" :key="name" type="button" :data-queue="name"
              :aria-pressed="queue === name" @click="chooseQueue(name)">
              {{ t('callRisk.' + (!activity && name === 'low' ? 'onlyWatch' : name)) }} <b>{{ number(counts[name]) }}</b>
            </button>
          </nav>
          <p class="hint flex flex-wrap items-center gap-x-3">
            <span class="inline-flex items-center gap-1"><Icon name="clock" size="xs" />{{ t('callRisk.window') }}</span>
            <span v-if="!activity" class="inline-flex items-center gap-1 text-teal-700 dark:text-teal-300"><Icon name="checkCircle" size="xs" />{{ t('callRisk.confirmed') }} {{ report.queue.confirmed || 0 }}</span>
            <span>{{ t('callRisk.sourceCount', { n: number(report.sources) }) }}</span>
            <span>{{ t('callRisk.updated', { time: displayTime(report.as_of) }) }}</span>
          </p>
          <div class="flex items-center gap-4">
            <button class="link inline-flex items-center gap-1" :aria-expanded="showHistory" @click="showHistory = !showHistory">
              <Icon name="chartBar" size="sm" />{{ t('callRisk.history') }}<Icon :name="showHistory ? 'chevronUp' : 'chevronDown'" size="xs" />
            </button>
            <button class="link inline-flex items-center gap-1" :aria-expanded="showRules" @click="showRules = !showRules">
              <Icon name="infoCircle" size="sm" />{{ t('callRisk.rules') }}<Icon :name="showRules ? 'chevronUp' : 'chevronDown'" size="xs" />
            </button>
          </div>
        </div>
        <RiskObservations v-if="showHistory" :params="params" />
        <aside v-if="showRules" class="card space-y-2 p-4 leading-6">
          <p v-for="kind in kinds" :key="kind"><b class="mr-2">{{ title(kind) }}</b>{{ why(kind) }}</p>
          <p>{{ t(activity ? 'callRisk.grading' : 'callRisk.dailyGrade') }}</p>
          <p v-if="activity">{{ t('callRisk.rotationRule') }} {{ t('callRisk.spendRule') }}</p>
          <p>{{ t('callRisk.reviewRule') }}</p>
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
          <Icon :name="eligible ? 'checkCircle' : 'globe'" size="xl" class="mb-3 text-gray-400" />
          <h2 class="font-semibold">{{ t('callRisk.' + empty) }}</h2>
          <p class="hint mt-2 max-w-lg">{{ t('callRisk.' + empty + 'Hint') }}</p>
          <div v-if="queue === 'focus' && counts.low" class="mt-4">
            <button type="button" class="btn btn-secondary btn-sm" @click="chooseQueue('low')">
              {{ t('callRisk.expandLow', { n: number(counts.low) }) }} <Icon name="chevronDown" size="xs" />
            </button>
          </div>
        </div>
        <div v-else class="workspace grid items-start gap-4">
          <div class="min-w-0 space-y-4" :class="{ 'single-alert': report.signals.length === 1 && selected }">
            <section class="card overflow-hidden">
              <div class="flex flex-wrap items-center justify-between gap-2 p-4">
                <h2 class="font-semibold">{{ t('callRisk.queue') }} <span class="hint ml-1">{{ visible.length }}</span></h2>
                <select v-model="filter" :aria-label="t('callRisk.queue')" class="input !w-auto !px-2 !py-1.5 !text-xs" @change="selectedIndex = 0">
                  <option v-for="tab in filters" :key="tab" :value="tab">{{ t('callRisk.' + (!activity && tab === 'spread' ? 'oneKey' : tab)) }}</option>
                </select>
              </div>
              <div v-if="!activity" class="flex flex-wrap gap-2 px-4 pb-3">
                <input v-model.trim="search" type="search" :aria-label="t('callRisk.search')" :placeholder="t('callRisk.search')" class="input min-w-0 !w-auto flex-1 !px-2 !py-1.5 !text-xs" @input="selectedIndex = 0" />
                <select v-model="feedback" :aria-label="t('callRisk.owner')" class="input !w-auto !px-2 !py-1.5 !text-xs" @change="selectedIndex = 0">
                  <option v-for="state in ['allStates','unconfirmed','deferred','confirmed','noNotice']" :key="state" :value="state">{{ t('callRisk.' + state) }}</option>
                </select>
              </div>
              <p v-if="report.signals.length < counts[queue]" class="hint px-4 pb-3">{{ t('callRisk.truncated', { total: counts[queue], shown: report.signals.length }) }}</p>
              <p v-if="!visible.length" class="hint px-4 pb-6">{{ t('callRisk.noMatch') }}</p>
              <div class="queue">
                <button v-for="(row, index) in visible" :key="row.id" class="signal" :aria-pressed="index === selectedIndex" @click="select(index)">
                  <span class="flex flex-wrap items-center justify-between gap-2">
                    <span class="severity" :class="row.level">{{ t('callRisk.' + (!activity && row.level === 'low' ? 'onlyWatch' : row.level)) }}</span>
                    <time class="hint tabular-nums">{{ shortTime(row.last_at) }}</time>
                  </span>
                  <template v-if="row.key_id">
                    <span class="mt-2 block truncate font-semibold" :title="row.key_name">Key #{{ row.key_id }}{{ row.key_name ? ' · ' + row.key_name : '' }}</span>
                    <span class="mt-1 block text-xs">{{ t('callRisk.sourceN', { n: row.count }) }} · {{ t(row.overlap ? 'callRisk.overlap' : 'callRisk.oneKey') }}</span>
                    <span class="hint mt-1 flex justify-between">
                      <span :class="{ 'text-teal-700 dark:text-teal-300': row.owner_decision === 'normal' }">{{ t('callRisk.' + ownerState(row)) }}</span>
                      <span>{{ t('callRisk.keyCost') }} {{ cost(row.recent_cost) }}</span>
                    </span>
                  </template>
                  <span v-else class="mt-2 block font-semibold">{{ title(row.kind) }}</span>
                  <span v-if="row.review" class="hint mt-1 block">{{ t('callRisk.' + row.review.decision) }}</span>
                  <span v-if="row.campaign_id" class="hint mt-1 block truncate">{{ campaignName(row.campaign_id) }}</span>
                  <span class="mt-2 flex flex-wrap justify-between gap-1 text-xs tabular-nums">
                    <span>{{ row.kind === 'many_sources' ? user(row.evidence[0].user_id) : origin(row.evidence[0].source) }}</span>
                    <b class="font-medium">{{ compact(row.tokens) }} Token</b>
                  </span>
                </button>
              </div>
            </section>
            <aside v-if="selected" class="desktop-note space-y-2 px-2">
              <h3 class="inline-flex items-center gap-1.5 font-medium"><Icon name="shield" size="sm" />{{ t('callRisk.nextTitle') }}</h3>
              <p class="hint">{{ t('callRisk.next.' + selected.kind) }}</p>
              <p v-if="activity" class="hint">{{ t('callRisk.periodHint') }}</p>
              <p v-else class="hint">{{ t('callRisk.dailyLogs') }}</p>
            </aside>
          </div>
          <section v-if="selected" ref="detail" class="card detail min-w-0 scroll-mt-24 space-y-3 p-4" :aria-label="t('callRisk.selected')">
            <div class="flex flex-wrap items-start justify-between gap-3">
              <div>
                <div class="flex flex-wrap items-center gap-2">
                  <span class="severity" :class="selected.level">{{ t('callRisk.' + (!activity && selected.level === 'low' ? 'onlyWatch' : selected.level)) }}</span>
                  <h2 class="text-base font-semibold">{{ title(selected.kind) }}</h2>
                  <span v-if="selected.key_id" class="hint">{{ t('callRisk.' + ownerState(selected)) }}</span>
                </div>
                <p v-if="selected.key_id" class="mt-1 break-all font-medium">Key #{{ selected.key_id }}{{ selected.key_name ? ' · ' + selected.key_name : '' }}</p>
                <p v-if="selected.campaign_id" class="mt-1 flex flex-wrap items-center gap-x-3 font-medium">
                  {{ campaignName(selected.campaign_id) }}
                  <button v-if="campaign !== selected.campaign_id" class="link" @click="focusCampaign(selected.campaign_id)">{{ t('callRisk.campaignCalls') }}</button>
                </p>
              </div>
              <div class="flex flex-wrap gap-x-6 gap-y-1">
                <div v-for="stat in details" :key="stat.label">
                  <span class="hint block">{{ t('callRisk.' + stat.label) }}</span>
                  <strong class="text-base font-semibold tabular-nums">{{ stat.value }}</strong>
                </div>
              </div>
            </div>
            <div class="hint">
              {{ why(selected.kind) }}
              <span v-if="selected.also_shared">{{ t('callRisk.alsoShared') }}</span>
            </div>
            <div class="review-row">
              <div class="indicators">
                <span v-if="selected.rotation">{{ t('callRisk.rotated', { n: selected.rotation }) }}</span>
                <span v-if="selected.same_model">{{ t('callRisk.sameModel') }}</span>
                <span v-if="selected.near_limit">{{ t('callRisk.spent', { n: selected.near_limit }) }}</span>
                <span v-if="selected.level === 'low'">{{ t('callRisk.networkOnly') }}</span>
                <span v-else-if="selected.kind === 'many_sources'">{{ t('callRisk.recentVolume', { n: compact(selected.recent_tokens) }) }}</span>
                <span v-else-if="!selected.rotation && selected.heavy && selected.heavy >= 3">{{ t('callRisk.heavy', { n: selected.heavy }) }}</span>
                <span v-else-if="!selected.rotation">{{ t('callRisk.clusterHint') }}</span>
              </div>
              <CallRiskReview :key="selected.id" :signal="selected" :params="params" @updated="onReviewed" />
            </div>
            <CallFlow :signal="selected" @inspect="inspect" />
            <div class="flex flex-wrap items-center justify-between gap-x-2 gap-y-1">
              <h3 class="font-semibold">{{ t('callRisk.evidence') }}</h3>
              <span v-if="selected.overlap" class="inline-flex items-center gap-1.5 text-xs text-rose-700 dark:text-rose-300"><i class="dot urgent-dot" />{{ t('callRisk.aligned') }}</span>
              <span class="hint">{{ t('callRisk.minuteHint') }}</span>
            </div>
            <p v-if="selected.evidence.length < selected.count" class="hint">{{ t('callRisk.truncated', { total: selected.count, shown: selected.evidence.length }) }}</p>
            <ol class="divide-y divide-gray-100 dark:divide-dark-700">
              <li v-for="(row, i) of selected.evidence" :key="row.user_id + row.source" tabindex="-1"
                :data-row="i" class="evidence" :class="{ aligned: !activity && spread, focused: inspected === row, concurrent: (selected.overlap || 0) & row.minutes }">
                <div class="who">
                  <span v-if="row.turn" class="turn" :style="{ backgroundColor: laneColor(i) }">{{ row.turn }}</span>
                  <strong>{{ spread ? origin(row.source) : user(row.user_id) }}</strong>
                  <template v-if="!activity">
                    <span v-if="(selected.overlap || 0) & row.minutes" class="ml-1 text-xs font-medium text-rose-700 dark:text-rose-300">{{ t('callRisk.duplicate') }}</span>
                    <p v-if="!spread" class="flex max-w-56 flex-wrap gap-2">
                      <RouterLink v-for="key in row.key_ids" :key="key" class="link" :to="usage(row.user_id, undefined, key)">Key #{{ key }}</RouterLink>
                    </p>
                    <p v-if="!spread" class="hint">{{ t('callRisk.register') }} · {{ row.registration || t('callRisk.unknown') }}</p>
                    <p v-if="row.registration === row.source" class="text-xs text-teal-700 dark:text-teal-300">{{ t('callRisk.matches') }}</p>
                  </template>
                  <p v-else class="hint">{{ t('callRisk.keys', { n: row.keys }) }}</p>
                  <p v-if="row.near_limit" class="text-xs text-amber-700 dark:text-amber-300">{{ t('callRisk.nearLimit') }}</p>
                </div>
                <div class="timing">
                  <div class="minutes" :style="{ '--lane': laneColor(i) }" role="img" :aria-label="t('callRisk.recentCalls', { n: row.recent })">
                    <span v-for="(time, minute) of minutes" :key="minute" :title="time + ' · ' + t(row.minutes & (1 << minute) ? 'callRisk.activeMinute' : 'callRisk.blankMinute')"
                      :class="{ lit: row.minutes & (1 << minute), collision: (selected.overlap || 0) & row.minutes & (1 << minute) }" />
                  </div>
                  <span class="hint flex flex-wrap justify-between gap-x-2 tabular-nums">
                    <span>{{ t('callRisk.recentCalls', { n: number(row.recent) }) }}</span>
                    <span>{{ clock(row.first_at) }} – {{ clock(row.last_at) }}</span>
                  </span>
                </div>
                <div class="usage tabular-nums">
                  <span v-if="!activity" class="hint block">{{ t('callRisk.keyCost') }} · {{ cost(row.recent_cost) }}</span>
                  <strong class="text-sm" :title="number(row.tokens)">{{ compact(row.tokens) }} Token</strong>
                  <span class="hint block" :title="t('callRisk.tokenRatio', { used: number(row.tokens), total: number(row.total_tokens) })">
                    {{ t('callRisk.accountBreakdown', { calls: number(row.requests), share: percent(row.tokens, row.total_tokens) }) }}
                  </span>
                </div>
                <div v-if="!spread && activity && selected.campaign_id" class="reward">
                  <div>
                    <span class="amount">{{ rewardLabel(row) }}</span>
                    <div class="flex flex-wrap gap-x-3">
                      <RouterLink class="link" :to="usage(row.user_id, selected.campaign_id)">{{ t('callRisk.logs') }}</RouterLink>
                      <RouterLink class="link" :to="rewards(selected.campaign_id, row.user_id)">{{ t('callRisk.review') }}</RouterLink>
                    </div>
                  </div>
                  <button v-if="canFreeze(row)" class="freeze" @click="freeze = row"><Icon name="lock" size="xs" />{{ t('callRisk.freeze') }}</button>
                </div>
                <RouterLink v-else-if="!spread" class="link" :to="usage(row.user_id)">{{ t('callRisk.logs') }}</RouterLink>
              </li>
            </ol>
            <div v-if="spread" class="reward single-reward">
              <div class="flex flex-wrap items-center gap-x-4">
                <strong>{{ user(selected.evidence[0].user_id) }}</strong>
                <span v-if="!activity" class="hint">{{ t('callRisk.register') }} · {{ selected.evidence[0].registration || t('callRisk.unknown') }}</span>
                <span v-if="activity" class="amount">{{ rewardLabel(selected.evidence[0]) }}</span>
                <RouterLink class="link" :to="usage(selected.evidence[0].user_id, selected.campaign_id, selected.key_id)">{{ t('callRisk.logs') }}</RouterLink>
                <RouterLink v-if="activity && selected.campaign_id" class="link" :to="rewards(selected.campaign_id, selected.evidence[0].user_id)">{{ t('callRisk.review') }}</RouterLink>
              </div>
              <button v-if="canFreeze(selected.evidence[0])" class="freeze" @click="freeze = selected.evidence[0]"><Icon name="lock" size="xs" />{{ t('callRisk.freeze') }}</button>
            </div>
            <p class="hint">{{ t('callRisk.interval') }}</p>
            <p class="hint mobile-note">{{ t('callRisk.next.' + selected.kind) }} {{ t(activity ? 'callRisk.periodHint' : 'callRisk.dailyLogs') }}</p>
          </section>
        </div>
        <p v-if="!showRules" class="hint">{{ t('callRisk.limits') }}</p>
      </template>
    </div>
    <FreezeBalanceDialog v-if="freeze && activity && selected?.campaign_id && canFreeze(freeze)" :row="freeze" :kind="selected.kind"
      :id="selected.campaign_id" :campaign="campaignName(selected.campaign_id)" @close="freeze = undefined" @frozen="onFrozen" @reload="load()" />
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
import { getCallRisk, type CallRiskFilter, type CallRiskReport, type CallEvidence, type CallSignal, type RiskQueue, type ReviewAction } from '@/api/admin/callRisk'
import { displayTime } from '@/features/activities/format'
import CallFlow, { laneColor } from './risk/CallFlow.vue'
import CallRiskReview from './risk/CallRiskReview.vue'
import RiskObservations from './risk/RiskObservations.vue'
import FreezeBalanceDialog from './risk/FreezeBalanceDialog.vue'

const { t, locale } = useI18n()
const auth = useAuthStore()
const compliance = useAdminComplianceStore()
const route = useRoute()
const scopes = ['activity', 'daily'] as const
const paths = { activity: '/admin/risk-control/calls', daily: '/admin/risk-control/daily' }
const activity = computed(() => !auth.isSimpleMode && route.path !== paths.daily)
const scope = computed(() => activity.value ? 'activity' : 'daily')
const queues = ['focus', 'low', 'handled'] as const
const queue = ref<RiskQueue>('focus')
const filters = computed(() => ['allSignals', ...(queue.value === 'focus' ? ['high', 'medium'] : []),
  ...(activity.value ? ['invite_cluster'] : []), 'shared', 'spread'])
const kinds = computed(() => activity.value ? ['invite_cluster', 'shared_source', 'many_sources'] : ['shared_source', 'many_sources'])
const groups = ref<{ id: number; name: string }[]>([])
const campaigns = ref<Activity[]>([])
const filter = ref('allSignals')
const group = ref(0)
const campaign = ref(0)
const params = computed<CallRiskFilter>(() => ({
  scope: scope.value, queue: queue.value, group_id: group.value || undefined, campaign_id: activity.value && campaign.value || undefined
}))
const busy = ref(false)
const showRules = ref(false)
const showHistory = ref(false)
const problem = ref('')
const notice = ref('')
const optionError = ref(false)
const report = ref<CallRiskReport>()
const detail = ref<HTMLElement>()
const freeze = ref<CallEvidence>()
const inspected = ref<CallEvidence>()
const selectedIndex = ref(0)
const search = ref('')
const feedback = ref('allStates')
const title = (kind: string) => t('callRisk.' + (!activity.value && kind === 'many_sources' ? 'oneKey' : kind))
const why = (kind: string) => t(!activity.value && kind === 'many_sources' ? 'callRisk.dailyRule' : 'callRisk.why.' + kind)
const cost = (amount?: number) => amount == null ? '—' : '$' + amount.toFixed(2)
const ownerState = (s: CallSignal) => !s.key_id ? 'noNotice' : s.owner_decision === 'normal' ? 'confirmed' : s.owner_decision === 'snooze' ? 'deferred' : 'unconfirmed'
const matching = computed(() => campaigns.value.filter(item => !group.value || group.value === item.group_id))
const counts = computed(() => {
  const q = report.value?.queue
  return { focus: q ? q.high + q.medium : 0, low: q?.low || 0, handled: q?.handled || 0 }
})
const eligible = computed(() => (report.value?.verified ?? 0) - (report.value?.proxy_requests ?? 0))
const empty = computed(() => {
  if (!report.value?.requests) return 'noTraffic'
  if (!eligible.value) return 'noCoverage'
  if (queue.value === 'handled') return 'noHandled'
  if (queue.value === 'low') return 'noLow'
  return counts.value.low || counts.value.handled ? 'caughtUp' : 'quiet'
})
const visible = computed(() => (report.value?.signals ?? []).filter(s => {
  const query = search.value.replace(/^#/, '').toLowerCase()
  if (!activity.value && feedback.value !== 'allStates' && ownerState(s) !== feedback.value) return false
  if (!activity.value && query && !s.key_name?.toLowerCase().includes(query) && String(s.key_id) !== query && !s.evidence.some(e =>
    String(e.user_id) === query || e.key_ids?.some(id => String(id) === query))) return false
  switch (filter.value) {
    case 'high': case 'medium': return s.level === filter.value
    case 'invite_cluster': return s.kind === 'invite_cluster'
    case 'shared': return s.kind === 'shared_source'
    case 'spread': return s.kind === 'many_sources'
    default: return true
  }
}))
const selected = computed(() => visible.value[selectedIndex.value])
const spread = computed(() => selected.value?.kind === 'many_sources')
const number = (v: number) => v.toLocaleString(locale.value)
const formatter = computed(() => new Intl.NumberFormat(locale.value, { notation: 'compact', maximumFractionDigits: 2 }))
const compact = (v: number) => formatter.value.format(v)
const percent = (v: number, total: number) => total ? String(Number((100 * v / total).toFixed(1))) + '%' : '0%'
const shortTime = (date: string) => displayTime(date).slice(5)
const clock = (date: string) => displayTime(date).slice(-5)
const minutes = computed(() => {
  if (!report.value) return []
  const end = Date.parse(report.value.as_of)
  return Array.from({ length: 30 }, (_, i) => displayTime(new Date(end - (30 - i) * 60000).toISOString()))
})
const user = (id: number) => t('callRisk.user', { id })
const origin = (tag: string) => t('callRisk.source', { tag })
const campaignName = (id: number) => {
  const title = campaigns.value.find(c => c.id === id)?.title
  return title ? title + ' · #' + id : t('callRisk.campaign', { id })
}
const details = computed(() => selected.value ? [
  ...(!activity.value ? [{label:'amount30',value:cost(selected.value.recent_cost)}] : []),
  { label: 'amount', value: compact(selected.value.tokens) + ' Token' },
  { label: 'requests', value: number(selected.value.requests) }
] : [])
const rewards = (id: number, uid: number) => ({ path: '/admin/activities', query: { campaign: id, user_id: uid } })
function usage(uid: number, id?: number, keyID?: number) {
  const groupID = group.value || campaigns.value.find(c => c.id === id)?.group_id
  return { path: '/admin/usage', query: { user_id: uid, api_key_id: keyID, group_id: groupID || undefined, billing_type: activity.value ? 2 : undefined } }
}
function select(index: number) {
  selectedIndex.value = index
  inspected.value = undefined
  if (window.innerWidth < 1150) void nextTick(() => detail.value?.scrollIntoView({ block: 'start' }))
}
function inspect(row: CallEvidence) {
  inspected.value = row
  const index = selected.value?.evidence.indexOf(row)
  const target = detail.value?.querySelector<HTMLElement>('[data-row="' + index + '"]')
  target?.focus({ preventScroll: true })
  target?.scrollIntoView({ block: 'nearest' })
}
function canFreeze(row: CallEvidence) {
  return activity.value && selected.value?.campaign_id && auth.user?.id !== row.user_id && row.reward?.grant_ids.length
}
function rewardLabel(row: CallEvidence) {
  if (!row.reward) return t('callRisk.unavailable')
  const { available, frozen, held } = row.reward
  const labels = []
  if (available) labels.push(t('callRisk.available', { n: compact(available) }))
  if (frozen) labels.push(t('callRisk.frozen', { n: compact(frozen) }))
  if (!available && held) labels.push(t('callRisk.inFlight'))
  return labels.join(' · ') || t('callRisk.noBalance')
}
function onFrozen(uid: number) {
  void load(t('callRisk.done', { id: uid }))
}
function chooseQueue(name: RiskQueue) {
  if (queue.value === name) return
  queue.value = name
  void load()
}
function onReviewed(action: ReviewAction) {
  void load(t('callRisk.saved.' + action))
}
function focusCampaign(id: number) {
  campaign.value = id
  void load()
}
function changeGroup() {
  if (!matching.value.some(c => c.id === campaign.value)) campaign.value = 0
  void load()
}

let controller: AbortController | undefined
let optionsVersion = 0
async function load(message = '') {
  controller?.abort()
  freeze.value = inspected.value = undefined
  if (compliance.shouldShow) return
  const request = new AbortController()
  controller = request
  busy.value = true
  problem.value = ''
  notice.value = message
  const previous = message && selected.value
  report.value = undefined
  selectedIndex.value = 0
  if (!previous) {
    filter.value = 'allSignals'
    search.value = ''
    feedback.value = 'allStates'
  }
  try {
    const data = await getCallRisk(params.value, request.signal)
    if (request.signal.aborted) return
    if (!data.queue) throw new Error('Missing call risk queue')
    report.value = data
    if (previous) selectedIndex.value = Math.max(0, visible.value.findIndex(row => row.id === previous.id))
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
  const version = ++optionsVersion
  const [g, c] = await Promise.allSettled([getAllIncludingInactive(), activity.value ? activityAPI.admin() : undefined])
  if (version !== optionsVersion) return
  optionError.value = g.status === 'rejected' || c.status === 'rejected'
  if (g.status === 'fulfilled') groups.value = g.value
  if (c.status === 'fulfilled' && c.value) campaigns.value = c.value.items.filter(item => item.state !== 'draft')
}
watch([scope, () => route.query.campaign, () => compliance.shouldShow], ([, raw, blocked]) => {
  if (blocked) {
    controller?.abort()
    optionsVersion++
    freeze.value = undefined
    report.value = undefined
    return
  }
  const id = Number(raw)
  campaign.value = activity.value && Number.isSafeInteger(id) && id > 0 ? id : 0
  group.value = 0
  queue.value = 'focus'
  showRules.value = false
  optionError.value = false
  void refresh()
}, { immediate: true })
onBeforeUnmount(() => {
  controller?.abort()
  optionsVersion++
})
</script>

<style scoped>
.risk { @apply text-sm text-slate-900 dark:text-dark-50; container: risk / inline-size; }
.hint { @apply text-xs leading-5 text-slate-500 dark:text-dark-300; }
.link { @apply text-xs font-medium text-primary-700 hover:underline dark:text-primary-300; }
.warn { @apply rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm leading-6 text-amber-900 dark:border-amber-800 dark:bg-amber-950/30 dark:text-amber-200; }
.success { @apply flex items-center gap-2 rounded-xl bg-teal-50 px-4 py-3 text-sm text-teal-900 dark:bg-teal-950/40 dark:text-teal-200; }
.tabs { @apply inline-flex gap-1 rounded-xl border border-slate-200 bg-slate-100 p-1 dark:border-dark-700 dark:bg-dark-900; }
.tabs a { @apply inline-flex items-center gap-2 rounded-lg px-4 py-2 font-medium text-slate-600 dark:text-dark-300; }
.tabs a[aria-current] { @apply bg-white text-primary-700 shadow-sm ring-1 ring-slate-200/60 dark:bg-dark-700 dark:text-primary-300 dark:ring-dark-600; }
.selector { width: auto; max-width: min(100%, 16rem); padding-block: .55rem; }
.summary { @apply grid overflow-hidden; grid-template-columns: 1fr 1fr 1fr 1.15fr 1.3fr; }
.stat { @apply flex min-w-0 flex-col justify-between gap-1 px-5 py-3; }
.stat + .stat { @apply border-l border-slate-100 dark:border-dark-700; }
.stat .label { @apply flex items-center gap-2 text-xs font-medium text-slate-600 dark:text-dark-200; }
.stat strong { @apply block text-2xl font-semibold tabular-nums; overflow-wrap: anywhere; }
.stat small { @apply text-sm font-normal text-slate-500 dark:text-dark-300; }
.dot { @apply inline-block h-2 w-2 rounded-full; }
.urgent-dot { @apply bg-rose-500; }
.urgent-text { @apply text-rose-700 dark:text-rose-400; }
.watch-dot { @apply bg-amber-500; }
.ratio-line { @apply my-2 h-1.5 overflow-hidden rounded-full bg-slate-100 dark:bg-dark-600; }
.ratio-line i { @apply block h-full rounded-full bg-indigo-500 dark:bg-indigo-400; }
.coverage { @apply flex-row items-center justify-start gap-4; }
.coverage svg { @apply h-12 w-12 shrink-0 fill-none stroke-slate-100 dark:stroke-dark-600; stroke-width: 4px; }
.coverage .actual { stroke: #0dafa2; }
.workspace { grid-template-columns: minmax(15.5rem, .69fr) minmax(0,2fr); }
.queue { max-height: 37rem; overflow-y: auto; }
.signal { @apply block w-full border-t border-slate-100 p-4 text-left hover:bg-slate-50 dark:border-dark-700 dark:hover:bg-dark-700; }
.signal[aria-pressed=true] { @apply bg-primary-50 shadow-[inset_3px_0_0_0_currentColor] shadow-primary-500 dark:bg-primary-900/20; }
.severity { @apply rounded-md bg-amber-50 px-2 py-1 text-xs font-medium text-amber-800 dark:bg-amber-950/60 dark:text-amber-200; }
.severity.high { @apply bg-rose-50 text-rose-700 dark:bg-rose-950/60 dark:text-rose-200; }
.severity.low { @apply bg-slate-100 text-slate-600 dark:bg-dark-600 dark:text-dark-100; }
.inbox { @apply flex max-w-full items-center gap-1; }
.inbox button { @apply inline-flex items-center gap-1.5 rounded-lg px-3 py-2 text-sm font-medium text-slate-600 hover:bg-slate-100 dark:text-dark-200 dark:hover:bg-dark-700; }
.inbox b { @apply rounded-md bg-slate-100 px-1.5 py-0.5 text-xs font-semibold tabular-nums text-slate-600 dark:bg-dark-700 dark:text-dark-200; }
.inbox button[aria-pressed=true] { @apply bg-primary-50 text-primary-800 dark:bg-primary-900/30 dark:text-primary-300; }
.inbox button[aria-pressed=true] b { @apply bg-primary-600 text-white; }
.review-row { @apply flex flex-wrap items-center justify-between gap-2; }
.indicators { @apply flex flex-wrap gap-1.5; }
.indicators span { @apply rounded-md bg-indigo-50 px-2 py-1 text-xs font-medium text-indigo-800 dark:bg-indigo-500/10 dark:text-indigo-200; }
.turn { @apply mr-1 inline-grid h-4 w-4 place-items-center rounded-full text-[11px] font-semibold text-slate-950; }
.detail { container-type: inline-size; }
.mobile-note { display:none; }
.evidence { @apply grid items-center gap-x-4 gap-y-2 py-2.5; grid-template-columns: minmax(5.5rem,auto) minmax(10rem,1fr) minmax(6.5rem,auto) auto; scroll-margin-block: 7rem 2rem; }
.evidence.focused { @apply rounded-lg bg-teal-50 ring-4 ring-teal-50 dark:bg-teal-950/40 dark:ring-teal-950/40; }
.who { @apply min-w-0 text-sm; overflow-wrap:anywhere; }
.timing { min-width: 0; }
.minutes { display:grid; grid-template-columns:repeat(30,minmax(0,1fr)); gap:2px; margin-bottom: .3rem; }
.minutes span { @apply h-4 rounded-sm bg-slate-100 dark:bg-dark-600; }
.minutes span.lit { background-color: var(--lane); }
.reward { @apply flex flex-wrap items-center justify-between gap-x-3 gap-y-2; }
.single-reward { @apply rounded-xl bg-slate-50 p-3 dark:bg-dark-900/50; }
.amount { @apply block text-xs font-semibold leading-5 tabular-nums; }
.freeze { @apply inline-flex shrink-0 items-center justify-center gap-1.5 rounded-lg border border-rose-200 bg-rose-50 px-3 py-2 text-xs font-semibold text-rose-700 hover:bg-rose-100 disabled:opacity-50 dark:border-rose-800/60 dark:bg-rose-950/40 dark:text-rose-300 dark:hover:bg-rose-950; }
@container (max-width: 1040px) {
  .coverage svg { width: 2.2rem; height: 2.2rem; }
  .stat { padding: .85rem; }
  .stat strong { font-size: 1.35rem; }
}
@container risk (max-width: 885px) {
  .summary { grid-template-columns: repeat(4, minmax(0, 1fr)); }
  .coverage { grid-column: 1 / -1; padding-block: .6rem; }
  .stat.coverage { border-left:0; @apply border-t border-slate-100 dark:border-dark-700; }
  .coverage div { display:flex; flex-wrap:wrap; align-items:center; gap:.2rem .65rem; }
  .coverage strong { margin:0; font-size:1rem; }
  .coverage svg { width:1.7rem;height:1.7rem; }
  .workspace { grid-template-columns:minmax(0,1fr); }
  .queue { display:flex; max-height:none; overflow-x:auto; }
  .signal { min-width: min(100%,17rem); flex:1; }
  .desktop-note, .single-alert { display:none; }
  .mobile-note { display:block; }
}
@container (max-width: 765px) {
  .evidence { column-gap:.65rem; grid-template-columns: minmax(4rem,auto) minmax(8rem,1fr) minmax(5.2rem,auto) auto; }
  .reward { column-gap:.5rem; }
  .freeze { padding-inline:.6rem; }
}
@container (max-width: 595px) {
  .evidence { grid-template-columns: minmax(6.3rem,auto) minmax(0,1fr) auto; }
  .evidence .reward { grid-column:1/-1; justify-content:flex-end; }
  .evidence .reward > div { display:flex; flex-wrap:wrap; gap:.7rem; align-items:center; margin-right:auto; }
}
@container (max-width: 555px) {
  .inbox { width:100%; justify-content:space-between; }
  .inbox button { padding:.45rem .35rem; gap:.3rem; font-size:.8rem; }
  .tabs, .tools { width:100%; }
  .tabs a { flex:1; justify-content:center; padding-inline:.25rem; }
  .tools .selector { max-width:100%; flex:1 1 8rem; min-width:0; }
  .summary { grid-template-columns: repeat(2,minmax(0,1fr)); }
  .stat:nth-child(n+3) { @apply border-t border-slate-100 dark:border-dark-700; }
  .stat:nth-child(odd) { border-left:0; }
  .stat strong { font-size:1.25rem; margin:0; }
  .evidence { grid-template-columns:minmax(0,1fr) auto; }
  .evidence .timing { grid-row:2; grid-column:1/-1; }
  .evidence .usage { text-align:right; }
  .evidence .reward { justify-content:space-between; }
  .evidence .reward > div { display:block; }
  .minutes span { height:.8rem; }
}
@container (min-width: 650px) {
  .evidence.aligned { grid-template-columns: 12rem minmax(0,1fr) 9rem; }
}
@container (max-width: 649px) {
  .evidence.aligned { grid-template-columns:minmax(0,1fr) auto; }
  .evidence.aligned .timing { grid-row:2; grid-column:1/-1; }
  .evidence.aligned .usage { text-align:right; }
}
.minutes span.collision { @apply bg-rose-500 dark:bg-rose-400; }
.concurrent .who strong { @apply text-rose-800 dark:text-rose-300; }
</style>

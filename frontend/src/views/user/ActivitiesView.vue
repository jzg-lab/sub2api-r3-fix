<template>
  <AppLayout>
    <div class="mx-auto max-w-6xl space-y-6">
      <div class="flex items-center justify-between gap-1 border-b border-gray-200 dark:border-dark-700 sm:gap-3">
        <div class="activity-tabs flex min-w-0 flex-1 flex-wrap items-center justify-between gap-x-2 sm:justify-start sm:gap-x-8">
          <button v-for="key in filters" :key="key" class="filter" :aria-pressed="filter === key" @click="filter = key">
            {{ t('activities.filters.' + key) }}
          </button>
          <button class="filter" :aria-pressed="filter === 'rewards'" @click="filter = 'rewards'">{{ t('activities.progress') }}</button>
        </div>
        <button class="mb-2 rounded-lg p-2 text-gray-500 hover:bg-gray-100 dark:text-dark-300 dark:hover:bg-dark-700" :aria-label="t('activities.refresh')" :disabled="loading" @click="load">
          <Icon name="refresh" size="sm" :class="{ 'animate-spin': loading }" />
        </button>
      </div>
      <p v-if="error" class="text-sm text-red-600" role="alert">{{ t('activities.loadError') }}
        <button class="underline" @click="load">{{ t('activities.retry') }}</button>
      </p>
      <p v-else-if="!loaded" role="status" class="py-12 text-center">{{ t('activities.loading') }}</p>
      <section v-else-if="filter === 'rewards'" class="card divide-y divide-gray-100 px-5 dark:divide-dark-700">
        <h2 class="py-4 font-semibold">{{ t('activities.rewardHistory') }}</h2>
        <p v-if="!rewards.length" class="py-10 text-center text-sm text-gray-500 dark:text-dark-300">{{ t('activities.noHistory') }}</p>
        <div v-for="entry in rewards" :key="entry.id" class="flex flex-wrap items-center justify-between gap-3 py-4">
          <div class="min-w-0">
            <h3 class="break-words font-semibold">{{ entry.title }}</h3>
            <p class="mt-1 break-words text-sm text-gray-500 dark:text-dark-300">{{ entry.group_name }}</p>
          </div>
          <button class="btn btn-secondary btn-sm" @click="open(entry, 'progress')">{{ t('activities.previousReward') }}<Icon name="arrowRight" size="sm" /></button>
        </div>
      </section>
      <p v-else-if="!visible.length && !evergreen" class="card py-14 text-center text-sm text-gray-500 dark:text-dark-300">
        {{ t('activities.empty') }}
      </p>
      <ActivityCard v-for="item in visible" :key="item.id" :item="item">
        <div class="mt-5 flex flex-wrap items-center gap-x-5 gap-y-3">
          <button v-if="item.phase === 'active'" class="invite-link" @click="open(item, 'share')">
            {{ t('activities.share') }} <Icon name="arrowRight" size="sm" />
          </button>
          <button v-if="item.phase !== 'upcoming'" class="detail-link" @click="open(item, 'progress')">{{ t('activities.progress') }}</button>
          <button class="rules-link detail-link" @click="open(item, 'view')">{{ t('activities.view') }}</button>
        </div>
      </ActivityCard>
      <div v-if="evergreen" class="grid gap-4 md:grid-cols-2">
        <RouterLink v-for="entry of daily" :key="entry.name" :to="entry.path" class="daily card group" :class="entry.name">
          <span class="stamp"><Icon :name="entry.icon" size="xl" /></span>
          <div class="min-w-0 flex-1">
            <h2 class="text-lg font-semibold">{{ t('dashboard.' + entry.name + '.title') }}</h2>
            <p class="mt-1 text-sm leading-6 text-gray-500 dark:text-dark-300">{{ t('activities.' + entry.name) }}</p>
          </div>
          <Icon name="chevronRight" class="text-gray-400 group-hover:text-primary-500" />
        </RouterLink>
      </div>
    </div>
    <BaseDialog :show="!!detail" :title="detail?.title ?? ''" width="wide" @close="close">
      <template v-if="detail">
        <nav v-if="campaign" class="mb-5 flex flex-wrap gap-x-5 gap-y-2 border-b border-gray-200 dark:border-dark-700">
          <button v-for="name of panels" :key="name" class="filter" :aria-pressed="panel === name" @click="open(detail, name)">{{ t('activities.' + name) }}</button>
        </nav>
        <RewardRules v-if="panel === 'view' && campaign" :item="campaign" />
        <p v-else-if="problem" role="alert" class="text-sm text-red-600">{{ problem }} <button class="underline" @click="open(detail, panel)">{{ t('activities.retry') }}</button></p>
        <p v-else-if="!progress" role="status">{{ t('activities.loading') }}</p>
        <InvitationShare v-else-if="panel === 'share' && campaign && progress.code" :item="campaign" :code="progress.code" />
        <RewardProgress v-else :key="detail.id" :item="detail" :progress="progress" @updated="onUpdate" />
      </template>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, onMounted, onBeforeUnmount, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { activityAPI, type Activity, type ActivityProgress, type ActivityRewardEntry } from '@/api/activities'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ActivityCard from '@/features/activities/ActivityCard.vue'
import RewardRules from '@/features/activities/RewardRules.vue'
import { currentPhase } from '@/features/activities/format'

const InvitationShare = defineAsyncComponent(() => import('@/features/activities/InvitationShare.vue'))
const RewardProgress = defineAsyncComponent(() => import('@/features/activities/RewardProgress.vue'))
const route = useRoute()
type Panel = 'view' | 'share' | 'progress'
const panel = ref<Panel>('view')
const progress = ref<ActivityProgress>()
const problem = ref('')
let request = 0
const { t } = useI18n()
const filters = ['all', 'active', 'upcoming', 'ended'] as const
const daily = [
  { path: '/activities/checkin', icon: 'calendar', name: 'checkin' },
  { path: '/activities/checkin#gift-box', icon: 'gift', name: 'boxes' }
] as const
const filter = ref<typeof filters[number] | 'rewards'>(route.query.tab === 'rewards'
  ? 'rewards' : filters.find(key => key === route.query.tab) ?? 'all')
const evergreen = computed(() => filter.value === 'all' || filter.value === 'active')
const selected = ref<number>()
const loading = ref(false)
const loaded = ref(false)
const error = ref(false)
const items = ref<Activity[]>([])
const rewards = ref<ActivityRewardEntry[]>([])
const now = ref(Date.now())
const campaign = computed(() => items.value.find(item => item.id === selected.value))
const detail = computed(() => campaign.value ?? rewards.value.find(item => item.id === selected.value))
const panels = computed<Panel[]>(() => detail.value?.phase === 'active'
  ? ['share', 'progress', 'view'] : detail.value?.phase === 'upcoming' ? ['view'] : ['progress', 'view'])
const order = ['active', 'upcoming', 'paused', 'exhausted', 'ended']
const visible = computed(() => items.value.map(item => ({ ...item, phase: currentPhase(item, now.value) }))
  .filter(item => filter.value === 'all' || item.phase === filter.value || (filter.value === 'ended' && item.phase === 'exhausted'))
  .sort((a, b) => order.indexOf(a.phase) - order.indexOf(b.phase)))
let timer: ReturnType<typeof setTimeout>
let mounted = false

function close() {
  request++
  selected.value = undefined
  progress.value = undefined
}
async function open(item: ActivityRewardEntry, name: Panel, refresh = false) {
  const seq = ++request
  selected.value = item.id
  panel.value = name
  // Keep an in-progress verification challenge mounted during background reads.
  if (!refresh) progress.value = undefined
  problem.value = ''
  if (name === 'view') return
  try {
    const data = await (name === 'share' ? activityAPI.share(item.id) : activityAPI.progress(item.id))
    if (mounted && seq === request) {
      progress.value = data
      if (name === 'share' && !rewards.value.some(r => r.id === item.id)) void load()
    }
  } catch (e) {
    if (mounted && seq === request && !refresh) {
      const err = e as { reason?: string; message?: string }
      problem.value = err.message || t('activities.loadError')
      if (err.reason === 'ACTIVITY_MISSING' || err.reason === 'ACTIVITY_UNAVAILABLE') void load()
    }
  }
}
function onUpdate(data: ActivityProgress) {
  // A successful claim supersedes an older status request.
  request++
  progress.value = data
  void load()
}

async function load() {
  if (loading.value || !mounted) return
  clearTimeout(timer)
  loading.value = true
  error.value = false
  try {
    const data = await activityAPI.list()
    if (!mounted) return
    items.value = data.items.filter(item => item.state !== 'draft' && !item.hidden)
    rewards.value = data.rewards ?? []
    if (!loaded.value && route?.query.campaign) {
      const id = Number(route.query.campaign)
      const entry = items.value.find(item => item.id === id) ?? rewards.value.find(item => item.id === id)
      if (entry) {
        if (!('rules' in entry)) filter.value = 'rewards'
        void open(entry, entry.phase === 'upcoming' ? 'view' : 'progress')
      }
    } else if (selected.value && !detail.value) {
      close()
    } else if (detail.value && !campaign.value && panel.value !== 'progress') {
      void open(detail.value, 'progress')
    } else if (detail.value && panel.value === 'share' && detail.value.phase !== 'active') {
      void open(detail.value, 'view')
    }
    loaded.value = true
    now.value = Date.parse(data.now)
    const transitions = [...items.value.flatMap(item => [Date.parse(item.starts_at), Date.parse(item.ends_at)]),
      ...rewards.value.map(item => Date.parse(item.ends_at))]
    const next = Math.min(...transitions.filter(ts => ts > now.value), now.value + 60_000)
    timer = setTimeout(onVisible, Math.max(1000, next - now.value + 100))
  } catch {
    error.value = true
    if (mounted) timer = setTimeout(onVisible, 60_000)
  } finally { loading.value = false }
}
function onVisible() {
  if (document.hidden) return
  void load()
  if (detail.value && panel.value === 'progress' && progress.value) {
    void open(detail.value, 'progress', true)
  }
}
onMounted(() => {
  mounted = true
  void load()
  document.addEventListener('visibilitychange', onVisible)
})
onBeforeUnmount(() => {
  mounted = false
  clearTimeout(timer)
  document.removeEventListener('visibilitychange', onVisible)
})
</script>

<style scoped>
.filter { @apply relative whitespace-nowrap pb-4 pt-2 text-sm font-medium text-gray-500 transition-colors hover:text-gray-900 dark:text-dark-300 dark:hover:text-white; }
@media (max-width: 375px) {
  .activity-tabs { column-gap: .25rem; }
  .activity-tabs .filter { font-size: .8rem; }
}
@media (max-width: 350px) {
  .activity-tabs .filter { font-size: .75rem; }
}
.filter[aria-pressed="true"] { @apply text-primary-700 dark:text-primary-300; }
.filter[aria-pressed="true"]::after { content: ''; position: absolute; inset: auto 0 0; height: 3px; border-radius: 2px; background: currentColor; }
.invite-link { display: inline-flex; align-items: center; gap: .75rem; background: linear-gradient(110deg, #ffe9b7, #edc27a); color: #281e14; padding: 11px 20px; font-size: .9rem; font-weight: 600; border-radius: .75rem; }
.invite-link:hover { filter: brightness(1.06); }
.detail-link { color: #fff1d2; font-size: .875rem; padding: 10px 0; }
.detail-link:hover { text-decoration: underline; text-underline-offset: .35rem; }
.invite-link:focus-visible,.detail-link:focus-visible { outline: 2px solid white; outline-offset: 4px; }
.daily { display: flex; padding: clamp(16px,2.4vw,28px); align-items: center; gap: 1rem; }
.stamp { display: grid; place-items: center; flex-shrink: 0; border-radius: 1rem; width: 3.4rem; height: 3.4rem; }
.checkin .stamp { @apply bg-teal-50 text-teal-700 dark:bg-teal-900/40 dark:text-teal-300; }
.boxes .stamp { @apply bg-amber-50 text-amber-700 dark:bg-amber-900/40 dark:text-amber-300; }
</style>

<template>
  <AppLayout>
    <div class="mx-auto max-w-6xl space-y-6">
      <div class="flex items-center justify-between gap-3 border-b border-gray-200 dark:border-dark-700">
        <div class="flex gap-5 overflow-auto sm:gap-8">
          <button v-for="key in filters" :key="key" class="filter" :aria-pressed="filter === key" @click="filter = key">
            {{ t('activities.filters.' + key) }}
          </button>
        </div>
        <button class="mb-2 rounded-lg p-2 text-gray-500 hover:bg-gray-100 dark:text-dark-300 dark:hover:bg-dark-700" :aria-label="t('activities.refresh')" :disabled="loading" @click="load">
          <Icon name="refresh" size="sm" :class="{ 'animate-spin': loading }" />
        </button>
      </div>
      <p v-if="error" class="text-sm text-red-600" role="alert">{{ t('activities.loadError') }}
        <button class="underline" @click="load">{{ t('activities.retry') }}</button>
      </p>
      <p v-else-if="!loaded" role="status" class="py-12 text-center">{{ t('activities.loading') }}</p>
      <p v-else-if="!visible.length && !evergreen" class="card py-14 text-center text-sm text-gray-500 dark:text-dark-300">
        {{ t('activities.empty') }}
      </p>
      <ActivityCard v-for="item in visible" :key="item.id" :item="item">
        <button class="rules-link" @click="selected = item.id">
          {{ t('activities.view') }} <Icon name="arrowRight" size="sm" />
        </button>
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
    <BaseDialog :show="!!detail" :title="detail?.title ?? ''" width="wide" @close="selected = undefined">
      <RewardRules v-if="detail" :item="detail" />
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { activityAPI, type Activity } from '@/api/activities'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ActivityCard from '@/features/activities/ActivityCard.vue'
import RewardRules from '@/features/activities/RewardRules.vue'
import { currentPhase } from '@/features/activities/format'

const { t } = useI18n()
const filters = ['all', 'active', 'upcoming', 'ended'] as const
const daily = [
  { path: '/activities/checkin', icon: 'calendar', name: 'checkin' },
  { path: '/activities/checkin#gift-box', icon: 'gift', name: 'boxes' }
] as const
const filter = ref<typeof filters[number]>('all')
const evergreen = computed(() => filter.value === 'all' || filter.value === 'active')
const selected = ref<number>()
const loading = ref(false)
const loaded = ref(false)
const error = ref(false)
const items = ref<Activity[]>([])
const now = ref(Date.now())
const detail = computed(() => items.value.find(item => item.id === selected.value))
const order = ['active', 'upcoming', 'paused', 'exhausted', 'ended']
const visible = computed(() => items.value.map(item => ({ ...item, phase: currentPhase(item, now.value) }))
  .filter(item => filter.value === 'all' || item.phase === filter.value || (filter.value === 'ended' && item.phase === 'exhausted'))
  .sort((a, b) => order.indexOf(a.phase) - order.indexOf(b.phase)))
let timer: ReturnType<typeof setTimeout>
let mounted = false

async function load() {
  if (loading.value || !mounted) return
  clearTimeout(timer)
  loading.value = true
  error.value = false
  try {
    const data = await activityAPI.list()
    if (!mounted) return
    items.value = data.items
    loaded.value = true
    now.value = Date.parse(data.now)
    const transitions = data.items.flatMap(item => [Date.parse(item.starts_at), Date.parse(item.ends_at)])
    const next = Math.min(...transitions.filter(ts => ts > now.value), now.value + 300_000)
    timer = setTimeout(onVisible, Math.max(1000, next - now.value + 100))
  } catch {
    error.value = true
  } finally { loading.value = false }
}
function onVisible() {
  if (!document.hidden) void load()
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
.filter[aria-pressed="true"] { @apply text-primary-700 dark:text-primary-300; }
.filter[aria-pressed="true"]::after { content: ''; position: absolute; inset: auto 0 0; height: 3px; border-radius: 2px; background: currentColor; }
.rules-link { display: inline-flex; align-items: center; gap: .75rem; background: linear-gradient(110deg, #ffe9b7, #edc27a); color: #281e14; padding: 11px 20px; font-size: .9rem; font-weight: 600; border-radius: .75rem; margin-top: 1.4rem; }
.rules-link:hover { filter: brightness(1.06); }
.rules-link:focus-visible { outline: 2px solid white; outline-offset: 4px; }
.daily { display: flex; padding: clamp(16px,2.4vw,28px); align-items: center; gap: 1rem; }
.stamp { display: grid; place-items: center; flex-shrink: 0; border-radius: 1rem; width: 3.4rem; height: 3.4rem; }
.checkin .stamp { @apply bg-teal-50 text-teal-700 dark:bg-teal-900/40 dark:text-teal-300; }
.boxes .stamp { @apply bg-amber-50 text-amber-700 dark:bg-amber-900/40 dark:text-amber-300; }
</style>

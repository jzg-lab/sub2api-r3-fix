<template>
  <AppLayout class="user-console-page">
    <div class="user-console signal-dashboard">
      <header class="signal-workspace-heading signal-overview-heading">
        <div class="signal-workspace-title">
          <p class="signal-workspace-index" aria-hidden="true">01 / OVERVIEW</p>
          <h1>{{ t('dashboard.overview') }}</h1>
        </div>
        <button class="btn btn-secondary btn-icon" :title="t('common.refresh')" :aria-label="t('common.refresh')" :disabled="loading || loadingCharts" @click="refreshAll">
          <Icon name="refresh" size="sm" :class="{ 'animate-spin': loading || loadingCharts }" />
        </button>
      </header>
      <TeamLinks tab="overview" class="mb-4" />
      <div v-if="benefits.length" class="mb-4 flex flex-wrap gap-2">
        <RouterLink v-for="b in benefits" :key="b.campaign_id"
          :to="showSubscriptions ? '/subscriptions' : '/activities?campaign=' + b.campaign_id"
          class="inline-flex max-w-full flex-wrap items-baseline gap-x-2 gap-y-1 rounded-lg border border-emerald-200 bg-emerald-50 px-3 py-2 text-sm hover:underline dark:border-emerald-900 dark:bg-emerald-950/30">
          <span class="break-words">{{ b.title }} · #{{ b.campaign_id }}</span>
          <strong class="font-medium tabular-nums text-emerald-700 dark:text-emerald-300">{{ t('activities.sharedTokens', { n: b.usable.toLocaleString() }) }}</strong>
          <span class="text-xs text-gray-500 dark:text-dark-300">{{ meteringText(b.metering, t) }}</span>
          <span v-if="b.next_expiry" class="text-xs text-gray-500 dark:text-dark-300">{{ t('activities.nearestExpiry', { time: displayTime(b.next_expiry) }) }}</span>
        </RouterLink>
      </div>
      <div v-if="loading" class="flex items-center justify-center py-12"><LoadingSpinner /></div>
      <template v-else-if="stats">
        <UserDashboardStats :stats="stats" :balance="user?.balance || 0" :is-simple="authStore.isSimpleMode" :platform-quotas="platformQuotas">
          <template #actions><UserDashboardQuickActions /></template>
          <template #models><UserDashboardModels :models="modelStats" :start-date="startDate" :end-date="endDate" :loading="loadingCharts" /></template>
          <template #charts>
            <UserDashboardCharts v-model:startDate="startDate" v-model:endDate="endDate" v-model:granularity="granularity" :loading="loadingCharts" :trend="trendData" :models="modelStats" @dateRangeChange="loadCharts" @granularityChange="loadCharts" @refresh="refreshAll" />
          </template>
        </UserDashboardStats>
        <div class="mt-6"><UserDashboardRecentUsage :data="recentUsage" :loading="loadingUsage" /></div>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import TeamLinks from '@/features/teams/TeamLinks.vue'
import '@/styles/user-console.css'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import UserDashboardModels from '@/components/user/dashboard/UserDashboardModels.vue'
const { t } = useI18n()
import { ref, computed, onMounted } from 'vue'; import { useAuthStore } from '@/stores/auth'; import { usageAPI, type UserDashboardStats as UserStatsType } from '@/api/usage'
import AppLayout from '@/components/layout/AppLayout.vue'; import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import UserDashboardStats from '@/components/user/dashboard/UserDashboardStats.vue'; import UserDashboardCharts from '@/components/user/dashboard/UserDashboardCharts.vue'
import UserDashboardRecentUsage from '@/components/user/dashboard/UserDashboardRecentUsage.vue'; import UserDashboardQuickActions from '@/components/user/dashboard/UserDashboardQuickActions.vue'
import type { UsageLog, TrendDataPoint, ModelStat, PlatformQuotaItem } from '@/types'
import { getMyPlatformQuotas } from '@/api/user'
import { useAppStore } from '@/stores/app'
import { activityAPI, type ActivityBenefit } from '@/api/activities'
import { displayTime, meteringText } from '@/features/activities/format'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { formatDateLocalInput } from '@/utils/format'

const appStore = useAppStore()
const authStore = useAuthStore(); const user = computed(() => authStore.user)
const stats = ref<UserStatsType | null>(null); const loading = ref(false); const loadingUsage = ref(false); const loadingCharts = ref(false)
const trendData = ref<TrendDataPoint[]>([]); const modelStats = ref<ModelStat[]>([]); const recentUsage = ref<UsageLog[]>([])
const platformQuotas = ref<PlatformQuotaItem[] | null>(null)
const benefits = ref<ActivityBenefit[]>([])
const showSubscriptions = computed(() => isFeatureFlagEnabled(FeatureFlags.subscription))
async function loadBenefits() {
  if (authStore.isSimpleMode || user.value?.enterprise) return
  try {
    benefits.value = await activityAPI.benefits('active')
  } catch {
    benefits.value = []
  }
}

const startDate = ref(formatDateLocalInput(new Date(Date.now() - 6 * 86400000))); const endDate = ref(formatDateLocalInput(new Date())); const granularity = ref<'day' | 'hour'>('day')

const loadStats = async () => { loading.value = true; try { await authStore.refreshUser(); stats.value = await usageAPI.getDashboardStats() } catch (error) { console.error('Failed to load dashboard stats:', error) } finally { loading.value = false } }
let chartRequest = 0
async function loadCharts() {
  const request = ++chartRequest
  const period = { start_date: startDate.value, end_date: endDate.value }
  loadingCharts.value = true
  try {
    const [trend, models] = await Promise.all([
      usageAPI.getDashboardTrend({ ...period, granularity: granularity.value }),
      usageAPI.getDashboardModels(period)
    ])
    if (request !== chartRequest) return
    trendData.value = trend.trend || []
    modelStats.value = models.models || []
  } catch {
    if (request !== chartRequest) return
    trendData.value = []
    modelStats.value = []
    appStore.showError(t('usage.failedToLoad'))
  } finally {
    if (request === chartRequest) loadingCharts.value = false
  }
}
const loadRecent = async () => { loadingUsage.value = true; try { const res = await usageAPI.getByDateRange(startDate.value, endDate.value); recentUsage.value = res.items.slice(0, 5) } catch (error) { console.error('Failed to load recent usage:', error) } finally { loadingUsage.value = false } }
const loadPlatformQuotas = async () => { try { const data = await getMyPlatformQuotas(); platformQuotas.value = data.platform_quotas ?? [] } catch (error) { console.warn('Failed to load platform quotas:', error); platformQuotas.value = [] } }
const refreshAll = () => { loadStats(); loadCharts(); loadRecent(); loadPlatformQuotas(); loadBenefits() }

onMounted(() => { refreshAll() })
</script>

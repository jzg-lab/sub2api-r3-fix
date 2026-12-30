<template>
  <BaseDialog :show="true" :title="group.name + ' · ' + t('activities.benefit.linked')" width="wide" @close="emit('close')">
    <p v-if="loading" role="status">{{ t('activities.loading') }}</p>
    <p v-else-if="failed" role="alert">{{ t('keys.benefitLoadError') }}</p>
    <div v-else class="divide-y divide-gray-100 dark:divide-dark-700">
      <article v-for="item in items" :key="item.campaign_id" class="space-y-3 py-4 first:pt-0">
        <div class="flex flex-wrap items-baseline justify-between gap-2">
          <h3 class="break-words font-semibold">{{ item.title }} · #{{ item.campaign_id }}</h3>
          <RouterLink :to="{ path: '/admin/activities', query: { campaign: item.campaign_id } }"
            class="text-sm text-primary-600 hover:underline dark:text-primary-400">{{ t('activities.report') }}</RouterLink>
        </div>
        <p class="text-sm text-emerald-700 dark:text-emerald-300">{{ meteringText(item.metering, t) }}</p>
        <dl class="grid grid-cols-2 gap-3 text-sm sm:grid-cols-3">
          <div v-for="field in counts" :key="field">
            <dt class="text-xs text-gray-500 dark:text-dark-300">{{ t('activities.benefit.' + field) }} · Token</dt>
            <dd class="mt-1 break-words font-medium tabular-nums">{{ item[field].toLocaleString(locale) }}</dd>
          </div>
          <div>
            <dt class="text-xs text-gray-500 dark:text-dark-300">{{ t('activities.siteCredits') }}</dt>
            <dd class="mt-1 font-semibold tabular-nums">{{ item.site_credits?.toLocaleString(locale, { maximumFractionDigits: 4 }) ?? '—' }}</dd>
          </div>
          <div>
            <dt class="text-xs text-gray-500 dark:text-dark-300">{{ t('activities.cacheShare') }}</dt>
            <dd class="mt-1 tabular-nums">{{ item.cache_hit?.toLocaleString(locale, { style: 'percent', maximumFractionDigits: 2 }) ?? '—' }}</dd>
          </div>
          <div>
            <dt class="text-xs text-gray-500 dark:text-dark-300">{{ t('activities.benefit.holders') }}</dt>
            <dd class="mt-1 tabular-nums">{{ item.holders.toLocaleString(locale) }}</dd>
          </div>
          <div>
            <dt class="text-xs text-gray-500 dark:text-dark-300">{{ t('activities.costEstimate') }}</dt>
            <dd class="mt-1 tabular-nums">{{ item.estimated_cost_usd?.toLocaleString(locale, { maximumFractionDigits: 8 }) ?? '—' }}</dd>
          </div>
        </dl>
        <p class="text-xs leading-5 text-gray-500 dark:text-dark-300">{{ t('activities.siteCreditsHint') }}</p>
      </article>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { activityAPI, type ActivityGroupBenefit } from '@/api/activities'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { meteringText } from './format'
const props = defineProps<{ group: { id: number; name: string } }>()
const emit = defineEmits<{ close: [] }>()
const { t, locale } = useI18n()
const counts = ['issued', 'logged_tokens', 'used'] as const
const items = ref<ActivityGroupBenefit[]>([])
const loading = ref(true)
const failed = ref(false)
let timer: ReturnType<typeof setInterval>
let updating = false
async function load() {
  if (updating) return
  updating = true
  try {
    items.value = await activityAPI.benefitGroups(props.group.id)
    failed.value = false
  } catch {
    failed.value = true
  } finally {
    loading.value = updating = false
  }
}
onMounted(() => {
  void load()
  timer = setInterval(() => { if (!document.hidden) void load() }, 60_000)
})
onUnmounted(() => clearInterval(timer))
</script>

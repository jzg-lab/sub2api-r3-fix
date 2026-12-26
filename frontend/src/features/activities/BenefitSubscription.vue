<template>
  <article class="flex min-w-0 flex-col overflow-hidden rounded-2xl border border-emerald-200 bg-white dark:border-emerald-900 dark:bg-dark-800">
    <header class="flex flex-wrap items-start justify-between gap-3 border-b border-gray-100 p-4 dark:border-dark-700">
      <div class="min-w-0">
        <h3 class="break-words font-semibold">{{ item.title }} · #{{ item.campaign_id }}</h3>
        <p class="mt-1 break-words text-xs text-gray-500 dark:text-dark-300">{{ item.group_name }} · {{ t('keys.groupFixed') }}</p>
      </div>
      <span class="badge badge-success">{{ t('activities.benefit.package') }}</span>
    </header>
    <div class="flex-1 space-y-4 p-4">
      <BenefitBalance :item="item" />
      <p class="text-xs leading-5 text-gray-500 dark:text-dark-300">{{ t('activities.keyHint', { group: item.group_name }) }}</p>
      <details class="text-sm" @toggle="opened = ($event.target as HTMLDetailsElement).open">
        <summary class="cursor-pointer font-medium">{{ t('activities.benefit.details') }}</summary>
        <div class="mt-3 space-y-2">
          <p v-for="key in item.keys" :key="key.id" class="flex items-baseline gap-2">
            <span class="shrink-0 text-xs text-gray-500 dark:text-dark-300">Key #{{ key.id }}</span>
            <span class="min-w-0 break-words">{{ key.name }}</span>
          </p>
          <p v-if="failed" role="alert">{{ t('keys.benefitLoadError') }}</p>
          <BenefitLots v-else-if="lots" :lots="lots" />
          <p v-else role="status">{{ t('activities.loading') }}</p>
        </div>
      </details>
    </div>
    <footer class="flex flex-wrap items-end justify-between gap-3 border-t border-gray-100 p-4 dark:border-dark-700">
      <BenefitKeyActions visible-only :id="item.campaign_id" :count="item.keys?.length || 0" :can-create="item.state === 'active'" @created="emit('created')" />
      <RouterLink class="py-2 text-sm text-primary-600 hover:underline dark:text-primary-400"
        :to="{ path: '/activities', query: { campaign: item.campaign_id } }">{{ t('activities.progress') }}</RouterLink>
    </footer>
  </article>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { activityAPI, type ActivityBenefit, type ActivityLot } from '@/api/activities'
import BenefitBalance from './BenefitBalance.vue'
import BenefitKeyActions from './BenefitKeyActions.vue'
import BenefitLots from './BenefitLots.vue'

const props = defineProps<{ item: ActivityBenefit }>()
const emit = defineEmits<{ created: [] }>()
const { t } = useI18n()
const opened = ref(false)
const lots = ref<ActivityLot[]>()
const failed = ref(false)
watch([opened, () => props.item], async ([open, item]) => {
  if (!open) return
  failed.value = false
  lots.value = undefined
  try {
    const result = await activityAPI.progress(item.campaign_id)
    if (item === props.item) lots.value = result.grants.filter(lot => lot.granted_at)
  } catch {
    if (item === props.item) failed.value = true
  }
})
</script>

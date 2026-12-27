<template>
  <div class="table-wrapper p-4 sm:p-5">
    <form class="flex flex-wrap items-center gap-2" @submit.prevent="load(1, true)">
      <input v-for="field in fields" :key="field" v-model="filters[field]" class="input !w-36"
        type="number" min="1" step="1" :aria-label="t('activities.benefit.' + field)" :placeholder="t('activities.benefit.' + field)" />
      <select v-model="filters.state" class="input !w-auto" :aria-label="t('activities.benefit.allStates')">
        <option value="">{{ t('activities.benefit.allStates') }}</option>
        <option v-for="state in states" :key="state" :value="state">{{ t('activities.benefit.state.' + state) }}</option>
      </select>
      <button class="btn btn-primary" :disabled="busy">{{ t('activities.benefit.find') }}</button>
    </form>
    <p v-if="busy" role="status" class="py-8 text-center">{{ t('activities.loading') }}</p>
    <p v-else-if="failed" role="alert" class="py-8 text-center text-red-500">{{ t('keys.benefitLoadError') }}</p>
    <p v-else-if="!items.length" class="py-8 text-center text-gray-500 dark:text-dark-300">{{ t('activities.benefit.noResults') }}</p>
    <template v-else>
      <div class="mt-4 divide-y divide-gray-100 border-y border-gray-100 dark:divide-dark-700 dark:border-dark-700">
        <article v-for="item in items" :key="item.campaign_id + '-' + item.user_id"
          class="grid items-center gap-4 py-4 lg:grid-cols-[minmax(12rem,1fr)_minmax(20rem,2fr)_auto]">
          <div class="min-w-0 space-y-1 break-words">
            <h3 class="font-medium">{{ item.title }} · #{{ item.campaign_id }}</h3>
            <p class="text-sm text-gray-500 dark:text-dark-300">{{ item.group_name }} · #{{ item.group_id }}</p>
            <p class="text-xs text-gray-500 dark:text-dark-300">{{ t('activities.benefit.user') }} #{{ item.user_id }}</p>
          </div>
          <BenefitBalance :item="item" />
          <RouterLink class="btn btn-secondary justify-self-start"
            :to="{ path: '/admin/activities', query: { campaign: item.campaign_id, user_id: item.user_id } }">
            {{ t('activities.report') }}
          </RouterLink>
        </article>
      </div>
      <div class="mt-4 flex flex-wrap items-center justify-end gap-3 text-sm">
        <span>{{ t('activities.pages', { page, count: total }) }}</span>
        <button class="btn btn-secondary" :disabled="page <= 1" @click="load(page - 1)">{{ t('activities.previous') }}</button>
        <button class="btn btn-secondary" :disabled="page * 20 >= total" @click="load(page + 1)">{{ t('activities.next') }}</button>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { activityAPI, type ActivityBenefit, type BenefitFilters } from '@/api/activities'
import BenefitBalance from './BenefitBalance.vue'

const { t } = useI18n()
const fields = ['user', 'campaign', 'group'] as const
const states = ['active', 'frozen', 'held', 'spent', 'expired', 'unavailable'] as const
const filters = reactive({ user: '', campaign: '', group: '', state: '' as '' | ActivityBenefit['state'] })
const items = ref<ActivityBenefit[]>([])
const page = ref(1)
const total = ref(0)
const busy = ref(false)
const failed = ref(false)
let applied: Omit<BenefitFilters, 'page'> = {}
async function load(next: number, search = false) {
  if (busy.value) return
  busy.value = true
  failed.value = false
  if (search) {
    applied = {
      group_id: Number(filters.group) || undefined,
      user_id: Number(filters.user) || undefined,
      campaign_id: Number(filters.campaign) || undefined,
      state: filters.state || undefined
    }
  }
  try {
    const result = await activityAPI.adminBenefits({ ...applied, page: next })
    page.value = next
    items.value = result.items
    total.value = result.total
  } catch {
    failed.value = true
  } finally {
    busy.value = false
  }
}
onMounted(() => load(1))
</script>

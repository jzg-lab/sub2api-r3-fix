<template>
  <div>
    <div class="mb-1.5 flex items-center justify-between gap-2">
      <span id="key-funding-label" class="input-label mb-0 shrink-0">{{ t('keys.billingSource') }}</span>
      <span class="min-w-0 truncate text-xs text-gray-500 dark:text-dark-400" aria-live="polite">{{ hint }}</span>
    </div>
    <div id="api-key-billing-source" class="flex rounded-lg border border-gray-300 p-[3px] dark:border-dark-600"
      role="radiogroup" aria-labelledby="key-funding-label">
      <label v-for="source in sources.filter(s => s.n > 0)" :key="source.id" class="relative min-w-0 flex-1 cursor-pointer"
        :class="{ 'border-l border-gray-200 dark:border-dark-600': !category && source.id !== 'balance' }">
        <input type="radio" name="funding" class="peer sr-only" :value="source.id"
          :checked="source.id === category" :aria-label="source.name" required @change="chooseSource(source.id)" />
        <span class="flex min-h-[34px] items-center justify-center gap-1 rounded-md px-1 text-center text-xs font-medium text-gray-600 hover:bg-gray-50 peer-checked:bg-primary-50 peer-checked:text-primary-700 peer-focus-visible:ring-2 peer-focus-visible:ring-primary-400 dark:text-gray-300 dark:hover:bg-dark-700 dark:peer-checked:bg-primary-400/15 dark:peer-checked:text-primary-300 sm:text-sm">
          {{ source.name }}<span v-if="source.n > 1" class="text-xs opacity-80">({{ source.n }})</span>
        </span>
      </label>
    </div>
    <template v-if="choices.length > 1 || (choices.length && !selected)">
      <input v-if="choices.length > 4" v-model="query" class="input mt-3" type="search"
        :aria-label="searchLabel" :placeholder="searchLabel" />
      <div class="mt-3 max-h-[13.25rem] divide-y divide-gray-100 overflow-y-auto rounded-lg border border-gray-200 dark:divide-dark-700 dark:border-dark-600"
        role="radiogroup" :aria-label="t(isActivity ? 'activities.keySource' : 'keys.ordinarySubscription')">
        <label v-for="option in filtered" :key="option.id" class="flex cursor-pointer items-center gap-3 px-3 py-2.5 hover:bg-gray-50 dark:hover:bg-dark-700/50"
          :class="{ 'bg-primary-50 dark:bg-primary-400/10': selected?.id === option.id }">
          <input type="radio" class="shrink-0 accent-primary-500" name="entitlement" :value="option.id" :aria-label="option.name"
            :checked="selected?.id === option.id" @change="chooseItem(option.id)" />
          <span class="min-w-0 flex-1 text-sm">
            <span class="block break-words font-medium" :class="selected?.id === option.id ? 'text-primary-700 dark:text-primary-300' : 'text-gray-900 dark:text-gray-100'">{{ option.name }}</span>
            <span class="mt-0.5 block break-words text-xs text-gray-500 dark:text-dark-400">{{ option.detail }}</span>
          </span>
          <span v-if="isActivity" class="max-w-[50%] text-right text-sm tabular-nums">
            <span class="block">{{ option.amount }}</span>
            <span class="mt-0.5 block text-xs text-gray-500 dark:text-dark-400">{{ option.until }}</span>
          </span>
        </label>
        <div v-if="!filtered.length" class="p-4 text-center text-sm text-gray-500 dark:text-dark-400">{{ t('keys.noFundingMatches') }}</div>
      </div>
    </template>
    <p v-if="selected && (choices.length === 1 || choices.length > 4)" class="input-hint">
      {{ selected.name }} · {{ isActivity ? selected.amount + ' · ' + selected.until : selected.detail }}
    </p>
  </div>
  <div v-if="isActivity">
    <template v-if="selected">
      <span class="input-label">{{ t('keys.groupLabel') }}</span>
      <div class="input flex h-auto min-h-10 items-center justify-between gap-2">
        <span class="min-w-0 break-words">{{ selected.detail }}</span>
        <span class="flex shrink-0 items-center gap-1.5 text-xs text-gray-500 dark:text-dark-400"><Icon name="lock" size="xs" />{{ t('keys.groupFixed') }}</span>
      </div>
      <p class="input-hint">{{ selected.rule }} · {{ t('activities.meter.stop') }}</p>
    </template>
    <p v-else class="text-sm text-gray-500 dark:text-dark-400">{{ t('keys.chooseBenefit') }}</p>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ApiKeyBillingSource } from '@/types'
import type { ActivityBenefit } from '@/api/activities'
import { displayTime, meteringText, tokens } from '@/features/activities/format'
import Icon from '@/components/icons/Icon.vue'

const props = defineProps<{
  options: { value: string | number; label: string; description: string }[]
  benefits: ActivityBenefit[]
}>()
const model = defineModel<number | ApiKeyBillingSource | null>({ required: true })
const campaign = defineModel<number | null>('campaign', { required: true })
const { t, locale } = useI18n()
const query = ref('')
const category = computed(() => typeof model.value === 'number' ? 'subscription' : model.value)
const isActivity = computed(() => category.value === 'activity')
const plans = computed(() => props.options.flatMap(o => typeof o.value === 'number'
  ? [{ id: o.value, name: o.label, detail: o.description, amount: '', until: '', rule: '' }] : []))
const benefits = computed(() => {
  const titles = new Set<string>()
  const duplicates = new Set<string>()
  for (const b of props.benefits) {
    if (titles.has(b.title)) duplicates.add(b.title)
    titles.add(b.title)
  }
  return props.benefits.map(b => ({
    id: b.campaign_id, name: duplicates.has(b.title) ? b.title + ' · #' + b.campaign_id : b.title,
    detail: b.group_name, amount: tokens(b.usable, locale.value) + ' Token',
    rule: meteringText(b.metering, t),
    until: b.next_expiry ? t('keys.nextLotExpiry', { date: displayTime(b.next_expiry).slice(5) }) : ''
  }))
})
const sources = computed(() => [
  { id: 'balance', name: t('keys.billingBalance'), n: 1 },
  { id: 'subscription', name: t('keys.ordinarySubscription'), n: plans.value.length },
  { id: 'activity', name: t('activities.keySource'), n: benefits.value.length }
] as const)
const choices = computed(() => isActivity.value ? benefits.value : category.value === 'subscription' ? plans.value : [])
const searchLabel = computed(() => t(isActivity.value ? 'keys.searchBenefit' : 'keys.searchSubscription'))
const filtered = computed(() => choices.value.filter(o => (o.name + ' ' + o.detail).toLowerCase().includes(query.value.trim().toLowerCase())))
const selected = computed(() => choices.value.find(o => o.id === (isActivity.value ? campaign.value : model.value)))
const hint = computed(() => category.value === 'balance' ? props.options[0]?.description
  : isActivity.value ? t('keys.earliestExpiry') : '')
function chooseSource(source: ApiKeyBillingSource) {
  query.value = ''
  model.value = source === 'subscription' && plans.value.length === 1 ? plans.value[0].id : source
  if (source === 'activity') campaign.value = benefits.value.length === 1 ? benefits.value[0].id : null
}
function chooseItem(id: number) {
  if (isActivity.value) campaign.value = id
  else model.value = id
}
watch(query, () => {
  if (selected.value && !filtered.value.includes(selected.value)) {
    if (isActivity.value) campaign.value = null
    else model.value = 'subscription'
  }
})
</script>

<template>
  <div class="space-y-5 text-sm text-gray-700 dark:text-dark-200">
    <p class="font-medium">{{ t('activities.window', { start: displayTime(item.starts_at), end: displayTime(item.ends_at) }) }}</p>
    <template v-if="showOverview">
      <p v-if="item.description" class="break-words">{{ item.description }}</p>
      <p>{{ t('activities.pool', { amount: tokens(available(item), locale), budget: tokens(item.budget, locale) }) }}</p>
    </template>
    <p>{{ t('activities.both', { newbie: tokens(item.rules.newcomer.tokens, locale), hours: item.rules.newcomer.hours, count: item.rules.inviter.length }) }}</p>
    <p v-if="item.daily_budget">{{ t('activities.dailyRule', { n: tokens(item.daily_budget, locale) }) }}</p>
    <p v-if="item.metering_changed_at" class="font-medium">{{ t('activities.meterUpdated', { time: displayTime(item.metering_changed_at) }) }}</p>
    <p>{{ benefitOffer(item, locale, t) || meteringText(item.metering, t) }}</p>
    <p v-if="item.metering && 'cache_threshold' in item.metering" class="text-xs text-gray-500 dark:text-dark-300">{{ t('activities.meter.ratio') }}</p>
    <p v-if="benefitOffer(item, locale, t)" class="text-xs text-gray-500 dark:text-dark-300">{{ t('activities.meter.terms') }}</p>
    <div class="overflow-x-auto rounded-xl border border-gray-200 dark:border-dark-700">
      <table class="w-full text-center tabular-nums">
        <thead class="bg-gray-50 text-xs font-medium text-gray-500 dark:bg-dark-800 dark:text-dark-300">
          <tr>
            <th scope="col">{{ t('activities.invited') }}</th>
            <th scope="col">{{ t('activities.gain') }}</th>
            <th scope="col">{{ t('activities.total') }}</th>
            <th scope="col">{{ t('activities.validity') }}</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-100 dark:divide-dark-700">
          <tr v-for="step in rewardBands(item.rules.inviter)" :key="step.from" :class="{ 'bg-primary-50 dark:bg-primary-900/20': step.to === item.rules.inviter.length }">
            <th scope="row">{{ step.from === step.to ? step.from : step.from + '–' + step.to }}</th>
            <td><span v-if="step.from !== step.to">{{ t('activities.each') }}</span>+{{ tokens(step.tokens, locale) }}</td>
            <td class="font-semibold"><span v-if="step.from !== step.to">{{ tokens(step.first, locale) }}–</span>{{ tokens(step.sum, locale) }}</td>
            <td>{{ t('activities.hours', { n: step.hours }) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <ol class="list-decimal space-y-2 pl-5 leading-relaxed">
      <li>{{ t('activities.eligibility', { email: 'name@qq.com' }) }}</li>
      <li>{{ t('activities.network') }}</li>
      <li>{{ t('activities.callPrivacy') }}</li>
      <li>{{ t('activities.deadline') }}</li>
      <li>{{ t('activities.extension') }}</li>
      <li>{{ t('activities.restrictions', { group: item.group_name || t('activities.noGroup') }) }}</li>
    </ol>
    <details class="rounded-xl bg-gray-50 p-4 dark:bg-dark-800">
      <summary class="cursor-pointer font-medium">{{ t('activities.limits') }}</summary>
      <p class="mt-2 leading-6">{{ t('activities.limitText') }}</p>
    </details>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { Activity } from '@/api/activities'
import { available, benefitOffer, displayTime, meteringText, tokens, rewardBands } from './format'

defineProps<{ item: Activity; showOverview?: boolean }>()
const { t, locale } = useI18n()
</script>

<style scoped>
td, th { padding: .65rem .25rem; }
</style>

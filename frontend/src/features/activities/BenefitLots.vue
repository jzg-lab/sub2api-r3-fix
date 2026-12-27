<template>
  <p class="mb-1 text-xs text-gray-500 dark:text-dark-300">{{ t('activities.timeZone') }}</p>
  <div v-for="lot in lots" :key="lot.id" class="flex flex-wrap items-center justify-between gap-2 border-t border-gray-100 py-3 dark:border-dark-700">
    <div>
      <strong class="mr-2 font-semibold">{{ t('activities.kinds.' + lot.kind) }} · {{ tokens(lot.tokens, locale) }} Token</strong>
      <span class="badge" :class="lot.state === 'active' ? 'badge-success' : 'badge-gray'">{{ t('activities.grant.' + lot.state) }}</span>
      <p v-if="lot.expires_at" class="mt-1 text-xs text-gray-500 dark:text-dark-300">{{ t('activities.expires', { time: displayTime(lot.expires_at) }) }}</p>
    </div>
    <span v-if="lot.state === 'active' || lot.state === 'frozen'" class="font-medium tabular-nums">{{ t('activities.remaining', { amount: (lot.tokens - lot.used - lot.held).toLocaleString(locale) }) }}</span>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { ActivityLot } from '@/api/activities'
import { displayTime, tokens } from './format'
defineProps<{ lots: ActivityLot[] }>()
const { t, locale } = useI18n()
</script>

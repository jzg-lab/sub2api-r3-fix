<script setup lang="ts">
import { computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useMembershipStore } from '@/stores/membership'
import { useCodeShop } from './useCodeShop'
import type { RechargeMethod } from '@/utils/recharge'
import Icon from '@/components/icons/Icon.vue'
import TeamLinks from '@/features/teams/TeamLinks.vue'

const props = defineProps<{ modelValue: RechargeMethod; usdtAvailable: boolean; disabled?: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [value: RechargeMethod] }>()
const { t } = useI18n()
const auth = useAuthStore()
const shop = useCodeShop()
const membership = useMembershipStore()
const methods = computed(() => {
  const keys: RechargeMethod[] = ['online']
  if (!auth.isSimpleMode && (auth.isAdmin || membership.visible('/redeem'))) keys.push('redeem')
  keys.push('usdt')
  return keys
})
const unavailable = (key: RechargeMethod) => key === 'usdt' && !props.usdtAvailable
watch([methods, () => props.usdtAvailable, () => props.modelValue], () => {
  if (!methods.value.includes(props.modelValue) || unavailable(props.modelValue)) {
    emit('update:modelValue', 'online')
  }
}, { immediate: true })
</script>

<template>
  <div class="card flex gap-1 p-1.5" role="group" :aria-label="t('payment.channels.title')">
    <button v-for="key in methods" :key="key" type="button" :data-method="key"
      :disabled="disabled || unavailable(key)" :aria-pressed="modelValue === key" class="channel"
      @click="emit('update:modelValue', key)">
      <span class="symbol" aria-hidden="true">
        <svg v-if="key === 'usdt'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" stroke-linecap="round" class="h-5 w-5">
          <path d="M17 7V3L5 5a2.4 2.4 0 0 0-2 2.4V18a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2V9a2 2 0 0 0-2-2H3M21 11h-5a2.5 2.5 0 0 0 0 5h5" />
        </svg>
        <Icon v-else :name="key === 'online' ? 'creditCard' : 'gift'" :stroke-width="1.8" />
      </span>
      <span class="min-w-0 break-words">
        <span class="flex flex-wrap items-center justify-center gap-1.5 font-semibold sm:justify-start">
          {{ t('payment.channels.' + key) }}
          <span v-if="modelValue === key" class="hidden rounded-full bg-gray-100 px-1.5 text-[10px] font-medium leading-5 dark:bg-white/10 xl:inline">{{ t('payment.channels.current') }}</span>
        </span>
        <span v-if="unavailable(key)" class="mt-0.5 block text-[10px] text-gray-500 dark:text-gray-400 sm:text-xs">{{ t('payment.channels.closed') }}</span>
        <span v-else class="mt-0.5 hidden text-xs text-gray-500 dark:text-gray-400 md:block">{{ key === 'redeem' && !shop ? t('payment.channels.redeemOnlyHint') : t('payment.channels.' + key + 'Hint') }}</span>
      </span>
      <Icon v-if="unavailable(key)" name="lock" size="sm" class="ml-auto hidden shrink-0 text-gray-400 xl:block" aria-hidden="true" />
      <Icon v-else-if="modelValue !== key" name="chevronRight" size="sm" class="ml-auto hidden shrink-0 text-gray-400 xl:block" aria-hidden="true" />
    </button>
  </div>
  <TeamLinks tab="billing" />
</template>

<style scoped>
.channel {
  @apply flex min-w-0 flex-1 flex-col items-center justify-start gap-1.5 rounded-xl border border-transparent px-1 py-2 text-center text-xs font-medium text-gray-700 transition-colors enabled:hover:bg-gray-50 disabled:cursor-not-allowed dark:text-gray-200 dark:enabled:hover:bg-white/5 sm:flex-row sm:gap-3 sm:px-3 sm:py-3 sm:text-left sm:text-sm;
}
.channel[aria-pressed=true] {
  @apply border-gray-400 bg-gray-50 text-gray-950 shadow-sm dark:border-gray-400 dark:bg-white/5 dark:text-white;
}
.symbol { @apply grid h-8 w-8 shrink-0 place-items-center rounded-lg bg-gray-200/70 text-gray-700 dark:bg-white/10 dark:text-gray-100 sm:h-10 sm:w-10 sm:rounded-xl; }
[data-method=usdt] .symbol { @apply bg-emerald-50 text-emerald-600 dark:bg-emerald-400/10 dark:text-emerald-400; }
[data-method=redeem] .symbol { @apply bg-violet-50 text-violet-600 dark:bg-violet-400/10 dark:text-violet-400; }
</style>

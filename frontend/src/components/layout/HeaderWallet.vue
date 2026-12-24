<template>
  <div ref="root" class="header-wallet relative min-w-0" @pointerenter="onEnter" @pointerleave="onLeave"
    @focusout="onFocusOut">
    <button ref="trigger" type="button" class="wallet-ring ml-auto flex max-w-full items-center gap-2 rounded-lg border border-gray-200 bg-white px-2.5 py-1.5 text-sm font-semibold tabular-nums text-gray-900 dark:border-dark-700 dark:bg-dark-900 dark:text-gray-100"
      :aria-label="t('common.availableBalance') + ' ' + walletMoney(auth.user?.balance) + (wallet.spending ? ' · ' + t('common.recentWalletSpend') : '')"
      :aria-expanded="open"
      :class="{ 'wallet-spending': wallet.spending }"
      :title="wallet.spending ? t('common.recentWalletSpend') : undefined"
      :style="{ '--wallet-flash': FLASH_MS + 'ms' }"
      @click="toggle" @keydown.down.prevent="show">
      <span v-if="wallet.balanceFlash" :key="wallet.balanceFlash" class="wallet-glow" aria-hidden="true" />
      <svg class="h-4 w-4 shrink-0 text-gray-500 dark:text-dark-300" viewBox="0 0 24 24" fill="none"
        stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <path d="M19 7V5a2 2 0 0 0-2-2H5a2 2 0 0 0 0 4h14a2 2 0 0 1 2 2v3M3 5v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-2" />
        <path d="M22 12h-4.5a2.5 2.5 0 0 0 0 5H22z" />
      </svg>
      <span class="wallet-amount truncate">{{ walletMoney(auth.user?.balance) }}</span>
      <span v-if="auth.user?.frozen_balance" class="hidden whitespace-nowrap rounded-full bg-amber-100 px-1.5 py-0.5 text-xs font-medium text-amber-700 dark:bg-amber-900/40 dark:text-amber-200 xl:inline">
        {{ t('common.frozenBalance') }} {{ walletMoney(auth.user.frozen_balance) }}
      </span>
    </button>
    <div v-if="open" class="absolute right-0 top-full z-50 w-64 max-w-[calc(100vw-4.75rem)] pt-2">
      <PersonalWalletCard detailed class="rounded-2xl border border-gray-200 bg-white p-3 shadow-xl dark:border-dark-700 dark:bg-dark-900" @navigate="close" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { FLASH_MS, usePersonalWalletStore, walletMoney } from '@/stores/personalWallet'
import PersonalWalletCard from './PersonalWalletCard.vue'

const emit = defineEmits<{ open: [] }>()
const { t } = useI18n()
const auth = useAuthStore()
const wallet = usePersonalWalletStore()
const root = ref<HTMLElement>()
const trigger = ref<HTMLButtonElement>()
const open = ref(false)
let pinned = false

function close() {
  pinned = open.value = false
}

function onKeyDown(event: KeyboardEvent) {
  if (!open.value || event.key !== 'Escape') return
  if (root.value?.contains(document.activeElement)) trigger.value?.focus()
  close()
}

function show() {
  emit('open')
  pinned = open.value = true
}

function toggle() {
  if (pinned) close()
  else show()
}

function onEnter(event: PointerEvent) {
  if (event.pointerType === 'mouse') {
    emit('open')
    open.value = true
  }
}

function onLeave() {
  if (!pinned && !root.value?.contains(document.activeElement)) close()
}

function onFocusOut(event: FocusEvent) {
  if (event.relatedTarget && !root.value?.contains(event.relatedTarget as Node)) close()
}

function onOutside(event: MouseEvent) {
  if (!root.value?.contains(event.target as Node)) close()
}

onMounted(() => {
  document.addEventListener('click', onOutside)
  document.addEventListener('keydown', onKeyDown)
})
onBeforeUnmount(() => {
  document.removeEventListener('click', onOutside)
  document.removeEventListener('keydown', onKeyDown)
})
</script>

<style scoped>
@media (max-width: 767px) {
  .header-wallet { container-type: inline-size; width: 106px; min-width: 34px; }
  .wallet-ring { min-height: 34px; min-width: 34px; gap: 5px; justify-content: center; padding-inline: 5px; }
}
@container (max-width: 92px) {
  .wallet-amount { display: none; }
  .wallet-ring { margin-inline: auto; }
}
</style>

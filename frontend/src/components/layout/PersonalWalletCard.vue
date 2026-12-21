<template>
  <div class="wallet-card">
    <dl class="wallet-ring" :data-sync="wallet.sync" :aria-busy="wallet.busy"
      :style="{ '--wallet-flash': FLASH_MS + 'ms' }">
      <div>
        <dt>{{ t(frozen ? 'common.availableBalance' : 'common.balance') }}</dt>
        <dd>{{ walletMoney(balance) }}</dd>
      </div>
      <div v-if="wallet.enabled" :title="t('common.personalSpendHint')">
        <dt>{{ t('common.spentToday') }}</dt>
        <dd>{{ walletMoney(wallet.today) }}</dd>
      </div>
      <div v-if="frozen">
        <dt>{{ t('common.frozenBalance') }}</dt>
        <dd class="wallet-frozen">{{ walletMoney(frozen) }}</dd>
      </div>
      <div v-if="detailed && frozen" class="wallet-total">
        <dt>{{ t('common.totalBalance') }}</dt>
        <dd>{{ walletMoney(balance + frozen) }}</dd>
      </div>
    </dl>
    <p v-if="wallet.stale" role="status" class="wallet-frozen mt-2 text-xs">{{ t('common.walletStale') }}</p>
    <div v-if="wallet.enabled && (recharge || visible('/usage'))" class="wallet-actions">
      <RouterLink v-if="recharge" :to="recharge" class="wallet-recharge" @click="emit('navigate', recharge)">
        <svg viewBox="0 0 24 24" aria-hidden="true">
          <circle cx="12" cy="12" r="9.5" />
          <path d="M15 8.5h-4a1.8 1.8 0 0 0 0 3.6h2a1.8 1.8 0 0 1 0 3.6H9M12 6.5v11" />
        </svg>
        {{ t(recharge === '/redeem' ? 'nav.redeem' : 'nav.recharge') }}
      </RouterLink>
      <RouterLink v-if="visible('/usage')" to="/usage" @click="emit('navigate', '/usage')">
        <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M3 3v16a2 2 0 0 0 2 2h16M7 14l4-4 4 3 6-7" /></svg>
        {{ t('common.walletUsage') }}
      </RouterLink>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import { useMembershipStore } from '@/stores/membership'
import { FLASH_MS, usePersonalWalletStore, walletMoney } from '@/stores/personalWallet'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import '@/styles/personalWallet.css'

defineProps<{ detailed?: boolean }>()
const emit = defineEmits<{ navigate: [path: string] }>()
const { t } = useI18n()
const auth = useAuthStore()
const app = useAppStore()
const membership = useMembershipStore()
const wallet = usePersonalWalletStore()
const balance = computed(() => Number(auth.user?.balance ?? 0))
const frozen = computed(() => Number(auth.user?.frozen_balance ?? 0))
const visible = (path: string) => auth.isAdmin || membership.visible(path)
const recharge = computed(() => {
  if (isFeatureFlagEnabled(FeatureFlags.payment) && !app.cachedPublicSettings?.payment_balance_disabled) {
    return visible('/purchase') ? '/purchase' : ''
  }
  return visible('/redeem') ? '/redeem' : ''
})
</script>

<style scoped>
.wallet-card {
  --wallet-text: #202426;
  --wallet-muted: #59646c;
  --wallet-line: #dbe1e5;
  --wallet-amber: #a64b08;
  --wallet-bg: #fff;
  color: var(--wallet-text);
}
.dark .wallet-card, .vip-top .sidebar .wallet-card {
  --wallet-text: #ebedf0;
  --wallet-muted: #adb4bf;
  --wallet-line: #363b42;
  --wallet-amber: #fcd481;
  --wallet-bg: #16191c;
}
dl {
  display: grid;
  gap: 5px;
  padding: 10px 13px;
  border-radius: 15px;
  border: 1px solid var(--wallet-line);
  background: var(--wallet-bg);
  font-size: 13px;
  line-height: 1.5;
}
dl > div { display: flex; align-items: baseline; justify-content: space-between; gap: 6px; }
dt { color: var(--wallet-muted); }
.wallet-frozen { color: var(--wallet-amber); }
dd { font: 600 13px/1.5 ui-monospace, SFMono-Regular, monospace; overflow-wrap: anywhere; text-align: right; }
.wallet-total { padding-top: 6px; margin-top: 2px; border-top: 1px solid var(--wallet-line); }
.wallet-actions { display: flex; gap: 7px; margin-top: 8px; }
.wallet-actions a {
  display: flex;
  align-items: center;
  justify-content: center;
  flex: 1;
  gap: 6px;
  min-height: 36px;
  font-size: 13px;
  font-weight: 600;
  color: var(--wallet-muted);
  border-radius: 11px;
  border: 1px solid var(--wallet-line);
  transition: background-color .15s ease;
}
.wallet-actions .wallet-recharge { background: var(--wallet-text); color: var(--wallet-bg); border-color: transparent; }
.wallet-actions a:hover { background: color-mix(in srgb, var(--wallet-text) 8%, transparent); }
.wallet-actions .wallet-recharge:hover { background: color-mix(in srgb, var(--wallet-text) 85%, var(--wallet-bg)); }
svg { width: 16px; height: 16px; fill: none; stroke: currentColor; stroke-width: 2; stroke-linejoin: round; stroke-linecap: round; }
</style>

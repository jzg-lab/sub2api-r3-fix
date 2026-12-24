import { computed, onScopeDispose, ref, watch } from 'vue'
import { defineStore } from 'pinia'
import { getPersonalSpend } from '@/api/usage'
import { listenForWalletSpend } from '@/api/walletActivity'
import { useAuthStore } from './auth'
import { useAppStore } from './app'

export const FLASH_MS = 800

export function walletMoney(amount: number | undefined) {
  return amount != null && Number.isFinite(amount) ? '$' + amount.toFixed(2) : '—'
}

// The two wallet surfaces share the auth store's refresh schedule and a single
// daily total. Never seed this from dashboard stats, which include team keys.
export const usePersonalWalletStore = defineStore('personalWallet', () => {
  const auth = useAuthStore()
  const app = useAppStore()
  const enabled = computed(() => !!auth.user && !auth.isSimpleMode && !app.backendModeEnabled)
  const userId = computed(() => enabled.value ? auth.user?.id : undefined)
  const today = ref<number>()
  const balanceFlash = ref(0)
  const spending = ref(false)
  const visible = ref(!document.hidden)
  let loading = false
  let generation = 0
  let reuseUntil = 0
  let nextActivityRefresh = 0

  function updateVisibility() {
    visible.value = !document.hidden
  }
  document.addEventListener('visibilitychange', updateVisibility)
  onScopeDispose(() => document.removeEventListener('visibilitychange', updateVisibility))

  watch(userId, () => {
    generation++
    reuseUntil = nextActivityRefresh = 0
    today.value = undefined
    loading = false
  }, { flush: 'sync' })

  watch([() => auth.user, () => auth.profileSync, enabled], async () => {
    const id = userId.value
    if (!id || document.hidden || auth.profileSync !== 'fresh') return
    if (loading || Date.now() < reuseUntil) return
    const current = generation
    loading = true
    try {
      const data = await getPersonalSpend()
      if (current === generation && data.user_id === id && Number.isFinite(data.today_actual_cost)) {
        today.value = data.today_actual_cost
      }
    } catch {
      // Keep the last valid amount and retry on the next profile refresh.
    } finally {
      if (current === generation) {
        loading = false
        reuseUntil = Date.now() + 5000
      }
    }
  }, { immediate: true })

  // Compare what the customer can see. A cached profile at login is not a
  // baseline, and an activity event may precede the updated balance.
  let lastBalance: string | undefined
  let sequence = 0
  let flash: ReturnType<typeof setTimeout> | undefined
  function stopFlash() {
    clearTimeout(flash)
    balanceFlash.value = 0
  }
  onScopeDispose(stopFlash)
  watch(userId, () => {
    lastBalance = undefined
    stopFlash()
  }, { flush: 'sync' })
  watch(visible, stopFlash, { flush: 'sync' })
  watch([userId, visible, () => auth.profileSync, () => walletMoney(auth.user?.balance)],
    ([id, foreground, sync, amount]) => {
      if (!id || sync !== 'fresh' || amount === '—') return
      const previous = lastBalance
      lastBalance = amount
      if (!foreground || document.hidden || previous === undefined || previous === amount) return
      clearTimeout(flash)
      balanceFlash.value = ++sequence
      flash = setTimeout(stopFlash, FLASH_MS)
    }, { immediate: true })

  // Live updates never trigger a new query per debit. Reconcile totals on the existing schedule.
  watch([userId, () => auth.token, visible], ([id, token, foreground], _, onCleanup) => {
    if (!id || !token || !foreground) return
    let active = true
    let refresh: ReturnType<typeof setTimeout> | undefined
    let idle: ReturnType<typeof setTimeout> | undefined
    const stop = listenForWalletSpend(token, snapshot => {
      if (!active || document.hidden || auth.user?.id !== id) return
      if (snapshot) {
        if (snapshot.wallet_updated_us <= (auth.user.wallet_updated_us ?? 0)) return
        Object.assign(auth.user, snapshot)
      }
      spending.value = true
      clearTimeout(idle)
      idle = setTimeout(() => { spending.value = false }, 10_000)
      // Allow usage records to land. Coalesce a burst into at most one
      // additional profile refresh per minute, including a trailing update.
      if (refresh) return
      refresh = setTimeout(() => {
        refresh = undefined
        if (!active || document.hidden || auth.profileSync === 'loading') return
        nextActivityRefresh = Date.now() + 60_000
        void auth.refreshUser().catch(() => {})
      }, Math.max(1500, reuseUntil - Date.now(), nextActivityRefresh - Date.now()))
    })
    onCleanup(() => {
      active = false
      stop()
      clearTimeout(refresh)
      clearTimeout(idle)
      spending.value = false
    })
  }, { immediate: true, flush: 'sync' })

  return { enabled, today, balanceFlash, spending }
})

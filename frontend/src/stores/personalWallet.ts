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

  // Only a live debit can light the wallets. Neither a sync nor a change in
  // balance proves a charge (e.g. a team transfer or a temporary hold).
  watch([userId, () => auth.token, visible], ([id, token, foreground], _, onCleanup) => {
    if (!id || !token || !foreground) return
    let active = true
    let flash: ReturnType<typeof setTimeout> | undefined
    let refresh: ReturnType<typeof setTimeout> | undefined
    const stop = listenForWalletSpend(token, () => {
      if (!active || document.hidden) return
      spending.value = true
      clearTimeout(flash)
      flash = setTimeout(() => { spending.value = false }, FLASH_MS)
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
      clearTimeout(flash)
      clearTimeout(refresh)
      spending.value = false
    })
  }, { immediate: true, flush: 'sync' })

  return { enabled, today, spending }
})

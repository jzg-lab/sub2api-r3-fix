import { computed, onScopeDispose, ref, watch } from 'vue'
import { defineStore } from 'pinia'
import { getPersonalSpend } from '@/api/usage'
import { useAuthStore } from './auth'
import { useAppStore } from './app'

export const FLASH_MS = 700

export function walletMoney(amount: number | undefined) {
  return amount != null && Number.isFinite(amount) ? '$' + amount.toFixed(2) : '—'
}

// The two wallet surfaces share the auth store's refresh schedule and a single
// daily total. Never seed this from dashboard stats, which include team keys.
export const usePersonalWalletStore = defineStore('personalWallet', () => {
  const auth = useAuthStore()
  const app = useAppStore()
  const enabled = computed(() => !!auth.user && !auth.isSimpleMode && !app.backendModeEnabled)
  const today = ref<number>()
  const loading = ref(false)
  const failed = ref(false)
  let generation = 0
  let reuseUntil = 0

  watch(() => enabled.value ? auth.user?.id : undefined, () => {
    generation++
    reuseUntil = 0
    today.value = undefined
    loading.value = failed.value = false
  }, { flush: 'sync' })

  watch([() => auth.user, () => auth.profileSync, enabled], async () => {
    const id = auth.user?.id
    if (!enabled.value || !id || document.hidden || auth.profileSync !== 'fresh') return
    if (loading.value || Date.now() < reuseUntil) return
    const current = generation
    loading.value = true
    try {
      const data = await getPersonalSpend()
      if (current !== generation) return
      if (data.user_id !== id || !Number.isFinite(data.today_actual_cost)) {
        failed.value = true
        return
      }
      today.value = data.today_actual_cost
      failed.value = false
    } catch {
      if (current === generation) failed.value = true
    } finally {
      if (current === generation) {
        loading.value = false
        reuseUntil = Date.now() + 5000
      }
    }
  }, { immediate: true })

  const busy = computed(() => auth.profileSync === 'loading' || loading.value)
  const stale = computed(() => auth.profileSync === 'failed' || failed.value)
  // Hold a short response for one visible pulse without delaying the numbers.
  const pulse = ref(false)
  let timer: ReturnType<typeof setTimeout> | undefined
  watch(busy, active => {
    if (!active) return
    clearTimeout(timer)
    pulse.value = true
    timer = setTimeout(() => { pulse.value = false }, FLASH_MS)
  }, { immediate: true })
  onScopeDispose(() => clearTimeout(timer))
  const sync = computed(() => {
    if (busy.value) return 'loading'
    if (stale.value) return 'failed'
    return pulse.value ? 'loading' : 'fresh'
  })
  return { enabled, today, busy, stale, sync }
})

import { computed, onScopeDispose, ref, watch } from 'vue'
import { defineStore } from 'pinia'
import { membershipAPI, type MembershipSummary } from '@/api/membership'
import { useAuthStore } from './auth'

export const effectModes = ['off', 'static', 'eco', 'dynamic', 'ultra'] as const
type EffectMode = typeof effectModes[number]
const steps = ['static', 'lite', 'high', 'ultra'] as const
export type SkyQuality = typeof steps[number]

function mediaMatch(query: string) {
  const media = window.matchMedia?.(query)
  const active = ref(!!media?.matches)
  const update = () => { active.value = !!media?.matches }
  media?.addEventListener?.('change', update)
  onScopeDispose(() => media?.removeEventListener?.('change', update))
  return active
}

export const useMembershipStore = defineStore('membership', () => {
  const auth = useAuthStore()
  const value = ref<MembershipSummary>()
  const owner = ref<number>()
  const summary = computed(() => !auth.user?.enterprise && owner.value === auth.user?.id ? value.value : undefined)
  const indexOf = (id?: string) => id ? summary.value?.config.levels.findIndex(l => l.id === id) ?? -1 : -1
  const levelIndex = computed(() => indexOf(summary.value?.level))
  const visible = (path: string) => !summary.value?.config.menu?.find(m => m.path === path)?.hidden
  // Previews change the displayed badge and theme, never the account summary.
  const previewId = ref('')
  const previewIndex = computed(() => indexOf(previewId.value))
  const skinId = ref('')
  const skinIndex = computed(() => {
    const saved = indexOf(skinId.value)
    return saved >= 0 && saved <= levelIndex.value ? saved : levelIndex.value
  })
  const themeIndex = computed(() => previewIndex.value >= 0 ? previewIndex.value : skinIndex.value)
  // 'dynamic' remains the saved auto setting for existing accounts. Only the
  // preference persists. A slow frame budget on one device never edits it.
  const preference = ref<EffectMode>('dynamic')
  const compact = mediaMatch('(max-width: 767px), (pointer: coarse)')
  const reduced = mediaMatch('(prefers-reduced-motion: reduce)')
  const ceiling = ref(3)
  const quality = computed(() => {
    if (reduced.value || preference.value === 'static' || preference.value === 'off') return 'static'
    const budget = preference.value === 'ultra' ? 3
      : preference.value === 'eco' || compact.value || navigator.hardwareConcurrency <= 4 ? 1 : 2
    return steps[Math.min(ceiling.value, budget)]
  })
  const effects = computed(() => preference.value === 'off' ? 'off' : quality.value === 'static' ? 'static' : 'dynamic')
  function reduceQuality() {
    ceiling.value = Math.max(0, steps.indexOf(quality.value) - 1)
  }
  const artReady = ref(false)
  const closeUp = ref(true)
  const displayIndex = computed(() => previewIndex.value >= 0 ? previewIndex.value : levelIndex.value)
  const levelAt = (index: number) => summary.value?.config.levels[index]
  const skinLevel = computed(() => levelAt(skinIndex.value))
  const displayLevel = computed(() => levelAt(displayIndex.value))
  const themeLevel = computed(() => levelAt(themeIndex.value))
  const preferenceKey = computed(() => auth.user?.id ? 'member-effects:' + auth.user.id : '')
  watch(preferenceKey, key => {
    previewId.value = ''
    preference.value = 'dynamic'
    ceiling.value = 3
    closeUp.value = true
    skinId.value = ''
    if (!key) return
    try {
      skinId.value = localStorage.getItem(key + ':skin') || ''
      // Keep the original framing for accounts that explicitly chose a legacy palette.
      const camera = localStorage.getItem(key + ':singularity')
      closeUp.value = camera ? camera === 'near' : !localStorage.getItem(key + ':palette')
      const saved = localStorage.getItem(key)
      preference.value = effectModes.find(m => m === saved) ?? 'dynamic'
    } catch { /* Storage may be unavailable in private browsing. */ }
  }, { immediate: true, flush: 'sync' })
  function savePreference(suffix: string, value: string) {
    if (!preferenceKey.value) return
    const key = preferenceKey.value + suffix
    try {
      if (value) localStorage.setItem(key, value)
      else localStorage.removeItem(key)
    } catch { /* Keep the session preference. */ }
  }
  function applySkin(index: number) {
    const level = summary.value?.config.levels[index]
    if (!level || index > levelIndex.value || !preferenceKey.value) return
    skinId.value = index === levelIndex.value ? '' : level.id
    previewId.value = ''
    if (effects.value === 'off') setEffects('static')
    savePreference(':skin', skinId.value)
  }
  function setCloseUp(on: boolean) {
    closeUp.value = on
    savePreference(':singularity', on ? 'near' : 'wide')
  }
  function setEffects(mode: EffectMode) {
    if (mode === 'off') previewId.value = ''
    preference.value = mode
    ceiling.value = 3
    savePreference('', mode)
  }
  let request = 0
  function set(uid: number, data: MembershipSummary) {
    if (auth.user?.id !== uid) return
    request++
    owner.value = uid
    value.value = data
    if (skinId.value && skinIndex.value === levelIndex.value) {
      skinId.value = ''
      savePreference(':skin', '')
    }
    if (previewIndex.value < 0 || (previewId.value === data.level && skinIndex.value === levelIndex.value) || !visible('/vip')) previewId.value = ''
  }
  async function refresh() {
    const uid = auth.user?.id
    if (!uid || auth.user?.enterprise) return
    const sequence = ++request
    try {
      const data = await membershipAPI.summary()
      if (sequence === request) set(uid, data)
    } catch { /* Preserve the built-in navigation while offline. */ }
  }
  return { artReady, skinIndex, skinLevel, themeIndex, themeLevel, applySkin, summary, levelIndex, previewId, previewIndex, displayIndex, displayLevel, closeUp, setCloseUp, visible, refresh, set, effects, setEffects, preference, quality, reduceQuality }
})

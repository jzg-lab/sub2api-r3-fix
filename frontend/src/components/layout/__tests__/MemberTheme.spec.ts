import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { nextTick, reactive } from 'vue'
import { beforeEach, expect, it, vi } from 'vitest'
import AppLayout from '../AppLayout.vue'
import MemberSurface from '../MemberSurface.vue'
import { useMembershipStore } from '@/stores/membership'
import { memberFinish } from '@/utils/memberFinish'

const auth = reactive({ user: { id: 7, role: 'user' } })
const app = reactive({ sidebarCollapsed: false, backendModeEnabled: false })
const route = reactive({ path: '/vip', meta: { requiresAdmin: false } })

vi.mock('vue-router', () => ({ useRoute: () => route }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (k: string) => k }) }))
vi.mock('@/stores', () => ({ useAppStore: () => app }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => auth }))
vi.mock('@/stores/onboarding', () => ({ useOnboardingStore: () => ({ setReplayCallback: vi.fn() }) }))
vi.mock('@/composables/useOnboardingTour', () => ({ useOnboardingTour: () => ({ replayTour: vi.fn() }) }))
vi.mock('@/api/client', () => ({ apiClient: {} }))
vi.mock('../AppSidebar.vue', () => ({ default: { template: '<aside />' } }))
vi.mock('../AppHeader.vue', () => ({ default: { template: '<header />' } }))

const levels = ['base', 'bronze', 'silver', 'gold', 'platinum', 'diamond', 'custom'].map((id, i) => ({
  id, name: id, color: '#12345' + i, icon: 'star', threshold: 100 * i, reward: 0, rate: 0, note: ''
}))
const summary = {
  level: 'silver', manual: false, total: 270, revision: 1, config: { menu: [], levels, description: '' }
}
const render = () => mount(AppLayout, { global: { stubs: { RouterLink: true } } })

beforeEach(() => {
  setActivePinia(createPinia())
  localStorage.removeItem('member-effects:7')
  localStorage.removeItem('member-effects:7:palette')
  localStorage.removeItem('member-effects:7:skin')
  route.meta.requiresAdmin = false
  route.path = '/vip'
  auth.user.id = 7
  useMembershipStore().set(7, summary)
})

it('previews the selected ornamentation across console routes without changing membership', async () => {
  const view = render()
  let threads = 0
  for (const [rank, level] of levels.entries()) {
    useMembershipStore().previewId = level.id
    await nextTick()
    expect(useMembershipStore().displayIndex).toBe(rank)
    expect(useMembershipStore().displayLevel?.id).toBe(level.id)
    expect(view.findAll('.filigree').length).toBe(rank >= 4 ? 4 : rank === 3 ? 2 : 0)
    expect(view.attributes('data-vip')).toBe(rank ? String(rank) : undefined)
    if (!rank) continue
    const paths = view.findAll('.etching path')
    expect(paths.every(p => p.element instanceof SVGElement)).toBe(true)
    const count = view.get('.etching .threads').attributes('d').split('M').length - 1
    expect(count).toBeGreaterThan(threads)
    threads = count
  }
  expect(memberFinish(levels[6], 6)).toBe(5)
  expect(useMembershipStore().levelIndex).toBe(2)
  route.path = '/activities/checkin'
  await nextTick()
  expect(view.attributes('data-vip')).toBe('6')
  await view.get('.member-preview').trigger('click')
  expect(useMembershipStore().displayLevel?.id).toBe('silver')
  expect(view.attributes('data-vip')).toBe('2')
  expect(view.attributes('style')).toContain('#123452')
  route.path = '/admin/membership'
  await nextTick()
  expect(view.find('.member-sky').exists()).toBe(false)
  view.unmount()
})

it('saves unlocked skins without changing the real badge, restores them after preview and drops revoked skins', async () => {
  const store = useMembershipStore()
  const view = render()
  store.previewId = 'diamond'
  store.applySkin(5)
  expect(store.skinIndex).toBe(2)
  store.applySkin(1)
  await nextTick()
  expect(view.attributes('data-vip')).toBe('1')
  expect(store.displayIndex).toBe(2)
  expect(store.previewId).toBe('')
  expect(store.themeLevel?.id).toBe('bronze')
  store.previewId = 'platinum'
  await nextTick()
  expect(view.attributes('data-vip')).toBe('4')
  await view.get('.member-preview').trigger('click')
  expect(view.attributes('data-vip')).toBe('1')
  auth.user.id = 8
  store.set(8, summary)
  expect(store.skinIndex).toBe(2)
  auth.user.id = 7
  store.set(7, summary)
  expect(store.skinIndex).toBe(1)
  store.set(7, { ...summary, level: 'base' })
  expect(store.skinIndex).toBe(0)
  expect(localStorage.getItem('member-effects:7:skin')).toBeNull()
  store.set(7, { ...summary, level: 'diamond' })
  for (let rank = 0; rank <= 5; rank++) {
    store.applySkin(rank)
    expect(store.themeIndex).toBe(rank)
    expect(store.displayIndex).toBe(5)
  }
  view.unmount()
})

it('reserves the dark light-mode sidebar and pass for the highest black-gold or custom tier', async () => {
  const store = useMembershipStore()
  const view = render()
  for (const size of [5, 6, 7]) {
    store.set(7, { ...summary, config: { ...summary.config, levels: levels.slice(0, size) } })
    for (let rank = 3; rank < size; rank++) {
      store.previewId = levels[rank].id
      await nextTick()
      expect(view.classes().includes('vip-top')).toBe(rank >= 5 && rank === size - 1)
    }
  }
  store.setViolet(true)
  await nextTick()
  expect(view.classes()).toContain('vip-top')
  store.setEffects('off')
  await nextTick()
  expect(view.classes()).not.toContain('vip-top')
  view.unmount()
})

it('keeps the optional palette local to the account and leaves real level values intact', async () => {
  const store = useMembershipStore()
  store.previewId = 'diamond'
  const view = render()
  expect(view.classes()).not.toContain('vip-violet')
  store.setViolet(true)
  await nextTick()
  expect(view.classes()).toContain('vip-violet')
  expect(store.displayLevel?.color).toBe('#8968bf')
  expect(store.summary?.config.levels[5].color).toBe('#123455')
  expect(store.summary?.level).toBe('silver')
  auth.user.id = 8
  expect(store.violet).toBe(false)
  auth.user.id = 7
  expect(store.violet).toBe(true)
  expect(store.displayLevel?.color).toBe('#123452')
  store.setEffects('off')
  store.previewId = 'base'
  await nextTick()
  expect(store.displayIndex).toBe(0)
  expect(view.find('.member-sky').exists()).toBe(false)
  await view.get('.member-preview').trigger('click')
  expect(store.displayIndex).toBe(2)
  view.unmount()
})

it('persists effects per account and removes decoration when disabled', async () => {
  const store = useMembershipStore()
  const view = render()
  store.previewId = 'diamond'
  store.setEffects('static')
  await nextTick()
  expect(view.attributes('data-effects')).toBe('static')
  expect(view.find('.member-sky').exists()).toBe(true)
  auth.user.id = 8
  await nextTick()
  expect(store.effects).toBe('dynamic')
  expect(store.previewId).toBe('')
  expect(view.attributes('data-vip')).toBeUndefined()
  auth.user.id = 7
  expect(store.effects).toBe('static')
  store.setEffects('off')
  await nextTick()
  expect(view.find('.member-sky').exists()).toBe(false)
  expect(view.attributes('data-vip')).toBeUndefined()
  view.unmount()
})

it('respects the hidden membership entry, backend mode and admin-only routes', async () => {
  const view = render()
  const store = useMembershipStore()
  store.set(7, { ...summary, config: { ...summary.config, menu: [{ group: 'benefits', path: '/vip', hidden: true }] } })
  await nextTick()
  expect(view.attributes('data-vip')).toBeUndefined()
  store.set(7, summary)
  app.backendModeEnabled = true
  await nextTick()
  expect(view.attributes('data-vip')).toBeUndefined()
  app.backendModeEnabled = false
  route.meta.requiresAdmin = true
  await nextTick()
  expect(view.attributes('data-vip')).toBeUndefined()
  view.unmount()
})

it('decorates a standalone plaza without adding a sidebar or mutating the account', async () => {
  route.path = '/model-plaza'
  const store = useMembershipStore()
  store.previewId = 'diamond'
  const view = mount(MemberSurface)
  expect(view.classes()).toContain('member-standalone')
  expect(view.find('.sidebar').exists()).toBe(false)
  expect(view.classes()).toContain('vip-premier')
  store.set(7, { ...summary, config: { ...summary.config, levels: levels.slice(0, 4) } })
  await nextTick()
  expect(store.previewId).toBe('')
  expect(view.attributes('data-vip')).toBe('2')
  expect(view.find('.member-preview').exists()).toBe(false)
  view.unmount()
})

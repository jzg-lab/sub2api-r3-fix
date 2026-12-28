import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { nextTick, reactive } from 'vue'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import AppLayout from '../AppLayout.vue'
import MemberSurface from '../MemberSurface.vue'
import { useMembershipStore } from '@/stores/membership'
import { customMark, memberFinish, memberName, memberTone } from '@/utils/memberFinish'
import MemberCrest from '@/components/user/MemberCrest.vue'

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

afterEach(() => vi.unstubAllGlobals())

beforeEach(() => {
  // The shared table mock matches every media query, including reduced motion.
  vi.stubGlobal('matchMedia', () => ({ matches: false }))
  setActivePinia(createPinia())
  localStorage.removeItem('member-effects:7')
  localStorage.removeItem('member-effects:7:palette')
  localStorage.removeItem('member-effects:7:singularity')
  localStorage.removeItem('member-effects:8:singularity')
  localStorage.removeItem('member-effects:8')
  localStorage.removeItem('member-effects:7:skin')
  route.meta.requiresAdmin = false
  route.path = '/vip'
  auth.user.id = 7
  useMembershipStore().set(7, summary)
  useMembershipStore().artReady = true
})

it('previews the selected ornamentation across console routes without changing membership', async () => {
  route.path = '/dashboard'
  const view = render()
  const skins = ['comet', 'moon', 'planet', 'star', 'galaxy', 'singularity', 'singularity']
  for (const [rank, level] of levels.entries()) {
    useMembershipStore().previewId = level.id
    await vi.dynamicImportSettled()
    expect(useMembershipStore().displayIndex).toBe(rank)
    expect(useMembershipStore().displayLevel?.id).toBe(level.id)
    expect(view.attributes('data-vip')).toBe(String(rank))
    expect(view.attributes('data-sky')).toBe(skins[rank])
    expect(view.classes('vip-dusk')).toBe(['moon', 'planet', 'galaxy'].includes(skins[rank]))
    expect(view.attributes('style')).toContain('--vip-day')
    expect(view.attributes('style')).not.toContain('undefined')
    expect(view.find('.member-sky canvas').exists()).toBe(false)
    expect(view.find('.sky-edge').exists()).toBe(rank >= 2)
    const { style } = view.element as HTMLElement
    for (const mode of ['day', 'night']) {
      const name = rank >= 5 ? 'horizon' : skins[rank]
      expect(style.getPropertyValue(`--vip-${mode}-side`)).toContain(`${name}-side.webp`)
      expect(style.getPropertyValue(`--vip-${mode}`)).toContain(`${name}.webp`)
    }
    expect(view.attributes('data-view')).toBe(rank >= 5 ? 'near' : undefined)
    expect(view.attributes('style')).toContain(rank >= 5 ? 'horizon.webp' : skins[rank] + '.webp')
  }
  expect(memberFinish(levels[6], 6)).toBe(5)
  expect(useMembershipStore().levelIndex).toBe(2)
  route.path = '/activities/checkin'
  await nextTick()
  expect(view.attributes('data-vip')).toBe('6')
  expect(view.find('.sky-horizon').exists()).toBe(false)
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

it('reserves a dark light-mode sidebar for the highest singularity or custom tier', async () => {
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
  store.setCloseUp(false)
  await nextTick()
  expect(view.classes()).toContain('vip-top')
  store.setEffects('off')
  await nextTick()
  expect(view.classes()).not.toContain('vip-top')
  view.unmount()
})

it('keeps the camera local to the account without changing the level, badge or custom color', async () => {
  const store = useMembershipStore()
  store.previewId = 'diamond'
  const view = render()
  expect(view.attributes('data-view')).toBe('near')
  expect(view.attributes('data-sky')).toBe('singularity')
  const near = view.attributes('style')
  store.setCloseUp(false)
  await nextTick()
  expect(view.attributes('data-view')).toBe('wide')
  expect(view.attributes('data-sky')).toBe('singularity')
  expect(view.attributes('style')).not.toBe(near)
  expect(view.attributes('style')).toContain('#123455')
  expect(store.displayLevel?.color).toBe('#123455')
  expect(store.summary?.config.levels[5].color).toBe('#123455')
  expect(store.summary?.level).toBe('silver')
  expect(localStorage.getItem('member-effects:7:singularity')).toBe('wide')
  auth.user.id = 8
  expect(store.closeUp).toBe(true)
  auth.user.id = 7
  expect(store.closeUp).toBe(false)
  expect(store.displayLevel?.color).toBe('#123452')
  await nextTick()
  expect(view.attributes('data-view')).toBeUndefined()
  store.setEffects('off')
  store.previewId = 'base'
  await nextTick()
  expect(store.displayIndex).toBe(0)
  expect(view.find('.member-sky').exists()).toBe(false)
  await view.get('.member-preview').trigger('click')
  expect(store.displayIndex).toBe(2)
  view.unmount()
})

it('starts legacy palettes in the wide view and respects a later choice on every page', async () => {
  auth.user.id = 8
  localStorage.setItem('member-effects:7:palette', 'violet')
  auth.user.id = 7
  const store = useMembershipStore()
  store.set(7, { ...summary, level: 'diamond' })
  const view = render()
  expect(view.attributes('data-view')).toBe('wide')
  store.setCloseUp(true)
  auth.user.id = 8
  auth.user.id = 7
  route.path = '/dashboard'
  await nextTick()
  expect(view.attributes('data-view')).toBe('near')
  expect(localStorage.getItem('member-effects:7:singularity')).toBe('near')
  expect(localStorage.getItem('member-effects:7:palette')).toBe('violet')
  expect(view.find('canvas').exists()).toBe(false)
  store.applySkin(3)
  await nextTick()
  expect(view.attributes('data-view')).toBeUndefined()
  expect(store.displayIndex).toBe(5)
  expect(view.attributes('data-sky')).toBe('star')
  view.unmount()
})

it('observes the visible header only when it has space for a panorama', async () => {
  const observe = vi.fn()
  const disconnect = vi.fn()
  let notify!: (entries: { isIntersecting: boolean }[]) => void
  vi.stubGlobal('IntersectionObserver', class {
    observe = observe
    disconnect = disconnect
    constructor(callback: typeof notify) { notify = callback }
  })
  route.path = '/keys'
  const view = render()
  try {
    await vi.dynamicImportSettled()
    const sky = view.get('.member-sky')
    expect(observe).toHaveBeenCalledWith(sky.element)
    expect(sky.classes()).not.toContain('in-view')
    notify([{ isIntersecting: true }])
    await nextTick()
    expect(sky.classes()).toContain('in-view')
    route.path = '/activities/checkin'
    await nextTick()
    expect(view.find('.sky-horizon').exists()).toBe(false)
    expect(sky.classes()).not.toContain('in-view')
    expect(disconnect).toHaveBeenCalledTimes(1)
    route.path = '/keys'
    await nextTick()
    notify([{ isIntersecting: false }])
    await nextTick()
    expect(sky.classes()).not.toContain('in-view')
    const store = useMembershipStore()
    store.setEffects('static')
    await nextTick()
    expect(disconnect).toHaveBeenCalledTimes(2)
    store.setEffects('dynamic')
    await nextTick()
    expect(observe).toHaveBeenCalledTimes(3)
    route.path = '/vip'
    await nextTick()
    expect(disconnect).toHaveBeenCalledTimes(3)
  } finally {
    view.unmount()
    vi.unstubAllGlobals()
  }
})

it('persists effects per account and removes decoration when disabled', async () => {
  const store = useMembershipStore()
  const view = render()
  store.previewId = 'diamond'
  store.setEffects('static')
  await nextTick()
  expect(view.attributes('data-effects')).toBe('static')
  await vi.dynamicImportSettled()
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

it.each([
  ['/profile', 'profile-overview'], ['/activities/checkin', 'checkin-letter'], ['/model-plaza', 'plaza-nav']
])('keeps the panorama inside the existing title on %s', async (path, title) => {
  route.path = path
  const store = useMembershipStore()
  store.previewId = 'platinum'
  const view = mount(MemberSurface, {
    props: { consoleLayout: path !== '/model-plaza' },
    slots: { default: `<header class="${title}">Title</header>` }
  })
  await vi.dynamicImportSettled()
  expect(view.find('.sky-horizon').exists()).toBe(false)
  expect(view.get(`.${title} .sky-inset`).attributes('aria-hidden')).toBe('true')
  store.setEffects('static')
  await nextTick()
  expect(view.find('.sky-inset .sky-field').exists()).toBe(true)
  expect(view.find('.sky-light').exists()).toBe(false)
  store.setEffects('off')
  await nextTick()
  expect(view.find('.sky-inset').exists()).toBe(false)
  expect(view.get('header').text()).toBe('Title')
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

it('translates only the built-in defaults and honors custom names, colors and badges', () => {
  const name = (key: string) => key
  const star = { ...levels[3], name: '黄金会员', color: '#C49029', icon: 'crown' }
  expect(memberName(star, name)).toBe('membership.sky.star')
  expect(memberFinish(star, 1)).toBe(3)
  expect(customMark(star)).toBe(false)
  const custom = { ...star, name: '晨光', color: '#18bc9c', icon: 'shield' }
  expect(memberName(custom, name)).toBe('晨光')
  expect(memberTone(custom)).toBe('#18bc9c')
  expect(memberName({ ...star, id: 'my-level' }, name)).toBe('黄金会员')
  const crest = mount(MemberCrest, { props: { level: custom, index: 1 } })
  expect(crest.getComponent({ name: 'MemberMark' }).props('icon')).toBe('shield')
  crest.unmount()
  expect(star.name).toBe('黄金会员')
  expect(star.color).toBe('#C49029')
})

it('preserves the selected theme on a standalone route and never leaks it onto the admin root', async () => {
  const store = useMembershipStore()
  store.applySkin(0)
  store.previewId = 'platinum'
  route.path = '/model-plaza'
  const view = mount(MemberSurface)
  expect(view.attributes('data-sky')).toBe('galaxy')
  expect(view.find('canvas').exists()).toBe(false)
  route.path = '/admin'
  await nextTick()
  expect(view.attributes('data-vip')).toBeUndefined()
  expect(view.find('.member-preview').exists()).toBe(false)
  route.path = '/dashboard'
  await nextTick()
  await view.get('.member-preview').trigger('click')
  expect(view.attributes('data-sky')).toBe('comet')
  expect(store.displayIndex).toBe(2)
  view.unmount()
})

it('leaves the dashboard usable until load and idle, cancelling a pending skin when disabled', async () => {
  const store = useMembershipStore()
  store.artReady = false
  route.path = '/dashboard'
  let idle!: () => void
  const schedule = vi.fn((fn: () => void) => { idle = fn; return 25 })
  const cancel = vi.fn()
  vi.stubGlobal('requestIdleCallback', schedule)
  vi.stubGlobal('cancelIdleCallback', cancel)
  const state = vi.spyOn(document, 'readyState', 'get').mockReturnValue('loading')
  const view = render()
  try {
    expect(view.find('main').exists()).toBe(true)
    expect(view.attributes('data-vip')).toBeUndefined()
    expect(schedule).not.toHaveBeenCalled()
    state.mockReturnValue('complete')
    window.dispatchEvent(new Event('load'))
    expect(schedule).toHaveBeenCalledOnce()
    expect(view.find('.member-sky').exists()).toBe(false)
    store.setEffects('off')
    await nextTick()
    expect(cancel).toHaveBeenCalledWith(25)
    expect(view.attributes('style')).toBeUndefined()
    store.setEffects('static')
    await nextTick()
    idle()
    await nextTick()
    await vi.dynamicImportSettled()
    expect(view.attributes('data-sky')).toBe('planet')
    expect(view.find('.member-sky').exists()).toBe(true)
  } finally {
    view.unmount()
    state.mockRestore()
    vi.unstubAllGlobals()
  }
})

it('adapts to narrow screens and reduced motion without rewriting the saved choice', () => {
  const media = new Map<string, EventTarget & { matches: boolean }>()
  vi.stubGlobal('matchMedia', (query: string) => {
    const result = Object.assign(new EventTarget(), { matches: query.includes('coarse') })
    media.set(query, result)
    return result
  })
  vi.spyOn(navigator, 'hardwareConcurrency', 'get').mockReturnValue(8)
  setActivePinia(createPinia())
  localStorage.setItem('member-effects:7', 'dynamic')
  const store = useMembershipStore()
  try {
    expect(store.preference).toBe('dynamic')
    expect(store.quality).toBe('lite')
    const [compact, reduced] = media.values()
    compact.matches = false
    compact.dispatchEvent(new Event('change'))
    expect(store.quality).toBe('high')
    store.setEffects('ultra')
    expect(store.quality).toBe('ultra')
    for (const quality of ['high', 'lite', 'static']) {
      store.reduceQuality()
      expect(store.quality).toBe(quality)
    }
    expect(store.effects).toBe('static')
    expect(localStorage.getItem('member-effects:7')).toBe('ultra')
    auth.user.id = 8
    expect(store.quality).toBe('high')
    store.setEffects('eco')
    expect(store.quality).toBe('lite')
    auth.user.id = 7
    expect(store.quality).toBe('ultra')
    reduced.matches = true
    reduced.dispatchEvent(new Event('change'))
    expect(store.effects).toBe('static')
    expect(store.preference).toBe('ultra')
    store.setEffects('off')
    expect(store.effects).toBe('off')
    reduced.matches = false
    reduced.dispatchEvent(new Event('change'))
    expect(store.effects).toBe('off')
    auth.user.id = 8
    expect(store.preference).toBe('eco')
  } finally {
    store.$dispose()
    vi.restoreAllMocks()
    vi.unstubAllGlobals()
  }
})

it('disconnects the ambient drawing layer on page hide, static mode and exit', async () => {
  const hidden = vi.spyOn(document, 'hidden', 'get').mockReturnValue(false)
  const observe = vi.fn()
  const disconnect = vi.fn()
  vi.stubGlobal('ResizeObserver', class {
    observe = observe
    disconnect = disconnect
  })
  route.path = '/dashboard'
  const view = render()
  try {
    await vi.dynamicImportSettled()
    expect(observe).toHaveBeenCalledWith(view.get('.sky-light').element)
    hidden.mockReturnValue(true)
    document.dispatchEvent(new Event('visibilitychange'))
    await nextTick()
    expect(disconnect).toHaveBeenCalledOnce()
    expect(view.attributes('data-resting')).toBe('true')
    hidden.mockReturnValue(false)
    document.dispatchEvent(new Event('visibilitychange'))
    await nextTick()
    await vi.dynamicImportSettled()
    expect(observe).toHaveBeenCalledTimes(2)
    const store = useMembershipStore()
    store.setEffects('static')
    await nextTick()
    expect(disconnect).toHaveBeenCalledTimes(2)
    expect(view.find('.sky-light').exists()).toBe(false)
    store.setEffects('ultra')
    await nextTick()
    await vi.dynamicImportSettled()
    expect(view.attributes('data-quality')).toBe('ultra')
    expect(observe).toHaveBeenCalledTimes(3)
  } finally {
    view.unmount()
    hidden.mockRestore()
  }
  expect(disconnect).toHaveBeenCalledTimes(3)
})

it('keeps the sidebar live beside the member sky without creating a console banner', async () => {
  const observe = vi.fn()
  const disconnect = vi.fn()
  vi.stubGlobal('ResizeObserver', class {
    observe = observe
    disconnect = disconnect
  })
  vi.stubGlobal('IntersectionObserver', class { observe = vi.fn(); disconnect = vi.fn() })
  const view = mount(MemberSurface, {
    props: { consoleLayout: true }, slots: { default: '<span class="member-rail"></span>' }
  })
  try {
    await vi.dynamicImportSettled()
    expect(view.find('.sky-horizon').exists()).toBe(false)
    expect(observe).toHaveBeenCalledExactlyOnceWith(view.get('.member-rail').element)
    useMembershipStore().setEffects('static')
    await nextTick()
    expect(disconnect).toHaveBeenCalledOnce()
  } finally { view.unmount() }
})

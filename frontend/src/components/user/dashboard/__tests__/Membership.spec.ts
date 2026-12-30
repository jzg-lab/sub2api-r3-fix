import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { createPinia } from 'pinia'
import { afterEach, expect, it, vi } from 'vitest'
import { groupMenu, menuRules, userMenu } from '@/utils/memberMenu'
import { useMembershipStore } from '@/stores/membership'
import { membershipAPI } from '@/api/membership'
import MembershipView from '@/views/user/MembershipView.vue'
import membership from '@/i18n/locales/zh/membership'
import common from '@/i18n/locales/zh/common'

const refreshUser = vi.hoisted(() => vi.fn().mockResolvedValue({}))
vi.mock('@/stores', () => ({
  useAuthStore: () => ({ user: { id: 7 }, refreshUser, isSimpleMode: true }),
  useAppStore: () => ({})
}))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ user: { id: 7 } }) }))
vi.mock('@/api/client', () => ({ apiClient: {} }))

afterEach(() => {
  for (const suffix of ['', ':skin', ':singularity']) localStorage.removeItem('member-effects:7' + suffix)
  vi.unstubAllGlobals()
})

it('groups available items, consolidates recharge options and drops empty groups', () => {
  const entries = userMenu({
    channel_monitor_enabled: false, subscription_enabled: false,
    custom_menu_items: [{ id: 'hello', label: '在线使用', visibility: 'user', url: '', icon_svg: '', sort_order: 0 }]
  }, false, key => key)
  const groups = groupMenu(entries)
  expect(groups.map(s => s.group)).toEqual(['work','tools','billing','benefits'])
  expect(groups[3].items.map(i => i.path)).toEqual(['/vip','/activities','/activities/checkin'])
  expect(userMenu({}, true, key => key).some(i => i.path === '/activities')).toBe(false)
  const changed = groupMenu(entries, [
    { path: '/custom/hello', group: 'work', hidden: false },
    { path: '/purchase', group: 'billing', hidden: true },
    { path: '/monitor', group: 'tools', hidden: false }
  ])
  expect(changed.map(s => s.group)).toEqual(['work','tools','billing','benefits'])
  expect(changed[0].items[0].path).toBe('/custom/hello')
  expect(changed.flatMap(s => s.items.map(i => i.path))).not.toContain('/monitor')
  expect(changed.flatMap(s => s.items.map(i => i.path))).not.toContain('/purchase')
})

it('uses only enabled entries in both user and admin menus, ignoring obsolete saved links', () => {
  const entries = userMenu({ payment_enabled: false, subscription_enabled: false, available_channels_enabled: false, mcp_enabled: false }, false, key => key)
  const stale = ['/batch-image', '/available-channels', '/settings/mcp', '/orders', '/custom/missing'].map(path => ({ path, hidden: false, group: 'tools' as const }))
  const rules = menuRules(entries, stale)
  const groups = groupMenu(entries, stale)
  expect(groups.map(g => g.group)).toEqual(['work', 'tools', 'billing', 'benefits'])
  expect(groups[2].items.map(i => i.path)).toEqual(['/redeem'])
  expect(rules.map(r => r.path)).toEqual(groups.flatMap(g => g.items.map(i => i.path)))
  expect(groups.find(g => g.group === 'tools')?.items.map(i => i.path)).toEqual(['/quality-test', '/online', '/teams', '/connect', '/token-ranking'])
  expect(userMenu({}, true, k => k).some(i => i.path === '/redeem')).toBe(false)
})

it('keeps the first screen and wallet in sync after a successful claim', async () => {
  const mockLevel = { id: 'base', name: '普通会员', threshold: 0, rate: 2, reward: 0, icon: 'star', color: '#123abc', note: '' }
  const state = {
    level: 'base', manual: false, total: 650, pending: 8, upgrades: 0, revision: 2,
    claimed: [], history: [], config: { menu: [], description: '', levels: [
      mockLevel, { ...mockLevel, id: 'silver', name: '白银会员', threshold: 1000 }
    ] }
  }
  vi.spyOn(membershipAPI, 'get').mockResolvedValueOnce(state).mockResolvedValue({ ...state, pending: 0 })
  const claim = vi.spyOn(membershipAPI, 'claim').mockResolvedValue({ credited: 8 })
  const i18n = createI18n({legacy:false, locale:'zh',messages:{ zh:{...common,membership} }})
  const pinia = createPinia()
  useMembershipStore(pinia).artReady = true
  const view = mount(MembershipView, { global: {
    plugins: [pinia, i18n], stubs: { AppLayout: { template: '<main><slot/></main>' }, RouterLink: true }
  } })
  await flushPromises()
  await vi.dynamicImportSettled()
  const summary = view.get('.pass + button.sky-summary')
  expect(summary.attributes('aria-label')).toBe('查看充值与领取明细')
  expect(summary.element.nextElementSibling).toBe(view.get('.account').element)
  const scroll = vi.fn()
  Object.assign(view.get('.account').element, { scrollIntoView: scroll })
  await summary.trigger('click')
  expect(scroll).toHaveBeenCalledWith(expect.objectContaining({ block: 'center' }))
  expect(summary.text()).toContain('$650')
  expect(view.get('.sky-summary').text()).toContain('$8')
  expect(view.text()).toContain('再充值 $350')
  expect(view.get('progress').attributes('value')).toBe('65')
  await view.get('.choice:nth-child(2)').trigger('click')
  expect(view.get('.pass').text()).toContain('等级预览')
  expect(view.get('.pass').attributes('data-finish')).toBe('2')
  expect(view.get('.name').text()).toBe('行星')
  expect(view.get('.sky-stage').attributes('data-sky')).toBe('planet')
  expect(view.get('.sky-art img').attributes('src')).toBeTruthy()
  expect(view.get('.wallet').text()).toContain('$8')
  expect(view.get('.skin-bar').text()).toContain('此皮肤仅可预览')
  expect(view.get('[aria-current=true]').text()).toContain('彗星')
  await view.get('.status .back').trigger('click')
  expect(view.get('.pass').text()).toContain('彗星')
  expect(view.get('.skin-bar').text()).toContain('当前皮肤 · 彗星')
  await view.get('.collect').trigger('click')
  await flushPromises()
  expect(claim).toHaveBeenCalledWith(2)
  expect(refreshUser).toHaveBeenCalledOnce()
  expect(view.text()).toContain('已领取 $8')
  expect(view.text()).not.toContain('领取到余额')
  expect(view.get('.amount').text()).toBe('$0')
  expect(view.get('.sky-summary').text()).toContain('$0')
  expect(view.get('.sky-summary').text()).not.toContain('$8')
  useMembershipStore(pinia).setEffects('off')
  await flushPromises()
  expect(view.find('.sky-summary').exists()).toBe(false)
  expect(view.get('.amount').text()).toBe('$0')
  useMembershipStore(pinia).setEffects('dynamic')
  view.unmount()
})

it('keeps the real rate, next threshold and wallet when wearing a lower skin, and previews the real skin again', async () => {
  const base = { id: 'base', name: '普通会员', threshold: 0, rate: 0, reward: 0, icon: 'star', color: '#5271bd', note: '' }
  const levels = [
    base,
    { ...base, id: 'bronze', threshold: 1000, rate: 2, name: '青铜会员' },
    { ...base, id: 'silver', threshold: 5000, rate: 5, name: '白银会员' }
  ]
  const state = {
    level: 'bronze', manual: false, total: 1300, pending: 5, upgrades: 6, revision: 3,
    claimed: [], history: [], config: { menu: [], description: '', levels }
  }
  vi.spyOn(membershipAPI, 'get').mockResolvedValue(state)
  const pinia = createPinia()
  useMembershipStore(pinia).artReady = true
  const i18n = createI18n({ legacy: false, locale: 'zh', messages: { zh: { ...common, membership } } })
  const view = mount(MembershipView, { global: {
    plugins: [pinia, i18n], stubs: { AppLayout: { template: '<main><slot/></main>' }, RouterLink: true }
  } })
  await flushPromises()
  await vi.dynamicImportSettled()
  const store = useMembershipStore(pinia)
  await view.get('.choice:first-child').trigger('click')
  await view.get('.skin-bar button').trigger('click')
  expect(view.get('.sky-stage').attributes('data-sky')).toBe('comet')
  expect(view.get('.name').text()).toBe('卫星')
  expect(view.get('.identity').text()).toContain('彗星皮肤')
  expect(view.get('.identity strong').text()).toBe('2%')
  expect(view.get('.status').text()).toContain('再充值 $3,700 可达到行星门槛')
  expect(view.get('.amount').text()).toBe('$11')
  await view.get('[aria-current=true]').trigger('click')
  expect(store.previewId).toBe('bronze')
  await view.get('.wallet button').trigger('click')
  await flushPromises()
  expect(store.previewId).toBe('bronze')
  expect(view.get('.sky-stage').attributes('data-sky')).toBe('moon')
  await view.get('.skin-bar button').trigger('click')
  expect(store.previewId).toBe('')
  expect(store.skinIndex).toBe(store.levelIndex)
  const choices = view.findAll('.appearance button')
  expect(choices.map(choice => choice.text())).toEqual(['默认皮肤', '静态星空', '节能模式', '自动适配', '极致画质'])
  for (const [i, mode] of ['static', 'eco', 'dynamic', 'ultra'].entries()) {
    await choices[i + 1].trigger('click')
    expect(choices[i + 1].attributes('aria-pressed')).toBe('true')
    expect(localStorage.getItem('member-effects:7')).toBe(mode)
    expect(store.levelIndex).toBe(1)
  }
  const plain = choices[0]
  expect(plain.text()).toBe('默认皮肤')
  await plain.trigger('click')
  await flushPromises()
  expect(plain.attributes('aria-pressed')).toBe('true')
  expect(view.get('.skin-bar').text()).toContain('当前皮肤 · 默认皮肤')
  expect(localStorage.getItem('member-effects:7')).toBe('off')
  expect(view.find('.sky-stage').exists()).toBe(false)
  expect(view.find('.gallery img').exists()).toBe(false)
  expect(view.get('.showcase').attributes('style')).toBeUndefined()
  expect(view.get('.wallet').attributes('style')).toBeUndefined()
  expect(view.get('.amount').text()).toBe('$11')
  expect(view.get('.status').text()).toContain('再充值 $3,700')
  await view.get('.choice:first-child').trigger('click')
  expect(view.find('.sky-stage').exists()).toBe(false)
  await view.get('.skin-bar button').trigger('click')
  expect(store.effects).toBe('static')
  expect(store.skinIndex).toBe(0)
  expect(store.levelIndex).toBe(1)
  expect(view.get('.amount').text()).toBe('$11')
  view.unmount()
})

it('waits for the gallery before fetching thumbnails, preserves the camera and uses the actual reward', async () => {
  let reveal!: () => void
  vi.stubGlobal('IntersectionObserver', class {
    constructor(private notify: (entries: { isIntersecting: boolean }[]) => void) {}
    observe(element: HTMLElement) {
      if (element.classList.contains('gallery')) reveal = () => this.notify([{ isIntersecting: true }])
    }
    disconnect() {}
  })
  const levels = ['base', 'bronze', 'silver', 'gold', 'platinum', 'diamond'].map((id, i) => ({
    id, name: id, threshold: i * 1000, rate: i, reward: i * 3, icon: 'star', color: '#b89555', note: ''
  }))
  const state = {
    level: 'silver', manual: false, total: 2300, pending: 9, upgrades: 6, revision: 3,
    claimed: [], history: [], config: { menu: [], description: '', levels }
  }
  vi.spyOn(membershipAPI, 'get').mockResolvedValue(state)
  const pinia = createPinia()
  useMembershipStore(pinia).artReady = true
  const i18n = createI18n({ legacy: false, locale: 'zh', messages: { zh: { ...common, membership } } })
  const view = mount(MembershipView, { global: {
    plugins: [pinia, i18n], stubs: { AppLayout: { template: '<main><slot /></main>' }, RouterLink: true }
  } })
  await flushPromises()
  await vi.dynamicImportSettled()
  const store = useMembershipStore(pinia)
  expect(view.findAll('.gallery img')).toHaveLength(0)
  reveal()
  await flushPromises()
  expect(view.findAll('.gallery img')).toHaveLength(6)
  vi.unstubAllGlobals()
  expect(view.find('.preview-actions').exists()).toBe(false)
  await view.get('.choice:last-child').trigger('click')
  expect(view.get('.sky-stage').attributes('data-view')).toBe('near')
  const near = view.get('.choice:last-child img').attributes('src')
  await view.get('.camera button:first-child').trigger('click')
  expect(view.get('.sky-stage').attributes('data-view')).toBe('wide')
  expect(view.get('.choice:last-child img').attributes('src')).not.toBe(near)
  await view.get('[aria-label="预览下一档"]').trigger('click')
  expect(view.get('.name').text()).toBe('base')
  expect(view.find('.camera').exists()).toBe(false)
  await view.get('[aria-label="预览上一档"]').trigger('click')
  expect(view.get('.sky-stage').attributes('data-view')).toBe('wide')
  expect(view.get('.skin-bar').text()).toContain('此皮肤仅可预览')
  expect(view.get('.amount').text()).toBe('$15')
  await view.get('.status .back').trigger('click')
  expect(store.themeIndex).toBe(2)
  expect(view.find('.camera').exists()).toBe(false)
  expect(view.find('.preview-actions').exists()).toBe(false)
  expect(view.get('.amount').text()).toBe('$15')
  view.unmount()
  localStorage.removeItem('member-effects:7:singularity')
})

it('inserts new links beside their anchors in legacy menus and respects explicit overrides', () => {
  const entries = userMenu({}, false, key => key)
  const legacy = [
    { path: '/vip', group: 'benefits', hidden: false },
    { path: '/activities/checkin', group: 'benefits', hidden: false },
    { path: '/connect', group: 'tools', hidden: false },
    { path: '/teams', group: 'tools', hidden: false }
  ] as const
  const paths = menuRules(entries, [...legacy]).map(item => item.path)
  expect(paths.slice(0, 6)).toEqual(['/vip', '/activities', '/activities/checkin', '/connect', '/token-ranking', '/teams'])
  const saved = menuRules(entries, [{ path: '/activities', group: 'work', hidden: true }, ...legacy])
  expect(saved.filter(item => item.path === '/activities')).toEqual([{ path: '/activities', group: 'work', hidden: true }])
})

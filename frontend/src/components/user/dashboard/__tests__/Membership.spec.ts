import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { createPinia } from 'pinia'
import { expect, it, vi } from 'vitest'
import { groupMenu, menuRules, userMenu } from '@/utils/memberMenu'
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
  expect(groups.find(g => g.group === 'tools')?.items.map(i => i.path)).toEqual(['/quality-test', '/online', '/token-ranking', '/teams', '/connect'])
  expect(userMenu({}, true, k => k).some(i => i.path === '/redeem')).toBe(false)
})

it('shows the upgrade gap and refreshes credit after a successful claim', async () => {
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
  const view = mount(MembershipView, {global: {plugins: [createPinia(), i18n], stubs:{ AppLayout: {template:'<main><slot/></main>'}, RouterLink:true }}})
  await flushPromises()
  expect(view.text()).toContain('再充值 $350')
  expect(view.get('progress').attributes('value')).toBe('65')
  await view.get('.choice:nth-child(2)').trigger('click')
  expect(view.get('.pass').text()).toContain('等级预览')
  expect(view.get('.pass').attributes('data-finish')).toBe('2')
  expect(view.get('.wallet').text()).toContain('$8')
  expect(view.get('.skin-bar').text()).toContain('此皮肤仅可预览')
  expect(view.get('[aria-current=true]').text()).toContain('普通会员')
  await view.get('.status button').trigger('click')
  expect(view.get('.pass').text()).toContain('普通会员')
  expect(view.get('.skin-bar').text()).toContain('当前皮肤 · 普通会员')
  await view.get('.collect').trigger('click')
  await flushPromises()
  expect(claim).toHaveBeenCalledWith(2)
  expect(refreshUser).toHaveBeenCalledOnce()
  expect(view.text()).toContain('已领取 $8')
  expect(view.text()).not.toContain('领取到余额')
  view.unmount()
})

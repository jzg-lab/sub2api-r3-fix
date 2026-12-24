import { nextTick, reactive } from 'vue'
import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import AppSidebar from '../AppSidebar.vue'
import { guides, nativeTools } from '@/utils/nativeTools'

const auth = reactive({ isAdmin: true, isSimpleMode: false, user: { id: 1, balance: 10 } })
const refreshMembership = vi.fn()
const app = {
  backendModeEnabled: false, sidebarCollapsed: false, sidebarScrollTop: 0,
  cachedPublicSettings: {
    custom_menu_items: [
      ...nativeTools.map(tool => ({ id: tool.previous.split('/')[2], label: 'legacy' })),
      { id: 'store', label: '兑换码购买', url: 'https://store.example.test' }, { id: 'other', label: 'Extra tool' }
    ].map((item, sort_order) => ({ ...item, visibility: 'user', sort_order }))
  }
}

vi.mock('vue-router', () => ({ useRoute: () => ({ path: '/online' }), useRouter: () => ({}) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/api/client', () => ({ apiClient: {} }))
vi.mock('@/stores/app', () => ({ useAppStore: () => app }))
vi.mock('@/stores', () => ({
  useAppStore: () => app,
  useAuthStore: () => auth,
  useOnboardingStore: () => ({}),
  useAdminSettingsStore: () => ({ customMenuItems: [], fetch: vi.fn() })
}))
vi.mock('@/stores/membership', () => ({
  useMembershipStore: () => ({
    refresh: refreshMembership,
    summary: { config: { menu: [{ path: '/connect', group: 'tools', hidden: true }] } }
  })
}))
vi.mock('@/components/common/VersionBadge.vue', () => ({ default: { template: '<span />' } }))

function render() {
  return mount(AppSidebar, { global: { stubs: { RouterLink: { template: '<a><slot /></a>' }, MemberMark: true, Icon: true, PersonalWalletCard: true } } })
}

beforeEach(() => {
  vi.stubGlobal('matchMedia', () => ({ matches: false }))
  auth.isAdmin = true
  auth.isSimpleMode = false
  app.backendModeEnabled = false
})
afterEach(() => vi.unstubAllGlobals())

it('keeps the admin guide with the native tools, separate from billing and benefits', async () => {
  const view = render()
  const sections = view.findAll('.sidebar-section').filter(s => s.find('.sidebar-section-title').exists())
  expect(sections.map(s => s.get('.sidebar-section-title').text())).toEqual([
    'nav.myAccount', 'membership.tools', 'membership.billing', 'membership.benefits'
  ])
  const tools = sections[1]
  expect(tools.findAll('a').map(a => a.attributes('to'))).toEqual([
    '/quality-test', '/online', '/token-ranking', '/teams', '/custom/other'
  ])
  expect(view.find('a[to="/admin/teams"]').exists()).toBe(true)
  const toggle = tools.get('button[aria-expanded]')
  await toggle.trigger('click')
  expect(tools.findAll('a[to^="/connect/"]').map(a => a.attributes('to'))).toEqual(guides.map(g => g.path))
  await toggle.trigger('click')
  expect(tools.findAll('a[to^="/connect/"]')).toHaveLength(0)
  expect(sections[2].find('a[to="/purchase"]').exists()).toBe(true)
  expect(view.find('a[to="/custom/store"]').exists()).toBe(false)
  expect(view.find('a[to="/redeem"]').exists()).toBe(false)
  expect(view.findAll('a[to="/profile"]')).toHaveLength(1)
  expect(view.find('a[to="/dashboard"]').exists()).toBe(false)
  view.unmount()
})

it('keeps the fixed user sidebar outside the relative-positioned console content styles', () => {
  auth.isAdmin = false
  const view = render()
  expect(view.get('.sidebar').classes()).not.toContain('user-console')
  view.unmount()
})

it('preserves member visibility rules and the dashboard link', () => {
  auth.isAdmin = false
  const view = render()
  expect(view.find('a[to="/dashboard"]').exists()).toBe(true)
  expect(view.find('a[to="/online"]').exists()).toBe(true)
  expect(view.find('a[to="/teams"]').exists()).toBe(true)
  expect(view.find('a[to="/admin/teams"]').exists()).toBe(false)
  expect(view.find('button[title="guide.title"]').exists()).toBe(false)
  expect(view.findAll('a[to="/profile"]')).toHaveLength(1)
  view.unmount()
})

it.each([true, false])('hides personal sections in simple admin or backend-only member mode (admin=%s)', isAdmin => {
  auth.isAdmin = isAdmin
  auth.isSimpleMode = isAdmin
  app.backendModeEnabled = !isAdmin
  const view = render()
  expect(view.find('a[to="/online"]').exists()).toBe(false)
  expect(view.find('a[to="/teams"]').exists()).toBe(false)
  expect(view.find('a[to="/admin/teams"]').exists()).toBe(false)
  expect(view.find('button[title="guide.title"]').exists()).toBe(false)
  expect(view.find('a[to="/profile"]').exists()).toBe(false)
  expect(view.findAll('a[to="/keys"]')).toHaveLength(isAdmin ? 1 : 0)
  view.unmount()
})

it('skips membership requests for live debits but refreshes after a profile credit', async () => {
  const view = render()
  refreshMembership.mockClear()
  auth.user.balance = 9
  await nextTick()
  expect(refreshMembership).not.toHaveBeenCalled()
  auth.user = { id: 1, balance: 25 }
  await nextTick()
  expect(refreshMembership).toHaveBeenCalledOnce()
  view.unmount()
})

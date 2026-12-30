import { reactive } from 'vue'
import { afterEach, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { viewGlobals } from '@/__tests__/view'
import { apiClient } from '@/api/client'
import { useAppStore } from '@/stores/app'
import Select from '@/components/common/Select.vue'
import zh from '@/i18n/locales/zh'
import UserDashboardCharts from '@/components/user/dashboard/UserDashboardCharts.vue'
import DashboardView from '../DashboardView.vue'
import OnlineView from '../OnlineView.vue'

const auth = reactive({
  user: { id: 1, balance: 6.25, enterprise: false } as { id: number; balance: number; enterprise: boolean } | null,
  isSimpleMode: false, refreshUser: vi.fn()
})
const push = vi.fn()
vi.mock('vue-chartjs', () => ({ Doughnut: { template: '<canvas />' } }))
vi.mock('vue-router', () => ({ useRouter: () => ({ push }) }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => auth }))
vi.mock('@/composables/useBatchImageAccess', () => ({
  useBatchImageAccess: () => ({ canUseBatchImage: true, refreshBatchImageAccess: vi.fn() })
}))
enableAutoUnmount(afterEach)
afterEach(() => {
  vi.restoreAllMocks()
  auth.user = { id: 1, balance: 6.25, enterprise: false }
  auth.isSimpleMode = false
})

async function open() {
  const calls: Record<string, unknown> = {
    '/usage/dashboard/stats': { total_requests: 6 },
    '/usage/dashboard/models': { models: [] },
    '/usage/dashboard/trend': { trend: [] },
    '/user/platform-quotas': { platform_quotas: [{ platform: 'openai', daily_used_usd: 2 }] },
    '/activities/benefits': { items: [{ title: 'Grant', campaign_id: 81, usable: 120 }] },
    '/usage': { items: Array.from({ length: 6 }, (_, i) => ({
      id: i, model: 'model-' + i, billing_type: i === 0 ? 2 : 0, actual_cost: 0.006, total_cost: 0.012,
      input_tokens: 400, output_tokens: 50, activity_charge: { raw: 450, debited: 900 }, created_at: '2026-01-01'
    })) }
  }
  const get = vi.spyOn(apiClient, 'get').mockImplementation(async path => ({ data: calls[path] }))
  const global = viewGlobals()
  const page = mount(DashboardView, { global: { ...global, stubs: {
    ...global.stubs, RouterLink: RouterLinkStub, TeamLinks: true, DateRangePicker: true,
    Select: true, Doughnut: true, TokenUsageTrend: true, UserDashboardStats: {
      props: ['balance', 'platformQuotas'],
      template: '<div>{{ balance }} {{ platformQuotas[0]?.platform }}<slot name="charts"/><slot name="actions"/></div>'
    }
  } } })
  await flushPromises()
  return { page, get }
}

it('distinguishes activity debits from costs in only the five most recent calls', async () => {
  const { page, get } = await open()
  expect(get).toHaveBeenCalledWith('/activities/benefits', { params: { state: 'active' } })
  for (const text of ['6.25', 'openai', '900 Token', '$0.0060', '$0.0120', 'model-4']) expect(page.text()).toContain(text)
  expect(page.text()).not.toContain('model-5')
  const grant = () => page.findAllComponents(RouterLinkStub).find(link => link.text().includes('Grant'))!
  expect(grant().props('to')).toBe('/subscriptions')
  useAppStore().$patch({ cachedPublicSettings: { subscription_enabled: false } })
  await flushPromises()
  expect(grant().props('to')).toBe('/activities?campaign=81')
  await page.findAll('nav button').find(b => b.text().includes(zh.dashboard.batchImageAgent))!.trigger('click')
  expect(push).toHaveBeenCalledWith('/batch-image')
})

it('requests the selected granularity and refreshes charts without a second stats call', async () => {
  const { page, get } = await open()
  const select = page.getComponent(Select)
  select.vm.$emit('update:modelValue', 'hour')
  select.vm.$emit('change')
  await flushPromises()
  expect(get).toHaveBeenCalledWith('/usage/dashboard/trend', { params: expect.objectContaining({ granularity: 'hour' }) })
  expect(get.mock.calls.filter(([path]) => path === '/usage/dashboard/stats')).toHaveLength(1)
  await page.get('header button').trigger('click')
  await flushPromises()
  expect(get.mock.calls.filter(([path]) => path === '/usage/dashboard/stats')).toHaveLength(2)
})

it('keeps the trend and model distribution for the most recent selection', async () => {
  const { page, get } = await open()
  const charts = page.getComponent(UserDashboardCharts)
  let finish!: (data: unknown) => void
  get.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    .mockResolvedValueOnce({ data: { models: [{ model: 'old', requests: 99, total_tokens: 990, cost: 5, actual_cost: 4 }] } })
    .mockResolvedValueOnce({ data: { trend: [{ requests: 17 }] } })
    .mockResolvedValueOnce({ data: { models: [] } })
  charts.vm.$emit('update:granularity', 'hour')
  charts.vm.$emit('granularityChange')
  charts.vm.$emit('update:granularity', 'day')
  charts.vm.$emit('granularityChange')
  await flushPromises()
  expect(charts.props('loading')).toBe(false)
  finish({ data: { trend: [{ requests: 99 }] } })
  await flushPromises()
  expect(charts.props('trend')).toEqual([{ requests: 17 }])
  expect(charts.props('models')).toEqual([])
})

it.each(['simple', 'enterprise'])('does not request personal grants for %s accounts', async mode => {
  auth.isSimpleMode = mode === 'simple'
  auth.user!.enterprise = mode === 'enterprise'
  const { get, page } = await open()
  expect(get.mock.calls.map(([path]) => path)).not.toContain('/activities/benefits')
  expect(page.text()).not.toContain('Grant')
})

it('remounts online chat when the user changes and removes it at logout', async () => {
  const global = viewGlobals()
  const page = mount(OnlineView, { global: { ...global, stubs: {
    ...global.stubs, OnlineChat: { props: ['userId'], template: '<input :placeholder="String(userId)"/>' }
  } } })
  await page.get('input').setValue('first account draft')
  auth.user!.id = 2
  await flushPromises()
  expect(page.get('input').attributes('placeholder')).toBe('2')
  expect(page.get('input').element.value).toBe('')
  auth.user = null
  await flushPromises()
  expect(page.find('input').exists()).toBe(false)
})

it('clears old-period figures when the new chart request fails and ignores stale errors', async () => {
  const { page, get } = await open()
  const charts = page.getComponent(UserDashboardCharts)
  get.mockResolvedValueOnce({ data: { trend: [{ requests: 55 }] } })
    .mockResolvedValueOnce({ data: { models: [{ model: 'earlier', requests: 55, total_tokens: 77, cost: 4, actual_cost: 3 }] } })
  charts.vm.$emit('granularityChange')
  await flushPromises()
  expect(charts.props('trend')).toEqual([{ requests: 55 }])
  let reject!: (e: Error) => void
  get.mockReturnValueOnce(new Promise((_, fail) => { reject = fail }))
    .mockResolvedValueOnce({ data: {} })
    .mockRejectedValueOnce(new Error('new range unavailable'))
    .mockResolvedValueOnce({ data: {} })
  charts.vm.$emit('dateRangeChange')
  charts.vm.$emit('update:granularity', 'hour')
  charts.vm.$emit('granularityChange')
  reject(new Error('obsolete'))
  await flushPromises()
  expect(useAppStore().toasts.map(toast => toast.message)).toEqual([zh.usage.failedToLoad])
  expect(charts.props('trend')).toEqual([])
  expect(charts.props('models')).toEqual([])
  expect(charts.props('loading')).toBe(false)
  get.mockResolvedValueOnce({ data: {} }).mockResolvedValueOnce({ data: {} })
  charts.vm.$emit('granularityChange')
  await flushPromises()
  expect(charts.props('models')).toEqual([])
})

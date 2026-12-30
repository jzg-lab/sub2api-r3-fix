import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, expect, it, vi } from 'vitest'
import { apiClient } from '@/api/client'
import { viewGlobals } from '@/__tests__/view'
import zh from '@/i18n/locales/zh'
import SubscriptionsView from '../SubscriptionsView.vue'

const push = vi.hoisted(() => vi.fn())
vi.mock('vue-router', () => ({ useRouter: () => ({ push }) }))
enableAutoUnmount(afterEach)
afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
})

const plan = { id: 1, group_id: 42, status: 'active', group: { platform: 'openai', name: 'Starter' } }
const benefits = { data: { items: [{ campaign_id: 4, title: 'Newcomer' }] } }
const setup = (plans: unknown[], load = vi.fn().mockResolvedValue(benefits)) => {
  const get = vi.spyOn(apiClient, 'get').mockImplementation(async url => {
    if (url === '/subscriptions') return { data: plans }
    if (url === '/activities/benefits') return load()
    throw new Error(url)
  })
  const global = viewGlobals()
  const wrapper = mount(SubscriptionsView, { global: { ...global, stubs: {
    ...global.stubs, BenefitSubscription: { props: ['item'], template: '<span>{{ item.title }}</span>' }
  } } })
  return { wrapper, get }
}

it('keeps renewal on the selected paid group and separates free activity grants', async () => {
  const { wrapper } = setup([plan, { ...plan, id: 2, group_id: 7, group: null, status: 'expired' }])
  await flushPromises()
  expect(wrapper.text()).toContain('Group #7')
  expect(wrapper.text()).toContain('Newcomer')
  expect(wrapper.text()).toContain(zh.userSubscriptions.unlimited)
  const renew = wrapper.findAll('button').filter(b => b.text() === zh.payment.renewNow)
  expect(renew).toHaveLength(1)
  await renew[0].trigger('click')
  expect(push).toHaveBeenCalledWith({ path: '/purchase', query: { tab: 'subscription', group: '42' } })
  const tabs = wrapper.findAll('[aria-pressed]')
  await tabs[1].trigger('click')
  expect(wrapper.text()).not.toContain('Newcomer')
  await tabs[2].trigger('click')
  expect(wrapper.text()).not.toContain('Starter')
  expect(wrapper.text()).toContain('Newcomer')
})

it('caps over-limit bars and distinguishes a single expiring allocation from rolling windows', async () => {
  vi.useFakeTimers({ toFake: ['Date'] })
  const now = new Date(2026, 4, 2, 10)
  vi.setSystemTime(now)
  const at = (hours: number) => new Date(+now + hours * 3600000).toISOString()
  const { wrapper } = setup([{
    ...plan, starts_at: at(-12), expires_at: at(0.5),
    group: { platform: 'anthropic', daily_limit_usd: 10, weekly_limit_usd: 30, monthly_limit_usd: 60 },
    daily_usage_usd: 12, weekly_usage_usd: 21, monthly_usage_usd: 15,
    daily_window_start: at(-10), weekly_window_start: at(-165), monthly_window_start: at(-24)
  }, { ...plan, id: 2, expires_at: at(24), group: { daily_limit_usd: 20 }, daily_window_start: at(-4) }])
  await flushPromises()
  expect(wrapper.get('.bg-red-500').attributes('style')).toContain('100%')
  expect(wrapper.get('.bg-orange-500[style]').attributes('style')).toContain('70%')
  expect(wrapper.get('.bg-green-500').attributes('style')).toContain('25%')
  for (const item of ['$12.00 / $10.00', '30m', '3h 0m', '29d 0h', '20h 0m', zh.common.today, zh.common.tomorrow]) {
    expect(wrapper.text()).toContain(item)
  }
})

it('distinguishes an unavailable grant list from an empty one and supports retry', async () => {
  const load = vi.fn().mockRejectedValueOnce(new Error('offline')).mockResolvedValue({ data: { items: [] } })
  const { wrapper } = setup([], load)
  await flushPromises()
  expect(wrapper.get('[role=alert]').text()).toContain(zh.keys.benefitLoadError)
  expect(wrapper.text()).not.toContain(zh.userSubscriptions.noActiveSubscriptions)
  await wrapper.get('[role=alert] button').trigger('click')
  await flushPromises()
  expect(wrapper.find('[role=alert]').exists()).toBe(false)
  expect(wrapper.text()).toContain(zh.userSubscriptions.noActiveSubscriptions)
})

it('ignores stale grants after the last one expires and stops refreshing on unmount', async () => {
  const load = vi.fn().mockResolvedValueOnce(benefits)
  const { wrapper, get } = setup([plan], load)
  await flushPromises()
  await wrapper.findAll('[aria-pressed]')[2].trigger('click')
  let resolve!: (data: unknown) => void
  load.mockReturnValueOnce(new Promise(done => { resolve = done })).mockResolvedValue({ data: { items: [] } })
  const refresh = () => document.dispatchEvent(new Event('visibilitychange'))
  refresh()
  refresh()
  await flushPromises()
  resolve(benefits)
  await flushPromises()
  expect(wrapper.text()).toContain('Starter')
  expect(wrapper.text()).not.toContain('Newcomer')
  expect(get.mock.calls.filter(([path]) => path === '/subscriptions')).toHaveLength(1)
  wrapper.unmount()
  refresh()
  expect(load).toHaveBeenCalledTimes(3)
})

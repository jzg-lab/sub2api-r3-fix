import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, expect, it, vi } from 'vitest'
import { useAppStore } from '@/stores/app'
import { apiClient } from '@/api/client'
import { viewGlobals } from '@/__tests__/view'
import zh from '@/i18n/locales/zh'
import AdminPaymentDashboardView from '../AdminPaymentDashboardView.vue'

enableAutoUnmount(afterEach)
afterEach(() => { vi.restoreAllMocks() })
const stats = {
  today_amount: { USD: 20, CNY: 43 }, total_amount: { USD: 60, CNY: 72 }, avg_amount: { USD: 10, CNY: 12 },
  today_count: 4, total_count: 12, payment_methods: [{ type: 'alipay', count: 2, amount: { CNY: 43 } }],
  top_users: { USD: [{ user_id: 7, email: 'top@example.com', amount: 20 }], CNY: [] }
}
function open() {
  const global = viewGlobals()
  return mount(AdminPaymentDashboardView, { global: { ...global, stubs: { ...global.stubs, DailyRevenueChart: true } } })
}

it('keeps totals and rankings separated by currency and refreshes the selected time range', async () => {
  const get = vi.spyOn(apiClient, 'get').mockResolvedValue({ data: stats })
  const page = open()
  await flushPromises()
  expect(get).toHaveBeenCalledWith('/admin/payment/dashboard', { params: { days: 30 } })
  for (const [currency, amount] of [['USD', 60], ['CNY', 72], ['USD', 20], ['CNY', 43]] as const) {
    expect(page.text()).toContain(new Intl.NumberFormat(undefined, { style: 'currency', currency }).format(amount))
  }
  expect(page.text()).toContain('top@example.com')
  get.mockResolvedValue({ data: { ...stats, payment_methods: [], top_users: {} } })
  await page.findAll('button')[2].trigger('click')
  await flushPromises()
  expect(page.text()).not.toContain('top@example.com')
  expect(page.text()).toContain(zh.payment.admin.noData)
  await page.get('[title]').trigger('click')
  expect(get).toHaveBeenLastCalledWith('/admin/payment/dashboard', { params: { days: 90 } })
})

it('discards late revenue figures from a previous date range', async () => {
  let finish!: (value: unknown) => void
  vi.spyOn(apiClient, 'get').mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    .mockResolvedValueOnce({ data: { ...stats, top_users: {} } })
  const page = open()
  await page.findAll('button')[0].trigger('click')
  await flushPromises()
  finish({ data: stats })
  await flushPromises()
  expect(page.text()).toContain(zh.payment.admin.noData)
  expect(page.text()).not.toContain('top@example.com')
})

it('surfaces only the active range error and can recover on refresh', async () => {
  const get = vi.spyOn(apiClient, 'get')
  let reject!: (error: Error) => void
  get.mockReturnValueOnce(new Promise((_, fail) => { reject = fail }))
    .mockRejectedValueOnce(new Error('unavailable')).mockResolvedValueOnce({ data: stats })
  const page = open()
  await page.findAll('button')[0].trigger('click')
  await flushPromises()
  reject(new Error('obsolete'))
  await flushPromises()
  expect(useAppStore().toasts.map(t => t.message)).toEqual(['unavailable'])
  await page.get('[title]').trigger('click')
  await flushPromises()
  expect(page.text()).toContain('top@example.com')
})

import { afterEach, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { useAppStore } from '@/stores/app'
import { apiClient } from '@/api/client'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Pagination from '@/components/common/Pagination.vue'
import Select from '@/components/common/Select.vue'
import zh from '@/i18n/locales/zh'
import { viewGlobals } from '@/__tests__/view'
import AdminOrdersView from '../AdminOrdersView.vue'

enableAutoUnmount(afterEach)
afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
})

const orders = '/admin/payment/orders'
const order = (id: number, status = 'COMPLETED') => ({
  id, status, refund_amount: 0, refund_request_reason: '', out_trade_no: 'ref-' + id, amount: 10, pay_amount: 12, currency: 'CNY',
  payment_type: 'alipay', created_at: '2026-01-01', expires_at: '2026-01-02'
})
const result = (...items: ReturnType<typeof order>[]) => ({ data: { items, total: 80 } })
async function open(...items: ReturnType<typeof order>[]) {
  const get = vi.spyOn(apiClient, 'get').mockResolvedValue(result(...items))
  const post = vi.spyOn(apiClient, 'post').mockResolvedValue({ data: { success: true } })
  const global = viewGlobals()
  const page = mount(AdminOrdersView, { global: { ...global, stubs: {
    ...global.stubs, Pagination: true, Select: true,
    OrderTable: {
      props: ['orders', 'loading', 'showUser'],
      template: '<article v-for="row in orders" :key="row.id">{{row.out_trade_no}}<slot name="actions" :row="row" /></article>'
    }
  } } })
  await flushPromises()
  const click = async (index: number, label: string) => {
    await page.findAll('article')[index].findAll('button').find(b => b.text() === label)!.trigger('click')
    await flushPromises()
  }
  return { page, click, get, post }
}

it('never lets a previous detail response replace the order being refunded', async () => {
  const { page, click, get, post } = await open(order(11), order(22))
  let finish!: (data: unknown) => void
  get.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
  await click(0, zh.common.view)
  expect(page.get('[role=dialog]').text()).toContain('ref-11')
  page.getComponent(BaseDialog).vm.$emit('close')
  await click(1, zh.payment.admin.refund)
  await page.get('textarea').setValue('refund 22')
  finish({ data: { order: order(11), auditLogs: [] } })
  await flushPromises()
  await page.get('form').trigger('submit')
  expect(post).toHaveBeenCalledExactlyOnceWith(orders + '/22/refund', {
    amount: 10, reason: 'refund 22', deduct_balance: true, force: false
  })
})

it('keeps the latest detail and audit history when responses arrive out of order', async () => {
  const { page, click, get } = await open(order(11), order(22))
  let finish!: (data: unknown) => void
  get.mockReturnValueOnce(new Promise(resolve => { finish = resolve })).mockResolvedValueOnce({
    data: { order: order(22), audit_logs: [{ id: 1, action: 'ORDER_PAID', created_at: '2026-01-01' }] }
  })
  await click(0, zh.common.view)
  page.getComponent(BaseDialog).vm.$emit('close')
  await click(1, zh.common.view)
  finish({ data: { order: order(11) } })
  await flushPromises()
  expect(page.get('[role=dialog]').text()).toContain('ref-22')
  expect(page.get('[role=dialog]').text()).toContain('ORDER_PAID')
})

it('requires fresh consent for a forced partial refund and refuses over-refunds or duplicate submissions', async () => {
  const partial = { ...order(6, 'PARTIALLY_REFUNDED'), refund_amount: 4 }
  const { page, click, post } = await open(partial)
  post.mockResolvedValueOnce({ data: { success: false, require_force: true, warning: 'balance changed' } })
  await click(0, zh.payment.admin.refund)
  const amount = page.get<HTMLInputElement>('input[type=number]')
  expect(amount.element.value).toBe('6')
  await amount.setValue('7')
  await page.get('textarea').setValue('partial')
  const form = page.get('form')
  await form.trigger('submit')
  expect(post).not.toHaveBeenCalled()
  await amount.setValue('5')
  await form.trigger('submit')
  await flushPromises()
  expect(page.text()).toContain('balance changed')
  expect(page.get('[type=submit]').attributes('disabled')).toBeDefined()
  await form.trigger('submit')
  expect(post).toHaveBeenCalledTimes(1)
  await page.get('#force-refund').setValue(true)
  await Promise.all([form.trigger('submit'), form.trigger('submit')])
  await flushPromises()
  expect(post).toHaveBeenCalledTimes(2)
  expect(post).toHaveBeenLastCalledWith(orders + '/6/refund', { amount: 5, reason: 'partial', deduct_balance: true, force: true })
  expect(page.find('[role=dialog]').exists()).toBe(false)
})

it('limits actions to the actual order status and only queries pending refunds', async () => {
  const { page, click, post } = await open(order(1, 'PENDING'), order(2, 'FAILED'), order(3, 'REFUND_PENDING'), order(4, 'REFUNDED'))
  await click(0, zh.payment.orders.cancel)
  await click(1, zh.payment.admin.retry)
  await click(2, zh.payment.admin.queryRefundStatus)
  expect(post.mock.calls.map(([path]) => path)).toEqual([orders + '/1/cancel', orders + '/2/retry', orders + '/3/refund/query'])
  expect(page.findAll('article')[3].findAll('button').map(b => b.text())).toEqual([zh.common.view])
})

it('returns to page one on filter or keyword changes and ignores old responses', async () => {
  vi.useFakeTimers()
  const { page, get } = await open(order(1))
  const pagination = page.getComponent(Pagination)
  let finish!: (value: unknown) => void
  get.mockReturnValueOnce(new Promise(resolve => { finish = resolve })).mockResolvedValueOnce(result(order(5, 'FAILED')))
  pagination.vm.$emit('update:page', 4)
  const select = page.getComponent(Select)
  select.vm.$emit('update:modelValue', 'FAILED')
  select.vm.$emit('change', 'FAILED')
  await flushPromises()
  expect(get).toHaveBeenLastCalledWith(orders, { params: expect.objectContaining({ page: 1, status: 'FAILED' }) })
  finish(result(order(8)))
  await flushPromises()
  expect(page.get('article').text()).toContain('ref-5')
  pagination.vm.$emit('update:page', 2)
  await page.get('input[type=text]').setValue('invoice')
  await vi.advanceTimersByTimeAsync(300)
  expect(get).toHaveBeenLastCalledWith(orders, { params: expect.objectContaining({ page: 1, keyword: 'invoice', status: 'FAILED' }) })
})

it.each([
  ['PENDING', zh.payment.orders.cancel, 'cancel'],
  ['FAILED', zh.payment.admin.retry, 'retry'],
  ['REFUND_PENDING', zh.payment.admin.queryRefundStatus, 'refund/query']
])('submits the %s action once while allowing a different order to proceed', async (status, label, path) => {
  const { page, post } = await open(order(8, status), order(9, status))
  const action = (index: number) => page.findAll('article')[index].findAll('button').find(b => b.text() === label)!
  let finish!: (value: unknown) => void
  post.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
  await Promise.all([action(0).trigger('click'), action(0).trigger('click')])
  expect(action(0).attributes('disabled')).toBeDefined()
  await action(1).trigger('click')
  expect(post.mock.calls.map(([url]) => url)).toEqual([orders + '/8/' + path, orders + '/9/' + path])
  finish({ data: { success: true } })
  await flushPromises()
  expect(action(0).attributes('disabled')).toBeUndefined()
})

it('uses the requested amount for approval and keeps gateway failures visible even if their detail contains pending', async () => {
  const rejected = 'gateway failed: pending confirmation timed out, rolled back'
  const { page, click, post } = await open({ ...order(7, 'REFUND_REQUESTED'), refund_amount: 3, refund_request_reason: 'duplicate' })
  post.mockResolvedValueOnce({ data: { success: false, warning: rejected } })
  await click(0, zh.payment.admin.approveRefund)
  await page.get('form').trigger('submit')
  await flushPromises()
  expect(post).toHaveBeenCalledWith(orders + '/7/refund', { amount: 3, reason: 'duplicate', force: false, deduct_balance: true })
  expect(useAppStore().toasts.slice(-1)[0]).toMatchObject({ type: 'error', message: rejected })
  expect(page.find('[role=dialog]').exists()).toBe(true)
})

it('recognizes an acknowledged retry awaiting gateway confirmation without reporting a completed refund', async () => {
  const { page, click, post } = await open(order(7, 'REFUND_FAILED'))
  post.mockResolvedValueOnce({ data: { success: false, warning: 'gateway refund is pending confirmation' } })
  await click(0, zh.payment.admin.retryRefund)
  await page.get('textarea').setValue('retry')
  await page.get('form').trigger('submit')
  await flushPromises()
  expect(useAppStore().toasts.slice(-1)[0]?.message).toBe(zh.payment.admin.refundPending)
  expect(page.find('[role=dialog]').exists()).toBe(false)
})

it('clears stale actionable rows on a failed filter and reports only the latest failure', async () => {
  const { page, get } = await open(order(8))
  const [, payment, type] = page.findAllComponents(Select)
  get.mockRejectedValueOnce(new Error('obsolete')).mockRejectedValueOnce(new Error('current'))
  payment.vm.$emit('update:modelValue', 'stripe')
  payment.vm.$emit('change')
  type.vm.$emit('update:modelValue', 'subscription')
  type.vm.$emit('change')
  await flushPromises()
  expect(get).toHaveBeenLastCalledWith(orders, { params: expect.objectContaining({ page: 1, payment_type: 'stripe', order_type: 'subscription' }) })
  expect(useAppStore().toasts.map(toast => toast.message)).toEqual(['current'])
  expect(page.find('article').exists()).toBe(false)
  await page.get('[title]').trigger('click')
  await flushPromises()
  expect(page.get('article').text()).toContain('ref-8')
})

it.each([
  [{ pending: true, warning: 'in progress' }, 'info', zh.payment.admin.refundPending],
  [{ warning: 'gateway refund is still pending confirmation' }, 'info', zh.payment.admin.refundPending],
  [{ pending: false, warning: 'gateway refund is pending confirmation' }, 'error', 'gateway refund is pending confirmation'],
  [{ pending: false }, 'error', zh.common.error]
] as const)('uses the explicit refund query state before legacy warning text (%j)', async (data, type, message) => {
  const { click, post } = await open(order(19, 'REFUND_PENDING'))
  post.mockResolvedValueOnce({ data: { success: false, ...data } })
  await click(0, zh.payment.admin.queryRefundStatus)
  expect(useAppStore().toasts.slice(-1)[0]).toMatchObject({ type, message })
})

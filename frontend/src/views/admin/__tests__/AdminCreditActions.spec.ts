import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { viewGlobals } from '@/__tests__/view'
import { apiClient } from '@/api/client'
import { useAppStore } from '@/stores/app'
import type { AdminUser } from '@/types'
import zh from '@/i18n/locales/zh'
import UserBalanceModal from '@/components/admin/user/UserBalanceModal.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import SubscriptionsView from '../SubscriptionsView.vue'
import RedeemView from '../RedeemView.vue'

const admin = zh.admin
const user = { id: 17, email: 'customer@example.com', balance: 12.12345678 } as AdminUser
const active = { id: 32, user, status: 'active', expires_at: new Date(Date.now() + 15 * 86400000).toISOString() }
const expired = { ...active, id: 44, status: 'expired', expires_at: '2019-01-01T00:00:00Z' }
const write = vi.fn()
const adapter = apiClient.defaults.adapter
enableAutoUnmount(afterEach)

beforeEach(() => {
  vi.spyOn(console, 'error').mockImplementation(() => {})
  vi.spyOn(apiClient, 'get').mockImplementation(async path => {
    if (path.includes('groups')) return { data: [] }
    return { data: { items: path === '/admin/subscriptions' ? [active, expired] : [], total: 2, pages: 1 } }
  })
  write.mockReset().mockResolvedValue({})
  apiClient.defaults.adapter = async config => ({
    config, headers: {}, status: 200, statusText: 'OK',
    data: { code: 0, data: await write(config.url, JSON.parse(config.data), config.headers.get('Idempotency-Key')) }
  })
})
afterEach(() => {
  apiClient.defaults.adapter = adapter
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

function global() {
  const base = viewGlobals()
  return { ...base, stubs: {
    ...base.stubs, Select: true, RouterLink: true, ConfirmDialog: true, Pagination: true, teleport: true,
    DataTable: { props: ['data'], template: '<section><div v-for="row in data" :key="row.id"><slot name="cell-actions" :row="row"/></div></section>' }
  } }
}

it('posts one balance adjustment, reuses its key on a lost response and starts fresh on reopening', async () => {
  const page = mount(UserBalanceModal, { props: { show: true, user, operation: 'add' }, global: global() })
  const form = page.get('form')
  await page.get('input').setValue('0.00000001')
  await page.get('textarea').setValue('adjust')
  expect(page.text()).toContain('$12.12345679')
  write.mockRejectedValueOnce(new Error('response lost'))
  await Promise.all([form.trigger('submit'), form.trigger('submit')])
  await flushPromises()
  expect(write).toHaveBeenCalledExactlyOnceWith('/admin/users/17/balance',
    { operation: 'add', balance: 0.00000001, notes: 'adjust' }, expect.any(String))
  expect(page.emitted('success')).toBeUndefined()
  await form.trigger('submit')
  await flushPromises()
  expect(write.mock.calls[1]).toEqual(write.mock.calls[0])
  expect(page.emitted('success')).toHaveLength(1)
  expect(page.emitted('close')).toHaveLength(1)
  await page.setProps({ show: false })
  await page.setProps({ show: true })
  expect(page.get('textarea').element.value).toBe('')
  await page.get('input').setValue('0.00000001')
  await page.get('textarea').setValue('adjust')
  await page.get('form').trigger('submit')
  await flushPromises()
  expect(write.mock.calls[2][2]).not.toBe(write.mock.calls[0][2])
})

it('blocks dismissal while adjusting a balance and issues a different key for an edited retry', async () => {
  vi.stubGlobal('crypto', {})
  const page = mount(UserBalanceModal, { props: { show: true, user, operation: 'add' }, global: global() })
  const dialog = page.getComponent(BaseDialog)
  let fail!: (reason: Error) => void
  write.mockReturnValueOnce(new Promise((_, reject) => { fail = reject }))
  await page.get('input').setValue('5')
  await page.get('form').trigger('submit')
  await flushPromises()
  dialog.vm.$emit('close')
  expect(page.get('button.btn-secondary').attributes('disabled')).toBeDefined()
  expect(page.emitted('close')).toBeUndefined()
  fail(new Error('response lost'))
  await flushPromises()
  await page.get('input').setValue('7')
  write.mockRejectedValueOnce(new Error('rejected'))
  await page.get('form').trigger('submit')
  await flushPromises()
  expect(write).toHaveBeenCalledTimes(2)
  expect(write.mock.calls[1][2]).not.toBe(write.mock.calls[0][2])
  await page.get('button.btn-secondary').trigger('click')
  expect(page.emitted('close')).toHaveLength(1)
  dialog.vm.$emit('close')
  expect(page.emitted('close')).toHaveLength(2)
  expect(page.emitted('success')).toBeUndefined()
})

it('rejects overdrafts, preserves all eight decimals, and resets on a different account', async () => {
  const page = mount(UserBalanceModal, { props: { show: true, user, operation: 'subtract' }, global: global() })
  const form = page.get('form')
  for (const value of ['0', '-1', '12.12345679']) {
    await page.get('input').setValue(value)
    await form.trigger('submit')
  }
  expect(write).not.toHaveBeenCalled()
  expect(useAppStore().toasts.slice(-1)[0]?.message).toBe(admin.users.insufficientBalance)
  await page.get('button').trigger('click')
  expect(page.text()).toContain('$0.00')
  await form.trigger('submit')
  await flushPromises()
  expect(write).toHaveBeenCalledExactlyOnceWith('/admin/users/17/balance',
    { operation: 'subtract', balance: user.balance, notes: '' }, expect.any(String))
  await page.setProps({ user: { ...user, id: 22, balance: 100 } })
  await form.trigger('submit')
  await flushPromises()
  expect(write).toHaveBeenCalledOnce()
})

it('limits adjustment to non-zero whole days, retries once and starts expired plans from today', async () => {
  const page = mount(SubscriptionsView, { global: global() })
  await flushPromises()
  const adjust = () => page.findAll('button').filter(b => b.text() === admin.subscriptions.adjust)
  await adjust()[0].trigger('click')
  const dialog = page.findAllComponents(BaseDialog).find(node => node.find('#extend-subscription-form').exists())!
  dialog.vm.$emit('close')
  await flushPromises()
  expect(page.find('#extend-subscription-form').exists()).toBe(false)
  await adjust()[0].trigger('click')
  const form = page.get('#extend-subscription-form')
  for (const days of [0, 0.5, 36501, -16]) {
    await form.get('input').setValue(days)
    await form.trigger('submit')
    await flushPromises()
    expect(write).not.toHaveBeenCalled()
  }
  await form.get('input').setValue('-3')
  write.mockRejectedValueOnce(new Error('response lost'))
  await Promise.all([form.trigger('submit'), form.trigger('submit')])
  await flushPromises()
  expect(write).toHaveBeenCalledExactlyOnceWith('/admin/subscriptions/32/extend', { days: -3 }, expect.any(String))
  await form.trigger('submit')
  await flushPromises()
  expect(write.mock.calls[1]).toEqual(write.mock.calls[0])
  expect(page.find('#extend-subscription-form').exists()).toBe(false)
  await adjust()[1].trigger('click')
  const renew = page.get('#extend-subscription-form')
  await renew.get('input').setValue('-1')
  await renew.trigger('submit')
  expect(write).toHaveBeenCalledTimes(2)
  await renew.get('input').setValue('7')
  await renew.trigger('submit')
  await flushPromises()
  expect(write).toHaveBeenLastCalledWith('/admin/subscriptions/44/extend', { days: 7 }, expect.any(String))
  expect(write.mock.calls[2][2]).not.toBe(write.mock.calls[1][2])
})

it('allows dismissal of a draft but keeps a pending generation visible until the server replies', async () => {
  const page = mount(RedeemView, { global: global() })
  await flushPromises()
  const generate = () => page.findAll('button').find(b => b.text() === admin.redeem.generateCodes)!.trigger('click')
  const backdrop = () => page.get('div[class*="bg-black/50"]')
  await generate()
  await backdrop().trigger('click')
  expect(page.find('form').exists()).toBe(false)
  await generate()
  await page.get('form button.btn-secondary').trigger('click')
  expect(page.find('form').exists()).toBe(false)
  expect(write).not.toHaveBeenCalled()
  await generate()
  let finish!: (rows: unknown[]) => void
  write.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
  await page.get('form').trigger('submit')
  await flushPromises()
  await backdrop().trigger('click')
  await page.get('form button.btn-secondary').trigger('click')
  expect(page.get('form button[type=submit]').attributes('disabled')).toBeDefined()
  finish([{ id: 9, code: 'fixture-code' }])
  await flushPromises()
  expect(write).toHaveBeenCalledOnce()
  expect(page.get('textarea').element.value).toBe('fixture-code')
})

it('does not generate a second set of codes or offer masked replay values for copying', async () => {
  const page = mount(RedeemView, { global: global() })
  await flushPromises()
  const generate = () => page.findAll('button').find(b => b.text() === admin.redeem.generateCodes)!.trigger('click')
  await generate()
  const form = page.get('form')
  write.mockRejectedValueOnce(new Error('response lost'))
    .mockResolvedValueOnce([{ id: 1, code: '***' }])
    .mockResolvedValueOnce([{ id: 2, code: 'fixture-code' }])
  await Promise.all([form.trigger('submit'), form.trigger('submit')])
  await flushPromises()
  expect(write).toHaveBeenCalledExactlyOnceWith('/admin/redeem-codes/generate',
    { count: 1, type: 'balance', value: 10 }, expect.any(String))
  await form.trigger('submit')
  await flushPromises()
  expect(write.mock.calls[1]).toEqual(write.mock.calls[0])
  expect(page.find('textarea').exists()).toBe(false)
  expect(useAppStore().toasts.slice(-1)[0]).toMatchObject({ type: 'info', message: admin.redeem.alreadyGenerated })
  await generate()
  await page.get('form').trigger('submit')
  await flushPromises()
  expect(write.mock.calls[2][2]).not.toBe(write.mock.calls[1][2])
  expect(page.get('textarea').element.value).toBe('fixture-code')
})

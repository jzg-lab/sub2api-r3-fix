import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { beforeEach, expect, it, vi } from 'vitest'
import enterprise from '@/i18n/locales/zh/enterprise'
import common from '@/i18n/locales/zh/common'
import EnterpriseStatement from '../EnterpriseStatement.vue'

const api = vi.hoisted(() => ({ usage: vi.fn(), summary: vi.fn(), credits: vi.fn() }))
vi.mock('@/api/enterprise', () => ({ enterpriseAPI: api }))

const setup = () => mount(EnterpriseStatement, {
  global: { plugins: [createI18n({ legacy: false, locale: 'zh', messages: { zh: { enterprise, common } } })] }
})
const entries = Array.from({ length: 51 }, (_, i) => ({
  id: String(i + 1), actual_cost: '0.00000001', model: 'demo', external_order_id: 'my-order-' + (i + 1),
  settled_at: '2026-01-01T10:00:00Z'
}))
beforeEach(() => {
  vi.resetAllMocks()
  api.summary.mockResolvedValue({ requests: 51, actual_cost: '0.00000051' })
  api.credits.mockResolvedValue({ items: [{ id: '2', created_at: entries[0].settled_at, kind: 'card', amount: '80.00', bonus: '20.00' }] })
})

it('uses the last displayed receipt to continue and leaves an exact last page without a next link', async () => {
  api.usage.mockResolvedValueOnce({ items: entries }).mockResolvedValueOnce({ items: entries.slice(50) })
  const wrapper = setup()
  await flushPromises()
  expect(wrapper.findAll('details')).toHaveLength(50)
  expect(wrapper.text()).toContain('0.00000051')
  expect(wrapper.text()).not.toContain('my-order-51')
  await wrapper.findAll('button').find(b => b.text() === enterprise.more)!.trigger('click')
  await flushPromises()
  expect(api.usage).toHaveBeenLastCalledWith(expect.any(Object), '50')
  expect(api.summary).toHaveBeenCalledTimes(1)
  expect(wrapper.text()).toContain('my-order-51')
  api.usage.mockResolvedValueOnce({ items: entries.slice(0, 50) })
  await wrapper.get('input').setValue('2024-02-29')
  await flushPromises()
  expect(api.usage).toHaveBeenLastCalledWith({
    start: new Date('2024-02-29T00:00:00').toISOString(), end: new Date('2024-03-01T00:00:00').toISOString()
  }, '0')
  expect(wrapper.text()).not.toContain(enterprise.more)
  wrapper.unmount()
})

it('ignores late usage after switching to credits and keeps the selected day on refresh', async () => {
  let resolveUsage!: (data: unknown) => void
  api.usage.mockReturnValue(new Promise(resolve => { resolveUsage = resolve }))
  const wrapper = setup()
  await wrapper.findAll('button')[1].trigger('click')
  await wrapper.get('input').setValue('2024-04-05')
  resolveUsage({ items: entries })
  await flushPromises()
  expect(wrapper.text()).toContain('20.00')
  expect(wrapper.text()).not.toContain('demo')
  await wrapper.vm.reload()
  expect(api.credits).toHaveBeenLastCalledWith(expect.objectContaining({ start: new Date('2024-04-05T00:00:00').toISOString() }), '0')
  wrapper.unmount()
})

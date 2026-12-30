import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, expect, it, vi } from 'vitest'
import { useAppStore } from '@/stores/app'
import { apiClient } from '@/api/client'
import Select from '@/components/common/Select.vue'
import { viewGlobals } from '@/__tests__/view'
import UserOrdersView from '../UserOrdersView.vue'

vi.mock('vue-router', () => ({ useRouter: () => ({ push: vi.fn() }) }))
enableAutoUnmount(afterEach)
afterEach(() => { vi.restoreAllMocks() })

const items = ['PENDING', 'COMPLETED', 'COMPLETED', 'REFUNDED', 'COMPLETED'].map((status, i) => ({
  id: i + 1, amount: 15, provider_instance_id: [null, '3', '7', '3', null][i], status
}))
const orders = { data: { items, total: items.length } }
async function open() {
  const get = vi.spyOn(apiClient, 'get').mockImplementation(async url => {
    if (url === '/payment/orders/my') return orders
    if (url === '/payment/orders/refund-eligible-providers') return { data: { provider_instance_ids: ['3'] } }
    throw new Error(url)
  })
  const post = vi.spyOn(apiClient, 'post').mockResolvedValue({ data: {} })
  const global = viewGlobals()
  const page = mount(UserOrdersView, { global: { ...global, stubs: {
    ...global.stubs, Select: true, Pagination: true, OrderTable: {
      props: ['orders', 'loading'],
      template: '<article v-for="row of orders" :key="row.id">{{row.id}}<slot name="actions" :row="row"/></article>'
    }
  } } })
  await flushPromises()
  return { get, post, page }
}

it('offers refunds only for completed orders with an eligible provider and trims the reason', async () => {
  const { post, page } = await open()
  const rows = page.findAll('article')
  expect(rows.map(row => row.find('button').exists())).toEqual([true, true, false, false, false])
  await rows[1].get('button').trigger('click')
  const confirm = page.findAll('[role=dialog] button')[1]
  await page.get('textarea').setValue('  ')
  expect(confirm.attributes('disabled')).toBeDefined()
  await page.get('textarea').setValue('  duplicate  ')
  await Promise.all([confirm.trigger('click'), confirm.trigger('click')])
  await flushPromises()
  expect(post).toHaveBeenCalledExactlyOnceWith('/payment/orders/2/refund-request', { reason: 'duplicate' })
  expect(page.find('[role=dialog]').exists()).toBe(false)
})

it('cancels the selected pending order only after confirmation', async () => {
  const { post, page } = await open()
  await page.get('article button').trigger('click')
  await page.get('[role=dialog] button').trigger('click')
  expect(post).not.toHaveBeenCalled()
  await page.get('article button').trigger('click')
  const confirm = page.findAll('[role=dialog] button')[1]
  await Promise.all([confirm.trigger('click'), confirm.trigger('click')])
  await flushPromises()
  expect(post).toHaveBeenCalledExactlyOnceWith('/payment/orders/1/cancel')
})

it('does not restore an old list when a previous filter finishes late', async () => {
  const { get, page } = await open()
  let finish!: (value: unknown) => void
  get.mockReturnValueOnce(new Promise(resolve => { finish = resolve })).mockResolvedValueOnce({ data: { items: [items[3]], total: 1 } })
  await page.get('[title]').trigger('click')
  const select = page.getComponent(Select)
  select.vm.$emit('update:modelValue', 'REFUNDED')
  select.vm.$emit('change', 'REFUNDED')
  await flushPromises()
  finish(orders)
  await flushPromises()
  expect(page.findAll('article').map(b => b.text())).toEqual(['4'])
})

it('does not offer actions from the old filter when a new request fails', async () => {
  const { get, page } = await open()
  const filter = page.getComponent(Select)
  let reject!: (error: Error) => void
  get.mockReturnValueOnce(new Promise((_, fail) => { reject = fail })).mockRejectedValueOnce(new Error('current'))
  await page.get('[title]').trigger('click')
  filter.vm.$emit('update:modelValue', 'REFUNDED')
  filter.vm.$emit('change')
  await flushPromises()
  reject(new Error('obsolete'))
  await flushPromises()
  expect(useAppStore().toasts).toHaveLength(1)
  expect(useAppStore().toasts.at(-1)).toMatchObject({ type: 'error', message: 'current' })
  expect(page.find('article').exists()).toBe(false)
})

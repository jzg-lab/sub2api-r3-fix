import { afterEach, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { apiClient } from '@/api/client'
import type { Rules } from '@/api/membership'
import { viewGlobals } from '@/__tests__/view'
import zh from '@/i18n/locales/zh'
import MembershipView from '../MembershipView.vue'

const { refresh } = vi.hoisted(() => ({ refresh: vi.fn() }))
vi.mock('@/stores/membership', () => ({ useMembershipStore: () => ({ refresh }) }))
vi.mock('@/stores', () => ({
  useAppStore: () => ({ fetchPublicSettings: vi.fn(), cachedPublicSettings: { payment_enabled: false } }),
  useAuthStore: () => ({ isSimpleMode: false })
}))

enableAutoUnmount(afterEach)
afterEach(() => { vi.restoreAllMocks(); vi.clearAllMocks() })

const level = { id: 'base', name: 'Free', threshold: 0, rate: 0, reward: 0, note: '', color: '#5271bd', icon: 'star' }
const gold = { ...level, id: 'gold', name: 'Gold', threshold: 100, rate: 3, reward: 2 }
const endpoint = '/admin/membership'
const rules = {
  config: { levels: [level, gold], description: 'Terms', menu: [
    { path: '/orders', group: 'billing', hidden: true },
    { path: '/batch-image', group: 'tools', hidden: false }
  ] },
  revision: 17, counts: { base: 23 }, total: 23,
  items: [{ id: 27, email: 'test@example.com', level: 'base', manual_level: null, total: 50 }]
}
async function open() {
  const get = vi.spyOn(apiClient, 'get').mockResolvedValue({ data: rules })
  const put = vi.spyOn(apiClient, 'put').mockResolvedValue({ data: { affected: 4 } })
  const global = viewGlobals()
  const page = mount(MembershipView, { global: { ...global, stubs: { ...global.stubs, MemberCrest: true } } })
  await flushPromises()
  const click = async (label: string) => {
    await page.findAll('button').find(button => button.text().includes(label))!.trigger('click')
    await flushPromises()
  }
  return { get, put, page, click }
}

it('previews changes with the original revision and keeps the draft after a conflict', async () => {
  const { page, put, get, click } = await open()
  expect(page.findAll<HTMLInputElement>('input[type=number]')[0].attributes('disabled')).toBeDefined()
  await page.findAll<HTMLInputElement>('input[type=number]')[4].setValue(2.25)
  await page.get('form').trigger('submit')
  await flushPromises()
  expect(put).toHaveBeenCalledTimes(1)
  const preview = put.mock.calls[0][1]
  expect(put.mock.calls[0][0]).toBe(endpoint + '?preview=1')
  expect(preview).toMatchObject({ revision: 17, config: { levels: [level, { ...gold, reward: 2.25 }] } })
  expect(page.get('[role=dialog]').text()).toContain('4')
  put.mockRejectedValueOnce({ status: 409 })
  await click(zh.membership.confirm)
  expect(put).toHaveBeenLastCalledWith(endpoint, preview)
  expect(page.get('[role=alert]').text()).toContain(zh.membership.invalid)
  expect(page.find('[role=dialog]').exists()).toBe(false)
  expect(refresh).not.toHaveBeenCalled()
  expect(page.findAll<HTMLInputElement>('input[type=number]')[4].element.value).toBe('2.25')
  get.mockResolvedValueOnce({ data: { ...rules, revision: 19 } })
  await click(zh.common.refresh)
  expect(page.findAll<HTMLInputElement>('input[type=number]')[4].element.value).toBe('2')
  await page.get('form').trigger('submit')
  await flushPromises()
  expect(put).toHaveBeenLastCalledWith(endpoint + '?preview=1', expect.objectContaining({ revision: 19 }))
  await click(zh.membership.confirm)
  expect(refresh).toHaveBeenCalledTimes(1)
})

it('preserves temporarily hidden settings, drops batch images and saves the visible order', async () => {
  const { page, put, click } = await open()
  await click(zh.membership.menu)
  await page.get('input[type=checkbox]').setValue(false)
  await page.get('button[aria-label="' + zh.membership.down + '"]').trigger('click')
  await page.get('form').trigger('submit')
  await flushPromises()
  const menu = (put.mock.calls[0][1] as Rules).config.menu
  expect(menu.slice(0, 2)).toEqual([
    { group: 'work', path: '/keys', hidden: false },
    { group: 'work', path: '/dashboard', hidden: true }
  ])
  expect(menu).toContainEqual(rules.config.menu[0])
  expect(menu).not.toContainEqual(expect.objectContaining({ path: '/batch-image' }))
})

it('restores the original assignment after a failed update and supports manual and automatic levels', async () => {
  const { page, get, put, click } = await open()
  await click(zh.membership.members)
  await click(zh.membership.more)
  expect(get).toHaveBeenLastCalledWith(endpoint, { params: { page: 2, q: '' } })
  await page.get('input').setValue('test@example.com')
  await page.get('form').trigger('submit')
  await flushPromises()
  expect(get).toHaveBeenLastCalledWith(endpoint, { params: { page: 1, q: 'test@example.com' } })
  const select = page.get('select')
  put.mockRejectedValueOnce({ status: 409 })
  await select.setValue('gold')
  await flushPromises()
  expect(select.element.value).toBe('')
  expect(refresh).not.toHaveBeenCalled()
  get.mockResolvedValueOnce({ data: { ...rules, items: [{ ...rules.items[0], manual_level: 'gold' }] } })
  await select.setValue('gold')
  await flushPromises()
  expect(put).toHaveBeenLastCalledWith(endpoint + '/27', { level: 'gold', revision: 17 })
  await select.setValue('')
  await flushPromises()
  expect(put).toHaveBeenLastCalledWith(endpoint + '/27', { level: '', revision: 17 })
  expect(refresh).toHaveBeenCalledTimes(2)
})

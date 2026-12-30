import { reactive } from 'vue'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { viewGlobals } from '@/__tests__/view'
import { apiClient } from '@/api/client'
import zh from '@/i18n/locales/zh'
import EnterpriseView from '../EnterpriseView.vue'

const params = reactive({ section: 'api' })
const auth = reactive({ user: { id: 7 } })
const company = {
  user_id: 7, name: 'Fixture Ltd', api_enabled: true, has_token: false,
  balance: '20.00000001', bonus_rate: 15, created_at: '2026-01-01',
  groups: [{ id: 2, name: 'Group A', rate_multiplier: 1.5 }]
}
vi.mock('vue-router', () => ({ useRoute: () => ({ params }) }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => auth }))
enableAutoUnmount(afterEach)
beforeEach(() => {
  params.section = 'api'
  auth.user.id = 7
})
afterEach(() => { vi.restoreAllMocks() })

async function openPage(data = company) {
  const get = vi.spyOn(apiClient, 'get').mockResolvedValue({ data: { ...data } })
  const global = viewGlobals()
  const page = mount(EnterpriseView, { global: { ...global, stubs: { ...global.stubs, EnterpriseStatement: true } } })
  await flushPromises()
  expect(get).toHaveBeenCalledWith('/enterprise/account')
  const click = async (text: string, scope = '') => {
    await page.findAll(scope + 'button').find(b => b.text() === text)!.trigger('click')
    await flushPromises()
  }
  return { page, get, click }
}

it('shows only the current enterprise, preserving rate and small balances across refresh errors', async () => {
  params.section = 'overview'
  const { page, get } = await openPage()
  for (const text of ['Fixture Ltd', '20.00000001', '15%', 'Group A', '1.5×']) expect(page.text()).toContain(text)
  get.mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce({ data: { ...company, groups: [] } })
  await page.get('header button').trigger('click')
  await flushPromises()
  expect(page.get('[role=alert]').text()).toContain(zh.enterprise.retry)
  await page.get('header button').trigger('click')
  await flushPromises()
  expect(page.text()).toContain(zh.enterprise.noGroup)
  expect(page.text()).not.toContain('Group A')
  auth.user.id = 42
  await flushPromises()
  expect(page.text()).not.toContain('Fixture Ltd')
})

it('shows the issued value once and requires confirmation before rotation or revocation', async () => {
  const issue = vi.spyOn(apiClient, 'post').mockResolvedValueOnce({ data: { token: 'fixture-A' } }).mockResolvedValueOnce({ data: { token: 'fixture-B' } })
  const revoke = vi.spyOn(apiClient, 'delete').mockResolvedValue({ data: {} })
  const { page, click } = await openPage()
  const dialog = '[role=dialog] '
  await click(zh.enterprise.issue)
  expect(issue).toHaveBeenCalledWith('/enterprise/token')
  expect(page.get('[role=dialog] code').text()).toBe('fixture-A')
  await click(zh.common.close, dialog)
  expect(page.text()).not.toContain('fixture-A')
  await click(zh.enterprise.rotate)
  await click(zh.common.cancel, dialog)
  expect(issue).toHaveBeenCalledTimes(1)
  await click(zh.enterprise.rotate)
  await click(zh.enterprise.rotate, dialog)
  expect(page.get('[role=dialog] code').text()).toBe('fixture-B')
  await click(zh.common.close, dialog)
  await click(zh.enterprise.revoke)
  expect(revoke).not.toHaveBeenCalled()
  await click(zh.enterprise.revoke, dialog)
  expect(revoke).toHaveBeenCalledWith('/enterprise/token')
  expect(page.text()).toContain(zh.enterprise.issue)
  expect(page.text()).not.toContain('fixture-B')
})

it('discards an in-flight issue when switching to billing and hides actions without permission', async () => {
  let finish!: (data: unknown) => void
  const issue = vi.spyOn(apiClient, 'post').mockReturnValue(new Promise(resolve => { finish = resolve }))
  const { page, click, get } = await openPage()
  await click(zh.enterprise.issue)
  expect(issue).toHaveBeenCalledOnce()
  expect(page.get('section button').attributes('disabled')).toBeDefined()
  params.section = 'billing'
  await flushPromises()
  finish({ data: { token: 'obsolete-value' } })
  await flushPromises()
  expect(page.text()).not.toContain('obsolete-value')
  expect(get).toHaveBeenCalledTimes(1)
  get.mockResolvedValue({ data: { ...company, api_enabled: false } })
  params.section = 'api'
  await flushPromises()
  expect(page.text()).toContain(zh.enterprise.disabled)
  expect(page.find('section button').exists()).toBe(false)
})

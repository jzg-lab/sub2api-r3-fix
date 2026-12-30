import { afterEach, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { apiClient } from '@/api/client'
import { viewGlobals } from '@/__tests__/view'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Select from '@/components/common/Select.vue'
import zh from '@/i18n/locales/zh'
import AuditLogView from '../AuditLogView.vue'

const toast = vi.hoisted(() => ({ showError: vi.fn(), showSuccess: vi.fn() }))
vi.mock('@/stores', () => ({ useAppStore: () => toast }))
enableAutoUnmount(afterEach)
afterEach(() => { vi.clearAllMocks(); vi.restoreAllMocks() })

const path = '/admin/audit-logs'
const entry = (id: number) => ({
  id, created_at: '2026-01-01', action: 'event-' + id, path: '/group/' + id, method: 'PUT',
  status_code: 200, actor_email: 'admin@example.com', auth_method: 'admin_api_key', request_body: '{"status":"ok"}'
})
const rows = (...ids: number[]) => ({ data: { items: ids.map(entry), total: ids.length } })
async function open(enabled = true) {
  const get = vi.spyOn(apiClient, 'get').mockImplementation(async url =>
    url === '/user/totp/status' ? { data: { enabled } } : rows(1, 2))
  const post = vi.spyOn(apiClient, 'post').mockResolvedValue({ data: { deleted: 2 } })
  const global = viewGlobals()
  const page = mount(AuditLogView, { global: { ...global, stubs: {
    ...global.stubs, Pagination: true, Select: true, ConfirmDialog: true,
    DataTable: {
      props: ['data', 'loading', 'columns', 'rowKey'],
      template: '<article v-for="row in data" :key="row.id">{{row.action}}<slot name="cell-actions" :row="row" /></article>'
    }
  } } })
  await flushPromises()
  return { page, get, post }
}

it('keeps the latest search result and restricts the query to failed operations', async () => {
  const { page, get } = await open()
  let finish!: (result: unknown) => void
  get.mockReturnValueOnce(new Promise(resolve => { finish = resolve })).mockResolvedValueOnce(rows(7))
  await page.get('input').setValue('  archive  ')
  await page.get('input').trigger('keyup.enter')
  const result = page.findAllComponents(Select)[2]
  result.vm.$emit('update:modelValue', 'false')
  result.vm.$emit('change')
  await flushPromises()
  expect(get).toHaveBeenLastCalledWith(path, { params: expect.objectContaining({ page: 1, q: 'archive', success: 'false' }) })
  finish(rows(99))
  await flushPromises()
  expect(page.get('article').text()).toContain('event-7')
  await page.get('button.btn-secondary').trigger('click')
  expect(get).toHaveBeenLastCalledWith(path, { params: expect.objectContaining({ page: 1, q: undefined, success: undefined }) })
})

it('keeps the selected record open if the previous detail lookup fails late', async () => {
  const { page, get } = await open()
  let fail!: (reason: Error) => void
  get.mockReturnValueOnce(new Promise((_, reject) => { fail = reject })).mockResolvedValueOnce({ data: entry(2) })
  const buttons = page.findAll('article button')
  await buttons[0].trigger('click')
  page.findAllComponents(BaseDialog)[0].vm.$emit('close')
  await buttons[1].trigger('click')
  await flushPromises()
  expect(get).toHaveBeenLastCalledWith(path + '/2')
  fail(new Error('old record failed'))
  await flushPromises()
  expect(page.get('[role=dialog]').text()).toContain('event-2')
  expect(page.get('pre').text()).toContain('"status": "ok"')
  expect(toast.showError).not.toHaveBeenCalled()
})

it('does not offer to clear records without two-factor verification', async () => {
  const { page, post } = await open(false)
  await page.get('button.btn-danger').trigger('click')
  await flushPromises()
  expect(toast.showError).toHaveBeenCalledWith(zh.stepUp.notEnabled)
  expect(page.getComponent(ConfirmDialog).props('show')).toBe(false)
  expect(post).not.toHaveBeenCalled()
})

it('requires confirmation and one code per clear, then retries after a rejected code', async () => {
  const { page, post, get } = await open()
  await page.get('button.btn-danger').trigger('click')
  await flushPromises()
  const confirmation = page.getComponent(ConfirmDialog)
  expect(confirmation.props('show')).toBe(true)
  confirmation.vm.$emit('confirm')
  await flushPromises()
  const field = page.get<HTMLInputElement>('[autocomplete=one-time-code]')
  await field.setValue('123')
  await field.trigger('keyup.enter')
  expect(post).not.toHaveBeenCalled()
  post.mockRejectedValueOnce(new Error('denied'))
  await field.setValue('123456')
  await Promise.all([field.trigger('keyup.enter'), field.trigger('keyup.enter')])
  await flushPromises()
  expect(post).toHaveBeenCalledExactlyOnceWith(path + '/clear', { totp_code: '123456' })
  expect(field.element.value).toBe('')
  expect(toast.showError).toHaveBeenCalledWith('denied')
  await field.setValue('456789')
  await field.trigger('keyup.enter')
  await flushPromises()
  expect(page.find('[role=dialog]').exists()).toBe(false)
  expect(get).toHaveBeenLastCalledWith(path, { params: expect.objectContaining({ page: 1 }) })
  expect(toast.showSuccess).toHaveBeenCalledOnce()
})

it('shows a failed search instead of unrelated audit entries, then recovers', async () => {
  const { page, get } = await open()
  let fail!: (e: Error) => void
  get.mockReturnValueOnce(new Promise((_, reject) => { fail = reject })).mockRejectedValueOnce({})
  const input = page.get('input')
  await input.setValue('old')
  await input.trigger('keyup.enter')
  await input.setValue('current')
  await input.trigger('keyup.enter')
  fail(new Error('obsolete'))
  await flushPromises()
  expect(toast.showError).toHaveBeenCalledExactlyOnceWith(zh.admin.audit.loadFailed)
  expect(page.find('article').exists()).toBe(false)
  await input.trigger('keyup.enter')
  await flushPromises()
  expect(page.findAll('article')).toHaveLength(2)
})

it.each(['success', 'failure'])('ignores late detail %s after closing and handles the next failure', async outcome => {
  const { page, get } = await open()
  let finish!: () => void
  get.mockReturnValueOnce(new Promise((resolve, reject) => {
    finish = () => outcome === 'success' ? resolve({ data: entry(1) }) : reject(new Error('stale'))
  })).mockRejectedValueOnce(new Error('lookup failed'))
  await page.get('article button').trigger('click')
  page.findAllComponents(BaseDialog)[0].vm.$emit('close')
  finish()
  await flushPromises()
  expect(toast.showError).not.toHaveBeenCalled()
  expect(page.find('[role=dialog]').exists()).toBe(false)
  await page.get('article button').trigger('click')
  await flushPromises()
  expect(toast.showError).toHaveBeenCalledExactlyOnceWith('lookup failed')
  expect(page.find('[role=dialog]').exists()).toBe(false)
})

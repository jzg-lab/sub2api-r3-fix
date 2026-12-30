import { afterEach, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { viewGlobals } from '@/__tests__/view'
import { apiClient } from '@/api/client'
import zh from '@/i18n/locales/zh'
import Select from '@/components/common/Select.vue'
import Pagination from '@/components/common/Pagination.vue'
import AnnouncementTargetingEditor from '@/components/admin/announcements/AnnouncementTargetingEditor.vue'
import AnnouncementsView from '../AnnouncementsView.vue'
import PromoCodesView from '../PromoCodesView.vue'

const toast = vi.hoisted(() => ({ showError: vi.fn(), showSuccess: vi.fn() }))
vi.mock('@/stores/app', () => ({ useAppStore: () => toast }))
enableAutoUnmount(afterEach)
afterEach(() => { vi.restoreAllMocks(); vi.clearAllMocks() })

const announcements = '/admin/announcements'
const promo = '/admin/promo-codes'
const starts = '2026-11-02T15:30:35Z'
const ends = '2026-11-04T18:00:00Z'
const codes = [1, 2].map(id => ({
  id, code: 'CODE' + id, status: 'active', max_uses: 5, bonus_amount: 2, expires_at: starts, notes: ''
}))
const announcement = {
  id: 8, title: 'Original', content: 'Text', starts_at: starts, ends_at: ends,
  targeting: { any_of: [] }, status: 'active', notify_mode: 'silent'
}

async function open(view: typeof AnnouncementsView | typeof PromoCodesView) {
  const get = vi.spyOn(apiClient, 'get').mockImplementation(async (url, config) => {
    if (url === '/admin/groups/all') return { data: [{ id: 4, subscription_type: 'subscription' }, { id: 8, subscription_type: 'standard' }] }
    return { data: { items: url === promo ? codes : [announcement], page: config?.params.page, page_size: 20, total: 60, pages: 3 } }
  })
  const post = vi.spyOn(apiClient, 'post').mockResolvedValue({ data: {} })
  const put = vi.spyOn(apiClient, 'put').mockResolvedValue({ data: {} })
  const global = viewGlobals()
  const page = mount(view, { global: { ...global, stubs: {
    ...global.stubs, Select: true, Pagination: true, AnnouncementPopup: true, ConfirmDialog: true,
    AnnouncementReadStatusDialog: true, AnnouncementTargetingEditor: true,
    DataTable: {
      inheritAttrs: false, props: ['data'],
      template: '<article v-for="row in data" :key="row.id"><slot name="cell-actions" :row="row" /></article>'
    }
  } } })
  await flushPromises()
  const action = (title: string, index = 0) => page.findAll('article')[index].get('button[title="' + title + '"]').trigger('click')
  return { page, action, get, post, put }
}

it('sends only changed announcement fields and never rounds an unedited schedule to the minute', async () => {
  const { page, action, put } = await open(AnnouncementsView)
  await action(zh.common.edit)
  await page.get('form input[type=text]').setValue('Updated')
  await page.findAll('form input[type=datetime-local]')[1].setValue('')
  await page.get('form').trigger('submit')
  await flushPromises()
  expect(put).toHaveBeenCalledExactlyOnceWith(announcements + '/8', { title: 'Updated', ends_at: 0 })
})

it('creates one draft for the selected subscription group even after two submit events', async () => {
  const { page, post } = await open(AnnouncementsView)
  await page.get('button.btn-primary').trigger('click')
  const editor = page.getComponent(AnnouncementTargetingEditor)
  expect(editor.props('groups')).toEqual([{ id: 4, subscription_type: 'subscription' }])
  const targeting = { any_of: [{ all_of: [{ type: 'subscription', group_ids: [4] }] }] }
  editor.vm.$emit('update:modelValue', targeting)
  await page.get('form input[type=text]').setValue('Notice')
  await page.get('textarea').setValue('Text')
  const form = page.get('form')
  await Promise.all([form.trigger('submit'), form.trigger('submit')])
  await flushPromises()
  expect(post).toHaveBeenCalledExactlyOnceWith(announcements, expect.objectContaining({
    title: 'Notice', content: 'Text', status: 'draft', notify_mode: 'silent', targeting
  }))
})

it('creates only one generated promo code and can remove expiry on an existing code', async () => {
  const { page, post, put, action } = await open(PromoCodesView)
  await page.get('button.btn-primary').trigger('click')
  const form = page.get('#create-promo-form')
  await form.get('input[type=number]').setValue('3.75')
  await Promise.all([form.trigger('submit'), form.trigger('submit')])
  await flushPromises()
  expect(post).toHaveBeenCalledExactlyOnceWith(promo, expect.objectContaining({ code: undefined, bonus_amount: 3.75, max_uses: 0 }))
  await action(zh.common.edit, 1)
  const edit = page.get('#edit-promo-form')
  await edit.get('input[type=datetime-local]').setValue('')
  await Promise.all([edit.trigger('submit'), edit.trigger('submit')])
  await flushPromises()
  expect(put).toHaveBeenCalledExactlyOnceWith(promo + '/2', expect.objectContaining({ code: 'CODE2', expires_at: 0 }))
})

it('does not change the original expiry when updating a promo note', async () => {
  const { page, put, action } = await open(PromoCodesView)
  await action(zh.common.edit)
  await page.get('textarea').setValue('campaign')
  await page.get('form').trigger('submit')
  await flushPromises()
  expect(put.mock.calls[0][1]).toMatchObject({ notes: 'campaign' })
  expect(put.mock.calls[0][1].expires_at).toBeUndefined()
})

it('returns to page one when promo status changes', async () => {
  const { page, get } = await open(PromoCodesView)
  page.getComponent(Pagination).vm.$emit('update:page', 3)
  await flushPromises()
  const filter = page.getComponent(Select)
  filter.vm.$emit('update:modelValue', 'disabled')
  filter.vm.$emit('change')
  await flushPromises()
  expect(get).toHaveBeenLastCalledWith(promo, expect.objectContaining({
    params: expect.objectContaining({ status: 'disabled', page: 1 })
  }))
})

it('never mixes redemption history from two promo codes', async () => {
  const { page, get, action } = await open(PromoCodesView)
  const history = (email: string) => ({ data: { items: [{ id: 5, user: { email }, used_at: starts, bonus_amount: 3.75 }], total: 1 } })
  let finish!: (value: unknown) => void
  get.mockReturnValueOnce(new Promise(resolve => { finish = resolve })).mockResolvedValueOnce(history('latest@example.com'))
  await action(zh.admin.promo.viewUsages)
  await page.get('[role=dialog] button').trigger('click')
  await action(zh.admin.promo.viewUsages, 1)
  await flushPromises()
  expect(get).toHaveBeenLastCalledWith(promo + '/2/usages', { params: { page: 1, page_size: 20 } })
  finish(history('earlier@example.com'))
  await flushPromises()
  expect(page.get('[role=dialog]').text()).toContain('latest@example.com')
  expect(page.get('[role=dialog]').text()).toContain('+$3.75')
})

it('edits the start time in local time without changing the end', async () => {
  const { page, action, put } = await open(AnnouncementsView)
  await action(zh.common.edit)
  await page.get('input[type=datetime-local]').setValue('2026-10-27T12:45')
  await page.get('form').trigger('submit')
  await flushPromises()
  expect(put).toHaveBeenCalledExactlyOnceWith(announcements + '/8', { starts_at: new Date(2026, 9, 27, 12, 45).getTime() / 1000 })
})

it('does not display an earlier code’s pagination or errors if the requested history fails', async () => {
  const { page, get, action } = await open(PromoCodesView)
  const usage = zh.admin.promo.viewUsages
  get.mockResolvedValueOnce({ data: { items: [{ id: 5, user: { email: 'other@example.com' }, used_at: starts, bonus_amount: 3.75 }], total: 55 } })
  await action(usage)
  await flushPromises()
  expect(page.get('[role=dialog]').text()).toContain('other@example.com')
  expect(page.get('[role=dialog]').find('pagination-stub').exists()).toBe(true)
  await page.get('[role=dialog] button').trigger('click')
  let reject!: (e: Error) => void
  get.mockReturnValueOnce(new Promise((_, fail) => { reject = fail })).mockRejectedValueOnce({ response: { data: { detail: 'unavailable' } } })
  await action(usage)
  await page.get('[role=dialog] button').trigger('click')
  await action(usage, 1)
  reject(new Error('obsolete'))
  await flushPromises()
  expect(toast.showError).toHaveBeenCalledExactlyOnceWith('unavailable')
  expect(page.get('[role=dialog]').text()).not.toContain('other@example.com')
  expect(page.get('[role=dialog]').text()).not.toContain(zh.admin.promo.noUsages)
  expect(page.get('[role=dialog]').text()).toContain(zh.admin.promo.failedToLoadUsages)
  expect(page.get('[role=dialog]').find('pagination-stub').exists()).toBe(false)
})

import { afterEach, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { viewGlobals } from '@/__tests__/view'
import { apiClient } from '@/api/client'
import { listBatchImageItems } from '@/api/batchImage'
import zh from '@/i18n/locales/zh'
import SearchInput from '@/components/common/SearchInput.vue'
import Select from '@/components/common/Select.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import BatchImageGuideView from '../BatchImageGuideView.vue'

const toast = vi.hoisted(() => ({ fetchPublicSettings: vi.fn(), showError: vi.fn(), showSuccess: vi.fn() }))
vi.mock('@/stores/app', () => ({ useAppStore: () => toast }))
enableAutoUnmount(afterEach)
afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
  vi.clearAllMocks()
})
const labels = zh.batchImage
const key = (id: number) => ({ id, name: 'key-' + id, key: 'fixture-' + id, status: 'active', group: {
  platform: id === 3 ? 'openai' : 'gemini', allow_batch_image_generation: id !== 4
} })
const queued = { id: 'test-1', model: 'gemini-pro-image', task_name: 'demo', status: 'queued', item_count: 2,
  success_count: 0, fail_count: 0, created_at: 1780880000, estimated_cost: 2, hold_amount: 2, actual_cost: 0 }
const url = location.origin + '/v1/images/batches'

async function open(models = vi.fn().mockResolvedValue(['gemini-pro-image', 'gemini-pro-image', ' ']), create = true) {
  vi.spyOn(apiClient, 'get').mockResolvedValue({ data: { items: [key(1), key(2), key(3), key(4), { ...key(5), status: 'inactive' }] } })
  const gateway = vi.fn(async (path: string, options: RequestInit) => {
    if (path.endsWith('/models')) return Response.json({ data: (await models()).map((id: string) => ({ id })) })
    return Response.json(options.method === 'POST' ? queued : { data: [] })
  })
  vi.stubGlobal('fetch', gateway)
  const global = viewGlobals()
  const page = mount(BatchImageGuideView, { global: { ...global, stubs: {
    ...global.stubs, Select: true, SearchInput: true, teleport: true,
    DataTable: { inheritAttrs: false, props: ['data'], template: '<div v-for="row in data" :key="row.id" :data-job="row.id"><slot name="cell-id" :row="row"/><slot name="cell-actions" :row="row"/></div>' }
  } } })
  const button = (text: string) => page.findAll('button').find(b => b.text() === text)!
  await flushPromises()
  if (create) await button(labels.actions.createJob).trigger('click')
  return { page, button, gateway }
}

it('only uses eligible Gemini keys and ignores a late model list for the previous key', async () => {
  let resolve!: (names: string[]) => void
  const models = vi.fn().mockReturnValueOnce(new Promise(done => { resolve = done })).mockResolvedValueOnce(['m2', 'm2', ''])
  const { page, gateway } = await open(models)
  const [keys, model] = page.findAll<HTMLSelectElement>('[role=dialog] select')
  expect(keys.findAll('option').map(o => o.element.value)).toEqual(['0', '1', '2'])
  await keys.setValue('2')
  await flushPromises()
  resolve(['m1'])
  await flushPromises()
  expect(model.element.value).toBe('m2')
  expect(model.findAll('option').filter(o => o.element.value)).toHaveLength(1)
  expect(gateway.mock.calls.filter(([path]) => path.endsWith('/models')).map(([, init]) => init.headers)).toEqual([
    { Authorization: 'Bearer fixture-1' }, { Authorization: 'Bearer fixture-2' }
  ])
  expect(page.html()).not.toContain('fixture-2')
})

it('posts one batch with normalized unique IDs, the pending draft and an idempotency key', async () => {
  const { page, button, gateway } = await open()
  const dialog = page.get('[role=dialog]')
  const [name, id] = dialog.findAll('input:not([type=file])')
  await name.setValue('  demo  ')
  await id.setValue('sample 1')
  await dialog.get('textarea').setValue('  sunrise  ')
  await dialog.get('.batch-output-count-select').setValue('3')
  await button(zh.common.add).trigger('click')
  await id.setValue('sample 1')
  await dialog.get('textarea').setValue(' sunset ')
  const submit = button(labels.actions.submitJob)
  await Promise.all([submit.trigger('click'), submit.trigger('click')])
  await flushPromises()
  const posts = gateway.mock.calls.filter(([, options]) => options.method === 'POST')
  expect(posts).toHaveLength(1)
  const [path, request] = posts[0]
  expect(path).toBe(url)
  expect(request.headers).toMatchObject({ Authorization: 'Bearer fixture-1', 'Idempotency-Key': expect.stringMatching(/^sub2api-ui-.+/) })
  expect(JSON.parse(String(request.body))).toEqual({
    model: 'gemini-pro-image', task_name: 'demo', image_size: '1K', response_mime_type: 'image/png',
    items: [{ custom_id: 'sample_1', prompt: 'sunrise', output_count: 3 }, { custom_id: 'sample_1_2', prompt: 'sunset' }]
  })
  expect(toast.showSuccess).toHaveBeenCalledOnce()
  expect(gateway.mock.calls.some(([target]) => target === url + '/test-1/items')).toBe(true)
})

it('rejects a missing catalogue before sending a job', async () => {
  const { page, button, gateway } = await open(vi.fn().mockResolvedValue([]))
  await page.get('[role=dialog] textarea').setValue('sample')
  await button(labels.actions.submitJob).trigger('click')
  expect(button(labels.actions.submitJob).attributes('disabled')).toBeDefined()
  expect(gateway.mock.calls.some(([, options]) => options.method === 'POST')).toBe(false)
})

it('reuses the same batch and hold when a successful response is lost, even with a default task name', async () => {
  vi.useFakeTimers({ toFake: ['Date'] })
  const { page, button, gateway } = await open()
  await page.get('[role=dialog] textarea').setValue('sunrise')
  const accepted = new Map<string, BodyInit>()
  let lost = true
  gateway.mockImplementation(async (path, request) => {
    if (path !== url) return Response.json({ data: [] })
    const id = new Headers(request.headers).get('Idempotency-Key')!
    expect(id).toBeTruthy()
    if (accepted.has(id)) expect(request.body).toBe(accepted.get(id))
    accepted.set(id, request.body!)
    if (lost) {
      lost = false
      throw new TypeError('response lost')
    }
    return Response.json(queued)
  })
  const submit = button(labels.actions.submitJob)
  await submit.trigger('click')
  await flushPromises()
  expect(toast.showSuccess).not.toHaveBeenCalled()
  expect(page.get('[role=dialog]').text()).toContain('sunrise')
  vi.setSystemTime(Date.now() + 60000)
  await submit.trigger('click')
  await flushPromises()
  expect(toast.showSuccess).toHaveBeenCalledOnce()
  expect(accepted.size).toBe(1)
})

it('allocates a fresh request after editing the draft and explains an insufficient balance without claiming success', async () => {
  const { page, button, gateway } = await open()
  const dialog = page.get('[role=dialog]')
  await dialog.get('textarea').setValue('forest')
  gateway.mockRejectedValueOnce(new TypeError('response lost'))
    .mockResolvedValueOnce(Response.json({ error: { code: 'BATCH_IMAGE_INSUFFICIENT_BALANCE' } }, { status: 402 }))
  const submit = button(labels.actions.submitJob)
  await submit.trigger('click')
  await flushPromises()
  await dialog.get('textarea').setValue('sea')
  await submit.trigger('click')
  await flushPromises()
  expect(toast.showError).toHaveBeenLastCalledWith(expect.stringContaining(labels.messages.insufficientBalance))
  expect(toast.showSuccess).not.toHaveBeenCalled()
  expect(submit.attributes('disabled')).toBeUndefined()
  await submit.trigger('click')
  await flushPromises()
  const posts = gateway.mock.calls.filter(([path]) => path === url)
  expect(posts).toHaveLength(3)
  expect(new Set(posts.map(([, init]) => new Headers(init.headers).get('Idempotency-Key'))).size).toBe(3)
  expect(JSON.parse(String(posts[2][1].body)).items.map((item: { prompt: string }) => item.prompt)).toEqual(['forest', 'sea'])
})

it.each([
  [408, undefined, true],
  [502, 'BATCH_IMAGE_QUEUE_FAILED', true],
  [502, 'BATCH_IMAGE_BILLING_HOLD_FAILED', false],
  [502, 'BATCH_IMAGE_PROVIDER_SUBMIT_FAILED', false],
])('retries HTTP %i (%s) with the prior key only if acceptance is unclear', async (status, code, same) => {
  const { page, button, gateway } = await open()
  await page.get('[role=dialog] textarea').setValue('sunrise')
  gateway.mockResolvedValueOnce(Response.json({ error: { code } }, { status }))
  const submit = button(labels.actions.submitJob)
  await submit.trigger('click')
  await flushPromises()
  expect(toast.showError).toHaveBeenCalledOnce()
  await submit.trigger('click')
  await flushPromises()
  const ids = gateway.mock.calls.filter(([target]) => target === url)
    .map(([, init]) => new Headers(init.headers).get('Idempotency-Key'))
  expect(ids).toHaveLength(2)
  expect(ids[0] === ids[1]).toBe(same)
  expect(toast.showSuccess).toHaveBeenCalledOnce()
})

it('merges pages without dropping lower-ranked jobs from either key or hiding a retry on a different page', async () => {
  const { page, gateway, button } = await open(undefined, false)
  const jobs = Array.from({ length: 24 }, (_, i) => ({ ...queued, id: 'job-' + i, created_at: queued.created_at - i,
    parent_batch_id: i === 2 ? 'job-21' : null }))
  gateway.mockImplementation(async (path, init) => {
    const params = new URL(path).searchParams
    const offset = Number(params.get('cursor'))
    const limit = Number(params.get('limit'))
    const first = new Headers(init.headers).get('Authorization') === 'Bearer fixture-1'
    const rows = jobs.filter((_, i) => first === (i % 3 === 0))
    return Response.json({ data: rows.slice(offset, offset + limit), has_more: offset + limit < rows.length })
  })
  page.getComponent(SearchInput).vm.$emit('search', '')
  await flushPromises()
  const ids = () => page.findAll('[data-job]').map(row => row.attributes('data-job'))
  const first = ids()
  expect(first).toEqual(jobs.slice(0, 20).map(job => job.id))
  expect(button(zh.pagination.next).attributes('disabled')).toBeUndefined()
  await button(zh.pagination.next).trigger('click')
  await flushPromises()
  expect([...first, ...ids()]).toEqual(jobs.map(job => job.id))
  expect(button(zh.pagination.next).attributes('disabled')).toBeDefined()
  await button(zh.pagination.previous).trigger('click')
  await flushPromises()
  expect(ids()).toEqual(first)
})

it('makes a displaced record reachable on the next page after inserting into a full list', async () => {
  const { page, button, gateway } = await open(undefined, false)
  const jobs = Array.from({ length: 20 }, (_, i) => ({ ...queued, id: 'existing-' + i }))
  gateway.mockResolvedValueOnce(Response.json({ data: jobs, has_more: false }))
  page.getComponent(SearchInput).vm.$emit('search', '')
  await flushPromises()
  expect(button(zh.pagination.next).attributes('disabled')).toBeDefined()
  await button(labels.actions.createJob).trigger('click')
  await page.get('[role=dialog] textarea').setValue('sky')
  await button(labels.actions.submitJob).trigger('click')
  await flushPromises()
  page.getComponent(BaseDialog).vm.$emit('close')
  await flushPromises()
  expect(page.findAll('[data-job]')).toHaveLength(20)
  expect(page.find('[data-job=existing-19]').exists()).toBe(false)
  expect(button(zh.pagination.next).attributes('disabled')).toBeUndefined()
  gateway.mockResolvedValueOnce(Response.json({ data: [jobs[19]], has_more: false }))
  await button(zh.pagination.next).trigger('click')
  await flushPromises()
  const [path, options] = gateway.mock.calls.slice(-2)[0]
  expect(new URL(path).searchParams.get('cursor')).toBe('20')
  expect(options.headers).toMatchObject({ Authorization: 'Bearer fixture-1' })
  expect(page.get('[data-job]').attributes('data-job')).toBe('existing-19')
})

it.each(['success', 'failure'])('keeps the latest filter after a stale %s and clears results on a current error', async stale => {
  const { page, gateway } = await open(undefined, false)
  const filter = page.findAllComponents(Select)[0]
  const choose = async (id: string) => {
    filter.vm.$emit('update:modelValue', id)
    filter.vm.$emit('change', id)
    await flushPromises()
  }
  let release!: () => void
  gateway.mockReturnValueOnce(new Promise((resolve, reject) => {
    release = () => stale === 'success'
      ? resolve(Response.json({ data: [{ ...queued, id: 'old' }] }))
      : reject(new Error('old failure'))
  })).mockResolvedValueOnce(Response.json({ data: [{ ...queued, id: 'new' }] }))
    .mockRejectedValueOnce(new Error('unavailable'))
  await choose('1')
  await choose('2')
  release()
  await flushPromises()
  expect(page.get('[data-job]').attributes('data-job')).toBe('new')
  await choose('1')
  expect(page.find('[data-job]').exists()).toBe(false)
  expect(toast.showError).toHaveBeenCalledOnce()
})

it.each([
  ['key', 0, '2'], ['status', 1, 'failed'], ['download', 2, 'true'], ['name', -1, 'unrelated']
] as const)('keeps the %s filter on new submissions and subsequent polling', async (_, index, value) => {
  vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] })
  const { page, button, gateway } = await open(undefined, false)
  if (index < 0) {
    const search = page.getComponent(SearchInput)
    search.vm.$emit('update:modelValue', value)
    search.vm.$emit('search', value)
  } else {
    const filter = page.findAllComponents(Select)[index]
    filter.vm.$emit('update:modelValue', value)
    filter.vm.$emit('change', value)
  }
  await flushPromises()
  await button(labels.actions.createJob).trigger('click')
  await page.get('[role=dialog] textarea').setValue('sky')
  await button(labels.actions.submitJob).trigger('click')
  await flushPromises()
  expect(gateway.mock.calls.find(([path]) => path === url)?.[1].headers).toMatchObject({ Authorization: 'Bearer fixture-1' })
  expect(page.find('[data-job]').exists()).toBe(false)
  gateway.mockResolvedValueOnce(Response.json({ ...queued, status: 'completed', success_count: 2 }))
  await vi.advanceTimersByTimeAsync(8000)
  await flushPromises()
  expect(page.get('[role=dialog]').text()).toContain(labels.status.completed)
  expect(page.find('[data-job]').exists()).toBe(false)
})

it('refreshes the filtered list when a queued job completes without closing its detail', async () => {
  vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] })
  const { page, button, gateway } = await open(undefined, false)
  const filter = page.findAllComponents(Select)[1]
  filter.vm.$emit('update:modelValue', 'queued')
  filter.vm.$emit('change', 'queued')
  await flushPromises()
  await button(labels.actions.createJob).trigger('click')
  await page.get('[role=dialog] textarea').setValue('sky')
  await button(labels.actions.submitJob).trigger('click')
  await flushPromises()
  expect(page.get('[data-job]').attributes('data-job')).toBe(queued.id)
  gateway.mockResolvedValueOnce(Response.json({ ...queued, status: 'completed', success_count: 2 }))
  await vi.advanceTimersByTimeAsync(8000)
  await flushPromises()
  expect(page.get('[role=dialog]').text()).toContain(labels.status.completed)
  expect(page.find('[data-job]').exists()).toBe(false)
})

it('allows only one poll at a time, retries a failed refresh and shows final items and actual cost', async () => {
  const { page, gateway, release } = await polling()
  await vi.advanceTimersByTimeAsync(16000)
  expect(gateway.mock.calls.filter(([path]) => path === url + '/test-1')).toHaveLength(1)
  release()
  await flushPromises()
  gateway.mockRejectedValueOnce(new TypeError('network'))
    .mockResolvedValueOnce(Response.json({ ...queued, status: 'completed', actual_cost: 1.25, success_count: 2 }))
    .mockResolvedValueOnce(Response.json({ data: [{ custom_id: 'final', status: 'succeeded', image_count: 1, prompt_preview: 'sunset' }] }))
  await vi.advanceTimersByTimeAsync(8000)
  expect(toast.showError).toHaveBeenCalledOnce()
  await vi.advanceTimersByTimeAsync(24000)
  await flushPromises()
  expect(gateway.mock.calls.filter(([path]) => path === url + '/test-1')).toHaveLength(3)
  expect(page.get('[role=dialog]').text()).toContain('$1.25')
  expect(page.get('[role=dialog]').text()).toContain('sunset')
})

async function polling() {
  vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] })
  const view = await open()
  await view.page.get('[role=dialog] textarea').setValue('sunrise')
  view.gateway.mockResolvedValueOnce(Response.json({ ...queued, actual_cost: null }))
  await view.button(labels.actions.submitJob).trigger('click')
  await flushPromises()
  expect(view.page.get('[role=dialog]').text()).toContain('冻结 $2.00')
  let release!: (value: Response) => void
  view.gateway.mockReturnValueOnce(new Promise(resolve => { release = resolve }))
  await vi.advanceTimersByTimeAsync(8000)
  expect(view.gateway.mock.lastCall![0]).toBe(url + '/test-1')
  return { ...view, release: () => release(Response.json({ ...queued, status: 'running', actual_cost: null })) }
}

it.each(['stale success', 'stale error'])('reopens an existing job and ignores an earlier items request (%s)', async result => {
  const { page, gateway, release } = await polling()
  release()
  await flushPromises()
  const close = async () => {
    page.getComponent(BaseDialog).vm.$emit('close')
    await flushPromises()
  }
  await close()
  let complete!: () => void
  gateway.mockResolvedValueOnce(Response.json(queued)).mockReturnValueOnce(new Promise((resolve, reject) => {
    complete = () => result === 'stale success'
      ? resolve(Response.json({ data: [{ custom_id: 'obsolete' }] }))
      : reject(new Error('old failure'))
  }))
  const openRow = () => page.get('[data-job="test-1"] button').trigger('click')
  await openRow()
  await flushPromises()
  expect(page.get('[role=dialog]').text()).toContain(labels.detail.loadingItems)
  await close()
  gateway.mockResolvedValueOnce(Response.json(queued))
    .mockResolvedValueOnce(Response.json({ data: [{ custom_id: 'latest' }] }))
  await openRow()
  await flushPromises()
  complete()
  await flushPromises()
  expect(page.get('[role=dialog]').text()).toContain('latest')
  expect(page.get('[role=dialog]').text()).not.toContain('obsolete')
  expect(toast.showError).not.toHaveBeenCalled()
  gateway.mockResolvedValueOnce(Response.json({ ...queued, status: 'completed', actual_cost: 0.8 }))
    .mockRejectedValueOnce(new Error('latest items unavailable'))
  await vi.advanceTimersByTimeAsync(8000)
  expect(page.get('[role=dialog]').text()).toContain('$0.80')
  expect(page.get('[role=dialog]').text()).not.toContain('latest')
  expect(toast.showError).toHaveBeenCalledOnce()
})

it('ignores a late cancellation after the dialog is closed', async () => {
  const { page, gateway, button, release } = await polling()
  vi.spyOn(window, 'confirm').mockReturnValue(true)
  let finish!: (r: Response) => void
  gateway.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
  await button(labels.actions.cancelJob).trigger('click')
  page.getComponent(BaseDialog).vm.$emit('close')
  await flushPromises()
  finish(Response.json({ ...queued, status: 'cancelled' }))
  release()
  await flushPromises()
  expect(page.find('[role=dialog]').exists()).toBe(false)
  expect(toast.showSuccess).toHaveBeenCalledOnce()
})

it.each(['same', 'other'])('can inspect the %s job while cancellation is pending without mixing requests', async which => {
  const { page, gateway, button } = await open(undefined, false)
  const other = { ...queued, id: 'second' }
  gateway.mockResolvedValueOnce(Response.json({ data: [queued, other] }))
  page.getComponent(SearchInput).vm.$emit('search', '')
  await flushPromises()
  const inspect = async (job: typeof queued) => {
    gateway.mockResolvedValueOnce(Response.json(job))
      .mockResolvedValueOnce(Response.json({ data: [{ custom_id: job.id + '-item' }] }))
    await page.get('[data-job="' + job.id + '"] button').trigger('click')
    await flushPromises()
    expect(page.get('[role=dialog]').text()).toContain(job.id + '-item')
  }
  await inspect(queued)
  vi.spyOn(window, 'confirm').mockReturnValue(true)
  let fail!: (error: Error) => void
  gateway.mockReturnValueOnce(new Promise((_, reject) => { fail = reject }))
  await button(labels.actions.cancelJob).trigger('click')
  page.getComponent(BaseDialog).vm.$emit('close')
  await flushPromises()
  await inspect(which === 'same' ? queued : other)
  expect(button(labels.actions.cancelJob).element.hasAttribute('disabled')).toBe(which === 'same')
  fail(new Error('previous cancellation failed'))
  await flushPromises()
  expect(button(labels.actions.cancelJob).attributes('disabled')).toBeUndefined()
  expect(toast.showError).not.toHaveBeenCalled()
})

it('does not reopen a closed job when a poll finishes and stops refreshing', async () => {
  const { page, gateway, release } = await polling()
  page.getComponent(BaseDialog).vm.$emit('close')
  await flushPromises()
  expect(page.find('[role=dialog]').exists()).toBe(false)
  release()
  await flushPromises()
  await vi.advanceTimersByTimeAsync(16000)
  expect(page.find('[role=dialog]').exists()).toBe(false)
  expect(gateway.mock.calls.filter(([path]) => path === url + '/test-1')).toHaveLength(1)
})

it('keeps polling until the provider actually cancels and discards the older poll', async () => {
  const { page, button, gateway, release } = await polling()
  vi.spyOn(window, 'confirm').mockReturnValue(true)
  gateway.mockRejectedValueOnce(new Error('cancel failed'))
    .mockResolvedValueOnce(Response.json({ ...queued, status: 'processing_results' }))
    .mockResolvedValueOnce(Response.json({ ...queued, status: 'cancelled' }))
  const cancel = button(labels.actions.cancelJob)
  await cancel.trigger('click')
  await flushPromises()
  expect(toast.showError).toHaveBeenCalledOnce()
  expect(cancel.attributes('disabled')).toBeUndefined()
  await cancel.trigger('click')
  await flushPromises()
  release()
  await flushPromises()
  expect(page.get('[role=dialog]').text()).toContain(labels.status.processingResults)
  await vi.advanceTimersByTimeAsync(8000)
  expect(page.get('[role=dialog]').text()).toContain(labels.status.cancelled)
  expect(cancel.attributes('disabled')).toBeDefined()
})

it('keeps a cancelled job at zero cost even if the last running poll arrives after cancellation', async () => {
  const { page, button, gateway, release } = await polling()
  const confirm = vi.spyOn(window, 'confirm').mockReturnValueOnce(false).mockReturnValue(true)
  const cancel = button(labels.actions.cancelJob)
  await cancel.trigger('click')
  expect(gateway.mock.calls.some(([path]) => path.endsWith('/cancel'))).toBe(false)
  gateway.mockResolvedValueOnce(Response.json({ ...queued, status: 'cancelled', actual_cost: null }))
  await Promise.all([cancel.trigger('click'), cancel.trigger('click')])
  await flushPromises()
  release()
  await flushPromises()
  const dialog = page.get('[role=dialog]')
  expect(dialog.text()).toContain(labels.status.cancelled)
  expect(dialog.text()).toContain('$0.00')
  expect(dialog.text()).not.toContain('冻结')
  expect(cancel.attributes('disabled')).toBeDefined()
  expect(confirm).toHaveBeenCalledTimes(2)
  expect(gateway.mock.calls.filter(([path]) => path.endsWith('/cancel'))).toHaveLength(1)
  await vi.advanceTimersByTimeAsync(16000)
  expect(gateway.mock.calls.filter(([path]) => path === url + '/test-1')).toHaveLength(1)
})

it('preserves the failed-item filter on the next page and surfaces its HTTP error', async () => {
  const gateway = vi.fn().mockResolvedValueOnce(Response.json({ data: [{ custom_id: 'first' }], has_more: true }))
    .mockResolvedValueOnce(Response.json({ error: { code: 'BATCH_IMAGE_NOT_READY' } }, { status: 409 }))
  vi.stubGlobal('fetch', gateway)
  await expect(listBatchImageItems('fixture-1', queued.id, 'failed')).rejects.toMatchObject({ status: 409, code: 'BATCH_IMAGE_NOT_READY' })
  expect(gateway.mock.calls.map(([path]) => path)).toEqual([
    url + '/test-1/items?status=failed', url + '/test-1/items?status=failed&cursor=1'
  ])
})

it.each(['repeated page', 'empty page', 'network error'])('never offers a partial item list for retry after a %s', async failure => {
  const { page, button, gateway } = await open()
  await page.get('[role=dialog] textarea').setValue('sky')
  const item = { status: 'failed', custom_id: 'first', prompt_preview: 'incomplete' }
  gateway.mockResolvedValueOnce(Response.json({ ...queued, status: 'completed', fail_count: 2 }))
    .mockResolvedValueOnce(Response.json({ data: [item], has_more: true }))
  if (failure === 'repeated page') gateway.mockResolvedValueOnce(Response.json({ data: [item], has_more: true }))
  else if (failure === 'empty page') gateway.mockResolvedValueOnce(Response.json({ data: [], has_more: true }))
  else gateway.mockRejectedValueOnce(new Error('unavailable'))
  await button(labels.actions.submitJob).trigger('click')
  await flushPromises()
  expect(gateway.mock.calls.filter(([path]) => path.includes('/items'))).toHaveLength(2)
  expect(page.get('[role=dialog]').text()).not.toContain('incomplete')
  expect(toast.showError).toHaveBeenCalledOnce()
  expect(gateway.mock.calls.filter(([path]) => path === url)).toHaveLength(1)
})

it('shows and retries a failed item after one hundred successful items without repeating the first page', async () => {
  const { page, button, gateway } = await open()
  await page.get('[role=dialog] textarea').setValue('sky')
  const first = Array.from({ length: 100 }, (_, i) => ({ status: 'succeeded', custom_id: 'ok-' + i, prompt_preview: 'done' }))
  gateway.mockResolvedValueOnce(Response.json({ ...queued, status: 'completed', item_count: 101, success_count: 100, fail_count: 1 }))
    .mockResolvedValueOnce(Response.json({ data: first, has_more: true }))
    .mockResolvedValueOnce(Response.json({ data: [{ status: 'failed', custom_id: 'last', prompt_preview: 'retry sunset' }], has_more: false }))
  await button(labels.actions.submitJob).trigger('click')
  await flushPromises()
  const detail = gateway.mock.calls.filter(([path]) => path.includes('/items'))
  expect(detail.map(([path]) => path)).toEqual([url + '/test-1/items', url + '/test-1/items?cursor=100'])
  expect(page.get('[role=dialog]').text()).toContain('retry sunset')
  await button(labels.actions.retryFailedItems).trigger('click')
  await flushPromises()
  const posts = gateway.mock.calls.filter(([path]) => path === url)
  expect(posts).toHaveLength(2)
  expect(JSON.parse(String(posts[1][1].body)).items).toEqual([{ custom_id: expect.stringMatching(/^last_retry_/), prompt: 'retry sunset' }])
})

it.each([true, false])('submits only unresolved originals once after a partial retry (child on page: %s)', async visible => {
  const { page, button, gateway } = await open(undefined, false)
  const root = { ...queued, status: 'completed', fail_count: 2 }
  const child = { ...root, id: 'child', parent_batch_id: root.id, success_count: 1, fail_count: 1 }
  const failed = (id: string) => ({ custom_id: id, status: 'failed', prompt_preview: id })
  const recovered = { custom_id: 'sun_retry_abc', status: 'succeeded', image_count: 1 }
  gateway.mockImplementation(async (path, init) => {
    if (init.method === 'POST') return Response.json({ ...queued, id: 'next', parent_batch_id: root.id })
    const params = new URL(path).searchParams
    if (path.startsWith(url + '?')) return Response.json({
      data: params.get('parent_batch_id') ? [child] : visible ? [root, child] : [root]
    })
    if (path === url + '/' + root.id) return Response.json(root)
    if (path.includes('/child/items')) return Response.json({ data: params.has('status') ? [recovered] : [recovered, failed('sky_retry_abc')] })
    if (path.includes('/test-1/items')) return Response.json({ data: [failed('sun'), failed('sky')] })
    return Response.json({ data: [] })
  })
  page.findAllComponents(Select)[0].vm.$emit('update:modelValue', '1')
  page.getComponent(SearchInput).vm.$emit('search', '')
  await flushPromises()
  await page.get('[data-job=test-1] button:last-child').trigger('click')
  await flushPromises()
  expect(page.get('[role=dialog]').text()).toContain('sky')
  await button(labels.actions.retryFailedItems).trigger('click')
  await flushPromises()
  const posts = gateway.mock.calls.filter(([, init]) => init.method === 'POST')
  expect(posts).toHaveLength(1)
  expect(JSON.parse(String(posts[0][1].body)).items).toEqual([{ custom_id: expect.stringMatching(/^sky_retry_/), prompt: 'sky' }])
})

it.each(['failed', 'succeeded', 'missing'])('checks failed items before retrying a subtask from the row menu (%s)', async status => {
  const { page, button, gateway } = await open(undefined, false)
  const child = { ...queued, status: 'completed', fail_count: 1, success_count: 1, parent_batch_id: 'original' }
  gateway.mockResolvedValueOnce(Response.json({ data: [] })).mockResolvedValueOnce(Response.json({ data: [child] }))
  page.getComponent(SearchInput).vm.$emit('search', '')
  await flushPromises()
  await button(zh.common.more).trigger('click')
  gateway.mockResolvedValueOnce(Response.json({
    data: status === 'missing' ? [] : [{ status, custom_id: 'sky_retry_abc', prompt_preview: 'sunrise' }]
  })).mockResolvedValueOnce(Response.json({ data: [child] }))
  await button(labels.actions.retryFailedItems).trigger('click')
  await flushPromises()
  const query = gateway.mock.calls.find(([path]) => path.includes('/items'))!
  expect(query[0]).toBe(url + '/test-1/items?status=failed')
  expect(query[1].headers).toMatchObject({ Authorization: 'Bearer fixture-2' })
  const posts = gateway.mock.calls.filter(([, init]) => init.method === 'POST')
  if (status !== 'failed') {
    expect(posts).toHaveLength(0)
    expect(toast.showError).toHaveBeenCalledOnce()
    return
  }
  expect(posts).toHaveLength(1)
  expect(posts[0][1].headers).toMatchObject({ Authorization: 'Bearer fixture-2' })
  expect(JSON.parse(String(posts[0][1].body))).toMatchObject({
    parent_batch_id: 'original', items: [{ custom_id: expect.stringMatching(/^sky_retry_abc_retry_/), prompt: 'sunrise' }]
  })
})

it.each(['pending', 'recovered', 'short history', 'unrelated job', 'duplicate page', 'empty page', 'missing prompt'])(
  'does not issue another paid request when the retry history indicates %s', async scenario => {
    const { page, button, gateway } = await open()
    await page.get('[role=dialog] textarea').setValue('sunrise')
    const source = { ...queued, status: 'completed', item_count: 1, fail_count: 1 }
    gateway.mockResolvedValueOnce(Response.json(source)).mockResolvedValueOnce(Response.json({
      data: [{ status: 'failed', custom_id: 'sun', prompt_preview: scenario === 'missing prompt' ? null : 'sunrise' }]
    }))
    await button(labels.actions.submitJob).trigger('click')
    await flushPromises()
    const child = { ...source, id: 'child', parent_batch_id: source.id }
    const pending = scenario === 'pending'
    const sibling = {
      ...child, id: 'sibling', parent_batch_id: scenario === 'unrelated job' ? 'other' : source.id,
      status: pending ? 'running' : 'completed', success_count: pending ? 0 : 1, fail_count: 0
    }
    gateway.mockResolvedValueOnce(Response.json({ data: [child], has_more: true }))
      .mockResolvedValueOnce(Response.json({
        data: scenario === 'empty page' || scenario === 'missing prompt' ? [] : [scenario === 'duplicate page' ? child : sibling],
        has_more: scenario === 'empty page'
      }))
      .mockResolvedValueOnce(Response.json({ data: scenario === 'short history' ? [] : [{
        status: pending ? 'pending' : 'succeeded', image_count: pending ? 0 : 1, custom_id: 'sun_retry_ab_retry_cd'
      }] }))
    await button(labels.actions.retryFailedItems).trigger('click')
    await flushPromises()
    const history = gateway.mock.calls.filter(([path]) => path.includes('parent_batch_id'))
    expect(history.map(([path]) => new URL(path).searchParams.get('cursor'))).toEqual(['0', '1'])
    expect(history[1][1].headers).toMatchObject({ Authorization: 'Bearer fixture-1' })
    expect(gateway.mock.calls.filter(([, init]) => init.method === 'POST')).toHaveLength(1)
    expect(toast.showError).toHaveBeenCalledOnce()
    if (pending || scenario === 'recovered') expect(toast.showError).toHaveBeenCalledWith(labels.messages.retryUnavailable)
    if (scenario === 'missing prompt') expect(toast.showError).toHaveBeenCalledWith(labels.messages.retryMissingPrompts)
  })

it('retries only the failed items once after an interrupted retry and keeps the original parent', async () => {
  vi.useFakeTimers({ toFake: ['Date'] })
  const { page, button, gateway } = await open()
  await page.get('[role=dialog] textarea').setValue('sunrise')
  gateway.mockResolvedValueOnce(Response.json({ ...queued, task_name: '', status: 'completed', success_count: 1, fail_count: 1 }))
    .mockResolvedValueOnce(Response.json({ data: [
      { status: 'succeeded', custom_id: 'ok', prompt_preview: 'paid' },
      { status: 'failed', custom_id: 'fail', prompt_preview: 'retry only' }
    ] }))
  await button(labels.actions.submitJob).trigger('click')
  await flushPromises()
  const retry = button(labels.actions.retryFailedItems)
  gateway.mockResolvedValueOnce(Response.json({ data: [] }))
    .mockRejectedValueOnce(new TypeError('response lost'))
    .mockResolvedValueOnce(Response.json({ ...queued, id: 'child', parent_batch_id: queued.id }))
  await retry.trigger('click')
  await flushPromises()
  vi.setSystemTime(Date.now() + 60000)
  await retry.trigger('click')
  await flushPromises()
  const posts = gateway.mock.calls.filter(([path]) => path === url)
  expect(posts).toHaveLength(3)
  const payload = JSON.parse(String(posts[1][1].body))
  expect(payload.parent_batch_id).toBe(queued.id)
  expect(gateway.mock.calls.filter(([path]) => path.includes('parent_batch_id'))).toHaveLength(1)
  expect(payload.items).toEqual([{ custom_id: expect.stringMatching(/^fail_retry_/), prompt: 'retry only' }])
  expect(posts[2][1].body).toBe(posts[1][1].body)
  expect(posts[2][1].headers).toEqual(posts[1][1].headers)
  expect(toast.showSuccess).toHaveBeenCalledTimes(2)
})

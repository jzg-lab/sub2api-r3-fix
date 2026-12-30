import { reactive } from 'vue'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { apiClient } from '@/api/client'
import { viewGlobals } from '@/__tests__/view'
import zh from '@/i18n/locales/zh'
import RelayPulseMatrix from '@/features/channel-monitor-v2/RelayPulseMatrix.vue'
import ChannelStatusV2View from '../ChannelStatusV2View.vue'

const auth = { isAdmin: false }
const app = reactive({
  cachedPublicSettings: { channel_monitor_hide_throughput: true, channel_monitor_hide_user_ranking: true },
  showError: vi.fn()
})
const replace = vi.fn()
const route = reactive({ query: {} as Record<string, string> })
vi.mock('vue-router', () => ({ useRoute: () => route, useRouter: () => ({ replace }) }))
vi.mock('@/stores/app', () => ({ useAppStore: () => app }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => auth }))
enableAutoUnmount(afterEach)
beforeEach(() => {
  auth.isAdmin = false
  route.query = {}
  app.cachedPublicSettings.channel_monitor_hide_user_ranking = true
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.clearAllMocks()
  vi.useRealTimers()
})

const labels = zh.channelMonitorV2
const metrics = { request_count: 5, error_rate: 0.2, tpm: 600, rpm: 4, cache_rate: 0.5, ttft: { p50_ms: 300, sample_count: 3 } }
const health = { overall: 'healthy', error_rate: 'healthy', ttft: 'healthy' }
const model = { model: 'demo-model', platform: 'openai', metrics, health }
const rows = [{ group_id: 4 }, { group_id: null }, { group_id: 0 }]
async function open(options: { bootstrap?: boolean; snapshot?: () => Promise<unknown>; models?: () => Promise<unknown> } = {}) {
  const coverage = { coverage_complete: !options.bootstrap, bootstrap: { active: options.bootstrap, progress_percent: 150 } }
  const get = vi.spyOn(apiClient, 'get').mockImplementation(async path => {
    if (path.endsWith('/dimensions')) return { data: { platforms: [], groups: [], models: [] } }
    if (path.endsWith('/snapshot')) return options.snapshot ? options.snapshot() : { data: { metrics, health, coverage, config: { refresh_interval_seconds: 1 } } }
    if (path.endsWith('/matrix')) return { data: { items: rows, coverage } }
    if (path.endsWith('/users')) return { data: { items: [{ metrics, display_label: 'user-rank-7', is_self: true, rank: 1 }] } }
    if (path.endsWith('/errors')) return { data: { items: [
      { category: 'timeout', rate: 0.2, details: [{ message: 'admin-only diagnostic', count: 1 }] },
      { category: 'ignored', ignored: true, rate: 0.789 }
    ] } }
    if (path.endsWith('/models')) return options.models ? options.models() : { data: { items: [model] } }
    throw new Error(path)
  })
  const global = viewGlobals()
  const page = mount(ChannelStatusV2View, { global: { ...global, stubs: {
    ...global.stubs, RouterLink: true, RelayPulseMatrix: true, Select: true, FilterMultiSelect: true, MonitorTrendChart: true
  } } })
  await flushPromises()
  const calls = (endpoint: string) => get.mock.calls.filter(([path]) => path.endsWith('/' + endpoint))
  const click = async (text: string) => {
    await page.findAll('button').find(b => b.text().includes(text))!.trigger('click')
    await flushPromises()
  }
  return { page, calls, click, get }
}

it('does not load a hidden ranking from a deep link and keeps user diagnostics aggregated', async () => {
  route.query = { tab: 'users', range: 'invalid', group_by: 'invalid' }
  const { page, calls, click } = await open()
  expect(calls('users')).toHaveLength(0)
  expect(calls('models')[0][0]).toBe('/channel-monitor-v2/models')
  expect(calls('matrix')[0][1]?.params).toMatchObject({ range: '90m', group_by: 'platform_group' })
  expect(page.getComponent(RelayPulseMatrix).props('rows')).toEqual([{ group_id: 4 }])
  expect(page.getComponent(RelayPulseMatrix).props('showThroughput')).toBe(false)
  expect(page.text()).not.toContain(labels.tabs.users)
  expect(page.text()).not.toContain('RPM')
  expect(page.text()).toContain('demo-model')
  await click(labels.tabs.errors)
  await click('20')
  expect(page.text()).not.toContain('admin-only diagnostic')
  expect(page.text()).not.toContain('78.9')
})

it('uses admin endpoints for rankings and expands only relevant errors', async () => {
  auth.isAdmin = true
  route.query = { tab: 'users', range: '7d', platform: 'openai', group: '4,6' }
  const { page, calls, click } = await open()
  expect(calls('users')[0][0]).toBe('/admin/channel-monitor-v2/users')
  expect(calls('users')[0][1]?.params).toMatchObject({ range: '7d', group_id: [4, 6], platform: ['openai'] })
  const [url, config] = calls('dimensions')[0]
  const query = new URL(apiClient.getUri({ ...config, url }), location.origin).searchParams
  expect(query.get('range')).toBe('7d')
  expect(query.has('group_id')).toBe(false)
  expect(page.text()).toContain('user-rank-7')
  expect(page.text()).toContain(labels.currentUser)
  expect(page.text()).toContain('RPM')
  await click(labels.tabs.errors)
  await click('20')
  expect(page.text()).toContain('admin-only diagnostic')
  await click('20')
  expect(page.text()).not.toContain('admin-only diagnostic')
})

it('restores both the range and grouping on history navigation without cancelling the new filter catalogue', async () => {
  const { calls } = await open()
  route.query = { range: '7d', group_by: 'platform_model' }
  await flushPromises()
  const catalogue = calls('dimensions')[1][1]!
  expect(catalogue.params).toMatchObject({ range: '7d' })
  expect(catalogue.signal?.aborted).toBe(false)
  expect(calls('matrix')[1][1]?.params).toMatchObject({ range: '7d', group_by: 'platform_model' })
  expect(calls('snapshot')).toHaveLength(2)
  route.query = { ...route.query, group_by: 'platform' }
  await flushPromises()
  expect(calls('dimensions')).toHaveLength(2)
})

it('never lets an older range overwrite the latest model metrics', async () => {
  let finish!: (data: unknown) => void
  const models = vi.fn().mockReturnValueOnce(new Promise(resolve => { finish = resolve })).mockResolvedValue({ data: { items: [model] } })
  const { page, click, calls } = await open({ models })
  await click('24h')
  expect(calls('models')[0][1]?.signal?.aborted).toBe(true)
  expect(replace).toHaveBeenCalledWith({ query: expect.objectContaining({ range: '24h' }) })
  finish({ data: { items: [{ ...model, model: 'obsolete-model' }] } })
  await flushPromises()
  expect(page.text()).toContain('demo-model')
  expect(page.text()).not.toContain('obsolete-model')
})

it('keeps the newest tab response after switching away and back in the same range', async () => {
  let finish!: (data: unknown) => void
  const models = vi.fn().mockResolvedValueOnce({ data: { items: [model] } })
    .mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    .mockResolvedValueOnce({ data: { items: [{ ...model, model: 'newest' }] } })
  const { page, click } = await open({ models })
  await click(labels.tabs.errors)
  await click(labels.tabs.models)
  await click(labels.tabs.errors)
  await click(labels.tabs.models)
  finish({ data: { items: [model] } })
  await flushPromises()
  expect(page.text()).toContain('newest')
  expect(page.text()).not.toContain('demo-model')
})

it('clears the previous window on a metrics error and recovers when the range changes again', async () => {
  const snapshot = vi.fn().mockResolvedValue({ data: { metrics, health, coverage: {} } })
  const { page, click } = await open({ snapshot })
  snapshot.mockRejectedValueOnce(new Error('window unavailable'))
  await click('24h')
  expect(app.showError).toHaveBeenCalledExactlyOnceWith('window unavailable')
  expect(page.findComponent(RelayPulseMatrix).exists()).toBe(false)
  expect(page.text()).not.toContain('demo-model')
  await click('7d')
  expect(page.text()).toContain('demo-model')
  expect(page.findComponent(RelayPulseMatrix).exists()).toBe(true)
})

it('does not show a stale detail on failure or report errors from obsolete and cancelled queries', async () => {
  let fail!: (value: Error) => void
  const models = vi.fn().mockResolvedValueOnce({ data: { items: [model] } })
    .mockReturnValueOnce(new Promise((_, reject) => { fail = reject }))
    .mockRejectedValueOnce(new Error('missing model report'))
    .mockRejectedValueOnce({ code: 'ERR_CANCELED' })
    .mockResolvedValueOnce({ data: {} })
  const { page, click } = await open({ models })
  await click('24h')
  await click('7d')
  fail(new Error('old'))
  await flushPromises()
  expect(page.text()).not.toContain('demo-model')
  await click('30d')
  await click('90m')
  expect(app.showError).toHaveBeenCalledExactlyOnceWith('missing model report')
})

it('discards a pending ranking if display is disabled before the response', async () => {
  app.cachedPublicSettings.channel_monitor_hide_user_ranking = false
  const { get, page, click } = await open()
  let finish!: (value: unknown) => void
  get.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
  await click(labels.tabs.users)
  app.cachedPublicSettings.channel_monitor_hide_user_ranking = true
  await flushPromises()
  finish({ data: { items: [{ metrics, display_label: 'hidden-rank', rank: 1 }] } })
  await flushPromises()
  expect(page.text()).not.toContain(labels.tabs.users)
  expect(page.text()).toContain('demo-model')
  app.cachedPublicSettings.channel_monitor_hide_user_ranking = false
  await flushPromises()
  get.mockRejectedValueOnce(new Error('offline'))
  await click(labels.tabs.users)
  expect(page.text()).not.toContain('hidden-rank')
  expect(app.showError).toHaveBeenCalledExactlyOnceWith('offline')
})

it.each([true, false])('refreshes on the appropriate cadence and clears the timer on unmount (bootstrap %s)', async bootstrap => {
  vi.useFakeTimers()
  const { page, calls } = await open({ bootstrap })
  const interval = bootstrap ? 10000 : 60000
  await vi.advanceTimersByTimeAsync(interval - 1)
  expect(calls('snapshot')).toHaveLength(1)
  await vi.advanceTimersByTimeAsync(1)
  expect(calls('snapshot')).toHaveLength(2)
  page.unmount()
  await vi.advanceTimersByTimeAsync(2 * interval)
  expect(calls('snapshot')).toHaveLength(2)
})

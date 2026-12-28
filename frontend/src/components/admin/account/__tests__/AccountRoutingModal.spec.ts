import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { i18n, loadLocaleMessages } from '@/i18n'
import type { AdminGroup } from '@/types'
import type { AccountRoutingRule, AccountRoutingStatus } from '@/api/admin/accounts'
import AccountRoutingModal from '../AccountRoutingModal.vue'
import AccountRoutingStatusCell from '../AccountRoutingStatusCell.vue'
import Select from '@/components/common/Select.vue'

const { get, save, list } = vi.hoisted(() => ({ get: vi.fn(), save: vi.fn(), list: vi.fn() }))
vi.mock('@/api/client', () => ({ apiClient: { get: list } }))
vi.mock('@/api/admin', async () => {
  const { getAccountCacheFilters } = await import('@/api/admin/accounts')
  return { adminAPI: { accounts: { getAccountRoutingRule: get, updateAccountRoutingRule: save, getAccountCacheFilters } } }
})
const rule: AccountRoutingRule = {
  enabled: true, window_requests: 100, window_minutes: 360, max_ttft_seconds: 5, min_success_pct: 90, min_cache_pct: 80,
  min_attempts: 10, trial_enabled: false, trial_pct: 2, min_followup_samples: 10, trial_cooldown_minutes: 10,
  cache_filter: { enabled: false, window_mode: 'minutes', window_size: 30 }
}
const groups = [{ id: 2, name: 'Group 2' }, { id: 4, name: 'Group 4' }] as AdminGroup[]
function open() {
  return mount(AccountRoutingModal, {
    props: { groups, initialGroup: 4 },
    global: { plugins: [i18n], stubs: { BaseDialog: { template: '<div><slot/><slot name="footer"/></div>' } } }
  })
}
beforeEach(async () => {
  setActivePinia(createPinia())
  await loadLocaleMessages('zh')
  i18n.global.locale.value = 'zh'
  list.mockReset().mockResolvedValue({ data: { items: [] } })
  get.mockReset().mockResolvedValue({ rule })
  save.mockReset().mockResolvedValue(rule)
})
describe('Account routing', () => {
  it('keeps the rule editable when an older server returns a null filter list', async () => {
    list.mockResolvedValueOnce({ data: { items: null } })
    const wrapper = open()
    await flushPromises()
    expect(list).toHaveBeenCalledWith('/admin/accounts/routing-rules/4/cache-filters')
    expect(wrapper.text()).not.toContain('当前过滤名单')
    expect(wrapper.text()).toContain('2 个标准差')
    await wrapper.get('button[aria-label="优先线路试运行"]').trigger('click')
    await wrapper.get('input[aria-label="试运行比例"]').setValue('100')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(save).toHaveBeenCalledWith(4, { ...rule, trial_enabled: true, trial_pct: 100 })
    expect(wrapper.emitted('close')).toHaveLength(1)
    wrapper.unmount()
  })
  it('updates the visible formula and saves only selected groups with trial off', async () => {
    const wrapper = open()
    await flushPromises()
    expect(get).toHaveBeenCalledWith(4)
    expect(wrapper.text()).toContain('平均首字 ≤ 5 秒')
    await wrapper.get('input[aria-label="平均首字"]').setValue('4.5')
    await wrapper.get('input[aria-label="启用缓存命中率条件"]').setValue(false)
    expect(wrapper.text()).toContain('平均首字 ≤ 4.5 秒')
    expect(wrapper.text()).not.toContain('缓存命中率 ≥')
    await wrapper.get('input[aria-label="时间上限（分钟）"]').setValue('5')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(save).toHaveBeenCalledTimes(1)
    expect(save).toHaveBeenCalledWith(4, { ...rule, max_ttft_seconds: 4.5, min_cache_pct: 0, window_minutes: 5 })
    expect(wrapper.emitted('saved')).toEqual([[4]])
    wrapper.unmount()
  })
  it('saves an explicit trial share, disables it independently and when samples are off', async () => {
    const wrapper = open()
    await flushPromises()
    const trial = wrapper.get('button[aria-label="优先线路试运行"]')
    expect(trial.attributes('aria-checked')).toBe('false')
    await trial.trigger('click')
    await wrapper.get('input[aria-label="试运行比例"]').setValue('3.5')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(save).toHaveBeenCalledWith(4, { ...rule, trial_enabled: true, trial_pct: 3.5 })
    await trial.trigger('click')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(save).toHaveBeenLastCalledWith(4, { ...rule, trial_enabled: false, trial_pct: 3.5 })
    await trial.trigger('click')
    await wrapper.get('input[aria-label="试运行比例"]').setValue('101')
    await trial.trigger('click')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(save).toHaveBeenLastCalledWith(4, { ...rule, trial_enabled: false, trial_pct: 5 })
    await trial.trigger('click')
    await wrapper.get('input[aria-label="启用最低样本数条件"]').setValue(false)
    expect(trial.attributes('disabled')).toBeDefined()
    expect(trial.attributes('aria-checked')).toBe('false')
    wrapper.unmount()
  })
  it('offers only one rolling window and keeps the trial independent', async () => {
    get.mockResolvedValueOnce({ rule: { ...rule, cache_filter: { enabled: false, min_peer_gap_pct: 30 } } })
    const wrapper = open()
    await flushPromises()
    const section = wrapper.get('section')
    const toggle = section.get('button[aria-label="启用异常缓存用户过滤"]')
    expect(toggle.attributes('aria-checked')).toBe('false')
    expect(section.find('input').exists()).toBe(false)
    await toggle.trigger('click')
    expect(section.findAll('input')).toHaveLength(1)
    const size = section.get<HTMLInputElement>('input')
    expect(size.element.valueAsNumber).toBe(30)
    await section.get('select').setValue('requests')
    expect(size.element.valueAsNumber).toBe(1000)
    await size.setValue('79')
    expect(size.element.checkValidity()).toBe(false)
    await size.setValue('500')
    expect(section.text()).toContain('当前没有异常缓存用户')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(save).toHaveBeenCalledWith(4, { ...rule, cache_filter: { enabled: true, window_mode: 'requests', window_size: 500 } })
    wrapper.unmount()
  })
  it('restores a saved count window and can switch to a custom time', async () => {
    get.mockResolvedValueOnce({ rule: { ...rule, cache_filter: { enabled: true, window_mode: 'requests', window_size: 800 } } })
    const wrapper = open()
    await flushPromises()
    const section = wrapper.get('section')
    const size = section.get<HTMLInputElement>('input')
    expect(size.element.valueAsNumber).toBe(800)
    await section.get('select').setValue('minutes')
    expect(size.element.valueAsNumber).toBe(30)
    await size.setValue('15')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(save).toHaveBeenCalledWith(4, { ...rule, cache_filter: { enabled: true, window_mode: 'minutes', window_size: 15 } })
    wrapper.unmount()
  })
  it('keeps current exclusions visible and lets admins disable the filter', async () => {
    get.mockResolvedValueOnce({ rule: { ...rule, cache_filter: { enabled: true } } })
    list.mockResolvedValueOnce({ data: { items: [{
      user_id: 7, account_id: 2, user_name: 'Demo', model: 'Example', peer_users: 4,
      user_cache_pct: 50, peer_mean_cache_pct: 65
    }] } })
    const wrapper = open()
    await flushPromises()
    expect(wrapper.text()).toContain('Demo')
    expect(wrapper.text()).toContain('解除并暂缓重判')
    await wrapper.get('button[aria-label="启用异常缓存用户过滤"]').trigger('click')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(save).toHaveBeenCalledWith(4, rule)
    wrapper.unmount()
  })
  it('keeps trial thresholds and explains the active cache gate', async () => {
    get.mockResolvedValueOnce({ rule: { ...rule, trial_enabled: true } })
    const wrapper = open()
    await flushPromises()
    await wrapper.get('input[aria-label="最低复访样本数"]').setValue('4')
    await wrapper.get('input[aria-label="试运行冷却（分钟）"]').setValue('3')
    expect(wrapper.text()).toContain('复访缓存命中率 ≥ 80 %')
    expect(wrapper.text()).toContain('复访样本 ≥ 4 次')
    expect(wrapper.text()).toContain('最近 100 条请求')
    await wrapper.get('input[aria-label="统计条数"]').setValue('75')
    await wrapper.get('input[aria-label="时间上限（分钟）"]').setValue('240')
    expect(wrapper.text()).toContain('最近 75 条请求，只保留近 240 分钟')
    expect(wrapper.text()).toContain('继续试到 75 条请求')
    await wrapper.get('button[aria-label="优先线路试运行"]').trigger('click')
    expect(wrapper.text()).toContain('最近 75 条请求，只保留近 240 分钟')
    await wrapper.get('button[aria-label="优先线路试运行"]').trigger('click')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(save).toHaveBeenCalledWith(4, { ...rule, trial_enabled: true, window_requests: 75, window_minutes: 240, min_followup_samples: 4, trial_cooldown_minutes: 3 })
    await wrapper.get('input[aria-label="启用复访缓存命中率条件"]').setValue(false)
    expect(wrapper.text()).not.toContain('复访样本 ≥')
    expect(wrapper.find('input[aria-label="最低复访样本数"]').exists()).toBe(false)
    wrapper.unmount()
  })
  it('shows trial progress, cooldown and why a route is skipped', async () => {
    const status = { state: 'warming', trial_rank: 1, stats: { followup_samples: 2, followup_cache_hit_rate: 0.9, cache_hit_rate: 0.45 } } as AccountRoutingStatus
    const wrapper = mount(AccountRoutingStatusCell, { props: { status, rule: { ...rule, trial_enabled: true }, priority: 2 }, global: { plugins: [i18n] } })
    expect(wrapper.text()).toContain('试运行首选')
    expect(wrapper.text()).toContain('复访 2 / 10 次')
    expect(wrapper.attributes('title')).toContain('复访缓存命中率 90.00%')
    expect(wrapper.attributes('title')).toContain('综合缓存命中率 45.00%')
    await wrapper.setProps({ status: { ...status, trial_rank: undefined } })
    expect(wrapper.text()).toContain('缓存观察中')
    await wrapper.setProps({ status: { ...status, trial_rank: 2 } })
    expect(wrapper.text()).toContain('等待试运行 · 顺位 2')
    await wrapper.setProps({ status: { ...status, trial_rank: undefined, trial_cooldown_seconds: 61 } })
    expect(wrapper.text()).toContain('试运行冷却 · 约 2 分钟')
    await wrapper.setProps({ status: { ...status, trial_rank: undefined, trial_skip_reason: 'priority' } })
    expect(wrapper.text()).toContain('备用 · 优先级较低')
    wrapper.unmount()
  })
  it('rejects an impossible minimum and invalid count or age before saving', async () => {
    const wrapper = open()
    await flushPromises()
    const count = wrapper.get('input[aria-label="统计条数"]')
    for (const value of ['0', '1001', '5', '11.5']) {
      await count.setValue(value)
      expect(wrapper.get('[type=submit]').attributes('disabled')).toBeDefined()
      await wrapper.get('form').trigger('submit')
    }
    await count.setValue('20')
    await wrapper.get('button[aria-label="优先线路试运行"]').trigger('click')
    await wrapper.get('input[aria-label="最低复访样本数"]').setValue('21')
    expect(wrapper.get('[role=alert]').text()).toContain('不能大于统计条数')
    await wrapper.get('form').trigger('submit')
    await wrapper.get('input[aria-label="最低复访样本数"]').setValue('10')
    await wrapper.get('input[aria-label="时间上限（分钟）"]').setValue('1441')
    await wrapper.get('form').trigger('submit')
    expect(save).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('shows attempts, follow-ups and warmup from one request sample', async () => {
    const status = {
      state: 'observing', trial_rank: 1,
      stats: { attempts: 12, cache_hit_rate: 0.1801, followup_samples: 11, followup_cache_hit_rate: 0.1834 }
    } as AccountRoutingStatus
    const wrapper = mount(AccountRoutingStatusCell, {
      props: { status, rule: { ...rule, trial_enabled: true, min_attempts: 20 }, priority: 1 }, global: { plugins: [i18n] }
    })
    expect(wrapper.text()).toContain('尝试 12 / 20 次')
    expect(wrapper.text()).toContain('复访缓存 18.3% · 11 次')
    expect(wrapper.attributes('title')).toContain('最近 100 条 · 最长 360 分钟')
    expect(wrapper.attributes('title')).toContain('综合缓存命中率 18.01%')
    await wrapper.setProps({ status: { ...status, state: 'warming', stats: { ...status.stats, attempts: 35, filtered_followups: 2 } } })
    expect(wrapper.text()).toContain('已采样 35 / 100 条')
    expect(wrapper.text()).toContain('已过滤 2 次')
    await wrapper.setProps({ status: { ...status, state: 'backup', reasons: ['cache'], stats: { ...status.stats, attempts: 100 } } })
    expect(wrapper.text().match(/复访缓存/g)).toHaveLength(1)
    await wrapper.setProps({ status: { ...status, state: 'observing', trial_rank: undefined, stats: { ...status.stats, attempts: 2 } }, rule })
    expect(wrapper.text()).toContain('尝试 2 / 10 次')
    expect(wrapper.text()).not.toContain('复访缓存')
    wrapper.unmount()
  })

  it('loads the selected group, copies on explicit selection and reports partial failure', async () => {
    const wrapper = open()
    await flushPromises()
    get.mockResolvedValueOnce({ rule: { ...rule, min_cache_pct: 0 } })
    wrapper.getComponent(Select).vm.$emit('update:modelValue', 2)
    await flushPromises()
    expect(get).toHaveBeenLastCalledWith(2)
    expect(wrapper.text()).not.toContain('缓存命中率 ≥')
    await wrapper.get('details input[type=checkbox]').setValue(true)
    save.mockResolvedValueOnce(rule).mockRejectedValueOnce(new Error('failed'))
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(save.mock.calls.map(args => args[0])).toEqual([2, 4])
    expect(wrapper.emitted('close')).toBeUndefined()
    expect(wrapper.get('[role=alert]').text()).toContain('已保存 1 个分组')
    wrapper.unmount()
  })
  it('omits unavailable timing in the group preview while the line collects cache samples', () => {
    const status = {
      state: 'observing', rate: 0.085,
      stats: { attempts: 33, success_rate: 1, cache_hit_rate: 0.8246, ttft_avg_ms: null }
    } as AccountRoutingStatus
    const wrapper = mount(AccountRoutingStatusCell, {
      props: { status, rule: { ...rule, min_attempts: 50 }, priority: 2 },
      global: { plugins: [i18n] }
    })
    expect(wrapper.text()).toContain('33 / 50')
    expect(wrapper.attributes('title')).toContain('82.46%')
    expect(wrapper.attributes('title')).not.toContain('首字')
    wrapper.unmount()
  })

  it('shows queue pressure separately from upstream failures even on a qualified route', async () => {
    const status = {
      state: 'qualified', rank: 1, rate: 0.05,
      stats: { attempts: 82, queue_rejected: 8, upstream_429: 2, stream_failures: 3, timeouts: 4, admission_success_rate: 0.91 }
    } as AccountRoutingStatus
    const wrapper = mount(AccountRoutingStatusCell, { props: { status, rule, priority: 1 }, global: { plugins: [i18n] } })
    expect(wrapper.text()).toContain('已采样 90 / 100 条')
    expect(wrapper.text()).toContain('网关 429（账号拥堵）8 次')
    expect(wrapper.text()).toContain('上游 429 · 2 次')
    expect(wrapper.text()).toContain('断流或流内失败 · 3 次')
    expect(wrapper.text()).toContain('上游超时 · 4 次')
    await wrapper.setProps({ status: { ...status, state: 'backup', reasons: ['congestion'],
      stats: { ...status.stats, admission_success_rate: 0.75 } } })
    expect(wrapper.text()).toContain('含排队拒绝成功率 75.00%')
    wrapper.unmount()
  })

  it('shows the group rank and specific failing metrics', async () => {
    const status = { state: 'qualified', rank: 2, rate: 0.3, stats: { ttft_avg_ms: 5100 } } as AccountRoutingStatus
    const wrapper = mount(AccountRoutingStatusCell, { props: { status, rule, priority: 3 }, global: { plugins: [i18n] } })
    expect(wrapper.text()).toContain('优质 · 顺位 2')
    expect(wrapper.text()).toContain('优先级 3 · 0.3×')
    await wrapper.setProps({ status: { ...status, state: 'backup', reasons: ['ttft'] } })
    expect(wrapper.text()).toContain('平均首字 5.10s')
    wrapper.unmount()
  })
})

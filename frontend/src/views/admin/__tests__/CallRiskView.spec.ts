import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { reactive } from 'vue'
import { getCallRisk, getCallRiskObservations, reviewCallRisk, type CallRiskReport } from '@/api/admin/callRisk'
import { activityAPI } from '@/api/activities'
import { getAllIncludingInactive } from '@/api/admin/groups'
import zh from '@/i18n/locales/zh/callRisk'
import en from '@/i18n/locales/en/callRisk'
import activities from '@/i18n/locales/zh/activities'
import CallRisk from '../CallRiskView.vue'

const route = reactive({ path: '/admin/risk-control/calls', query: {} as Record<string, string> })
vi.mock('vue-router', () => ({ useRoute: () => route }))
vi.mock('@/api/client', () => ({ apiClient: {} }))
vi.mock('@/api/admin/groups', () => ({ getAllIncludingInactive: vi.fn() }))
vi.mock('@/api/admin/callRisk', () => ({ getCallRisk: vi.fn(), reviewCallRisk: vi.fn(), getCallRiskObservations: vi.fn() }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ isSimpleMode: false, user: { id: 3 } }) }))
vi.mock('@/components/auth/TotpStepUpDialog.vue', () => ({ default: { template: '<div />' } }))
const compliance = reactive({ shouldShow: false })
vi.mock('@/stores/adminCompliance', () => ({ useAdminComplianceStore: () => compliance }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))

const now = '2027-01-02T05:00:00Z'
const report: CallRiskReport = {
  as_of: now, requests: 20, verified: 19, users: 3, sources: 2, tokens: 30000,
  flagged_users: 3, proxy_requests: 0, clusters: 1, shared: 0, spread: 0,
  high: 1, medium: 0, low: 0, queue: { high: 1, medium: 0, low: 0, handled: 0 },
  signals: [{
    id: 'group-one', level: 'high', rotation: 3, same_model: true, recent_tokens: 24000,
    kind: 'invite_cluster', also_shared: true, inviter_id: 18, campaign_id: 4,
    requests: 15, count: 3, tokens: 24000, last_at: now,
    evidence: [1, 2, 3].map(id => ({
      user_id: id, keys: 2, source: 'ABC1234567', tokens: 8000, total_tokens: 10000, minutes: 5,
      reward: { available: 1000000, frozen: 0, held: 0, grant_ids: [10 + id, 20 + id] },
      first_at: '2027-01-02T03:00:00Z', last_at: now, recent: 1, recent_tokens: 8000, turn: id, requests: 5
    }))
  }]
}
const global = {
  plugins: [createI18n({ legacy: false, locale: 'zh', messages: { zh: { callRisk: zh, activities } } })],
  stubs: {
    RouterLink: { props: ['to'], template: '<a :href="to.path" :data-user="to.query?.user_id"><slot/></a>' },
    BaseDialog: { template: '<div role="dialog"><slot/><slot name="footer"/></div>' }
  }
}

describe('call risk', () => {
  beforeEach(() => {
    route.query = {}
    route.path = '/admin/risk-control/calls'
    compliance.shouldShow = false
    vi.mocked(getCallRisk).mockResolvedValue(report)
    vi.mocked(getAllIncludingInactive).mockResolvedValue([{ id: 2, name: '分组 A' }, { id: 3, name: '分组 B' }] as Awaited<ReturnType<typeof getAllIncludingInactive>>)
    vi.spyOn(activityAPI, 'admin').mockResolvedValue({
      items: [{ id: 4, state: 'published', title: '已隐藏的活动', hidden: true, group_id: 2 },
        { id: 5, state: 'draft', title: '草稿', group_id: 2 }], now
    } as Awaited<ReturnType<typeof activityAPI.admin>>)
  })
  afterEach(() => {
    vi.restoreAllMocks()
    vi.resetAllMocks()
  })
  it('shows the campaign flow and real active minutes with admin-only drilldown', async () => {
    expect(Object.keys(zh)).toEqual(Object.keys(en))
    const wrapper = mount(CallRisk, { global })
    await flushPromises()
    expect(getCallRisk).toHaveBeenCalledWith({ scope: 'activity', queue: 'focus' }, expect.any(AbortSignal))
    expect(wrapper.get('.review-row').text()).toContain('3 个账号接续调用')
    expect(wrapper.get('.review-row').text()).toContain(zh.sameModel)
    expect(wrapper.findAll('.turn').map(e => e.text())).toEqual(['1', '2', '3'])
    expect(wrapper.text()).toContain('95%')
    expect(wrapper.text()).toContain('已合并展示')
    expect(wrapper.text()).toContain('24 小时关联用量')
    expect(wrapper.text()).toContain('同组其他期次')
    expect(wrapper.text()).toContain('已隐藏的活动')
    expect(wrapper.text()).not.toContain('草稿')
    expect(wrapper.get('figure').text()).toContain('邀请人')
    const nodes = wrapper.findAll('figure .lane')
    expect(nodes.map(node => node.get('b').text())).toEqual(wrapper.findAll('li .who strong').map(label => label.text()))
    expect(nodes.map(node => node.attributes('style'))).toEqual(wrapper.findAll('li .minutes').map(bar => bar.attributes('style')))
    expect(wrapper.get('li').findAll('.minutes span')).toHaveLength(30)
    expect(wrapper.get('li').findAll('.lit')).toHaveLength(2)
    expect(wrapper.findAll('ol li')).toHaveLength(3)
    expect(wrapper.get('ol li').text()).toContain('80%')
    expect(wrapper.get('a[href="/admin/usage"]').attributes('data-user')).toBe('1')
    expect(wrapper.get('a[href="/admin/activities"]').attributes('data-user')).toBe('18')
    expect(wrapper.find('button[type=submit]').exists()).toBe(false)
    await wrapper.findAll('button').find(b => b.text().includes('只看本期'))!.trigger('click')
    expect(getCallRisk).toHaveBeenLastCalledWith({ scope: 'activity', queue: 'focus', campaign_id: 4 }, expect.any(AbortSignal))
    await flushPromises()
    await wrapper.get('select[aria-label="分组"]').setValue(3)
    expect(getCallRisk).toHaveBeenLastCalledWith({ scope: 'activity', queue: 'focus', group_id: 3 }, expect.any(AbortSignal))
    wrapper.unmount()
  })
  it('rejects stale lists and distinguishes missing sources from a quiet period', async () => {
    let finish!: (data: CallRiskReport) => void
    vi.mocked(getCallRisk).mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    const wrapper = mount(CallRisk, { global })
    await flushPromises()
    const unavailable = { ...report, verified: 0, flagged_users: 0, sources: 0, clusters: 0, signals: [] }
    vi.mocked(getCallRisk).mockResolvedValueOnce(unavailable)
    route.path = '/admin/risk-control/daily'
    await flushPromises()
    finish(report)
    await flushPromises()
    expect(wrapper.text()).toContain(zh.noCoverage)
    expect(wrapper.text()).not.toContain(zh.quiet)
    expect(getCallRisk).toHaveBeenLastCalledWith({ scope: 'daily', queue: 'focus' }, expect.any(AbortSignal))
    expect(wrapper.find('ol').exists()).toBe(false)
    vi.mocked(getCallRisk).mockRejectedValueOnce({ reason: 'CALL_RISK_TOO_BROAD' })
    await wrapper.findAll('button').find(b => b.text() === zh.refresh)!.trigger('click')
    await flushPromises()
    expect(wrapper.get('[role=alert]').text()).toContain(zh.narrow)
    wrapper.unmount()
  })
  it('identifies the exact key and highlights only the minutes with overlap', async () => {
    route.path = '/admin/risk-control/daily'
    const evidence = [3, 6, 8, 16].map((minutes, i) => ({
      ...report.signals[0].evidence[0], source: 'source' + i, minutes, key_ids: [8810], registration: 'source0'
    }))
    vi.mocked(getCallRisk).mockResolvedValueOnce({ ...report, signals: [{
      id: 'daily', level: 'high', kind: 'many_sources', count: 4, key_id: 8810, key_name: 'worker',
      overlap: 2, owner_decision: 'normal', recent_cost: 9.56, recent_tokens: 10, tokens: 10, requests: 8, last_at: now, evidence
    }] })
    const wrapper = mount(CallRisk, { global })
    await flushPromises()
    expect(wrapper.get('button.signal').text()).toContain('Key #8810')
    expect(wrapper.get('button.signal').text()).toContain(zh.confirmed)
    expect(wrapper.text()).toContain(zh.matches)
    expect(wrapper.get('.anchor').text()).toContain('Key #8810')
    expect(wrapper.findAll('.lane')).toHaveLength(4)
    expect(wrapper.findAll('.collision')).toHaveLength(2)
    await wrapper.get('input[type=search]').setValue('#123')
    expect(wrapper.find('button.signal').exists()).toBe(false)
    await wrapper.get('input[type=search]').setValue('8810')
    expect(wrapper.text()).toContain('$9.56')
    wrapper.unmount()
  })
  it('does not load reward settings or allow account changes on the daily view', async () => {
    route.path = '/admin/risk-control/daily'
    route.query = { campaign: '4' }
    vi.mocked(getCallRisk).mockResolvedValueOnce({ ...report, clusters: 0, shared: 1, signals: [{
      ...report.signals[0], kind: 'shared_source', campaign_id: undefined, inviter_id: undefined
    }] })
    const wrapper = mount(CallRisk, { global })
    await flushPromises()
    expect(getCallRisk).toHaveBeenCalledWith({ scope: 'daily', queue: 'focus', campaign_id: undefined }, expect.any(AbortSignal))
    expect(activityAPI.admin).not.toHaveBeenCalled()
    expect(wrapper.find('select[aria-label="活动期次"]').exists()).toBe(false)
    expect(wrapper.find('a[href="/admin/usage"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/admin/activities"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain(zh.freeze)
    expect(wrapper.text()).not.toContain('邀请人')
    await wrapper.findAll('button').find(b => b.text() === zh.rules)!.trigger('click')
    expect(wrapper.text()).toContain(zh.dailyGrade)
    expect(wrapper.text()).not.toContain('邀请人')
    wrapper.unmount()
  })
  it('keeps low signals folded and allows a private review and undo without modifying the user', async () => {
    route.path = '/admin/risk-control/daily'
    const decide = vi.spyOn(activityAPI, 'decide')
    const low = { ...report.signals[0], kind: 'shared_source' as const, level: 'low' as const, rotation: 0,
      same_model: false, inviter_id: undefined, campaign_id: undefined }
    const neutral = { ...report, high: 0, low: 1, clusters: 0, shared: 1, queue: { high: 0, medium: 0, low: 1, handled: 0 } }
    let marked = false
    vi.mocked(getCallRisk).mockImplementation(async p => ({
      ...neutral, queue: { ...neutral.queue, low: marked ? 0 : 1, handled: marked ? 1 : 0 },
      signals: p.queue === 'low' && !marked ? [low] : p.queue === 'handled' && marked
        ? [{ ...low, review: { decision: 'normal', expires_at: now } }] : []
    }))
    vi.mocked(reviewCallRisk).mockImplementation(async (_, __, action) => { marked = action === 'normal' })
    const wrapper = mount(CallRisk, { global })
    await flushPromises()
    expect(wrapper.text()).toContain(zh.caughtUp)
    expect(wrapper.find('ol').exists()).toBe(false)
    await wrapper.get('[data-queue=low]').trigger('click')
    await flushPromises()
    await wrapper.get('select[aria-label="预警列表"]').setValue('shared')
    expect(wrapper.find('.freeze').exists()).toBe(false)
    expect(wrapper.text()).toContain(zh.networkOnly)
    await wrapper.get(`button[aria-label="${zh.normalButton}"]`).trigger('click')
    await flushPromises()
    expect(reviewCallRisk).toHaveBeenCalledWith({ scope: 'daily', queue: 'low' }, 'group-one', 'normal')
    expect(wrapper.text()).toContain(zh.saved.normal)
    await wrapper.get('[data-queue=handled]').trigger('click')
    await flushPromises()
    await wrapper.findAll('button').find(b => b.text() === zh.restore)!.trigger('click')
    await flushPromises()
    expect(reviewCallRisk).toHaveBeenLastCalledWith({ scope: 'daily', queue: 'handled' }, 'group-one', 'restore')
    expect(wrapper.text()).toContain(zh.noHandled)
    expect(decide).not.toHaveBeenCalled()
    expect(activityAPI.admin).not.toHaveBeenCalled()
    wrapper.unmount()
  })
  it('keeps the selected category while reviewing several alerts', async () => {
    const medium = { ...report.signals[0], id: 'group-two', level: 'medium' as const }
    const next = { ...medium, id: 'group-three' }
    const queue = { ...report.queue, medium: 2 }
    vi.mocked(getCallRisk)
      .mockResolvedValueOnce({ ...report, queue, signals: [...report.signals, medium, next] })
      .mockResolvedValueOnce({ ...report, queue: { ...queue, medium: 1, handled: 1 }, signals: [...report.signals, next] })
    const wrapper = mount(CallRisk, { global })
    await flushPromises()
    await wrapper.get('select[aria-label="预警列表"]').setValue('medium')
    await wrapper.get(`button[aria-label="${zh.snoozeButton}"]`).trigger('click')
    await flushPromises()
    expect(reviewCallRisk).toHaveBeenLastCalledWith({ scope: 'activity', queue: 'focus' }, medium.id, 'snooze')
    expect(wrapper.findAll('.signal')).toHaveLength(1)
    expect(wrapper.get('.detail .severity').text()).toBe(zh.medium)
    wrapper.unmount()
  })
  it('never hides an alert locally when a snooze is stale', async () => {
    route.query = { campaign: '4' }
    vi.mocked(reviewCallRisk).mockRejectedValue({ reason: 'CALL_RISK_CHANGED' })
    const wrapper = mount(CallRisk, { global })
    await flushPromises()
    await wrapper.findAll('button').find(b => b.text() === zh.snoozeButton)!.trigger('click')
    await flushPromises()
    expect(reviewCallRisk).toHaveBeenCalledWith({ scope: 'activity', queue: 'focus', campaign_id: 4 }, 'group-one', 'snooze')
    expect(wrapper.text()).toContain(zh.changed)
    expect(wrapper.find('ol').exists()).toBe(true)
    expect(getCallRisk).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })
  it('only loads observation history on demand and distinguishes zero from missing data', async () => {
    route.query = { campaign: '4' }
    vi.mocked(getCallRiskObservations).mockResolvedValueOnce([
      { date: '2026-12-31', high: 0, medium: 0, low: 0, coverage: 0, sampled_at: null },
      { date: '2027-01-01', high: 0, medium: 0, low: 2, coverage: 91, sampled_at: '2027-01-01T04:30:00Z' },
      { date: '2027-01-02', high: 1, medium: 2, low: 17, coverage: 89, sampled_at: now }
    ]).mockRejectedValueOnce(new Error('offline'))
    const wrapper = mount(CallRisk, { global })
    await flushPromises()
    expect(getCallRiskObservations).not.toHaveBeenCalled()
    const toggle = wrapper.findAll('button').find(b => b.text() === zh.history)!
    await toggle.trigger('click')
    await flushPromises()
    const section = wrapper.get('section[aria-label="近 7 日观察"]')
    expect(section.text()).toContain('已有 2 天样本')
    expect(section.text()).toContain('覆盖率 89%')
    const days = section.findAll('button')
    expect(days[0].attributes('disabled')).toBeDefined()
    expect(days[0].get('b').text()).toBe('—')
    expect(days[1].get('b').text()).toBe('0')
    await days[1].trigger('click')
    expect(section.text()).toContain('覆盖率 91%')
    await toggle.trigger('click')
    await toggle.trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain(zh.historyError)
    expect(wrapper.findAll('.freeze')).toHaveLength(2)
    wrapper.unmount()
  })
  it('requires confirmation and sends only the selected account and grants', async () => {
    const decide = vi.spyOn(activityAPI, 'decide').mockResolvedValue({} as Awaited<ReturnType<typeof activityAPI.decide>>)
    const wrapper = mount(CallRisk, { global })
    await flushPromises()
    expect(wrapper.findAll('.freeze')).toHaveLength(2)
    await wrapper.get('.freeze').trigger('click')
    expect(decide).not.toHaveBeenCalled()
    expect(wrapper.get('[role="dialog"]').text()).toContain(activities.freezeNotice.invite_cluster)
    await wrapper.get('textarea').setValue('  ')
    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeDefined()
    await wrapper.get('textarea').setValue('  internal review  ')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(decide).toHaveBeenCalledWith(4, { user_id: 1, decision: 'freeze_balance', warning_kind: 'invite_cluster', grant_ids: [11, 21], reason: 'internal review' })
    expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('已冻结用户 #1')
    expect(getCallRisk).toHaveBeenCalledTimes(2)
    wrapper.unmount()
  })
  it('consolidates multiple origins for a single account and stops on stale evidence', async () => {
    const decide = vi.spyOn(activityAPI, 'decide').mockRejectedValue({ reason: 'ACTIVITY_REVIEW' })
    vi.mocked(getCallRisk).mockResolvedValue({ ...report, clusters: 0, spread: 1, signals: [{
      ...report.signals[0], kind: 'many_sources', inviter_id: undefined, count: 4,
      evidence: [0, 1, 2, 3].map(i => ({ ...report.signals[0].evidence[0], source: 'net' + i }))
    }] })
    const wrapper = mount(CallRisk, { global })
    await flushPromises()
    expect(wrapper.findAll('.freeze')).toHaveLength(1)
    await wrapper.get('.freeze').trigger('click')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toBe(zh.stale)
    expect(wrapper.find('button[type="submit"]').exists()).toBe(false)
    await wrapper.get('form').trigger('submit')
    expect(decide).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })
  it('waits for compliance and opens the campaign selected by the admin', async () => {
    route.query = { campaign: '4' }
    compliance.shouldShow = true
    const wrapper = mount(CallRisk, { global })
    await flushPromises()
    expect(getCallRisk).not.toHaveBeenCalled()
    compliance.shouldShow = false
    await flushPromises()
    expect(getCallRisk).toHaveBeenCalledWith({ scope: 'activity', queue: 'focus', campaign_id: 4 }, expect.any(AbortSignal))
    wrapper.unmount()
  })
})

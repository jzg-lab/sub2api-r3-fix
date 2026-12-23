import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { reactive } from 'vue'
import { getCallRisk, type CallRiskReport } from '@/api/admin/callRisk'
import { activityAPI } from '@/api/activities'
import { getAllIncludingInactive } from '@/api/admin/groups'
import zh from '@/i18n/locales/zh/callRisk'
import en from '@/i18n/locales/en/callRisk'
import CallRisk from '../CallRiskView.vue'

const route = vi.hoisted(() => ({ query: {} as Record<string, string> }))
vi.mock('vue-router', () => ({ useRoute: () => route }))
vi.mock('@/api/client', () => ({ apiClient: {} }))
vi.mock('@/api/admin/groups', () => ({ getAllIncludingInactive: vi.fn() }))
vi.mock('@/api/admin/callRisk', () => ({ getCallRisk: vi.fn() }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ isSimpleMode: false }) }))
const compliance = reactive({ shouldShow: false })
vi.mock('@/stores/adminCompliance', () => ({ useAdminComplianceStore: () => compliance }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))

const now = '2027-01-02T05:00:00Z'
const report: CallRiskReport = {
  as_of: now, requests: 20, verified: 19, users: 3, sources: 2, tokens: 30000,
  flagged_users: 3, proxy_requests: 0, clusters: 1, shared: 0, spread: 0,
  signals: [{
    kind: 'invite_cluster', also_shared: true, inviter_id: 18, campaign_id: 4,
    requests: 15, count: 3, tokens: 24000, last_at: now,
    evidence: [1, 2, 3].map(id => ({
      user_id: id, keys: 2, source: 'ABC1234567', tokens: 8000, total_tokens: 10000,
      first_at: '2027-01-02T03:00:00Z', last_at: now, recent: 1, requests: 5
    }))
  }]
}
const global = {
  plugins: [createI18n({ legacy: false, locale: 'zh', messages: { zh: { callRisk: zh } } })],
  stubs: { RouterLink: { props: ['to'], template: '<a :href="to.path" :data-user="to.query.user_id"><slot/></a>' } }
}

describe('call risk', () => {
  beforeEach(() => {
    route.query = {}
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
  it('keeps all calls independent of content moderation and limits drilldown to admin pages', async () => {
    expect(Object.keys(zh)).toEqual(Object.keys(en))
    const wrapper = mount(CallRisk, { global })
    await flushPromises()
    expect(getCallRisk).toHaveBeenCalledWith({ scope: 'all' }, expect.any(AbortSignal))
    expect(wrapper.text()).toContain('95%')
    expect(wrapper.text()).toContain('已合并展示')
    expect(wrapper.text()).toContain('24 小时关联用量')
    expect(wrapper.text()).toContain('同组其他期次')
    expect(wrapper.text()).toContain('已隐藏的活动')
    expect(wrapper.text()).not.toContain('草稿')
    expect(wrapper.get('figure').text()).toContain('首末调用')
    expect(wrapper.findAll('ol li')).toHaveLength(3)
    expect(wrapper.get('ol li').text()).toContain('8,000 / 10,000')
    expect(wrapper.get('a[href="/admin/usage"]').attributes('data-user')).toBe('1')
    expect(wrapper.get('a[href="/admin/activities"]').attributes('data-user')).toBe('18')
    expect(wrapper.find('button[type=submit]').exists()).toBe(false)
    await wrapper.findAll('button').find(b => b.text().includes('本期调用'))!.trigger('click')
    expect(getCallRisk).toHaveBeenLastCalledWith({ scope: 'activity', campaign_id: 4 }, expect.any(AbortSignal))
    await flushPromises()
    await wrapper.get('select[aria-label="分组"]').setValue(3)
    expect(getCallRisk).toHaveBeenLastCalledWith({ scope: 'activity', group_id: 3 }, expect.any(AbortSignal))
    wrapper.unmount()
  })
  it('rejects stale lists and distinguishes missing sources from a quiet period', async () => {
    let finish!: (data: CallRiskReport) => void
    vi.mocked(getCallRisk).mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    const wrapper = mount(CallRisk, { global })
    await flushPromises()
    const unavailable = { ...report, verified: 0, flagged_users: 0, sources: 0, clusters: 0, signals: [] }
    vi.mocked(getCallRisk).mockResolvedValueOnce(unavailable)
    await wrapper.findAll('button').find(b => b.text() === zh.activity)!.trigger('click')
    finish(report)
    await flushPromises()
    expect(wrapper.text()).toContain(zh.noCoverage)
    expect(wrapper.text()).not.toContain(zh.quiet)
    expect(wrapper.find('ol').exists()).toBe(false)
    vi.mocked(getCallRisk).mockRejectedValueOnce({ reason: 'CALL_RISK_TOO_BROAD' })
    await wrapper.findAll('button').find(b => b.text() === zh.refresh)!.trigger('click')
    await flushPromises()
    expect(wrapper.get('[role=alert]').text()).toContain(zh.narrow)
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
    expect(getCallRisk).toHaveBeenCalledWith({ scope: 'activity', campaign_id: 4 }, expect.any(AbortSignal))
    wrapper.unmount()
  })
})

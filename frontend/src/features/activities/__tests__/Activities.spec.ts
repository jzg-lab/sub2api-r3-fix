import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import { reactive } from 'vue'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import type { Activity, ActivityConfig, ActivityList, ActivityProgress, ActivityReport, ActivityRewardSummary } from '@/api/activities'
import RewardProgress from '../RewardProgress.vue'
import InvitationShare from '../InvitationShare.vue'
import * as poster from '../poster'
import RewardRules from '../RewardRules.vue'
import en from '@/i18n/locales/en/activities'
import ActivityCard from '../ActivityCard.vue'
import BenefitSubscription from '../BenefitSubscription.vue'
import AdminBenefitList from '../AdminBenefitList.vue'
import BenefitGroupDialog from '../BenefitGroupDialog.vue'
import { activityAPI } from '@/api/activities'
import * as authAPI from '@/api/auth'
import adminComplianceAPI from '@/api/admin/compliance'
import { getAll } from '@/api/admin/groups'
import { useAdminComplianceStore } from '@/stores/adminCompliance'
import Activities from '@/views/user/ActivitiesView.vue'
import Admin from '@/views/admin/ActivitiesView.vue'
import Invitation from '@/views/ActivityInvitationView.vue'
import activities from '@/i18n/locales/zh/activities'
import callRisk from '@/i18n/locales/zh/callRisk'
import { baseRates, milestones, rewardBands } from '../format'
import ActivityCaptchaStatus from '../ActivityCaptchaStatus.vue'
import { activityInvite, available, beijing, copySettings, currentPhase, fromBeijing, inviteURL, tokens, total } from '../format'

vi.mock('@/api/client', () => ({ apiClient: {} }))
const claimSettings = vi.hoisted(() => ({ prefix: '' }))
vi.mock('@/stores', () => ({
  useAppStore: () => ({ fetchPublicSettings: async () => ({ registration_enabled: true, email_verify_enabled: true, aliyun_captcha_enabled: false, aliyun_captcha_prefix: claimSettings.prefix, aliyun_captcha_scene_id: "claim" }) }),
  useAuthStore: () => ({ isAuthenticated: false })
}))
const route = reactive({ query: {} as Record<string, string>, params: { id: '11', code: '123456ABCDEF' } })
vi.mock('vue-router', () => ({ useRoute: () => route }))
vi.mock('@/api/admin/groups', () => ({ getAll: vi.fn() }))
vi.mock('@/components/auth/TotpStepUpDialog.vue', () => ({ default: { template: '<div />' } }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
vi.mock('@/components/common/BaseDialog.vue', () => ({
  default: { props: ['show'], template: '<section v-if="show" role="dialog"><slot/><slot name="footer"/></section>' }
}))

const now = '2027-01-03T00:00:00.000Z'
const item: Activity = {
  title: '新年派对', description: '限时活动', theme: 'midnight',
  starts_at: '2027-01-01T00:00:00.000Z', ends_at: '2027-01-07T16:00:00.000Z', budget: 10_000_000_000,
  rules: { newcomer: { tokens: 10_000_000, hours: 24 }, inviter: [{ tokens: 10_000_000, hours: 24 }, { tokens: 90_000_000, hours: 72 }] },
  id: 11, group_id: 1, group_name: '专属线路', state: 'published', hidden: false, issued: 0, reserved: 0, revision: 3, phase: 'active'
}
const global = {
  plugins: [createI18n({ legacy: false, locale: 'zh', messages: { zh: {
    activities, callRisk, dashboard: { checkin: { title: '每日签到' }, boxes: { title: '充值盲盒' } }
  } } })],
  stubs: { RouterLink: { props: ['to'], template: '<a :href="to"><slot/></a>' } }
}
const draft: Activity = { ...item, id: 12, state: 'draft', hidden: true, phase: 'draft', title: '内部草稿' }
const summary: ActivityRewardSummary = {
  state: 'review', newcomer: false, newcomer_applied: false, invited: 0, pending: 1,
  deadline: '2027-01-09T16:00:00Z', can_unlock: false, granted: 0, usable: 0, waiting: 0, used: 0, next_expiry: null
}
const credited: ActivityRewardSummary = {
  ...summary, state: 'approved', invited: 1, pending: 0, granted: 10_000_000, usable: 9_999_712, used: 288, next_expiry: '2027-01-03T00:00:02Z'
}
function reward(campaign: Activity, data: ActivityRewardSummary) {
  const { id, title, group_name, ends_at, phase } = campaign
  return { id, title, group_name, ends_at, phase, summary: data }
}
beforeEach(() => {
  route.query = {}
  setActivePinia(createPinia())
  vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
  vi.spyOn(activityAPI, 'admin').mockResolvedValue({ items: [item, draft], template: copySettings(item), now })
  vi.mocked(getAll).mockClear().mockResolvedValue([
    { id: 1, name: '专属线路', platform: 'openai', subscription_type: 'standard' },
    { id: 2, name: '组合线路', platform: 'composite', subscription_type: 'standard' }
  ] as Awaited<ReturnType<typeof getAll>>)
})
afterEach(() => { vi.restoreAllMocks() })

it('keeps Beijing times and exact counts across locales and state boundaries', () => {
  expect(beijing(item.ends_at)).toBe('2027-01-08T00:00')
  expect(fromBeijing('2027-01-08T00:00')).toBe(item.ends_at)
  expect(tokens(total(item.rules.inviter), 'zh')).toBe('1 亿')
  expect(tokens(10_000_001, 'en')).toBe('10,000,001')
  const before = Date.parse(item.starts_at) - 1
  expect(currentPhase(item, before)).toBe('upcoming')
  expect(currentPhase({ ...item, early_access: true }, before)).toBe('active')
  expect(currentPhase({ ...item, early_access: true, state: 'paused' }, before)).toBe('paused')
  expect(copySettings({ ...item, claim_aliyun: true, preview_user_id: 14 }).preview_user_id).toBe(14)
  expect(copySettings({ ...item, preview_user_id: 14 }).preview_user_id).toBeUndefined()
  expect(currentPhase(item, Date.parse(item.starts_at))).toBe('active')
  expect(currentPhase(item, Date.parse(item.ends_at))).toBe('ended')
  expect(currentPhase({ ...item, state: 'paused' }, Date.parse(now))).toBe('paused')
  expect(currentPhase({ ...item, issued: item.budget }, Date.parse(now))).toBe('exhausted')
  expect(currentPhase({ ...item, reserved: item.budget }, Date.parse(now))).toBe('exhausted')
  expect(available({ ...item, reserved: 100, issued: 40 })).toBe(item.budget - 140)
})

it('opens the warned grant even when already viewing My Rewards and the campaign is hidden', async () => {
  route.query = { tab: 'rewards' }
  const frozen = { ...credited, frozen: 8_000_000, used: 2_000_000, usable: 0, next_expiry: null }
  vi.spyOn(activityAPI, 'list').mockResolvedValue({ now, items: [], rewards: [reward(item, frozen)] })
  const get = vi.spyOn(activityAPI, 'progress').mockResolvedValue({
    ...frozen, key_count: 0, grants: [{
      id: 1, kind: 'newcomer', tokens: 10_000_000, used: 2_000_000, held: 0,
      hours: 24, state: 'frozen', granted_at: now, expires_at: '2027-01-04T00:00:00Z'
    }]
  })
  const wrapper = mount(Activities, { global })
  await flushPromises()
  expect(wrapper.text()).toContain('已冻结 800 万 Token')
  expect(wrapper.find('[role=dialog]').exists()).toBe(false)
  route.query = { tab: 'rewards', campaign: '11', notice: '37' }
  await flushPromises()
  expect(get).toHaveBeenCalledWith(11)
  expect(wrapper.find('[role=dialog]').exists()).toBe(true)
  expect(wrapper.find('.invite-link').exists()).toBe(false)
  wrapper.unmount()
})

it('filters, shows the real reward table and keeps both daily shortcuts', async () => {
  vi.spyOn(activityAPI, 'list').mockResolvedValue({ items: [item, { ...item, id: 13, title: '未来', starts_at: '2027-01-06T00:00:00Z' }], now })
  const wrapper = mount(Activities, { global })
  await flushPromises()
  expect(wrapper.text()).toContain('个人累计最高领 1 亿 Token')
  expect(wrapper.findAll('a').map(a => a.attributes('href'))).toEqual(['/activities/checkin', '/activities/checkin#gift-box'])
  await wrapper.findAll('.filter')[2].trigger('click')
  expect(wrapper.text()).toContain('未来')
  expect(wrapper.text()).not.toContain('新年派对')
  await wrapper.get('.rules-link').trigger('click')
  expect(wrapper.get('[role="dialog"]').text()).toContain('72 小时')
  expect(wrapper.get('[role="dialog"]').text()).toContain('专属线路')
  wrapper.unmount()
})

it('shows updated cache tiers only after opening the rules, even for a credited member', async () => {
  const campaign = { ...item, metering_changed_at: now, metering: {
    cache_tiers: [9000, 8000, 7000, 6000].map((threshold, i) => ({ threshold, rate: (i + 1) * 10000 })),
    below_rate: 50000
  } }
  vi.spyOn(activityAPI, 'list').mockResolvedValue({
    now, items: [campaign], rewards: [{ ...campaign, summary: credited }]
  })
  const wrapper = mount(Activities, { global })
  try {
    await flushPromises()
    for (const tab of ['全部活动', '进行中', '我的奖励', '全部活动']) {
      await wrapper.findAll('.filter').find(b => b.text() === tab)!.trigger('click')
      expect(wrapper.get('.reward-summary .amount strong').text()).toBe('9,999,712')
      expect(wrapper.text()).not.toMatch(/缓存|扣量|×5|90%/)
    }
    await wrapper.get('.rules-link').trigger('click')
    const rules = wrapper.get('[role=dialog]').text()
    expect(rules).toContain('扣量规则已于')
    expect(rules).toContain('单次缓存命中率 ≥90% ×1')
    expect(rules).toContain('<60% ×5')
  } finally { wrapper.unmount() }
})

it('distinguishes my review, pending friends and earned tiers without joining or polling each card', async () => {
  const list = vi.spyOn(activityAPI, 'list').mockResolvedValue({
    now, items: [item], rewards: [reward(item, summary)]
  })
  const progress = vi.spyOn(activityAPI, 'progress')
  const share = vi.spyOn(activityAPI, 'share')
  const wrapper = mount(Activities, { global })
  try {
    await flushPromises()
    const mine = wrapper.get('.member .reward-summary')
    expect(mine.text()).toContain('人工复核中')
    expect(mine.text()).toContain('1 位好友待核验')
    expect(mine.text()).toContain('下一档 +1000 万 Token')
    expect(mine.get('.amount strong').text()).toBe('0')
    expect(mine.get('[role=progressbar]').attributes('aria-valuenow')).toBe('0')
    expect(mine.findAll('.pending')).toHaveLength(1)
    expect(mine.findAll('.earned')).toHaveLength(0)
    expect(mine.text()).not.toContain('累计到账')
    expect(mine.text()).not.toContain('去验证')
    expect(wrapper.get('.invite-link').text()).toContain('邀请好友')
    expect(list).toHaveBeenCalledOnce()
    expect(progress).not.toHaveBeenCalled()
    expect(share).not.toHaveBeenCalled()
  } finally { wrapper.unmount() }
})

it('keeps new participation after the user switches away while sharing', async () => {
  const pending = { ...summary, state: 'pending', can_unlock: true, pending: 0 } as const
  const list = vi.spyOn(activityAPI, 'list').mockResolvedValueOnce({ items: [item], now })
    .mockResolvedValue({ items: [item], now, rewards: [reward(item, pending)] })
  let resolve!: (value: ActivityProgress) => void
  vi.spyOn(activityAPI, 'share').mockImplementationOnce(() => new Promise(r => { resolve = r }))
  const wrapper = mount(Activities, { global })
  try {
    await flushPromises()
    await wrapper.get('.invite-link').trigger('click')
    await wrapper.get('[role=dialog]').findAll('button').find(b => b.text() === activities.view)!.trigger('click')
    resolve({ ...pending, grants: [], code: '123456ABCDEF' })
    await flushPromises()
    expect(list).toHaveBeenCalledTimes(2)
    expect(wrapper.get('.reward-summary').text()).toContain('去验证')
    expect(wrapper.get('[role=dialog]').text()).toContain('奖池剩余')
    expect(wrapper.get('[role=dialog]').text()).toContain(item.description)
    expect(wrapper.get('[role=dialog]').text()).not.toContain('123456ABCDEF')
  } finally { wrapper.unmount() }
})

it('hides the invitation claim at its 48-hour deadline without waiting for a full minute', async () => {
  const ended: Activity = { ...item, phase: 'ended', ends_at: '2027-01-01T00:00:02Z' }
  const s = { ...summary, state: 'pending', pending: 0, invited: 1, waiting: 10_000_000, can_unlock: true, deadline: '2027-01-03T00:00:02Z' } as const
  route.query = { tab: 'rewards' }
  const list = vi.spyOn(activityAPI, 'list').mockResolvedValueOnce({ items: [], now, rewards: [reward(ended, s)] })
    .mockResolvedValue({ items: [], now: s.deadline, rewards: [reward(ended, { ...s, can_unlock: false, waiting: 0 })] })
  vi.useFakeTimers()
  const wrapper = mount(Activities, { global })
  try {
    await flushPromises()
    expect(wrapper.text()).toContain('去验证')
    expect(wrapper.text()).toContain('待解锁')
    expect(wrapper.text()).not.toContain('下一档')
    await vi.advanceTimersByTimeAsync(2200)
    expect(list).toHaveBeenCalledTimes(2)
    expect(wrapper.text()).toContain('申请已截止')
    expect(wrapper.text()).not.toContain('待解锁')
    expect(wrapper.text()).not.toContain('去验证')
  } finally { wrapper.unmount(); vi.useRealTimers() }
})

it('keeps the correct welcome reward separate from spendable tokens while its review is open', async () => {
  const data = { ...summary, newcomer: true, newcomer_applied: true, pending: 0 }
  vi.spyOn(activityAPI, 'list').mockResolvedValue({ now, items: [item], rewards: [reward(item, data)] })
  const wrapper = mount(Activities, { global })
  try {
    await flushPromises()
    const mine = wrapper.get('.reward-summary')
    expect(mine.text()).toContain('新人奖 1000 万 Token，复核通过后到账')
    expect(mine.get('.amount strong').text()).toBe('0')
    expect(mine.text()).not.toContain('使用奖励')
    expect(mine.text()).not.toContain('待解锁')
  } finally { wrapper.unmount() }
})

it('promotes unexpired personal rewards above public campaigns and refreshes at the next expiry', async () => {
  const ended: Activity = { ...item, id: 22, title: '往期活动', phase: 'ended', ends_at: '2027-01-02T00:00:00Z' }
  const list = vi.spyOn(activityAPI, 'list').mockResolvedValueOnce({ items: [item, ended], now, rewards: [reward(ended, credited)] })
    .mockResolvedValue({ items: [item, ended], now: credited.next_expiry!, rewards: [reward(ended, { ...credited, usable: 0, next_expiry: null })] })
  vi.useFakeTimers()
  const wrapper = mount(Activities, { global })
  try {
    await flushPromises()
    const first = wrapper.get('.invitation')
    expect(first.get('h2').text()).toContain(ended.title)
    expect(first.get('.amount strong').text()).toBe('9,999,712')
    expect(first.get('.amounts').text()).toContain('288')
    expect(first.get('.amounts').text()).toContain('1000 万')
    expect(first.get('.detail-link').text()).toBe('使用奖励')
    expect(first.text()).toContain('最近到期 2027-01-03 08:00')
    expect(first.find('.invite-link').exists()).toBe(false)
    expect(first.text()).not.toContain('下一档')
    expect(wrapper.get('.discover').text()).toContain(item.title)
    await vi.advanceTimersByTimeAsync(2200)
    expect(list).toHaveBeenCalledTimes(2)
    expect(wrapper.get('.invitation h2').text()).toContain(item.title)
    expect(wrapper.text()).not.toContain('9,999,712')
    await wrapper.findAll('.filter')[4].trigger('click')
    expect(wrapper.get('.reward-summary .amount strong').text()).toBe('0')
    expect(wrapper.text()).toContain('暂无可用奖励')
    expect(wrapper.text()).not.toContain('使用奖励')
  } finally { wrapper.unmount(); vi.useRealTimers() }
})

it('never promotes private entries or advertises their rules, even with usable rewards', async () => {
  const hidden = { ...item, id: 42, hidden: true, title: '保留权益' }
  const closed: Activity = { ...hidden, id: 43, title: '过往权益', phase: 'ended' }
  vi.spyOn(activityAPI, 'list').mockResolvedValue({
    now, items: [item, hidden, draft],
    rewards: [reward(closed, { ...summary, state: 'pending', pending: 0 }), reward(hidden, credited)]
  })
  const wrapper = mount(Activities, { global })
  try {
    await flushPromises()
    expect(wrapper.text()).not.toContain(hidden.title)
    expect(wrapper.text()).not.toContain(closed.title)
    expect(wrapper.text()).not.toContain('9,999,712')
    await wrapper.findAll('.filter')[4].trigger('click')
    const history = wrapper.findAll('.reward-summary')
    expect(history[0].text()).toContain(hidden.title)
    expect(history[0].text()).toContain('9,999,712')
    expect(history[1].text()).toContain('申请已截止')
    expect(wrapper.find('.invitation').exists()).toBe(false)
    expect(wrapper.find('.rules-link').exists()).toBe(false)
    expect(wrapper.find('.invite-link').exists()).toBe(false)
    expect(wrapper.find('[role=progressbar]').exists()).toBe(false)
    for (const text of ['最高领', '下一档', '去验证', '待验证']) expect(wrapper.text()).not.toContain(text)
  } finally { wrapper.unmount() }
})

it('keeps waiting separate and reloads the card after verification, even with an older read in flight', async () => {
  const pending = { ...summary, state: 'pending', can_unlock: true, invited: 1, pending: 0, waiting: 10_000_000 } as const
  const before = { items: [item], now, rewards: [reward(item, pending)] }
  const after = { items: [item], now, rewards: [reward(item, credited)] }
  let resolve!: (value: ActivityList) => void
  const list = vi.spyOn(activityAPI, 'list').mockResolvedValueOnce(before)
    .mockImplementationOnce(() => new Promise(r => { resolve = r })).mockResolvedValue(after)
  vi.spyOn(activityAPI, 'progress').mockResolvedValue({ ...pending, grants: [] })
  vi.spyOn(activityAPI, 'unlock').mockResolvedValue({ ...credited, grants: [] })
  const wrapper = mount(Activities, { global })
  try {
    await flushPromises()
    const mine = wrapper.get('.reward-summary')
    expect(mine.get('.amount strong').text()).toBe('0')
    expect(mine.get('.amounts dt').text()).toBe('待解锁')
    expect(mine.get('.amounts dd').text()).toBe('1000 万')
    expect(mine.get('.detail-link').text()).toBe('去验证')
    expect(mine.text()).toContain('2027-01-10 00:00')
    await mine.get('.detail-link').trigger('click')
    await vi.waitFor(() => expect(wrapper.get('[role=dialog]').text()).toContain('申请人工核验'))
    document.dispatchEvent(new Event('visibilitychange'))
    await flushPromises()
    await wrapper.get('[role=dialog]').findAll('button').find(b => b.text() === '申请人工核验')!.trigger('click')
    await flushPromises()
    resolve(before)
    await flushPromises()
    expect(list).toHaveBeenCalledTimes(3)
    expect(mine.get('.amount strong').text()).toBe('9,999,712')
    expect(mine.findAll('.earned')).toHaveLength(1)
    expect(mine.text()).toContain('下一档 +9000 万 Token')
    expect(mine.text()).not.toContain('去验证')
  } finally { wrapper.unmount() }
})

it('shows actual verified friends beyond the cap without growing the invitation meter', async () => {
  vi.spyOn(activityAPI, 'list').mockResolvedValue({ now, items: [item], rewards: [reward(item, { ...credited, invited: 9 })] })
  const wrapper = mount(Activities, { global })
  try {
    await flushPromises()
    expect(wrapper.get('.invite-progress').text()).toContain('9')
    expect(wrapper.get('[role=progressbar]').attributes('aria-valuenow')).toBe('2')
    expect(wrapper.get('[role=progressbar]').attributes('aria-valuemax')).toBe('2')
    expect(wrapper.text()).toContain(activities.capped)
    expect(wrapper.text()).not.toContain('下一档')
  } finally { wrapper.unmount() }
})

it('removes an open public invitation on return if the campaign was hidden', async () => {
  const landing = vi.spyOn(activityAPI, 'landing').mockResolvedValueOnce({ item, valid: true })
    .mockRejectedValueOnce({ reason: 'ACTIVITY_MISSING' })
  const wrapper = mount(Invitation, { global })
  try {
    await flushPromises()
    expect(wrapper.text()).toContain(activities.join)
    document.dispatchEvent(new Event('visibilitychange'))
    await flushPromises()
    expect(landing).toHaveBeenCalledTimes(2)
    expect(wrapper.text()).toContain(activities.badInvite)
    expect(wrapper.text()).not.toContain(item.title)
    expect(wrapper.find('.accept').exists()).toBe(false)
  } finally { wrapper.unmount() }
  document.dispatchEvent(new Event('visibilitychange'))
  expect(landing).toHaveBeenCalledTimes(2)
})

it('keeps the upcoming campaign link read-only until the server opens invitations', async () => {
  route.query = { campaign: String(item.id) }
  const upcoming: Activity = { ...item, phase: 'upcoming', starts_at: '2027-01-03T00:00:02Z' }
  const list = vi.spyOn(activityAPI, 'list').mockResolvedValueOnce({ items: [upcoming], now })
    .mockResolvedValue({ items: [{ ...upcoming, phase: 'active' }], now: upcoming.starts_at })
  const progress = vi.spyOn(activityAPI, 'progress')
  const share = vi.spyOn(activityAPI, 'share')
  vi.useFakeTimers()
  const wrapper = mount(Activities, { global })
  try {
    await flushPromises()
    expect(wrapper.get('.invitation').text()).toContain(activities.phase.upcoming)
    expect(wrapper.get('.invitation').findAll('button')).toHaveLength(1)
    expect(wrapper.get('[role=dialog]').text()).toContain(item.group_name)
    expect(wrapper.find('.invite-link').exists()).toBe(false)
    expect(progress).not.toHaveBeenCalled()
    await vi.advanceTimersByTimeAsync(2200)
    expect(list).toHaveBeenCalledTimes(2)
    expect(wrapper.get('.invite-link').text()).toContain(activities.share)
    expect(wrapper.get('[role=dialog]').text()).toContain(activities.share)
    expect(share).not.toHaveBeenCalled()
  } finally { wrapper.unmount(); vi.useRealTimers() }
})

it('removes the card and an open invitation but keeps the participant’s reward entry', async () => {
  const reward = { id: item.id, title: item.title, group_name: item.group_name, phase: item.phase, ends_at: item.ends_at }
  const progress: ActivityProgress = { state: 'review', newcomer: true, invited: 0, pending: 0, deadline: item.ends_at, can_unlock: false, grants: [] }
  vi.spyOn(activityAPI, 'list').mockResolvedValueOnce({ items: [item], rewards: [reward], now })
    .mockResolvedValue({ items: [], rewards: [reward], now })
  vi.spyOn(activityAPI, 'progress').mockResolvedValue(progress)
  const share = vi.spyOn(activityAPI, 'share').mockResolvedValue({ ...progress, code: '123456ABCDEF' })
  const wrapper = mount(Activities, { global })
  try {
    await flushPromises()
    await wrapper.get('.invite-link').trigger('click')
    await flushPromises()
    expect(share).toHaveBeenCalledOnce()
    document.dispatchEvent(new Event('visibilitychange'))
    await vi.waitFor(() => expect(wrapper.get('[role=dialog]').text()).toContain(activities.closedInvitations))
    expect(wrapper.find('.invitation').exists()).toBe(false)
    expect(wrapper.get('[role=dialog]').text()).not.toContain(activities.share)
    expect(wrapper.get('[role=dialog]').text()).not.toContain(activities.view)
    expect(wrapper.get('[role=dialog]').text()).toContain(activities.pendingReview)
    expect(wrapper.text()).not.toContain('继续分享')
    expect(share).toHaveBeenCalledOnce()
  } finally { wrapper.unmount() }
  route.query = { tab: 'rewards' }
  const mine = mount(Activities, { global })
  await flushPromises()
  expect(mine.text()).toContain(item.title)
  expect(mine.find('.invitation').exists()).toBe(false)
  await mine.findAll('button').find(b => b.text() === activities.previousReward)!.trigger('click')
  await flushPromises()
  expect(mine.get('[role=dialog]').text()).toContain(activities.closedInvitations)
  mine.unmount()
})

it('does not expose private campaigns to visitors or reopen them from an old query', async () => {
  route.query = { campaign: String(item.id) }
  vi.spyOn(activityAPI, 'list').mockResolvedValue({ items: [draft, { ...item, hidden: true }], now })
  const progress = vi.spyOn(activityAPI, 'progress')
  const wrapper = mount(Activities, { global })
  await flushPromises()
  expect(wrapper.text()).not.toContain(item.title)
  expect(wrapper.text()).not.toContain(draft.title)
  expect(wrapper.find('[role=dialog]').exists()).toBe(false)
  expect(progress).not.toHaveBeenCalled()
  wrapper.unmount()
})

it('refreshes an open reward after an admin review and ignores stale responses after switching panels', async () => {
  vi.spyOn(activityAPI, 'list').mockResolvedValue({ items: [item], now })
  const pending: ActivityProgress = { state: 'review', newcomer: true, invited: 0, pending: 0, deadline: item.ends_at, can_unlock: false, grants: [] }
  const granted: ActivityProgress = { ...pending, state: 'approved', grants: [
    { id: 9, kind: 'newcomer', tokens: 10_000_000, hours: 24, used: 0, held: 0, state: 'active', granted_at: now, expires_at: item.ends_at }
  ] }
  const progress = vi.spyOn(activityAPI, 'progress').mockResolvedValueOnce(pending).mockResolvedValue(granted)
  const wrapper = mount(Activities, { global })
  try {
    await flushPromises()
    await wrapper.get('.detail-link').trigger('click')
    await vi.waitFor(() => expect(wrapper.get('[role=dialog]').text()).toContain('人工复核中'))
    document.dispatchEvent(new Event('visibilitychange'))
    await flushPromises()
    expect(progress).toHaveBeenCalledTimes(2)
    expect(wrapper.get('[role=dialog]').text()).toContain('创建分组 Key')
    let resolve!: (value: ActivityProgress) => void
    progress.mockImplementationOnce(() => new Promise(r => { resolve = r }))
    document.dispatchEvent(new Event('visibilitychange'))
    await flushPromises()
    await wrapper.get('[role=dialog]').findAll('button').find(button => button.text() === '查看活动规则')!.trigger('click')
    resolve(pending)
    await flushPromises()
    expect(wrapper.get('[role=dialog]').text()).toContain('专属线路')
    expect(wrapper.get('[role=dialog]').text()).not.toContain('人工复核中')
  } finally { wrapper.unmount() }
})

it('keeps the claim result when a background read completes late', async () => {
  vi.spyOn(activityAPI, 'list').mockResolvedValue({ items: [item], now })
  const pending: ActivityProgress = { state: 'pending', newcomer: true, invited: 0, pending: 0, deadline: item.ends_at, can_unlock: true, grants: [] }
  const progress = vi.spyOn(activityAPI, 'progress').mockResolvedValueOnce({ ...pending, can_unlock: false }).mockResolvedValue(pending)
  const claim = vi.spyOn(activityAPI, 'unlock').mockResolvedValue({ ...pending, state: 'review', can_unlock: false })
  const wrapper = mount(Activities, { global })
  try {
    await flushPromises()
    await wrapper.get('.detail-link').trigger('click')
    await vi.waitFor(() => expect(wrapper.get('[role=dialog]').text()).toContain('待验证'))
    expect(wrapper.text()).not.toContain('申请人工核验')
    const hidden = vi.spyOn(document, 'hidden', 'get').mockReturnValue(true)
    document.dispatchEvent(new Event('visibilitychange'))
    expect(progress).toHaveBeenCalledTimes(1)
    hidden.mockReturnValue(false)
    document.dispatchEvent(new Event('visibilitychange'))
    await flushPromises()
    const button = wrapper.get('[role=dialog]').findAll('button').find(b => b.text() === '申请人工核验')!
    expect(button.attributes('disabled')).toBeUndefined()
    let resolve!: (value: ActivityProgress) => void
    progress.mockImplementationOnce(() => new Promise(r => { resolve = r }))
    document.dispatchEvent(new Event('visibilitychange'))
    await flushPromises()
    await button.trigger('click')
    await flushPromises()
    expect(claim).toHaveBeenCalledOnce()
    resolve(pending)
    await flushPromises()
    expect(wrapper.get('[role=dialog]').text()).toContain('人工复核中')
  } finally { wrapper.unmount() }
})

async function acknowledge() {
  const compliance = useAdminComplianceStore()
  vi.spyOn(adminComplianceAPI, 'accept').mockResolvedValue({ ...compliance.status!, required: false })
  await compliance.accept('test')
  await flushPromises()
}

it('waits for admin acknowledgement and opens the activity list once without a manual refresh', async () => {
  const compliance = useAdminComplianceStore()
  compliance.requireAcknowledgement()
  const wrapper = mount(Admin, { global })
  await flushPromises()
  expect(activityAPI.admin).not.toHaveBeenCalled()
  expect(getAll).not.toHaveBeenCalled()
  expect(wrapper.text()).not.toContain(activities.noCampaigns)
  expect(wrapper.find('[role=alert]').exists()).toBe(false)
  vi.spyOn(adminComplianceAPI, 'accept').mockRejectedValueOnce(new Error('failed'))
  await expect(compliance.accept('test')).rejects.toThrow('failed')
  await flushPromises()
  expect(activityAPI.admin).not.toHaveBeenCalled()
  await acknowledge()
  expect(activityAPI.admin).toHaveBeenCalledOnce()
  expect(getAll).toHaveBeenCalledOnce()
  expect(wrapper.text()).toContain(item.title)
  expect(wrapper.find('[role=alert]').exists()).toBe(false)
  wrapper.unmount()
})

it('recovers from a compliance challenge during a read, but never loads on logout', async () => {
  const compliance = useAdminComplianceStore()
  vi.mocked(getAll).mockImplementationOnce(async () => {
    compliance.requireAcknowledgement()
    throw { status: 423, code: 'ADMIN_COMPLIANCE_ACK_REQUIRED' }
  })
  const wrapper = mount(Admin, { global })
  await flushPromises()
  expect(wrapper.find('[role=alert]').exists()).toBe(false)
  await acknowledge()
  expect(getAll).toHaveBeenCalledTimes(2)
  expect(wrapper.text()).toContain(item.title)
  compliance.requireAcknowledgement()
  await flushPromises()
  compliance.reset()
  await flushPromises()
  expect(activityAPI.admin).toHaveBeenCalledTimes(2)
  wrapper.unmount()
})

it('keeps a manual retry for unrelated errors while loading activities', async () => {
  vi.mocked(activityAPI.admin).mockRejectedValueOnce(new Error('network'))
  const wrapper = mount(Admin, { global })
  await flushPromises()
  expect(wrapper.get('[role=alert]').text()).toContain(activities.loadError)
  await wrapper.findAll('button').find(b => b.text() === activities.refresh)!.trigger('click')
  await flushPromises()
  expect(activityAPI.admin).toHaveBeenCalledTimes(2)
  expect(wrapper.text()).toContain(item.title)
  expect(wrapper.find('[role=alert]').exists()).toBe(false)
  wrapper.unmount()
})

it('preserves the draft and never replays a blocked save after acknowledgement', async () => {
  const change = vi.spyOn(activityAPI, 'change').mockImplementationOnce(async () => {
    useAdminComplianceStore().requireAcknowledgement()
    throw { status: 423, code: 'ADMIN_COMPLIANCE_ACK_REQUIRED' }
  })
  const wrapper = mount(Admin, { global })
  await flushPromises()
  await wrapper.findAll('button').find(b => b.text() === activities.create)!.trigger('click')
  await wrapper.get('input[maxlength="60"]').setValue('未提交的活动')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  await acknowledge()
  expect(change).toHaveBeenCalledOnce()
  expect(activityAPI.admin).toHaveBeenCalledOnce()
  expect(wrapper.get<HTMLInputElement>('input[maxlength="60"]').element.value).toBe('未提交的活动')
  wrapper.unmount()
})

it('uses the current invitation cap and the cache rate for a qualified theoretical limit', async () => {
  const config = { ...item, metering: { ...baseRates, cache_read: 5000 }, rules: {
    ...item.rules, inviter: [{ tokens: 500_000_000, hours: 72 }]
  } }
  const wrapper = mount(ActivityCard, { props: { item: config }, global })
  expect(wrapper.get('.headline').text()).toBe('邀请好友，共领 5.1 亿 Token')
  expect(wrapper.text()).toContain('首邀成功，你领 5 亿，好友领 1000 万')
  expect(wrapper.text()).toContain('个人累计最高领 5 亿 Token')
  expect(wrapper.text()).not.toContain('缓存')
  await wrapper.setProps({ mode: 'member' })
  expect(wrapper.text()).not.toContain('缓存')
  await wrapper.setProps({ item: draft, mode: 'discover' })
  expect(wrapper.get('.headline').text()).toBe('邀请好友，共领 2000 万 Token')
  await wrapper.setProps({ item: { ...draft, rules: { ...draft.rules, inviter: [] } } })
  expect(wrapper.find('.headline').exists()).toBe(false)
  wrapper.unmount()
  const rules = mount(RewardRules, { props: { item: config }, global })
  expect(rules.text()).toContain('缓存读取享五折，全为缓存读取时理论最高可用 10 亿 Token')
  const copy = copySettings(config)
  if (!copy.metering || !('cache_read' in copy.metering)) throw new Error('expected weighted rates')
  copy.metering.cache_read = 8000
  expect(config.metering.cache_read).toBe(5000)
  await rules.setProps({ item: { ...config, ...copy } })
  expect(rules.text()).toContain('6.25 亿 Token')
  await rules.setProps({ item: { ...config, metering: { ...config.metering, input: 4000 } } })
  expect(rules.text()).not.toContain('理论最高')
  await rules.setProps({ item })
  expect(rules.text()).not.toContain('五折')
  rules.unmount()
})

it('keeps the first pair, personal cap and model list in sync across the card, PNG and clipboard', async () => {
  const newcomer = { tokens: 50_000_000, hours: 24 }
  const inviter = Array.from({ length: 15 }, (_, i) => ({
    tokens: (i === 14 ? 200 : i % 5 === 4 ? 100 : 50) * 1e6, hours: 72
  }))
  const campaign = { ...item, budget: 100_000_000_000, rules: { newcomer, inviter },
    title: '元旦算力盛典 · GPT Sol 系列', description: '支持 GPT-6.2 Sol、GPT-6.1 Sol、GPT-6 Sol。首邀成功，双方各领 5000 万 Token！',
    metering_changed_at: now, metering: { cache_tiers: [{ threshold: 9000, rate: 10000 }], below_rate: 50000 } }
  const code = 'ABC123456789'
  const render = vi.spyOn(poster, 'renderPoster').mockRejectedValue(new Error('no canvas'))
  const writeText = vi.fn()
  vi.stubGlobal('navigator', { clipboard: { writeText } })
  try {
    const share = mount(InvitationShare, { global, props: { item: campaign, code } })
    const card = mount(ActivityCard, { global, props: { item: campaign } })
    const { headline, split, cap, models, pool, terms, url } = render.mock.calls[0][0]
    expect(headline).toBe('邀请好友，共领 1 亿 Token')
    expect(split).toBe('首邀成功，你领 5000 万，好友领 5000 万')
    expect(cap).toBe('成功邀请 15 人，个人累计最高领 10 亿 Token')
    expect(models).toBe('GPT-6.2 Sol · GPT-6.1 Sol · GPT-6 Sol')
    expect(terms).toContain('24 小时')
    expect(url).toBe(inviteURL(item.id, code))
    expect(card.get('.headline').text()).toBe(headline)
    expect(card.text()).not.toMatch(/扣量|缓存|×5/)
    expect(JSON.stringify(render.mock.calls[0][0])).not.toMatch(/扣量|缓存|×5/)
    await share.findAll('button').find(b => b.text() === activities.copyText)!.trigger('click')
    const text = writeText.mock.calls[0][0]
    expect(text.split('\n')).toEqual(['🎁 ' + headline, split, cap, campaign.title, models, pool, terms, '2027-01-08 00:00 截止（北京时间）', url])
    expect(text).not.toMatch(/扣量|缓存|×5/)
    card.unmount()
    share.unmount()
  } finally { vi.unstubAllGlobals() }
  const english = mount(ActivityCard, { props: { item: campaign }, global: {
    plugins: [createI18n({ legacy: false, locale: 'en', messages: { en: { activities: en } } })]
  } })
  expect(english.get('.headline').text()).toContain('100M tokens')
  expect(english.get('.cap').text()).toContain('1B tokens')
  english.unmount()
})

it('previews invitation-only edits without a live code and shares saved copy with the real link', async () => {
  const campaign = { ...item, invitation: { title: '旧标题', models: '原副标题' } }
  vi.mocked(activityAPI.admin).mockResolvedValue({ items: [campaign], now })
  const change = vi.spyOn(activityAPI, 'change').mockResolvedValue(campaign)
  const render = vi.spyOn(poster, 'renderPoster').mockRejectedValue(new Error('no canvas'))
  const wrapper = mount(Admin, { global })
  await flushPromises()
  await wrapper.findAll('button').find(b => b.text() === activities.adjust)!.trigger('click')
  await wrapper.findAll('button').find(b => b.text() === activities.letter.edit)!.trigger('click')
  await wrapper.get('[data-letter=title]').setValue('新年礼遇')
  await wrapper.get('[data-letter=models]').setValue('')
  await wrapper.get('[data-letter=headline]').setValue('送好友一份新年礼物')
  expect(render.mock.calls.at(-1)?.[0]).toMatchObject({ title: '新年礼遇', models: '', headline: '送好友一份新年礼物', url: '' })
  expect(wrapper.text()).not.toContain(activities.copyLink)
  expect(campaign.invitation.title).toBe('旧标题')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  const saved = change.mock.calls[0][3]!
  expect(saved.invitation).toEqual({ title: '新年礼遇', headline: '送好友一份新年礼物' })
  expect(saved.title).toBe(item.title)
  expect(saved.rules).toEqual(item.rules)
  wrapper.unmount()
  const code = 'ABC123456789'
  const share = mount(InvitationShare, { global, props: { item: { ...item, ...saved }, code } })
  expect(render.mock.calls.at(-1)?.[0]).toMatchObject({ title: '新年礼遇', url: inviteURL(item.id, code) })
  expect(share.text()).toContain('送好友一份新年礼物')
  expect(share.text()).toContain('新年礼遇')
  expect(share.text()).toContain('24 小时')
  share.unmount()
})

it('adjusts a published threshold in place without mutating the previous snapshot', async () => {
  const config = { ...item, metering: { cache_threshold: 8000, below_rate: 20000, hit_rate: 10000 },
    rules: { ...item.rules, inviter: [{ tokens: 1_000_000_000, hours: 72 }] } }
  vi.mocked(activityAPI.admin).mockResolvedValue({ items: [config], template: copySettings(config), now })
  const change = vi.spyOn(activityAPI, 'change').mockResolvedValue(draft)
  const wrapper = mount(Admin, { global })
  await flushPromises()
  await wrapper.findAll('button').find(b => b.text() === activities.adjust)!.trigger('click')
  expect(wrapper.get('[data-rate="cache_threshold"]').element.closest('fieldset')?.disabled).toBe(false)
  expect(wrapper.text()).toContain('新请求使用新规则')
  expect(wrapper.text()).toContain('个人累计最高领 10 亿 Token')
  expect(wrapper.text()).toContain('单次缓存命中率 ≥ 80% 扣 1 倍，否则扣 2 倍')
  expect(wrapper.text()).not.toContain('理论最高')
  const field = (name: string) => wrapper.get<HTMLInputElement>(`[data-rate="${name}"]`)
  await field('cache_threshold').setValue('101')
  expect(field('cache_threshold').element.validity.valid).toBe(false)
  await field('cache_threshold').setValue('75.25')
  await field('below_rate').setValue('1.5')
  await field('hit_rate').setValue('0.75')
  expect(wrapper.text()).toContain('达标扣 7,500，未达标扣 15,000')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect(change).toHaveBeenCalledWith(item.id, item.revision, 'save', expect.anything())
  expect(change.mock.calls[0][3]?.metering).toEqual({ cache_threshold: 7525, below_rate: 15000, hit_rate: 7500 })
  expect(config.metering.cache_threshold).toBe(8000)
  wrapper.unmount()
})

it('previews and saves weighted rates on a published campaign', async () => {
  const config = { ...item, metering: { ...baseRates, cache_read: 5000 } }
  vi.mocked(activityAPI.admin).mockResolvedValue({ items: [config], template: copySettings(config), now })
  const change = vi.spyOn(activityAPI, 'change').mockResolvedValue(draft)
  const wrapper = mount(Admin, { global })
  await flushPromises()
  await wrapper.findAll('button').find(b => b.text() === activities.adjust)!.trigger('click')
  expect(wrapper.get('[data-rate="cache_read"]').element.closest('fieldset')?.disabled).toBe(false)
  expect(wrapper.text()).toContain('新请求使用新规则')
  expect(wrapper.text()).toContain('福利扣除 52,000 Token')
  const rate = wrapper.get<HTMLInputElement>('[data-rate="cache_read"]')
  await rate.setValue('0')
  expect(rate.element.value).toBe('0')
  expect(rate.element.validity.valid).toBe(false)
  await rate.setValue('0.75')
  expect(wrapper.text()).toContain('福利扣除 72,000 Token')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect(change.mock.calls[0][3]?.metering).toMatchObject({ cache_read: 7500 })
  expect(config.metering.cache_read).toBe(5000)
  wrapper.unmount()
})

const pack = {
  campaign_id: 11, user_id: 31, group_id: 21, title: '节日活动', group_name: '本期分组',
  state: 'active' as const, granted: 1000000, usable: 620000, used: 100000, held: 20000, frozen: 180000,
  expiring: 100000, next_expiry: item.ends_at, metering: { ...baseRates, cache_read: 5000 },
  keys: [{ id: 19, name: '专属测试' }]
}
it('lists lot accounting, original keys and a visible-only create action for the member', async () => {
  const create = vi.spyOn(activityAPI, 'createKey').mockResolvedValue({ id: 22 })
  const wrapper = mount(BenefitSubscription, { props: { item: pack }, global })
  expect(wrapper.text()).toContain('最近一笔 100,000 Token')
  expect(wrapper.text()).toContain('过期或撤销 80,000')
  expect(wrapper.text()).toContain('冻结 180,000')
  expect(wrapper.text()).toContain('预占 20,000')
  expect(wrapper.text()).toContain('专属测试')
  expect(wrapper.text()).not.toContain('$')
  await wrapper.get('[data-testid="create-activity-key"]').trigger('click')
  await flushPromises()
  expect(create).toHaveBeenCalledWith(11, expect.any(String), { visible_only: true })
  expect(wrapper.emitted('created')).toHaveLength(1)
  await wrapper.setProps({ item: { ...pack, keys: [...pack.keys, { id: 22, name: '刚创建的密钥' }] } })
  expect(wrapper.text()).toContain('Key #22')
  expect(wrapper.text()).toContain('刚创建的密钥')
  wrapper.unmount()
})

it('keeps campaign rows out of ordinary subscription mutations and filters by owner/group/campaign', async () => {
  const list = vi.spyOn(activityAPI, 'adminBenefits').mockResolvedValue({ items: [pack], total: 1 })
  const wrapper = mount(AdminBenefitList, { global })
  await flushPromises()
  const filters = wrapper.findAll('form input')
  await filters[0].setValue('31')
  await filters[1].setValue('11')
  await filters[2].setValue('21')
  await wrapper.get('form select').setValue('active')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect(list).toHaveBeenLastCalledWith({ user_id: 31, group_id: 21, campaign_id: 11, page: 1, state: 'active' })
  expect(wrapper.get('article').text()).toContain('发放与风控')
  expect(wrapper.get('article').find('button').exists()).toBe(false)
  wrapper.unmount()
})

it('shows both actual and debited token totals only in linked group details', async () => {
  vi.spyOn(activityAPI, 'benefitGroups').mockResolvedValue([{ ...pack, used: 52000, holders: 3, issued: 50000000, logged_tokens: 92000, estimated_cost_usd: 0.06, site_credits: 12.34, cache_hit: 0.857 }])
  const wrapper = mount(BenefitGroupDialog, { props: { group: { id: 21, name: '活动组' } }, global })
  await flushPromises()
  expect(wrapper.text()).toContain('92,000')
  expect(wrapper.text()).toContain('52,000')
  expect(wrapper.text()).toContain('缓存读取享五折')
  expect(wrapper.text()).toContain('0.06')
  expect(wrapper.text()).toContain('12.34')
  expect(wrapper.text()).toContain('85.7%')
  wrapper.unmount()
})

it('shows the four milestones and separates bonus steps from the regular reward', () => {
  const steps = Array.from({ length: 40 }, (_, i) => ({
    tokens: ([20, 20, 20, 30, 30, 40, 40, 40, 40, 60][i] ?? ((i + 1) % 10 === 0 ? 40 : 20)) * 1_000_000,
    hours: [24, 32, 40, 48, 54, 60, 66][i] ?? 72
  }))
  expect(milestones(steps).map(p => [p.to, p.sum / 1e6])).toEqual([[10, 340], [20, 560], [30, 780], [40, 1000]])
  expect(rewardBands(steps).slice(-2).map(p => [p.from, p.to])).toEqual([[31, 39], [40, 40]])
})

it('edits a long invitation ladder by range without changing published rewards or enabling the daily cap', async () => {
  const config = copySettings(item)
  config.rules.inviter = Array.from({ length: 48 }, (_, i) => ({
    tokens: i === 7 ? 30_000_000 : 10_000_000, hours: Math.min(72, (i + 1) * 9)
  }))
  const steps = config.rules.inviter
  expect(milestones(steps).map(p => [p.to, p.sum])).toEqual([[8, 100_000_000], [48, 500_000_000]])
  expect(rewardBands(steps)).toHaveLength(9)
  expect(rewardBands(steps)[8]).toMatchObject({ from: 9, to: 48, first: 110_000_000, sum: 500_000_000 })
  expect(copySettings({ ...config, daily_budget: 100_000_000 }).daily_budget).toBe(100_000_000)
  vi.mocked(activityAPI.admin).mockResolvedValue({ items: [item], template: config, now })
  const change = vi.spyOn(activityAPI, 'change').mockResolvedValue(draft)
  const wrapper = mount(Admin, { global })
  await flushPromises()
  await wrapper.findAll('button').find(b => b.text() === activities.create)!.trigger('click')
  expect(wrapper.text()).toContain('48 人累计 5 亿')
  await wrapper.findAll('button').find(b => b.text() === activities.batch)!.trigger('click')
  const inputs = wrapper.findAll<HTMLInputElement>('[role=dialog] input')
  expect(inputs.map(el => el.element.value)).toEqual(['9', '48', '10000000', '72'])
  await inputs[2].setValue('5000000')
  await wrapper.get('[role=dialog] form').trigger('submit')
  expect(wrapper.text()).toContain('48 人累计 3 亿')
  await wrapper.get('form').trigger('submit')
  const saved = change.mock.calls[0][3] as ActivityConfig
  expect(saved.daily_budget).toBeUndefined()
  expect(saved.rules.inviter[7].tokens).toBe(30_000_000)
  expect(saved.rules.inviter[8].tokens).toBe(5_000_000)
  expect(saved.rules.inviter[47].tokens).toBe(5_000_000)
  expect(steps[8].tokens).toBe(10_000_000)
  wrapper.unmount()
})

it('duplicates as a fresh draft, separates settings and filters ineligible groups', async () => {
  const change = vi.spyOn(activityAPI, 'change').mockResolvedValue(draft)
  const wrapper = mount(Admin, { global })
  await flushPromises()
  await wrapper.findAll('button').find(b => b.text() === '复制')!.trigger('click')
  expect(wrapper.text()).not.toContain('组合线路')
  await wrapper.get('.step-row input').setValue('5000000')
  expect(item.rules.inviter[0].tokens).toBe(10_000_000)
  await wrapper.get('form').trigger('submit')
  expect(change).toHaveBeenCalledWith(0, 0, 'save', expect.objectContaining({ title: item.title }))
  const cfg = change.mock.calls[0][3] as ActivityConfig
  expect(cfg).not.toHaveProperty('issued')
  expect(cfg).not.toHaveProperty('revision')
  expect(cfg.rules.inviter[0].tokens).toBe(5_000_000)
  wrapper.unmount()
})

it('allows full preview changes until the scheduled start and displays new rates to members', async () => {
  const upcoming = { ...item, starts_at: '2027-01-04T00:00:00Z', claim_aliyun: true, preview_user_id: 2 }
  vi.mocked(activityAPI.admin).mockResolvedValue({ items: [upcoming], now })
  const wrapper = mount(Admin, { global })
  await flushPromises()
  await wrapper.findAll('button').find(b => b.text() === activities.adjust)!.trigger('click')
  expect(wrapper.get('input[type=datetime-local]').attributes('disabled')).toBeUndefined()
  expect(wrapper.get('[data-testid=claim-aliyun]').attributes('disabled')).toBeUndefined()
  expect(wrapper.text()).toContain(activities.batch)
  expect(wrapper.text()).not.toContain(activities.publish)
  expect(wrapper.text()).toContain(activities.save)
  wrapper.unmount()
  const card = mount(RewardRules, { global, props: { item: { ...item, metering_changed_at: now, metering: { cache_threshold: 9500, below_rate: 20000, hit_rate: 10000 } } } })
  expect(card.text()).toContain('仅适用于新请求')
  expect(card.text()).toContain('95%')
  card.unmount()
})

it('locks started reward amounts, submits the revision and keeps edits on a conflict', async () => {
  const change = vi.spyOn(activityAPI, 'change').mockRejectedValue({ reason: 'ACTIVITY_STALE' })
  const wrapper = mount(Admin, { global })
  await flushPromises()
  await wrapper.findAll('button').find(b => b.text() === activities.adjust)!.trigger('click')
  expect(wrapper.get('input[maxlength="60"]').attributes('disabled')).toBeUndefined()
  expect(wrapper.get('[data-testid=claim-aliyun]').attributes('disabled')).toBeDefined()
  expect(wrapper.text()).not.toContain(activities.batch)
  expect(wrapper.findAll('input[type="datetime-local"]')[0].attributes('disabled')).toBeDefined()
  expect(wrapper.findAll('input[type="datetime-local"]')[1].attributes('disabled')).toBeUndefined()
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect(change).toHaveBeenCalledWith(11, 3, 'save', copySettings(item))
  expect(wrapper.get('[role="alert"]').text()).toContain('刷新')
  expect(wrapper.find('form').exists()).toBe(true)
  wrapper.unmount()
})

it('requires confirmation before publishing and can pause a live activity', async () => {
  const change = vi.spyOn(activityAPI, 'change').mockResolvedValue({ ...draft, state: 'published', hidden: false, phase: 'active' })
  const wrapper = mount(Admin, { global })
  await flushPromises()
  await wrapper.findAll('button').find(b => b.text() === '编辑与发布')!.trigger('click')
  await wrapper.findAll('button').find(b => b.text() === '发布活动')!.trigger('click')
  expect(change).not.toHaveBeenCalled()
  await wrapper.get('[role="dialog"] .btn-primary').trigger('click')
  await flushPromises()
  expect(change).toHaveBeenCalledWith(12, 3, 'publish', copySettings(draft))
  await wrapper.findAll('button').find(b => b.text() === '暂停')!.trigger('click')
  await flushPromises()
  expect(change).toHaveBeenLastCalledWith(12, 3, 'pause', undefined)
  wrapper.unmount()
})

it('previews a draft in private and publishes it hidden in a single write', async () => {
  vi.spyOn(authAPI, 'getPublicSettings').mockResolvedValue({ turnstile_enabled: false } as Awaited<ReturnType<typeof authAPI.getPublicSettings>>)
  const change = vi.spyOn(activityAPI, 'change').mockResolvedValue({ ...draft, state: 'published', phase: 'active' })
  const wrapper = mount(Admin, { global })
  await flushPromises()
  const row = wrapper.findAll('article')[1]
  expect(row.text()).toContain(activities.onlyAdmin)
  expect(row.text()).not.toContain(activities.show)
  await row.findAll('button').find(b => b.text() === activities.preview)!.trigger('click')
  expect(wrapper.get('[role=dialog] .invitation').text()).toContain(draft.title)
  expect(wrapper.get('[role=dialog]').text()).toContain(draft.group_name)
  expect(change).not.toHaveBeenCalled()
  wrapper.unmount()
  const editor = mount(Admin, { global })
  await flushPromises()
  await editor.findAll('button').find(b => b.text() === activities.editPublish)!.trigger('click')
  await editor.findAll('button').find(b => b.text() === activities.publish)!.trigger('click')
  await flushPromises()
  const dialog = editor.get('[role=dialog]')
  expect(dialog.text()).toContain(activities.captchaStatus.manual)
  await dialog.findAll('input[type=radio]')[1].setValue()
  expect(dialog.text()).toContain(activities.hiddenHint)
  await dialog.get('.btn-primary').trigger('click')
  await flushPromises()
  expect(change).toHaveBeenCalledOnce()
  expect(change).toHaveBeenCalledWith(draft.id, draft.revision, 'publish_hidden', copySettings(draft))
  expect(editor.findAll('article')[0].text()).toContain(activities.hidden)
  editor.unmount()
})

it.each([
  { turnstile_enabled: true, turnstile_site_key: ' ' },
  { tencent_captcha_enabled: true },
  { aliyun_captcha_enabled: true, aliyun_captcha_prefix: 'prefix' },
  { turnstile_enabled: true, turnstile_site_key: 'site', tencent_captcha_enabled: true, tencent_captcha_app_id: 'app' }
])('warns when the existing CAPTCHA cannot render or has conflicting providers (%#)', async settings => {
  vi.spyOn(authAPI, 'getPublicSettings').mockResolvedValue(settings as Awaited<ReturnType<typeof authAPI.getPublicSettings>>)
  const wrapper = mount(ActivityCaptchaStatus, { global })
  await flushPromises()
  expect(wrapper.text()).toContain(activities.captchaStatus.unknown)
  expect(wrapper.text()).toContain(activities.captchaStatus.path)
  expect(wrapper.text()).not.toContain(activities.captchaStatus.manual)
  wrapper.unmount()
})

it('confirms visibility independently of the schedule and pause state', async () => {
  const check = vi.spyOn(authAPI, 'getPublicSettings').mockResolvedValue({ turnstile_enabled: true, turnstile_site_key: 'site' } as Awaited<ReturnType<typeof authAPI.getPublicSettings>>)
  const change = vi.spyOn(activityAPI, 'change')
    .mockResolvedValueOnce({ ...item, hidden: true, revision: 4 })
    .mockResolvedValueOnce({ ...item, hidden: false, revision: 5 })
  const wrapper = mount(Admin, { global })
  await flushPromises()
  for (const [label, action, revision] of [[activities.hide, 'hide', 3], [activities.show, 'show', 4]] as const) {
    await wrapper.findAll('button').find(b => b.text() === label)!.trigger('click')
    await flushPromises()
    if (action === 'hide') expect(check).not.toHaveBeenCalled()
    if (action === 'show') expect(wrapper.get('[role=dialog]').text()).toContain('Turnstile')
    expect(wrapper.get('[role=dialog]').text()).toContain(item.title)
    await wrapper.get('[role=dialog] .btn-primary').trigger('click')
    await flushPromises()
    expect(change).toHaveBeenLastCalledWith(item.id, revision, action, undefined)
    expect(wrapper.findAll('article')[0].text()).toContain(activities.phase.active)
  }
  expect(change).toHaveBeenCalledTimes(2)
  wrapper.unmount()
})

it('previews the new deadline, rejects backdating and requires confirmation to end early', async () => {
  const end = '2027-01-04T04:30:00.000Z'
  const change = vi.spyOn(activityAPI, 'change')
    .mockResolvedValueOnce({ ...item, ends_at: end, revision: 4 })
    .mockResolvedValueOnce({ ...item, ends_at: now, phase: 'ended', revision: 5 })
  const wrapper = mount(Admin, { global })
  await flushPromises()
  const begin = () => wrapper.findAll('button').find(b => b.text() === activities.endEarly)!.trigger('click')
  await begin()
  const dialog = wrapper.get('[role=dialog]')
  const date = dialog.get('input[type=datetime-local]')
  const confirm = dialog.get('.btn-danger')
  for (const dateTime of ['2027-01-02T08:00', '2027-01-08T00:00', '2027-01-08T10:00']) {
    await date.setValue(dateTime)
    expect(confirm.attributes('disabled')).toBeDefined()
    expect(dialog.get('[role=alert]').text()).toContain(activities.invalidEnd)
  }
  await date.setValue('2027-01-04T12:30')
  expect(dialog.text()).toContain('2027-01-06 12:30')
  expect(change).not.toHaveBeenCalled()
  await confirm.trigger('click')
  await flushPromises()
  expect(change).toHaveBeenCalledWith(item.id, 3, 'shorten', { ...copySettings(item), ends_at: end })
  await begin()
  await wrapper.get('[role=dialog] .btn-secondary').trigger('click')
  expect(change).toHaveBeenCalledOnce()
  await begin()
  await wrapper.findAll('[role=dialog] input[type=radio]')[1].setValue()
  expect(wrapper.get('.btn-danger').text()).toBe(activities.confirmNow)
  await wrapper.get('.btn-danger').trigger('click')
  await flushPromises()
  expect(change).toHaveBeenLastCalledWith(item.id, 4, 'end_now', undefined)
  expect(wrapper.findAll('article')[0].text()).toContain(activities.phase.ended)
  expect(wrapper.findAll('article')[0].text()).not.toContain(activities.endEarly)
  wrapper.unmount()
})

it('ignores malformed activity fields and builds an independent public invitation', () => {
  expect(activityInvite('1', '123456abcdef')).toEqual({ activity_id: 1, activity_code: '123456ABCDEF' })
  for (const id of [-1, [], ['12'], {}, '1.0', '1e2', null, '9007199254740993']) expect(activityInvite(id, '123456abcdef')).toBeUndefined()
  expect(activityInvite('1', 'NOT-A-CODE')).toBeUndefined()
  const url = new URL(inviteURL(7, '123456ABCDEF'))
  expect(url.pathname).toBe('/invite/7/123456ABCDEF')
  expect(url.search).toBe('')
})

it('requires a written exception before the admin can approve a duplicated device', async () => {
  const report: ActivityReport = {
    total: 1, metrics: { registrations: 1, converted: 0, in_review: 1, frozen: 0, members: 2, rejected: 0, available: 30, budget: 50, used: 0, held: 0, reserved: 20, issued: 0, oldest_review: now, risks: [],
      requests: 2, logged_tokens: 40, zero_token_requests: 1, estimated_cost_usd: 0.008, price_fallbacks: 1 },
    members: [{ user_id: 3, inviter_id: 2, state: 'review', risk: 'duplicate_device', method: '', joined_at: now, applied_at: now, verified_at: null, ordinal: null, same_network: 0, same_device: 1, grants: [] }],
    reviews: []
  }
  vi.spyOn(activityAPI, 'report').mockResolvedValue(report)
  const decide = vi.spyOn(activityAPI, 'decide').mockResolvedValue({} as Awaited<ReturnType<typeof activityAPI.decide>>)
  const wrapper = mount(Admin, { global })
  await flushPromises()
  await wrapper.findAll('button').find(b => b.text() === '发放与风控')!.trigger('click')
  await flushPromises()
  expect(wrapper.text()).toContain('与其他新人同设备')
  await wrapper.findAll('button').find(b => b.text() === '通过')!.trigger('click')
  const dialog = wrapper.get('[role=dialog]')
  expect(dialog.text()).toContain('破例')
  await dialog.get('textarea').setValue(' ')
  await dialog.get('form').trigger('submit')
  expect(decide).not.toHaveBeenCalled()
  await dialog.get('textarea').setValue('已核验使用人')
  decide.mockImplementationOnce(async () => {
    useAdminComplianceStore().requireAcknowledgement()
    throw { status: 423, code: 'ADMIN_COMPLIANCE_ACK_REQUIRED' }
  })
  await dialog.get('form').trigger('submit')
  await flushPromises()
  await acknowledge()
  expect(decide).toHaveBeenCalledOnce()
  expect(activityAPI.admin).toHaveBeenCalledOnce()
  expect(activityAPI.report).toHaveBeenCalledOnce()
  expect(dialog.get<HTMLTextAreaElement>('textarea').element.value).toBe('已核验使用人')
  await dialog.get('form').trigger('submit')
  await flushPromises()
  expect(decide).toHaveBeenCalledTimes(2)
  expect(decide).toHaveBeenCalledWith(11, expect.objectContaining({ user_id: 3, decision: 'approve', reason: '已核验使用人' }))
  expect(wrapper.text()).toContain('操作已记录')
  wrapper.unmount()
})

it('distinguishes the newcomer deadline from the extra 48 hours for inviters', async () => {
  const progress: ActivityProgress = { state: 'pending', newcomer: true, invited: 1, pending: 0, deadline: '2027-01-09T16:00:00Z', can_unlock: true, grants: [] }
  const wrapper = mount(RewardProgress, { props: { item, progress }, global })
  await flushPromises()
  expect(wrapper.text()).toContain('请在 2027-01-08 00:00（北京时间）前申请新人奖')
  expect(wrapper.text()).toContain('邀请奖励申请截止至 2027-01-10 00:00')
  await wrapper.setProps({ item: { ...item, phase: 'ended' } })
  expect(wrapper.text()).toContain('新人奖申请已截止')
  expect(wrapper.text()).toContain('申请人工核验')
  await wrapper.setProps({ progress: { ...progress, newcomer: false } })
  expect(wrapper.text()).not.toContain('新人奖')
  wrapper.unmount()
})

it('creates a group key once, reuses the retry ID and links to the existing keys page', async () => {
  const create = vi.spyOn(activityAPI, 'createKey').mockRejectedValueOnce({ message: '稍后重试' }).mockResolvedValue({ id: 21 })
  const grant = { id: 9, kind: 'newcomer', tokens: 10_000_000, hours: 24, used: 0, held: 0, state: 'active', granted_at: now, expires_at: item.ends_at } as const
  const progress: ActivityProgress = { state: 'approved', newcomer: true, invited: 0, pending: 0, deadline: item.ends_at, can_unlock: false, grants: [grant] }
  const wrapper = mount(RewardProgress, { props: { item, progress }, global })
  const selector = '[data-testid="create-activity-key"]'
  expect(wrapper.text()).toContain('不扣余额或订阅')
  await wrapper.get(selector).trigger('click')
  await flushPromises()
  expect(wrapper.get('[role="alert"]').text()).toContain('稍后重试')
  await Promise.all([wrapper.get(selector).trigger('click'), wrapper.get(selector).trigger('click')])
  await flushPromises()
  expect(create).toHaveBeenCalledTimes(2)
  expect(create.mock.calls[0][0]).toBe(item.id)
  expect(create.mock.calls[1]).toEqual(create.mock.calls[0])
  expect(wrapper.get('a').attributes('href')).toBe('/keys')
  expect(wrapper.find(selector).exists()).toBe(false)
  await wrapper.setProps({ progress: { ...progress, key_count: 1 } })
  expect(wrapper.text()).toContain('本期已创建 1 把 Key')
  expect(wrapper.get(selector).text()).toContain('再创建一把')
  await wrapper.get(selector).trigger('click')
  await flushPromises()
  expect(create.mock.calls[2][1]).not.toBe(create.mock.calls[1][1])
  wrapper.unmount()
  for (const state of ['waiting', 'frozen', 'expired', 'spent', 'revoked', 'lapsed'] as const) {
    const inactive = mount(RewardProgress, { props: { item, progress: { ...progress, grants: [{ ...grant, state }] } }, global })
    expect(inactive.find(selector).exists()).toBe(false)
    inactive.unmount()
  }
})

it('requires an Aliyun proof for claims while ordinary verification stays disabled', async () => {
  const progress: ActivityProgress = { claim_aliyun: true, state: 'pending', newcomer: true, invited: 0, pending: 0, deadline: item.ends_at, can_unlock: true, grants: [] }
  const unlock = vi.spyOn(activityAPI, 'unlock').mockResolvedValue({ ...progress, state: 'approved', can_unlock: false })
  const missing = mount(RewardProgress, { props: { item, progress }, global })
  await flushPromises()
  expect(missing.text()).not.toContain('申请人工核验')
  expect(missing.get('button').attributes('disabled')).toBeDefined()
  missing.unmount()
  claimSettings.prefix = 'prefix'
  let sdk!: Parameters<NonNullable<typeof window.initAliyunCaptcha>>[0]
  window.initAliyunCaptcha = options => { sdk = options }
  const wrapper = mount(RewardProgress, { props: { item, progress }, global, attachTo: document.body })
  try {
    await flushPromises()
    expect(wrapper.findAll('button').filter(b => b.isVisible()).map(b => b.text())).toEqual([activities.unlock])
    expect((await sdk.captchaVerifyCallback('unsolicited')).captchaResult).toBe(false)
    expect(unlock).not.toHaveBeenCalled()
    const claim = wrapper.get('button.btn-primary')
    unlock.mockRejectedValueOnce({ reason: 'ALIYUN_CAPTCHA_VERIFICATION_FAILED' })
    await claim.trigger('click')
    await claim.trigger('click')
    await flushPromises()
    const first = sdk.captchaVerifyCallback('first')
    expect((await sdk.captchaVerifyCallback('duplicate')).captchaResult).toBe(false)
    expect((await first).captchaResult).toBe(false)
    expect(wrapper.get('[role="alert"]').text()).toBe(activities.captchaRejected)
    expect(wrapper.emitted('updated')).toBeUndefined()
    expect(unlock).toHaveBeenCalledTimes(1)
    await claim.trigger('click')
    await flushPromises()
    expect(unlock).toHaveBeenCalledTimes(1)
    expect((await sdk.captchaVerifyCallback('fresh')).captchaResult).toBe(true)
    expect(unlock).toHaveBeenLastCalledWith(item.id, { turnstile_token: 'fresh' })
    expect(wrapper.emitted('updated')).toHaveLength(1)
    expect(copySettings({ ...item, claim_aliyun: true }).claim_aliyun).toBe(true)
  } finally {
    claimSettings.prefix = ''
    wrapper.unmount()
    delete window.initAliyunCaptcha
    delete window.AliyunCaptchaConfig
  }
})

it('surfaces high-volume inviters in the admin report for manual review', async () => {
  const report = { total: 0, members: [], reviews: [], metrics: {
    requests: 0, logged_tokens: 0, zero_token_requests: 0, estimated_cost_usd: null, price_fallbacks: 0, members: 19, rejected: 0, budget: 100, held: 0, oldest_review: null,
    registrations: 18, converted: 12, in_review: 2, frozen: 0, issued: 0, reserved: 0, available: 0, used: 0, risks: []
  }, large_invites: [{ inviter_id: 326, registrations: 18, recent: 11, approved: 12, related: 3, in_review: 2 }] }
  const fetch = vi.spyOn(activityAPI, 'report').mockResolvedValue(report)
  const wrapper = mount(Admin, { global })
  await flushPromises()
  await wrapper.findAll('button').find(b => b.text() === activities.report)!.trigger('click')
  await flushPromises()
  expect(wrapper.text()).toContain(activities.largeInvites)
  await wrapper.findAll('button').find(b => b.text() === '#326')!.trigger('click')
  expect(fetch).toHaveBeenLastCalledWith(item.id, 1, '', 326)
  wrapper.unmount()
})

it('previews and edits five cache tiers without mutating the live campaign', async () => {
  const inviter = Array.from({ length: 15 }, (_, i) => ({
    tokens: (i === 14 ? 200 : i % 5 === 4 ? 100 : 50) * 1e6, hours: 72
  }))
  expect(milestones(inviter).map(s => [s.to, s.sum / 1e6])).toEqual([[2, 100], [5, 300], [10, 600], [15, 1000]])
  const config = { ...item, budget: 100_000_000_000, rules: { ...item.rules, inviter }, metering: {
    cache_tiers: [9000, 8000, 7000, 6000].map((threshold, i) => ({ threshold, rate: (i + 1) * 10000 })), below_rate: 50000
  } }
  vi.mocked(activityAPI.admin).mockResolvedValue({ items: [config], template: copySettings(config), now })
  const change = vi.spyOn(activityAPI, 'change').mockResolvedValue(draft)
  const wrapper = mount(Admin, { global })
  await flushPromises()
  await wrapper.findAll('button').find(b => b.text() === activities.adjust)!.trigger('click')
  expect(wrapper.text()).toContain('≥90% ×1')
  expect(wrapper.text()).toContain('<60% ×5')
  const threshold = wrapper.get<HTMLInputElement>('[data-rate="threshold-1"]')
  await threshold.setValue('90')
  expect(threshold.element.validity.valid).toBe(false)
  await threshold.setValue('82.25')
  await wrapper.get('[data-rate="rate-1"]').setValue('2.5')
  const rewardInputs = wrapper.get('fieldset[tabindex="-1"]').findAll('input')
  expect(rewardInputs[0].element.disabled).toBe(true)
  expect(rewardInputs[2].element.disabled).toBe(true)
  await rewardInputs[1].setValue('48')
  await rewardInputs[3].setValue('56')
  await wrapper.findAll('input[type=datetime-local]')[1].setValue('2027-01-09T00:00')
  const form = wrapper.get<HTMLFormElement>('form').element
  expect(form.checkValidity()).toBe(true)
  form.requestSubmit()
  await flushPromises()
  expect(change.mock.calls[0][3]?.rules.newcomer.hours).toBe(48)
  expect(change.mock.calls[0][3]?.rules.inviter[0].hours).toBe(56)
  expect(change.mock.calls[0][3]?.ends_at).toBe('2027-01-08T16:00:00.000Z')
  await flushPromises()
  expect(change.mock.calls[0][3]?.metering).toMatchObject({ cache_tiers: [
    config.metering.cache_tiers[0], { threshold: 8225, rate: 25000 }, ...config.metering.cache_tiers.slice(2)
  ] })
  expect(config.metering.cache_tiers[1]).toEqual({ threshold: 8000, rate: 20000 })
  wrapper.unmount()
})

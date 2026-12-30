import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createI18n } from 'vue-i18n'
import { claimDailyCheckin, claimMakeupCheckin, getDailyCheckin, getCheckinMonth, getDailyGiftBoxes, openDailyGiftBox, type DailyCheckin } from '@/api/user'
import dashboard from '@/i18n/locales/zh/dashboard'
import common from '@/i18n/locales/zh/common'
import DailyGiftBoxes from '@/components/user/DailyGiftBoxes.vue'
import UserDailyCheckin from '@/views/user/DailyCheckinView.vue'

const refreshUser = vi.hoisted(() => vi.fn().mockResolvedValue({}))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ refreshUser }) }))

vi.mock('@/api/user', () => ({ getDailyCheckin: vi.fn(), claimDailyCheckin: vi.fn(), claimMakeupCheckin: vi.fn(), getCheckinMonth: vi.fn().mockResolvedValue([]), getDailyGiftBoxes: vi.fn(), openDailyGiftBox: vi.fn() }))

const state: DailyCheckin = {
  eligible: true, permanent: true, checked_in: false, streak: 6, reward: 0,
  min_reward: 0.10, max_reward: 0.50, week_bonus: 5.00, next_day: new Date(Date.now() + 86400000).toISOString(),
}
const received = { ...state, checked_in: true, streak: 7, reward: 5.33 }
function render() {
  const i18n = createI18n({ legacy: false, locale: 'zh', messages: { zh: { ...common, ...dashboard } } })
  return mount(UserDailyCheckin, { global: { plugins: [i18n], stubs: { DailyGiftBoxes: true, AppLayout: { template: '<main><slot /></main>' }, teleport: true } } })
}
afterEach(() => { vi.clearAllMocks(); vi.useRealTimers() })

describe('daily check-in', () => {
  const usage = { ...state, today: '2027-01-28', permanent: false, eligible: false, token_target: 100000000,
    makeup_days: ['2027-01-01', '2027-01-28'], today_tokens: 100000000 }
  const makeup = { day: usage.today, reward: 5.33, week_streak: 7, milestones: [] }
  it('allows a deliberate choice of today without recharge after reaching the token target', async () => {
    vi.mocked(getDailyCheckin).mockResolvedValueOnce({ ...usage, today_tokens: 99999999 }).mockResolvedValueOnce(usage)
    vi.mocked(claimMakeupCheckin).mockResolvedValue({ ...usage, ...received, makeup, makeup_days: ['2027-01-01'] })
    const w = render()
    await flushPromises()
    expect(w.text()).toContain('近 30 天内兑卡、在线付费或收到管理员加款即可签到')
    expect(w.text()).toContain('管理员加款也计入累计')
    expect(w.text()).toContain('99,999,999')
    expect(w.get('.makeup-day').element.disabled).toBe(true)
    await w.get('[aria-labelledby="makeup-title"] button').trigger('click')
    await flushPromises()
    expect(w.get('button.btn-primary').element.disabled).toBe(true)
    await w.get('[aria-label="2027-01-28"]').trigger('click')
    await w.get('[aria-labelledby="makeup-title"] .btn-primary').trigger('click')
    await flushPromises()
    expect(claimMakeupCheckin).toHaveBeenCalledWith(usage.today, usage.today)
    expect(w.get('[role=dialog]').text()).toContain('$5.33')
    expect(w.text()).toContain('今日补签次数已用完')
    w.unmount()
  })

  it('repairs the first of the current month after normal check-in and recovers only the make-up deposit', async () => {
    const previous = { ...usage, ...received, today: usage.today, makeup_days: ['2027-01-01'] }
    const record = { ...makeup, day: '2027-01-01', reward: 0.24, week_streak: 0 }
    vi.mocked(getDailyCheckin).mockResolvedValueOnce(previous).mockResolvedValueOnce({ ...previous, makeup: record, makeup_days: [] })
    vi.mocked(claimMakeupCheckin).mockRejectedValueOnce(new Error('offline'))
    const w = render()
    await flushPromises()
    expect(w.findAll('.makeup-day')).toHaveLength(31)
    expect(w.get('[aria-label="2027-01-29"]').element.disabled).toBe(true)
    await w.get('[aria-label="上个月"]').trigger('click')
    await flushPromises()
    expect(w.get('[aria-label="2026-12-31"]').element.disabled).toBe(true)
    expect(w.find('#makeup-title').exists()).toBe(false)
    await w.get('[aria-label="下个月"]').trigger('click')
    await flushPromises()
    expect(w.get('[aria-label="2027-01-28"]').element.disabled).toBe(true)
    await w.get('[aria-label="2027-01-01"]').trigger('click')
    await w.get('[aria-labelledby="makeup-title"] .btn-primary').trigger('click')
    await flushPromises()
    expect(claimMakeupCheckin).toHaveBeenCalledWith('2027-01-01', usage.today)
    await w.get('button').trigger('click')
    await flushPromises()
    expect(w.get('[role=dialog]').text()).toContain('$0.24')
    expect(w.get('[role=dialog]').text()).not.toContain('$5.33')
    expect(getCheckinMonth).toHaveBeenCalledTimes(4)
    w.unmount()
  })

  it('shows the credited amount and disables repeat claims', async () => {
    vi.mocked(getDailyCheckin).mockResolvedValue(state)
    vi.mocked(claimDailyCheckin).mockResolvedValue(received)
    const w = render()
    await flushPromises()
    expect(w.text()).toContain('永久可签')
    await w.get('button').trigger('click')
    await flushPromises()
    expect(w.get('[role=status]').text()).toContain('$5.33')
    expect(w.get('button').element.disabled).toBe(true)
    expect(w.get('[role=dialog]').text()).toContain('本次含 $5.00')
    await w.get('[role=dialog] button').trigger('click')
    expect(w.find('[role=dialog]').exists()).toBe(false)
    w.unmount()
  })

  it('shows the milestone progress and the bonus included in the deposit', async () => {
    const tier = { days: 31, reward: 50, progress: 30, credited: false }
    vi.mocked(getDailyCheckin).mockResolvedValue({ ...state, streak: 30, milestones: [tier] })
    vi.mocked(claimDailyCheckin).mockResolvedValue({
      ...received, streak: 31, reward: 50.27, milestones: [{ ...tier, progress: 31, credited: true }],
    })
    const w = render()
    await flushPromises()
    expect(w.text()).toContain('距下次奖励还差 1 天')
    await w.get('button').trigger('click')
    await flushPromises()
    expect(w.get('[role=dialog]').text()).toContain('本次含 $50.00 长期奖励')
    expect(w.get('[role=status]').text()).toContain('$50.27')
    expect(w.text()).toContain('今日加奖已到账')
    w.unmount()
  })

  it('recovers the server result after a lost claim response', async () => {
    vi.mocked(getDailyCheckin).mockResolvedValueOnce(state).mockResolvedValueOnce(received)
    vi.mocked(claimDailyCheckin).mockRejectedValue(new Error('offline'))
    const w = render()
    await flushPromises()
    await w.get('button').trigger('click')
    await flushPromises()
    expect(w.get('[role=alert]').text()).toContain('暂未确认')
    await w.get('button').trigger('click')
    await flushPromises()
    expect(w.text()).toContain('$5.33')
    expect(claimDailyCheckin).toHaveBeenCalledTimes(1)
    expect(w.get('[role=dialog]').text()).toContain('本次含 $5.00')
    await w.get('[role=dialog] button').trigger('click')
    expect(w.find('[role=dialog]').exists()).toBe(false)
    w.unmount()
  })

  it('shows rewards from the selected month and allows paging back', async () => {
    vi.mocked(getDailyCheckin).mockResolvedValue({ ...state, next_day: '2026-11-30T00:00:00+08:00' })
    vi.mocked(getCheckinMonth).mockResolvedValueOnce([{day: '2026-11-28', reward: 0.42}]).mockResolvedValueOnce([])
    const w = render()
    await flushPromises()
    expect(w.text()).toContain('本月已签 1 天 · 已领 $0.42')
    await w.get('[aria-label="上个月"]').trigger('click')
    await flushPromises()
    expect(getCheckinMonth).toHaveBeenLastCalledWith('2026-10')
    expect(w.text()).toContain('本月已签 0 天')
    w.unmount()
  })

  it('reloads eligibility at Beijing midnight', async () => {
    vi.useFakeTimers({ toFake: ['Date', 'setTimeout', 'clearTimeout'] })
    vi.setSystemTime(new Date('2029-12-31T23:59:59+08:00'))
    vi.mocked(getDailyCheckin).mockResolvedValueOnce({
      ...received, next_day: '2030-01-01T00:00:00+08:00',
    }).mockResolvedValueOnce({
      ...state, next_day: '2030-01-02T00:00:00+08:00',
    })
    const w = render()
    await flushPromises()
    expect(w.get('button').element.disabled).toBe(true)
    expect(w.find('[role=dialog]').exists()).toBe(false)
    await vi.advanceTimersByTimeAsync(1500)
    expect(w.get('button').element.disabled).toBe(false)
    w.unmount()
  })
})

it('recovers a credited gift box after the open response is lost', async () => {
  const today = { day: '2026-11-29', next_day: state.next_day, available: true }
  vi.mocked(getDailyGiftBoxes).mockResolvedValueOnce(today).mockResolvedValueOnce({
    ...today, available: false, reward: 2, tier: 'hidden',
  })
  vi.mocked(openDailyGiftBox).mockRejectedValueOnce(new Error('offline'))
  const i18n = createI18n({ legacy: false, locale: 'zh', messages: { zh: { ...common, ...dashboard } } })
  const w = mount(DailyGiftBoxes, { global: { plugins: [i18n], stubs: { teleport: true } } })
  await flushPromises()
  expect(w.text()).not.toMatch(/[$%]/)
  await w.get('button').trigger('click')
  await flushPromises()
  expect(openDailyGiftBox).toHaveBeenCalledWith(today.day)
  await w.get('button').trigger('click')
  await flushPromises()
  expect(w.get('[role=dialog]').text()).toContain('+$2.00')
  expect(w.get('[role=dialog]').text()).toContain('隐藏款')
  expect(w.text()).toContain('今天的惊喜已收下')
  expect(openDailyGiftBox).toHaveBeenCalledTimes(1)
  w.unmount()
})

it('reveals the mystery box cap only after crediting', async () => {
  const today = { day: '2026-12-18', next_day: state.next_day, available: true }
  vi.mocked(getDailyGiftBoxes).mockResolvedValueOnce(today)
  vi.mocked(openDailyGiftBox).mockResolvedValueOnce({ ...today, available: false, reward: 5000, tier: 'daily' })
  const i18n = createI18n({ legacy: false, locale: 'zh', messages: { zh: { ...common, ...dashboard } } })
  const w = mount(DailyGiftBoxes, { global: { plugins: [i18n], stubs: { teleport: true } } })
  await flushPromises()
  expect(w.text()).not.toContain('5,000')
  await w.get('button').trigger('click')
  await flushPromises()
  expect(w.get('[role=dialog]').text()).toContain('奖励上限 $5,000')
  w.unmount()
})

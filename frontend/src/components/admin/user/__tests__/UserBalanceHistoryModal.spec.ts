import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import type { AdminUser } from '@/types'
import UserBalanceHistoryModal from '../UserBalanceHistoryModal.vue'

const mocks = vi.hoisted(() => ({ getUserBalanceHistory: vi.fn() }))
vi.mock('@/api/admin', () => ({ adminAPI: { users: mocks } }))
vi.mock('@/utils/format', () => ({ formatDateTime: () => 'date' }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
enableAutoUnmount(afterEach)
beforeEach(() => { mocks.getUserBalanceHistory.mockReset(); vi.spyOn(console, 'error').mockImplementation(() => {}) })
afterEach(() => vi.restoreAllMocks())
function result(id: number) {
  return { items: [{ id, type: 'admin_balance', value: id, notes: `History ${id}` }], total: 1, total_recharged: id, rewards: { membership: 55, checkin: 5.3, box: 1.05, total: 61.35 } }
}
function deferred() {
  let resolve!: (value: ReturnType<typeof result>) => void
  let reject!: (reason: unknown) => void
  const promise = new Promise<ReturnType<typeof result>>((res, rej) => { resolve = res; reject = rej })
  return { promise, resolve, reject }
}
async function openDialog() {
  const wrapper = mount(UserBalanceHistoryModal, {
    props: { show: false, user: { id: 1, email: 'one@example.com', balance: 1 } as AdminUser },
    global: { stubs: { BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /></div>' }, Icon: true, Select: true } }
  })
  await wrapper.setProps({ show: true })
  return wrapper
}

describe('UserBalanceHistoryModal request ordering', () => {
  it('only requests daily credits on demand, paginates them and returns to member credits', async () => {
    const main = { ...result(1), items: [
      { id: 1, type: 'membership_upgrade', value: 50, notes: 'Silver' },
      { id: 2, type: 'membership_claim', value: 5 }
    ] }
    const daily = { ...main, total: 16, items: [
      { type: 'makeup', day: '2026-12-01', credit_day: '2026-12-21', streak_rewards: [{ days: 7, amount: 5 }], value: 5.3 },
      { type: 'box', day: '2026-12-21', credit_day: '2026-12-21', value: 1.05, recharge: 100, rate_bps: 105 }
    ] }
    mocks.getUserBalanceHistory.mockResolvedValueOnce(main).mockResolvedValueOnce(daily)
      .mockResolvedValueOnce({ ...daily, items: [{ type: 'checkin', day: '2026-12-02', credit_day: '2026-12-02', value: 0.2 }] })
      .mockResolvedValueOnce(main)
    const w = await openDialog()
    await flushPromises()
    expect(mocks.getUserBalanceHistory).toHaveBeenCalledTimes(1)
    expect(w.text()).toContain('vipUpgrade')
    expect(w.text()).toContain('vipClaim')
    expect(w.text()).toContain('$61.35')
    expect(w.text()).not.toContain('makeupReward')
    await w.get('[aria-pressed=false]').trigger('click')
    await flushPromises()
    expect(mocks.getUserBalanceHistory).toHaveBeenLastCalledWith(1, 1, 15, 'daily_rewards')
    expect(w.text()).not.toContain('vipClaim')
    expect(w.text()).toContain('makeupReward')
    expect(w.text()).toContain('streakRewards')
    expect(w.text()).toContain('boxRate')
    await w.findAll('button').find(b => b.text() === 'pagination.next')!.trigger('click')
    await flushPromises()
    expect(mocks.getUserBalanceHistory).toHaveBeenLastCalledWith(1, 2, 15, 'daily_rewards')
    expect(w.text()).toContain('dailyCheckin')
    await w.get('[aria-pressed=true]').trigger('click')
    await flushPromises()
    expect(mocks.getUserBalanceHistory).toHaveBeenLastCalledWith(1, 1, 15, undefined)
    expect(w.text()).toContain('vipClaim')
  })

  it('keeps the new user history when an old response finishes later', async () => {
    const old = deferred()
    mocks.getUserBalanceHistory.mockReturnValueOnce(old.promise).mockResolvedValueOnce(result(20))
    const wrapper = await openDialog()
    await wrapper.setProps({ show: false })
    await wrapper.setProps({ show: true, user: { id: 2, email: 'two@example.com', balance: 2 } as AdminUser })
    await flushPromises()
    old.resolve(result(10))
    await flushPromises()
    expect(wrapper.text()).toContain('History 20')
    expect(wrapper.text()).not.toContain('History 10')
    expect(wrapper.text()).toContain('$20.00')
  })

  it('does not end the current filter loading state when an old request finishes', async () => {
    const old = deferred()
    const current = deferred()
    mocks.getUserBalanceHistory.mockReturnValueOnce(old.promise).mockReturnValueOnce(current.promise)
    const wrapper = await openDialog()
    wrapper.findComponent({ name: 'Select' }).vm.$emit('change', 'balance')
    await flushPromises()
    old.resolve(result(10))
    await flushPromises()
    expect(wrapper.find('svg.animate-spin').exists()).toBe(true)
    expect(wrapper.text()).not.toContain('History 10')
    current.resolve(result(20))
    await flushPromises()
    expect(wrapper.find('svg.animate-spin').exists()).toBe(false)
    expect(wrapper.text()).toContain('History 20')
  })

  it.each(['close', 'unmount'])('ignores failures after %s', async (action) => {
    const pending = deferred()
    mocks.getUserBalanceHistory.mockReturnValueOnce(pending.promise)
    const wrapper = await openDialog()
    if (action === 'close') await wrapper.setProps({ show: false })
    else wrapper.unmount()
    pending.reject(new Error('Stale error'))
    await flushPromises()
    expect(console.error).not.toHaveBeenCalled()
  })

  it('reloads after an adjustment and never shows another customer’s totals on failure', async () => {
    mocks.getUserBalanceHistory.mockResolvedValueOnce(result(21)).mockResolvedValueOnce(result(24))
      .mockRejectedValueOnce(new Error('offline'))
    const wrapper = await openDialog()
    await flushPromises()
    expect(wrapper.text()).toContain('History 21')
    await wrapper.setProps({ user: { id: 1, email: 'one@example.com', balance: 4 } as AdminUser })
    await flushPromises()
    expect(wrapper.text()).toContain('History 24')
    await wrapper.setProps({ user: { id: 2, email: 'two@example.com', balance: 3 } as AdminUser })
    await flushPromises()
    expect(wrapper.text()).toContain('admin.users.failedToLoadBalanceHistory')
    expect(wrapper.text()).not.toContain('admin.users.noBalanceHistory')
    expect(wrapper.text()).not.toContain('History 24')
    expect(wrapper.text()).not.toContain('$24.00')
    expect(mocks.getUserBalanceHistory).toHaveBeenLastCalledWith(2, 1, 15, undefined)
  })

  it('still reports current failures and ends loading', async () => {
    const error = new Error('Current error')
    mocks.getUserBalanceHistory.mockRejectedValueOnce(error)
    const wrapper = await openDialog()
    await flushPromises()
    expect(console.error).toHaveBeenCalledWith('Failed to load balance history:', error)
    expect(wrapper.find('svg.animate-spin').exists()).toBe(false)
  })
})

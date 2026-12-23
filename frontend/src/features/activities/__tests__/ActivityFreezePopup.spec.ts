import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { activityAPI, type ActivityFreezeWarning } from '@/api/activities'
import activities from '@/i18n/locales/zh/activities'
import ActivityFreezePopup from '../ActivityFreezePopup.vue'

const push = vi.fn()
vi.mock('vue-router', () => ({ useRouter: () => ({ push }) }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ user: { id: 9 } }) }))
vi.mock('@/api/client', () => ({ apiClient: {} }))

const sample: ActivityFreezeWarning = {
  id: 37, campaign_id: 7, tokens: 8_000_000, kind: 'invite_cluster', title: '元旦活动', created_at: '2027-01-01T01:10:00Z'
}
const global = {
  plugins: [createI18n({ legacy: false, locale: 'zh', messages: { zh: { activities } } })],
  stubs: { BaseDialog: { props: ['show'], template: '<div v-if="show" role="dialog"><slot/><slot name="footer"/></div>' } }
}
describe('personal campaign freeze notice', () => {
  afterEach(() => { vi.restoreAllMocks(); push.mockReset() })
  it('defers to existing notices and marks only the selected warning read', async () => {
    vi.spyOn(activityAPI, 'freezeWarnings').mockResolvedValue([{ ...sample }, { ...sample, id: 36, campaign_id: 3, kind: 'shared_source' }])
    const ack = vi.spyOn(activityAPI, 'readFreezeWarning').mockResolvedValue({} as Awaited<ReturnType<typeof activityAPI.readFreezeWarning>>)
    const wrapper = mount(ActivityFreezePopup, { props: { defer: true }, global })
    await flushPromises()
    expect(wrapper.find('[role=dialog]').exists()).toBe(false)
    expect(ack).not.toHaveBeenCalled()
    await wrapper.setProps({ defer: false })
    expect(wrapper.text()).toContain('已冻结 800 万 Token')
    expect(wrapper.text()).toContain(activities.freezeNotice.invite_cluster)
    expect(wrapper.text()).not.toContain('80%')
    expect(wrapper.text()).not.toContain('用户 #')
    await wrapper.findAll('button')[0].trigger('click')
    expect(ack).toHaveBeenCalledWith(7, 37)
    expect(push).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain(activities.freezeNotice.shared_source)
    await wrapper.findAll('button')[1].trigger('click')
    expect(ack).toHaveBeenCalledWith(3, 36)
    expect(push).toHaveBeenCalledWith({ path: '/activities', query: { tab: 'rewards', campaign: 3, notice: 36 } })
    expect(wrapper.find('[role=dialog]').exists()).toBe(false)
    wrapper.unmount()
  })
  it('discards a delayed read after the freeze is lifted', async () => {
    let resolve!: (data: ActivityFreezeWarning[]) => void
    const list = vi.spyOn(activityAPI, 'freezeWarnings')
      .mockReturnValueOnce(new Promise(done => { resolve = done })).mockResolvedValue([])
    const wrapper = mount(ActivityFreezePopup, { props: { defer: false }, global })
    window.dispatchEvent(new Event('activity-freeze-changed'))
    await flushPromises()
    resolve([sample])
    await flushPromises()
    expect(wrapper.find('[role=dialog]').exists()).toBe(false)
    wrapper.unmount()
    document.dispatchEvent(new Event('visibilitychange'))
    expect(list).toHaveBeenCalledTimes(2)
  })
})

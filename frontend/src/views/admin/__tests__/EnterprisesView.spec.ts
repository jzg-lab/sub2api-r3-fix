import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, expect, it, vi } from 'vitest'
import EnterprisesView from '../EnterprisesView.vue'

const api = vi.hoisted(() => ({ list: vi.fn(), save: vi.fn(), groups: vi.fn(), status: vi.fn(), error: vi.fn() }))
vi.mock('@/api/enterprise', () => ({ enterpriseAPI: api }))
vi.mock('@/api/admin/groups', () => ({ getAll: api.groups }))
vi.mock('@/api/admin/users', () => ({ list: vi.fn(), toggleStatus: api.status }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showSuccess: vi.fn(), showError: api.error }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))

const open = async () => {
  const wrapper = mount(EnterprisesView, { global: { stubs: {
    BaseDialog: { props: ['show'], template: '<section v-if="show"><slot /></section>' }
  } } })
  await flushPromises()
  return wrapper
}
beforeEach(() => {
  vi.resetAllMocks()
  api.list.mockResolvedValue([{ user_id: 18, name: 'Acme', status: 'active', revision: 2,
    group_ids: [5], bonus_rate: 0, api_enabled: true, has_token: true }])
  api.groups.mockResolvedValue([
    { id: 5, name: 'standard', subscription_type: 'standard', status: 'active' },
    { id: 6, name: 'unavailable', subscription_type: 'standard', status: 'disabled' },
    { id: 7, name: 'indirect', subscription_type: 'standard', status: 'active', platform: 'composite' },
    { id: 8, name: 'plan', subscription_type: 'subscription', status: 'active' }
  ])
})

it('confirms pause and resume, keeping the current status until the request succeeds', async () => {
  const wrapper = await open()
  await wrapper.findAll('article button')[1].trigger('click')
  expect(wrapper.get('section').text()).toContain('enterprise.pauseInfo')
  expect(api.status).not.toHaveBeenCalled()
  api.status.mockRejectedValueOnce(new Error('offline'))
  await wrapper.get('section .btn-primary').trigger('click')
  expect(api.status).toHaveBeenCalledWith(18, 'disabled')
  await flushPromises()
  expect(api.error).toHaveBeenCalled()
  expect(wrapper.get('article').text()).toContain('enterprise.active')
  await wrapper.get('section .btn-primary').trigger('click')
  await flushPromises()
  expect(wrapper.get('article').text()).toContain('enterprise.inactive')
  await wrapper.get('article button').trigger('click')
  expect(wrapper.get('section').text()).toContain('enterprise.resumeInfo')
  await wrapper.get('section .btn-primary').trigger('click')
  await flushPromises()
  expect(api.status).toHaveBeenLastCalledWith(18, 'active')
  expect(wrapper.get('article').text()).toContain('enterprise.active')
  wrapper.unmount()
})

it('offers eligible routes only and saves a fixed percentage with the revision and API switch', async () => {
  const wrapper = await open()
  await wrapper.get('article button').trigger('click')
  await flushPromises()
  const boxes = wrapper.findAll('section input[type=checkbox]')
  expect(boxes).toHaveLength(2)
  await boxes[0].setValue(false)
  expect(wrapper.get('section .btn-primary').attributes('disabled')).toBeDefined()
  await boxes[0].setValue(true)
  await boxes[1].setValue(false)
  await wrapper.get('input[type=number]').setValue('25')
  expect(wrapper.get('section').text()).toContain('20.00%')
  expect(wrapper.get('section').text()).toContain('enterprise.disableHint')
  await wrapper.get('section form').trigger('submit')
  expect(api.save).toHaveBeenCalledWith(expect.objectContaining({
    user_id: 18, revision: 2, bonus_rate: 25, group_ids: [5], api_enabled: false
  }))
  wrapper.unmount()
})

import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { expect, it, vi } from 'vitest'
import { apiClient } from '@/api/client'
import callRisk from '@/i18n/locales/zh/callRisk'
import KeyWarningPopup from '../KeyWarningPopup.vue'

vi.mock('@/api/client', () => ({ apiClient: { get: vi.fn(), post: vi.fn() } }))
vi.mock('vue-router', () => ({ useRouter: () => ({ push: vi.fn() }) }))

it('waits for other notices and acknowledges only the visible key', async () => {
  vi.mocked(apiClient.get).mockResolvedValue({ data: [7, 8].map(key_id => ({ id: 'event-' + key_id, count: 4, name: 'worker', key_id })) })
  const wrapper = mount(KeyWarningPopup, {
    props: { defer: true },
    global: {
      plugins: [createI18n({ legacy: false, locale: 'zh', messages: { zh: { callRisk } } })],
      stubs: { BaseDialog: { props: ['show'], template: '<div v-if="show"><slot/><slot name="footer"/></div>' } }
    }
  })
  await flushPromises()
  expect(wrapper.text()).toBe('')
  await wrapper.setProps({ defer: false })
  expect(wrapper.text()).toContain('Key #7')
  await wrapper.findAll('button')[0].trigger('click')
  await flushPromises()
  expect(apiClient.post).toHaveBeenCalledWith('/user/key-warnings', { id: 'event-7', action: 'normal' })
  expect(wrapper.text()).toContain('Key #8')
  await wrapper.findAll('button')[1].trigger('click')
  await flushPromises()
  expect(apiClient.post).toHaveBeenCalledWith('/user/key-warnings', { id: 'event-8', action: 'snooze' })
  expect(wrapper.text()).toBe('')
  wrapper.unmount()
})

import { mount, RouterLinkStub } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { nextTick } from 'vue'
import { createI18n } from 'vue-i18n'
import { expect, it } from 'vitest'
import { useAdminSettingsStore, useAppStore } from '@/stores'
import GroupSubscriptionNav from '../GroupSubscriptionNav.vue'

it('keeps sales and user subscriptions behind their respective settings', async () => {
  const pinia = createPinia()
  const wrapper = mount(GroupSubscriptionNav, {
    global: {
      plugins: [pinia, createI18n({ legacy: false, missingWarn: false, fallbackWarn: false })],
      stubs: { RouterLink: RouterLinkStub },
    },
  })
  const settings = useAdminSettingsStore(pinia)
  const app = useAppStore(pinia)
  const links = () => wrapper.findAllComponents(RouterLinkStub).map(link => link.props('to'))

  settings.paymentEnabled = true
  app.$patch({ cachedPublicSettings: { subscription_enabled: true } })
  await nextTick()
  expect(links()).toEqual(['/admin/groups', '/admin/groups/plans', '/admin/groups/subscriptions'])

  settings.paymentEnabled = false
  await nextTick()
  expect(links()).toEqual(['/admin/groups', '/admin/groups/subscriptions'])

  settings.paymentEnabled = true
  app.$patch({ cachedPublicSettings: { subscription_enabled: false } })
  await nextTick()
  expect(links()).toEqual(['/admin/groups', '/admin/groups/plans'])
})

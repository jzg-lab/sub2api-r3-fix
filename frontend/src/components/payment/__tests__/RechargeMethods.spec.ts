import { mount } from '@vue/test-utils'
import { beforeEach, expect, it, vi } from 'vitest'
import { nextTick, reactive } from 'vue'
import { isUsdtMethod } from '@/utils/recharge'
import { userMenu } from '@/utils/memberMenu'
import type { CustomMenuItem } from '@/types'
import CodeShopGuide from '../CodeShopGuide.vue'
import RechargeMethods from '../RechargeMethods.vue'

const item: CustomMenuItem = {
  id: 'code', label: '兑换码购买', visibility: 'user', url: 'https://store.example.test/shop?a=1', icon_svg: '', sort_order: 0
}
const settings = reactive({ custom_menu_items: [item], payment_enabled: true, payment_balance_disabled: false })
const hidden = reactive(new Set<string>())
vi.mock('@/api/client', () => ({ apiClient: {} }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (k: string) => k }) }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ user: { id: 42 }, token: 'private' }) }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ cachedPublicSettings: settings }) }))
vi.mock('@/stores/membership', () => ({ useMembershipStore: () => ({ visible: (p: string) => !hidden.has(p) }) }))
vi.mock('@/features/teams/TeamLinks.vue', () => ({ default: { template: '<div />' } }))

beforeEach(() => {
  settings.custom_menu_items = [{ ...item }]
  settings.payment_enabled = true
  settings.payment_balance_disabled = false
  hidden.clear()
})

it('recognizes plain and network-specific USDT types only', () => {
  expect(['usdt', 'usdt_trc20', 'usdt_erc20', 'usdc', 'btc', 'eth', 'crypto', 'usdtpay'].filter(isUsdtMethod))
    .toEqual(['usdt', 'usdt_trc20', 'usdt_erc20'])
})

it('orders the three options and keeps USDT locked until a channel becomes available', async () => {
  const wrapper = mount(RechargeMethods, { props: { modelValue: 'online', usdtAvailable: false } })
  expect(wrapper.findAll('[data-method]').map(b => b.attributes('data-method'))).toEqual(['online', 'redeem', 'usdt'])
  const usdt = wrapper.get('[data-method="usdt"]')
  expect(usdt.text()).toContain('payment.channels.closed')
  expect(usdt.attributes('disabled')).toBeDefined()
  await usdt.trigger('click')
  expect(wrapper.emitted('update:modelValue')).toBeUndefined()
  await wrapper.setProps({ usdtAvailable: true })
  await usdt.trigger('click')
  expect(wrapper.emitted('update:modelValue')).toEqual([['usdt']])
  await wrapper.setProps({ modelValue: 'usdt' })
  expect(usdt.attributes('aria-pressed')).toBe('true')
  await wrapper.setProps({ usdtAvailable: false })
  expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual(['online'])
  wrapper.unmount()
})

it('locks changes during submission and leaves redemption if membership hides it', async () => {
  const wrapper = mount(RechargeMethods, { props: { modelValue: 'redeem', usdtAvailable: true, disabled: true } })
  expect(wrapper.findAll('button').every(b => b.element.disabled)).toBe(true)
  hidden.add('/redeem')
  await nextTick()
  expect(wrapper.find('[data-method="redeem"]').exists()).toBe(false)
  expect(wrapper.emitted('update:modelValue')).toEqual([['online']])
  wrapper.unmount()
})

function mountShop() {
  return mount(CodeShopGuide, { global: { stubs: { Teleport: true, Transition: false } } })
}

it('uses the separate setting, respects legacy visibility and never restores the link when switched off', async () => {
  const store = { enabled: true, url: 'https://new.example.test/', hide_open_button: false, legacy_menu_id: 'code' }
  const config = Object.assign(settings, { redeem_shop: store })
  const wrapper = mountShop()
  try {
    expect(wrapper.get('a').attributes('href')).toBe(store.url)
    hidden.add('/custom/code')
    await nextTick()
    expect(wrapper.find('a').exists()).toBe(false)
    hidden.clear()
    config.custom_menu_items = []
    await nextTick()
    await wrapper.get('button').trigger('click')
    expect(wrapper.get('iframe').attributes('src')).toBe(store.url)
    config.custom_menu_items = [item]
    config.redeem_shop.enabled = false
    await nextTick()
    expect(wrapper.find('section').exists()).toBe(false)
  } finally {
    wrapper.unmount()
    Reflect.deleteProperty(settings, 'redeem_shop')
  }
})

it('loads the shop only when opened and omits session and referring page data', async () => {
  const wrapper = mountShop()
  expect(wrapper.find('iframe').exists()).toBe(false)
  expect(wrapper.get('a').attributes()).toMatchObject({ href: item.url, target: '_blank', rel: 'noopener noreferrer' })
  await wrapper.get('[data-testid="open-code-shop"]').trigger('click')
  expect(wrapper.get('iframe').attributes()).toMatchObject({ src: item.url, referrerpolicy: 'no-referrer' })
  settings.custom_menu_items[0].hide_open_button = true
  await nextTick()
  expect(wrapper.find('a').exists()).toBe(false)
  hidden.add('/custom/code')
  await nextTick()
  expect(wrapper.find('iframe').exists()).toBe(false)
  expect(wrapper.find('section').exists()).toBe(false)
  hidden.clear()
  await nextTick()
  expect(wrapper.find('iframe').exists()).toBe(false)
  wrapper.unmount()
})

it('keeps the redemption form discoverable without advertising a hidden shop', () => {
  hidden.add('/custom/code')
  const wrapper = mount(RechargeMethods, { props: { modelValue: 'online', usdtAvailable: false } })
  expect(wrapper.get('[data-method="redeem"]').text()).toContain('payment.channels.redeemOnlyHint')
  wrapper.unmount()
})

it('closes the shop before loading a replacement URL', async () => {
  const wrapper = mountShop()
  await wrapper.get('[data-testid="open-code-shop"]').trigger('click')
  settings.custom_menu_items[0].url = 'https://shop.example.test/other'
  await nextTick()
  expect(wrapper.find('iframe').exists()).toBe(false)
  expect(wrapper.get('a').attributes('href')).toBe(settings.custom_menu_items[0].url)
  wrapper.unmount()
})

it.each([
  { ...item, url: 'javascript:void(0)' },
  { ...item, url: 'https://user:pass@example.test' },
  { ...item, visibility: 'admin' as const },
  { ...item, page_slug: 'readme' },
  { ...item, label: '其他工具' }
])('does not embed unsupported items', config => {
  settings.custom_menu_items = [config]
  const wrapper = mountShop()
  expect(wrapper.find('iframe').exists()).toBe(false)
  expect(wrapper.find('section').exists()).toBe(false)
  wrapper.unmount()
})

it('consolidates sidebar links while keeping redemption available without online payment', () => {
  const paths = () => userMenu(settings, false, k => k).map(i => i.path)
  expect(paths()).toContain('/purchase')
  expect(paths()).not.toContain('/custom/code')
  expect(paths()).not.toContain('/redeem')
  settings.payment_balance_disabled = true
  expect(paths()).toContain('/redeem')
  settings.payment_enabled = false
  expect(paths()).not.toContain('/purchase')
  expect(paths()).toContain('/redeem')
})

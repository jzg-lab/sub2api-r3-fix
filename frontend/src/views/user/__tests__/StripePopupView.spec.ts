import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { viewGlobals } from '@/__tests__/view'
import zh from '@/i18n/locales/zh'
import StripePopupView from '../StripePopupView.vue'

const query = { order_id: '81', method: 'wechat_pay', amount: '12.50' }
const stripe = { confirmWechatPayPayment: vi.fn(), confirmAlipayPayment: vi.fn() }
const load = vi.fn()
const close = vi.fn()
const postMessage = vi.fn()
vi.mock('@stripe/stripe-js/pure', () => ({ loadStripe: (...args: unknown[]) => load(...args) }))
vi.mock('vue-router', () => ({ useRoute: () => ({ query }) }))
enableAutoUnmount(afterEach)
beforeEach(() => {
  vi.useFakeTimers()
  vi.stubGlobal('opener', { postMessage })
  vi.stubGlobal('close', close)
  vi.stubGlobal('fetch', vi.fn())
  query.method = 'wechat_pay'
  load.mockResolvedValue(stripe)
})
afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
  vi.resetAllMocks()
  localStorage.removeItem('auth_token')
})
const open = () => mount(StripePopupView, { global: viewGlobals() })
const init = { type: 'STRIPE_POPUP_INIT', clientSecret: 'fixture-order', publishableKey: 'fixture-public' }
async function send(data = init, origin = location.origin) {
  window.dispatchEvent(new MessageEvent('message', { data, origin }))
  await vi.dynamicImportSettled()
  await flushPromises()
}

it('only accepts one initialization from the same origin and binds the Alipay return to the order', async () => {
  query.method = 'alipay'
  stripe.confirmAlipayPayment.mockResolvedValue({ error: { message: 'declined' } })
  const page = open()
  expect(page.text()).toContain('¥12.50')
  expect(postMessage).toHaveBeenCalledWith({ type: 'STRIPE_POPUP_READY' }, location.origin)
  await send(init, 'https://example.invalid')
  await send({ ...init, type: 'unrelated' })
  expect(load).not.toHaveBeenCalled()
  await send()
  await send()
  expect(load).toHaveBeenCalledExactlyOnceWith('fixture-public')
  expect(stripe.confirmAlipayPayment).toHaveBeenCalledWith('fixture-order', {
    return_url: location.origin + '/payment/result?order_id=81&status=success'
  })
  expect(page.text()).toContain('declined')
  await page.get('button').trigger('click')
  expect(close).toHaveBeenCalledOnce()
})

it('reports a missing initialization or missing parameters without starting payment', async () => {
  const page = open()
  await vi.advanceTimersByTimeAsync(15000)
  expect(page.text()).toContain(zh.payment.stripePopup.timeout)
  page.unmount()
  const second = open()
  await send({ ...init, clientSecret: '' })
  expect(second.text()).toContain(zh.payment.stripeMissingParams)
  expect(load).not.toHaveBeenCalled()
})

it('avoids overlapping WeChat polls and waits for a confirmed payment even after 15 seconds', async () => {
  localStorage.setItem('auth_token', 'fixture-access')
  stripe.confirmWechatPayPayment.mockResolvedValue({})
  let finish!: (res: Response) => void
  const poll = vi.mocked(fetch).mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    .mockResolvedValueOnce(Response.json({ data: { status: 'PENDING' } }))
    .mockResolvedValueOnce(Response.json({ data: { status: 'COMPLETED' } }))
  const page = open()
  await send()
  expect(stripe.confirmWechatPayPayment).toHaveBeenCalledWith('fixture-order', {
    payment_method_options: { wechat_pay: { client: 'web' } }
  })
  await vi.advanceTimersByTimeAsync(18000)
  expect(poll).toHaveBeenCalledExactlyOnceWith('/api/v1/payment/orders/81', {
    headers: { Authorization: 'Bearer fixture-access' }, credentials: 'include'
  })
  expect(page.text()).not.toContain(zh.payment.stripePopup.timeout)
  finish(new Response(null, { status: 503 }))
  await flushPromises()
  await vi.advanceTimersByTimeAsync(3000)
  expect(page.text()).not.toContain(zh.payment.result.success)
  await vi.advanceTimersByTimeAsync(3000)
  expect(page.text()).toContain(zh.payment.result.success)
  expect(close).not.toHaveBeenCalled()
  await vi.advanceTimersByTimeAsync(6000)
  expect(close).toHaveBeenCalledOnce()
  expect(poll).toHaveBeenCalledTimes(3)
})

it('stops checking pending orders after leaving the popup', async () => {
  stripe.confirmWechatPayPayment.mockResolvedValue({})
  const page = open()
  await send()
  page.unmount()
  await vi.advanceTimersByTimeAsync(10000)
  expect(fetch).not.toHaveBeenCalled()
  expect(close).not.toHaveBeenCalled()
})

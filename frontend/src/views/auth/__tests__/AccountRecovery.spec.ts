import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { apiClient } from '@/api/client'
import { viewGlobals } from '@/__tests__/view'
import zh from '@/i18n/locales/zh'
import DingTalkCallbackView from '../DingTalkCallbackView.vue'
import DingTalkEmailCompletionView from '../DingTalkEmailCompletionView.vue'
import LinuxDoCallbackView from '../LinuxDoCallbackView.vue'
import OidcCallbackView from '../OidcCallbackView.vue'
import WechatCallbackView from '../WechatCallbackView.vue'
import ResetPasswordView from '../ResetPasswordView.vue'

const { route, replace, auth, app } = vi.hoisted(() => ({
  route: { query: {} as Record<string, string> },
  replace: vi.fn(),
  auth: { setToken: vi.fn(), setPendingAuthSession: vi.fn(), clearPendingAuthSession: vi.fn() },
  app: { showSuccess: vi.fn(), showInfo: vi.fn(), showError: vi.fn(), publicSettingsLoaded: true }
}))
vi.mock('vue-router', () => ({ useRoute: () => route, useRouter: () => ({ replace }) }))
vi.mock('@/stores', () => ({ useAuthStore: () => auth, useAppStore: () => app }))

// Keep the actual interceptor so the views receive the same error shape as in the browser.
const original = apiClient.defaults.adapter
const adapter = vi.fn()
const ok = (data: unknown) => ({ data: { code: 0, data }, status: 200, config: {} })
const failure = (status: number, reason: string) => ({
  response: { status, data: { code: status, reason, message: 'server message' } }
})
const email = 'member@example.com'
const password = 'example-only'
function global() {
  const base = viewGlobals()
  return { ...base, stubs: { ...base.stubs, AuthLayout: { template: '<main><slot /></main>' }, RouterLink: true } }
}

enableAutoUnmount(afterEach)
beforeEach(() => {
  route.query = {}
  adapter.mockReset()
  apiClient.defaults.adapter = adapter
})
afterEach(() => {
  apiClient.defaults.adapter = original
  localStorage.clear()
  vi.clearAllMocks()
})

it.each([
  ['dingtalk', DingTalkCallbackView], ['linuxdo', LinuxDoCallbackView],
  ['oidc', OidcCallbackView], ['wechat', WechatCallbackView]
] as const)('%s recovers an existing address and waits for a single successful second factor before binding', async (name, view) => {
  let attempts = 0
  adapter.mockImplementation(async ({ url }) => {
    if (url === '/settings/public') return ok({ email_verify_enabled: false })
    if (url === '/auth/oauth/pending/exchange') return ok({ step: 'email_required' })
    if (++attempts === 1) throw failure(503, 'UNAVAILABLE')
    throw failure(409, 'EMAIL_EXISTS')
  })
  const page = mount(view, { global: global() })
  await flushPromises()
  await page.get('input[type=email]').setValue(email)
  await page.get('input[type=password]').setValue(password)
  const form = page.get('form')
  await Promise.all([form.trigger('submit'), form.trigger('submit')])
  await flushPromises()
  expect(attempts).toBe(1)
  expect(app.showError).toHaveBeenCalledExactlyOnceWith('server message')
  await form.trigger('submit')
  await flushPromises()
  expect(adapter.mock.lastCall![0].url).toBe('/auth/oauth/pending/create-account')
  const field = (part: string) => page.get('[data-testid=' + name + '-bind-login-' + part + ']')
  expect(field('email').element).toMatchObject({ value: email })
  expect(auth.setToken).not.toHaveBeenCalled()
  expect(replace).not.toHaveBeenCalled()

  adapter.mockReset().mockRejectedValueOnce(failure(400, 'INVALID_LOGIN'))
    .mockResolvedValueOnce(ok({ requires_2fa: true, temp_token: 'second-step' }))
    .mockResolvedValueOnce(ok({ access_token: 'fixture-login', user: { email } }))
  app.showError.mockClear()
  await field('password').setValue(password)
  await field('submit').trigger('click')
  await flushPromises()
  expect(app.showError).toHaveBeenCalledExactlyOnceWith('server message')
  await Promise.all([field('submit').trigger('click'), field('submit').trigger('click')])
  await flushPromises()
  expect(adapter).toHaveBeenCalledTimes(2)
  expect(adapter.mock.lastCall![0].url).toBe('/auth/oauth/pending/bind-login')
  expect(auth.setToken).not.toHaveBeenCalled()
  expect(replace).not.toHaveBeenCalled()
  await field('totp').setValue('123456')
  await Promise.all([field('totp-submit').trigger('click'), field('totp-submit').trigger('click')])
  await flushPromises()
  expect(adapter).toHaveBeenCalledTimes(3)
  expect(adapter.mock.lastCall![0].url).toBe('/auth/login/2fa')
  expect(JSON.parse(adapter.mock.lastCall![0].data)).toEqual({ temp_token: 'second-step', totp_code: '123456' })
  expect(auth.setToken).toHaveBeenCalledExactlyOnceWith('fixture-login')
  expect(replace).toHaveBeenCalledExactlyOnceWith('/dashboard')
})

it('preserves the DingTalk destination when a missing email meets a closed registration', async () => {
  adapter.mockResolvedValueOnce(ok({ step: 'email_completion', redirect: '/keys' }))
    .mockResolvedValueOnce(ok({ email_verify_enabled: false }))
    .mockRejectedValueOnce(failure(403, 'REGISTRATION_DISABLED'))
  const callback = mount(DingTalkCallbackView, { global: global() })
  await flushPromises()
  expect(replace).toHaveBeenCalledWith('/auth/dingtalk/email-completion?redirect=%2Fkeys')
  callback.unmount()
  route.query = { redirect: '/keys' }
  const page = mount(DingTalkEmailCompletionView, { global: global() })
  await flushPromises()
  await page.get('input[type=email]').setValue(email)
  await page.get('input[type=password]').setValue(password)
  await page.get('form').trigger('submit')
  await flushPromises()
  expect(app.showInfo).toHaveBeenCalledWith(zh.auth.dingtalk.registrationDisabledRedirectToBind)
  expect(replace).toHaveBeenLastCalledWith({
    path: '/auth/dingtalk/callback', query: { email, bind: '1', redirect: '/keys' }
  })
  expect(auth.setToken).not.toHaveBeenCalled()
})

it('keeps the DingTalk form and typed address for a transient registration error', async () => {
  adapter.mockResolvedValueOnce(ok({ email_verify_enabled: false }))
    .mockRejectedValueOnce(failure(503, 'UNAVAILABLE'))
  const page = mount(DingTalkEmailCompletionView, { global: global() })
  await flushPromises()
  await page.get('input[type=email]').setValue(email)
  await page.get('input[type=password]').setValue(password)
  await page.get('form').trigger('submit')
  await flushPromises()
  expect(app.showError).toHaveBeenCalledExactlyOnceWith('server message')
  expect(page.get('input[type=email]').element).toMatchObject({ value: email })
  expect(app.showInfo).not.toHaveBeenCalled()
  expect(auth.setToken).not.toHaveBeenCalled()
  expect(replace).not.toHaveBeenCalled()
})

it('waits for the second factor before completing a DingTalk bind and returning to the original page', async () => {
  route.query = { email, bind: '1', redirect: '/keys' }
  adapter.mockResolvedValueOnce(ok({ requires_email_completion: true }))
    .mockResolvedValueOnce(ok({ requires_2fa: true, temp_token: 'step-two' }))
    .mockRejectedValueOnce(failure(400, 'INVALID_2FA_CODE'))
    .mockResolvedValueOnce(ok({ access_token: 'fixture-login', user: { email } }))
  const page = mount(DingTalkCallbackView, { global: global() })
  await flushPromises()
  expect(page.get('input[type=email]').element).toMatchObject({ value: email })
  await page.get('input[type=password]').setValue(password)
  const bind = page.get('[data-testid=dingtalk-bind-login-submit]')
  await Promise.all([bind.trigger('click'), bind.trigger('click')])
  await flushPromises()
  expect(adapter).toHaveBeenCalledTimes(2)
  expect(adapter.mock.calls[1][0].url).toBe('/auth/oauth/pending/bind-login')
  expect(JSON.parse(adapter.mock.calls[1][0].data)).toMatchObject({ email, password })
  const submit = page.get('[data-testid=dingtalk-bind-login-totp-submit]')
  const code = page.get('[data-testid=dingtalk-bind-login-totp]')
  await code.setValue('12345')
  expect(submit.attributes('disabled')).toBeDefined()
  await code.setValue('123456')
  await Promise.all([submit.trigger('click'), submit.trigger('click')])
  await flushPromises()
  expect(app.showError).toHaveBeenCalledWith('server message')
  expect(auth.setToken).not.toHaveBeenCalled()
  expect(replace).not.toHaveBeenCalled()
  await code.setValue('456789')
  await submit.trigger('click')
  await flushPromises()
  expect(adapter.mock.calls[3][0].url).toBe('/auth/login/2fa')
  expect(JSON.parse(adapter.mock.calls[3][0].data)).toEqual({ temp_token: 'step-two', totp_code: '456789' })
  expect(auth.setToken).toHaveBeenCalledExactlyOnceWith('fixture-login')
  expect(replace).toHaveBeenCalledExactlyOnceWith('/keys')
})

it('rejects an incomplete reset link before showing the password form', async () => {
  route.query = { email }
  const page = mount(ResetPasswordView, { global: global() })
  await flushPromises()
  expect(page.text()).toContain(zh.auth.invalidResetLink)
  expect(page.find('form').exists()).toBe(false)
  expect(adapter).not.toHaveBeenCalled()
})

it('validates the repeated password and explains when a reset link has expired', async () => {
  route.query = { email, token: 'test-link' }
  adapter.mockRejectedValueOnce(failure(503, 'UNAVAILABLE')).mockRejectedValueOnce(failure(400, 'INVALID_RESET_TOKEN'))
  const page = mount(ResetPasswordView, { global: global() })
  await flushPromises()
  await page.get('#password').setValue(password)
  await page.get('#confirmPassword').setValue('different')
  await page.get('form').trigger('submit')
  expect(app.showError).toHaveBeenCalledWith(zh.auth.passwordsDoNotMatch)
  expect(adapter).not.toHaveBeenCalled()
  await page.get('#confirmPassword').setValue(password)
  await page.get('form').trigger('submit')
  await flushPromises()
  expect(app.showError).toHaveBeenLastCalledWith('server message')
  await page.get('form').trigger('submit')
  await flushPromises()
  expect(app.showError).toHaveBeenLastCalledWith(zh.auth.invalidOrExpiredToken)
  expect(page.find('form').exists()).toBe(true)
  expect(app.showSuccess).not.toHaveBeenCalled()
})

it('submits a new password once and replaces the form with the sign-in link', async () => {
  route.query = { email, token: 'test-link' }
  adapter.mockResolvedValue(ok({ message: 'done' }))
  const page = mount(ResetPasswordView, { global: global() })
  await flushPromises()
  await page.get('#password').setValue(password)
  await page.get('#confirmPassword').setValue(password)
  const form = page.get('form')
  await Promise.all([form.trigger('submit'), form.trigger('submit')])
  await flushPromises()
  expect(adapter).toHaveBeenCalledTimes(1)
  expect(adapter.mock.calls[0][0].url).toBe('/auth/reset-password')
  expect(JSON.parse(adapter.mock.calls[0][0].data)).toEqual({ email, token: 'test-link', new_password: password })
  expect(page.find('form').exists()).toBe(false)
  expect(page.text()).toContain(zh.auth.passwordResetSuccess)
})

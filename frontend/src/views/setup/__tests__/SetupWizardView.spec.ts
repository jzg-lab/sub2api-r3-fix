import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { viewGlobals } from '@/__tests__/view'
import zh from '@/i18n/locales/zh'
import SetupWizardView from '../SetupWizardView.vue'

const api = vi.hoisted(() => ({ testDatabase: vi.fn(), testRedis: vi.fn(), install: vi.fn() }))
vi.mock('@/api/setup', () => api)
enableAutoUnmount(afterEach)
beforeEach(() => {
  vi.useFakeTimers()
  vi.stubGlobal('fetch', vi.fn())
})
afterEach(() => {
  vi.unstubAllGlobals()
  vi.useRealTimers()
  vi.resetAllMocks()
})
const status = zh.setup.status
function setup() {
  const global = viewGlobals()
  const page = mount(SetupWizardView, { global: { ...global, stubs: { ...global.stubs, Select: true } } })
  const button = (label: string) => page.findAll('button').find(b => b.text() === label)!
  const click = async (label: string) => {
    await button(label).trigger('click')
    await flushPromises()
  }
  const next = () => click(zh.common.next)
  const blocked = () => expect(button(zh.common.next).attributes('disabled')).toBeDefined()
  return { page, button, click, next, blocked }
}

it('only offers Redis TLS in the Redis step and requires a new check after settings change', async () => {
  const { page, click, next, blocked } = setup()
  expect(page.find('[role=switch]').exists()).toBe(false)
  blocked()
  api.testDatabase.mockRejectedValueOnce({ response: { data: { detail: 'database offline' } } })
  await click(status.testConnection)
  expect(page.text()).toContain('database offline')
  blocked()
  await click(status.testConnection)
  await page.get('[placeholder="5432"]').setValue('5433')
  blocked()
  await click(status.testConnection)
  await next()
  blocked()
  await click(status.testConnection)
  await page.get('[role=switch]').trigger('click')
  blocked()
  await click(status.testConnection)
  expect(api.testRedis).toHaveBeenLastCalledWith(expect.objectContaining({ enable_tls: true }))
  await next()
  expect(page.text()).toContain(zh.setup.admin.title)
})

it('discards a successful check for an address edited while the request was pending', async () => {
  let finish!: () => void
  api.testDatabase.mockReturnValueOnce(new Promise<void>(resolve => { finish = resolve }))
  const { page, click, blocked } = setup()
  await click(status.testConnection)
  await page.get('[placeholder="localhost"]').setValue('new-database.invalid')
  finish()
  await flushPromises()
  blocked()
  expect(page.text()).not.toContain(status.success)
})

it('requires matching admin passwords, retries installation, then waits for explicit readiness', async () => {
  const { page, click, next, blocked } = setup()
  for (let i = 0; i < 2; i++) {
    await click(status.testConnection)
    await next()
  }
  const [email, password, repeat] = page.findAll('input')
  await email.setValue('admin@example.com')
  await password.setValue('short')
  await repeat.setValue('short')
  blocked()
  await password.setValue('fixture-admin')
  blocked()
  await repeat.setValue('fixture-admin')
  await next()
  expect(page.text()).toContain('admin@example.com')
  expect(page.text()).not.toContain('fixture-admin')
  api.install.mockRejectedValueOnce(new Error('setup failed'))
  await click(status.completeInstallation)
  expect(page.text()).toContain('setup failed')
  vi.mocked(fetch).mockResolvedValueOnce(Response.json({ code: 0, data: {} }))
    .mockResolvedValueOnce(Response.json({ code: 1, data: { needs_setup: false } }))
    .mockResolvedValueOnce(Response.json({ code: 0, data: { needs_setup: false } }))
  await click(status.completeInstallation)
  expect(api.install).toHaveBeenCalledWith(expect.objectContaining({
    admin: { email: 'admin@example.com', password: 'fixture-admin' },
    server: { host: '0.0.0.0', port: Number(location.port), mode: 'release' }
  }))
  await vi.advanceTimersByTimeAsync(3000)
  expect(page.text()).toContain(status.restarting)
  await vi.advanceTimersByTimeAsync(1000)
  expect(page.text()).toContain(status.restarting)
  await vi.advanceTimersByTimeAsync(1000)
  expect(page.text()).toContain(status.redirecting)
  expect(fetch).toHaveBeenLastCalledWith(location.origin + '/setup/status', expect.objectContaining({ method: 'GET', cache: 'no-store' }))
  page.unmount()
  await vi.advanceTimersByTimeAsync(1500)
})

it('ignores failures for superseded credentials and runs one connection check at a time', async () => {
  const { page, button, click, blocked } = setup()
  let reject!: (error: Error) => void
  api.testDatabase.mockReturnValueOnce(new Promise((_, fail) => { reject = fail }))
  const test = button(status.testConnection)
  await Promise.all([test.trigger('click'), test.trigger('click')])
  await page.get('[placeholder="localhost"]').setValue('current.invalid')
  reject(new Error('old connection failed'))
  await flushPromises()
  expect(page.text()).not.toContain('old connection failed')
  expect(api.testDatabase).toHaveBeenCalledExactlyOnceWith(expect.objectContaining({ host: 'localhost' }))
  blocked()
  api.testDatabase.mockRejectedValueOnce({ response: { data: { message: 'database down' } } })
  await click(status.testConnection)
  expect(page.text()).toContain('database down')
  api.testDatabase.mockRejectedValueOnce(new Error('connection refused'))
  await click(status.testConnection)
  expect(page.text()).toContain('connection refused')
  blocked()
})

async function installed() {
  const { page, next, click, button } = setup()
  for (let i = 0; i < 2; i++) {
    await click(status.testConnection)
    await next()
  }
  const [email, password, repeat] = page.findAll('input')
  await email.setValue('admin@example.com')
  await password.setValue('fixture-admin')
  await repeat.setValue('fixture-admin')
  await next()
  const install = button(status.completeInstallation)
  await Promise.all([install.trigger('click'), install.trigger('click')])
  await flushPromises()
  expect(api.install).toHaveBeenCalledTimes(1)
  return page
}

it('does not start a restart probe after leaving the wizard during the initial delay', async () => {
  const page = await installed()
  page.unmount()
  await vi.advanceTimersByTimeAsync(65000)
  expect(fetch).not.toHaveBeenCalled()
})

it('redirects to login once after a confirmed restart', async () => {
  vi.mocked(fetch).mockResolvedValue(Response.json({ code: 0, data: { needs_setup: false } }))
  const page = await installed()
  await vi.advanceTimersByTimeAsync(3000)
  expect(page.text()).toContain(status.redirecting)
  const location = { href: '/setup' }
  vi.stubGlobal('window', { location })
  try {
    await vi.advanceTimersByTimeAsync(1499)
    expect(location.href).toBe('/setup')
    await vi.advanceTimersByTimeAsync(1)
    expect(location.href).toBe('/login')
    expect(fetch).toHaveBeenCalledOnce()
  } finally {
    vi.unstubAllGlobals()
  }
})

it('waits through a restart and stops polling when unmounted', async () => {
  vi.mocked(fetch).mockRejectedValueOnce(new Error('restarting'))
    .mockResolvedValueOnce(new Response('', { status: 503 }))
    .mockResolvedValueOnce(Response.json({ code: 0, data: { needs_setup: true } }))
  const page = await installed()
  await vi.advanceTimersByTimeAsync(5000)
  expect(page.text()).toContain(status.restarting)
  page.unmount()
  await vi.advanceTimersByTimeAsync(90000)
  expect(fetch).toHaveBeenCalledTimes(3)
})

it('offers manual refresh instead of spinning indefinitely when the service never restarts', async () => {
  vi.mocked(fetch).mockRejectedValue(new Error('offline'))
  const page = await installed()
  await vi.advanceTimersByTimeAsync(65000)
  expect(fetch).toHaveBeenCalledTimes(60)
  expect(page.text()).toContain(status.timeout)
  expect(page.text()).not.toContain(status.restarting)
  expect(page.findAll('button').map(b => b.text())).not.toContain(status.completeInstallation)
})

it.each(['unmount', 'timeout'])('aborts a hung restart probe on %s', async action => {
  vi.mocked(fetch).mockImplementationOnce((_, options) => new Promise((_, reject) => {
    options?.signal?.addEventListener('abort', () => reject(new Error('aborted')))
  }))
  const page = await installed()
  await vi.advanceTimersByTimeAsync(3000)
  const signal = vi.mocked(fetch).mock.calls[0][1]?.signal
  if (action === 'unmount') page.unmount()
  else await vi.advanceTimersByTimeAsync(62000)
  expect(signal?.aborted).toBe(true)
  expect(fetch).toHaveBeenCalledOnce()
  if (action === 'timeout') expect(page.text()).toContain(status.timeout)
})

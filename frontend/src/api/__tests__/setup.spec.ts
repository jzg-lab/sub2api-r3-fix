import { beforeEach, expect, it, vi } from 'vitest'
import { getSetupStatus, install, testDatabase, testRedis } from '../setup'

const http = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }))
vi.mock('axios', () => ({ default: { create: () => http } }))
vi.mock('@/i18n', () => ({ i18n: { global: { t: (key: string) => key } } }))
beforeEach(() => { vi.resetAllMocks() })

const database = { host: 'localhost', port: 5432, user: 'test', password: '', dbname: 'test', sslmode: 'disable' }
const redis = { host: 'localhost', port: 6379, username: '', password: '', db: 0, enable_tls: true }
const config = { database, redis, admin: { email: 'admin@example.com', password: 'fixture-admin' },
  server: { host: 'localhost', port: 8080, mode: 'release' } }

it.each([
  ['an HTML fallback', '<html>index</html>'],
  ['a missing payload', { code: 0 }],
  ['an empty object', { code: 0, data: {} }],
  ['an error envelope', { code: 1, data: { message: 'failed', needs_setup: false, restart: true } }]
])('does not treat HTTP 200 with %s as a successful setup step', async (_, data) => {
  http.get.mockResolvedValue({ data })
  http.post.mockResolvedValue({ data })
  await expect(getSetupStatus()).rejects.toThrow('setup.status.invalidResponse')
  await expect(testDatabase(database)).rejects.toThrow('setup.status.invalidResponse')
  await expect(testRedis(redis)).rejects.toThrow('setup.status.invalidResponse')
  await expect(install(config)).rejects.toThrow('setup.status.invalidResponse')
})

it('requires the status and restart flags to be explicit booleans', async () => {
  http.get.mockResolvedValue({ data: { code: 0, data: { needs_setup: 'false' } } })
  http.post.mockResolvedValue({ data: { code: 0, data: { message: 'done', restart: false } } })
  await expect(getSetupStatus()).rejects.toThrow()
  await expect(install(config)).rejects.toThrow()
})

it('uses the independent setup endpoints and accepts the Go success envelope', async () => {
  const status = { needs_setup: true, step: 'welcome' }
  const result = { message: 'installed', restart: true }
  http.get.mockResolvedValue({ data: { code: 0, data: status } })
  http.post.mockResolvedValue({ data: { code: 0, data: { message: 'Connection successful' } } })
  expect(await getSetupStatus()).toEqual(status)
  expect(http.get).toHaveBeenCalledWith('/setup/status')
  await testDatabase(database)
  await testRedis(redis)
  http.post.mockResolvedValueOnce({ data: { code: 0, data: result } })
  expect(await install(config)).toEqual(result)
  expect(http.post.mock.calls).toEqual([['/setup/test-db', database], ['/setup/test-redis', redis], ['/setup/install', config]])
})

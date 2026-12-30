import { afterAll, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import router from '@/router'
import { initI18n } from '@/i18n'

const { auth, app, compliance, setup } = vi.hoisted(() => ({
  auth: {
    isAuthenticated: false, isAdmin: false, isSimpleMode: false, hasPendingAuthSession: false,
    user: { enterprise: false }, checkAuth: vi.fn()
  },
  app: {
    siteName: 'Test', backendModeEnabled: false, publicSettingsLoaded: true,
    cachedPublicSettings: {} as Record<string, unknown>, fetchPublicSettings: vi.fn()
  },
  compliance: { initialized: true, fetchStatus: vi.fn(), requireAcknowledgement: vi.fn() },
  setup: vi.fn()
}))

vi.mock('@/stores/auth', () => ({ useAuthStore: () => auth }))
vi.mock('@/stores/app', () => ({ useAppStore: () => app }))
vi.mock('@/stores/adminSettings', () => ({ useAdminSettingsStore: () => ({ customMenuItems: [] }) }))
vi.mock('@/stores/adminCompliance', () => ({ useAdminComplianceStore: () => compliance }))
vi.mock('@/api/setup', () => ({ getSetupStatus: setup }))
vi.mock('@/composables/useRoutePrefetch', () => ({ useRoutePrefetch: () => ({ triggerPrefetch: vi.fn() }) }))

beforeAll(async () => {
  await initI18n()
  vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
})
afterAll(() => { vi.restoreAllMocks() })
beforeEach(() => {
  vi.clearAllMocks()
  auth.isAuthenticated = false
  auth.isAdmin = false
  auth.isSimpleMode = false
  auth.hasPendingAuthSession = false
  auth.user.enterprise = false
  app.backendModeEnabled = false
  app.publicSettingsLoaded = true
  app.cachedPublicSettings = {}
  compliance.initialized = true
  setup.mockResolvedValue({ needs_setup: true })
})

// Resolve and follow redirects through the registered routes, including legacy bookmarks.
async function visit(url: string, expected = url) {
  const { path, query, hash } = router.resolve(url)
  await router.push({ path, query, hash, force: true })
  const landed = router.currentRoute.value
  expect(landed.name).not.toBe('NotFound')
  expect(landed.path).toBe(expected)
  return landed
}

describe('authentication and role changes', () => {
  it.each(['/dashboard', '/admin/dashboard', '/admin/users', '/teams/16', '/settings/mcp'])(
    'keeps the original destination for a guest visiting %s', async path => {
      const url = path + '?view=details#section'
      const login = await visit(url, '/login')
      expect(login.query.redirect).toBe(url)
    }
  )

  it.each(['/login', '/register', '/home'])('permits guest access to %s', async path => {
    await visit(path)
    auth.isAuthenticated = true
    await visit(path, path === '/home' ? path : '/dashboard')
    auth.isAdmin = true
    await visit(path, path === '/home' ? path : '/admin/dashboard')
  })

  it('requires an administrator on every admin page', async () => {
    const pages = router.getRoutes().filter(route => route.path.startsWith('/admin/') && !route.redirect)
    expect(pages.length).toBeGreaterThan(0)
    for (const page of pages) {
      expect(page.meta, page.path).toMatchObject({ requiresAuth: true, requiresAdmin: true })
    }
    auth.isAuthenticated = true
    await visit('/dashboard')
    await visit('/admin/dashboard', '/dashboard')
    await visit('/admin/users', '/dashboard')
    auth.isAdmin = true
    await visit('/admin/dashboard')
    await visit('/dashboard')
  })

  it('keeps the acknowledgement dialog active on an administrator lock', async () => {
    auth.isAuthenticated = auth.isAdmin = true
    compliance.initialized = false
    const metadata = { version: 'fixture' }
    compliance.fetchStatus.mockRejectedValueOnce({ status: 423, code: 'ADMIN_COMPLIANCE_ACK_REQUIRED', metadata })
    await visit('/admin/dashboard')
    expect(compliance.requireAcknowledgement).toHaveBeenCalledExactlyOnceWith(metadata)
  })

  it('keeps enterprise statements and personal benefits separate', async () => {
    auth.isAuthenticated = true
    await visit('/enterprise/billing', '/dashboard')
    auth.user.enterprise = true
    await visit('/enterprise/billing')
    for (const path of ['/teams/42', '/activities', '/vip', '/subscriptions', '/affiliate']) {
      await visit(path, '/dashboard')
    }
    await visit('/keys')
  })
})

describe('simple mode', () => {
  it('retains key and check-in access while hiding personal billing and team features', async () => {
    auth.isAuthenticated = auth.isSimpleMode = true
    for (const path of ['/subscriptions', '/redeem', '/teams', '/teams/5', '/activities']) {
      await visit(path, '/dashboard')
    }
    await visit('/keys')
    await visit('/activities/checkin')
  })

  it('distinguishes group configuration from subscription management, including old URLs', async () => {
    auth.isAuthenticated = auth.isAdmin = auth.isSimpleMode = true
    await visit('/admin/groups')
    for (const path of ['/admin/groups/subscriptions', '/admin/subscriptions', '/admin/teams', '/admin/activities', '/admin/redeem']) {
      await visit(path, '/admin/dashboard')
    }
  })
})

describe('backend mode', () => {
  beforeEach(() => { app.backendModeEnabled = true })
  it.each([
    '/login', '/key-usage', '/payment/result', '/payment/airwallex', '/legal/admin-compliance',
    '/auth/callback', '/auth/linuxdo/callback', '/auth/dingtalk/callback', '/auth/dingtalk/email-completion',
    '/auth/oidc/callback', '/auth/wechat/callback', '/auth/wechat/payment/callback'
  ])('preserves the public route %s', async path => { await visit(path) })

  it.each(['/register', '/email-verify'])('requires a pending flow for %s', async path => {
    await visit(path, '/login')
    auth.hasPendingAuthSession = true
    await visit(path)
  })

  it('does not loop between login and dashboard', async () => {
    await visit('/home', '/login')
    auth.isAuthenticated = true
    await visit('/dashboard', '/login')
    await visit('/login')
    await visit('/key-usage')
    await visit('/model-plaza', '/login')
    auth.isAdmin = true
    await visit('/login', '/admin/dashboard')
    await visit('/admin/dashboard')
  })

  it('keeps setup reachable until the server explicitly reports completion', async () => {
    await visit('/setup')
    setup.mockRejectedValueOnce(new Error('starting'))
    await visit('/setup')
    setup.mockResolvedValueOnce({})
    await visit('/setup')
    setup.mockResolvedValue({ needs_setup: false })
    await visit('/setup', '/login')
    auth.isAuthenticated = auth.isAdmin = true
    await visit('/setup', '/admin/dashboard')
  })
})

it('checks the model plaza settings before allowing public or authenticated navigation', async () => {
  app.publicSettingsLoaded = false
  app.fetchPublicSettings.mockImplementationOnce(async () => {
    app.publicSettingsLoaded = true
    app.cachedPublicSettings = { model_plaza_require_auth: true }
  })
  const login = await visit('/model-plaza?q=text', '/login')
  expect(login.query.redirect).toBe('/model-plaza?q=text')
  auth.isAuthenticated = true
  await visit('/model-plaza')
  app.cachedPublicSettings = { model_plaza_enabled: false }
  await visit('/model-plaza', '/dashboard')
  auth.isAdmin = true
  await visit('/model-plaza', '/admin/dashboard')
  auth.isAuthenticated = auth.isAdmin = false
  await visit('/model-plaza', '/home')
})

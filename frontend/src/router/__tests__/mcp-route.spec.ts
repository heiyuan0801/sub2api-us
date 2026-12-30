import { afterEach, describe, expect, it, vi } from 'vitest'

const state = vi.hoisted(() => ({ signedIn: false, payment: true }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ checkAuth: vi.fn(), isAuthenticated: state.signedIn, isAdmin: false, isSimpleMode: false }) }))
vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    siteName: 'Sub2API', backendModeEnabled: false, publicSettingsLoaded: true,
    cachedPublicSettings: { payment_enabled: state.payment }
  })
}))
vi.mock('@/stores/adminSettings', () => ({ useAdminSettingsStore: () => ({ customMenuItems: [] }) }))
vi.mock('@/stores/adminCompliance', () => ({ useAdminComplianceStore: () => ({}) }))
vi.mock('@/composables/useNavigationLoading', () => ({
  useNavigationLoadingState: () => ({ startNavigation: vi.fn(), endNavigation: vi.fn() })
}))
vi.mock('@/composables/useRoutePrefetch', () => ({ useRoutePrefetch: () => ({ triggerPrefetch: vi.fn() }) }))
vi.mock('@/views/auth/LoginView.vue', () => ({ default: { template: '<div>Login</div>' } }))
vi.mock('@/views/user/PaymentView.vue', () => ({ default: { template: '<div>Purchase</div>' } }))
vi.mock('@/views/user/RedeemView.vue', () => ({ default: { template: '<div>Redeem</div>' } }))
vi.mock('@/router/title', () => ({ resolveRouteDocumentTitle: () => 'MCP OAuth' }))

afterEach(() => {
  state.signedIn = false
  state.payment = true
  vi.restoreAllMocks()
})

describe('MCP OAuth route', () => {
  it('requires login and preserves the entire authorization query in the login redirect', async () => {
    vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
    const { default: router } = await import('@/router')
    const record = router.getRoutes().find(route => route.name === 'MCPOAuthAuthorize')
    expect(record?.path).toBe('/oauth/mcp/authorize')
    expect(record?.meta.requiresAuth).toBe(true)
    expect(record?.meta.requiresAdmin).toBe(false)
    const path = '/oauth/mcp/authorize?' + new URLSearchParams({
      response_type: 'code', client_id: 'desktop', redirect_uri: 'http://127.0.0.1:54321/callback',
      resource: 'https://api.example.com/api/v1/mcp', state: 'a+b&x=1',
      code_challenge: 'a'.repeat(43), code_challenge_method: 'S256'
    }).toString()
    await router.push(path)
    expect(router.currentRoute.value.path).toBe('/login')
    expect(router.currentRoute.value.query.redirect).toBe(path)
  })
})

describe('Desktop authorization route', () => {
  it('requires sign-in before resolving the desktop recharge destination', async () => {
    vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
    const { default: router } = await import('@/router')
    await router.push('/desktop/recharge')
    expect(router.currentRoute.value.path).toBe('/login')
    expect(router.currentRoute.value.query.redirect).toBe('/desktop/recharge')
  })

  it.each([[true, '/purchase'], [false, '/redeem']] as const)(
    'opens the desktop recharge page when payment is %s', async (payment, target) => {
      vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
      state.signedIn = true
      state.payment = payment
      const { default: router } = await import('@/router')
      await router.push('/desktop/recharge?redirect=https://example.com/')
      expect(router.currentRoute.value.fullPath).toBe(target)
    }
  )

  it('preserves the desktop authorization request on the login page', async () => {
    vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
    const { default: router } = await import('@/router')
    const record = router.getRoutes().find(route => route.name === 'DesktopAuthorize')
    expect(record?.path).toBe('/desktop/authorize')
    expect(record?.meta.requiresAuth).toBe(true)
    expect(record?.meta.requiresAdmin).toBe(false)
    const path = '/desktop/authorize?request_id=' + 'a'.repeat(43)
    await router.push(path)
    expect(router.currentRoute.value.path).toBe('/login')
    expect(router.currentRoute.value.query.redirect).toBe(path)
  })

  it('preserves the mobile OAuth authorization query on the login page', async () => {
    vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
    const { default: router } = await import('@/router')
    const record = router.getRoutes().find(route => route.name === 'MobileOAuthAuthorize')
    expect(record?.path).toBe('/oauth/authorize')
    expect(record?.meta.requiresAuth).toBe(true)
    expect(record?.meta.requiresAdmin).toBe(false)
    const path = '/oauth/authorize?' + new URLSearchParams({
      response_type: 'code',
      client_id: 'openmo-ios',
      redirect_uri: 'openmo://auth',
      state: 'mobile-state',
      code_challenge: 'a'.repeat(43),
      code_challenge_method: 'S256',
      scope: 'profile offline_access devices billing:read'
    }).toString()
    await router.push(path)
    expect(router.currentRoute.value.path).toBe('/login')
    expect(router.currentRoute.value.query.redirect).toBe(path)
  })
})

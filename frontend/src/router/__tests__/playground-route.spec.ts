import { afterEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({ checkAuth: vi.fn(), isAuthenticated: false, isAdmin: false, isSimpleMode: false }),
}))
vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ siteName: 'Sub2API', backendModeEnabled: false, cachedPublicSettings: null }),
}))
vi.mock('@/stores/adminSettings', () => ({ useAdminSettingsStore: () => ({ customMenuItems: [] }) }))
vi.mock('@/stores/adminCompliance', () => ({ useAdminComplianceStore: () => ({}) }))
vi.mock('@/composables/useNavigationLoading', () => ({
  useNavigationLoadingState: () => ({ startNavigation: vi.fn(), endNavigation: vi.fn() }),
}))
vi.mock('@/composables/useRoutePrefetch', () => ({ useRoutePrefetch: () => ({ triggerPrefetch: vi.fn() }) }))
vi.mock('@/views/auth/LoginView.vue', () => ({ default: { template: '<div>Login</div>' } }))

afterEach(() => {
  vi.restoreAllMocks()
})

describe('Playground & overseas compliance routes', () => {
  it('registers /playground as an authenticated user route and redirects anonymous users to login', async () => {
    vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
    const { default: router } = await import('@/router')

    const record = router.getRoutes().find(route => route.name === 'Playground')
    expect(record?.path).toBe('/playground')
    expect(record?.meta.requiresAuth).toBe(true)
    expect(record?.meta.requiresAdmin).toBe(false)
    expect(record?.meta.titleKey).toBe('nav.playground')

    await router.push('/playground')
    expect(router.currentRoute.value.path).toBe('/login')
    expect(router.currentRoute.value.query.redirect).toBe('/playground')
  })

  it('registers /privacy and /refund-policy as public routes', async () => {
    const { default: router } = await import('@/router')
    const privacy = router.getRoutes().find(route => route.name === 'PrivacyPolicy')
    const refund = router.getRoutes().find(route => route.name === 'RefundPolicy')

    expect(privacy?.path).toBe('/privacy')
    expect(privacy?.meta.requiresAuth).toBe(false)
    expect(refund?.path).toBe('/refund-policy')
    expect(refund?.meta.requiresAuth).toBe(false)
  })

  it('registers /teams and /teams/invite/:token as authenticated user routes', async () => {
    const { default: router } = await import('@/router')
    const teams = router.getRoutes().find(route => route.name === 'Teams')
    const invite = router.getRoutes().find(route => route.name === 'TeamInviteAccept')

    expect(teams?.path).toBe('/teams')
    expect(teams?.meta.requiresAuth).toBe(true)
    expect(teams?.meta.requiresAdmin).toBe(false)
    expect(teams?.meta.titleKey).toBe('nav.teams')

    expect(invite?.path).toBe('/teams/invite/:token')
    expect(invite?.meta.requiresAuth).toBe(true)
    expect(invite?.meta.requiresAdmin).toBe(false)
    expect(invite?.meta.titleKey).toBe('teams.invitePage.title')
  })
})

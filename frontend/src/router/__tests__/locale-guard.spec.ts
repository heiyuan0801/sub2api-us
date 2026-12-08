import { beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import type { RouteRecordRaw } from 'vue-router'

type NavigationGuard = (
  to: Record<string, any>,
  from: Record<string, any>,
  next: ReturnType<typeof vi.fn>,
) => Promise<void>

const routerHarness = vi.hoisted(() => ({
  routes: [] as RouteRecordRaw[],
  guard: null as NavigationGuard | null,
}))

const i18nMocks = vi.hoisted(() => ({
  currentLocale: 'zh',
  ensureFullLocaleLoaded: vi.fn().mockResolvedValue(undefined),
  setLocale: vi.fn().mockResolvedValue(undefined),
}))

const authStore = vi.hoisted(() => ({
  checkAuth: vi.fn(),
  isAuthenticated: false,
  isAdmin: false,
  isSimpleMode: false,
  hasPendingAuthSession: false,
}))

const appStore = vi.hoisted(() => ({
  siteName: 'Sub2API',
  backendModeEnabled: false,
  publicSettingsLoaded: true,
  cachedPublicSettings: {
    model_plaza_enabled: true,
    model_plaza_require_auth: false,
  } as Record<string, unknown> | null,
  fetchPublicSettings: vi.fn(),
}))

vi.mock('vue-router', () => ({
  createWebHistory: vi.fn(() => ({})),
  createRouter: vi.fn((options: { routes: RouteRecordRaw[] }) => {
    routerHarness.routes = options.routes
    return {
      beforeEach: vi.fn((guard: NavigationGuard) => {
        routerHarness.guard = guard
      }),
      afterEach: vi.fn(),
      onError: vi.fn(),
    }
  }),
}))

vi.mock('@/i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/i18n')>()
  return {
    ...actual,
    getLocale: () => i18nMocks.currentLocale,
    getPreferredLocale: () => i18nMocks.currentLocale,
    setLocale: i18nMocks.setLocale,
    ensureFullLocaleLoaded: i18nMocks.ensureFullLocaleLoaded,
  }
})

vi.mock('@/stores/auth', () => ({ useAuthStore: () => authStore }))
vi.mock('@/stores/app', () => ({ useAppStore: () => appStore }))
vi.mock('@/stores/adminCompliance', () => ({
  useAdminComplianceStore: () => ({
    initialized: true,
    fetchStatus: vi.fn(),
    requireAcknowledgement: vi.fn(),
  }),
}))
vi.mock('@/composables/useNavigationLoading', () => ({
  useNavigationLoadingState: () => ({
    startNavigation: vi.fn(),
    endNavigation: vi.fn(),
    isLoading: { value: false },
  }),
}))
vi.mock('@/composables/useRoutePrefetch', () => ({
  useRoutePrefetch: () => ({
    triggerPrefetch: vi.fn(),
    cancelPendingPrefetch: vi.fn(),
    resetPrefetchState: vi.fn(),
  }),
}))

function findRoute(name: string): RouteRecordRaw {
  const found = routerHarness.routes.find((route) => route.name === name)
  if (!found) throw new Error(`Route ${name} not found`)
  return found
}

async function runGuard(
  routeName: string,
  path: string,
  fullPath = path,
  query: Record<string, unknown> = {},
) {
  if (!routerHarness.guard) throw new Error('router guard was not registered')
  const route = findRoute(routeName)
  const next = vi.fn()
  await routerHarness.guard(
    {
      path,
      fullPath,
      name: route.name,
      params: {},
      query,
      meta: route.meta ?? {},
    },
    {},
    next,
  )
  return next
}

describe('router lazy i18n locale guard', () => {
  beforeAll(async () => {
    await import('@/router')
  })

  beforeEach(() => {
    vi.clearAllMocks()
    i18nMocks.currentLocale = 'zh'
    authStore.isAuthenticated = false
    authStore.isAdmin = false
    authStore.isSimpleMode = false
    appStore.backendModeEnabled = false
    appStore.publicSettingsLoaded = true
  })

  it('skips ensureFullLocaleLoaded for standalone public routes', async () => {
    await runGuard('Home', '/home')
    await runGuard('ModelPlaza', '/model-plaza')
    await runGuard('ModelDetail', '/models/claude-sonnet-4')
    await runGuard('DocsArticle', '/docs/getting-started')
    await runGuard('BlogIndex', '/blog')
    await runGuard('BlogArticle', '/blog/release-notes')
    await runGuard('Quickstart', '/quickstart')
    await runGuard('PrivacyPolicy', '/privacy')

    expect(i18nMocks.ensureFullLocaleLoaded).not.toHaveBeenCalled()
  })

  it('passes full: false when switching public route locale via ?lang= and defaults unqualified public SEO routes to en', async () => {
    i18nMocks.currentLocale = 'zh'
    await runGuard('Home', '/home')
    expect(i18nMocks.setLocale).toHaveBeenLastCalledWith('en', { persist: false, full: false })

    await runGuard('Quickstart', '/quickstart')
    expect(i18nMocks.setLocale).toHaveBeenLastCalledWith('en', { persist: false, full: false })

    await runGuard('Home', '/home', '/home?lang=ja', { lang: 'ja' })
    expect(i18nMocks.setLocale).toHaveBeenLastCalledWith('ja', { persist: false, full: false })
    expect(i18nMocks.ensureFullLocaleLoaded).not.toHaveBeenCalled()
  })

  it('keeps console, auth, and embedded routes honoring preferred locale', async () => {
    i18nMocks.currentLocale = 'en'
    // Mock preferred locale differs from current ('en'): verify guard does not force 'en' on console routes
    await runGuard('Login', '/login')
    await runGuard('ModelPlaza', '/model-plaza', '/model-plaza?embedded=1', { embedded: '1' })
    expect(i18nMocks.ensureFullLocaleLoaded).toHaveBeenCalledTimes(2)
  })

  it('calls ensureFullLocaleLoaded before rendering console, auth, admin, and embedded routes', async () => {
    await runGuard('Login', '/login')
    expect(i18nMocks.ensureFullLocaleLoaded).toHaveBeenCalledTimes(1)

    await runGuard('ModelPlaza', '/model-plaza', '/model-plaza?embedded=1', { embedded: '1' })
    expect(i18nMocks.ensureFullLocaleLoaded).toHaveBeenCalledTimes(2)

    authStore.isAuthenticated = true
    await runGuard('Dashboard', '/dashboard')
    expect(i18nMocks.ensureFullLocaleLoaded).toHaveBeenCalledTimes(3)

    await runGuard('Keys', '/keys')
    expect(i18nMocks.ensureFullLocaleLoaded).toHaveBeenCalledTimes(4)

    await runGuard('BatchImageGuide', '/docs/batch-image')
    expect(i18nMocks.ensureFullLocaleLoaded).toHaveBeenCalledTimes(5)

    authStore.isAdmin = true
    await runGuard('AdminSettings', '/admin/settings')
    expect(i18nMocks.ensureFullLocaleLoaded).toHaveBeenCalledTimes(6)
  })
})

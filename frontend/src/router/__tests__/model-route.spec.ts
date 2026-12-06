import { beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import type { RouteRecordRaw } from 'vue-router'
import { localeHasPublicUrl, localizedPublicPath } from '@/i18n/localeConfig'

type NavigationGuard = (
  to: Record<string, any>,
  from: Record<string, any>,
  next: ReturnType<typeof vi.fn>,
) => Promise<void>

const routerHarness = vi.hoisted(() => ({
  routes: [] as RouteRecordRaw[],
  guard: null as NavigationGuard | null,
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

function runGuard(route: RouteRecordRaw, path: string, query: Record<string, unknown> = {}) {
  if (!routerHarness.guard) throw new Error('router guard was not registered')
  const next = vi.fn()
  const navigation = routerHarness.guard(
    {
      path,
      fullPath: path,
      name: route.name,
      params: { modelId: path.replace(/^\/models\//, '') },
      query,
      meta: route.meta ?? {},
    },
    {},
    next,
  )
  return { navigation, next }
}

describe('model detail route, redirects, and locale URLs', () => {
  beforeAll(async () => {
    await import('@/router')
  })

  beforeEach(() => {
    authStore.isAuthenticated = false
    authStore.isAdmin = false
    authStore.isSimpleMode = false
    authStore.hasPendingAuthSession = false
    appStore.backendModeEnabled = false
    appStore.publicSettingsLoaded = true
    appStore.cachedPublicSettings = {
      model_plaza_enabled: true,
      model_plaza_require_auth: false,
    }
  })

  it('registers ModelDetail at /models/:modelId(.+) while preserving /models redirect to /model-plaza', () => {
    const modelsRedirect = routerHarness.routes.find((r) => r.path === '/models')
    const modelDetail = routerHarness.routes.find((r) => r.name === 'ModelDetail')

    expect(modelsRedirect).toBeDefined()
    expect(typeof modelsRedirect?.redirect).toBe('function')
    expect(modelDetail?.path).toBe('/models/:modelId(.+)')
    expect(modelDetail?.meta?.requiresAuth).toBe(false)
  })

  it('treats /models/:modelId URLs as localized public URLs', () => {
    expect(localeHasPublicUrl('/models/claude-sonnet-4-6')).toBe(true)
    expect(localeHasPublicUrl('/models/openai%2Fgpt-5.4')).toBe(true)
    expect(localizedPublicPath('/models/claude-sonnet-4-6', 'ja')).toBe('/models/claude-sonnet-4-6?lang=ja')
    expect(localizedPublicPath('/models/openai%2Fgpt-5.4', 'en')).toBe('/models/openai%2Fgpt-5.4')
  })

  it('allows public model detail pages and enforces model_plaza_require_auth and backend mode', async () => {
    const modelDetail = routerHarness.routes.find((r) => r.name === 'ModelDetail')!

    const open = runGuard(modelDetail, '/models/claude-sonnet-4-6')
    await open.navigation
    expect(open.next).toHaveBeenCalledWith()

    appStore.cachedPublicSettings = {
      model_plaza_enabled: true,
      model_plaza_require_auth: true,
    }
    const authRequired = runGuard(modelDetail, '/models/claude-sonnet-4-6')
    await authRequired.navigation
    expect(authRequired.next).toHaveBeenCalledWith({
      path: '/login',
      query: { redirect: '/models/claude-sonnet-4-6' },
    })

    appStore.cachedPublicSettings = {
      model_plaza_enabled: true,
      model_plaza_require_auth: false,
    }
    appStore.backendModeEnabled = true
    const backendBlocked = runGuard(modelDetail, '/models/claude-sonnet-4-6')
    await backendBlocked.navigation
    expect(backendBlocked.next).toHaveBeenCalledWith('/login')
  })
})

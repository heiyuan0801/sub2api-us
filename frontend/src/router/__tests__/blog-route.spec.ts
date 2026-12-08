import { beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import type { RouteRecordRaw } from 'vue-router'
import { getLocale, setLocale } from '@/i18n'

type NavigationGuard = (
  to: Record<string, any>,
  from: Record<string, any>,
  next: ReturnType<typeof vi.fn>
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
  cachedPublicSettings: null as Record<string, unknown> | null,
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

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => authStore,
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => appStore,
}))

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
      params: {},
      query,
      meta: route.meta ?? {},
    },
    {},
    next
  )
  return { navigation, next }
}

describe('blog routes and guards', () => {
  beforeAll(async () => {
    await import('@/router')
  })

  beforeEach(() => {
    authStore.isAuthenticated = false
    authStore.isAdmin = false
    authStore.isSimpleMode = false
    authStore.hasPendingAuthSession = false
    appStore.backendModeEnabled = false
  })

  it('registers BlogIndex, BlogArticle, and AdminBlog routes with expected paths and meta', () => {
    const blogIndex = routerHarness.routes.find((r) => r.name === 'BlogIndex')
    const blogArticle = routerHarness.routes.find((r) => r.name === 'BlogArticle')
    const adminBlog = routerHarness.routes.find((r) => r.name === 'AdminBlog')

    expect(blogIndex?.path).toBe('/blog')
    expect(blogIndex?.meta?.requiresAuth).toBe(false)
    expect(blogArticle?.path).toBe('/blog/:slug([a-z0-9%-]+)')
    expect(blogArticle?.meta?.requiresAuth).toBe(false)
    expect(adminBlog?.path).toBe('/admin/blog')
    expect(adminBlog?.meta?.requiresAuth).toBe(true)
    expect(adminBlog?.meta?.requiresAdmin).toBe(true)
  })

  it('allows public blog in normal mode and redirects unauthenticated visitors in backend mode', async () => {
    const blogIndex = routerHarness.routes.find((r) => r.name === 'BlogIndex')!
    const blogArticle = routerHarness.routes.find((r) => r.name === 'BlogArticle')!

    const normal = runGuard(blogIndex, '/blog')
    await normal.navigation
    expect(normal.next).toHaveBeenCalledWith()

    appStore.backendModeEnabled = true
    const blockedIndex = runGuard(blogIndex, '/blog')
    await blockedIndex.navigation
    expect(blockedIndex.next).toHaveBeenCalledWith('/login')

    const blockedArticle = runGuard(blogArticle, '/blog/release-notes')
    await blockedArticle.navigation
    expect(blockedArticle.next).toHaveBeenCalledWith('/login')
  })

  it('renders unqualified /blog deterministically in English regardless of browser locale and honors ?lang=', async () => {
    const blogIndex = routerHarness.routes.find((r) => r.name === 'BlogIndex')!
    const previousLocale = getLocale()
    const browserLanguages = vi.spyOn(navigator, 'languages', 'get').mockReturnValue(['zh-CN', 'fr-CA', 'en'])
    const preferenceKey = 'sub2api_locale'
    const previousPreference = localStorage.getItem(preferenceKey)
    localStorage.setItem(preferenceKey, 'zh')
    try {
      await setLocale('ja', { persist: false })
      await runGuard(blogIndex, '/blog').navigation
      expect(getLocale()).toBe('en')

      await runGuard(blogIndex, '/blog', { lang: 'fr' }).navigation
      expect(getLocale()).toBe('fr')

      await runGuard(blogIndex, '/blog', { lang: 'en' }).navigation
      expect(getLocale()).toBe('en')
    } finally {
      browserLanguages.mockRestore()
      if (previousPreference !== null) localStorage.setItem(preferenceKey, previousPreference)
      else localStorage.removeItem(preferenceKey)
      await setLocale(previousLocale, { persist: false })
    }
  })

  it('protects /admin/blog for admins only and allows admins in backend mode', async () => {
    const adminBlog = routerHarness.routes.find((r) => r.name === 'AdminBlog')!

    const guest = runGuard(adminBlog, '/admin/blog')
    await guest.navigation
    expect(guest.next).toHaveBeenCalledWith({
      path: '/login',
      query: { redirect: '/admin/blog' },
    })

    authStore.isAuthenticated = true
    authStore.isAdmin = false
    const nonAdmin = runGuard(adminBlog, '/admin/blog')
    await nonAdmin.navigation
    expect(nonAdmin.next).toHaveBeenCalledWith('/dashboard')

    authStore.isAdmin = true
    appStore.backendModeEnabled = true
    const admin = runGuard(adminBlog, '/admin/blog')
    await admin.navigation
    expect(admin.next).toHaveBeenCalledWith()
  })
})

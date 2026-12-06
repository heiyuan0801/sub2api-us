import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { reactive, ref } from 'vue'
import App from '@/App.vue'

const {
  getSetupStatus,
  replace,
  afterEachHooks,
  fetchPublicSettings,
  ensureFullLocaleLoaded,
  writePageHead,
} = vi.hoisted(() => ({
  getSetupStatus: vi.fn(),
  replace: vi.fn(),
  afterEachHooks: [] as Array<() => void>,
  fetchPublicSettings: vi.fn().mockResolvedValue(null),
  ensureFullLocaleLoaded: vi.fn().mockResolvedValue(undefined),
  writePageHead: vi.fn(),
}))

const routeState = reactive({
  path: '/home',
  fullPath: '/home',
  name: 'Home',
  query: {} as Record<string, any>,
  meta: {} as Record<string, any>,
})

vi.mock('vue-router', () => ({
  RouterView: { name: 'RouterView', template: '<div data-test="router-view" />' },
  useRouter: () => ({
    replace,
    afterEach: (cb: () => void) => afterEachHooks.push(cb),
  }),
  useRoute: () => routeState,
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ locale: ref('en') }),
}))

vi.mock('@arco-design/web-vue/es/config-provider', () => ({
  default: { name: 'AConfigProvider', template: '<div><slot /></div>' },
}))

vi.mock('@/plugins/arco', () => ({
  defaultArcoLocale: {},
  loadArcoLocale: vi.fn().mockResolvedValue({}),
}))

vi.mock('@/api/setup', () => ({
  getSetupStatus,
}))

vi.mock('@/i18n', () => ({
  getLocale: () => 'en',
  ensureFullLocaleLoaded,
}))

vi.mock('@/utils/publicSeo', () => ({
  indexablePublicQuery: () => true,
  localizedSeoCopy: () => ({ title: 'Home', description: 'Desc' }),
  publicRouteSeo: () => null,
  writePageHead,
}))

vi.mock('@/router/title', () => ({
  resolveRouteDocumentTitle: () => 'Sub2API',
}))

vi.mock('@/utils/branding', () => ({
  updateFavicon: vi.fn(),
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => reactive({
    siteName: 'Sub2API',
    siteLogo: '',
    cachedPublicSettings: null,
    backendModeEnabled: false,
    fetchPublicSettings,
  }),
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => reactive({
    isAuthenticated: false,
    isAdmin: false,
  }),
}))

vi.mock('@/stores/subscriptions', () => ({
  useSubscriptionStore: () => ({
    fetchActiveSubscriptions: vi.fn().mockResolvedValue(undefined),
    startPolling: vi.fn(),
    clear: vi.fn(),
  }),
}))

vi.mock('@/stores/announcements', () => ({
  useAnnouncementStore: () => reactive({
    currentPopup: null,
    fetchAnnouncements: vi.fn(),
    reset: vi.fn(),
  }),
}))

vi.mock('@/stores/adminCompliance', () => ({
  useAdminComplianceStore: () => reactive({
    shouldShow: false,
    fetchStatus: vi.fn().mockResolvedValue(undefined),
    requireAcknowledgement: vi.fn(),
    reset: vi.fn(),
  }),
}))

vi.mock('@/stores/adminSettings', () => ({
  useAdminSettingsStore: () => reactive({
    customMenuItems: [],
  }),
}))

vi.mock('@/stores/theme', () => ({
  useThemeStore: () => ({
    init: vi.fn(),
  }),
}))

enableAutoUnmount(afterEach)

describe('App.vue cold-boot slimming', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    afterEachHooks.length = 0
    routeState.path = '/home'
    routeState.fullPath = '/home'
    delete window.__APP_CONFIG__
  })

  afterEach(() => {
    delete window.__APP_CONFIG__
  })

  it('skips getSetupStatus network call when window.__APP_CONFIG__ is already injected', async () => {
    window.__APP_CONFIG__ = { site_name: 'Sub2API' } as any

    mount(App, {
      global: {
        stubs: {
          Toast: true,
          NavigationProgress: true,
        },
      },
    })

    await flushPromises()

    expect(getSetupStatus).not.toHaveBeenCalled()
    expect(fetchPublicSettings).toHaveBeenCalledTimes(1)
  })

  it('checks getSetupStatus and redirects to /setup when window.__APP_CONFIG__ is absent and setup is needed', async () => {
    getSetupStatus.mockResolvedValue({ needs_setup: true, step: 'database' })

    mount(App, {
      global: {
        stubs: {
          Toast: true,
          NavigationProgress: true,
        },
      },
    })

    await flushPromises()

    expect(getSetupStatus).toHaveBeenCalledTimes(1)
    expect(replace).toHaveBeenCalledWith('/setup')
    expect(fetchPublicSettings).not.toHaveBeenCalled()
  })
})

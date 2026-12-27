import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { defineComponent, h, nextTick, reactive } from 'vue'
import { createI18n } from 'vue-i18n'
import { createMemoryHistory, createRouter } from 'vue-router'
import UApp from '@nuxt/ui/components/App.vue'
import UDashboardGroup from '@nuxt/ui/components/DashboardGroup.vue'
import AppSidebar from '../AppSidebar.vue'

const auth = reactive({
  isAdmin: true,
  isSimpleMode: true,
  user: { id: 1, role: 'admin', username: 'Admin', email: 'admin@example.test', balance: 0, frozen_balance: 0 }
})
const app = reactive({
  sidebarCollapsed: false,
  mobileOpen: false,
  sidebarScrollTop: 0,
  publicSettingsLoaded: true,
  backendModeEnabled: false,
  siteName: 'Sub2API',
  siteVersion: '1.0.0',
  docUrl: '',
  contactInfo: '',
  setSidebarCollapsed(v: boolean) {
    this.sidebarCollapsed = v
  },
  setMobileOpen(v: boolean) {
    this.mobileOpen = v
  },
  cachedPublicSettings: {
    available_channels_enabled: true,
    channel_monitor_enabled: true
  } as Record<string, unknown>
})

vi.mock('@/stores/app', () => ({ useAppStore: () => app }))
vi.mock('@/stores', () => ({
  useAppStore: () => app,
  useAuthStore: () => auth,
  useOnboardingStore: () => ({ isCurrentStep: () => false, nextStep: vi.fn(), replay: vi.fn() }),
  useAdminSettingsStore: () => ({ customMenuItems: [], opsMonitoringEnabled: false, paymentEnabled: false, fetch: vi.fn() }),
  useSubscriptionStore: () => ({ hasActiveSubscriptions: false, activeSubscriptions: [] })
}))
vi.mock('@/composables/useBatchImageAccess', () => ({
  useBatchImageAccess: () => ({ canUseBatchImage: { value: false }, refreshBatchImageAccess: vi.fn() })
}))
vi.mock('@/api/festival', () => ({ getFestival: vi.fn().mockResolvedValue(null) }))
vi.mock('@/api/usage', () => ({ usageAPI: { getDashboardStats: vi.fn().mockResolvedValue({ today_actual_cost: 0 }) } }))
vi.mock('@/components/common/VersionBadge.vue', () => ({ default: { template: '<span />' } }))
vi.mock('@/components/common/SubscriptionProgressMini.vue', () => ({ default: { template: '<span />' } }))

enableAutoUnmount(afterEach)

async function renderLinks() {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:pathMatch(.*)*', component: { template: '<div />' } }]
  })
  await router.push('/admin/channels/monitor')
  await router.isReady()

  const Harness = defineComponent({
    setup() {
      return () => h(UApp, null, {
        default: () => h(UDashboardGroup, null, {
          default: () => h(AppSidebar)
        })
      })
    }
  })

  const wrapper = mount(Harness, {
    attachTo: document.body,
    global: {
      plugins: [
        router,
        createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false, messages: { en: {} } })
      ],
      stubs: { UserMenu: true, VersionBadge: true, SubscriptionProgressMini: true }
    }
  })
  await flushPromises()
  return () => wrapper.findAll('a[href]').map((link) => link.attributes('href') || '')
}

describe('channel navigation', () => {
  beforeEach(() => {
    auth.isAdmin = true
    auth.isSimpleMode = true
    app.sidebarCollapsed = false
    app.mobileOpen = false
    app.cachedPublicSettings = { available_channels_enabled: true, channel_monitor_enabled: true }
    vi.stubGlobal('matchMedia', () => ({ matches: false, addEventListener: vi.fn(), removeEventListener: vi.fn() }))
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it.each([true, false])('honors both public switches independently in simple mode (admin=%s)', async (isAdmin) => {
    auth.isAdmin = isAdmin
    const links = await renderLinks()
    expect(links()).toContain('/available-channels')
    expect(links()).toContain('/monitor')
    expect(links().includes('/admin/channels/monitor')).toBe(isAdmin)
    expect(links()).not.toContain('/admin/channels/pricing')
    expect(links()).not.toContain('/subscriptions')

    app.cachedPublicSettings.channel_monitor_enabled = false
    await nextTick()
    expect(links()).toContain('/available-channels')
    expect(links()).not.toContain('/monitor')
    expect(links()).not.toContain('/admin/channels/monitor')

    app.cachedPublicSettings = { available_channels_enabled: false, channel_monitor_enabled: true }
    await nextTick()
    expect(links()).not.toContain('/available-channels')
    expect(links()).toContain('/monitor')
    expect(links().includes('/admin/channels/monitor')).toBe(isAdmin)
  })

  it('keeps one copy of each channel link in the full admin sidebar', async () => {
    auth.isSimpleMode = false
    const links = await renderLinks()
    // /admin/channels/monitor is active so its parent group auto-expands; both admin channel links appear once.
    for (const path of ['/admin/channels/monitor', '/admin/channels/pricing']) {
      expect(links().filter((link) => link === path)).toHaveLength(1)
    }
  })
})

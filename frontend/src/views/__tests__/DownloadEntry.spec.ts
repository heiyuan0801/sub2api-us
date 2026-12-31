import { describe, expect, it, vi } from 'vitest'
import { mount, RouterLinkStub } from '@vue/test-utils'
import { ref } from 'vue'
import { isPublicSeoPath, localizedPublicPath } from '@/i18n/localeConfig'
import PublicSiteHeader from '@/components/public/PublicSiteHeader.vue'
import PublicSiteFooter from '@/components/public/PublicSiteFooter.vue'
import HomeView from '@/views/HomeView.vue'

const mocks = vi.hoisted(() => ({
  appStore: {
    cachedPublicSettings: { site_name: 'OpenMo' } as Record<string, unknown>,
    siteName: 'OpenMo',
    siteLogo: '',
    docUrl: '',
    publicSettingsLoaded: true,
    fetchPublicSettings: vi.fn(),
  },
  authStore: {
    isAuthenticated: false,
    isAdmin: false,
    user: null,
    token: null,
    checkAuth: vi.fn(),
  },
}))

vi.mock('@/stores', () => ({ useAppStore: () => mocks.appStore, useAuthStore: () => mocks.authStore }))
vi.mock('@/stores/app', () => ({ useAppStore: () => mocks.appStore }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => mocks.authStore }))
vi.mock('@/stores/theme', () => ({ useThemeStore: () => ({ isDark: false, applyTheme: vi.fn(), toggleTheme: vi.fn() }) }))
vi.mock('@/api/modelPlaza', () => ({
  getModelPlaza: vi.fn().mockResolvedValue({ groups: [] }),
  getPublicGroups: vi.fn().mockResolvedValue({ groups: [] }),
}))
vi.mock('vue-router', async (importOriginal) => ({
  ...(await importOriginal<typeof import('vue-router')>()),
  useRoute: () => ({ name: 'Home', path: '/home', fullPath: '/home', query: {} }),
  useRouter: () => ({ push: vi.fn() }),
}))
vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key, locale: ref('zh') }),
  }
})

describe('Download route & navigation entries', () => {
  it('supports localizedPublicPath and public SEO routing for /download', () => {
    expect(isPublicSeoPath('/download')).toBe(true)
    expect(localizedPublicPath('/download', 'en')).toBe('/download')
    expect(localizedPublicPath('/download', 'zh')).toBe('/download?lang=zh')
  })

  it('exposes /download in PublicSiteHeader desktop nav and mobile drawer', async () => {
    const wrapper = mount(PublicSiteHeader, {
      global: {
        stubs: {
          RouterLink: RouterLinkStub,
          LocaleSwitcher: { template: '<div />' },
          AnnouncementBell: { template: '<div />' },
          UIcon: { template: '<span />' },
        },
      },
    })

    const desktopLink = wrapper.getComponent('[data-testid="public-nav-download"]')
    expect(desktopLink.props('to')).toBe('/download?lang=zh')

    await wrapper.get('button[aria-controls="public-mobile-navigation"]').trigger('click')
    const mobileLink = wrapper.getComponent('[data-testid="public-mobile-nav-download"]')
    expect(mobileLink.props('to')).toBe('/download?lang=zh')
  })

  it('exposes /download in compact HomeView header and still respects custom home_content', () => {
    mocks.appStore.cachedPublicSettings = {
      site_name: 'OpenMo',
      compact_home_enabled: true,
    }
    const compact = mount(HomeView, {
      global: {
        stubs: {
          RouterLink: RouterLinkStub,
          LocaleSwitcher: { template: '<div />' },
          Icon: { template: '<span />' },
          UIcon: { template: '<span />' },
        },
      },
    })
    expect(compact.getComponent('[data-testid="compact-nav-download"]').props('to')).toBe('/download?lang=zh')

    mocks.appStore.cachedPublicSettings = {
      site_name: 'OpenMo',
      compact_home_enabled: true,
      home_content: '<main id="custom">Custom</main>',
    }
    const custom = mount(HomeView, {
      global: {
        stubs: {
          RouterLink: RouterLinkStub,
          LocaleSwitcher: { template: '<div />' },
          Icon: { template: '<span />' },
          UIcon: { template: '<span />' },
        },
      },
    })
    expect(custom.find('#custom').exists()).toBe(true)
    expect(custom.find('[data-testid="compact-nav-download"]').exists()).toBe(false)
  })

  it('exposes /download in PublicSiteFooter', () => {
    mocks.appStore.cachedPublicSettings = { site_name: 'OpenMo' }
    const footer = mount(PublicSiteFooter, {
      global: {
        stubs: {
          RouterLink: RouterLinkStub,
        },
      },
    })
    expect(footer.getComponent('[data-testid="footer-download-link"]').props('to')).toBe('/download?lang=zh')
  })
})

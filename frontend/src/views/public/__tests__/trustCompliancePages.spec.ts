import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { DEFAULT_LOCALE, localeHasPublicUrl, localizedPublicPath, matchBrowserLocale } from '@/i18n/localeConfig'

const mocks = vi.hoisted(() => ({
  publicSettings: {
    site_name: 'CloudGateway',
    site_logo: '',
    site_subtitle: 'Unified AI API Gateway',
    api_base_url: '',
    contact_info: 'Hours: 24/7',
    support_email: 'support@cloudgateway.example',
    support_discord_url: 'https://discord.gg/cloudgateway',
    doc_url: '',
    login_agreement_documents: [],
  } as Record<string, any>,
  isAuthenticated: false,
  isAdmin: false,
  route: {
    path: '/privacy',
    fullPath: '/privacy',
    query: {} as Record<string, string>,
  },
  fetchPublicSettings: vi.fn(),
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    cachedPublicSettings: mocks.publicSettings,
    publicSettingsLoaded: true,
    siteName: mocks.publicSettings.site_name,
    siteLogo: mocks.publicSettings.site_logo,
    docUrl: mocks.publicSettings.doc_url,
    backendModeEnabled: false,
    fetchPublicSettings: mocks.fetchPublicSettings,
  }),
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({
    isAuthenticated: mocks.isAuthenticated,
    isAdmin: mocks.isAdmin,
  }),
}))

vi.mock('@/utils/featureFlags', () => ({
  FeatureFlags: { modelPlaza: 'model_plaza', channelMonitor: 'channel_monitor' },
  isFeatureFlagEnabled: () => true,
}))

vi.mock('@/utils/publicSeo', () => ({
  indexablePublicQuery: () => true,
  writePageHead: vi.fn(),
}))

vi.mock('vue-router', () => ({
  RouterLink: {
    props: ['to'],
    template: '<a :href="typeof to === \'string\' ? to : to.path"><slot /></a>',
  },
  useRoute: () => mocks.route,
}))

vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({
    locale: { value: 'en' },
    t: (key: string, params?: Record<string, unknown>) =>
      `${key}${params ? ` ${Object.entries(params).map(([k, v]) => `${k}=${v}`).join(' ')}` : ''}`,
  }),
}))

import PrivacyView from '../PrivacyView.vue'
import RefundPolicyView from '../RefundPolicyView.vue'
import TermsView from '../TermsView.vue'
import PublicSiteFooter from '@/components/public/PublicSiteFooter.vue'

describe('overseas locale defaults & compliance public routes', () => {
  it('defaults unknown/non-supported browser locales to en and supports /privacy and /refund-policy public URLs', () => {
    expect(DEFAULT_LOCALE).toBe('en')
    expect(matchBrowserLocale('en-US')).toBe('en')
    expect(matchBrowserLocale('ru-RU')).toBeUndefined()
    expect(matchBrowserLocale('ar-SA')).toBeUndefined()
    expect(matchBrowserLocale('')).toBeUndefined()
    expect(matchBrowserLocale(undefined)).toBeUndefined()
    expect(matchBrowserLocale('zh-CN')).toBe('zh')
    expect(matchBrowserLocale('zh-TW')).toBe('zh-TW')

    expect(localeHasPublicUrl('/privacy')).toBe(true)
    expect(localeHasPublicUrl('/refund-policy')).toBe(true)
    expect(localizedPublicPath('/privacy', 'en')).toBe('/privacy')
    expect(localizedPublicPath('/privacy', 'ja')).toBe('/privacy?lang=ja')
    expect(localizedPublicPath('/refund-policy', 'de')).toBe('/refund-policy?lang=de')
  })
})

describe('PrivacyView, RefundPolicyView, TermsView & PublicSiteFooter', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mocks.publicSettings.site_name = 'CloudGateway'
    mocks.publicSettings.support_email = 'support@cloudgateway.example'
    mocks.publicSettings.support_discord_url = 'https://discord.gg/cloudgateway'
  })

  it('PrivacyView renders ZDR policy using configured site_name and support channels', async () => {
    const wrapper = mount(PrivacyView, {
      global: { stubs: { PublicSiteHeader: true, PublicSiteFooter: true } },
    })
    await flushPromises()

    expect(wrapper.find('[data-testid="privacy-zdr-highlight"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('siteName=CloudGateway')
    expect(wrapper.find('a[href="mailto:support@cloudgateway.example"]').exists()).toBe(true)
    expect(wrapper.find('a[href="https://discord.gg/cloudgateway"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/refund-policy"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('RefundPolicyView renders refund policy and blocks unsafe discord URLs', async () => {
    mocks.publicSettings.support_discord_url = 'javascript:alert(1)'
    const wrapper = mount(RefundPolicyView, {
      global: { stubs: { PublicSiteHeader: true, PublicSiteFooter: true } },
    })
    await flushPromises()

    expect(wrapper.find('[data-testid="refund-policy-summary"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('siteName=CloudGateway')
    expect(wrapper.find('a[href^="javascript:"]').exists()).toBe(false)
    expect(wrapper.find('a[href="/privacy"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('TermsView links to /privacy and /refund-policy', async () => {
    const wrapper = mount(TermsView, {
      global: { stubs: { PublicSiteHeader: true, PublicSiteFooter: true } },
    })
    await flushPromises()

    expect(wrapper.find('[data-testid="terms-related-policies"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/privacy"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/refund-policy"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('PublicSiteFooter includes /terms, /privacy, /refund-policy, /playground, email, and Discord links', async () => {
    const wrapper = mount(PublicSiteFooter)
    await flushPromises()

    expect(wrapper.find('a[href="/terms"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/privacy"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/refund-policy"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/playground"]').exists()).toBe(true)
    expect(wrapper.find('a[href="mailto:support@cloudgateway.example"]').exists()).toBe(true)
    expect(wrapper.find('a[href="https://discord.gg/cloudgateway"]').exists()).toBe(true)
    wrapper.unmount()
  })
})

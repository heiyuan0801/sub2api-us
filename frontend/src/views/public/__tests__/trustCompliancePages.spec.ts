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
import PublicSiteHeader from '@/components/public/PublicSiteHeader.vue'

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
    delete mocks.publicSettings.status_page_url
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

  it('TermsView renders full structured terms without pending notice and links to /privacy, /refund-policy, and /legal/* documents', async () => {
    mocks.publicSettings.login_agreement_documents = []
    const wrapperEmptyDocs = mount(TermsView, {
      global: { stubs: { PublicSiteHeader: true, PublicSiteFooter: true } },
    })
    await flushPromises()

    expect(wrapperEmptyDocs.find('[data-testid="terms-summary-highlight"]').exists()).toBe(true)
    expect(wrapperEmptyDocs.find('[data-testid="terms-standard-sections"]').exists()).toBe(true)
    expect(wrapperEmptyDocs.find('[data-testid="terms-pending-notice"]').exists()).toBe(false)
    expect(wrapperEmptyDocs.find('[data-testid="terms-document-list"]').exists()).toBe(false)
    expect(wrapperEmptyDocs.text()).toContain('siteName=CloudGateway')
    expect(wrapperEmptyDocs.find('[data-testid="terms-related-policies"]').exists()).toBe(true)
    expect(wrapperEmptyDocs.find('a[href="/privacy"]').exists()).toBe(true)
    expect(wrapperEmptyDocs.find('a[href="/refund-policy"]').exists()).toBe(true)
    wrapperEmptyDocs.unmount()

    mocks.publicSettings.login_agreement_documents = [
      { id: 'terms', title: 'Terms of Service / 服务条款', content_md: '# Terms of Service' },
      { id: 'usage-policy', title: 'Acceptable Use Policy / 使用政策', content_md: '# Usage Policy' },
    ]
    const wrapperWithDocs = mount(TermsView, {
      global: { stubs: { PublicSiteHeader: true, PublicSiteFooter: true } },
    })
    await flushPromises()

    expect(wrapperWithDocs.find('[data-testid="terms-standard-sections"]').exists()).toBe(true)
    expect(wrapperWithDocs.find('[data-testid="terms-pending-notice"]').exists()).toBe(false)
    expect(wrapperWithDocs.find('[data-testid="terms-document-list"]').exists()).toBe(true)
    expect(wrapperWithDocs.find('a[href="/legal/terms"]').exists()).toBe(true)
    expect(wrapperWithDocs.find('a[href="/legal/usage-policy"]').exists()).toBe(true)
    wrapperWithDocs.unmount()
  })

  it('PublicSiteFooter includes /terms, /privacy, /refund-policy, /playground, email, Discord, and external status links', async () => {
    const wrapper = mount(PublicSiteFooter)
    await flushPromises()

    expect(wrapper.find('a[href="/terms"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/privacy"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/refund-policy"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/playground"]').exists()).toBe(true)
    expect(wrapper.find('a[href="mailto:support@cloudgateway.example"]').exists()).toBe(true)
    expect(wrapper.find('a[href="https://discord.gg/cloudgateway"]').exists()).toBe(true)
    const statusLinks = wrapper.findAll('a[href="https://status.weilai.chat/status/future"]')
    expect(statusLinks.length).toBe(2)
    for (const link of statusLinks) {
      expect(link.attributes('target')).toBe('_blank')
      expect(link.attributes('rel')).toBe('noopener noreferrer')
    }
    wrapper.unmount()
  })

  it('PublicSiteFooter and PublicSiteHeader fall back to /status when status_page_url is empty or unsafe', async () => {
    mocks.publicSettings.status_page_url = ''
    const footerEmpty = mount(PublicSiteFooter)
    const headerEmpty = mount(PublicSiteHeader, {
      global: { stubs: { LocaleSwitcher: true, AnnouncementBell: true } },
    })
    await flushPromises()

    expect(footerEmpty.findAll('a[href="/status"]').length).toBe(2)
    expect(headerEmpty.find('a[href="/status"]').exists()).toBe(true)
    expect(headerEmpty.find('a[href="https://status.weilai.chat/status/future"]').exists()).toBe(false)
    footerEmpty.unmount()
    headerEmpty.unmount()

    mocks.publicSettings.status_page_url = 'javascript:alert(1)'
    const footerUnsafe = mount(PublicSiteFooter)
    const headerUnsafe = mount(PublicSiteHeader, {
      global: { stubs: { LocaleSwitcher: true, AnnouncementBell: true } },
    })
    await flushPromises()

    expect(footerUnsafe.findAll('a[href="/status"]').length).toBe(2)
    expect(footerUnsafe.find('a[href^="javascript:"]').exists()).toBe(false)
    expect(headerUnsafe.find('a[href="/status"]').exists()).toBe(true)
    expect(headerUnsafe.find('a[href^="javascript:"]').exists()).toBe(false)
    footerUnsafe.unmount()
    headerUnsafe.unmount()

    mocks.publicSettings.status_page_url = 'https://status.example.com/live'
    const headerCustom = mount(PublicSiteHeader, {
      global: { stubs: { LocaleSwitcher: true, AnnouncementBell: true } },
    })
    await flushPromises()
    const customLink = headerCustom.get('a[href="https://status.example.com/live"]')
    expect(customLink.attributes('target')).toBe('_blank')
    expect(customLink.attributes('rel')).toBe('noopener noreferrer')
    headerCustom.unmount()
  })
})

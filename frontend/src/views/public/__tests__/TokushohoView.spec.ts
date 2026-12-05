import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { localeHasPublicUrl, localizedPublicPath } from '@/i18n/localeConfig'

const mocks = vi.hoisted(() => ({
  locale: 'ja',
  publicSettings: {
    site_name: 'CloudGateway',
    site_logo: '',
    site_subtitle: 'Unified AI API Gateway',
    contact_info: '',
    support_email: 'support@cloudgateway.example',
    support_discord_url: '',
    receipt_merchant_name: 'CloudGateway K.K.',
    receipt_merchant_address: 'Shibuya-ku, Tokyo 150-0002, Japan',
    receipt_merchant_email: 'billing@cloudgateway.example',
    jp_tokushoho_content_md: '',
    doc_url: '',
    login_agreement_documents: [],
  } as Record<string, any>,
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
    isAuthenticated: false,
    isAdmin: false,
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
  useRoute: () => ({ path: '/legal/tokushoho', fullPath: '/legal/tokushoho', query: {} }),
}))

vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({
    locale: { get value() { return mocks.locale } },
    t: (key: string) => key,
  }),
}))

import TokushohoView from '../TokushohoView.vue'
import PublicSiteFooter from '@/components/public/PublicSiteFooter.vue'

describe('TokushohoView & footer conditional link', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mocks.locale = 'ja'
    mocks.publicSettings.jp_tokushoho_content_md = ''
    mocks.publicSettings.receipt_merchant_name = 'CloudGateway K.K.'
    mocks.publicSettings.receipt_merchant_address = 'Shibuya-ku, Tokyo 150-0002, Japan'
    mocks.publicSettings.receipt_merchant_email = 'billing@cloudgateway.example'
  })

  it('supports localized public URLs for /legal/tokushoho', () => {
    expect(localeHasPublicUrl('/legal/tokushoho')).toBe(true)
    expect(localizedPublicPath('/legal/tokushoho', 'ja')).toBe('/legal/tokushoho?lang=ja')
    expect(localizedPublicPath('/legal/tokushoho', 'en')).toBe('/legal/tokushoho')
  })

  it('auto-populates structured disclosure table from site and merchant settings when custom markdown is empty', async () => {
    const wrapper = mount(TokushohoView, {
      global: { stubs: { PublicSiteHeader: true, PublicSiteFooter: true } },
    })
    await flushPromises()

    const table = wrapper.get('[data-testid="tokushoho-default-table"]')
    expect(table.text()).toContain('CloudGateway K.K.')
    expect(table.text()).toContain('Shibuya-ku, Tokyo 150-0002, Japan')
    expect(table.find('a[href="mailto:billing@cloudgateway.example"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('renders sanitized custom jp_tokushoho_content_md and strips XSS payloads', async () => {
    mocks.publicSettings.jp_tokushoho_content_md =
      '## 特定商取引法に基づく表記\n\n販売事業者: **CloudGateway株式会社**\n\n<script>alert("xss")</script><img src=x onerror=alert(1)>'

    const wrapper = mount(TokushohoView, {
      global: { stubs: { PublicSiteHeader: true, PublicSiteFooter: true } },
    })
    await flushPromises()

    const custom = wrapper.get('[data-testid="tokushoho-custom-markdown"]')
    expect(custom.text()).toContain('CloudGateway株式会社')
    expect(custom.html()).not.toContain('<script>')
    expect(custom.html()).not.toContain('onerror')
    wrapper.unmount()
  })

  it('PublicSiteFooter shows Tokushoho link in ja locale or when custom markdown is set, and hides otherwise', async () => {
    mocks.locale = 'ja'
    const jaFooter = mount(PublicSiteFooter)
    expect(jaFooter.find('[data-testid="footer-tokushoho-link"]').exists()).toBe(true)
    jaFooter.unmount()

    mocks.locale = 'en'
    mocks.publicSettings.jp_tokushoho_content_md = ''
    const enFooterEmpty = mount(PublicSiteFooter)
    expect(enFooterEmpty.find('[data-testid="footer-tokushoho-link"]').exists()).toBe(false)
    enFooterEmpty.unmount()

    mocks.publicSettings.jp_tokushoho_content_md = '## Custom Disclosure'
    const enFooterConfigured = mount(PublicSiteFooter)
    expect(enFooterConfigured.find('[data-testid="footer-tokushoho-link"]').exists()).toBe(true)
    enFooterConfigured.unmount()
  })
})

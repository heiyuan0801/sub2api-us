import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'
import type { ModelPlazaGroup, ModelPlazaResponse } from '@/api/modelPlaza'
import type { UserSupportedModelPricing } from '@/api/channels'

const mocks = vi.hoisted(() => ({
  getModelPlaza: vi.fn<() => Promise<ModelPlazaResponse>>(),
  writePageHead: vi.fn(),
  copyToClipboard: vi.fn().mockResolvedValue(true),
  fetchPublicSettings: vi.fn(),
  route: {
    name: 'ModelDetail',
    path: '/models/claude-sonnet-4-6',
    fullPath: '/models/claude-sonnet-4-6',
    params: { modelId: 'claude-sonnet-4-6' } as Record<string, string | string[]>,
    query: {} as Record<string, string>,
  },
  appStore: {
    siteName: 'Sub2API',
    siteLogo: '',
    publicSettingsLoaded: true,
    backendModeEnabled: false,
    cachedPublicSettings: {
      site_name: 'Sub2API',
      api_base_url: 'https://api.example.invalid/v1',
      model_plaza_enabled: true,
      model_plaza_require_auth: false,
      support_email: 'support@example.invalid',
      support_discord_url: 'https://discord.gg/example',
    } as Record<string, unknown>,
    fetchPublicSettings: vi.fn(),
  },
  authStore: {
    isAuthenticated: false,
    user: null as { id?: number } | null,
  },
}))

vi.mock('@/api/modelPlaza', () => ({
  getModelPlaza: mocks.getModelPlaza,
  getPublicGroups: vi.fn().mockResolvedValue({ groups: [] }),
  getModelPlazaPerformance: vi.fn().mockResolvedValue({
    range: '24h',
    bucket_seconds: 3600,
    summary: { tps: 85, avg_ttft_ms: 420, avg_latency_ms: 1200, success_rate: 0.998, failures: 0, incident_count: 0 },
    groups: [],
    trend: [],
  }),
}))

vi.mock('@/utils/publicSeo', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/utils/publicSeo')>()
  return {
    ...actual,
    writePageHead: mocks.writePageHead,
  }
})

vi.mock('@/stores/app', () => ({ useAppStore: () => mocks.appStore }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => mocks.authStore }))
vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({ copyToClipboard: mocks.copyToClipboard }),
}))

vi.mock('vue-router', () => ({
  RouterLink: {
    props: ['to'],
    template: '<a :href="typeof to === \'string\' ? to : to.path"><slot /></a>',
  },
  useRoute: () => mocks.route,
  useRouter: () => ({ push: vi.fn(), replace: vi.fn() }),
}))

const enMessages: Record<string, string> = {
  'publicSite.market.home': 'Home',
  'publicSite.modelPage.breadcrumbLabel': 'Breadcrumb',
  'publicSite.modelPage.breadcrumbPricing': 'AI Model Pricing',
  'publicSite.modelPage.heading': '{model} API Pricing & Gateway',
  'publicSite.modelPage.saveVsOfficial': 'Save {percent}% vs Official',
  'publicSite.modelPage.seoTitle': '{model} API Pricing',
  'publicSite.modelPage.seoTitleWithSavings': '{model} API Pricing — Save {percent}% vs Official',
  'publicSite.modelPage.seoDescription': 'Access {model} ({provider}) via a unified API gateway.',
  'publicSite.modelPage.seoDescriptionWithPrice': 'Access {model} ({provider}) from {input}/1M input & {output}/1M output tokens.',
  'publicSite.modelPage.seoDescriptionWithSavings': 'Access {model} ({provider}) and save {percent}% vs official pricing — from {input}/1M input & {output}/1M output tokens.',
  'publicSite.modelPage.subtitle': 'Compare {provider} pricing for {model}.',
  'publicSite.modelPage.ctaPlayground': 'Try in Playground',
  'publicSite.modelPage.ctaGetKey': 'Get API Key',
  'publicSite.modelPage.ctaQuickstart': 'Quickstart Guide',
  'publicSite.modelPage.pricingSectionTitle': 'Pricing & Group Offers',
  'publicSite.modelPage.offersTableTitle': 'All Available Group Offers',
  'publicSite.modelPage.offersTableHint': 'Compare effective rates for {model}.',
  'publicSite.modelPage.performanceSectionTitle': 'Live Performance & Availability',
  'publicSite.modelPage.apiSectionTitle': 'Quick API Setup',
  'publicSite.modelPage.apiSectionSubtitle': 'Drop into your SDK.',
  'publicSite.modelPage.curlExampleLabel': 'cURL Example',
  'publicSite.modelPage.copyCurl': 'Copy cURL',
  'publicSite.modelPage.relatedTitle': 'Related AI Models',
  'publicSite.modelPage.relatedSubtitle': 'Other models on {siteName}.',
  'publicSite.modelPage.notFoundTitle': 'Model not found',
  'publicSite.modelPage.notFoundDescription': 'We could not find "{model}" in the public model catalog.',
  'publicSite.modelPage.backToCatalog': 'Browse All AI Models',
  'publicSite.modelPage.backToHome': 'Back to Home',
  'publicSite.modelPage.loadErrorTitle': 'Unable to load model pricing',
  'publicSite.modelPage.loadErrorDescription': 'Could not reach the model catalog right now.',
}

vi.mock('vue-i18n', async (importOriginal) => ({
  ...(await importOriginal<typeof import('vue-i18n')>()),
  useI18n: () => ({
    locale: ref('en'),
    t: (key: string, params?: Record<string, unknown>) => {
      const template = enMessages[key] ?? key
      if (!params) return template
      return Object.entries(params).reduce(
        (acc, [paramKey, value]) => acc.replaceAll(`{${paramKey}}`, String(value)),
        template,
      )
    },
  }),
}))

import ModelDetailView from '../ModelDetailView.vue'

function makeTokenPricing(inputPerM: number, outputPerM: number, cachePerM = 0.3): UserSupportedModelPricing {
  return {
    billing_mode: 'token',
    input_price: inputPerM / 1_000_000,
    output_price: outputPerM / 1_000_000,
    cache_read_price: cachePerM / 1_000_000,
    cache_write_price: null,
    image_input_price: null,
    image_output_price: null,
    per_request_price: null,
    intervals: [],
  }
}

function makeGroup(
  id: number,
  name: string,
  platform: string,
  rate: number,
  models: ModelPlazaGroup['models'],
): ModelPlazaGroup {
  return {
    id,
    name,
    description: `${name} description`,
    platform,
    subscription_type: 'standard',
    rate_multiplier: rate,
    peak_rate_enabled: false,
    peak_start: '',
    peak_end: '',
    peak_rate_multiplier: 1,
    is_exclusive: false,
    image_rate_independent: false,
    image_rate_multiplier: 1,
    video_rate_independent: false,
    video_rate_multiplier: 1,
    long_context_pricing_enabled: true,
    models,
  }
}

function sampleCatalog(): ModelPlazaResponse {
  return {
    description: '',
    groups: [
      makeGroup(1, 'Anthropic Official', 'anthropic', 1.0, [
        { name: 'claude-sonnet-4-6', platform: 'anthropic', pricing: makeTokenPricing(3, 15, 0.3), official_pricing: null },
        { name: 'claude-opus-4-6', platform: 'anthropic', pricing: makeTokenPricing(15, 75, 1.5), official_pricing: null },
      ]),
      makeGroup(2, 'Anthropic Discount', 'anthropic', 0.65, [
        { name: 'claude-sonnet-4-6', platform: 'anthropic', pricing: makeTokenPricing(3, 15, 0.3), official_pricing: null },
      ]),
      makeGroup(3, 'OpenAI Route', 'openai', 0.8, [
        { name: 'openai/gpt-5.4', platform: 'openai', pricing: makeTokenPricing(2.5, 10, 0.25), official_pricing: null },
      ]),
    ],
  }
}

function mountView() {
  return mount(ModelDetailView, {
    global: {
      stubs: {
        PublicSiteHeader: true,
        PublicSiteFooter: true,
        PlatformIcon: true,
        PlazaModelPerformance: { template: '<div data-testid="stub-performance" />' },
        PlazaGroupSection: true,
      },
    },
  })
}

describe('ModelDetailView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mocks.route.name = 'ModelDetail'
    mocks.route.path = '/models/claude-sonnet-4-6'
    mocks.route.fullPath = '/models/claude-sonnet-4-6'
    mocks.route.params = { modelId: 'claude-sonnet-4-6' }
    mocks.route.query = {}
    mocks.appStore.backendModeEnabled = false
    mocks.appStore.cachedPublicSettings = {
      site_name: 'Sub2API',
      api_base_url: 'https://api.example.invalid/v1',
      model_plaza_enabled: true,
      model_plaza_require_auth: false,
      support_email: 'support@example.invalid',
      support_discord_url: 'https://discord.gg/example',
    }
    mocks.getModelPlaza.mockResolvedValue(sampleCatalog())
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('reserves hero and pricing skeleton heights while loading to avoid CLS', async () => {
    let resolveCatalog!: (resp: ModelPlazaResponse) => void
    mocks.getModelPlaza.mockReturnValueOnce(new Promise<ModelPlazaResponse>((resolve) => {
      resolveCatalog = resolve
    }))

    const wrapper = mountView()
    const loadingShell = wrapper.get('[data-testid="model-detail-loading"]')
    expect(loadingShell.find('.model-hero-card').exists()).toBe(true)
    expect(loadingShell.find('.model-pricing-skeleton').exists()).toBe(true)

    resolveCatalog(sampleCatalog())
    await flushPromises()
    expect(wrapper.find('[data-testid="model-detail-loading"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="model-detail-heading"]').text()).toBe('claude-sonnet-4-6 API Pricing & Gateway')
    wrapper.unmount()
  })

  it('renders pricing, savings badge, CTAs, group offers, related links, and writes indexable Product/Offer SEO head', async () => {
    const wrapper = mountView()
    await flushPromises()

    // Breadcrumb
    const breadcrumb = wrapper.get('[data-testid="model-detail-breadcrumb"]')
    expect(breadcrumb.find('a[href="/home"]').exists()).toBe(true)
    expect(breadcrumb.find('a[href="/model-plaza"]').exists()).toBe(true)
    expect(breadcrumb.text()).toContain('claude-sonnet-4-6')

    // Heading, provider, savings badge
    expect(wrapper.get('[data-testid="model-detail-heading"]').text()).toBe('claude-sonnet-4-6 API Pricing & Gateway')
    expect(wrapper.get('[data-testid="model-detail-provider"]').text()).toBe('Anthropic')
    expect(wrapper.get('[data-testid="model-detail-save-badge"]').text()).toBe('Save 35% vs Official')

    // Conversion CTAs
    const ctas = wrapper.get('[data-testid="model-detail-ctas"]')
    expect(ctas.get('[data-testid="cta-playground"]').attributes('href')).toBe('/playground')
    expect(ctas.get('[data-testid="cta-get-key"]').attributes('href')).toBe('/keys')
    expect(ctas.get('[data-testid="cta-quickstart"]').attributes('href')).toBe('/quickstart')

    // All group offers table
    const offers = wrapper.get('[data-testid="model-detail-offers"]')
    expect(offers.text()).toContain('Anthropic Discount')
    expect(offers.text()).toContain('Anthropic Official')

    // Related models internal links (same provider first + encoded slash for openai/gpt-5.4)
    const relatedLinks = wrapper.findAll('[data-testid="related-model-link"]')
    expect(relatedLinks.map(node => node.attributes('href'))).toEqual([
      '/models/claude-opus-4-6',
      '/models/openai%2Fgpt-5.4',
    ])

    // Indexable Product/Offer SEO head
    expect(mocks.writePageHead).toHaveBeenCalledWith(
      expect.objectContaining({
        title: 'claude-sonnet-4-6 API Pricing — Save 35% vs Official · Sub2API',
        path: '/models/claude-sonnet-4-6',
        type: 'WebPage',
        translated: true,
        noIndex: false,
        modelProduct: expect.objectContaining({
          name: 'claude-sonnet-4-6',
          providerName: 'Anthropic',
          primaryPrice: '1.95',
          priceSpecs: [
            { name: 'Input tokens', price: '1.95', unitText: '1M tokens' },
            { name: 'Output tokens', price: '9.75', unitText: '1M tokens' },
            { name: 'Cache read tokens', price: '0.20', unitText: '1M tokens' },
          ],
        }),
      }),
    )

    wrapper.unmount()
  })

  it('decodes URL-escaped slashes and matches case-insensitively with canonical catalog casing', async () => {
    mocks.route.params = { modelId: 'OPENAI%2FGPT-5.4' }
    mocks.route.path = '/models/OPENAI%2FGPT-5.4'
    mocks.route.fullPath = '/models/OPENAI%2FGPT-5.4'

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.get('[data-testid="model-detail-heading"]').text()).toBe('openai/gpt-5.4 API Pricing & Gateway')
    expect(wrapper.get('[data-testid="model-detail-save-badge"]').text()).toBe('Save 20% vs Official')
    expect(mocks.writePageHead).toHaveBeenCalledWith(
      expect.objectContaining({
        path: '/models/openai%2Fgpt-5.4',
        noIndex: false,
        modelProduct: expect.objectContaining({
          name: 'openai/gpt-5.4',
          providerName: 'OpenAI',
          primaryPrice: '2.00',
        }),
      }),
    )

    wrapper.unmount()
  })

  it('renders not-found fallback linking to /model-plaza and marks head noIndex when model is missing', async () => {
    mocks.route.params = { modelId: 'nonexistent-model-xyz' }
    mocks.route.path = '/models/nonexistent-model-xyz'
    mocks.route.fullPath = '/models/nonexistent-model-xyz'

    const wrapper = mountView()
    await flushPromises()

    const fallback = wrapper.get('[data-testid="model-detail-not-found"]')
    expect(fallback.text()).toContain('Model not found')
    expect(fallback.find('a[href="/model-plaza"]').exists()).toBe(true)
    expect(mocks.writePageHead).toHaveBeenCalledWith(
      expect.objectContaining({
        noIndex: true,
      }),
    )

    wrapper.unmount()
  })

  it('marks head noIndex when model_plaza_require_auth is enabled', async () => {
    mocks.appStore.cachedPublicSettings = {
      ...mocks.appStore.cachedPublicSettings,
      model_plaza_require_auth: true,
    }

    const wrapper = mountView()
    await flushPromises()

    expect(mocks.writePageHead).toHaveBeenCalledWith(
      expect.objectContaining({
        noIndex: true,
      }),
    )

    wrapper.unmount()
  })

  it('enforces mobile overflow guards (overflow-x-hidden, min-w-0, overflow-x-auto, break-all/words) and shows live gateway cURL', async () => {
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.get('.model-detail-page').classes()).toContain('overflow-x-hidden')
    expect(wrapper.get('.model-detail-main').classes()).toContain('min-w-0')
    expect(wrapper.get('.model-detail-shell').classes()).toContain('min-w-0')
    expect(wrapper.get('.model-hero-card').classes()).toContain('min-w-0')
    expect(wrapper.get('[data-testid="model-detail-heading"]').classes()).toContain('break-words')

    const offersScroll = wrapper.get('.offers-table-scroll')
    expect(offersScroll.classes()).toEqual(expect.arrayContaining(['w-full', 'max-w-full', 'overflow-x-auto']))

    const curlScroll = wrapper.get('[data-testid="model-detail-curl-scroll"]')
    expect(curlScroll.classes()).toEqual(expect.arrayContaining(['w-full', 'max-w-full', 'overflow-x-auto']))
    expect(curlScroll.text()).toContain('https://api.example.invalid/v1/messages')
    expect(curlScroll.text()).toContain('claude-sonnet-4-6')

    const apiCodes = wrapper.findAll('.api-field code')
    expect(apiCodes.length).toBeGreaterThanOrEqual(2)
    for (const code of apiCodes) {
      expect(code.classes()).toContain('break-all')
    }

    wrapper.unmount()
  })
})

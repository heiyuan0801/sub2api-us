import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { ref } from 'vue'
import { createRouter, createMemoryHistory } from 'vue-router'
import CompareCompetitorView from '../CompareCompetitorView.vue'
import ToolGuideView from '../ToolGuideView.vue'
import ProviderPricingView from '../ProviderPricingView.vue'
import { localeHasPublicUrl, resolvePublicSeoLocale } from '@/i18n/localeConfig'
import type { ModelPlazaResponse } from '@/api/modelPlaza'

const mockLocale = ref('en')
const mockGetModelPlaza = vi.fn()
const mockCopy = vi.fn().mockResolvedValue(true)

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key,
      locale: mockLocale,
    }),
  }
})

vi.mock('@/components/public/PublicSiteHeader.vue', () => ({
  default: { template: '<header data-testid="stub-header" />' },
}))

vi.mock('@/components/public/PublicSiteFooter.vue', () => ({
  default: { template: '<footer data-testid="stub-footer" />' },
}))

vi.mock('@/api/modelPlaza', () => ({
  getModelPlaza: (...args: unknown[]) => mockGetModelPlaza(...args),
}))

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({ copyToClipboard: mockCopy }),
}))

vi.mock('@/composables/useRoutePrefetch', () => ({
  prefetchPath: vi.fn(),
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    siteName: 'OpenMo',
    siteLogo: '',
    backendModeEnabled: false,
    publicSettingsLoaded: true,
    cachedPublicSettings: {
      site_name: 'OpenMo',
      api_base_url: 'https://openmo.dev',
      model_plaza_enabled: true,
      model_plaza_require_auth: false,
    },
    fetchPublicSettings: vi.fn(),
  }),
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({
    isAuthenticated: false,
    user: null,
  }),
}))

vi.mock('@/stores/publicCache', () => ({
  useOptionalPublicCacheStore: () => null,
}))

const sampleCatalog: ModelPlazaResponse = {
  description: '',
  groups: [
    {
      id: 1,
      name: 'Claude',
      platform: 'anthropic',
      rate_multiplier: 0.3,
      is_exclusive: false,
      models: [
        {
          name: 'claude-sonnet-5-5',
          platform: 'anthropic',
          pricing: {
            billing_mode: 'token',
            input_price: 0.000002,
            output_price: 0.00001,
            cache_read_price: 0.0000001,
          },
          official_pricing: {
            input_price: 0.000002,
            output_price: 0.00001,
          },
        },
      ],
    },
    {
      id: 2,
      name: 'OpenAI',
      platform: 'openai',
      rate_multiplier: 0.2,
      is_exclusive: false,
      models: [
        {
          name: 'gpt-6.3-astra',
          platform: 'openai',
          pricing: {
            billing_mode: 'token',
            input_price: 0.000008,
            output_price: 0.00004,
            cache_read_price: 0.0000004,
          },
          official_pricing: {
            input_price: 0.000008,
            output_price: 0.00004,
          },
        },
      ],
    },
    {
      id: 3,
      name: 'DeepSeek Official API',
      platform: 'deepseek',
      rate_multiplier: 0.31,
      is_exclusive: false,
      models: [
        {
          name: 'deepseek-v4.1-flash',
          platform: 'deepseek',
          pricing: {
            billing_mode: 'token',
            input_price: 0.00000015,
            output_price: 0.0000006,
            cache_read_price: 0.000000003,
          },
          official_pricing: {
            input_price: 0.00000015,
            output_price: 0.0000006,
          },
        },
      ],
    },
  ],
  latest_models: [],
}

function makeRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/compare/:competitor', name: 'CompareCompetitor', component: CompareCompetitorView },
      { path: '/guides/:tool', name: 'ToolGuide', component: ToolGuideView },
      { path: '/pricing/:provider', name: 'ProviderPricing', component: ProviderPricingView },
      { path: '/models/:modelId(.+)', name: 'ModelDetail', component: { template: '<div />' } },
      { path: '/model-plaza', name: 'ModelPlaza', component: { template: '<div />' } },
      { path: '/home', name: 'Home', component: { template: '<div />' } },
      { path: '/quickstart', name: 'Quickstart', component: { template: '<div />' } },
      { path: '/register', name: 'Register', component: { template: '<div />' } },
    ],
  })
}

async function mountRoute(component: unknown, path: string) {
  const router = makeRouter()
  await router.push(path)
  await router.isReady()
  const wrapper = mount(component as never, {
    global: {
      plugins: [router],
      stubs: {
        PublicSiteHeader: { template: '<header />' },
        PublicSiteFooter: { template: '<footer />' },
        PlatformIcon: { template: '<span />' },
      },
    },
  })
  await flushPromises()
  return wrapper
}

describe('SEO Growth Hubs (Compare, Tool Guides, Claude Code Pricing)', () => {
  beforeEach(() => {
    mockLocale.value = 'en'
    mockGetModelPlaza.mockResolvedValue(sampleCatalog)
    document.head.innerHTML = '<meta name="public-site-origin" content="https://openmo.dev">'
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('recognizes /compare/*, /guides/*, and /pricing/claude-code as localized public SEO URLs', () => {
    expect(localeHasPublicUrl('/compare/openrouter')).toBe(true)
    expect(localeHasPublicUrl('/compare/siliconflow')).toBe(true)
    expect(localeHasPublicUrl('/guides/codex')).toBe(true)
    expect(localeHasPublicUrl('/guides/opencode')).toBe(true)
    expect(localeHasPublicUrl('/pricing/claude-code')).toBe(true)
    expect(resolvePublicSeoLocale('/compare/openrouter', '')).toBe('en')
    expect(resolvePublicSeoLocale('/guides/codex', '?lang=zh')).toBe('zh')
    expect(resolvePublicSeoLocale('/pricing/claude-code', '?lang=pt-BR')).toBe('pt-BR')
  })

  it('renders /compare/openrouter with disclosure, feature matrix, live prices, FAQPage & canonical', async () => {
    const wrapper = await mountRoute(CompareCompetitorView, '/compare/openrouter')

    expect(wrapper.find('[data-testid="compare-disclosure"]').text()).toContain('Published by OpenMo')
    expect(wrapper.find('[data-testid="compare-feature-matrix"]').text()).toContain('OpenRouter')
    expect(wrapper.find('[data-testid="compare-live-pricing"]').text()).toContain('gpt-6.3-astra')
    expect(wrapper.find('[data-testid="compare-live-pricing"]').text()).toContain('claude-sonnet-5-5')
    expect(wrapper.find('[data-testid="compare-migration"]').text()).toContain('https://openmo.dev/v1')
    expect(wrapper.find('[data-testid="compare-faq"]').exists()).toBe(true)

    const canonical = document.querySelector<HTMLLinkElement>('link[rel="canonical"]')?.href
    expect(canonical).toBe('https://openmo.dev/compare/openrouter')
    const graph = JSON.parse(document.getElementById('public-seo-jsonld')!.textContent!)['@graph'] as Record<string, unknown>[]
    expect(graph.some((node) => node['@type'] === 'FAQPage')).toBe(true)
    expect(graph.some((node) => node['@type'] === 'BreadcrumbList')).toBe(true)
  })

  it('canonicalizes /compare/openrouter-alternatives and returns noindex for unknown competitor', async () => {
    await mountRoute(CompareCompetitorView, '/compare/openrouter-alternatives')
    expect(document.querySelector<HTMLLinkElement>('link[rel="canonical"]')?.href).toBe(
      'https://openmo.dev/compare/openrouter'
    )

    const unknown = await mountRoute(CompareCompetitorView, '/compare/nonexistent')
    expect(unknown.find('[data-testid="compare-not-found"]').exists()).toBe(true)
    expect(document.querySelector<HTMLMetaElement>('meta[name="robots"]')?.content).toBe('noindex')
  })

  it('renders /guides/codex and /guides/opencode with config snippets, live models & TechArticle JSON-LD', async () => {
    const codex = await mountRoute(ToolGuideView, '/guides/codex')
    expect(codex.find('[data-testid="guide-config-snippet"]').text()).toContain('wire_api = "responses"')
    expect(codex.find('[data-testid="guide-config-snippet"]').text()).toContain('https://openmo.dev/v1')
    expect(codex.find('[data-testid="guide-recommended-models"]').text()).toContain('gpt-6.3-astra')
    const codexGraph = JSON.parse(document.getElementById('public-seo-jsonld')!.textContent!)['@graph'] as Record<string, unknown>[]
    expect(codexGraph.some((node) => node['@type'] === 'TechArticle')).toBe(true)
    expect(codexGraph.some((node) => node['@type'] === 'FAQPage')).toBe(true)

    const opencode = await mountRoute(ToolGuideView, '/guides/opencode')
    expect(opencode.find('[data-testid="guide-config-snippet"]').text()).toContain('opencode.ai/config.json')
    expect(opencode.find('[data-testid="guide-recommended-models"]').text()).toContain('claude-sonnet-5-5')
    expect(document.querySelector<HTMLLinkElement>('link[rel="canonical"]')?.href).toBe(
      'https://openmo.dev/guides/opencode'
    )
  })

  it('renders /pricing/claude-code with subscription vs API table, ANTHROPIC_BASE_URL snippet & FAQPage', async () => {
    const wrapper = await mountRoute(ProviderPricingView, '/pricing/claude-code')

    expect(wrapper.find('[data-testid="claude-code-sub-vs-api"]').text()).toContain('Claude Pro')
    expect(wrapper.find('[data-testid="claude-code-sub-vs-api"]').text()).toContain('Claude Max')
    expect(wrapper.find('[data-testid="provider-pricing-table"]').text()).toContain('claude-sonnet-5-5')
    expect(wrapper.find('[data-testid="provider-api-setup"]').text()).toContain('ANTHROPIC_BASE_URL="https://openmo.dev"')
    expect(wrapper.find('[data-testid="claude-code-verdict"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="claude-code-faq"]').exists()).toBe(true)

    expect(document.querySelector<HTMLLinkElement>('link[rel="canonical"]')?.href).toBe(
      'https://openmo.dev/pricing/claude-code'
    )
    const graph = JSON.parse(document.getElementById('public-seo-jsonld')!.textContent!)['@graph'] as Record<string, unknown>[]
    expect(graph.some((node) => node['@type'] === 'CollectionPage')).toBe(true)
    expect(graph.some((node) => node['@type'] === 'FAQPage')).toBe(true)
  })
})

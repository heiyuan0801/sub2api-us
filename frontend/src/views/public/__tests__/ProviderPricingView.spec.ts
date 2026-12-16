import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { ref } from 'vue'
import { createRouter, createMemoryHistory } from 'vue-router'
import ProviderPricingView from '../ProviderPricingView.vue'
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
      name: 'DeepSeek Official API',
      platform: 'deepseek',
      rate_multiplier: 0.4,
      is_exclusive: false,
      models: [
        {
          name: 'deepseek-v4-pro',
          platform: 'deepseek',
          pricing: {
            billing_mode: 'token',
            input_price: 0.00000066,
            output_price: 0.00000198,
            cache_read_price: 0.000000022,
          },
          official_pricing: {
            input_price: 0.00000066,
            output_price: 0.00000198,
          },
        },
      ],
    },
    {
      id: 2,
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
  ],
  latest_models: [],
}

async function mountAt(path: string) {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/pricing/:provider', name: 'ProviderPricing', component: ProviderPricingView },
      { path: '/compare/:competitor', name: 'CompareCompetitor', component: { template: '<div />' } },
      { path: '/guides/:tool', name: 'ToolGuide', component: { template: '<div />' } },
      { path: '/blog/:slug', name: 'BlogArticle', component: { template: '<div />' } },
      { path: '/models/:modelId(.+)', name: 'ModelDetail', component: { template: '<div />' } },
      { path: '/model-plaza', name: 'ModelPlaza', component: { template: '<div />' } },
      { path: '/home', name: 'Home', component: { template: '<div />' } },
      { path: '/quickstart', name: 'Quickstart', component: { template: '<div />' } },
      { path: '/register', name: 'Register', component: { template: '<div />' } },
    ],
  })
  await router.push(path)
  await router.isReady()
  const wrapper = mount(ProviderPricingView, {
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

describe('ProviderPricingView', () => {
  beforeEach(() => {
    mockLocale.value = 'en'
    mockGetModelPlaza.mockResolvedValue(sampleCatalog)
    document.head.innerHTML = '<meta name="public-site-origin" content="https://openmo.dev">'
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('renders DeepSeek pricing table, calculator, sibling hub links, and CollectionPage JSON-LD', async () => {
    const wrapper = await mountAt('/pricing/deepseek')

    expect(wrapper.find('[data-testid="provider-pricing-table"]').text()).toContain('deepseek-v4-pro')
    expect(wrapper.find('[data-testid="provider-max-savings"]').text()).toContain('60%')
    expect(wrapper.find('[data-testid="provider-cost-calculator"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="calc-monthly-savings"]').text()).toContain('%')
    expect(wrapper.find('[data-testid="other-provider-hubs"]').text()).toContain('Anthropic Claude')

    const jsonLd = JSON.parse(document.getElementById('public-seo-jsonld')!.textContent!)
    const graph = jsonLd['@graph'] as Record<string, unknown>[]
    expect(graph.some((node) => node['@type'] === 'CollectionPage')).toBe(true)
    expect(graph.some((node) => node['@type'] === 'ItemList')).toBe(true)
    expect(graph.some((node) => node['@type'] === 'BreadcrumbList')).toBe(true)
  })

  it('normalizes /pricing/claude?lang=pt-BR to canonical /pricing/anthropic?lang=pt-BR', async () => {
    mockLocale.value = 'pt-BR'
    const wrapper = await mountAt('/pricing/claude?lang=pt-BR')

    expect(wrapper.text()).toContain('Preços e Custos da API Anthropic Claude')
    expect(wrapper.text()).toContain('claude-sonnet-5-5')
    const canonical = document.querySelector<HTMLLinkElement>('link[rel="canonical"]')?.href
    expect(canonical).toBe('https://openmo.dev/pricing/anthropic?lang=pt-BR')
  })

  it('renders not-found fallback and sets noindex for unknown providers', async () => {
    const wrapper = await mountAt('/pricing/nonexistent')

    expect(wrapper.find('[data-testid="provider-pricing-not-found"]').exists()).toBe(true)
    const robots = document.querySelector<HTMLMetaElement>('meta[name="robots"]')?.content
    expect(robots).toBe('noindex')
  })
})

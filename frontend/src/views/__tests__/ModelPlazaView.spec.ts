import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { reactive, ref } from 'vue'
import type { ModelPlazaResponse } from '@/api/modelPlaza'

const mocks = vi.hoisted(() => ({
  getModelPlaza: vi.fn<() => Promise<ModelPlazaResponse>>(),
  fetchPublicSettings: vi.fn(),
}))

const routeState = reactive({
  path: '/model-plaza',
  fullPath: '/model-plaza',
  query: {} as Record<string, string>,
})

const authState = reactive({
  isAuthenticated: false,
  user: null as { id?: number } | null,
})

const appState = reactive({
  publicSettingsLoaded: true,
  cachedPublicSettings: null as Record<string, unknown> | null,
  fetchPublicSettings: mocks.fetchPublicSettings,
})

vi.mock('@/api/modelPlaza', () => ({
  getModelPlaza: mocks.getModelPlaza,
}))

vi.mock('@/stores/auth', () => ({ useAuthStore: () => authState }))
vi.mock('@/stores/app', () => ({ useAppStore: () => appState }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard: vi.fn() }) }))

vi.mock('vue-router', () => ({
  RouterLink: {
    props: ['to'],
    template: '<a :href="typeof to === \'string\' ? to : to.path"><slot /></a>',
  },
  useRoute: () => routeState,
}))

vi.mock('vue-i18n', async (importOriginal) => ({
  ...(await importOriginal<typeof import('vue-i18n')>()),
  useI18n: () => ({
    locale: ref('en'),
    t: (key: string) => key,
    n: String,
  }),
}))

import ModelPlazaView from '../ModelPlazaView.vue'

describe('ModelPlazaView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    routeState.path = '/model-plaza'
    routeState.fullPath = '/model-plaza'
    routeState.query = {}
    authState.isAuthenticated = false
    authState.user = null
  })

  it('renders stable section.market-results skeleton while loading and shows honest guest catalog note when unauthenticated', async () => {
    let resolvePlaza!: (value: ModelPlazaResponse) => void
    mocks.getModelPlaza.mockImplementationOnce(() => new Promise<ModelPlazaResponse>((resolve) => {
      resolvePlaza = resolve
    }))

    const wrapper = mount(ModelPlazaView, {
      global: {
        stubs: {
          PublicSiteHeader: true,
          PublicSiteFooter: true,
          PlatformIcon: true,
          Icon: true,
          PlazaModelDetail: true,
        },
      },
    })

    // Hero heading and subtitle are rendered immediately matching the SSR shell for zero CLS
    expect(wrapper.get('h1').text()).toBe('publicSite.market.heading')
    expect(wrapper.get('.catalog-intro p').text()).toBe('seo.market.description')

    // While pending: skeleton filters, totals, toolbar, and min-h-[560px] section.market-results are rendered
    expect(wrapper.find('[data-testid="market-filters-skeleton"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="provider-nav-skeleton"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="catalog-totals-skeleton"]').exists()).toBe(true)
    const section = wrapper.get('section.market-results')
    expect(section.classes()).toContain('min-h-[560px]')
    expect(section.find('[data-testid="market-results-skeleton"]').exists()).toBe(true)

    // Unauthenticated guest catalog note is visible with login CTA
    const guestNote = wrapper.get('[data-testid="plaza-guest-catalog-note"]')
    expect(guestNote.text()).toContain('modelPlaza.anonymousHint')
    expect(guestNote.get('a').attributes('href')).toBe('/login')

    // After catalog resolves, real filter bar & results replace skeletons cleanly
    resolvePlaza({
      description: '',
      groups: [
        {
          id: 1,
          name: 'Public Group',
          description: 'Public access',
          platform: 'openai',
          subscription_type: 'standard',
          rate_multiplier: 1,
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
          models: [{ name: 'gpt-4o', platform: 'openai', pricing: null, official_pricing: null }],
        },
      ],
    })
    await flushPromises()

    expect(wrapper.find('[data-testid="market-filters-skeleton"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="market-filters"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="market-results-skeleton"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('gpt-4o')
    wrapper.unmount()
  })

  it('hides guest catalog note when authenticated', async () => {
    authState.isAuthenticated = true
    authState.user = { id: 42 }
    mocks.getModelPlaza.mockResolvedValueOnce({ description: '', groups: [] })

    const wrapper = mount(ModelPlazaView, {
      global: {
        stubs: {
          PublicSiteHeader: true,
          PublicSiteFooter: true,
          PlatformIcon: true,
          Icon: true,
          PlazaModelDetail: true,
        },
      },
    })
    await flushPromises()

    expect(wrapper.find('[data-testid="plaza-guest-catalog-note"]').exists()).toBe(false)
    wrapper.unmount()
  })
})

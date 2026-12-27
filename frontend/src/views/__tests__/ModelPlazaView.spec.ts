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
  showInfo: vi.fn(),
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

  it('renders standalone header, min-h-[560px] skeleton while loading, guest catalog note, and group pricing cards on resolve', async () => {
    let resolvePlaza!: (value: ModelPlazaResponse) => void
    mocks.getModelPlaza.mockImplementationOnce(() => new Promise<ModelPlazaResponse>((resolve) => {
      resolvePlaza = resolve
    }))

    const wrapper = mount(ModelPlazaView, {
      global: {
        stubs: {
          PublicSiteHeader: { template: '<header data-testid="public-header" />' },
          PublicSiteFooter: { template: '<footer data-testid="public-footer" />' },
          PlatformIcon: true,
          Icon: true,
          PlazaModelDetail: true,
        },
      },
    })

    expect(wrapper.find('[data-testid="public-header"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="public-footer"]').exists()).toBe(true)
    expect(wrapper.get('main').classes()).toContain('console-signal')
    expect(wrapper.get('main').classes()).toContain('model-plaza-public')
    expect(wrapper.get('main').classes()).toContain('max-w-[1440px]')

    // Page title & description render immediately
    expect(wrapper.get('h1').text()).toBe('modelPlaza.title')

    // Anti-CLS loading skeleton reserves min-h-[560px]
    const skeleton = wrapper.get('[data-testid="plaza-loading-skeleton"]')
    expect(skeleton.classes()).toContain('min-h-[560px]')

    // Unauthenticated guest catalog note is visible with login CTA
    const guestNote = wrapper.get('[data-testid="plaza-guest-catalog-note"]')
    expect(guestNote.text()).toContain('modelPlaza.anonymousHint')
    expect(guestNote.get('a').attributes('href')).toBe('/login')

    // After catalog resolves, real filter bar & group pricing section replace skeletons cleanly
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

    expect(wrapper.find('[data-testid="plaza-loading-skeleton"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="plaza-filters"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="plaza-group-section"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="provider-hub-links"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('gpt-4o')
    wrapper.unmount()
  })

  it('hides guest catalog note when authenticated in standalone mode', async () => {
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

  it('renders embedded inside AppLayout when ?embedded=1 and authenticated, hiding public chrome and SEO hub strip', async () => {
    routeState.query = { embedded: '1' }
    routeState.fullPath = '/model-plaza?embedded=1'
    authState.isAuthenticated = true
    authState.user = { id: 7 }
    mocks.getModelPlaza.mockResolvedValueOnce({
      description: '',
      groups: [
        {
          id: 1,
          name: 'DeepSeek Official API',
          description: '',
          platform: 'deepseek',
          subscription_type: 'standard',
          rate_multiplier: 0.35,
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
          models: [{ name: 'deepseek-chat', platform: 'deepseek', pricing: null, official_pricing: null }],
        },
      ],
    })

    const wrapper = mount(ModelPlazaView, {
      global: {
        stubs: {
          AppLayout: { template: '<div data-testid="app-layout"><slot /></div>' },
          PublicSiteHeader: { template: '<header data-testid="public-header" />' },
          PublicSiteFooter: { template: '<footer data-testid="public-footer" />' },
          PlatformIcon: true,
          Icon: true,
          PlazaModelDetail: true,
        },
      },
    })
    await flushPromises()

    expect(wrapper.find('[data-testid="app-layout"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="public-header"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="public-footer"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="plaza-guest-catalog-note"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="provider-hub-links"]').exists()).toBe(false)
    expect(wrapper.find('h1').exists()).toBe(false)
    expect(wrapper.text()).toContain('deepseek-chat')
    wrapper.unmount()
  })

  it('falls back to standalone layout when ?embedded=1 but unauthenticated', async () => {
    routeState.query = { embedded: '1' }
    authState.isAuthenticated = false
    mocks.getModelPlaza.mockResolvedValueOnce({ description: '', groups: [] })

    const wrapper = mount(ModelPlazaView, {
      global: {
        stubs: {
          AppLayout: { template: '<div data-testid="app-layout"><slot /></div>' },
          PublicSiteHeader: { template: '<header data-testid="public-header" />' },
          PublicSiteFooter: { template: '<footer data-testid="public-footer" />' },
          PlatformIcon: true,
          Icon: true,
          PlazaModelDetail: true,
        },
      },
    })
    await flushPromises()

    expect(wrapper.find('[data-testid="app-layout"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="public-header"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="plaza-guest-catalog-note"]').exists()).toBe(true)
    wrapper.unmount()
  })
})

import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { ref } from 'vue'

import HomeView from '../HomeView.vue'

const { appStore, authStore, getModelPlaza, getPublicGroups } = vi.hoisted(() => ({
  appStore: {
    cachedPublicSettings: {} as Record<string, unknown>,
    siteName: 'Fallback site',
    siteLogo: '',
    docUrl: '',
    publicSettingsLoaded: true,
    fetchPublicSettings: vi.fn(),
  },
  authStore: {
    isAuthenticated: false,
    isAdmin: false,
    user: null as { id?: number; email?: string } | null,
    token: null as string | null,
    checkAuth: vi.fn(),
  },
  getModelPlaza: vi.fn(),
  getPublicGroups: vi.fn(),
}))

vi.mock('@/stores', () => ({
  useAppStore: () => appStore,
  useAuthStore: () => authStore,
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => appStore,
}))

vi.mock('@/stores/auth', () => ({ useAuthStore: () => authStore }))
vi.mock('vue-router', async (original) => ({ ...(await original<typeof import('vue-router')>()), useRoute: () => ({ name: 'Home', fullPath: '/home' }), useRouter: () => ({ push: vi.fn() }) }))
vi.mock('@/api/modelPlaza', () => ({
  getModelPlaza,
  getPublicGroups,
}))

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key, locale: ref('en') }),
  }
})

function mountHome(settings: Record<string, unknown> = {}) {
  appStore.cachedPublicSettings = {
    site_name: 'Test site',
    site_subtitle: 'Test subtitle',
    ...settings,
  }

  return mount(HomeView, {
    global: {
      stubs: {
        RouterLink: RouterLinkStub,
        LocaleSwitcher: { template: '<div data-testid="locale-switcher" />' },
        Icon: { template: '<span data-testid="icon" />' },
      },
    },
  })
}

function compactDestination(wrapper: ReturnType<typeof mountHome>) {
  return wrapper.get('[data-testid="compact-home"] main').findComponent(RouterLinkStub).props('to')
}

function modelPlazaDestination(wrapper: ReturnType<typeof mountHome>) {
  return wrapper
    .findAllComponents(RouterLinkStub)
    .find((link) => link.props('to') === '/model-plaza')
    ?.props('to')
}

describe('HomeView compact mode', () => {
  beforeEach(() => {
    authStore.isAuthenticated = false
    authStore.isAdmin = false
    authStore.user = null
    authStore.token = null
    authStore.checkAuth.mockClear()
    appStore.fetchPublicSettings.mockClear()
    getModelPlaza.mockReset().mockResolvedValue({ groups: [] })
    getPublicGroups.mockReset().mockResolvedValue({ groups: [] })
    localStorage.clear()
    vi.spyOn(window, 'matchMedia').mockReturnValue({
      matches: false,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    } as unknown as MediaQueryList)
  })

  it('renders custom HTML ahead of compact mode', () => {
    const wrapper = mountHome({
      compact_home_enabled: true,
      home_content: '<section id="custom-home">Custom home</section>',
    })

    expect(wrapper.get('#custom-home').text()).toBe('Custom home')
    expect(wrapper.find('[data-testid="compact-home"]').exists()).toBe(false)
  })

  it('renders custom URL content ahead of compact mode', () => {
    const wrapper = mountHome({
      compact_home_enabled: true,
      home_content: ' https://example.com/home ',
    })

    expect(wrapper.get('iframe').attributes('src')).toBe('https://example.com/home')
    expect(wrapper.find('[data-testid="compact-home"]').exists()).toBe(false)
  })

  it('treats whitespace-only custom content as empty and selects compact mode', () => {
    const wrapper = mountHome({ compact_home_enabled: true, home_content: ' \n\t ' })

    expect(wrapper.get('[data-testid="compact-home"]').text()).toContain('Test site')
  })

  it.each([undefined, false])('selects the default home when compact mode is %s', (enabled) => {
    const settings = enabled === undefined ? {} : { compact_home_enabled: enabled }
    const wrapper = mountHome(settings)

    expect(wrapper.find('[data-testid="compact-home"]').exists()).toBe(false)
    expect(wrapper.find('#api-example').exists()).toBe(true)
  })

  it('links unauthenticated visitors to login', () => {
    expect(compactDestination(mountHome({ compact_home_enabled: true }))).toBe('/login')
  })

  it('links authenticated users to their dashboard', () => {
    authStore.isAuthenticated = true

    expect(compactDestination(mountHome({ compact_home_enabled: true }))).toBe('/dashboard')
  })

  it('links administrators to the admin dashboard', () => {
    authStore.isAuthenticated = true
    authStore.isAdmin = true

    const wrapper = mountHome({ compact_home_enabled: true })
    expect(compactDestination(wrapper)).toBe('/admin/dashboard')
    expect(authStore.checkAuth).toHaveBeenCalledOnce()
    expect(appStore.fetchPublicSettings).not.toHaveBeenCalled()
  })

  it('shows the model plaza link to anonymous visitors when public access is enabled', () => {
    const wrapper = mountHome({
      compact_home_enabled: true,
      model_plaza_enabled: true,
      model_plaza_require_auth: false,
    })

    expect(modelPlazaDestination(wrapper)).toBe('/model-plaza')
  })

  it('hides the model plaza link from anonymous visitors when sign-in is required', () => {
    const wrapper = mountHome({
      compact_home_enabled: true,
      model_plaza_enabled: true,
      model_plaza_require_auth: true,
    })

    expect(modelPlazaDestination(wrapper)).toBeUndefined()
  })

  it('shows the model plaza link to authenticated visitors when sign-in is required', () => {
    authStore.isAuthenticated = true

    const wrapper = mountHome({
      compact_home_enabled: true,
      model_plaza_enabled: true,
      model_plaza_require_auth: true,
    })

    expect(modelPlazaDestination(wrapper)).toBe('/model-plaza')
  })

  it('shows the model plaza link in the default home header', () => {
    const wrapper = mountHome({
      model_plaza_enabled: true,
      model_plaza_require_auth: false,
    })

    expect(modelPlazaDestination(wrapper)).toBe('/model-plaza')
  })

  it('hides the model plaza link when the feature is disabled', () => {
    const wrapper = mountHome({
      compact_home_enabled: true,
      model_plaza_enabled: false,
      model_plaza_require_auth: false,
    })

    expect(modelPlazaDestination(wrapper)).toBeUndefined()
    expect(getPublicGroups).not.toHaveBeenCalled()
  })

  it('loads real public groups for the savings calculator when model_plaza_enabled is false', async () => {
    getPublicGroups.mockResolvedValueOnce({
      groups: [
        {
          id: 7,
          name: 'Claude Direct',
          description: '',
          platform: 'anthropic',
          subscription_type: 'standard',
          rate_multiplier: 0.6,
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
          models: [],
        },
      ],
    })

    const wrapper = mountHome({
      compact_home_enabled: false,
      model_plaza_enabled: false,
    })
    await flushPromises()

    expect(getModelPlaza).not.toHaveBeenCalled()
    expect(getPublicGroups).toHaveBeenCalledTimes(1)
    expect(wrapper.find('[data-testid="compact-home"]').exists()).toBe(false)
  })

  it('falls back to getPublicGroups when model plaza is enabled but returns 0 groups', async () => {
    getModelPlaza.mockResolvedValueOnce({ description: '', groups: [] })
    getPublicGroups.mockResolvedValueOnce({
      groups: [
        {
          id: 9,
          name: 'OpenAI',
          description: '',
          platform: 'openai',
          subscription_type: 'standard',
          rate_multiplier: 0.8,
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
          models: [],
        },
      ],
    })

    mountHome({
      compact_home_enabled: false,
      model_plaza_enabled: true,
      model_plaza_require_auth: false,
    })
    await flushPromises()

    expect(getModelPlaza).toHaveBeenCalledTimes(1)
    expect(getPublicGroups).toHaveBeenCalledTimes(1)
  })

  it('hides the top signup promo banner when signup trial credit is disabled or zero', async () => {
    const wrapperDisabled = mountHome({
      compact_home_enabled: false,
      registration_enabled: true,
      trial_credit_enabled: false,
      trial_credit_signup_amount: 5,
    })
    await flushPromises()
    expect(wrapperDisabled.find('[data-testid="home-signup-promo-banner"]').exists()).toBe(false)

    const wrapperZero = mountHome({
      compact_home_enabled: false,
      registration_enabled: true,
      trial_credit_enabled: true,
      trial_credit_signup_amount: 0,
    })
    await flushPromises()
    expect(wrapperZero.find('[data-testid="home-signup-promo-banner"]').exists()).toBe(false)
  })

  it('renders the top signup promo banner with the configured trial credit amount and supports dismissal', async () => {
    const wrapper = mountHome({
      compact_home_enabled: false,
      registration_enabled: true,
      trial_credit_enabled: true,
      trial_credit_signup_amount: 2.5,
    })
    await flushPromises()

    const banner = wrapper.get('[data-testid="home-signup-promo-banner"]')
    expect(banner.text()).toContain('$2.5')
    const cta = banner.findComponent(RouterLinkStub)
    expect(cta.props('to')).toBe('/register')

    await wrapper.get('[data-testid="home-signup-promo-dismiss"]').trigger('click')
    expect(wrapper.find('[data-testid="home-signup-promo-banner"]').exists()).toBe(false)
  })

  it('routes signed-in users from the top promo banner CTA to the dashboard', async () => {
    authStore.isAuthenticated = true
    const wrapper = mountHome({
      compact_home_enabled: false,
      registration_enabled: true,
      trial_credit_enabled: true,
      trial_credit_signup_amount: 5,
    })
    await flushPromises()

    const banner = wrapper.get('[data-testid="home-signup-promo-banner"]')
    expect(banner.text()).toContain('$5')
    expect(banner.findComponent(RouterLinkStub).props('to')).toBe('/dashboard')
  })
})

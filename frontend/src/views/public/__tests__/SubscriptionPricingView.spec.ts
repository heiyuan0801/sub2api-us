import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { ref } from 'vue'
import SubscriptionPricingView from '../SubscriptionPricingView.vue'
import type { PublicSubscriptionPlansResponse } from '@/types/payment'

const { getPublicPlansMock, authState, appState, routeState } = vi.hoisted(() => ({
  getPublicPlansMock: vi.fn(),
  authState: { isAuthenticated: false, user: null as { id: number } | null },
  appState: {
    siteName: 'OpenMo',
    siteLogo: '',
    cachedPublicSettings: {
      site_name: 'OpenMo',
      model_plaza_enabled: true,
      model_plaza_require_auth: false,
      subscription_enabled: true,
      payment_enabled: true,
    } as Record<string, unknown>,
  },
  routeState: {
    path: '/plans',
    fullPath: '/plans',
    query: {} as Record<string, unknown>,
  },
}))

vi.mock('@/api/payment', () => ({
  paymentAPI: {
    getPublicPlans: getPublicPlansMock,
  },
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string, params?: Record<string, unknown>) =>
      params ? `${key}:${JSON.stringify(params)}` : key,
    locale: ref('en'),
  }),
}))

vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  RouterLink: {
    props: ['to'],
    template: '<a :data-to="typeof to === \'string\' ? to : JSON.stringify(to)"><slot /></a>',
  },
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => authState,
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => appState,
}))

vi.mock('@/composables/useRoutePrefetch', () => ({
  prefetchPath: vi.fn(),
}))

vi.mock('@/utils/publicSeo', () => ({
  indexablePublicQuery: () => true,
  writePageHead: vi.fn(),
}))

vi.mock('@/components/public/PublicSiteHeader.vue', () => ({
  default: { template: '<header data-testid="stub-header" />' },
}))

vi.mock('@/components/public/PublicSiteFooter.vue', () => ({
  default: { template: '<footer data-testid="stub-footer" />' },
}))

enableAutoUnmount(afterEach)

function sampleResponse(): PublicSubscriptionPlansResponse {
  return {
    subscription_enabled: true,
    payment_enabled: true,
    subscription_usd_to_cny_rate: 7.2,
    plans: [
      {
        id: 1,
        group_id: 9,
        group_platform: 'composite',
        group_name: 'OpenMo Go Pool',
        group_description: 'Multi-model composite pool',
        rate_multiplier: 1,
        window_hours: 5,
        window_limit_usd: 15,
        weekly_limit_usd: 40,
        monthly_limit_usd: 100,
        allow_balance_overflow: true,
        waffo_recurring: true,
        name: 'OpenMo Go Pro',
        description: 'Best coding plan',
        price: 19.99,
        original_price: 29.99,
        currency: 'USD',
        validity_days: 30,
        validity_unit: 'month',
        features: ['5h rolling burst $15', 'Extra Usage overflow'],
        display_tags: ['recommended'],
        models: [
          {
            name: 'deepseek-chat',
            platform: 'deepseek',
            pricing: {
              billing_mode: 'token',
              input_price: 2.8e-8,
              output_price: 4.2e-8,
              cache_read_price: 7e-9,
              cache_write_price: null,
              per_request_price: null,
            },
            official_pricing: {
              input_price: 2.8e-7,
              output_price: 4.2e-7,
              cache_write_price: null,
              cache_read_price: null,
            },
          },
          {
            name: 'gpt-5.4',
            platform: 'openai',
            pricing: {
              billing_mode: 'token',
              input_price: 5e-7,
              output_price: 3e-6,
              cache_read_price: null,
              cache_write_price: null,
              per_request_price: null,
            },
            official_pricing: {
              input_price: 2.5e-6,
              output_price: 1.5e-5,
              cache_write_price: null,
              cache_read_price: null,
            },
          },
        ],
      },
      {
        id: 2,
        group_id: 10,
        group_platform: 'anthropic',
        group_name: 'Claude Direct',
        rate_multiplier: 0.5,
        monthly_limit_usd: 60,
        allow_balance_overflow: false,
        waffo_recurring: false,
        name: 'Claude Starter',
        description: 'Focused Claude access',
        price: 29,
        currency: 'USD',
        validity_days: 30,
        validity_unit: 'month',
        features: ['Monthly $60 quota'],
        display_tags: [],
        models: [
          {
            name: 'claude-sonnet-4-5',
            platform: 'anthropic',
            pricing: {
              billing_mode: 'token',
              input_price: 3e-6,
              output_price: 1.5e-5,
              cache_read_price: null,
              cache_write_price: null,
              per_request_price: null,
            },
            official_pricing: {
              input_price: 3e-6,
              output_price: 1.5e-5,
              cache_write_price: null,
              cache_read_price: null,
            },
          },
        ],
      },
    ],
  }
}

function mountView() {
  return mount(SubscriptionPricingView, {
    global: {
      stubs: {
        PlatformIcon: { template: '<span class="platform-icon-stub" />' },
      },
    },
  })
}

describe('SubscriptionPricingView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    authState.isAuthenticated = false
    authState.user = null
  })

  it('renders plan cards, included model chips, effective deduction rates, and savings badges', async () => {
    getPublicPlansMock.mockResolvedValueOnce({ data: sampleResponse() })
    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('[data-testid="subscription-plans-grid"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="plan-card-1"]').text()).toContain('OpenMo Go Pro')
    expect(wrapper.find('[data-testid="plan-card-1"]').text()).toContain('$19.99')
    expect(wrapper.find('[data-testid="plan-card-1"]').text()).toContain('publicSite.subscriptionPlans.extraUsageBadge')
    expect(wrapper.find('[data-testid="plan-card-1"]').text()).toContain('publicSite.subscriptionPlans.autoRenewBadge')

    // Preview chips on plan 1 include deepseek-chat and gpt-5.4
    const preview1 = wrapper.find('[data-testid="plan-models-preview-1"]').text()
    expect(preview1).toContain('deepseek-chat')
    expect(preview1).toContain('gpt-5.4')

    // Model matrix shows all 3 rows with effective rates and savings %
    const dsRow = wrapper.find('[data-testid="model-row-deepseek-chat"]')
    expect(dsRow.exists()).toBe(true)
    expect(dsRow.text()).toContain('$0.028')
    expect(dsRow.text()).toContain('$0.042')
    expect(dsRow.text()).toContain('$0.28 / $0.42')
    expect(dsRow.text()).toContain('{"percent":90}')

    // Plan 2 has rate_multiplier=0.5 on claude-sonnet-4-5 ($3 -> $1.50, 50% savings)
    const claudeRow = wrapper.find('[data-testid="model-row-claude-sonnet-4-5"]')
    expect(claudeRow.exists()).toBe(true)
    expect(claudeRow.text()).toContain('$1.50')
    expect(claudeRow.text()).toContain('{"percent":50}')

    // Guest CTA routes to /register with redirect to /payment?tab=subscription&plan_id=1
    const guestCta = wrapper.find('[data-testid="plan-cta-1"]')
    expect(guestCta.attributes('data-to')).toContain('/register')
    expect(guestCta.attributes('data-to')).toContain('/payment?tab=subscription&plan_id=1')
  })

  it('links authenticated users directly to subscription checkout and filters models by plan, provider, and search', async () => {
    authState.isAuthenticated = true
    authState.user = { id: 42 }
    getPublicPlansMock.mockResolvedValueOnce({ data: sampleResponse() })

    const wrapper = mountView()
    await flushPromises()

    // Authenticated CTA goes straight to /payment with tab=subscription and plan_id=1
    const authedCta = wrapper.find('[data-testid="plan-cta-1"]')
    expect(authedCta.attributes('data-to')).toContain('"/payment"')
    expect(authedCta.attributes('data-to')).toContain('"plan_id":"1"')

    // Switch to Plan 2 tab -> only claude-sonnet-4-5 visible
    await wrapper.find('[data-testid="plan-tab-2"]').trigger('click')
    expect(wrapper.find('[data-testid="model-row-claude-sonnet-4-5"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="model-row-deepseek-chat"]').exists()).toBe(false)

    // Back to All Plans, then filter by openai provider chip
    await wrapper.find('[data-testid="plan-tab-all"]').trigger('click')
    await wrapper.find('[data-testid="platform-chip-openai"]').trigger('click')
    expect(wrapper.find('[data-testid="model-row-gpt-5.4"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="model-row-deepseek-chat"]').exists()).toBe(false)

    // Reset platform to all and search for "deepseek"
    await wrapper.find('[data-testid="platform-chip-all"]').trigger('click')
    await wrapper.find('[data-testid="models-search-input"]').setValue('deepseek')
    expect(wrapper.find('[data-testid="model-row-deepseek-chat"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="model-row-gpt-5.4"]').exists()).toBe(false)
  })

  it('renders empty state when no plans are returned and retries on error', async () => {
    getPublicPlansMock.mockRejectedValueOnce(new Error('network error'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('[data-testid="subscription-pricing-error"]').exists()).toBe(true)

    getPublicPlansMock.mockResolvedValueOnce({
      data: {
        subscription_enabled: true,
        payment_enabled: true,
        subscription_usd_to_cny_rate: 0,
        plans: [],
      },
    })
    await wrapper.find('[data-testid="subscription-pricing-error"] button').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="subscription-pricing-empty"]').exists()).toBe(true)
  })
})

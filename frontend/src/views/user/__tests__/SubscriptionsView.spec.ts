import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import SubscriptionsView from '../SubscriptionsView.vue'
import type { UserSubscription } from '@/types'

const {
  getMySubscriptions,
  updateSubscriptionOverflow,
  updateSubscriptionAutoRenew,
  createWaffoPortalSession,
  getPlans,
  showSuccess,
  showError,
  invalidateCache,
  routerPush
} = vi.hoisted(() => ({
  getMySubscriptions: vi.fn(),
  updateSubscriptionOverflow: vi.fn(),
  updateSubscriptionAutoRenew: vi.fn(),
  createWaffoPortalSession: vi.fn(),
  getPlans: vi.fn(),
  showSuccess: vi.fn(),
  showError: vi.fn(),
  invalidateCache: vi.fn(),
  routerPush: vi.fn()
}))

vi.mock('@/api/subscriptions', () => ({
  default: {
    getMySubscriptions,
    updateSubscriptionOverflow,
    updateSubscriptionAutoRenew,
    createWaffoPortalSession
  }
}))

vi.mock('@/api/payment', () => ({
  paymentAPI: {
    getPlans
  }
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showSuccess,
    showError,
    cachedPublicSettings: null
  })
}))

vi.mock('@/stores/subscriptions', () => ({
  useSubscriptionStore: () => ({
    invalidateCache
  })
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({
    push: routerPush
  })
}))

vi.mock('vue-i18n', async () => ({
  ...(await vi.importActual<typeof import('vue-i18n')>('vue-i18n')),
  useI18n: () => ({
    t: (key: string, params?: Record<string, unknown>) =>
      params ? `${key} ${JSON.stringify(params)}` : key
  })
}))

function createSubscription(overrides: Partial<UserSubscription> = {}): UserSubscription {
  return {
    id: 101,
    user_id: 7,
    group_id: 5,
    status: 'active',
    starts_at: '2026-07-01T00:00:00.000Z',
    window_start: '2026-07-01T10:00:00.000Z',
    window_usage_usd: 1.25,
    overflow_to_balance: false,
    daily_usage_usd: 3.5,
    weekly_usage_usd: 12,
    monthly_usage_usd: 25,
    daily_window_start: '2026-07-01T00:00:00.000Z',
    weekly_window_start: '2026-06-29T00:00:00.000Z',
    monthly_window_start: '2026-07-01T00:00:00.000Z',
    created_at: '2026-07-01T00:00:00.000Z',
    updated_at: '2026-07-01T10:00:00.000Z',
    expires_at: '2026-08-01T00:00:00.000Z',
    group: {
      id: 5,
      name: 'Go Mode Plan',
      description: 'Rolling burst plan',
      platform: 'anthropic',
      rate_multiplier: 1,
      is_exclusive: false,
      status: 'active',
      subscription_type: 'subscription',
      window_hours: 5,
      window_limit_usd: 2,
      allow_balance_overflow: true,
      daily_limit_usd: 10,
      weekly_limit_usd: null,
      monthly_limit_usd: null,
      long_context_pricing_enabled: true,
      allow_image_generation: false,
      allow_batch_image_generation: false,
      image_count_billing: false,
      image_rate_independent: false,
      image_rate_multiplier: 1,
      batch_image_discount_multiplier: 0.5,
      batch_image_hold_multiplier: 0.6,
      image_price_1k: null,
      image_price_2k: null,
      image_price_4k: null,
      video_rate_independent: false,
      video_rate_multiplier: 1,
      video_price_480p: null,
      video_price_720p: null,
      video_price_1080p: null,
      web_search_price_per_call: null,
      search_price_per_1k: null,
      audio_realtime_price_per_min: null,
      audio_tts_price_per_million_chars: null,
      audio_stt_price_per_hour: null,
      peak_rate_enabled: false,
      peak_start: '',
      peak_end: '',
      peak_rate_multiplier: 1,
      claude_code_only: false,
      fallback_group_id: null,
      fallback_group_id_on_invalid_request: null,
      allow_live: false,
      require_oauth_only: false,
      require_privacy_set: false,
      created_at: '2026-07-01T00:00:00.000Z',
      updated_at: '2026-07-01T00:00:00.000Z'
    },
    ...overrides
  }
}

function mountView() {
  return mount(SubscriptionsView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        PageHeader: { template: '<div><slot /><slot name="actions" /></div>' },
        Icon: true,
        Skeleton: true,
        Switch: {
          name: 'Switch',
          props: ['modelValue', 'disabled'],
          emits: ['update:modelValue'],
          template:
            '<button type="button" data-test="switch-btn" :disabled="disabled" @click="$emit(\'update:modelValue\', !modelValue)">{{ modelValue ? "ON" : "OFF" }}</button>'
        }
      }
    }
  })
}

describe('user SubscriptionsView rolling window and Extra Usage', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    getPlans.mockResolvedValue({ data: [] })
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-07-01T12:30:00.000Z'))
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('renders rolling window progress bar, countdown timer, and Extra Usage toggle when enabled', async () => {
    const sub = createSubscription()
    getMySubscriptions.mockResolvedValue([sub])

    const wrapper = mountView()
    await flushPromises()

    const windowBlock = wrapper.get('[data-test="user-sub-window-usage"]')
    expect(windowBlock.text()).toContain('userSubscriptions.rollingWindow {"hours":5}')
    expect(windowBlock.text()).toContain('$1.25')
    expect(windowBlock.text()).toContain('$2.00')
    expect(wrapper.get('[data-test="user-sub-window-countdown"]').text()).toContain(
      'userSubscriptions.resetIn {"time":"2h 30m"}'
    )
    expect(wrapper.find('[data-test="user-sub-extra-usage"]').exists()).toBe(true)
    expect(wrapper.text()).not.toContain('userSubscriptions.unlimited')
  })

  it('toggles Extra Usage via API, updates local state, invalidates cache, and shows toast', async () => {
    const sub = createSubscription({ overflow_to_balance: false })
    getMySubscriptions.mockResolvedValue([sub])
    updateSubscriptionOverflow.mockResolvedValue({ ...sub, overflow_to_balance: true })

    const wrapper = mountView()
    await flushPromises()

    const toggle = wrapper.get('[data-test="user-sub-extra-usage-toggle"]')
    expect(toggle.text()).toBe('OFF')

    await toggle.trigger('click')
    await flushPromises()

    expect(updateSubscriptionOverflow).toHaveBeenCalledWith(101, true)
    expect(invalidateCache).toHaveBeenCalledTimes(1)
    expect(showSuccess).toHaveBeenCalledWith('userSubscriptions.extraUsageEnabled')
    expect(wrapper.get('[data-test="user-sub-extra-usage-toggle"]').text()).toBe('ON')
  })

  it('shows error toast and preserves state when Extra Usage toggle API fails', async () => {
    const sub = createSubscription({ overflow_to_balance: false })
    getMySubscriptions.mockResolvedValue([sub])
    updateSubscriptionOverflow.mockRejectedValue(new Error('Network failure'))

    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-test="user-sub-extra-usage-toggle"]').trigger('click')
    await flushPromises()

    expect(showError).toHaveBeenCalled()
    expect(wrapper.get('[data-test="user-sub-extra-usage-toggle"]').text()).toBe('OFF')
  })

  it('hides Extra Usage toggle when group does not allow balance overflow and disables toggle on expired subs', async () => {
    const baseSub = createSubscription()
    getMySubscriptions.mockResolvedValue([
      createSubscription({
        id: 201,
        group: { ...baseSub.group!, allow_balance_overflow: false }
      }),
      createSubscription({
        id: 202,
        status: 'expired',
        group: { ...baseSub.group!, allow_balance_overflow: true }
      })
    ])

    const wrapper = mountView()
    await flushPromises()

    const extraBlocks = wrapper.findAll('[data-test="user-sub-extra-usage"]')
    expect(extraBlocks).toHaveLength(1)
    expect(extraBlocks[0]!.get('[data-test="user-sub-extra-usage-toggle"]').attributes('disabled')).toBeDefined()
  })

  it('toggles wallet/card auto-renewal with selected renewal plan and renders last-error alert', async () => {
    const sub = createSubscription({
      auto_renew: false,
      auto_renew_plan_id: 12,
      auto_renew_last_error: 'Insufficient wallet balance'
    })
    getMySubscriptions.mockResolvedValue([sub])
    getPlans.mockResolvedValue({
      data: [
        { id: 11, group_id: 5, name: 'Monthly', price: 19.9, currency: 'USD', for_sale: true },
        { id: 12, group_id: 5, name: 'Quarterly', price: 54.9, currency: 'USD', for_sale: true }
      ]
    })
    updateSubscriptionAutoRenew.mockResolvedValue({
      ...sub,
      auto_renew: true,
      auto_renew_plan_id: 12,
      auto_renew_provider: 'wallet',
      auto_renew_last_error: ''
    })

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.get('[data-test="user-sub-auto-renew-error"]').text()).toContain(
      'Insufficient wallet balance'
    )
    const select = wrapper.get('[data-test="user-sub-auto-renew-plan"]')
    expect((select.element as HTMLSelectElement).value).toBe('12')

    await wrapper.get('[data-test="user-sub-auto-renew-toggle"]').trigger('click')
    await flushPromises()

    expect(updateSubscriptionAutoRenew).toHaveBeenCalledWith(101, {
      auto_renew: true,
      plan_id: 12
    })
    expect(showSuccess).toHaveBeenCalledWith('userSubscriptions.autoRenewEnabled')
    expect(wrapper.get('[data-test="user-sub-auto-renew-toggle"]').text()).toBe('ON')
    expect(wrapper.find('[data-test="user-sub-auto-renew-error"]').exists()).toBe(false)
  })

  it('shows Waffo recurring status and opens Waffo Customer Portal for Waffo-managed subscriptions', async () => {
    const sub = createSubscription({
      auto_renew: true,
      auto_renew_provider: 'waffo',
      auto_renew_external_status: 'past_due',
      auto_renew_last_error: 'Payment past due'
    })
    getMySubscriptions.mockResolvedValue([sub])
    createWaffoPortalSession.mockResolvedValue({ portal_url: 'https://portal.waffo.ai/s#token=tok1' })
    const openSpy = vi.spyOn(window, 'open').mockReturnValue({} as Window)

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('[data-test="user-sub-auto-renew-toggle"]').exists()).toBe(false)
    expect(wrapper.get('[data-test="user-sub-auto-renew-waffo-status"]').text()).toContain(
      'userSubscriptions.autoRenewWaffoPastDue'
    )

    await wrapper.get('[data-test="user-sub-waffo-portal-btn"]').trigger('click')
    await flushPromises()

    expect(createWaffoPortalSession).toHaveBeenCalledWith(101)
    expect(openSpy).toHaveBeenCalledWith('https://portal.waffo.ai/s#token=tok1', '_blank', 'noopener,noreferrer')
    openSpy.mockRestore()
  })
})

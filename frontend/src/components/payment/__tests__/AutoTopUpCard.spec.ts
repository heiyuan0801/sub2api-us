import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import AutoTopUpCard from '../AutoTopUpCard.vue'
import type { AutoTopUpConfig } from '@/api/autoTopUp'
import { GROWTH_LOCALES } from '@/features/overseas/growthCopy'
import { getAutoTopUpCopy } from '@/features/overseas/autoTopUpCopy'

const {
  getConfigMock,
  createSetupIntentMock,
  updateConfigMock,
  removePaymentMethodMock,
  showSuccessMock,
  loadStripeMock,
} = vi.hoisted(() => ({
  getConfigMock: vi.fn(),
  createSetupIntentMock: vi.fn(),
  updateConfigMock: vi.fn(),
  removePaymentMethodMock: vi.fn(),
  showSuccessMock: vi.fn(),
  loadStripeMock: vi.fn(),
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => key,
    locale: { value: 'en' },
  }),
}))

vi.mock('@/api/autoTopUp', () => ({
  autoTopUpAPI: {
    getConfig: getConfigMock,
    createSetupIntent: createSetupIntentMock,
    updateConfig: updateConfigMock,
    removePaymentMethod: removePaymentMethodMock,
  },
}))

vi.mock('@/stores', () => ({
  useAppStore: () => ({
    showSuccess: showSuccessMock,
  }),
}))

vi.mock('@stripe/stripe-js/pure', () => ({
  loadStripe: loadStripeMock,
}))

function baseConfig(overrides: Partial<AutoTopUpConfig> = {}): AutoTopUpConfig {
  return {
    enabled: true,
    paused: false,
    stripe_available: true,
    publishable_key: 'pk_test_123',
    has_payment_method: true,
    card_brand: 'visa',
    card_last4: '4242',
    card_exp_month: 12,
    card_exp_year: 2028,
    threshold_amount: 10,
    topup_amount: 50,
    monthly_cap: 250,
    monthly_spent: 100,
    consecutive_failures: 0,
    last_error: '',
    last_triggered_at: '2026-12-01T10:00:00Z',
    ...overrides,
  }
}

describe('AutoTopUpCard', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    getConfigMock.mockResolvedValue(baseConfig())
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('hides cleanly when stripe_available is false by default', async () => {
    getConfigMock.mockResolvedValue(baseConfig({ stripe_available: false }))
    const wrapper = mount(AutoTopUpCard)
    await flushPromises()

    expect(wrapper.find('[data-testid="auto-topup-card"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('renders saved card summary, monthly cap progress, quick-pick controls, validates cap >= topup, and saves', async () => {
    const updated = baseConfig({ threshold_amount: 25, topup_amount: 100, monthly_cap: 500 })
    updateConfigMock.mockResolvedValue(updated)

    const wrapper = mount(AutoTopUpCard)
    await flushPromises()

    expect(wrapper.get('[data-testid="auto-topup-card-summary"]').text()).toBe('Visa •••• 4242 · Exp 12/28')
    expect(wrapper.get('[data-testid="auto-topup-monthly-progress"]').text()).toBe('$100.00 / $250.00')
    expect(wrapper.get('[data-testid="auto-topup-status-badge"]').text()).toBe('Active')

    // Quick picks
    await wrapper.get('[data-testid="auto-topup-threshold-25"]').trigger('click')
    await wrapper.get('[data-testid="auto-topup-amount-100"]').trigger('click')
    await wrapper.get('[data-testid="auto-topup-cap-500"]').trigger('click')

    // Validation blocks monthly_cap < topup_amount
    await wrapper.get('[data-testid="auto-topup-cap-input"]').setValue('50')
    expect(wrapper.get('[data-testid="auto-topup-error"]').text()).toContain('Monthly safety cap')
    expect((wrapper.get('[data-testid="auto-topup-save-btn"]').element as HTMLButtonElement).disabled).toBe(true)

    // Fix cap and save
    await wrapper.get('[data-testid="auto-topup-cap-500"]').trigger('click')
    await wrapper.get('[data-testid="auto-topup-save-btn"]').trigger('click')
    await flushPromises()

    expect(updateConfigMock).toHaveBeenCalledWith({
      enabled: true,
      threshold_amount: 25,
      topup_amount: 100,
      monthly_cap: 500,
    })
    expect(showSuccessMock).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('shows paused failure banner with last_error and allows 1-click re-enable', async () => {
    getConfigMock.mockResolvedValue(baseConfig({
      enabled: false,
      paused: true,
      consecutive_failures: 3,
      last_error: 'Your card has insufficient funds.',
    }))
    updateConfigMock.mockResolvedValue(baseConfig({ enabled: true, paused: false, consecutive_failures: 0, last_error: '' }))

    const wrapper = mount(AutoTopUpCard)
    await flushPromises()

    expect(wrapper.get('[data-testid="auto-topup-status-badge"]').text()).toBe('Paused')
    expect(wrapper.get('[data-testid="auto-topup-paused-banner"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="auto-topup-sca-hint"]').text()).toContain('3D Secure')
    expect(wrapper.get('[data-testid="auto-topup-last-error"]').text()).toContain('Your card has insufficient funds.')

    await wrapper.get('[data-testid="auto-topup-reenable-btn"]').trigger('click')
    await flushPromises()

    expect(updateConfigMock).toHaveBeenCalledWith(expect.objectContaining({ enabled: true }))
    expect(wrapper.find('[data-testid="auto-topup-paused-banner"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('highlights 3DS2 recovery guidance when last_error contains authentication_required (before pause and when paused)', async () => {
    const authError = 'authentication_required: Bank requires 3D Secure verification to authorize this charge'
    getConfigMock.mockResolvedValueOnce(baseConfig({
      enabled: true,
      paused: false,
      consecutive_failures: 1,
      last_error: authError,
    }))

    const wrapper = mount(AutoTopUpCard)
    await flushPromises()

    expect(wrapper.find('[data-testid="auto-topup-paused-banner"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="auto-topup-3ds-banner"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="auto-topup-sca-hint"]').attributes('data-highlighted')).toBe('true')
    expect(wrapper.get('[data-testid="auto-topup-last-error"]').text()).toContain('authentication_required')
    expect(wrapper.get('[data-testid="auto-topup-3ds-update-card-btn"]').exists()).toBe(true)
    wrapper.unmount()

    getConfigMock.mockResolvedValueOnce(baseConfig({
      enabled: false,
      paused: true,
      consecutive_failures: 3,
      last_error: authError,
    }))
    const pausedWrapper = mount(AutoTopUpCard)
    await flushPromises()

    expect(pausedWrapper.get('[data-testid="auto-topup-paused-banner"]').exists()).toBe(true)
    expect(pausedWrapper.get('[data-testid="auto-topup-sca-hint"]').attributes('data-highlighted')).toBe('true')
    pausedWrapper.unmount()
  })

  it('binds a new card via Stripe SetupIntent lazy loader and attaches payment_method_id', async () => {
    getConfigMock.mockResolvedValue(baseConfig({
      enabled: false,
      has_payment_method: false,
      card_brand: '',
      card_last4: '',
    }))
    createSetupIntentMock.mockResolvedValue({
      client_secret: 'seti_secret_abc',
      publishable_key: 'pk_test_123',
      customer_id: 'cus_123',
    })
    updateConfigMock.mockResolvedValue(baseConfig({
      enabled: true,
      has_payment_method: true,
      card_brand: 'mastercard',
      card_last4: '5555',
      card_exp_month: 8,
      card_exp_year: 2029,
    }))

    let onReadyCallback: (() => void) | undefined
    const unmountMock = vi.fn()
    const mountMock = vi.fn()
    const paymentElementMock = {
      mount: mountMock,
      unmount: unmountMock,
      on: vi.fn((event: string, cb: () => void) => {
        if (event === 'ready') onReadyCallback = cb
      }),
    }
    const elementsMock = {
      create: vi.fn(() => paymentElementMock),
    }
    const confirmSetupMock = vi.fn().mockResolvedValue({
      setupIntent: { payment_method: 'pm_card_5555' },
    })
    loadStripeMock.mockResolvedValue({
      elements: vi.fn(() => elementsMock),
      confirmSetup: confirmSetupMock,
    })

    const wrapper = mount(AutoTopUpCard)
    await flushPromises()

    expect(wrapper.get('[data-testid="auto-topup-no-card"]').exists()).toBe(true)
    await wrapper.get('[data-testid="auto-topup-bind-card-btn"]').trigger('click')
    await flushPromises()

    expect(createSetupIntentMock).toHaveBeenCalledTimes(1)
    expect(loadStripeMock).toHaveBeenCalledWith('pk_test_123')
    expect(mountMock).toHaveBeenCalledTimes(1)

    onReadyCallback?.()
    await flushPromises()

    await wrapper.get('[data-testid="auto-topup-save-card-btn"]').trigger('click')
    await flushPromises()

    expect(confirmSetupMock).toHaveBeenCalledTimes(1)
    expect(updateConfigMock).toHaveBeenCalledWith(expect.objectContaining({
      enabled: true,
      payment_method_id: 'pm_card_5555',
    }))
    expect(wrapper.get('[data-testid="auto-topup-card-summary"]').text()).toBe('Mastercard •••• 5555 · Exp 08/29')
    expect(unmountMock).toHaveBeenCalled()
    wrapper.unmount()
  })

  it('removes saved card via two-step confirm and disables auto top-up', async () => {
    removePaymentMethodMock.mockResolvedValue(baseConfig({
      enabled: false,
      has_payment_method: false,
      card_brand: '',
      card_last4: '',
    }))

    const wrapper = mount(AutoTopUpCard)
    await flushPromises()

    await wrapper.get('[data-testid="auto-topup-remove-card-btn"]').trigger('click')
    await wrapper.get('[data-testid="auto-topup-confirm-remove-btn"]').trigger('click')
    await flushPromises()

    expect(removePaymentMethodMock).toHaveBeenCalledTimes(1)
    expect(wrapper.get('[data-testid="auto-topup-no-card"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="auto-topup-status-badge"]').text()).toBe('Off')
    wrapper.unmount()
  })

  it('provides auto top-up copy across all 9 locales', () => {
    for (const locale of GROWTH_LOCALES) {
      const copy = getAutoTopUpCopy(locale)
      expect(copy.title.length).toBeGreaterThan(5)
      expect(copy.saveSettingsButton.length).toBeGreaterThan(2)
    }
  })
})

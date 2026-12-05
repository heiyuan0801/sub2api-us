import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import GatewaySavingsCalculator from '../GatewaySavingsCalculator.vue'
import type { ModelPlazaGroup } from '@/api/modelPlaza'
import { GROWTH_LOCALES } from '@/features/overseas/growthCopy'
import { getWave2Copy } from '@/features/overseas/playgroundCopy'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => key,
    locale: { value: 'en' },
  }),
}))

const RouterLinkStub = {
  props: ['to'],
  template: '<a :href="typeof to === \'string\' ? to : to.path"><slot /></a>',
}

function makeGroup(id: number, platform: string, modelName: string, rate: number): ModelPlazaGroup {
  return {
    id,
    name: `Group ${id}`,
    description: '',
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
    models: [
      {
        name: modelName,
        platform,
        pricing: {
          billing_mode: 'token',
          input_price: 3e-6,
          output_price: 15e-6,
          cache_read_price: 0.3e-6,
          cache_write_price: null,
          image_input_price: null,
          image_output_price: null,
          per_request_price: null,
          intervals: [],
        },
        official_pricing: null,
      },
    ],
  }
}

describe('GatewaySavingsCalculator', () => {
  it('renders fallback flagship presets when catalog is empty and calculates savings accurately', async () => {
    const wrapper = mount(GatewaySavingsCalculator, {
      props: {
        groups: [],
        startPath: '/register',
        isAuthenticated: false,
      },
      global: {
        stubs: { RouterLink: RouterLinkStub },
      },
    })

    // Default fallback option is Claude Sonnet 4.6 at 0.65x, default spend $200/mo
    expect(wrapper.get('[data-testid="calculator-official-cost"]').text()).toContain('$200')
    expect(wrapper.get('[data-testid="calculator-your-cost"]').text()).toContain('$130')
    expect(wrapper.get('[data-testid="calculator-monthly-savings"]').text()).toContain('$70')
    expect(wrapper.get('[data-testid="calculator-annual-savings"]').text()).toContain('$840')
    expect(wrapper.get('[data-testid="calculator-save-badge"]').text()).toBe('Save 35%')
    expect(wrapper.get('[data-testid="calculator-cta-primary"]').attributes('href')).toBe('/register')
    expect(wrapper.get('[data-testid="calculator-cta-playground"]').attributes('href')).toBe('/playground')

    // Change monthly spend to $1,000
    await wrapper.get('[data-testid="calculator-spend-number"]').setValue('1000')
    expect(wrapper.get('[data-testid="calculator-your-cost"]').text()).toContain('$650')
    expect(wrapper.get('[data-testid="calculator-monthly-savings"]').text()).toContain('$350')
    expect(wrapper.get('[data-testid="calculator-annual-savings"]').text()).toContain('$4,200')
  })

  it('uses live catalog groups preserving the lowest discounted group multiplier per model', async () => {
    const groups = [
      makeGroup(1, 'anthropic', 'claude-sonnet-4-6', 0.8),
      makeGroup(2, 'anthropic', 'claude-sonnet-4-6', 0.5),
      makeGroup(3, 'openai', 'gpt-5', 1.0),
    ]

    const wrapper = mount(GatewaySavingsCalculator, {
      props: {
        groups,
        startPath: '/dashboard',
        isAuthenticated: true,
      },
      global: {
        stubs: { RouterLink: RouterLinkStub },
      },
    })

    // Lowest rate (0.5x) should be selected first
    expect(wrapper.get('[data-testid="calculator-rate-pill"]').text()).toContain('0.5x')
    expect(wrapper.get('[data-testid="calculator-save-badge"]').text()).toBe('Save 50%')
    expect(wrapper.get('[data-testid="calculator-monthly-savings"]').text()).toContain('$100')
    expect(wrapper.get('[data-testid="calculator-annual-savings"]').text()).toContain('$1,200')
    expect(wrapper.get('[data-testid="calculator-price-summary"]').text()).toContain('$3.00 / $15.00 → $1.50 / $7.50')
    expect(wrapper.get('[data-testid="calculator-cta-primary"]').attributes('href')).toBe('/dashboard')

    // Switching to 1.0x model hides Save badge and reports $0 savings
    await wrapper.get('[data-testid="calculator-model-select"]').setValue('openai:gpt-5')
    expect(wrapper.find('[data-testid="calculator-save-badge"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="calculator-monthly-savings"]').text()).toContain('$0')
  })

  it('provides wave 2 copy for all 9 supported locales', () => {
    for (const locale of GROWTH_LOCALES) {
      const copy = getWave2Copy(locale)
      expect(copy.calculator.title.length).toBeGreaterThan(5)
      expect(copy.playground.sendButton.length).toBeGreaterThan(1)
      expect(copy.usageSavings.title.length).toBeGreaterThan(2)
    }
  })
})

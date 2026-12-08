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

interface MakeGroupOptions {
  id: number
  name?: string
  description?: string
  platform: string
  rate: number
  userRate?: number
  models?: Array<{
    name: string
    platform?: string
    inputPrice?: number
    outputPrice?: number
  }>
}

function makeGroup(opts: MakeGroupOptions): ModelPlazaGroup {
  return {
    id: opts.id,
    name: opts.name ?? `Group ${opts.id}`,
    description: opts.description ?? '',
    platform: opts.platform,
    subscription_type: 'standard',
    rate_multiplier: opts.rate,
    ...(opts.userRate !== undefined ? { user_rate_multiplier: opts.userRate } : {}),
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
    models: (opts.models ?? []).map((m) => ({
      name: m.name,
      platform: m.platform ?? opts.platform,
      pricing: {
        billing_mode: 'token',
        input_price: m.inputPrice ?? 3e-6,
        output_price: m.outputPrice ?? 15e-6,
        cache_read_price: 0.3e-6,
        cache_write_price: null,
        image_input_price: null,
        image_output_price: null,
        per_request_price: null,
        intervals: [],
      },
      official_pricing: null,
    })),
  }
}

describe('GatewaySavingsCalculator', () => {
  it('renders fallback flagship presets ONLY when server has 0 active groups and calculates savings accurately', async () => {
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

    // No group selector in fallback mode
    expect(wrapper.find('[data-testid="calculator-group-select"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="calculator-model-select"]').exists()).toBe(true)

    // Default fallback option is Claude Sonnet 4.6 at 0.65x, default spend $200/mo
    expect(wrapper.get('[data-testid="calculator-official-cost"]').text()).toContain('$200')
    expect(wrapper.get('[data-testid="calculator-your-cost"]').text()).toContain('$130')
    expect(wrapper.get('[data-testid="calculator-monthly-savings"]').text()).toContain('$70')
    expect(wrapper.get('[data-testid="calculator-annual-savings"]').text()).toContain('$840')
    expect(wrapper.get('[data-testid="calculator-save-badge"]').text()).toBe('Save 35%')
    expect(wrapper.get('[data-testid="calculator-source-note"]').text()).toContain('no active public groups')
    expect(wrapper.get('[data-testid="calculator-cta-primary"]').attributes('href')).toBe('/register')
    expect(wrapper.get('[data-testid="calculator-cta-playground"]').attributes('href')).toBe('/playground')

    // Change monthly spend to $1,000
    await wrapper.get('[data-testid="calculator-spend-number"]').setValue('1000')
    expect(wrapper.get('[data-testid="calculator-your-cost"]').text()).toContain('$650')
    expect(wrapper.get('[data-testid="calculator-monthly-savings"]').text()).toContain('$350')
    expect(wrapper.get('[data-testid="calculator-annual-savings"]').text()).toContain('$4,200')
  })

  it('is Group-First with real server groups, auto-selects lowest <1x group, and scopes model pricing to selected group', async () => {
    const groups = [
      makeGroup({
        id: 1,
        name: 'OpenAI',
        platform: 'openai',
        rate: 0.8,
        models: [{ name: 'gpt-5', inputPrice: 1.25e-6, outputPrice: 10e-6 }],
      }),
      makeGroup({
        id: 2,
        name: 'Claude Direct',
        platform: 'anthropic',
        rate: 0.5,
        models: [
          { name: 'claude-sonnet-4-6', inputPrice: 3e-6, outputPrice: 15e-6 },
          { name: 'claude-opus-4-6', inputPrice: 15e-6, outputPrice: 75e-6 },
        ],
      }),
      makeGroup({
        id: 3,
        name: 'Standard Route',
        platform: 'gemini',
        rate: 1.0,
        models: [{ name: 'gemini-2.5-pro', inputPrice: 1.25e-6, outputPrice: 10e-6 }],
      }),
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

    // Group selector lists every active real group with clean platform + effective rate labels
    const groupSelect = wrapper.get('[data-testid="calculator-group-select"]')
    const groupOptionTexts = groupSelect.findAll('option').map((o) => o.text())
    expect(groupOptionTexts).toEqual([
      'Claude Direct (Anthropic · 0.5x)',
      'OpenAI (0.8x)',
      'Standard Route (Gemini · 1x)',
    ])

    // Lowest discounted group (Claude Direct, 0.5x) auto-selected by default
    expect((groupSelect.element as HTMLSelectElement).value).toBe('2')
    expect(wrapper.get('[data-testid="calculator-rate-pill"]').text()).toContain('0.5x')
    expect(wrapper.get('[data-testid="calculator-save-badge"]').text()).toBe('Save 50%')
    expect(wrapper.get('[data-testid="calculator-monthly-savings"]').text()).toContain('$100')
    expect(wrapper.get('[data-testid="calculator-annual-savings"]').text()).toContain('$1,200')
    expect(wrapper.get('[data-testid="calculator-source-note"]').text()).toBe(
      'Synced with live server group multipliers.'
    )

    // Model selector is scoped to Claude Direct's models only
    const modelSelect = wrapper.get('[data-testid="calculator-model-select"]')
    const modelOptionTexts = modelSelect.findAll('option').map((o) => o.text())
    expect(modelOptionTexts).toEqual(['claude-opus-4-6', 'claude-sonnet-4-6'])

    // Switching model within selected group updates per-1M-token summary
    await modelSelect.setValue('anthropic:claude-sonnet-4-6')
    expect(wrapper.get('[data-testid="calculator-price-summary"]').text()).toContain(
      'Official $3.00 / $15.00 → $1.50 / $7.50 per 1M tokens'
    )
    expect(wrapper.get('[data-testid="calculator-cta-primary"]').attributes('href')).toBe('/dashboard')

    // Switching to OpenAI (0.8x) re-scopes models & recalculates
    await groupSelect.setValue('1')
    expect(wrapper.get('[data-testid="calculator-rate-pill"]').text()).toContain('0.8x')
    expect(wrapper.get('[data-testid="calculator-save-badge"]').text()).toBe('Save 20%')
    expect(wrapper.get('[data-testid="calculator-your-cost"]').text()).toContain('$160')
    expect(wrapper.get('[data-testid="calculator-price-summary"]').text()).toContain(
      'Official $1.25 / $10.00 → $1.00 / $8.00 per 1M tokens'
    )
  })

  it('calculates directly from real group rate_multiplier when group has NO priced models yet and hides model dropdown', async () => {
    const groups = [
      makeGroup({
        id: 11,
        name: 'Claude Direct',
        description: 'Direct Anthropic routing pool',
        platform: 'anthropic',
        rate: 0.6,
        models: [],
      }),
      makeGroup({
        id: 12,
        name: 'OpenAI',
        platform: 'openai',
        rate: 0.75,
        models: [],
      }),
    ]

    const wrapper = mount(GatewaySavingsCalculator, {
      props: {
        groups,
        startPath: '/register',
        isAuthenticated: false,
      },
      global: {
        stubs: { RouterLink: RouterLinkStub },
      },
    })

    // Uses real groups (NOT fallback 0.65x / 0.7x presets), hides model dropdown cleanly
    expect(wrapper.find('[data-testid="calculator-group-select"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="calculator-model-select"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="calculator-price-summary"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="calculator-group-description"]').text()).toBe('Direct Anthropic routing pool')
    expect(wrapper.get('[data-testid="calculator-rate-pill"]').text()).toContain('0.6x')
    expect(wrapper.get('[data-testid="calculator-save-badge"]').text()).toBe('Save 40%')
    expect(wrapper.get('[data-testid="calculator-your-cost"]').text()).toContain('$120')
    expect(wrapper.get('[data-testid="calculator-monthly-savings"]').text()).toContain('$80')
    expect(wrapper.get('[data-testid="calculator-source-note"]').text()).toBe(
      'Synced with live server group multipliers.'
    )
  })

  it('prefers user_rate_multiplier over base rate_multiplier when signed in', () => {
    const groups = [
      makeGroup({
        id: 21,
        name: 'VIP Claude',
        platform: 'anthropic',
        rate: 0.9,
        userRate: 0.4,
        models: [{ name: 'claude-sonnet-4-6', inputPrice: 3e-6, outputPrice: 15e-6 }],
      }),
    ]

    const wrapper = mount(GatewaySavingsCalculator, {
      props: {
        groups,
        isAuthenticated: true,
      },
      global: {
        stubs: { RouterLink: RouterLinkStub },
      },
    })

    expect(wrapper.get('[data-testid="calculator-group-select"] option').text()).toBe(
      'VIP Claude (Anthropic · 0.4x)'
    )
    expect(wrapper.get('[data-testid="calculator-rate-pill"]').text()).toContain('0.4x')
    expect(wrapper.get('[data-testid="calculator-save-badge"]').text()).toBe('Save 60%')
    expect(wrapper.get('[data-testid="calculator-your-cost"]').text()).toContain('$80')
    expect(wrapper.get('[data-testid="calculator-price-summary"]').text()).toContain(
      'Official $3.00 / $15.00 → $1.20 / $6.00 per 1M tokens'
    )
  })

  it('handles 1x and >1x multipliers honestly without fake savings', async () => {
    const groups = [
      makeGroup({
        id: 31,
        name: 'Standard Pool',
        platform: 'openai',
        rate: 1.0,
        models: [],
      }),
      makeGroup({
        id: 32,
        name: 'Dedicated Enterprise',
        platform: 'anthropic',
        rate: 1.5,
        models: [],
      }),
    ]

    const wrapper = mount(GatewaySavingsCalculator, {
      props: {
        groups,
      },
      global: {
        stubs: { RouterLink: RouterLinkStub },
      },
    })

    // First available group (1x) selected when no <1x group exists
    expect(wrapper.get('[data-testid="calculator-rate-pill"]').text()).toContain('1x')
    expect(wrapper.find('[data-testid="calculator-save-badge"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="calculator-monthly-savings"]').text()).toContain('$0')
    expect(wrapper.get('[data-testid="calculator-official-cost"]').text()).toContain('$200')
    expect(wrapper.get('[data-testid="calculator-your-cost"]').text()).toContain('$200')
    expect(wrapper.find('[data-testid="calculator-standard-note"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="calculator-premium-note"]').exists()).toBe(false)

    // Switch to 1.5x group -> exact real cost $300/mo, $0 savings, no Save badge, honest premium note
    await wrapper.get('[data-testid="calculator-group-select"]').setValue('32')
    expect(wrapper.get('[data-testid="calculator-rate-pill"]').text()).toContain('1.5x')
    expect(wrapper.find('[data-testid="calculator-save-badge"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="calculator-monthly-savings"]').text()).toContain('$0')
    expect(wrapper.get('[data-testid="calculator-annual-savings"]').text()).toContain('$0')
    expect(wrapper.get('[data-testid="calculator-official-cost"]').text()).toContain('$200')
    expect(wrapper.get('[data-testid="calculator-your-cost"]').text()).toContain('$300')
    expect(wrapper.find('[data-testid="calculator-standard-note"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="calculator-premium-note"]').text()).toContain('1.5x')
  })

  it('provides complete calculator & wave 2 copy for all 9 supported locales', () => {
    for (const locale of GROWTH_LOCALES) {
      const copy = getWave2Copy(locale)
      expect(copy.calculator.title.length).toBeGreaterThan(5)
      expect(copy.calculator.groupLabel.length).toBeGreaterThan(2)
      expect(copy.calculator.spendPresetsLabel.length).toBeGreaterThan(2)
      expect(copy.calculator.priceSummaryTemplate).toContain('{baseIn}')
      expect(copy.calculator.priceSummaryTemplate).toContain('{effOut}')
      if (locale !== 'en') {
        expect(copy.calculator.priceSummaryTemplate).not.toContain('Official ')
        expect(copy.calculator.priceSummaryTemplate).not.toContain('per 1M tokens')
      }
      expect(copy.calculator.liveRatesNote.length).toBeGreaterThan(5)
      expect(copy.calculator.premiumRateNoteTemplate).toContain('{rate}')
      expect(copy.playground.sendButton.length).toBeGreaterThan(1)
      expect(copy.usageSavings.title.length).toBeGreaterThan(2)
    }
  })

  it('exposes keyboard-accessible spend preset buttons without aria-hidden-focus violation', async () => {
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

    const ticks = wrapper.get('.savings-ticks')
    expect(ticks.attributes('aria-hidden')).toBeUndefined()
    expect(ticks.attributes('role')).toBe('group')
    expect(ticks.attributes('aria-label')).toBe('Monthly spend presets')

    const buttons = ticks.findAll('button.savings-tick-btn')
    expect(buttons).toHaveLength(5)

    // Default spend is $200 (second preset)
    expect(buttons[0].attributes('aria-pressed')).toBe('false')
    expect(buttons[1].attributes('aria-pressed')).toBe('true')

    // Activating $1,000 updates aria-pressed and recalculated costs
    await buttons[3].trigger('click')
    expect(buttons[1].attributes('aria-pressed')).toBe('false')
    expect(buttons[3].attributes('aria-pressed')).toBe('true')
    expect(wrapper.get('[data-testid="calculator-official-cost"]').text()).toContain('$1,000')
    expect(wrapper.get('[data-testid="calculator-your-cost"]').text()).toContain('$650')
  })
})

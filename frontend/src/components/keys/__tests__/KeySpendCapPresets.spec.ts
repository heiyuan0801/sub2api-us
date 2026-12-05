import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import KeySpendCapPresets from '../KeySpendCapPresets.vue'
import { GROWTH_LOCALES, formatSavePercent, getGrowthCopy, resolveGrowthLocale } from '@/features/overseas/growthCopy'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string) => key,
    locale: { value: 'en' },
  }),
}))

describe('KeySpendCapPresets', () => {
  it('renders $5, $20, $50, $100, Unlimited buttons and protective helper copy', async () => {
    const wrapper = mount(KeySpendCapPresets, {
      props: {
        modelValue: null,
      },
    })

    for (const amount of [5, 20, 50, 100]) {
      const btn = wrapper.get(`[data-testid="spend-cap-preset-${amount}"]`)
      expect(btn.text()).toBe(`$${amount}`)
      expect(btn.attributes('aria-pressed')).toBe('false')
    }

    const unlimitedBtn = wrapper.get('[data-testid="spend-cap-preset-unlimited"]')
    expect(unlimitedBtn.text()).toBe('Unlimited')
    expect(unlimitedBtn.attributes('aria-pressed')).toBe('true')
    expect(wrapper.get('[data-testid="spend-cap-preset-helper"]').text()).toContain(
      'Protect your balance from runaway agent loops'
    )

    await wrapper.get('[data-testid="spend-cap-preset-20"]').trigger('click')
    expect(wrapper.emitted('update:modelValue')?.[0]).toEqual([20])

    await wrapper.setProps({ modelValue: 20 })
    expect(wrapper.get('[data-testid="spend-cap-preset-20"]').attributes('aria-pressed')).toBe('true')
    expect(unlimitedBtn.attributes('aria-pressed')).toBe('false')

    await unlimitedBtn.trigger('click')
    expect(wrapper.emitted('update:modelValue')?.[1]).toEqual([null])
  })

  it('supports custom unlimitedValue=0 for bulk edit forms and optional hidden helper', async () => {
    const wrapper = mount(KeySpendCapPresets, {
      props: {
        modelValue: 50,
        unlimitedValue: 0,
        showHelper: false,
      },
    })

    expect(wrapper.find('[data-testid="spend-cap-preset-helper"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="spend-cap-preset-50"]').attributes('aria-pressed')).toBe('true')

    await wrapper.get('[data-testid="spend-cap-preset-unlimited"]').trigger('click')
    expect(wrapper.emitted('update:modelValue')?.[0]).toEqual([0])
  })
})

describe('overseas growthCopy multi-locale helper', () => {
  it('supports all 9 locales and defaults unknown locales to en', () => {
    for (const code of GROWTH_LOCALES) {
      expect(resolveGrowthLocale(code)).toBe(code)
      const copy = getGrowthCopy(code)
      expect(copy.payment.parityNote.length).toBeGreaterThan(10)
      expect(copy.spendCap.helperText.length).toBeGreaterThan(10)
      expect(formatSavePercent(code, 30)).toContain('30')
    }
    expect(resolveGrowthLocale('zh-HK')).toBe('zh-TW')
    expect(resolveGrowthLocale('pt-PT')).toBe('pt-BR')
    expect(resolveGrowthLocale('xx-YY')).toBe('en')
    expect(resolveGrowthLocale(undefined)).toBe('en')
    expect(resolveGrowthLocale({ value: 'ja' })).toBe('ja')
  })
})

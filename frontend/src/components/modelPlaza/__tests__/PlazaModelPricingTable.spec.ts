import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { ref } from 'vue'
import PlazaModelPricingTable from '../PlazaModelPricingTable.vue'
import type { PlazaModel } from '@/api/modelPlaza'

const { copyToClipboard } = vi.hoisted(() => ({
  copyToClipboard: vi.fn().mockResolvedValue(true)
}))

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({ copyToClipboard })
}))

vi.mock('vue-router', () => ({
  RouterLink: {
    props: ['to'],
    template: '<a :href="typeof to === \'string\' ? to : to.path"><slot /></a>'
  }
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key,
      locale: ref('en')
    })
  }
})

function tokenModel(overrides: Partial<PlazaModel> = {}): PlazaModel {
  return {
    name: 'claude-sonnet',
    platform: 'anthropic',
    pricing: {
      billing_mode: 'token',
      input_price: 3e-6,
      output_price: 1.5e-5,
      cache_write_price: 3.75e-6,
      cache_read_price: 3e-7,
      image_input_price: null,
      image_output_price: null,
      per_request_price: null,
      intervals: []
    },
    official_pricing: {
      input_price: 3e-6,
      output_price: 1.5e-5,
      cache_write_price: 3.75e-6,
      cache_write_1h_price: 6e-6,
      cache_read_price: 3e-7
    },
    ...overrides
  }
}

function mountTable(
  models: PlazaModel[],
  rateMultiplier: number,
  userRateMultiplier?: number | null,
  extraProps?: {
    platform?: string
    pricesOnly?: boolean
    modelDetails?: boolean
    imageRateIndependent?: boolean
    imageRateMultiplier?: number | null
    videoRateIndependent?: boolean
    videoRateMultiplier?: number | null
    toolRateIndependent?: boolean
    toolRateMultiplier?: number | null
    peakWindow?: string
    peakRateMultiplier?: number | null
  }
) {
  return mount(PlazaModelPricingTable, {
    props: { models, rateMultiplier, userRateMultiplier: userRateMultiplier ?? null, ...extraProps }
  })
}

describe('PlazaModelPricingTable', () => {
  it('copies the exact model ID, keeps pricing details separate, and renders crawlable /models/:modelId link', async () => {
    copyToClipboard.mockClear()
    const model = tokenModel({
      name: 'provider/Model-v2',
      time_pricing: {
        timezone: 'Asia/Shanghai',
        periods: [{ start_time: '09:00', end_time: '12:00', multiplier: 0.5 }]
      }
    })
    const wrapper = mountTable([tokenModel(), model], 1, null, { modelDetails: true })
    const rows = wrapper.findAll('tbody tr').filter((row) => row.text().includes(model.name))
    expect(rows).toHaveLength(1)

    await rows[0].get('button[aria-label="modelPlaza.table.copyModelId"]').trigger('click')
    expect(wrapper.emitted('selectModel')).toBeUndefined()
    expect(copyToClipboard.mock.calls).toEqual([[model.name]])

    const link = rows[0].get('[data-testid="offer-model-link"]')
    expect(link.attributes('href')).toBe('/models/provider%2FModel-v2')

    await rows[0].get('button[aria-label="publicSite.models.priceDetailsLabel"]').trigger('click')
    expect(wrapper.emitted('selectModel')).toEqual([[model]])
    wrapper.unmount()
  })

  it.each([false, true])('shows independent 12h prices without a 1h label (intervals=%s)', (intervals) => {
    const model = tokenModel({ name: 'gpt-6-luna', platform: 'openai' })
    model.pricing!.cache_write_price = null
    model.pricing!.cache_write_12h_price = 2e-6
    model.pricing!.cache_read_price = null
    model.official_pricing = { input_price: 1e-6, output_price: 5e-6, cache_write_price: null, cache_write_12h_price: 4e-6, cache_read_price: null }
    if (intervals) {
      model.pricing!.intervals = [{ min_tokens: 0, max_tokens: null, input_price: null, output_price: null, cache_write_price: null, cache_write_12h_price: 2e-6, cache_read_price: null, per_request_price: null }]
      model.official_pricing.intervals = [{ min_tokens: 0, max_tokens: null, input_price: 1e-6, output_price: 5e-6, cache_write_price: null, cache_write_12h_price: 4e-6, cache_read_price: null, per_request_price: null }]
    }
    const wrapper = mountTable([model], 0.5)
    try {
      expect(wrapper.text()).toContain('(12h $1.00)')
      expect(wrapper.text()).toContain('(12h $4.00)')
      expect(wrapper.text()).not.toContain('(1h')
    } finally {
      wrapper.unmount()
    }
  })

  it.each([
    { enabled: true, multiplier: 1, userRate: 0.05, expected: 1 },
    { enabled: true, multiplier: 0.5, userRate: null, expected: 0.5 },
    { enabled: true, multiplier: 0, userRate: 0.05, expected: 0 },
    { enabled: true, multiplier: -1, userRate: null, expected: 0 },
    { enabled: false, multiplier: 1, userRate: 0.05, expected: 0.05 },
    { enabled: false, multiplier: 1, userRate: null, expected: 0.15 }
  ])('uses the video billing multiplier $expected when independent=$enabled', (tc) => {
    const model = tokenModel({ name: 'video-test', official_pricing: null })
    model.pricing!.billing_mode = 'video'
    model.pricing!.per_request_price = 2
    const wrapper = mountTable([model], 0.15, tc.userRate, {
      imageRateIndependent: true,
      imageRateMultiplier: 9,
      videoRateIndependent: tc.enabled,
      videoRateMultiplier: tc.multiplier
    })
    try {
      expect(wrapper.text()).toContain(`$${(2 * tc.expected).toFixed(2)}`)
      const rateCell = wrapper.findAll('tbody tr td').at(-1)!
      expect(rateCell.text()).toContain(`${tc.expected}x`)
    } finally {
      wrapper.unmount()
    }
  })

  it.each([
    { basePrice: 4, formatted: '$2.00' },
    { basePrice: 0, formatted: '$0.00' },
    { basePrice: null, formatted: null }
  ])('shows video resolution and default prices per second with default $basePrice', ({ basePrice, formatted }) => {
    const model = tokenModel({ name: 'video-tier-test', official_pricing: null })
    model.pricing!.billing_mode = 'video'
    model.pricing!.per_request_price = basePrice
    model.pricing!.intervals = [{
      min_tokens: 0, max_tokens: null, tier_label: '720p',
      input_price: null, output_price: null, cache_write_price: null,
      cache_read_price: null, per_request_price: 2
    }]
    const wrapper = mountTable([model], 0.15, 0.05, {
      videoRateIndependent: true, videoRateMultiplier: 0.5
    })
    const unitCell = wrapper.get('tbody td.pz-cell[colspan="3"]')
    const prices = unitCell.findAll(':scope > div > span')
    expect(prices[0].text()).toContain('720p')
    expect(prices[0].text()).toContain('$1.00')
    expect(prices[0].text()).toContain('availableChannels.pricing.unitPerSecond')
    expect(unitCell.text()).not.toContain('modelPlaza.table.perUnitRequest')
    if (formatted === null) {
      expect(prices).toHaveLength(1)
    } else {
      expect(prices[1].text()).toContain('admin.channels.form.defaultPrices')
      expect(prices[1].text()).toContain(formatted)
      expect(prices[1].text()).toContain('availableChannels.pricing.unitPerSecond')
    }
    wrapper.unmount()
  })

  it('倍率为 1 时展示渠道单价原值($/1M),无折扣时不展示 Save 徽章与官方划线', () => {
    const wrapper = mountTable([tokenModel()], 1)
    const text = wrapper.text()
    expect(text).toContain('$3.00')
    expect(text).toContain('$15.00')
    expect(text).toContain('$3.75')
    expect(text).toContain('$0.30')
    expect(text).toContain('1x')
    expect(wrapper.find('[data-testid="plaza-savings-badge"]').exists()).toBe(false)
    expect(wrapper.find('.plaza-official-struck').exists()).toBe(false)
  })

  it('倍率 < 1 时展示 Save XX% 徽章与官方参考价划线; 加价倍率 (> 1) 不展示', () => {
    const discounted = mountTable([tokenModel()], 0.35)
    expect(discounted.get('[data-testid="plaza-savings-badge"]').text()).toBe('Save 65%')
    expect(discounted.findAll('.plaza-official-struck').map((el) => el.text().trim())).toEqual(['$3.00', '$15.00'])
    expect(discounted.text()).toContain('$1.05')
    expect(discounted.text()).toContain('$5.25')

    const markup = mountTable([tokenModel()], 1.5)
    expect(markup.find('[data-testid="plaza-savings-badge"]').exists()).toBe(false)
    expect(markup.find('.plaza-official-struck').exists()).toBe(false)
  })

  it('shows all configured reasoning multipliers in level order', () => {
    const model = tokenModel()
    model.pricing!.reasoning_effort_multipliers = { max: 3, none: 0.5, high: 1.5 }
    const wrapper = mountTable([model], 1)

    const badges = wrapper.findAll('[data-reasoning-effort]')
    expect(badges.map((badge) => badge.attributes('data-reasoning-effort'))).toEqual(['none', 'high', 'max'])
    expect(badges.every((badge) => badge.attributes('title') === 'modelPlaza.table.reasoningMultiplierHint')).toBe(true)
    expect(wrapper.text()).toContain('modelPlaza.table.reasoningMultiplierBadge')
  })

  it('omits invalid or unsupported multipliers from display', () => {
    const model = tokenModel()
    model.pricing!.reasoning_effort_multipliers = { max: 0, high: Infinity, unknown: 2, low: 1 }
    const wrapper = mountTable([model], 1)
    expect(wrapper.findAll('[data-reasoning-effort]').map((badge) => badge.attributes('data-reasoning-effort'))).toEqual(['low'])
  })

  it('用户专属倍率覆盖分组倍率,并划线展示原倍率', () => {
    const wrapper = mountTable([tokenModel()], 1, 0.8)
    const text = wrapper.text()
    expect(text).toContain('$2.40')
    expect(text).toContain('$12.00')
    const struck = wrapper.find('td .line-through')
    expect(struck.exists()).toBe(true)
    expect(struck.text()).toBe('1x')
    expect(text).toContain('0.8x')
    expect(wrapper.get('[data-testid="plaza-savings-badge"]').text()).toBe('Save 20%')
  })

  it('模型按官方输出价从高到低排序,无官方价排最后,非 token 模型沉底', () => {
    const expensive = tokenModel({
      name: 'model-expensive',
      official_pricing: { input_price: 1e-5, output_price: 7.5e-5, cache_write_price: null, cache_read_price: null }
    })
    const cheap = tokenModel({
      name: 'model-cheap',
      official_pricing: { input_price: 1e-6, output_price: 5e-6, cache_write_price: null, cache_read_price: null }
    })
    const noOfficial = tokenModel({ name: 'model-no-official', official_pricing: null })
    const image = tokenModel({
      name: 'gpt-image-2',
      pricing: {
        billing_mode: 'image',
        input_price: null, output_price: null, cache_write_price: null, cache_read_price: null,
        image_input_price: null, image_output_price: null, per_request_price: 0.02, intervals: []
      },
      official_pricing: { input_price: 5e-6, output_price: 1e-5, cache_write_price: null, cache_read_price: null }
    })

    const wrapper = mountTable([cheap, image, noOfficial, expensive], 1)
    const names = wrapper.findAll('tbody tr').map((tr) => tr.find('td').text())
    expect(names[0]).toBe('model-expensive')
    expect(names[1]).toBe('model-cheap')
    expect(names[2]).toBe('model-no-official')
    expect(names[3]).toContain('gpt-image-2')
  })

  it('两级表头:实付区与官方区各拆输入/输出/缓存列;pricesOnly 隐藏官方区与倍率列', () => {
    const full = mountTable([tokenModel()], 1)
    expect(full.text()).toContain('modelPlaza.table.paidPrice')
    expect(full.text()).toContain('modelPlaza.table.officialPrice')
    expect(full.findAll('tbody td')).toHaveLength(8)

    const compact = mountTable([tokenModel()], 1, null, { pricesOnly: true })
    expect(compact.text()).toContain('modelPlaza.table.paidPrice')
    expect(compact.text()).not.toContain('modelPlaza.table.officialPrice')
    expect(compact.findAll('tbody td')).toHaveLength(4)
  })

  it('官方价包含 1h 缓存写入价;official_pricing 为 null 时官方三列显示 -', () => {
    const withOfficial = mountTable([tokenModel()], 1)
    expect(withOfficial.text()).toContain('$6.00')
    expect(withOfficial.text()).toContain('(1h')

    const withoutOfficial = mountTable([tokenModel({ official_pricing: null })], 1)
    const cells = withoutOfficial.findAll('tbody td')
    expect(cells[4].text().trim()).toBe('-')
    expect(cells[5].text().trim()).toBe('-')
    expect(cells[6].text().trim()).toBe('-')
  })

  it('per_request 模型按单次价 × 倍率展示,非 token 官方区合并显示 -', () => {
    const model = tokenModel({
      name: 'search-tool',
      pricing: {
        billing_mode: 'per_request',
        input_price: null, output_price: null, cache_write_price: null, cache_read_price: null,
        image_input_price: null, image_output_price: null, per_request_price: 0.04, intervals: []
      },
      official_pricing: null
    })
    const wrapper = mountTable([model], 0.5)
    expect(wrapper.text()).toContain('$0.02')
    expect(wrapper.text()).toContain('modelPlaza.table.perRequest')
    expect(wrapper.text()).toContain('modelPlaza.table.perUnitRequest')
    expect(wrapper.get('[data-testid="plaza-official-non-token"]').text().trim()).toBe('-')
  })

  it('生图独立倍率开启与关闭以及阶梯芯片展示', () => {
    const model = tokenModel({
      name: 'gpt-image-2',
      pricing: {
        billing_mode: 'image',
        input_price: null, output_price: null, cache_write_price: null, cache_read_price: null,
        image_input_price: null, image_output_price: 3e-5, per_request_price: null,
        intervals: [
          { min_tokens: 0, max_tokens: null, tier_label: '1K', input_price: null, output_price: null, cache_write_price: null, cache_read_price: null, per_request_price: 0.02 }
        ]
      },
      official_pricing: null
    })
    const independent = mountTable([model], 0.1, null, { imageRateIndependent: true, imageRateMultiplier: 1 })
    expect(independent.text()).toContain('$0.02')
    expect(independent.text()).not.toContain('$0.002')
    expect(independent.findAll('tbody tr td').at(-1)!.text()).toContain('1x')

    const coupled = mountTable([model], 0.1, null, { imageRateIndependent: false })
    expect(coupled.text()).toContain('$0.002')
    expect(coupled.text()).not.toContain('$0.000003')
    expect(coupled.findAll('tbody tr td').at(-1)!.text()).toContain('0.1x')
  })

  it('Composite 分组中相同模型名按具体平台分别展示徽章', () => {
    const anthropic = tokenModel({ name: 'shared-model', platform: 'anthropic' })
    const openai = tokenModel({ name: 'shared-model', platform: 'openai' })
    const wrapper = mountTable([anthropic, openai], 1, null, { platform: 'composite' })
    const rows = wrapper.findAll('tbody tr')
    expect(rows).toHaveLength(2)
    expect(rows.map((row) => row.find('td').text())).toEqual(['shared-modelAnthropic', 'shared-modelOpenAI'])
  })

  it('renders mobile card layout below 768px viewport', () => {
    const originalMatchMedia = window.matchMedia
    window.matchMedia = vi.fn().mockImplementation((query: string) => ({
      matches: false,
      media: query,
      onchange: null,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      addListener: vi.fn(),
      removeListener: vi.fn(),
      dispatchEvent: vi.fn()
    }))
    try {
      const wrapper = mountTable([tokenModel()], 0.5, null, { modelDetails: true })
      expect(wrapper.find('[data-testid="plaza-mobile-cards"]').exists()).toBe(true)
      expect(wrapper.findAll('[data-testid="plaza-mobile-card"]')).toHaveLength(1)
      expect(wrapper.find('table').exists()).toBe(false)
      expect(wrapper.get('[data-testid="plaza-savings-badge"]').text()).toBe('Save 50%')
      expect(wrapper.get('[data-testid="offer-model-link"]').attributes('href')).toBe('/models/claude-sonnet')
      wrapper.unmount()
    } finally {
      window.matchMedia = originalMatchMedia
    }
  })
})

describe('PlazaModelPricingTable 长上下文阶梯', () => {
  function ladderIntervals() {
    return [
      {
        min_tokens: 0,
        max_tokens: 272000,
        tier_label: '≤272K',
        input_price: 5e-6,
        output_price: 3e-5,
        cache_write_price: 6.25e-6,
        cache_read_price: 5e-7,
        per_request_price: null
      },
      {
        min_tokens: 272000,
        max_tokens: null,
        tier_label: '>272K',
        input_price: 1e-5,
        output_price: 4.5e-5,
        cache_write_price: 1.25e-5,
        cache_read_price: 1e-6,
        per_request_price: null
      }
    ]
  }

  function ladderModel(overrides: Partial<PlazaModel> = {}): PlazaModel {
    return tokenModel({
      name: 'gpt-5.6-sol',
      platform: 'openai',
      pricing: {
        billing_mode: 'token',
        input_price: 5e-6,
        output_price: 3e-5,
        cache_write_price: 6.25e-6,
        cache_read_price: 5e-7,
        image_input_price: null,
        image_output_price: null,
        per_request_price: null,
        intervals: ladderIntervals()
      },
      official_pricing: {
        input_price: 5e-6,
        output_price: 3e-5,
        cache_write_price: 6.25e-6,
        cache_read_price: 5e-7,
        intervals: ladderIntervals()
      },
      long_context_basis: 'whole_request',
      ...overrides
    })
  }

  it('实付缓存列按档分行并乘倍率,每档一行与输入/输出列对齐;档位标签只在输入列', () => {
    const wrapper = mountTable([ladderModel()], 0.5)
    const cells = wrapper.findAll('tbody td')
    const cacheCell = cells[3]
    const rows = cacheCell.findAll('.leading-5')
    expect(rows).toHaveLength(2)
    expect(rows[0].text()).toContain('modelPlaza.table.cacheWriteShort')
    expect(rows[0].text()).toContain('$3.125')
    expect(rows[0].text()).toContain('$0.25')
    expect(rows[1].text()).toContain('$6.25')
    expect(rows[1].text()).toContain('$0.50')
    expect(cells[1].text()).toContain('≤272K')
    expect(cells[1].text()).toContain('>272K')
    expect(cells[2].text()).not.toContain('272K')
    expect(cacheCell.text()).not.toContain('272K')
    expect(cells[1].findAll('.leading-5')).toHaveLength(2)
    expect(cells[2].findAll('.leading-5')).toHaveLength(2)
  })

  it('仅配置区间倍率时按基础价格展示 input/output/cache 各档价格', () => {
    const model = tokenModel({
      pricing: {
        billing_mode: 'token',
        input_price: 10e-6,
        output_price: 50e-6,
        cache_write_price: 12.5e-6,
        cache_write_1h_price: 12.5e-6,
        cache_read_price: 2e-6,
        image_input_price: null,
        image_output_price: null,
        per_request_price: null,
        intervals: [{
          min_tokens: 272000,
          max_tokens: null,
          tier_label: '>272K',
          input_price: null,
          output_price: null,
          cache_write_price: null,
          cache_write_1h_price: null,
          cache_read_price: null,
          input_multiplier: 2,
          output_multiplier: 1.5,
          cache_write_multiplier: 2,
          cache_read_multiplier: 2,
          per_request_price: null
        }]
      },
      official_pricing: null
    })

    const text = mountTable([model], 1).text()
    expect(text).toContain('$20.00')
    expect(text).toContain('$75.00')
    expect(text).toContain('$25.00')
    expect(text).toContain('$4.00')
  })

  it('无标签的多档按区间生成统一形态(≤上限 / >下限),并按下限升序展示', () => {
    const model = ladderModel({
      pricing: {
        ...ladderModel().pricing!,
        intervals: [
          { ...ladderIntervals()[1], min_tokens: 1000000, tier_label: '' },
          { ...ladderIntervals()[0], min_tokens: 100000, max_tokens: 200000, tier_label: '' },
          { ...ladderIntervals()[0], max_tokens: 100000, tier_label: '' },
          { ...ladderIntervals()[1], min_tokens: 200000, max_tokens: 1000000, tier_label: '' }
        ]
      }
    })
    const rows = mountTable([model], 1).findAll('tbody td')[1].findAll('.leading-5')
    expect(rows.map((r) => r.text().split(/\s+/)[0])).toEqual(['≤100K', '≤200K', '≤1M', '>1M'])
  })

  it('整单计价带 tierHint;边际计价带 marginalBadge 并换用 tierHintMarginal', () => {
    const whole = mountTable([ladderModel()], 1)
    expect(whole.findAll('tbody td span[title="modelPlaza.table.tierHint"]').length).toBeGreaterThan(0)
    expect(whole.text()).not.toContain('modelPlaza.table.marginalBadge')

    const marginal = mountTable([ladderModel({ long_context_basis: 'marginal' })], 1)
    expect(marginal.findAll('tbody td span[title="modelPlaza.table.tierHintMarginal"]').length).toBeGreaterThan(0)
    expect(marginal.findAll('tbody td')[0].text()).toContain('modelPlaza.table.marginalBadge')
  })
})

describe('PlazaModelPricingTable 分时计价芯片', () => {
  function timePricedModel() {
    return tokenModel({
      name: 'deepseek-chat',
      platform: 'deepseek',
      time_pricing: {
        timezone: 'Asia/Shanghai',
        periods: [
          { start_time: '00:30', end_time: '08:30:00', multiplier: 0.5 },
          { start_time: '18:00', end_time: '22:00', multiplier: 1.2 }
        ]
      }
    })
  }

  it('以紧凑分时芯片展示同一模型的所有时段(优惠时段带折后倍率,高峰时段仅展示高峰与时间段不显示倍率)', () => {
    const model = timePricedModel()
    model.time_pricing!.periods[0].multiplier = 0.25
    const wrapper = mountTable([model], 0.001)
    const trs = wrapper.findAll('tbody tr')
    expect(trs).toHaveLength(1)
    expect(trs[0].findAll('td')[1].text()).toBe('$0.003')

    const chips = wrapper.findAll('[data-testid="plaza-time-chip"]')
    expect(chips).toHaveLength(2)
    expect(chips[0].text()).toContain('0.00025x')
    expect(chips[0].text()).toContain('00:30–08:30')
    expect(chips[0].classes().join(' ')).toContain('emerald')
    expect(chips[1].text()).toContain('modelPlaza.table.timePricingPeak')
    expect(chips[1].text()).toContain('18:00–22:00')
    expect(chips[1].text()).not.toContain('0.0012x')
    expect(chips[1].classes().join(' ')).toContain('rose')
  })

  it('仅配置工作日高峰时段（如 DeepSeek 2x）时展示高峰与工作日时间段而不显示倍率数字', () => {
    const model = tokenModel({
      name: 'deepseek-v4.1-flash',
      platform: 'deepseek',
      time_pricing: {
        timezone: 'Asia/Shanghai',
        weekdays_only: true,
        periods: [
          { start_time: '09:00:00', end_time: '12:00:00', multiplier: 2 },
          { start_time: '14:00:00', end_time: '18:00:00', multiplier: 2 }
        ]
      }
    })
    const wrapper = mountTable([model], 0.25)
    const chips = wrapper.findAll('[data-testid="plaza-time-chip"]')
    expect(chips).toHaveLength(1)
    expect(chips[0].text()).toContain('modelPlaza.table.timePricingPeak')
    expect(chips[0].text()).toContain('modelPlaza.table.timePricingWeekdays')
    expect(chips[0].text()).toContain('09:00–12:00 · 14:00–18:00')
    expect(chips[0].text()).not.toContain('0.5x')
    expect(chips[0].text()).not.toContain('2x')
    expect(chips[0].classes().join(' ')).toContain('rose')
  })

  it('仅工作日生效时芯片带工作日前缀并换用工作日 tooltip,高峰开启时追加高峰披露', () => {
    const model = timePricedModel()
    model.time_pricing!.weekdays_only = true
    const wrapper = mountTable([model], 0.8, null, {
      peakWindow: '14:00-18:00 ×1.5 (UTC+08:00)',
      peakRateMultiplier: 1.5
    })
    const chips = wrapper.findAll('[data-testid="plaza-time-chip"]')
    expect(chips[0].text()).toContain('modelPlaza.table.timePricingWeekdays')
    expect(chips[0].text()).toContain('0.4x')
    expect(chips[0].attributes('title')).toContain('modelPlaza.table.timePricingHintWeekdays')
    expect(chips[0].attributes('title')).toContain('modelPlaza.table.timePricingHintPeak')
  })

  it('无分时倍率时不渲染分时芯片容器', () => {
    const wrapper = mountTable([tokenModel()], 1)
    expect(wrapper.find('[data-testid="plaza-time-pricing"]').exists()).toBe(false)
  })
})

describe('PlazaModelPricingTable DeepSeek 工具端点', () => {
  function deepSeekTool(
    name: string,
    unitPrice: number,
    officialUnitPrice: number | null = unitPrice,
    currency?: 'USD' | 'CNY',
  ): PlazaModel {
    return tokenModel({
      name,
      platform: 'deepseek',
      ...(currency ? { pricing_currency: currency } : {}),
      pricing: {
        billing_mode: 'per_request',
        ...(currency ? { pricing_currency: currency } : {}),
        input_price: null,
        output_price: null,
        cache_write_price: null,
        cache_read_price: null,
        image_input_price: null,
        image_output_price: null,
        per_request_price: unitPrice,
        intervals: [],
      },
      official_pricing:
        officialUnitPrice == null
          ? null
          : {
              input_price: null,
              output_price: null,
              cache_write_price: null,
              cache_read_price: null,
              per_request_price: officialUnitPrice,
              ...(currency ? { pricing_currency: currency } : {}),
            },
    })
  }

  function mockMobileViewport() {
    const original = window.matchMedia
    window.matchMedia = vi.fn((query: string) => ({
      matches: query === '(min-width: 768px)' ? false : true,
      media: query,
      onchange: null,
      addListener: vi.fn(),
      removeListener: vi.fn(),
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      dispatchEvent: vi.fn(),
    })) as unknown as typeof window.matchMedia
    return () => {
      window.matchMedia = original
    }
  }

  it('按标准顺序展示 5 个工具端点及对应计费单位，采用端点优先标题与合并官方参考价列', () => {
    const models = [
      deepSeekTool('deepseek-tools-asr', 0.78),
      deepSeekTool('deepseek-tools-ocr', 0.0015),
      tokenModel({ name: 'deepseek-chat', platform: 'deepseek' }),
      deepSeekTool('deepseek-tools-tts', 300),
      deepSeekTool('deepseek-tools-fetch', 0.005),
      deepSeekTool('deepseek-tools-search', 0.005),
    ]
    const wrapper = mountTable(models, 0.3)
    const rows = wrapper.findAll('tbody tr')
    expect(rows).toHaveLength(6)
    expect(rows[0].find('td').text()).toContain('deepseek-chat')
    expect(rows.slice(1).map((r) => r.find('td').text())).toEqual([
      expect.stringContaining('/v1/tools/search'),
      expect.stringContaining('/v1/tools/fetch'),
      expect.stringContaining('/v1/tools/ocr'),
      expect.stringContaining('/v1/tools/tts'),
      expect.stringContaining('/v1/tools/asr'),
    ])
    expect(rows.slice(1).map((r) => r.find('[data-testid="plaza-tool-billing-label"]').text())).toEqual([
      expect.stringContaining('deepseek-tools-search'),
      expect.stringContaining('deepseek-tools-fetch'),
      expect.stringContaining('deepseek-tools-ocr'),
      expect.stringContaining('deepseek-tools-tts'),
      expect.stringContaining('deepseek-tools-asr'),
    ])

    const officialCells = rows.slice(1).map((r) => r.find('[data-testid="plaza-official-non-token"]'))
    for (const cell of officialCells) {
      expect(cell.attributes('colspan')).toBe('3')
    }
    expect(officialCells[0].text()).toContain('$0.005')
    expect(officialCells[0].text()).toContain('modelPlaza.table.perUnitRequest')
    expect(officialCells[2].text()).toContain('$0.0015')
    expect(officialCells[2].text()).toContain('modelPlaza.table.perUnitPage')
    expect(officialCells[3].text()).toContain('$300.00')
    expect(officialCells[3].text()).toContain('modelPlaza.table.perUnitMillionChars')
    expect(officialCells[4].text()).toContain('$0.78')
    expect(officialCells[4].text()).toContain('modelPlaza.table.perUnitHour')

    const text = wrapper.text()
    expect(text).toContain('modelPlaza.table.perTool')
    expect(text).toContain('POST')
    expect(text).toContain('$0.0015')
    expect(text).toContain('$0.00045')
    expect(text).toContain('$90.00')
    expect(text).toContain('$0.234')
  })

  it('非 token 行无同单位官方价时右侧合并为单个 -，绝不渲染 token 官方价', () => {
    const leakyPerRequest = tokenModel({
      name: 'custom-per-request',
      platform: 'deepseek',
      pricing: {
        billing_mode: 'per_request',
        input_price: null,
        output_price: null,
        cache_write_price: null,
        cache_read_price: null,
        image_input_price: null,
        image_output_price: null,
        per_request_price: 0.005,
        intervals: [],
      },
      official_pricing: {
        input_price: 0.22e-6,
        output_price: 0.66e-6,
        cache_write_price: null,
        cache_read_price: 0.007e-6,
      },
    })
    const wrapper = mountTable([leakyPerRequest], 0.3)
    const cells = wrapper.findAll('tbody tr td')
    expect(cells).toHaveLength(4)
    const officialCell = wrapper.find('[data-testid="plaza-official-non-token"]')
    expect(officialCell.attributes('colspan')).toBe('3')
    expect(officialCell.text().trim()).toBe('-')
    expect(wrapper.text()).not.toContain('$0.22')
    expect(wrapper.text()).not.toContain('$0.66')
  })

  it('工具独立倍率开启时仅影响 DeepSeek 工具端点，倍率列展示工具独立倍率且显式 0 正常显示 $0.00', () => {
    const models = [
      tokenModel({ name: 'deepseek-chat', platform: 'deepseek' }),
      deepSeekTool('deepseek-tools-search', 0.005),
      deepSeekTool('deepseek-tools-fetch', 0),
    ]
    const wrapper = mountTable(models, 0.3, 0.2, {
      toolRateIndependent: true,
      toolRateMultiplier: 1,
    })
    const rows = wrapper.findAll('tbody tr')
    expect(rows[0].findAll('td').at(-1)!.text()).toContain('0.2x')
    expect(rows[1].text()).toContain('$0.005')
    expect(rows[1].findAll('td').at(-1)!.text()).toBe('1x')
    expect(rows[2].text()).toContain('$0.00')
    expect(rows[2].findAll('td').at(-1)!.text()).toContain('1x')
  })

  it('CNY 1:1 DeepSeek 工具与模型在桌面端与移动端展示 ¥ 符号与同单位官方价', () => {
    const cnyToken = tokenModel({
      name: 'deepseek-v4.1-flash',
      platform: 'deepseek',
      pricing_currency: 'CNY',
      pricing: {
        billing_mode: 'token',
        pricing_currency: 'CNY',
        input_price: 2e-6,
        output_price: 8e-6,
        cache_write_price: 2.5e-6,
        cache_read_price: 0.04e-6,
        image_input_price: null,
        image_output_price: null,
        per_request_price: null,
        intervals: [],
      },
      official_pricing: {
        input_price: 2e-6,
        output_price: 8e-6,
        cache_write_price: 2.5e-6,
        cache_read_price: 0.04e-6,
        pricing_currency: 'CNY',
      },
    })
    const cnyTts = deepSeekTool('deepseek-tools-tts', 300, 300, 'CNY')
    const desktop = mountTable([cnyToken, cnyTts], 0.26)
    const desktopText = desktop.text()
    expect(desktopText).toContain('¥0.52')
    expect(desktopText).toContain('¥78.00')
    expect(desktopText).toContain('¥300.00')
    expect(desktopText).toContain('modelPlaza.table.unitPerMillionCny')
    expect(desktopText).not.toContain('$')

    const restore = mockMobileViewport()
    try {
      const mobile = mountTable([cnyTts], 0.26)
      const card = mobile.get('[data-testid="plaza-mobile-card"]')
      expect(card.text()).toContain('POST')
      expect(card.text()).toContain('/v1/tools/tts')
      expect(card.text()).toContain('deepseek-tools-tts')
      expect(card.text()).toContain('¥78.00')
      const officialCard = card.get('[data-testid="plaza-mobile-official"]')
      expect(officialCard.text()).toContain('¥300.00')
      expect(officialCard.text()).toContain('modelPlaza.table.perUnitMillionChars')
      expect(officialCard.text()).not.toContain('modelPlaza.table.unitPerMillion')
    } finally {
      restore()
    }
  })

  it('renders video capability matrix chips with channel metadata overrides and /s suffix for -ref-sec tiers', () => {
    const fixedVideo: PlazaModel = {
      name: 'seedance2.0-fixed',
      platform: 'video',
      pricing: {
        billing_mode: 'per_request',
        input_price: null,
        output_price: null,
        cache_write_price: null,
        cache_read_price: null,
        image_input_price: null,
        image_output_price: null,
        per_request_price: 1.5,
        intervals: [
          { min_tokens: 0, max_tokens: null, tier_label: '720p', input_price: null, output_price: null, cache_write_price: null, cache_read_price: null, per_request_price: 2.85 },
          { min_tokens: 0, max_tokens: null, tier_label: '720p-ref-sec', input_price: null, output_price: null, cache_write_price: null, cache_read_price: null, per_request_price: 0.18 },
        ],
        video_metadata: {
          duration_range: '4-20s',
          first_last_frame: true,
          video_edit_extend: true,
        },
      },
      official_pricing: null,
    }

    const wrapper = mountTable([fixedVideo], 1, null, { platform: 'video' })
    const capStrip = wrapper.get('[data-testid="plaza-video-capabilities"]')
    expect(capStrip.text()).toContain('4-20s')
    expect(capStrip.text()).toContain('480p / 720p / 1080p / 4k')
    expect(capStrip.text()).toContain('modelPlaza.table.videoFirstLastFrameShort')
    expect(capStrip.text()).toContain('modelPlaza.table.videoEditExtendShort')
    expect(wrapper.text()).toContain('$2.85modelPlaza.table.perUnitRequest')
    expect(wrapper.text()).toContain('$0.18modelPlaza.table.perUnitVideo')
  })
})

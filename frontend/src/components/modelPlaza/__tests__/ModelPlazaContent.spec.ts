import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import { nextTick, ref } from 'vue'
import { createPinia, setActivePinia } from 'pinia'
import Select from '@/components/common/Select.vue'
import ModelPlazaContent from '../ModelPlazaContent.vue'
import PlazaModelOverview from '../PlazaModelOverview.vue'
import { computeSavingsPercent, inferModelCapabilities } from '../catalogPricing'
import type { ModelPlazaGroup } from '@/api/modelPlaza'

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key,
      n: String,
      locale: ref('en'),
    }),
  }
})

vi.mock('vue-router', () => ({
  useRoute: () => ({ query: {} }),
  RouterLink: {
    props: ['to'],
    template: '<a :href="typeof to === \'string\' ? to : to.path"><slot /></a>',
  },
}))

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({ copyToClipboard: vi.fn().mockResolvedValue(true) }),
}))

enableAutoUnmount(afterEach)

function makeGroup(overrides: Partial<ModelPlazaGroup> = {}): ModelPlazaGroup {
  return {
    id: 1,
    name: 'Group 1',
    description: '',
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
    models: [{ name: 'gpt-5', platform: 'openai', pricing: null, official_pricing: null }],
    ...overrides,
  }
}

describe('ModelPlazaContent', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('renders sanitized Markdown pricing notes and hides empty description blocks', () => {
    const wrapper = mount(ModelPlazaContent, {
      props: {
        loading: false,
        response: {
          description: [
            '### Pricing Notes',
            '- Discount **50% OFF**',
            '- [Support](https://support.example.test)',
            '<script>window.__xss = 1</script>',
          ].join('\n'),
          groups: [],
        },
      },
      global: {
        stubs: { UserPageHeader: true, Icon: true, PlazaFilterBar: true, PlazaGroupSection: true },
      },
    })

    const descEl = wrapper.find('.plaza-description')
    expect(descEl.exists()).toBe(true)
    expect(descEl.html()).toContain('Pricing Notes')
    expect(descEl.html()).toContain('<strong>50% OFF</strong>')
    expect(descEl.html()).toContain('https://support.example.test')
    expect(descEl.find('script').exists()).toBe(false)

    const emptyWrapper = mount(ModelPlazaContent, {
      props: { loading: false, response: { description: '   ', groups: [] } },
      global: {
        stubs: { UserPageHeader: true, Icon: true, PlazaFilterBar: true, PlazaGroupSection: true },
      },
    })
    expect(emptyWrapper.find('.plaza-description').exists()).toBe(false)
  })

  it('hides header when embedded, shows min-h-[560px] skeleton while loading, and emits retry on error', async () => {
    const loadingWrapper = mount(ModelPlazaContent, {
      props: { loading: true, embedded: true, response: null },
      global: {
        stubs: {
          UserPageHeader: { template: '<div data-testid="plaza-header" />' },
          Icon: true,
          PlazaFilterBar: true,
          PlazaGroupSection: true,
        },
      },
    })
    expect(loadingWrapper.find('[data-testid="plaza-header"]').exists()).toBe(false)
    const skel = loadingWrapper.get('[data-testid="plaza-loading-skeleton"]')
    expect(skel.classes()).toContain('min-h-[560px]')

    const onRetry = vi.fn()
    const errorWrapper = mount(ModelPlazaContent, {
      props: { loading: false, error: true, response: null, onRetry },
      global: {
        stubs: {
          UserPageHeader: { template: '<div data-testid="plaza-header" />' },
          Icon: true,
          PlazaFilterBar: true,
          PlazaGroupSection: true,
        },
      },
    })
    expect(errorWrapper.find('[data-testid="plaza-header"]').exists()).toBe(true)
    await errorWrapper.get('[data-testid="plaza-retry-btn"]').trigger('click')
    expect(onRetry).toHaveBeenCalledTimes(1)
  })

  it('renders each provider group in its own PlazaGroupSection sorted by effective rate and switches cleanly via the group quick-filter bar', async () => {
    const gCheap = makeGroup({
      id: 7,
      name: ' 特惠Deepseek ',
      platform: 'deepseek',
      rate_multiplier: 0.2,
      models: [{ name: 'deepseek-v4.1-flash', platform: 'deepseek', pricing: null, official_pricing: null }],
    })
    const gOfficial = makeGroup({
      id: 2,
      name: 'DeepSeek Official API',
      platform: 'deepseek',
      rate_multiplier: 0.35,
      models: [
        { name: 'deepseek-v4.1-flash', platform: 'deepseek', pricing: null, official_pricing: null },
        { name: 'deepseek-v4-pro', platform: 'deepseek', pricing: null, official_pricing: null },
      ],
    })
    const gBackup = makeGroup({
      id: 10,
      name: 'Deepseek管key渠道二',
      platform: 'deepseek',
      rate_multiplier: 0.45,
      models: [
        { name: 'deepseek-v4.1-flash', platform: 'deepseek', pricing: null, official_pricing: null },
        { name: 'deepseek-v4-pro', platform: 'deepseek', pricing: null, official_pricing: null },
      ],
    })

    const wrapper = mount(ModelPlazaContent, {
      props: {
        loading: false,
        response: { description: '', groups: [gBackup, gCheap, gOfficial] },
      },
      global: {
        stubs: { PlatformIcon: true, Icon: true, PlazaModelDetail: true },
      },
    })

    // Group quick-filter bar shows All groups + 3 groups ordered by effective rate ascending
    const groupNav = wrapper.get('[data-testid="group-navigation"]')
    const pills = groupNav.findAll('button')
    expect(pills).toHaveLength(4)
    expect(pills[1].text()).toContain('特惠Deepseek')
    expect(pills[1].text()).toContain('0.2x')
    expect(pills[2].text()).toContain('DeepSeek Official API')
    expect(pills[2].text()).toContain('0.35x')
    expect(pills[3].text()).toContain('Deepseek管key渠道二')
    expect(pills[3].text()).toContain('0.45x')

    // Renders 3 separate PlazaGroupSection cards in ascending rate order
    const sections = wrapper.findAll('[data-testid="plaza-group-section"]')
    expect(sections).toHaveLength(3)
    expect(sections.map((s) => s.attributes('data-group-id'))).toEqual(['7', '2', '10'])

    // Clicking a group pill isolates that group; clicking again resets to all
    await pills[2].trigger('click')
    expect(pills[2].attributes('aria-pressed')).toBe('true')
    expect(wrapper.findAll('[data-testid="plaza-group-section"]')).toHaveLength(1)
    expect(wrapper.get('[data-testid="plaza-group-section"]').attributes('data-group-id')).toBe('2')

    await pills[2].trigger('click')
    expect(wrapper.findAll('[data-testid="plaza-group-section"]')).toHaveLength(3)
  })

  it('debounces search across model/group/platform names, clears immediately, and supports composite group platform filtering', async () => {
    const composite = makeGroup({
      id: 1,
      name: 'Mixed Pool',
      platform: 'composite',
      rate_multiplier: 0.5,
      models: [
        { name: 'gpt-test', platform: 'openai', pricing: null, official_pricing: null },
        { name: 'gemini-test', platform: 'gemini', pricing: null, official_pricing: null },
      ],
    })

    const wrapper = mount(ModelPlazaContent, {
      props: { loading: false, response: { description: '', groups: [composite] } },
      global: { stubs: { PlatformIcon: true, Icon: true, PlazaModelDetail: true } },
    })

    // Platform underline tabs expose concrete vendors inside composite group
    const platformTabs = wrapper.findAll('[role="radio"]')
    expect(platformTabs.map((b) => b.text().trim())).toEqual([
      'modelPlaza.filters.all',
      'Gemini',
      'OpenAI',
    ])

    await platformTabs[2].trigger('click')
    expect(wrapper.text()).toContain('gpt-test')
    expect(wrapper.text()).not.toContain('gemini-test')

    // Switch back to all and verify debounced search + immediate clear
    await platformTabs[0].trigger('click')
    vi.useFakeTimers()
    try {
      const searchInput = wrapper.get('input[type="search"]')
      await searchInput.setValue('nonexistent-xyz')
      expect(wrapper.findAll('[data-testid="plaza-group-section"]')).toHaveLength(1)
      vi.advanceTimersByTime(120)
      await nextTick()
      expect(wrapper.find('[data-testid="plaza-empty-state"]').exists()).toBe(true)

      await searchInput.setValue('')
      await nextTick()
      expect(wrapper.findAll('[data-testid="plaza-group-section"]')).toHaveLength(1)
    } finally {
      vi.useRealTimers()
    }
  })

  it('opens PlazaModelDetail with all matching groups and pre-selected clicked group, and renders crawlable /models/:modelId and provider hub links', async () => {
    const g1 = makeGroup({
      id: 1,
      name: 'Anthropic Primary',
      platform: 'anthropic',
      rate_multiplier: 0.5,
      models: [{ name: 'claude-sonnet-4-6', platform: 'anthropic', pricing: null, official_pricing: null }],
    })
    const g2 = makeGroup({
      id: 2,
      name: 'Anthropic Backup',
      platform: 'anthropic',
      rate_multiplier: 0.8,
      models: [{ name: 'claude-sonnet-4-6', platform: 'anthropic', pricing: null, official_pricing: null }],
    })
    const g3 = makeGroup({
      id: 3,
      name: 'OpenAI Group',
      platform: 'openai',
      rate_multiplier: 1,
      models: [{ name: 'openai/gpt-5.4', platform: 'openai', pricing: null, official_pricing: null }],
    })

    const wrapper = mount(ModelPlazaContent, {
      props: { loading: false, response: { description: '', groups: [g1, g2, g3] } },
      global: { stubs: { PlatformIcon: true, Icon: true } },
    })

    // Crawlable /models/:modelId links exist on rows
    const rowLinks = wrapper.findAll('[data-testid="offer-model-link"]').map((a) => a.attributes('href'))
    expect(rowLinks).toContain('/models/claude-sonnet-4-6')
    expect(rowLinks).toContain('/models/openai%2Fgpt-5.4')

    // Compact SEO Provider Hub links strip is rendered in standalone mode
    const hubStrip = wrapper.get('[data-testid="provider-hub-links"]')
    expect(hubStrip.text()).toContain('Claude Code')
    expect(hubStrip.text()).toContain('vs OpenRouter')

    // Click model inside Group 2 -> opens PlazaModelDetail pre-selected to Group 2 with both Anthropic groups
    const showModal = Object.getOwnPropertyDescriptor(HTMLDialogElement.prototype, 'showModal')
    Object.defineProperty(HTMLDialogElement.prototype, 'showModal', { configurable: true, value: vi.fn() })
    try {
      const section2 = wrapper.get('[data-testid="plaza-group-section"][data-group-id="2"]')
      await section2.get('.plaza-model-btn').trigger('click')
      await vi.waitFor(() => {
        expect(wrapper.find('.model-detail').exists()).toBe(true)
      })
      const overview = wrapper.getComponent(PlazaModelOverview)
      expect(overview.props('groups').map((item) => item.id)).toEqual([1, 2])
      expect(overview.getComponent(Select).props('modelValue')).toBe(2)

      await wrapper.get('.model-close').trigger('click')
      expect(wrapper.find('.model-detail').exists()).toBe(false)
    } finally {
      if (showModal) Object.defineProperty(HTMLDialogElement.prototype, 'showModal', showModal)
      else Reflect.deleteProperty(HTMLDialogElement.prototype, 'showModal')
    }
  })

  it('exports currently filtered models to CSV with formula injection protection', async () => {
    const createObjectURL = vi.fn(() => 'blob:mock-csv')
    const revokeObjectURL = vi.fn()
    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    const originalCreate = URL.createObjectURL
    const originalRevoke = URL.revokeObjectURL
    let capturedBlob: Blob | null = null
    URL.createObjectURL = ((blob: Blob) => {
      capturedBlob = blob
      return createObjectURL()
    }) as typeof URL.createObjectURL
    URL.revokeObjectURL = revokeObjectURL

    try {
      const dangerousGroup = makeGroup({
        id: 1,
        name: '=HYPERLINK("evil")',
        platform: 'openai',
        rate_multiplier: 0.5,
        models: [
          {
            name: 'gpt-4o',
            platform: 'openai',
            pricing: {
              billing_mode: 'token',
              input_price: 2e-6,
              output_price: 8e-6,
              cache_write_price: null,
              cache_read_price: 1e-6,
              image_input_price: null,
              image_output_price: null,
              per_request_price: null,
              intervals: [],
            },
            official_pricing: null,
          },
        ],
      })
      const wrapper = mount(ModelPlazaContent, {
        props: { loading: false, response: { description: '', groups: [dangerousGroup] } },
        global: { stubs: { PlatformIcon: true, Icon: true, PlazaModelDetail: true } },
      })

      await wrapper.get('[data-testid="plaza-export-csv"]').trigger('click')
      expect(createObjectURL).toHaveBeenCalledTimes(1)
      expect(clickSpy).toHaveBeenCalledTimes(1)
      expect(revokeObjectURL).toHaveBeenCalledWith('blob:mock-csv')
      expect(capturedBlob).not.toBeNull()
      const csvText = await new Promise<string>((resolve, reject) => {
        const reader = new FileReader()
        reader.onload = () => resolve(String(reader.result ?? ''))
        reader.onerror = () => reject(reader.error)
        reader.readAsText(capturedBlob!)
      })
      expect(csvText).toContain('gpt-4o')
      expect(csvText).toContain(`"'=HYPERLINK(""evil"")"`)
    } finally {
      clickSpy.mockRestore()
      URL.createObjectURL = originalCreate
      URL.revokeObjectURL = originalRevoke
    }
  })

  it('computes savings percentage and infers capabilities cleanly across billing modes', () => {
    expect(computeSavingsPercent(10, 6.5)).toBe(35)
    expect(computeSavingsPercent(10, 10)).toBeNull()
    expect(computeSavingsPercent(10, 12)).toBeNull()
    expect(computeSavingsPercent(0, 0)).toBeNull()
    expect(computeSavingsPercent(null, 5)).toBeNull()

    expect(
      inferModelCapabilities({
        name: 'gpt-image-1',
        platform: 'openai',
        pricing: {
          billing_mode: 'image',
          input_price: null,
          output_price: null,
          cache_read_price: null,
          cache_write_price: null,
          image_input_price: null,
          image_output_price: null,
          per_request_price: 0.04,
          intervals: [],
        },
        official_pricing: null,
      })
    ).toEqual([])

    expect(
      inferModelCapabilities({
        name: 'custom-chat-v1',
        platform: 'openai',
        pricing: {
          billing_mode: 'token',
          input_price: 1e-6,
          output_price: 2e-6,
          cache_read_price: 0,
          cache_write_price: null,
          image_input_price: null,
          image_output_price: null,
          per_request_price: null,
          intervals: [],
        },
        official_pricing: null,
      })
    ).toEqual(['streaming', 'toolCalling'])

    expect(
      inferModelCapabilities({
        name: 'deepseek-tools-ocr',
        platform: 'deepseek',
        pricing: {
          billing_mode: 'per_request',
          input_price: null,
          output_price: null,
          cache_read_price: null,
          cache_write_price: null,
          image_input_price: null,
          image_output_price: null,
          per_request_price: 0.0015,
          intervals: [],
        },
        official_pricing: null,
      })
    ).toEqual([])
  })

  it('matches DeepSeek tool entries when searching by endpoint path or friendly title', async () => {
    const deepseekGroup = makeGroup({
      id: 42,
      name: 'DeepSeek Direct',
      platform: 'deepseek',
      rate_multiplier: 0.26,
      models: [
        { name: 'deepseek-chat', platform: 'deepseek', pricing: null, official_pricing: null },
        { name: 'deepseek-tools-tts', platform: 'deepseek', pricing: { billing_mode: 'per_request', input_price: null, output_price: null, cache_write_price: null, cache_read_price: null, image_input_price: null, image_output_price: null, per_request_price: 300, intervals: [] }, official_pricing: null },
      ],
    })

    vi.useFakeTimers()
    try {
      const wrapper = mount(ModelPlazaContent, {
        props: { loading: false, response: { description: '', groups: [deepseekGroup] } },
        global: { stubs: { PlatformIcon: true, Icon: true, PlazaModelDetail: true } },
      })

      const searchInput = wrapper.get('input[type="search"]')
      await searchInput.setValue('/v1/tools/tts')
      vi.advanceTimersByTime(120)
      await nextTick()
      expect(wrapper.text()).toContain('/v1/tools/tts')
      expect(wrapper.text()).not.toContain('deepseek-chat')

      await searchInput.setValue('语音合成')
      vi.advanceTimersByTime(120)
      await nextTick()
      expect(wrapper.text()).toContain('deepseek-tools-tts')
    } finally {
      vi.useRealTimers()
    }
  })
})

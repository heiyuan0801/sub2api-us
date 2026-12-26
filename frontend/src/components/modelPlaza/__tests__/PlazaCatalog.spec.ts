import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import type { UserSupportedModelPricing } from '@/api/channels'
import Select from '@/components/common/Select.vue'
import PlazaCatalog from '../PlazaCatalog.vue'
import PlazaModelOverview from '../PlazaModelOverview.vue'
import { computeSavingsPercent, inferModelCapabilities } from '../catalogPricing'
import type { ModelPlazaGroup } from '@/api/modelPlaza'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key, n: String, locale: 'en' }) }))
vi.mock('vue-router', () => ({ useRoute: () => ({ query: {} }), RouterLink: { template: '<a><slot /></a>' } }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ isAuthenticated: false }) }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ cachedPublicSettings: null }) }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard: vi.fn() }) }))
enableAutoUnmount(afterEach)

function group(id: number, platform: string, name: string): ModelPlazaGroup {
  return {
    id, name: `Group ${id}`, description: '', platform,
    subscription_type: 'standard', rate_multiplier: 1,
    peak_rate_enabled: false, peak_start: '', peak_end: '', peak_rate_multiplier: 1,
    is_exclusive: false, image_rate_independent: false, image_rate_multiplier: 1,
    video_rate_independent: false, video_rate_multiplier: 1,
    long_context_pricing_enabled: true,
    models: [{ name, platform, pricing: null, official_pricing: null }]
  }
}

function catalog() {
  return mount(PlazaCatalog, {
    props: { loading: false, response: { description: '', groups: [group(1, 'openai', 'gpt-test'), group(2, 'gemini', 'gemini-test')] } },
    global: { stubs: { RouterLink: true, PlazaModelPricingTable: true, PlazaGroupSection: true, PlatformIcon: true, Icon: true } }
  })
}

describe('PlazaCatalog provider navigation', () => {
  it('opens model details with the three tabs and all matching groups despite a catalog search', async () => {
    const wrapper = catalog()
    await wrapper.setProps({
      response: { description: '', groups: [group(1, 'openai', 'gpt-test'), group(2, 'openai', 'gpt-test'), group(3, 'gemini', 'gpt-test')] }
    })
    const showModal = Object.getOwnPropertyDescriptor(HTMLDialogElement.prototype, 'showModal')
    Object.defineProperty(HTMLDialogElement.prototype, 'showModal', { configurable: true, value: vi.fn() })
    try {
      await wrapper.get('input[type="search"]').setValue('Group 2')
      await wrapper.get('.offer-detail').trigger('click')
      await vi.waitFor(() => {
        expect(wrapper.find('.model-detail').exists()).toBe(true)
      })
      const dialog = wrapper.get('.model-detail')
      expect(dialog.findAll('[role="tab"]').map(tab => tab.text())).toEqual([
        'publicSite.modelDetail.overview',
        'publicSite.modelDetail.performance',
        'publicSite.modelDetail.api',
      ])
      const overview = wrapper.getComponent(PlazaModelOverview)
      expect(overview.props('groups').map(item => item.id)).toEqual([1, 2])
      expect(overview.getComponent(Select).props('modelValue')).toBe(2)
      await dialog.get('.model-close').trigger('click')
      expect(wrapper.find('.model-detail').exists()).toBe(false)
    } finally {
      if (showModal) Object.defineProperty(HTMLDialogElement.prototype, 'showModal', showModal)
      else Reflect.deleteProperty(HTMLDialogElement.prototype, 'showModal')
    }
  })

  it('filters real group models through provider chips and search, and clears empty results', async () => {
    const wrapper = catalog()
    await wrapper.get('[aria-label="publicSite.models.cardView"]').trigger('click')
    expect(wrapper.findAll('.catalog-card h3').map(node => node.text())).toEqual(['gpt-test', 'gemini-test'])
    const openAI = wrapper.findAll('nav button').find(button => button.text() === 'OpenAI')!
    await openAI.trigger('click')
    expect(openAI.attributes('aria-pressed')).toBe('true')
    expect(wrapper.findAll('.catalog-card h3').map(node => node.text())).toEqual(['gpt-test'])
    await wrapper.get('input[type="search"]').setValue('gemini')
    expect(wrapper.findAll('.catalog-card')).toHaveLength(0)
    await wrapper.get('.catalog-empty button').trigger('click')
    expect(wrapper.findAll('.catalog-card')).toHaveLength(2)
    expect((wrapper.get('input').element as HTMLInputElement).value).toBe('')
  })

  it('resets a removed provider when refreshed group data changes', async () => {
    const wrapper = catalog()
    await wrapper.findAll('nav button').find(button => button.text() === 'OpenAI')!.trigger('click')
    await wrapper.setProps({ response: { description: '', groups: [group(2, 'gemini', 'gemini-test')] } })
    expect(wrapper.findAll('.offer-detail').map(node => node.text())).toEqual(['gemini-test'])
    expect(wrapper.findAll('nav button')[0].attributes('aria-pressed')).toBe('true')
  })

  it('filters by the vendor of each model in a composite group', async () => {
    const wrapper = catalog()
    const composite = group(1, 'composite', 'gpt-test')
    composite.models = [
      { ...composite.models[0], platform: 'openai' },
      ...group(2, 'gemini', 'gemini-test').models,
    ]
    await wrapper.setProps({ response: { description: '', groups: [composite] } })

    const vendorButtons = wrapper.findAll('nav button')
    expect(vendorButtons.map(button => button.text())).toEqual(['publicSite.models.allProviders', 'Gemini', 'OpenAI'])
    await vendorButtons[2].trigger('click')
    expect(wrapper.findAll('.offer-detail').map(node => node.text())).toEqual(['gpt-test'])
    expect(wrapper.get('tbody').text()).toContain('Group 1')
    expect(wrapper.get('.catalog-totals').findAll('dd').map(node => node.text())).toEqual(['1', '1', '1'])
  })

  it('offers a retry without displaying stale catalog controls', async () => {
    const wrapper = catalog()
    await wrapper.setProps({ error: true })
    expect(wrapper.get('[role="alert"]').text()).toContain('modelPlaza.loadFailed')
    expect(wrapper.find('nav').exists()).toBe(false)
    expect(wrapper.find('.catalog-card').exists()).toBe(false)
    expect(wrapper.find('[data-testid="market-filters"]').exists()).toBe(false)
    await wrapper.get('[role="alert"] button').trigger('click')
    expect(wrapper.emitted('retry')).toHaveLength(1)
  })

  it('matches search terms across provider, group and model in the embedded catalog', async () => {
    const wrapper = catalog()
    await wrapper.setProps({ embedded: true })
    await wrapper.get('input[type="search"]').setValue('OpenAI Group GPT-test')
    expect(wrapper.findAll('.offer-detail').map(node => node.text())).toEqual(['gpt-test'])
    await wrapper.get('input[type="search"]').setValue('OpenAI Gemini-test')
    expect(wrapper.findAll('.offer-detail')).toHaveLength(0)
  })

  it('uses independent media multipliers in the rate filter', async () => {
    const media = { ...group(1, 'openai', 'gpt-image'), rate_multiplier: 2, image_rate_independent: true, image_rate_multiplier: 0.25 }
    media.models[0].pricing = {
      billing_mode: 'image', input_price: null, output_price: null, cache_read_price: null,
      cache_write_price: null, image_input_price: null, image_output_price: null, per_request_price: 0.04, intervals: [],
    }
    const wrapper = catalog()
    await wrapper.setProps({ response: { description: '', groups: [media, group(2, 'gemini', 'gemini-text')] } })
    const mode = wrapper.findAllComponents(Select).find(select => select.props('ariaLabel') === 'publicSite.market.type')!
    const rate = wrapper.findAllComponents(Select).find(select => select.props('ariaLabel') === 'publicSite.models.rate')!
    mode.vm.$emit('update:modelValue', 'image')
    await nextTick()
    expect(rate.props('options')).toContainEqual({ value: 0.25, label: '0.25x' })
    rate.vm.$emit('update:modelValue', 0.25)
    await nextTick()
    expect(wrapper.findAll('.offer-detail').map(node => node.text())).toEqual(['gpt-image'])
    expect(wrapper.get('.offer-unit').text()).toContain('$0.01')
    await wrapper.findAll('nav button').find(button => button.text() === 'Gemini')!.trigger('click')
    expect(mode.props('modelValue')).toBe('all')
    expect(rate.props('modelValue')).toBe('all')
    expect(wrapper.findAll('.offer-detail').map(node => node.text())).toEqual(['gemini-text'])
  })

  it('shows one effective price per group offer and labels non-token units', async () => {
    const token: UserSupportedModelPricing = {
      billing_mode: 'token',
      input_price: 1e-6, output_price: 2e-6, cache_read_price: 0, cache_write_price: null,
      image_input_price: null, image_output_price: null, per_request_price: null,
      intervals: [],
    }
    const openAI = { ...group(1, 'openai', 'gpt-test'), rate_multiplier: 1, user_rate_multiplier: 0.5 }
    openAI.models[0].pricing = token
    const otherOpenAI = { ...group(2, 'openai', 'gpt-test'), rate_multiplier: 2 }
    otherOpenAI.models[0].pricing = token
    const media = { ...group(3, 'openai', 'gpt-image'), image_rate_independent: true, image_rate_multiplier: 0.25 }
    media.models[0].pricing = { ...token, billing_mode: 'image', per_request_price: 0.04 }
    const wrapper = catalog()
    await wrapper.setProps({ response: { description: '', groups: [openAI, otherOpenAI, media] } })

    const rows = wrapper.findAll('tbody tr')
    expect(rows).toHaveLength(3)
    expect(rows[0].text()).toContain('Group 1')
    expect(rows[0].findAll('.offer-price .quote-value').map(node => node.text())).toEqual(['$0.50', '$1.00', '$0.00'])
    expect(rows[0].findAll('.offer-price .quote-discounted-original').map(node => node.text())).toEqual(['$1.00', '$2.00'])
    expect(rows[0].findAll('.offer-price .quote-label').map(node => node.text())).toEqual([
      'publicSite.market.discountedPrice', 'publicSite.market.discountedPrice',
    ])
    expect(rows[1].get('.offer-unit .quote-value').text()).toBe('$0.01')
    expect(rows[1].get('.offer-unit .quote-discounted-original').text()).toBe('$0.04')
    expect(rows[1].get('.offer-unit small').text()).toBe('modelPlaza.table.perUnitImage')
    expect(rows[1].findAll('.offer-price').map(node => node.text())).toEqual(['—', '—', '—'])
    expect(wrapper.get('thead').text()).toContain('publicSite.market.unitPrice')
    expect(rows[2].findAll('.offer-price .quote-value').map(node => node.text())).toEqual(['$2.00', '$4.00', '$0.00'])
    expect(rows[2].findAll('.offer-price .quote-label').map(node => node.text())).toEqual([
      'publicSite.market.appliedPrice', 'publicSite.market.appliedPrice',
    ])
    expect(rows[2].find('.quote-discounted-original').exists()).toBe(false)
  })

  it('identifies the per-second video tier used in market and detail summaries', async () => {
    const video = { ...group(1, 'openai', 'video-test'), video_rate_independent: true, video_rate_multiplier: 0.5 }
    const model = video.models[0]
    model.pricing = {
      billing_mode: 'video',
      input_price: null, output_price: null, cache_read_price: null, cache_write_price: null,
      image_input_price: null, image_output_price: null, per_request_price: 0.3,
      intervals: [{
        min_tokens: 0, max_tokens: null, tier_label: '720p',
        input_price: null, output_price: null, cache_read_price: null, cache_write_price: null,
        per_request_price: 0.2,
      }],
    }
    const wrapper = catalog()
    await wrapper.setProps({ response: { description: '', groups: [video] } })
    const offer = wrapper.get('.offer-unit')
    expect(offer.text()).toContain('$0.10')
    expect(offer.get('small').text()).toBe('availableChannels.pricing.unitPerSecond · 720p')

    await wrapper.get('[aria-label="publicSite.models.cardView"]').trigger('click')
    expect(wrapper.get('.market-metrics dt').text()).toContain('720p')
    expect(wrapper.get('.market-metrics dd').text()).toContain('availableChannels.pricing.unitPerSecond')
    expect(wrapper.get('.market-metrics dd .quote-discounted-original').text()).toBe('$0.20')
    expect(wrapper.get('.market-metrics dd .quote-value').text()).toBe('$0.10')

    const overview = mount(PlazaModelOverview, {
      props: { model, groups: [video] },
      global: { stubs: { PlazaGroupSection: true } },
    })
    expect(overview.get('.price-item dt').text()).toContain('720p')
    expect(overview.get('.price-item .quote-discounted-original').text()).toBe('$0.20')
    expect(overview.get('.price-item .quote-value').text()).toBe('$0.10')
    expect(overview.get('.price-item .price-unit').text()).toBe('availableChannels.pricing.unitPerSecond')
  })

  it('paginates group offers and resets to the first page after refining search', async () => {
    const wrapper = catalog()
    const largeGroup = group(1, 'openai', 'gpt-test')
    const model = largeGroup.models[0]
    largeGroup.models = Array.from({ length: 26 }, (_, i) => ({ ...model, name: `gpt-test-${i + 1}` }))
    await wrapper.setProps({ response: { description: '', groups: [largeGroup] } })
    expect(wrapper.findAll('.offer-detail')).toHaveLength(24)
    await wrapper.get('[aria-label="pagination.next"]').trigger('click')
    expect(wrapper.findAll('.offer-detail').map(node => node.text())).toEqual(['gpt-test-25', 'gpt-test-26'])
    await wrapper.get('input[type="search"]').setValue('test-1')
    expect(wrapper.findAll('.offer-detail')[0].text()).toBe('gpt-test-1')
    expect(wrapper.find('.catalog-pagination').exists()).toBe(false)
  })

  it('renders Save XX% badges for discounted offers only and preserves strikethrough and rates', async () => {
    const token: UserSupportedModelPricing = {
      billing_mode: 'token',
      input_price: 2e-6, output_price: 10e-6, cache_read_price: 0.2e-6, cache_write_price: null,
      image_input_price: null, image_output_price: null, per_request_price: null,
      intervals: [],
    }
    const discountedGroup = { ...group(1, 'anthropic', 'claude-sonnet-4-6'), rate_multiplier: 0.65 }
    discountedGroup.models[0].pricing = token
    const markupGroup = { ...group(2, 'anthropic', 'claude-sonnet-4-6'), rate_multiplier: 1.5 }
    markupGroup.models[0].pricing = token
    const parGroup = { ...group(3, 'anthropic', 'claude-sonnet-4-6'), rate_multiplier: 1 }
    parGroup.models[0].pricing = token

    const wrapper = catalog()
    await wrapper.setProps({ response: { description: '', groups: [discountedGroup, markupGroup, parGroup] } })

    const rows = wrapper.findAll('tbody tr')
    expect(rows).toHaveLength(3)
    expect(rows[0].findAll('[data-testid="quote-savings-badge"]').map(node => node.text())).toEqual([
      'Save 35%', 'Save 35%', 'Save 35%',
    ])
    expect(rows[0].findAll('.quote-discounted-original').map(node => node.text())).toEqual(['$2.00', '$10.00', '$0.20'])
    expect(rows[1].findAll('[data-testid="quote-savings-badge"]')).toHaveLength(0)
    expect(rows[2].findAll('[data-testid="quote-savings-badge"]')).toHaveLength(0)
  })

  it('renders inferred Model Capabilities strip inside PlazaModelDetail', async () => {
    const claudeGroup = group(1, 'anthropic', 'claude-sonnet-4-6')
    claudeGroup.models[0].pricing = {
      billing_mode: 'token',
      input_price: 3e-6, output_price: 15e-6, cache_read_price: 0.3e-6, cache_write_price: 3.75e-6,
      image_input_price: null, image_output_price: null, per_request_price: null,
      intervals: [],
    }
    const wrapper = catalog()
    await wrapper.setProps({ response: { description: '', groups: [claudeGroup] } })
    const showModal = Object.getOwnPropertyDescriptor(HTMLDialogElement.prototype, 'showModal')
    Object.defineProperty(HTMLDialogElement.prototype, 'showModal', { configurable: true, value: vi.fn() })
    try {
      await wrapper.get('.offer-detail').trigger('click')
      await vi.waitFor(() => {
        expect(wrapper.find('[data-testid="model-capabilities"]').exists()).toBe(true)
      })
      const strip = wrapper.get('[data-testid="model-capabilities"]')
      expect(strip.text()).toContain('Model Capabilities')
      expect(strip.find('[data-testid="model-capability-streaming"]').exists()).toBe(true)
      expect(strip.find('[data-testid="model-capability-toolCalling"]').exists()).toBe(true)
      expect(strip.find('[data-testid="model-capability-promptCaching"]').exists()).toBe(true)
      expect(strip.find('[data-testid="model-capability-vision"]').exists()).toBe(true)
      expect(strip.find('[data-testid="model-capability-reasoning"]').exists()).toBe(true)
    } finally {
      if (showModal) Object.defineProperty(HTMLDialogElement.prototype, 'showModal', showModal)
      else Reflect.deleteProperty(HTMLDialogElement.prototype, 'showModal')
    }
  })

  it('computes savings percentage and infers capabilities cleanly across billing modes', () => {
    expect(computeSavingsPercent(10, 6.5)).toBe(35)
    expect(computeSavingsPercent(10, 10)).toBeNull()
    expect(computeSavingsPercent(10, 12)).toBeNull()
    expect(computeSavingsPercent(0, 0)).toBeNull()
    expect(computeSavingsPercent(null, 5)).toBeNull()

    expect(inferModelCapabilities({
      name: 'gpt-image-1',
      platform: 'openai',
      pricing: {
        billing_mode: 'image',
        input_price: null, output_price: null, cache_read_price: null, cache_write_price: null,
        image_input_price: null, image_output_price: null, per_request_price: 0.04, intervals: [],
      },
      official_pricing: null,
    })).toEqual([])

    expect(inferModelCapabilities({
      name: 'custom-chat-v1',
      platform: 'openai',
      pricing: {
        billing_mode: 'token',
        input_price: 1e-6, output_price: 2e-6, cache_read_price: 0, cache_write_price: null,
        image_input_price: null, image_output_price: null, per_request_price: null, intervals: [],
      },
      official_pricing: null,
    })).toEqual(['streaming', 'toolCalling'])
  })

  it('renders crawlable /models/:modelId links in both table and card views', async () => {
    const wrapper = mount(PlazaCatalog, {
      props: {
        loading: false,
        response: {
          description: '',
          groups: [
            group(1, 'anthropic', 'claude-sonnet-4-6'),
            group(2, 'openai', 'openai/gpt-5.4'),
          ],
        },
      },
      global: {
        stubs: {
          RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' },
          PlazaModelPricingTable: true,
          PlazaGroupSection: true,
          PlatformIcon: true,
          Icon: true,
        },
      },
    })

    const tableLinks = wrapper.findAll('[data-testid="offer-model-link"]').map(node => node.attributes('href'))
    expect(tableLinks).toEqual(['/models/claude-sonnet-4-6', '/models/openai%2Fgpt-5.4'])

    await wrapper.get('[aria-label="publicSite.models.cardView"]').trigger('click')
    const cardLinks = wrapper.findAll('[data-testid="card-model-link"]').map(node => node.attributes('href'))
    expect(cardLinks).toEqual(['/models/claude-sonnet-4-6', '/models/openai%2Fgpt-5.4'])
  })

  it('reserves stable filter, totals, toolbar, and min-h-[560px] section.market-results skeletons while loading to prevent CLS', () => {
    const wrapper = mount(PlazaCatalog, {
      props: { loading: true, response: null },
      global: { stubs: { RouterLink: true, PlazaModelPricingTable: true, PlazaGroupSection: true, PlatformIcon: true, Icon: true } },
    })

    expect(wrapper.find('[data-testid="market-filters-skeleton"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="provider-nav-skeleton"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="catalog-totals-skeleton"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="catalog-toolbar-skeleton"]').exists()).toBe(true)

    const resultsSection = wrapper.get('section.market-results')
    expect(resultsSection.classes()).toContain('min-h-[560px]')

    const skeletonShell = resultsSection.get('[data-testid="market-results-skeleton"]')
    expect(skeletonShell.classes()).toContain('min-h-[560px]')
    expect(skeletonShell.findAll('.catalog-card-skeleton')).toHaveLength(6)
  })

  it('lazily parses and sanitizes Markdown pricing notes only when expanded', async () => {
    const wrapper = mount(PlazaCatalog, {
      props: {
        loading: false,
        response: {
          description: '**Discounted** rates<script>alert(1)</script>',
          groups: [group(1, 'openai', 'gpt-test')],
        },
      },
      global: { stubs: { RouterLink: true, PlazaModelPricingTable: true, PlazaGroupSection: true, PlatformIcon: true, Icon: true } },
    })

    const toggle = wrapper.get('.catalog-description button')
    expect(toggle.attributes('aria-expanded')).toBe('false')
    expect(wrapper.get('#market-description').html()).not.toContain('<strong>Discounted</strong>')

    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    await vi.waitFor(() => {
      expect(wrapper.get('#market-description').html()).toContain('<strong>Discounted</strong>')
    })
    const rendered = wrapper.get('#market-description').html()
    expect(rendered).toContain('<strong>Discounted</strong>')
    expect(rendered).not.toContain('<script')
  })

  it('lists each provider group as a separate section and exposes a group quick-filter bar in both table and card views', async () => {
    const gCheap = { ...group(7, 'deepseek', 'deepseek-v4.1-flash'), name: '特惠Deepseek', rate_multiplier: 0.2 }
    const gOfficial = { ...group(2, 'deepseek', 'deepseek-v4.1-flash'), name: 'DeepSeek Official API', rate_multiplier: 0.35 }
    gOfficial.models = [
      { name: 'deepseek-v4.1-flash', platform: 'deepseek', pricing: null, official_pricing: null },
      { name: 'deepseek-v4-pro', platform: 'deepseek', pricing: null, official_pricing: null },
    ]
    const gBackup = { ...group(10, 'deepseek', 'deepseek-v4.1-flash'), name: 'Deepseek管key渠道二', rate_multiplier: 0.45 }
    gBackup.models = [
      { name: 'deepseek-v4.1-flash', platform: 'deepseek', pricing: null, official_pricing: null },
      { name: 'deepseek-v4-pro', platform: 'deepseek', pricing: null, official_pricing: null },
    ]

    const wrapper = catalog()
    await wrapper.setProps({ response: { description: '', groups: [gBackup, gCheap, gOfficial] } })

    // Group quick-filter bar lists all 3 groups sorted by effective rate
    const groupNav = wrapper.get('[data-testid="group-navigation"]')
    const chips = groupNav.findAll('button')
    expect(chips).toHaveLength(4)
    expect(chips[1].text()).toContain('特惠Deepseek')
    expect(chips[1].text()).toContain('0.2x')
    expect(chips[2].text()).toContain('DeepSeek Official API')
    expect(chips[2].text()).toContain('0.35x')
    expect(chips[3].text()).toContain('Deepseek管key渠道二')
    expect(chips[3].text()).toContain('0.45x')

    // Table view renders 3 separate group sections in rate order
    const tableSections = wrapper.findAll('[data-testid="catalog-group-section"]')
    expect(tableSections).toHaveLength(3)
    expect(tableSections.map(s => s.get('.catalog-group-name').text())).toEqual([
      '特惠Deepseek',
      'DeepSeek Official API',
      'Deepseek管key渠道二',
    ])
    expect(tableSections[0].findAll('.offer-detail').map(n => n.text())).toEqual(['deepseek-v4.1-flash'])
    expect(tableSections[1].findAll('.offer-detail').map(n => n.text())).toEqual(['deepseek-v4.1-flash', 'deepseek-v4-pro'])
    expect(tableSections[2].findAll('.offer-detail').map(n => n.text())).toEqual(['deepseek-v4.1-flash', 'deepseek-v4-pro'])

    // Card view also keeps each group separate without swallowing duplicate model names across groups
    await wrapper.get('[aria-label="publicSite.models.cardView"]').trigger('click')
    const cardSections = wrapper.findAll('[data-testid="catalog-group-section"]')
    expect(cardSections).toHaveLength(3)
    expect(wrapper.findAll('.catalog-card h3')).toHaveLength(5)

    // Clicking a group quick-filter chip isolates that group and clicking again restores all
    await chips[2].trigger('click')
    expect(chips[2].attributes('aria-pressed')).toBe('true')
    expect(wrapper.findAll('[data-testid="catalog-group-section"]')).toHaveLength(1)
    expect(wrapper.get('[data-testid="catalog-group-section"] .catalog-group-name').text()).toBe('DeepSeek Official API')
    await chips[2].trigger('click')
    expect(wrapper.findAll('[data-testid="catalog-group-section"]')).toHaveLength(3)
  })

  it('keeps whole small groups intact on pagination boundaries without splitting them across pages', async () => {
    const g1 = { ...group(1, 'openai', 'gpt-1'), name: 'Alpha', rate_multiplier: 0.2 }
    g1.models = Array.from({ length: 22 }, (_, i) => ({ name: `gpt-${i + 1}`, platform: 'openai', pricing: null, official_pricing: null }))
    const g2 = { ...group(2, 'deepseek', 'ds-1'), name: 'Beta', rate_multiplier: 0.35 }
    g2.models = Array.from({ length: 4 }, (_, i) => ({ name: `ds-${i + 1}`, platform: 'deepseek', pricing: null, official_pricing: null }))

    const wrapper = catalog()
    await wrapper.setProps({ response: { description: '', groups: [g1, g2] } })

    // Page 1 shows all 22 models of Alpha without splitting Beta (22 + 4 > 24)
    expect(wrapper.findAll('[data-testid="catalog-group-section"]')).toHaveLength(1)
    expect(wrapper.get('.catalog-group-name').text()).toBe('Alpha')
    expect(wrapper.findAll('.offer-detail')).toHaveLength(22)

    // Page 2 shows all 4 models of Beta together
    await wrapper.get('[aria-label="pagination.next"]').trigger('click')
    expect(wrapper.findAll('[data-testid="catalog-group-section"]')).toHaveLength(1)
    expect(wrapper.get('.catalog-group-name').text()).toBe('Beta')
    expect(wrapper.findAll('.offer-detail')).toHaveLength(4)
  })
})

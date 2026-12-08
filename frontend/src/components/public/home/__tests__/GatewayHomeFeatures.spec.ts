import { describe, expect, it, vi } from 'vitest'
import { mount, RouterLinkStub } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { ref } from 'vue'
import GatewayHomeFeatures from '../GatewayHomeFeatures.vue'
import GatewayDashboardDemo from '../GatewayDashboardDemo.vue'
import { gatewayFeatureCopy } from '../gatewayFeatureCopy'
import { gatewayDemoCopy } from '../gatewayDemoCopy'
import type { ModelPlazaGroup } from '@/api/modelPlaza'
import zhTW from '@/i18n/locales/zh-TW'
import ja from '@/i18n/locales/ja'
import ko from '@/i18n/locales/ko'
import es from '@/i18n/locales/es'
import fr from '@/i18n/locales/fr'
import de from '@/i18n/locales/de'
import ptBR from '@/i18n/locales/pt-BR'

const activeLocale = ref('en')

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key,
      locale: activeLocale,
    }),
  }
})

const sampleGroups: ModelPlazaGroup[] = [
  {
    id: 1,
    name: 'DeepSeek Direct',
    description: '',
    platform: 'deepseek',
    subscription_type: 'standard',
    rate_multiplier: 0.5,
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
        name: 'deepseek-chat',
        platform: 'deepseek',
        pricing: {
          billing_mode: 'token',
          input_price: 0.3e-6,
          output_price: 1.2e-6,
          cache_read_price: null,
          cache_write_price: null,
          image_input_price: null,
          image_output_price: null,
          per_request_price: null,
          intervals: [],
        },
        official_pricing: null,
      },
    ],
  },
]

describe('GatewayHomeFeatures & GatewayDashboardDemo a11y, CLS, and i18n', () => {
  it('reserves #pricing section height with skeleton rows while pricingLoading is true to prevent Desktop CLS on #features', () => {
    activeLocale.value = 'en'
    const wrapper = mount(GatewayHomeFeatures, {
      props: {
        siteName: 'OpenMo',
        providers: [],
        groups: [],
        showModelPlaza: true,
        showMonitor: false,
        pricingLoading: true,
      },
      global: {
        stubs: { RouterLink: RouterLinkStub, PlatformIcon: true },
      },
    })

    expect(wrapper.find('#pricing').exists()).toBe(true)
    expect(wrapper.find('[data-testid="home-pricing-skeleton"]').exists()).toBe(true)
    expect(wrapper.findAll('[data-testid="home-pricing-skeleton"] tr')).toHaveLength(4)
  })

  it('uses WCAG AA contrast classes on LIVE MODEL PRICING eyebrow, struck prices, / 1M tokens, POST badges, and terminal chrome', () => {
    activeLocale.value = 'en'
    const features = mount(GatewayHomeFeatures, {
      props: {
        siteName: 'OpenMo',
        providers: [{ name: 'deepseek', count: 4 }],
        groups: sampleGroups,
        showModelPlaza: true,
        showMonitor: false,
        pricingLoading: false,
      },
      global: {
        stubs: { RouterLink: RouterLinkStub, PlatformIcon: true },
      },
    })

    expect(features.find('#pricing p').classes()).toContain('text-emerald-700')
    expect(features.find('#pricing p').classes()).not.toContain('text-emerald-600')
    const officialCell = features.findAll('#pricing tbody td')[2]
    expect(officialCell.classes()).toContain('text-zinc-600')
    expect(officialCell.classes()).toContain('dark:text-zinc-400')
    const perMillionSpan = features.findAll('#pricing tbody td')[3].findAll('span')[1]
    expect(perMillionSpan.classes()).toContain('text-zinc-600')
    expect(perMillionSpan.classes()).toContain('dark:text-zinc-400')
    const postBadges = features.findAll('.bento-chip b')
    expect(postBadges).toHaveLength(4)
    for (const badge of postBadges) {
      expect(badge.classes()).toContain('text-emerald-700')
      expect(badge.classes()).not.toContain('text-emerald-600')
    }

    const demo = mount(GatewayDashboardDemo, {
      props: {
        startPath: '/register',
        siteName: 'OpenMo',
      },
      global: {
        plugins: [createPinia()],
        stubs: { RouterLink: RouterLinkStub },
      },
    })
    expect(demo.html()).not.toContain('text-zinc-500 sm:inline')
    const commentLines = demo.findAll('code span').filter((el) => el.text().trimStart().startsWith('#'))
    expect(commentLines.length).toBeGreaterThanOrEqual(2)
    for (const line of commentLines) {
      expect(line.classes()).toContain('text-zinc-400')
      expect(line.classes()).not.toContain('text-zinc-500')
    }
  })

  it('renders localized Japanese Home bento tags, badges, and terminal comments without untranslated English labels', () => {
    activeLocale.value = 'ja'
    const features = mount(GatewayHomeFeatures, {
      props: {
        siteName: 'OpenMo',
        providers: [{ name: 'deepseek', count: 4 }],
        groups: sampleGroups,
        showModelPlaza: true,
        showMonitor: false,
      },
      global: {
        stubs: { RouterLink: RouterLinkStub, PlatformIcon: true },
      },
    })

    const text = features.text()
    for (const forbidden of [
      'UNIFIED API',
      'ZERO DATA RETENTION',
      'SPEND CONTROLS',
      'TEAM WORKSPACES',
      'LIVE TELEMETRY',
      'INSTANT RECEIPTS',
      '0 days stored',
      'Per-Call Ledger',
      '/ 1M tokens',
    ]) {
      expect(text).not.toContain(forbidden)
    }
    expect(text).toContain('01 / 統合 API')
    expect(text).toContain('ZDR · 保存日数 0 日')

    const demo = mount(GatewayDashboardDemo, {
      props: {
        startPath: '/register',
        siteName: 'OpenMo',
      },
      global: {
        plugins: [createPinia()],
        stubs: { RouterLink: RouterLinkStub },
      },
    })
    expect(demo.text()).toContain('# ゼロデータ保持で Claude Code を OpenMo に接続')

    // Verify all non-EN locales localized card tags and terminal comments
    for (const code of ['zh', 'zh-TW', 'ja', 'ko', 'es', 'fr', 'de', 'pt-BR'] as const) {
      expect(gatewayFeatureCopy[code].card1Tag).not.toBe('01 / UNIFIED API')
      expect(gatewayFeatureCopy[code].card3Tag).not.toBe('03 / SPEND CONTROLS')
      expect(gatewayFeatureCopy[code].card6Badge).not.toBe('1:1 USD · Per-Call Ledger')
      expect(gatewayDemoCopy[code].commentPoint).not.toContain('Point Claude Code')
    }
  })

  it('provides localized public footer and model plaza cross-namespace keys across all 7 additional locales', () => {
    const locales = { 'zh-TW': zhTW, ja, ko, es, fr, de, 'pt-BR': ptBR }
    for (const [code, bundle] of Object.entries(locales)) {
      expect(bundle.keys.title, `${code} keys.title`).toBeTruthy()
      expect(bundle.keys.title, `${code} keys.title not English`).not.toBe('API Keys')
      expect(bundle.planOps.tags.recommended, `${code} recommended`).toBeTruthy()
      expect(bundle.planOps.tags.popular, `${code} popular`).toBeTruthy()
      expect(bundle.planOps.tags.new, `${code} new`).toBeTruthy()
      expect(bundle.availableChannels.pricing.videoPrice, `${code} videoPrice`).toBeTruthy()
      expect(bundle.availableChannels.pricing.unitPerSecond, `${code} unitPerSecond`).toBeTruthy()
      expect(bundle.modelPlaza.table.copyModelId, `${code} copyModelId`).toContain('{model}')
      expect(bundle.admin.channels.form.defaultPrices, `${code} defaultPrices`).toBeTruthy()
    }
  })
})

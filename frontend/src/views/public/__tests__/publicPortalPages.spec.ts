import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { parseSupportContact } from '@/utils/supportContact'

const mocks = vi.hoisted(() => ({
  publicSettings: {
    site_name: 'Sub2API',
    site_logo: '',
    api_base_url: '',
    contact_info: '',
    doc_url: '',
    registration_enabled: false,
    payment_enabled: false,
    model_plaza_require_auth: false,
    login_agreement_documents: [],
  } as Record<string, any>,
  isAuthenticated: false,
  isAdmin: false,
  route: {
    path: '/status',
    fullPath: '/status',
    query: {} as Record<string, string>,
  },
  copyToClipboard: vi.fn().mockResolvedValue(true),
  fetchPublicSettings: vi.fn(),
  publicList: vi.fn().mockResolvedValue({ items: [] }),
  publicStatus: vi.fn(),
  getPublicGroups: vi.fn().mockResolvedValue({ groups: [] }),
  showSuccess: vi.fn(),
  showError: vi.fn(),
}))

vi.mock('@/api/channelMonitor', () => ({
  list: vi.fn().mockResolvedValue({ items: [] }),
  status: vi.fn(),
  publicList: mocks.publicList,
  publicStatus: mocks.publicStatus,
}))

vi.mock('@/api/modelPlaza', () => ({
  getPublicGroups: mocks.getPublicGroups,
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    cachedPublicSettings: mocks.publicSettings,
    publicSettingsLoaded: true,
    siteName: mocks.publicSettings.site_name,
    siteLogo: mocks.publicSettings.site_logo,
    docUrl: mocks.publicSettings.doc_url,
    backendModeEnabled: false,
    fetchPublicSettings: mocks.fetchPublicSettings,
    showSuccess: mocks.showSuccess,
    showError: mocks.showError,
  }),
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({
    isAuthenticated: mocks.isAuthenticated,
    isAdmin: mocks.isAdmin,
  }),
}))

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({
    copied: { value: false },
    copyToClipboard: mocks.copyToClipboard,
  }),
}))

vi.mock('@/utils/featureFlags', () => ({
  FeatureFlags: { modelPlaza: 'model_plaza', channelMonitor: 'channel_monitor' },
  isFeatureFlagEnabled: () => true,
  isChannelMonitorQuotaVisible: () => false,
}))

vi.mock('@/utils/publicSeo', () => ({
  indexablePublicQuery: () => true,
  writePageHead: vi.fn(),
}))

vi.mock('vue-router', () => ({
  RouterLink: {
    props: ['to'],
    template: '<a :href="typeof to === \'string\' ? to : to.path"><slot /></a>',
  },
  useRoute: () => mocks.route,
  useRouter: () => ({ push: vi.fn(), replace: vi.fn() }),
}))

vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({
    locale: { value: 'en' },
    t: (key: string, params?: Record<string, unknown>) =>
      `${key}${params ? ` ${Object.entries(params).map(([k, v]) => `${k}=${v}`).join(' ')}` : ''}`,
  }),
}))

import ServiceStatusView from '../ServiceStatusView.vue'
import SupportView from '../SupportView.vue'
import QuickstartView from '../QuickstartView.vue'
import WebsiteStatusLink from '@/components/user/monitor/WebsiteStatusLink.vue'

describe('parseSupportContact', () => {
  it('returns empty channels for blank input', () => {
    expect(parseSupportContact('   ')).toEqual({ raw: '', isDirectChannel: false, channels: [] })
  })

  it('recognizes direct email and safe URL', () => {
    const email = parseSupportContact('ui-qa@example.invalid')
    expect(email.isDirectChannel).toBe(true)
    expect(email.channels).toEqual([
      { type: 'email', label: 'ui-qa@example.invalid', href: 'mailto:ui-qa@example.invalid', copyValue: 'ui-qa@example.invalid' },
    ])

    const url = parseSupportContact('https://support.example.invalid/help')
    expect(url.isDirectChannel).toBe(true)
    expect(url.channels[0].href).toBe('https://support.example.invalid/help')
  })

  it('extracts safe channels from mixed multi-line notes and strips unsafe schemes', () => {
    const parsed = parseSupportContact(
      'Hours: 09:00-18:00\nEmail: ops@example.invalid.\nPortal: https://help.example.invalid/tickets!\nBad: javascript:alert(1) data:text/html,boom'
    )
    expect(parsed.isDirectChannel).toBe(false)
    expect(parsed.channels).toEqual([
      { type: 'email', label: 'ops@example.invalid', href: 'mailto:ops@example.invalid', copyValue: 'ops@example.invalid' },
      { type: 'url', label: 'https://help.example.invalid/tickets', href: 'https://help.example.invalid/tickets', copyValue: 'https://help.example.invalid/tickets' },
    ])
  })
})

describe('Public portal views & in-site status pill', () => {
  const originalFetch = globalThis.fetch

  beforeEach(() => {
    vi.clearAllMocks()
    mocks.isAuthenticated = false
    mocks.isAdmin = false
    mocks.route.query = {}
    mocks.publicSettings.api_base_url = ''
    mocks.publicSettings.contact_info = ''
    mocks.publicSettings.doc_url = ''
    mocks.publicSettings.registration_enabled = false
    mocks.publicSettings.payment_enabled = false
    delete mocks.publicSettings.status_page_url
    mocks.publicList.mockReset()
    mocks.publicList.mockResolvedValue({ items: [] })
    mocks.publicStatus.mockReset()
    mocks.getPublicGroups.mockReset()
    mocks.getPublicGroups.mockResolvedValue({ groups: [] })
  })

  afterEach(() => {
    globalThis.fetch = originalFetch
  })

  it('ServiceStatusView falls back from /ingress-ready 404 to standalone /api/v1/status ready', async () => {
    globalThis.fetch = vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input)
      if (url.endsWith('/ingress-ready')) {
        return new Response('Not Found', { status: 404, headers: { 'Content-Type': 'text/plain' } })
      }
      return new Response(JSON.stringify({ status: 'ready' }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      })
    }) as typeof fetch

    const wrapper = mount(ServiceStatusView, {
      global: { stubs: { PublicSiteHeader: true, PublicSiteFooter: true } },
    })
    await flushPromises()

    expect(wrapper.get('[data-testid="status-probe-target"]').text()).toContain('/api/v1/status')
    expect(wrapper.get('[data-testid="status-http-code"]').text()).toBe('200')
    expect(wrapper.get('[data-testid="status-scope-badge"]').text()).toContain('scopeBadges.nodeStatus')
    expect(wrapper.text()).toContain('states.readyNode.title')
    expect(wrapper.find('[data-testid="status-unobserved-card"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('ServiceStatusView recognizes HA ingress 503 unavailable strictly and renders configured external status URL', async () => {
    globalThis.fetch = vi.fn(async () => {
      return new Response('unavailable', { status: 503, headers: { 'Content-Type': 'text/plain' } })
    }) as typeof fetch
    mocks.publicSettings.status_page_url = 'https://status.example.invalid/live'

    const wrapper = mount(ServiceStatusView, {
      global: { stubs: { PublicSiteHeader: true, PublicSiteFooter: true } },
    })
    await flushPromises()

    expect(wrapper.get('[data-testid="status-probe-target"]').text()).toContain('/ingress-ready')
    expect(wrapper.get('[data-testid="status-http-code"]').text()).toBe('503')
    expect(wrapper.get('[data-testid="status-scope-badge"]').text()).toContain('scopeBadges.haIngress')
    expect(wrapper.text()).toContain('states.notReadyIngress.title')
    const externalMonitorLink = wrapper.get('[data-testid="status-external-monitor-link"]')
    expect(externalMonitorLink.attributes('href')).toBe('https://status.example.invalid/live')
    expect(externalMonitorLink.attributes('target')).toBe('_blank')
    expect(externalMonitorLink.attributes('rel')).toBe('noopener noreferrer')
    wrapper.unmount()
  })

  it('ServiceStatusView hides external monitor CTA when status_page_url is unset, empty, or unsafe', async () => {
    globalThis.fetch = vi.fn(async () => {
      return new Response(JSON.stringify({ status: 'ready' }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      })
    }) as typeof fetch

    const unsetWrapper = mount(ServiceStatusView, {
      global: { stubs: { PublicSiteHeader: true, PublicSiteFooter: true } },
    })
    await flushPromises()
    expect(unsetWrapper.find('[data-testid="status-external-monitor-link"]').exists()).toBe(false)
    unsetWrapper.unmount()

    mocks.publicSettings.status_page_url = ''
    const emptyWrapper = mount(ServiceStatusView, {
      global: { stubs: { PublicSiteHeader: true, PublicSiteFooter: true } },
    })
    await flushPromises()
    expect(emptyWrapper.find('[data-testid="status-external-monitor-link"]').exists()).toBe(false)
    emptyWrapper.unmount()

    mocks.publicSettings.status_page_url = 'javascript:alert(1)'
    const unsafeWrapper = mount(ServiceStatusView, {
      global: { stubs: { PublicSiteHeader: true, PublicSiteFooter: true } },
    })
    await flushPromises()
    expect(unsafeWrapper.find('[data-testid="status-external-monitor-link"]').exists()).toBe(false)
    unsafeWrapper.unmount()
  })

  it('ServiceStatusView renders live public channel monitors, rate badges, and opens public detail dialog', async () => {
    globalThis.fetch = vi.fn(async () => {
      return new Response(JSON.stringify({ status: 'ready' }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      })
    }) as typeof fetch

    mocks.publicList.mockResolvedValue({
      server_time: '2026-12-29T03:00:00Z',
      items: [
        {
          id: 11,
          name: 'DeepSeek Official API',
          provider: 'deepseek',
          group_name: 'DeepSeek Official API',
          primary_model: 'deepseek-v4.1-flash',
          primary_status: 'operational',
          primary_latency_ms: 820,
          primary_ping_latency_ms: 65,
          availability_7d: 99.6,
          extra_models: [],
          timeline: [
            { status: 'operational', latency_ms: 820, ping_latency_ms: 65, checked_at: '2026-12-29T02:55:00Z' },
          ],
        },
        {
          id: 12,
          name: '中国大模型',
          provider: 'openai',
          group_name: '中国大模型',
          primary_model: 'glm-5.4',
          primary_status: 'failed',
          primary_latency_ms: 4200,
          primary_ping_latency_ms: 120,
          availability_7d: 88.0,
          extra_models: [],
          timeline: [
            { status: 'failed', latency_ms: 4200, ping_latency_ms: 120, checked_at: '2026-12-29T02:55:00Z' },
          ],
        },
      ],
    })
    mocks.getPublicGroups.mockResolvedValue({
      groups: [
        { id: 2, name: 'DeepSeek Official API', rate_multiplier: 0.35 },
        { id: 12, name: '中国大模型', rate_multiplier: 0.25 },
      ],
    })
    mocks.publicStatus.mockResolvedValue({
      id: 12,
      name: '中国大模型',
      provider: 'openai',
      group_name: '中国大模型',
      models: [
        {
          model: 'glm-5.4',
          latest_status: 'failed',
          latest_latency_ms: 4200,
          availability_7d: 88.0,
          availability_15d: 92.5,
          availability_30d: 95.0,
          avg_latency_7d_ms: 1500,
        },
      ],
    })

    const wrapper = mount(ServiceStatusView, {
      global: {
        stubs: {
          PublicSiteHeader: true,
          PublicSiteFooter: true,
          BaseDialog: {
            props: ['show', 'title'],
            template: '<div v-if="show" data-testid="public-detail-dialog"><slot /></div>',
          },
        },
      },
    })
    await flushPromises()

    expect(wrapper.find('[data-testid="public-channel-status-section"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="status-summary-card"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="status-unobserved-card"]').exists()).toBe(false)
    expect(globalThis.fetch).not.toHaveBeenCalled()
    // Default sort on public /status puts issues first
    const rows = wrapper.findAll('[data-testid="monitor-row"]')
    expect(rows).toHaveLength(2)
    expect(rows[0].text()).toContain('中国大模型')
    expect(rows[0].text()).toContain('0.25x')
    expect(rows[1].text()).toContain('DeepSeek Official API')
    expect(rows[1].text()).toContain('0.35x')

    // Click row -> fetches public detail endpoint without auth
    await rows[0].trigger('click')
    await flushPromises()
    expect(mocks.publicStatus).toHaveBeenCalledWith(12)
    expect(wrapper.find('[data-testid="public-detail-dialog"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('SupportView renders honest empty contact state and prefills request_id from query', async () => {
    mocks.route.query = { request_id: 'client:req-123' }
    const wrapper = mount(SupportView, {
      global: { stubs: { PublicSiteHeader: true, PublicSiteFooter: true } },
    })
    await flushPromises()

    expect(wrapper.find('[data-testid="support-contact-empty"]').exists()).toBe(true)
    expect((wrapper.get('[data-testid="support-request-id-input"]').element as HTMLInputElement).value).toBe('client:req-123')
    expect(wrapper.get('[data-testid="support-summary-preview"]').text()).toContain('Request ID: client:req-123')
    wrapper.unmount()
  })

  it('SupportView renders extracted safe links and preserves verbatim note for mixed contact_info', async () => {
    mocks.publicSettings.contact_info = 'Support hours 9-18\nMail: help@example.invalid\nLink: https://docs.example.invalid/help\njavascript:alert(1)'
    const wrapper = mount(SupportView, {
      global: { stubs: { PublicSiteHeader: true, PublicSiteFooter: true } },
    })
    await flushPromises()

    expect(wrapper.find('a[href="mailto:help@example.invalid"]').exists()).toBe(true)
    expect(wrapper.find('a[href="https://docs.example.invalid/help"]').exists()).toBe(true)
    expect(wrapper.find('a[href^="javascript:"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="support-contact-info"]').text()).toContain('Support hours 9-18')
    wrapper.unmount()
  })

  it('QuickstartView normalizes api_base_url without duplicating /v1 and switches protocols', async () => {
    mocks.publicSettings.api_base_url = 'https://api.example.invalid/v1/'
    const wrapper = mount(QuickstartView, {
      global: { stubs: { PublicSiteHeader: true, PublicSiteFooter: true } },
    })
    await flushPromises()

    expect(wrapper.text()).toContain('https://api.example.invalid/v1/chat/completions')
    expect(wrapper.text()).not.toContain('/v1/v1')
    expect(wrapper.text()).toContain('registrationDisabledBadge')
    expect(wrapper.text()).toContain('paymentDisabledBadge')

    await wrapper.get('[data-testid="quickstart-tab-anthropic"]').trigger('click')
    expect(wrapper.text()).toContain('https://api.example.invalid/v1/messages')
    expect(wrapper.text()).toContain('anthropic-version')
    wrapper.unmount()
  })

  it('QuickstartView renders all 6 mainstream AI coding tool setup tabs with Base URL and local API key preview', async () => {
    mocks.publicSettings.api_base_url = 'https://gateway.example.invalid/v1/'
    const wrapper = mount(QuickstartView, {
      global: { stubs: { PublicSiteHeader: true, PublicSiteFooter: true } },
    })
    await flushPromises()

    const guides = wrapper.get('[data-testid="quickstart-tool-guides"]')
    for (const id of ['claude-code', 'codex-cli', 'cursor', 'cline-roo', 'opencode', 'sdk']) {
      expect(guides.find(`[data-testid="quickstart-tool-tab-${id}"]`).exists()).toBe(true)
    }

    // All 6 coding tool guides render visible headings & descriptions in initial DOM for crawlability
    const overview = guides.get('[data-testid="quickstart-tool-overview"]')
    expect(overview.findAll('h3').map(node => node.text().trim())).toEqual([
      'Claude Code',
      'Codex CLI',
      'Cursor',
      'Cline / Roo Code',
      'OpenCode',
      'OpenAI / Anthropic SDK',
    ])
    for (const id of ['claude-code', 'codex-cli', 'cursor', 'cline-roo', 'opencode', 'sdk']) {
      const card = overview.get(`[data-testid="quickstart-tool-card-${id}"]`)
      expect(card.findAll('p').every(p => p.text().trim().length > 0)).toBe(true)
    }

    // Default tab: Claude Code uses root URL without /v1
    expect(guides.text()).toContain('ANTHROPIC_BASE_URL="https://gateway.example.invalid"')
    expect(guides.text()).not.toContain('/v1/v1')

    // Local preview key substitutes into snippets
    await guides.get('[data-testid="quickstart-preview-key-input"]').setValue('sk-live-preview-123')
    expect(guides.text()).toContain('ANTHROPIC_AUTH_TOKEN="sk-live-preview-123"')

    // Codex CLI tab
    await guides.get('[data-testid="quickstart-tool-tab-codex-cli"]').trigger('click')
    expect(guides.text()).toContain('base_url = "https://gateway.example.invalid/v1"')
    expect(guides.text()).toContain('export SUB2API_API_KEY="sk-live-preview-123"')

    // Cursor tab
    await guides.get('[data-testid="quickstart-tool-tab-cursor"]').trigger('click')
    expect(guides.text()).toContain('Override OpenAI Base URL: https://gateway.example.invalid/v1')
    expect(guides.text()).toContain('OpenAI API Key: sk-live-preview-123')

    // Cline / Roo Code tab
    await guides.get('[data-testid="quickstart-tool-tab-cline-roo"]').trigger('click')
    expect(guides.text()).toContain('API Provider: OpenAI Compatible')
    expect(guides.text()).toContain('Base URL: https://gateway.example.invalid/v1')

    // OpenCode tab
    await guides.get('[data-testid="quickstart-tool-tab-opencode"]').trigger('click')
    expect(guides.text()).toContain('"baseURL": "https://gateway.example.invalid/v1"')
    expect(guides.text()).toContain('"apiKey": "sk-live-preview-123"')

    // OpenAI / Anthropic SDK tab with Python and Node toggle
    await guides.get('[data-testid="quickstart-tool-tab-sdk"]').trigger('click')
    expect(guides.text()).toContain('from openai import OpenAI')
    expect(guides.text()).toContain('base_url="https://gateway.example.invalid/v1"')
    expect(guides.text()).toContain('base_url="https://gateway.example.invalid"')

    await guides.get('[data-testid="quickstart-sdk-lang-node"]').trigger('click')
    expect(guides.text()).toContain('import OpenAI from "openai"')
    expect(guides.text()).toContain('import Anthropic from "@anthropic-ai/sdk"')

    // Copy snippet button works
    await guides.get('[data-testid="quickstart-tool-copy-sdk-openai-node"]').trigger('click')
    expect(mocks.copyToClipboard).toHaveBeenCalledWith(expect.stringContaining('sk-live-preview-123'))

    // Internal cross-links to setup blog guides and /docs directory
    const crosslinks = wrapper.get('[data-testid="quickstart-guides-crosslinks"]')
    expect(crosslinks.get('[data-testid="quickstart-link-claude-code-guide"]').attributes('href')).toBe('/blog/reduce-claude-code-api-cost-guide')
    expect(crosslinks.get('[data-testid="quickstart-link-coding-tools-guide"]').attributes('href')).toBe('/blog/cursor-cline-codex-cli-unified-api-setup')
    expect(crosslinks.get('[data-testid="quickstart-link-docs-index"]').attributes('href')).toBe('/docs')
    wrapper.unmount()
  })

  it('WebsiteStatusLink links to in-site /status and probes real local readiness', async () => {
    globalThis.fetch = vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input)
      if (url.endsWith('/ingress-ready')) return new Response('', { status: 404 })
      return new Response(JSON.stringify({ status: 'ready' }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      })
    }) as typeof fetch

    const wrapper = mount(WebsiteStatusLink, {
      props: { live: true },
      global: {
        stubs: {
          RouterLink: {
            props: ['to'],
            template: '<a :href="typeof to === \'string\' ? to : to.path"><slot /></a>',
          },
        },
      },
    })
    await flushPromises()

    const link = wrapper.get('a')
    expect(link.attributes('href')).toBe('/status')
    expect(link.attributes('href')).not.toContain('weilai.chat')
    expect(link.text()).toContain('publicPortal.status.states.ready.badge')
    wrapper.unmount()
  })
})

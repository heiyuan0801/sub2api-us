import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import PlaygroundView from '../PlaygroundView.vue'
import type { ApiKey } from '@/types'
import type { ModelPlazaResponse } from '@/api/modelPlaza'

const { listKeys, getModelPlazaMock, copyToClipboardMock, apiClientGetMock, authUserState } = vi.hoisted(() => ({
  listKeys: vi.fn(),
  getModelPlazaMock: vi.fn(),
  copyToClipboardMock: vi.fn().mockResolvedValue(true),
  apiClientGetMock: vi.fn(),
  authUserState: { balance: 10 as number },
}))

vi.mock('pinia', async (importOriginal) => ({
  ...await importOriginal<typeof import('pinia')>(),
  getActivePinia: () => ({}),
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({
    get user() {
      return { id: 1, balance: authUserState.balance }
    },
  }),
}))

vi.mock('@/api/client', () => ({
  apiClient: {
    get: apiClientGetMock,
  },
}))

vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({
    t: (key: string) => key,
    locale: { value: 'en' },
  }),
}))

vi.mock('@/api', () => ({
  keysAPI: {
    list: listKeys,
  },
}))

vi.mock('@/api/modelPlaza', () => ({
  getModelPlaza: getModelPlazaMock,
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    cachedPublicSettings: { api_base_url: 'https://gateway.example.invalid' },
    apiBaseUrl: 'https://gateway.example.invalid',
  }),
}))

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({
    copyToClipboard: copyToClipboardMock,
  }),
}))

const AppLayoutStub = { template: '<div><slot /></div>' }
const RouterLinkStub = {
  props: ['to'],
  template: '<a :href="typeof to === \'string\' ? to : to.path"><slot /></a>',
}

function makeKey(overrides: Partial<ApiKey> = {}): ApiKey {
  return {
    id: 10,
    user_id: 1,
    key: 'sk-live-playground-secret',
    name: 'Primary Key',
    group_id: 2,
    group: {
      id: 2,
      name: 'OpenAI Discount',
      description: '',
      platform: 'openai',
      rate_multiplier: 0.6,
      is_exclusive: false,
      status: 'active',
      subscription_type: 'standard',
      daily_limit_usd: null,
      weekly_limit_usd: null,
      monthly_limit_usd: null,
      image_price_1k: null,
      image_price_2k: null,
      image_price_4k: null,
      claude_code_only: false,
      fallback_group_id: null,
      created_at: '2026-01-01T00:00:00Z',
      updated_at: '2026-01-01T00:00:00Z',
    },
    status: 'active',
    ip_whitelist: [],
    ip_blacklist: [],
    last_used_at: null,
    last_used_ip: null,
    quota: 0,
    quota_used: 0,
    expires_at: null,
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    current_concurrency: 0,
    rate_limit_5h: 0,
    rate_limit_1d: 0,
    rate_limit_7d: 0,
    usage_5h: 0,
    usage_1d: 0,
    usage_7d: 0,
    window_5h_start: null,
    window_1d_start: null,
    window_7d_start: null,
    reset_5h_at: null,
    reset_1d_at: null,
    reset_7d_at: null,
    ...overrides,
  }
}

const plazaFixture: ModelPlazaResponse = {
  description: '',
  groups: [
    {
      id: 2,
      name: 'OpenAI Discount',
      description: '',
      platform: 'openai',
      subscription_type: 'standard',
      rate_multiplier: 0.6,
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
          name: 'gpt-4o',
          platform: 'openai',
          pricing: {
            billing_mode: 'token',
            input_price: 2.5e-6,
            output_price: 10e-6,
            cache_read_price: 1.25e-6,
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
  ],
}

function createSseStream(chunks: string[]): ReadableStream<Uint8Array> {
  const encoder = new TextEncoder()
  return new ReadableStream<Uint8Array>({
    start(controller) {
      for (const chunk of chunks) {
        controller.enqueue(encoder.encode(chunk))
      }
      controller.close()
    },
  })
}

describe('PlaygroundView', () => {
  const originalFetch = globalThis.fetch

  beforeEach(() => {
    vi.clearAllMocks()
    authUserState.balance = 10
    listKeys.mockResolvedValue({ items: [makeKey()], total: 1, page: 1, page_size: 100, pages: 1 })
    getModelPlazaMock.mockResolvedValue(plazaFixture)
    apiClientGetMock.mockResolvedValue({ data: { enabled: false, remaining_claimable: 0 } })
  })

  afterEach(() => {
    globalThis.fetch = originalFetch
  })

  it('shows empty-state link to /keys when user has no active API keys', async () => {
    listKeys.mockResolvedValue({ items: [], total: 0, page: 1, page_size: 100, pages: 0 })
    const wrapper = mount(PlaygroundView, {
      global: { stubs: { AppLayout: AppLayoutStub, RouterLink: RouterLinkStub } },
    })
    await flushPromises()

    expect(wrapper.find('[data-testid="playground-no-keys"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="playground-go-keys"]').attributes('href')).toBe('/keys')
    wrapper.unmount()
  })

  it('streams OpenAI SSE completions directly, updates TTFT/TPS/cost telemetry, and copies cURL/Claude env', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response(
        createSseStream([
          'data: {"choices":[{"delta":{"content":"Hello "}}]}\n\n',
          'data: {"choices":[{"delta":{"content":"world!"}}],"usage":{"prompt_tokens":100,"completion_tokens":50}}\n\n',
          'data: [DONE]\n\n',
        ]),
        { status: 200, headers: { 'Content-Type': 'text/event-stream' } },
      ),
    )
    globalThis.fetch = fetchMock as typeof fetch

    const wrapper = mount(PlaygroundView, {
      global: { stubs: { AppLayout: AppLayoutStub, RouterLink: RouterLinkStub } },
    })
    await flushPromises()

    expect(wrapper.get('[data-testid="playground-model-save-badge"]').text()).toBe('Save 40%')

    await wrapper.get('[data-testid="playground-user-prompt"]').setValue('Say hello')
    await wrapper.get('[data-testid="playground-send-btn"]').trigger('click')
    await flushPromises()

    expect(fetchMock).toHaveBeenCalledTimes(1)
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toContain('/v1/chat/completions')
    expect(url).not.toContain('sk-live-playground-secret')
    expect((init.headers as Record<string, string>).Authorization).toBe('Bearer sk-live-playground-secret')

    expect(wrapper.get('[data-testid="playground-response-output"]').text()).toBe('Hello world!')
    expect(wrapper.get('[data-testid="playground-status-badge"]').text()).toBe('Completed')
    expect(wrapper.get('[data-testid="telemetry-tokens"]').text()).toBe('100 / 50')
    expect(wrapper.get('[data-testid="telemetry-saved-percent"]').text()).toBe('Save 40%')
    expect(wrapper.get('[data-testid="telemetry-ttft"]').text()).toContain('ms')
    expect(wrapper.get('[data-testid="telemetry-tps"]').text()).toContain('tok/s')

    // Copy as cURL
    await wrapper.get('[data-testid="playground-copy-curl"]').trigger('click')
    expect(copyToClipboardMock).toHaveBeenCalledWith(expect.stringContaining('https://gateway.example.invalid/v1/chat/completions'))
    expect(copyToClipboardMock).toHaveBeenCalledWith(expect.stringContaining('sk-live-playground-secret'))

    // Copy Claude Code env
    await wrapper.get('[data-testid="playground-copy-claude-env"]').trigger('click')
    expect(copyToClipboardMock).toHaveBeenCalledWith(expect.stringContaining("ANTHROPIC_BASE_URL='https://gateway.example.invalid'"))
    expect(copyToClipboardMock).toHaveBeenCalledWith(expect.stringContaining("ANTHROPIC_AUTH_TOKEN='sk-live-playground-secret'"))
    wrapper.unmount()
  })

  it('safely shell-escapes single quotes and metacharacters in copied cURL and Claude Code env commands', async () => {
    const wrapper = mount(PlaygroundView, {
      global: { stubs: { AppLayout: AppLayoutStub, RouterLink: RouterLinkStub } },
    })
    await flushPromises()

    await wrapper.get('[data-testid="playground-custom-model"]').setValue('claude-"$(whoami)"\'`id`')
    await wrapper.get('[data-testid="playground-user-prompt"]').setValue("What's $(id) & don't break")

    await wrapper.get('[data-testid="playground-copy-curl"]').trigger('click')
    const copiedCurl = copyToClipboardMock.mock.calls.at(-1)?.[0] as string
    expect(copiedCurl).toContain("What'\\''s $(id) & don'\\''t break")

    await wrapper.get('[data-testid="playground-copy-claude-env"]').trigger('click')
    const copiedEnv = copyToClipboardMock.mock.calls.at(-1)?.[0] as string
    expect(copiedEnv).toContain("export ANTHROPIC_MODEL='claude-\"$(whoami)\"'\\''`id`'")
    wrapper.unmount()
  })

  it('streams Anthropic /v1/messages SSE events with x-api-key and anthropic-version headers', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response(
        createSseStream([
          'event: message_start\ndata: {"type":"message_start","message":{"usage":{"input_tokens":80,"output_tokens":0}}}\n\n',
          'event: content_block_delta\ndata: {"type":"content_block_delta","delta":{"type":"text_delta","text":"Hi from Claude"}}\n\n',
          'event: message_delta\ndata: {"type":"message_delta","usage":{"output_tokens":20}}\n\n',
        ]),
        { status: 200, headers: { 'Content-Type': 'text/event-stream' } },
      ),
    )
    globalThis.fetch = fetchMock as typeof fetch

    const wrapper = mount(PlaygroundView, {
      global: { stubs: { AppLayout: AppLayoutStub, RouterLink: RouterLinkStub } },
    })
    await flushPromises()

    await wrapper.get('[data-testid="playground-protocol-anthropic"]').trigger('click')
    await wrapper.get('[data-testid="playground-user-prompt"]').setValue('Test Anthropic')
    await wrapper.get('[data-testid="playground-send-btn"]').trigger('click')
    await flushPromises()

    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toContain('/v1/messages')
    expect((init.headers as Record<string, string>)['x-api-key']).toBe('sk-live-playground-secret')
    expect((init.headers as Record<string, string>)['anthropic-version']).toBe('2023-06-01')
    expect(wrapper.get('[data-testid="playground-response-output"]').text()).toBe('Hi from Claude')
    expect(wrapper.get('[data-testid="telemetry-tokens"]').text()).toBe('80 / 20')
    wrapper.unmount()
  })

  it('shows trial credit discovery banner when balance <= 0 and remaining_claimable > 0', async () => {
    authUserState.balance = 0
    apiClientGetMock.mockResolvedValueOnce({
      data: {
        enabled: true,
        signup_amount: 0,
        oauth_bind_amount: 1,
        oauth_providers: ['google', 'github'],
        max_per_user: 1,
        signup_claimed: false,
        oauth_bind_claimed: false,
        total_claimed: 0,
        remaining_claimable: 1,
      },
    })

    const wrapper = mount(PlaygroundView, {
      global: { stubs: { AppLayout: AppLayoutStub, RouterLink: RouterLinkStub } },
    })
    await flushPromises()

    const banner = wrapper.get('[data-testid="playground-trial-credit-banner"]')
    expect(banner.text()).toContain('$1.00')
    expect(banner.text()).toContain('Google / GitHub')
    expect(wrapper.get('[data-testid="playground-trial-profile-link"]').attributes('href')).toBe('/profile')
    expect(wrapper.get('[data-testid="playground-trial-purchase-link"]').attributes('href')).toBe('/purchase')
    wrapper.unmount()

    // Hidden when balance > 0
    authUserState.balance = 5
    apiClientGetMock.mockResolvedValueOnce({
      data: {
        enabled: true,
        signup_amount: 0,
        oauth_bind_amount: 1,
        oauth_providers: ['google'],
        max_per_user: 1,
        signup_claimed: false,
        oauth_bind_claimed: false,
        total_claimed: 0,
        remaining_claimable: 1,
      },
    })
    const wrapperFunded = mount(PlaygroundView, {
      global: { stubs: { AppLayout: AppLayoutStub, RouterLink: RouterLinkStub } },
    })
    await flushPromises()
    expect(wrapperFunded.find('[data-testid="playground-trial-credit-banner"]').exists()).toBe(false)
    wrapperFunded.unmount()
  })
})

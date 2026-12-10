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
  getPublicGroups: vi.fn().mockResolvedValue({ groups: [] }),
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

const TINY_PNG_B64 = 'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII='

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
        {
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

function makeModelsResponse(ids: string[]): Response {
  return new Response(
    JSON.stringify({
      object: 'list',
      data: ids.map(id => ({ id, object: 'model' })),
    }),
    { status: 200, headers: { 'Content-Type': 'application/json' } },
  )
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

  it('dynamically fetches GET /v1/models with header-only Bearer auth, merges plaza pricing, and falls back gracefully on failure', async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input)
      if (url.includes('/v1/models')) {
        return makeModelsResponse(['gpt-4o', 'gpt-image-1', 'claude-sonnet-4-6'])
      }
      return new Response('{}', { status: 200 })
    })
    globalThis.fetch = fetchMock as typeof fetch

    const wrapper = mount(PlaygroundView, {
      global: { stubs: { AppLayout: AppLayoutStub, RouterLink: RouterLinkStub } },
    })
    await flushPromises()

    expect(fetchMock).toHaveBeenCalledTimes(1)
    const [modelsUrl, modelsInit] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(modelsUrl).toContain('/v1/models')
    expect(modelsUrl).not.toContain('sk-live-playground-secret')
    expect((modelsInit.headers as Record<string, string>).Authorization).toBe('Bearer sk-live-playground-secret')

    // Select gpt-4o (or verify Save 40% badge when gpt-4o is selected)
    await wrapper.get('[data-testid="playground-model-select"]').setValue('gpt-4o')
    expect(wrapper.get('[data-testid="playground-model-save-badge"]').text()).toBe('Save 40%')
    expect(wrapper.get('[data-testid="playground-models-status"]').text()).toContain('3')

    // Simulate /v1/models failure on refresh -> graceful fallback to Model Plaza
    fetchMock.mockResolvedValueOnce(new Response('upstream error', { status: 502 }))
    await wrapper.get('[data-testid="playground-refresh-models"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="playground-models-status"]').text()).toContain('Model Plaza')
    expect(wrapper.find('[data-testid="playground-model-select"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('supports multi-turn OpenAI SSE streaming chat with reasoning, telemetry, and View Code modal', async () => {
    let chatCallCount = 0
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input)
      if (url.includes('/v1/models')) {
        return makeModelsResponse(['gpt-4o', 'gpt-image-1'])
      }
      chatCallCount++
      if (chatCallCount === 1) {
        return new Response(
          createSseStream([
            'data: {"choices":[{"delta":{"reasoning_content":"Checking greeting..."}}]}\n\n',
            'data: {"choices":[{"delta":{"content":"Hello "}}]}\n\n',
            'data: {"choices":[{"delta":{"content":"**world!**"}}],"usage":{"prompt_tokens":100,"completion_tokens":50}}\n\n',
            'data: [DONE]\n\n',
          ]),
          { status: 200, headers: { 'Content-Type': 'text/event-stream' } },
        )
      }
      return new Response(
        createSseStream([
          'data: {"choices":[{"delta":{"content":"Second turn answer."}}],"usage":{"prompt_tokens":180,"completion_tokens":40}}\n\n',
          'data: [DONE]\n\n',
        ]),
        { status: 200, headers: { 'Content-Type': 'text/event-stream' } },
      )
    })
    globalThis.fetch = fetchMock as typeof fetch

    const wrapper = mount(PlaygroundView, {
      global: { stubs: { AppLayout: AppLayoutStub, RouterLink: RouterLinkStub } },
    })
    await flushPromises()

    // Turn 1
    await wrapper.get('[data-testid="playground-system-prompt"]').setValue('Be concise.')
    await wrapper.get('[data-testid="playground-user-prompt"]').setValue('Say hello')
    await wrapper.get('[data-testid="playground-send-btn"]').trigger('click')
    await flushPromises()

    const chatCalls = fetchMock.mock.calls.filter(([u]) => String(u).includes('/v1/chat/completions'))
    expect(chatCalls.length).toBe(1)
    const [url1, init1] = chatCalls[0] as [string, RequestInit]
    expect(url1).not.toContain('sk-live-playground-secret')
    expect((init1.headers as Record<string, string>).Authorization).toBe('Bearer sk-live-playground-secret')

    expect(wrapper.get('[data-testid="playground-assistant-markdown"]').html()).toContain('<strong>world!</strong>')
    expect(wrapper.find('[data-testid="playground-thinking-block"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="playground-status-badge"]').text()).toBe('Completed')
    expect(wrapper.get('[data-testid="telemetry-tokens"]').text()).toBe('100 / 50')
    expect(wrapper.get('[data-testid="telemetry-saved-percent"]').text()).toBe('Save 40%')

    // Turn 2 sends full multi-turn history
    await wrapper.get('[data-testid="playground-user-prompt"]').setValue('Follow up')
    await wrapper.get('[data-testid="playground-send-btn"]').trigger('click')
    await flushPromises()

    const chatCallsAfter = fetchMock.mock.calls.filter(([u]) => String(u).includes('/v1/chat/completions'))
    expect(chatCallsAfter.length).toBe(2)
    const body2 = JSON.parse(String(chatCallsAfter[1][1]?.body)) as { messages: Array<{ role: string; content: string }> }
    expect(body2.messages.map(m => m.role)).toEqual(['system', 'user', 'assistant', 'user'])
    expect(body2.messages[1].content).toBe('Say hello')
    expect(body2.messages[2].content).toBe('Hello **world!**')
    expect(body2.messages[3].content).toBe('Follow up')

    // Open View Code modal and verify POSIX single-quote escaping
    await wrapper.get('[data-testid="playground-custom-model"]').setValue('claude-"$(whoami)"\'`id`')
    await wrapper.get('[data-testid="playground-user-prompt"]').setValue("What's $(id) & don't break")
    await wrapper.get('[data-testid="playground-view-code-btn"]').trigger('click')
    expect(wrapper.find('[data-testid="playground-code-modal"]').exists()).toBe(true)

    await wrapper.get('[data-testid="code-modal-copy"]').trigger('click')
    const copiedCurl = copyToClipboardMock.mock.calls.at(-1)?.[0] as string
    expect(copiedCurl).toContain("What'\\''s $(id) & don'\\''t break")

    await wrapper.get('[data-testid="code-tab-claude"]').trigger('click')
    await wrapper.get('[data-testid="code-modal-copy"]').trigger('click')
    const copiedEnv = copyToClipboardMock.mock.calls.at(-1)?.[0] as string
    expect(copiedEnv).toContain("export ANTHROPIC_MODEL='claude-\"$(whoami)\"'\\''`id`'")
    await wrapper.get('[data-testid="playground-code-modal-close"]').trigger('click')

    // Reset custom model so auto-protocol targets OpenAI gpt-4o, then regenerate last assistant turn
    await wrapper.get('[data-testid="playground-custom-model"]').setValue('')
    await wrapper.get('[data-testid="message-regenerate-btn"]').trigger('click')
    await flushPromises()
    const chatCallsAfterRegen = fetchMock.mock.calls.filter(([u]) => String(u).includes('/v1/chat/completions'))
    expect(chatCallsAfterRegen.length).toBe(3)
    wrapper.unmount()
  })

  it('aborts stale /v1/models fetch when switching API keys', async () => {
    const key1 = makeKey({ id: 10, name: 'Key One', key: 'sk-key-one' })
    const key2 = makeKey({ id: 11, name: 'Key Two', key: 'sk-key-two' })
    listKeys.mockResolvedValue({ items: [key1, key2], total: 2, page: 1, page_size: 100, pages: 1 })

    let firstSignal: AbortSignal | undefined
    const fetchMock = vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
      const auth = (init?.headers as Record<string, string> | undefined)?.Authorization
      if (auth === 'Bearer sk-key-one') {
        firstSignal = init?.signal ?? undefined
        return new Promise<Response>(() => {
          // Intentionally pending to test abort on key switch
        })
      }
      return Promise.resolve(makeModelsResponse(['claude-sonnet-4-6']))
    })
    globalThis.fetch = fetchMock as typeof fetch

    const wrapper = mount(PlaygroundView, {
      global: { stubs: { AppLayout: AppLayoutStub, RouterLink: RouterLinkStub } },
    })
    await flushPromises()
    expect(firstSignal?.aborted).toBe(false)

    await wrapper.get('[data-testid="playground-key-select"]').setValue(11)
    await flushPromises()

    expect(firstSignal?.aborted).toBe(true)
    expect((wrapper.get('[data-testid="playground-model-select"]').element as HTMLSelectElement).value).toBe('claude-sonnet-4-6')
    wrapper.unmount()
  })

  it('keeps chat status idle (not Stopped) when Clear Chat is clicked mid-stream', async () => {
    const fetchMock = vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input)
      if (url.includes('/v1/models')) {
        return Promise.resolve(makeModelsResponse(['gpt-4o']))
      }
      return new Promise<Response>((_resolve, reject) => {
        init?.signal?.addEventListener('abort', () => {
          reject(new DOMException('The operation was aborted.', 'AbortError'))
        })
      })
    })
    globalThis.fetch = fetchMock as typeof fetch

    const wrapper = mount(PlaygroundView, {
      global: { stubs: { AppLayout: AppLayoutStub, RouterLink: RouterLinkStub } },
    })
    await flushPromises()

    await wrapper.get('[data-testid="playground-user-prompt"]').setValue('Stream something')
    await wrapper.get('[data-testid="playground-send-btn"]').trigger('click')
    await flushPromises()

    expect(wrapper.get('[data-testid="playground-status-badge"]').text()).toBe('Streaming')

    await wrapper.get('[data-testid="playground-clear-btn"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-testid="playground-status-badge"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="playground-chat-empty"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('streams Anthropic /v1/messages SSE events with x-api-key, anthropic-version, and thinking blocks', async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input)
      if (url.includes('/v1/models')) {
        return makeModelsResponse(['claude-sonnet-4-6'])
      }
      return new Response(
        createSseStream([
          'event: message_start\ndata: {"type":"message_start","message":{"usage":{"input_tokens":80,"output_tokens":0}}}\n\n',
          'event: content_block_delta\ndata: {"type":"content_block_delta","delta":{"type":"thinking_delta","thinking":"Planning answer..."}}\n\n',
          'event: content_block_delta\ndata: {"type":"content_block_delta","delta":{"type":"text_delta","text":"Hi from Claude"}}\n\n',
          'event: message_delta\ndata: {"type":"message_delta","usage":{"output_tokens":20}}\n\n',
        ]),
        { status: 200, headers: { 'Content-Type': 'text/event-stream' } },
      )
    })
    globalThis.fetch = fetchMock as typeof fetch

    const wrapper = mount(PlaygroundView, {
      global: { stubs: { AppLayout: AppLayoutStub, RouterLink: RouterLinkStub } },
    })
    await flushPromises()

    await wrapper.get('[data-testid="playground-protocol-anthropic"]').trigger('click')
    await wrapper.get('[data-testid="playground-user-prompt"]').setValue('Test Anthropic')
    await wrapper.get('[data-testid="playground-send-btn"]').trigger('click')
    await flushPromises()

    const msgCall = fetchMock.mock.calls.find(([u]) => String(u).includes('/v1/messages'))
    expect(msgCall).toBeTruthy()
    const [, init] = msgCall as [string, RequestInit]
    expect((init.headers as Record<string, string>)['x-api-key']).toBe('sk-live-playground-secret')
    expect((init.headers as Record<string, string>)['anthropic-version']).toBe('2023-06-01')
    expect(wrapper.get('[data-testid="playground-assistant-markdown"]').text()).toContain('Hi from Claude')
    expect(wrapper.find('[data-testid="playground-thinking-block"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="telemetry-tokens"]').text()).toBe('80 / 20')
    wrapper.unmount()
  })

  it('switches to Image Generation mode, auto-selects image model, calls /v1/images/generations, and supports Chat-to-Image', async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input)
      if (url.includes('/v1/models')) {
        return makeModelsResponse(['gpt-4o', 'gpt-image-1'])
      }
      if (url.includes('/v1/images/generations')) {
        return new Response(
          JSON.stringify({
            data: [
              { b64_json: TINY_PNG_B64, revised_prompt: 'A sunlit cabin' },
              { url: 'https://cdn.example.com/cabin.png' },
              { url: 'data:image/svg+xml;base64,PHN2Zz4=' }, // must be filtered out
            ],
          }),
          { status: 200, headers: { 'Content-Type': 'application/json' } },
        )
      }
      return new Response(
        JSON.stringify({
          choices: [{
            message: {
              content: `Here is your image: ![gen](https://cdn.example.com/chat-img.png)`,
            },
          }],
        }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      )
    })
    globalThis.fetch = fetchMock as typeof fetch

    const wrapper = mount(PlaygroundView, {
      global: { stubs: { AppLayout: AppLayoutStub, RouterLink: RouterLinkStub } },
    })
    await flushPromises()

    // Switch to Image mode -> auto-selects gpt-image-1
    await wrapper.get('[data-testid="playground-mode-image"]').trigger('click')
    expect((wrapper.get('[data-testid="playground-model-select"]').element as HTMLSelectElement).value).toBe('gpt-image-1')
    expect(wrapper.find('[data-testid="playground-image-model-badge"]').exists()).toBe(true)

    await wrapper.get('[data-testid="playground-image-size"]').setValue('1024x1536')
    await wrapper.get('[data-testid="playground-image-quality"]').setValue('hd')
    await wrapper.get('[data-testid="playground-image-count-2"]').trigger('click')
    await wrapper.get('[data-testid="playground-image-prompt"]').setValue('A cozy cabin')
    await wrapper.get('[data-testid="playground-image-generate-btn"]').trigger('click')
    await flushPromises()

    const imgCall = fetchMock.mock.calls.find(([u]) => String(u).includes('/v1/images/generations'))
    expect(imgCall).toBeTruthy()
    const [imgUrl, imgInit] = imgCall as [string, RequestInit]
    expect(imgUrl).not.toContain('sk-live-playground-secret')
    expect((imgInit.headers as Record<string, string>).Authorization).toBe('Bearer sk-live-playground-secret')
    expect(JSON.parse(String(imgInit.body))).toEqual({
      model: 'gpt-image-1',
      prompt: 'A cozy cabin',
      n: 2,
      size: '1024x1536',
      quality: 'hd',
    })

    // 2 valid images rendered (svg+xml rejected)
    expect(wrapper.findAll('[data-testid="playground-image-card"]').length).toBe(2)

    // Enable Chat-to-Image toggle and generate via /v1/chat/completions
    await wrapper.get('[data-testid="playground-chat-to-image-toggle"]').setValue(true)
    await wrapper.get('[data-testid="playground-image-generate-btn"]').trigger('click')
    await flushPromises()

    const chatImgCall = fetchMock.mock.calls.find(([u]) => String(u).includes('/v1/chat/completions'))
    expect(chatImgCall).toBeTruthy()
    expect(wrapper.findAll('[data-testid="playground-image-card"]').length).toBe(3)
    wrapper.unmount()
  })

  it('shows trial credit discovery banner when balance <= 0 and remaining_claimable > 0', async () => {
    globalThis.fetch = vi.fn().mockResolvedValue(makeModelsResponse(['gpt-4o'])) as typeof fetch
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

  it('shows active trial credit group restriction notice and warns when selected key is outside allowed groups', async () => {
    globalThis.fetch = vi.fn().mockResolvedValue(makeModelsResponse(['gpt-4o'])) as typeof fetch
    authUserState.balance = 5

    // Selected key is in group 2, and group 2 IS allowed -> emerald info notice without mismatch buttons
    apiClientGetMock.mockResolvedValueOnce({
      data: {
        enabled: true,
        signup_amount: 5,
        oauth_bind_amount: 0,
        oauth_providers: [],
        max_per_user: 5,
        signup_claimed: true,
        oauth_bind_claimed: false,
        total_claimed: 5,
        remaining_claimable: 0,
        remaining_trial_balance: 5,
        allowed_group_ids: [2],
        allowed_groups: [{ id: 2, name: 'OpenAI Discount', platform: 'openai' }],
      },
    })

    const wrapperAllowed = mount(PlaygroundView, {
      global: { stubs: { AppLayout: AppLayoutStub, RouterLink: RouterLinkStub } },
    })
    await flushPromises()

    const allowedNotice = wrapperAllowed.get('[data-testid="playground-trial-group-notice"]')
    expect(allowedNotice.text()).toContain('$5.00')
    expect(allowedNotice.text()).toContain('OpenAI Discount')
    expect(allowedNotice.find('a[href="/keys"]').exists()).toBe(false)
    wrapperAllowed.unmount()

    // Selected key is in group 2, but only group 99 is allowed -> amber warning with switch/top-up links
    apiClientGetMock.mockResolvedValueOnce({
      data: {
        enabled: true,
        signup_amount: 5,
        oauth_bind_amount: 0,
        oauth_providers: [],
        max_per_user: 5,
        signup_claimed: true,
        oauth_bind_claimed: false,
        total_claimed: 5,
        remaining_claimable: 0,
        remaining_trial_balance: 5,
        allowed_group_ids: [99],
        allowed_groups: [{ id: 99, name: 'Trial Sandbox', platform: 'openai' }],
      },
    })

    const wrapperMismatch = mount(PlaygroundView, {
      global: { stubs: { AppLayout: AppLayoutStub, RouterLink: RouterLinkStub } },
    })
    await flushPromises()

    const mismatchNotice = wrapperMismatch.get('[data-testid="playground-trial-group-notice"]')
    expect(mismatchNotice.text()).toContain('$5.00')
    expect(mismatchNotice.text()).toContain('Trial Sandbox')
    expect(mismatchNotice.find('a[href="/keys"]').exists()).toBe(true)
    expect(mismatchNotice.find('a[href="/purchase"]').exists()).toBe(true)
    wrapperMismatch.unmount()
  })
})

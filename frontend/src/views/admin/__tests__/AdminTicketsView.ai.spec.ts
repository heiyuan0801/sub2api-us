import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import AdminTicketsView from '../AdminTicketsView.vue'
import type { SupportTicket, SupportTicketAISettings } from '@/api/supportTickets'

const {
  listTickets,
  getTicket,
  replyTicket,
  closeTicket,
  getAttachment,
  getAISettings,
  updateAISettings,
  testAISettings,
  aiReply,
  showSuccess,
  showError,
} = vi.hoisted(() => ({
  listTickets: vi.fn(),
  getTicket: vi.fn(),
  replyTicket: vi.fn(),
  closeTicket: vi.fn(),
  getAttachment: vi.fn(),
  getAISettings: vi.fn(),
  updateAISettings: vi.fn(),
  testAISettings: vi.fn(),
  aiReply: vi.fn(),
  showSuccess: vi.fn(),
  showError: vi.fn(),
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  }
})

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showSuccess, showError, showInfo: vi.fn() }),
}))

vi.mock('@/api/supportTickets', async () => {
  const actual = await vi.importActual<typeof import('@/api/supportTickets')>('@/api/supportTickets')
  return {
    ...actual,
    adminTicketsAPI: {
      list: listTickets,
      getById: getTicket,
      reply: replyTicket,
      close: closeTicket,
      getAttachment,
      getAISettings,
      updateAISettings,
      testAISettings,
      aiReply,
    },
  }
})

const SelectStub = defineComponent({
  props: { modelValue: { type: String, default: '' }, options: { type: Array, default: () => [] } },
  emits: ['update:modelValue', 'change'],
  template: `<select :value="modelValue"><option v-for="opt in options" :key="opt.value" :value="opt.value">{{ opt.label }}</option></select>`,
})

const BaseDialogStub = defineComponent({
  props: { show: { type: Boolean, default: false }, title: { type: String, default: '' } },
  emits: ['close'],
  template: `<div v-if="show" data-testid="base-dialog-stub"><div><slot /></div><div><slot name="footer" /></div></div>`,
})

const makeTicket = (overrides: Partial<SupportTicket> = {}): SupportTicket => ({
  id: 77,
  user_id: 501,
  subject: '500 errors since 09:00',
  request_id: 'req_diag_77',
  status: 'open',
  created_at: '2026-12-25T09:00:00Z',
  updated_at: '2026-12-25T09:05:00Z',
  ...overrides,
})

const defaultSettings: SupportTicketAISettings = {
  enabled: false,
  auto_reply_on_create: true,
  auto_reply_on_user_reply: true,
  keep_open_on_ai_reply: true,
  max_auto_replies_per_ticket: 2,
  provider_mode: 'systemone',
  systemone_url: 'https://app.vllm-sr.ai/v1/systemone',
  systemone_model: 'vllm-sr/mobius-1',
  has_systemone_api_key: true,
  openai_base_url: '',
  openai_model: '',
  has_openai_api_key: false,
  system_prompt: '',
}

const mountView = () =>
  mount(AdminTicketsView, {
    attachTo: document.body,
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        Select: SelectStub,
        BaseDialog: BaseDialogStub,
        Icon: true,
      },
    },
  })

enableAutoUnmount(afterEach)

describe('AdminTicketsView AI assistant integration', () => {
  beforeEach(() => {
    for (const fn of [
      listTickets,
      getTicket,
      replyTicket,
      closeTicket,
      getAttachment,
      getAISettings,
      updateAISettings,
      testAISettings,
      aiReply,
      showSuccess,
      showError,
    ]) {
      fn.mockReset()
    }
    listTickets.mockResolvedValue({
      items: [makeTicket()],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    getAISettings.mockResolvedValue(defaultSettings)
  })

  it('opens AI settings modal, tests connectivity, and saves hybrid settings', async () => {
    testAISettings.mockResolvedValueOnce({
      ok: true,
      provider_mode: 'hybrid',
      systemone: { ok: true, model: 'vllm-sr/mobius-1', latency_ms: 145, summary: 'route=engineering (99.9%)' },
      openai: { ok: true, model: 'gpt-4o-mini', latency_ms: 320, summary: 'OK' },
    })
    updateAISettings.mockResolvedValueOnce({
      ...defaultSettings,
      enabled: true,
      provider_mode: 'hybrid',
      openai_base_url: 'https://api.openai.com/v1',
      openai_model: 'gpt-4o-mini',
      has_openai_api_key: true,
    })

    const wrapper = mountView()
    await flushPromises()
    expect(getAISettings).not.toHaveBeenCalled()

    await wrapper.get('[data-testid="admin-tickets-ai-settings-btn"]').trigger('click')
    await flushPromises()
    expect(getAISettings).toHaveBeenCalledTimes(1)
    expect(wrapper.find('[data-testid="ticket-ai-systemone-section"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="ticket-ai-openai-section"]').exists()).toBe(false)

    // Switch to hybrid mode -> both sections appear
    await wrapper.get('[data-testid="ticket-ai-mode-hybrid"]').setValue(true)
    await flushPromises()
    expect(wrapper.find('[data-testid="ticket-ai-openai-section"]').exists()).toBe(true)

    await wrapper.get('[data-testid="ticket-ai-enabled"]').setValue(true)
    await wrapper.get('[data-testid="ticket-ai-openai-url"]').setValue('https://api.openai.com/v1')
    await wrapper.get('[data-testid="ticket-ai-openai-model"]').setValue('gpt-4o-mini')
    await wrapper.get('[data-testid="ticket-ai-openai-key"]').setValue('sk-test-oai-key')

    await wrapper.get('[data-testid="ticket-ai-test-btn"]').trigger('click')
    await flushPromises()
    expect(testAISettings).toHaveBeenCalledWith(
      expect.objectContaining({
        provider_mode: 'hybrid',
        openai_base_url: 'https://api.openai.com/v1',
        openai_model: 'gpt-4o-mini',
        openai_api_key: 'sk-test-oai-key',
      })
    )
    expect(wrapper.get('[data-testid="ticket-ai-test-result"]').text()).toContain('route=engineering')

    await wrapper.get('[data-testid="ticket-ai-settings-form"]').trigger('submit')
    await flushPromises()
    expect(updateAISettings).toHaveBeenCalledWith(
      expect.objectContaining({
        enabled: true,
        provider_mode: 'hybrid',
        openai_api_key: 'sk-test-oai-key',
      })
    )
    expect(showSuccess).toHaveBeenCalledWith('tickets.ai.saveSettingsSuccess')
  })

  it('runs AI diagnose draft into composer and AI direct send as assistant bubble', async () => {
    getTicket.mockResolvedValueOnce({
      ticket: makeTicket(),
      messages: [
        { id: 1, role: 'user', body: 'Getting HTTP 500 on req_diag_77', created_at: '2026-12-25T09:00:00Z' },
      ],
    })

    const wrapper = mountView()
    await flushPromises()
    await wrapper.get('[data-testid="admin-ticket-open-77"]').trigger('click')
    await flushPromises()

    const triage = {
      provider_mode: 'systemone',
      model: 'vllm-sr/mobius-1',
      category: 'api_error',
      root_cause: 'upstream_outage',
      urgency: 'high',
      language: 'en',
      needs_human: true,
      confidence: 0.96,
      diagnosed_at: '2026-12-25T09:06:00Z',
    }
    const diagnostics = {
      user_account: {
        status: 'active',
        balance_usd: 12.5,
        concurrency: 10,
        active_api_keys: 2,
        disabled_api_keys: 0,
        total_api_keys: 2,
      },
      matched_request_id: 'req_diag_77',
      matched_error: {
        created_at: '2026-12-25T08:59:00Z',
        model: 'deepseek-v4',
        status_code: 500,
        error_message: 'upstream timeout',
      },
      recent_errors: [
        {
          created_at: '2026-12-25T08:59:00Z',
          model: 'deepseek-v4',
          status_code: 500,
          error_message: 'upstream timeout',
        },
      ],
    }

    // 1. Draft mode fills composer & renders triage strip + diagnostics panel
    aiReply.mockResolvedValueOnce({
      mode: 'draft',
      reply: 'Draft: We located HTTP 500 on req_diag_77 caused by an upstream timeout.',
      triage,
      diagnostics,
    })

    await wrapper.get('[data-testid="ticket-ai-draft-btn"]').trigger('click')
    await flushPromises()

    expect(aiReply).toHaveBeenCalledWith(77, 'draft')
    const textarea = wrapper.get('[data-testid="ticket-reply-input"] textarea')
    expect((textarea.element as HTMLTextAreaElement).value).toContain('req_diag_77')
    expect(wrapper.find('[data-testid="ticket-ai-triage-strip"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="ticket-ai-diagnostics-panel"]').exists()).toBe(true)

    // 2. Direct send mode posts assistant message bubble
    const updatedTicket = makeTicket({ ai_triage: triage })
    listTickets.mockResolvedValueOnce({
      items: [updatedTicket],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    aiReply.mockResolvedValueOnce({
      mode: 'send',
      reply: 'AI Assistant confirmed HTTP 500 on req_diag_77 and flagged for human review.',
      triage,
      diagnostics,
      detail: {
        ticket: updatedTicket,
        messages: [
          { id: 1, role: 'user', body: 'Getting HTTP 500 on req_diag_77', created_at: '2026-12-25T09:00:00Z' },
          {
            id: 2,
            role: 'assistant',
            body: 'AI Assistant confirmed HTTP 500 on req_diag_77 and flagged for human review.',
            created_at: '2026-12-25T09:07:00Z',
          },
        ],
      },
    })

    await wrapper.get('[data-testid="ticket-ai-send-btn"]').trigger('click')
    await flushPromises()

    expect(aiReply).toHaveBeenCalledWith(77, 'send')
    const assistantMsg = wrapper.get('[data-testid="ticket-message-2"]')
    expect(assistantMsg.attributes('data-role')).toBe('assistant')
    expect(assistantMsg.text()).toContain('tickets.roles.assistant')
    expect(assistantMsg.text()).toContain('AI Assistant confirmed HTTP 500')
  })
})

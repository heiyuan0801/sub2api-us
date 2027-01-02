import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import AdminTicketsView from '../AdminTicketsView.vue'
import type { SupportTicketEmailSettings } from '@/api/supportTickets'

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
  getEmailSettings,
  updateEmailSettings,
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
  getEmailSettings: vi.fn(),
  updateEmailSettings: vi.fn(),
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
      getEmailSettings,
      updateEmailSettings,
    },
  }
})

const SelectStub = defineComponent({
  props: { modelValue: { type: String, default: '' }, options: { type: Array, default: () => [] } },
  emits: ['update:modelValue', 'change'],
  template: '<select :value="modelValue" />',
})

const BaseDialogStub = defineComponent({
  props: { show: { type: Boolean, default: false }, title: { type: String, default: '' } },
  emits: ['close'],
  template: '<div v-if="show" data-testid="dialog-shell"><slot /><slot name="footer" /></div>',
})

const defaultEmailSettings: SupportTicketEmailSettings = {
  mode: 'smart',
  debounce_seconds: 120,
  cooldown_minutes: 30,
  notify_on_ai_reply: false,
  admin_notify_only_human: false,
  skip_if_read: true,
}

enableAutoUnmount(afterEach)

describe('AdminTicketsView email notification settings', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    listTickets.mockResolvedValue({ items: [], total: 0, page: 1, page_size: 20, pages: 0 })
    getEmailSettings.mockResolvedValue({ ...defaultEmailSettings })
    updateEmailSettings.mockImplementation(async (payload: SupportTicketEmailSettings) => ({ ...payload }))
  })

  it('opens email settings modal, edits throttling controls, and saves settings', async () => {
    const wrapper = mount(AdminTicketsView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          BaseDialog: BaseDialogStub,
          Select: SelectStub,
          Pagination: true,
          LoadingSpinner: true,
          UAlert: true,
          UBadge: true,
          UEmpty: true,
          UButton: {
            props: ['type', 'form', 'disabled', 'loading'],
            emits: ['click'],
            template: '<button :type="type || \'button\'" :form="form" :disabled="disabled" @click="$emit(\'click\', $event)"><slot /></button>',
          },
        },
      },
    })
    await flushPromises()

    await wrapper.get('[data-testid="admin-tickets-email-settings-btn"]').trigger('click')
    await flushPromises()

    expect(getEmailSettings).toHaveBeenCalledTimes(1)
    expect(wrapper.find('[data-testid="ticket-email-smart-section"]').exists()).toBe(true)

    await wrapper.get('[data-testid="ticket-email-debounce"]').setValue('180')
    await wrapper.get('[data-testid="ticket-email-cooldown"]').setValue('60')
    await wrapper.get('[data-testid="ticket-email-admin-only-human"]').setValue(true)
    await wrapper.get('[data-testid="ticket-email-settings-form"]').trigger('submit')
    await flushPromises()

    expect(updateEmailSettings).toHaveBeenCalledWith({
      mode: 'smart',
      debounce_seconds: 180,
      cooldown_minutes: 60,
      notify_on_ai_reply: false,
      admin_notify_only_human: true,
      skip_if_read: true,
    })
    expect(showSuccess).toHaveBeenCalledWith('tickets.email.saveSettingsSuccess')
  })

  it('hides smart throttling section when mode is switched to create_only', async () => {
    const wrapper = mount(AdminTicketsView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          BaseDialog: BaseDialogStub,
          Select: SelectStub,
          Pagination: true,
          LoadingSpinner: true,
          UAlert: true,
          UBadge: true,
          UEmpty: true,
          UButton: {
            props: ['type', 'form', 'disabled', 'loading'],
            emits: ['click'],
            template: '<button :type="type || \'button\'" :form="form" :disabled="disabled" @click="$emit(\'click\', $event)"><slot /></button>',
          },
        },
      },
    })
    await flushPromises()

    await wrapper.get('[data-testid="admin-tickets-email-settings-btn"]').trigger('click')
    await flushPromises()

    await wrapper.get('[data-testid="ticket-email-mode-create_only"]').setValue(true)
    await flushPromises()

    expect(wrapper.find('[data-testid="ticket-email-smart-section"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="ticket-email-notify-ai"]').exists()).toBe(false)
  })
})

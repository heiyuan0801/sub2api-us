import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import type { AdminGroup } from '@/types'
import GroupsView from '@/views/admin/GroupsView.vue'

const {
  listGroups,
  createGroup,
  updateGroup,
  getModelAllowlistCandidates,
  getUsageSummary,
  getCapacitySummary,
  getLiveCapability,
  showSuccess,
  showError
} = vi.hoisted(() => ({
  listGroups: vi.fn(),
  createGroup: vi.fn(),
  updateGroup: vi.fn(),
  getModelAllowlistCandidates: vi.fn(),
  getUsageSummary: vi.fn(),
  getCapacitySummary: vi.fn(),
  getLiveCapability: vi.fn(),
  showSuccess: vi.fn(),
  showError: vi.fn()
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    groups: {
      list: listGroups,
      duplicate: vi.fn(),
      getModelAllowlistCandidates,
      getUsageSummary,
      getCapacitySummary,
      getLiveCapability,
      getAll: vi.fn().mockResolvedValue([]),
      create: createGroup,
      update: updateGroup,
      delete: vi.fn(),
      updateSortOrder: vi.fn()
    },
    accounts: {
      list: vi.fn(),
      getById: vi.fn()
    }
  }
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showSuccess, showError })
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({ isSimpleMode: false })
}))

vi.mock('@/stores/onboarding', () => ({
  useOnboardingStore: () => ({
    isCurrentStep: vi.fn(() => false),
    nextStep: vi.fn()
  })
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params?: Record<string, unknown>) =>
        params ? `${key} ${JSON.stringify(params)}` : key
    })
  }
})

const subscriptionGroup: AdminGroup = {
  id: 99,
  name: 'Go Burst Group',
  description: null,
  platform: 'anthropic',
  rate_multiplier: 1,
  rpm_limit: 0,
  is_exclusive: false,
  status: 'active',
  subscription_type: 'subscription',
  window_hours: 5,
  window_limit_usd: 2,
  allow_balance_overflow: true,
  daily_limit_usd: 10,
  weekly_limit_usd: null,
  monthly_limit_usd: null,
  long_context_pricing_enabled: true,
  force_openai_fast: false,
  force_openai_ultrafast: false,
  free_openai_fast: false,
  model_pricing: [],
  profit_control_enabled: false,
  profit_min_margin: 0,
  profit_safety_buffer: 0,
  allow_image_generation: false,
  allow_batch_image_generation: false,
  image_count_billing: false,
  image_rate_independent: false,
  image_rate_multiplier: 1,
  batch_image_discount_multiplier: 0.5,
  batch_image_hold_multiplier: 0.6,
  image_price_1k: null,
  image_price_2k: null,
  image_price_4k: null,
  video_rate_independent: false,
  video_rate_multiplier: 1,
  video_price_480p: null,
  video_price_720p: null,
  video_price_1080p: null,
  web_search_price_per_call: null,
  search_price_per_1k: null,
  audio_realtime_price_per_min: null,
  audio_tts_price_per_million_chars: null,
  audio_stt_price_per_hour: null,
  peak_rate_enabled: false,
  peak_start: '',
  peak_end: '',
  peak_rate_multiplier: 1,
  claude_code_only: false,
  fallback_group_id: null,
  fallback_group_id_on_invalid_request: null,
  allow_messages_dispatch: false,
  allow_live: false,
  require_oauth_only: false,
  require_privacy_set: false,
  created_at: '2026-07-01T00:00:00Z',
  updated_at: '2026-07-01T00:00:00Z',
  model_routing: null,
  model_routing_enabled: false,
  mcp_xml_inject: false,
  sort_order: 0
}

const SelectStub = defineComponent({
  name: 'SelectStub',
  props: {
    modelValue: [String, Number, Boolean],
    options: { type: Array, default: () => [] },
    disabled: Boolean
  },
  emits: ['update:modelValue'],
  template: `
    <select :value="modelValue" :disabled="disabled" @change="$emit('update:modelValue', $event.target.value)">
      <option v-for="opt in options" :key="String(opt.value)" :value="opt.value">{{ opt.label }}</option>
    </select>
  `
})

const ToggleStub = defineComponent({
  name: 'Toggle',
  props: { modelValue: Boolean },
  emits: ['update:modelValue'],
  template: `<button type="button" @click="$emit('update:modelValue', !modelValue)">{{ modelValue ? 'ON' : 'OFF' }}</button>`
})

const GroupI18nFieldStub = defineComponent({
  name: 'GroupI18nField',
  props: {
    modelValue: { type: String, default: '' },
    field: { type: String, default: '' }
  },
  emits: ['update:modelValue', 'update:i18n'],
  template: `<input type="text" :data-field="field" :value="modelValue" @input="$emit('update:modelValue', $event.target.value)" />`
})

function mountView() {
  return mount(GroupsView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        TablePageLayout: {
          template: '<div><slot name="filters" /><slot name="table" /><slot name="pagination" /></div>'
        },
        DataTable: {
          props: ['data'],
          template: `
            <div>
              <div v-for="row in data" :key="row.id" data-test="group-row">
                <slot name="cell-billing_type" :row="row" />
                <slot name="cell-actions" :row="row" />
              </div>
            </div>
          `
        },
        BaseDialog: {
          props: ['show', 'title'],
          template: '<div v-if="show" data-test="dialog"><h3>{{ title }}</h3><slot /><slot name="footer" /></div>'
        },
        Select: SelectStub,
        Toggle: ToggleStub,
        Pagination: true,
        ConfirmDialog: true,
        EmptyState: true,
        Icon: true,
        PlatformIcon: true,
        GroupDisplayTags: true,
        GroupDisplayTagPicker: true,
        GroupI18nField: GroupI18nFieldStub,
        GroupRateMultipliersModal: true,
        GroupRPMOverridesModal: true,
        GroupTranslationSettingsDialog: true,
        GroupBatchTranslateDialog: true,
        GroupReasoningEffortPolicy: true,
        CodexModelsManifestConfig: true,
        CompositeRoutesModal: true,
        GroupNoticeDraftDialog: true,
        GroupCapacityBadge: true,
        Teleport: true
      }
    }
  })
}

describe('Admin GroupsView rolling burst window & wallet overflow config', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    listGroups.mockResolvedValue({
      items: [subscriptionGroup],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1
    })
    getUsageSummary.mockResolvedValue([])
    getCapacitySummary.mockResolvedValue([])
    getLiveCapability.mockResolvedValue({ supported: false })
    getModelAllowlistCandidates.mockResolvedValue([])
    createGroup.mockResolvedValue({ ...subscriptionGroup, id: 100 })
    updateGroup.mockResolvedValue(subscriptionGroup)
  })

  it('displays rolling window limit and Extra Usage badge in group table row', async () => {
    const wrapper = mountView()
    await flushPromises()

    const row = wrapper.get('[data-test="group-row"]')
    expect(row.text()).toContain('$2.00/admin.groups.limitHours {"hours":5}')
    expect(row.text()).toContain('admin.groups.subscription.extraUsageBadge')
  })

  it('creates a subscription group with 5h rolling window preset, limit, and Extra Usage enabled', async () => {
    const wrapper = mountView()
    await flushPromises()

    const createBtn = wrapper
      .findAll('button')
      .find((b) => b.text().includes('admin.groups.createGroup'))!
    await createBtn.trigger('click')
    await flushPromises()

    const form = wrapper.get('#create-group-form')
    await form.get('input[data-field="name"]').setValue('Go 5h Plan')

    // Switch billing type to subscription
    const billingSelect = form
      .findAll('select')
      .find((s) => s.html().includes('subscription'))!
    await billingSelect.setValue('subscription')
    await flushPromises()

    // Window limit input is hidden while window_hours is 0
    expect(form.find('[data-test="create-window-limit-input"]').exists()).toBe(false)

    // Click 5h preset pill
    await form.get('[data-test="create-window-preset-5"]').trigger('click')
    await flushPromises()

    const limitInput = form.get('[data-test="create-window-limit-input"]')
    await limitInput.setValue('2.5')

    // Enable Extra Usage toggle
    await form.get('[data-test="create-allow-balance-overflow"]').trigger('click')
    await flushPromises()

    await form.trigger('submit')
    await flushPromises()

    expect(createGroup).toHaveBeenCalledTimes(1)
    expect(createGroup.mock.calls[0]![0]).toMatchObject({
      name: 'Go 5h Plan',
      subscription_type: 'subscription',
      window_hours: 5,
      window_limit_usd: 2.5,
      allow_balance_overflow: true
    })
  })

  it('edits an existing subscription group and clears rolling window when switched to Off', async () => {
    const wrapper = mountView()
    await flushPromises()

    const editBtn = wrapper
      .findAll('button')
      .find((b) => b.text().includes('common.edit'))!
    await editBtn.trigger('click')
    await flushPromises()

    const form = wrapper.get('#edit-group-form')
    expect((form.get('[data-test="edit-window-hours-input"]').element as HTMLInputElement).value).toBe('5')
    expect((form.get('[data-test="edit-window-limit-input"]').element as HTMLInputElement).value).toBe('2')

    // Click Off preset pill
    await form.get('[data-test="edit-window-preset-0"]').trigger('click')
    await flushPromises()

    expect(form.find('[data-test="edit-window-limit-input"]').exists()).toBe(false)

    await form.trigger('submit')
    await flushPromises()

    expect(updateGroup).toHaveBeenCalledTimes(1)
    expect(updateGroup.mock.calls[0]![0]).toBe(99)
    expect(updateGroup.mock.calls[0]![1]).toMatchObject({
      window_hours: 0,
      window_limit_usd: null,
      allow_balance_overflow: true
    })
  })
})

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import SubscriptionsView from '../SubscriptionsView.vue'

const { list, resetQuota, showSuccess, showError } = vi.hoisted(() => ({
  list: vi.fn(),
  resetQuota: vi.fn(),
  showSuccess: vi.fn(),
  showError: vi.fn()
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    subscriptions: {
      list,
      resetQuota,
      bulkAction: vi.fn(),
      bulkAssign: vi.fn()
    },
    groups: { getAll: vi.fn().mockResolvedValue([]) },
    users: { list: vi.fn().mockResolvedValue({ items: [] }) }
  }
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showSuccess, showError })
}))

vi.mock('vue-i18n', async () => ({
  ...(await vi.importActual<typeof import('vue-i18n')>('vue-i18n')),
  useI18n: () => ({
    t: (key: string, params?: Record<string, unknown>) =>
      params ? `${key} ${JSON.stringify(params)}` : key
  })
}))

const sampleRow = {
  id: 55,
  user_id: 11,
  group_id: 3,
  status: 'active',
  starts_at: '2026-07-01T00:00:00.000Z',
  window_start: '2026-07-01T10:00:00.000Z',
  window_usage_usd: 1.2,
  overflow_to_balance: true,
  daily_usage_usd: 3.4,
  weekly_usage_usd: 10,
  monthly_usage_usd: 20,
  daily_window_start: '2026-07-01T00:00:00.000Z',
  weekly_window_start: null,
  monthly_window_start: null,
  expires_at: '2026-08-01T00:00:00.000Z',
  user: { email: 'go@example.com', username: 'gouser' },
  group: {
    id: 3,
    name: 'OpenCode Go',
    platform: 'anthropic',
    subscription_type: 'subscription',
    rate_multiplier: 1,
    window_hours: 5,
    window_limit_usd: 2,
    allow_balance_overflow: true,
    daily_limit_usd: 10,
    weekly_limit_usd: null,
    monthly_limit_usd: null
  }
}

function mountView() {
  return mount(SubscriptionsView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        TablePageLayout: {
          template: '<div><slot name="filters" /><slot name="table" /><slot name="pagination" /></div>'
        },
        DataTable: {
          name: 'DataTable',
          props: ['data', 'selectedKeys'],
          template: `
            <div>
              <div v-for="row in data" :key="row.id" class="test-row">
                <slot name="cell-usage" :row="row" />
                <slot name="cell-actions" :row="row" />
              </div>
            </div>
          `
        },
        BaseDialog: {
          props: ['show', 'title'],
          emits: ['close'],
          template: '<div v-if="show" data-test="base-dialog"><h3>{{ title }}</h3><slot /><slot name="footer" /></div>'
        },
        Pagination: true,
        Select: true,
        ConfirmDialog: true,
        Icon: true,
        GroupBadge: true,
        GroupOptionItem: true,
        EmptyState: true,
        Teleport: true,
        RouterLink: true
      }
    }
  })
}

describe('Admin SubscriptionsView rolling window progress and Reset Quota dialog', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-07-01T12:00:00.000Z'))
    list.mockResolvedValue({ items: [sampleRow], total: 1, pages: 1 })
    resetQuota.mockResolvedValue(sampleRow)
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('displays rolling window usage progress and Extra Usage status in the table row', async () => {
    const wrapper = mountView()
    await flushPromises()

    const windowRow = wrapper.get('[data-test="admin-sub-window-usage"]')
    expect(windowRow.text()).toContain('admin.subscriptions.windowHoursLabel {"hours":5}')
    expect(windowRow.text()).toContain('$1.20')
    expect(windowRow.text()).toContain('$2.00')
    expect(windowRow.text()).toContain('admin.subscriptions.resetInHoursMinutes {"hours":3,"minutes":0}')
    expect(wrapper.text()).toContain('admin.subscriptions.extraUsageOn')
  })

  it('renders Reset Rolling Window checkbox in Reset Quota modal and sends selected flags', async () => {
    const wrapper = mountView()
    await flushPromises()

    const resetBtn = wrapper
      .findAll('button')
      .find((b) => b.text().includes('admin.subscriptions.resetQuota'))!
    await resetBtn.trigger('click')
    await flushPromises()

    const form = wrapper.get('#reset-quota-form')
    expect(form.text()).toContain('admin.subscriptions.resetRollingWindowHours {"hours":5}')

    // Uncheck daily, weekly, monthly so only rolling window resets
    await form.get('input[name="reset_daily"]').setValue(false)
    await form.get('input[name="reset_weekly"]').setValue(false)
    await form.get('input[name="reset_monthly"]').setValue(false)

    await form.trigger('submit')
    await flushPromises()

    expect(resetQuota).toHaveBeenCalledWith(55, {
      window: true,
      daily: false,
      weekly: false,
      monthly: false
    })
    expect(showSuccess).toHaveBeenCalledWith('admin.subscriptions.quotaResetSuccess')
  })

  it('prevents submitting Reset Quota when no windows are checked', async () => {
    const wrapper = mountView()
    await flushPromises()

    const resetBtn = wrapper
      .findAll('button')
      .find((b) => b.text().includes('admin.subscriptions.resetQuota'))!
    await resetBtn.trigger('click')
    await flushPromises()

    const form = wrapper.get('#reset-quota-form')
    await form.get('input[name="reset_window"]').setValue(false)
    await form.get('input[name="reset_daily"]').setValue(false)
    await form.get('input[name="reset_weekly"]').setValue(false)
    await form.get('input[name="reset_monthly"]').setValue(false)

    expect(form.text()).toContain('admin.subscriptions.resetQuotaSelectAtLeastOne')
    await form.trigger('submit')
    await flushPromises()

    expect(resetQuota).not.toHaveBeenCalled()
  })
})

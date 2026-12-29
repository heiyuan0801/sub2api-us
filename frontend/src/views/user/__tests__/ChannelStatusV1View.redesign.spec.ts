import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import type { UserMonitorDetail, UserMonitorView } from '@/api/channelMonitor'
import ChannelStatusV1View from '../ChannelStatusV1View.vue'

const mocks = vi.hoisted(() => ({
  list: vi.fn(),
  status: vi.fn(),
  getPublicGroups: vi.fn(),
  showError: vi.fn(),
}))

vi.mock('@/api/channelMonitor', () => ({
  list: mocks.list,
  status: mocks.status,
}))
vi.mock('@/api/modelPlaza', () => ({
  getPublicGroups: mocks.getPublicGroups,
}))
vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    cachedPublicSettings: { channel_monitor_enabled: true },
    showError: mocks.showError,
  }),
}))
vi.mock('vue-i18n', async () => ({
  ...(await vi.importActual<typeof import('vue-i18n')>('vue-i18n')),
  useI18n: () => ({ t: (key: string, params?: Record<string, unknown>) => (params ? `${key}:${JSON.stringify(params)}` : key), te: () => true }),
}))

enableAutoUnmount(afterEach)

function makeMonitor(overrides: Partial<UserMonitorView>): UserMonitorView {
  return {
    id: 1,
    name: 'deepseek-main',
    provider: 'deepseek',
    group_name: 'ds-group',
    primary_model: 'deepseek-v4.1-flash',
    primary_status: 'operational',
    primary_latency_ms: 1200,
    primary_ping_latency_ms: 110,
    availability_7d: 99.8,
    extra_models: [],
    timeline: [
      { status: 'operational', latency_ms: 1200, ping_latency_ms: 110, checked_at: '2026-12-23T14:45:00Z' },
      { status: 'operational', latency_ms: 1500, ping_latency_ms: 130, checked_at: '2026-12-23T14:40:00Z' },
      { status: 'degraded', latency_ms: 3600, ping_latency_ms: 210, checked_at: '2026-12-23T14:35:00Z' },
    ],
    ...overrides,
  }
}

const SAMPLE_ITEMS: UserMonitorView[] = [
  makeMonitor({
    id: 1,
    name: 'deepseek-fast',
    provider: 'deepseek',
    primary_model: 'deepseek-v4.1-flash',
    primary_status: 'operational',
    primary_latency_ms: 900,
    primary_ping_latency_ms: 90,
    availability_7d: 100,
  }),
  makeMonitor({
    id: 2,
    name: 'openai-pro',
    provider: 'openai',
    group_name: 'vip-pool',
    primary_model: 'gpt-6.2-sol',
    primary_status: 'failed',
    primary_latency_ms: 4800,
    primary_ping_latency_ms: 320,
    availability_7d: 82.5,
  }),
  makeMonitor({
    id: 3,
    name: 'openai-team',
    provider: 'openai',
    group_name: 'team-pool',
    primary_model: 'gpt-6.2-sol',
    primary_status: 'operational',
    primary_latency_ms: 1400,
    primary_ping_latency_ms: 140,
    availability_7d: 99.5,
  }),
]

const SAMPLE_DETAIL: UserMonitorDetail = {
  id: 1,
  name: 'deepseek-fast',
  provider: 'deepseek',
  group_name: 'ds-group',
  models: [
    {
      model: 'deepseek-v4.1-flash',
      latest_status: 'operational',
      latest_latency_ms: 900,
      availability_7d: 100,
      availability_15d: 99.9,
      availability_30d: 99.8,
      avg_latency_7d_ms: 1120,
    },
  ],
}

function mountFullView() {
  return mount(ChannelStatusV1View, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        WebsiteStatusLink: { template: '<div />' },
        AutoRefreshButton: { template: '<div />' },
        RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' },
        BaseDialog: {
          props: ['show', 'title'],
          template: '<div v-if="show" data-testid="detail-dialog"><slot /><slot name="footer" /></div>',
        },
      },
    },
  })
}

beforeEach(() => {
  vi.clearAllMocks()
  localStorage.clear()
  mocks.list.mockResolvedValue({ items: SAMPLE_ITEMS })
  mocks.status.mockResolvedValue(SAMPLE_DETAIL)
  mocks.getPublicGroups.mockResolvedValue({
    groups: [
      { id: 1, name: 'ds-group', rate_multiplier: 0.25 },
      { id: 2, name: 'vip-pool', rate_multiplier: 0.4 },
    ],
  })
})

afterEach(() => {
  localStorage.clear()
})

describe('ChannelStatusV1View redesigned row-by-row status view', () => {
  it('counts a failed extra model exactly once and keeps the incident visible when filtering', async () => {
    mocks.list.mockResolvedValue({ items: [makeMonitor({
      extra_models: [{ model: 'deepseek-v4-pro', status: 'error', latency_ms: 45 }],
    })] })
    const wrapper = mountFullView()
    await flushPromises()
    expect(wrapper.text()).toContain('channelStatus.overall.degraded')
    expect(wrapper.get('[data-testid="monitor-row"]').text()).toContain('deepseek-v4-pro')
    expect(wrapper.get('[data-testid="monitor-kpi-strip"]').text()).toMatch(/0\s*\/\s*1/)
    await wrapper.get('[data-testid="kpi-issues-btn"]').trigger('click')
    expect(wrapper.findAll('[data-testid="monitor-row"]')).toHaveLength(1)
  })

  it('shows unknown on empty responses and failed refreshes, then recovers', async () => {
    const good = { items: [makeMonitor({})] }
    mocks.list.mockResolvedValueOnce({ items: [] }).mockResolvedValueOnce(good)
      .mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce(good)
    const wrapper = mountFullView()
    await flushPromises()
    expect(wrapper.text()).toContain('channelStatus.overall.unknown')
    for (const state of ['operational', 'unknown', 'operational']) {
      wrapper.getComponent({ name: 'MonitorHero' }).vm.$emit('refresh')
      await flushPromises()
      expect(wrapper.text()).toContain('channelStatus.overall.' + state)
      expect(wrapper.find('[role="alert"]').exists()).toBe(state === 'unknown')
    }
  })

  it('renders platform-grouped row table by default with KPI summary strip', async () => {
    const wrapper = mountFullView()
    await flushPromises()

    expect(wrapper.find('[data-testid="monitor-kpi-strip"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="monitor-row-table"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="provider-group-deepseek"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="provider-group-openai"]').exists()).toBe(true)
    expect(wrapper.findAll('[data-testid="monitor-row"]')).toHaveLength(3)
    expect(wrapper.find('[data-testid="kpi-issues-btn"]').exists()).toBe(true)
  })

  it('filters by provider, issues status, and search query and resets cleanly', async () => {
    const wrapper = mountFullView()
    await flushPromises()

    // Provider filter
    await wrapper.get('[data-testid="provider-filter-openai"]').trigger('click')
    expect(wrapper.findAll('[data-testid="monitor-row"]')).toHaveLength(2)

    // Issues-only filter
    await wrapper.get('[data-testid="status-filter-issues"]').trigger('click')
    expect(wrapper.findAll('[data-testid="monitor-row"]')).toHaveLength(1)
    expect(wrapper.get('[data-testid="monitor-row"]').text()).toContain('openai-pro')

    // Search with no match -> shows reset button
    await wrapper.get('[data-testid="monitor-search-input"]').setValue('nonexistent-model-xyz')
    expect(wrapper.findAll('[data-testid="monitor-row"]')).toHaveLength(0)
    await wrapper.get('[data-testid="reset-filters-btn"]').trigger('click')
    expect(wrapper.findAll('[data-testid="monitor-row"]')).toHaveLength(3)
  })

  it('sorts rows by issues first and by lowest latency', async () => {
    const wrapper = mountFullView()
    await flushPromises()

    await wrapper.get('[data-testid="monitor-sort-select"]').setValue('issues_first')
    const rowsIssuesFirst = wrapper.findAll('[data-testid="monitor-row"]')
    expect(rowsIssuesFirst[0].text()).toContain('openai-pro')

    await wrapper.get('[data-testid="monitor-sort-select"]').setValue('latency_asc')
    const rowsLatencyAsc = wrapper.findAll('[data-testid="monitor-row"]')
    expect(rowsLatencyAsc[0].text()).toContain('deepseek-fast')
  })

  it('switches between row view and card view and persists to localStorage', async () => {
    const wrapper = mountFullView()
    await flushPromises()

    await wrapper.get('[data-testid="view-mode-cards"]').trigger('click')
    expect(wrapper.find('[data-testid="monitor-card-grid"]').exists()).toBe(true)
    expect(wrapper.findAll('[data-testid="monitor-card"]')).toHaveLength(3)
    expect(localStorage.getItem('channel-status-view-mode')).toBe('cards')

    await wrapper.get('[data-testid="view-mode-rows"]').trigger('click')
    expect(wrapper.find('[data-testid="monitor-row-table"]').exists()).toBe(true)
    expect(localStorage.getItem('channel-status-view-mode')).toBe('rows')
  })

  it('shows floating hover tooltip on timeline bar and copies model without opening detail', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.defineProperty(navigator, 'clipboard', {
      value: { writeText },
      configurable: true,
    })

    const wrapper = mountFullView()
    await flushPromises()

    // Hover last bar (newest real probe) in first row
    const firstRowBars = wrapper.findAll('[data-testid="monitor-row"]')[0]
      .find('[data-testid="monitor-timeline-bars"]')
      .findAll('[tabindex="0"]')
    expect(firstRowBars).toHaveLength(60)

    await firstRowBars[59].trigger('mouseenter')
    const tooltip = wrapper.find('[data-testid="monitor-timeline-tooltip"]')
    expect(tooltip.exists()).toBe(true)
    expect(tooltip.text()).toContain('1200 ms')

    // Copy model button stops propagation and does not open dialog
    await wrapper.findAll('[data-testid="copy-model-btn"]')[0].trigger('click')
    expect(writeText).toHaveBeenCalledWith('deepseek-v4.1-flash')
    expect(wrapper.find('[data-testid="detail-dialog"]').exists()).toBe(false)
  })

  it('opens detail dialog with P50/P95 latency stats and SVG trend chart on row click', async () => {
    const wrapper = mountFullView()
    await flushPromises()

    await wrapper.findAll('[data-testid="monitor-row"]')[0].trigger('click')
    await flushPromises()

    expect(mocks.status).toHaveBeenCalledWith(1)
    expect(wrapper.find('[data-testid="detail-dialog"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="detail-latency-stats"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="detail-latency-chart"]').exists()).toBe(true)
  })

  it('displays group rate badges and collapses/expands provider sections cleanly', async () => {
    const wrapper = mountFullView()
    await flushPromises()

    const badges = wrapper.findAll('[data-testid="monitor-rate-badge"]').map((b) => b.text())
    expect(badges).toContain('0.25x')
    expect(badges).toContain('0.4x')

    const deepseekToggle = wrapper.get('[data-testid="provider-group-toggle-deepseek"]')
    expect(deepseekToggle.attributes('aria-expanded')).toBe('true')
    await deepseekToggle.trigger('click')
    expect(deepseekToggle.attributes('aria-expanded')).toBe('false')

    await wrapper.get('[data-testid="toggle-all-groups-btn"]').trigger('click')
    expect(wrapper.get('[data-testid="provider-group-toggle-openai"]').attributes('aria-expanded')).toBe('false')
    await wrapper.get('[data-testid="toggle-all-groups-btn"]').trigger('click')
    expect(wrapper.get('[data-testid="provider-group-toggle-deepseek"]').attributes('aria-expanded')).toBe('true')
  })
})

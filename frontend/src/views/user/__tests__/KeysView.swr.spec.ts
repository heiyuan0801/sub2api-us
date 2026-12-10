import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { nextTick, reactive } from 'vue'
import type { ApiKey } from '@/types'
import KeysView from '../KeysView.vue'
import { clearConsoleViewCaches } from '@/utils/consoleViewCache'

const {
  listKeys,
  getPublicSettings,
  getDashboardApiKeysUsage,
  getAvailableGroups,
  getUserGroupRates,
} = vi.hoisted(() => ({
  listKeys: vi.fn(),
  getPublicSettings: vi.fn(),
  getDashboardApiKeysUsage: vi.fn(),
  getAvailableGroups: vi.fn(),
  getUserGroupRates: vi.fn(),
}))

const authState = reactive({
  user: { id: 101, username: 'alice' } as any,
})

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => authState,
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    cachedPublicSettings: null,
    showError: vi.fn(),
    showSuccess: vi.fn(),
  }),
}))

vi.mock('@/stores/onboarding', () => ({
  useOnboardingStore: () => ({
    isCurrentStep: vi.fn().mockReturnValue(false),
    nextStep: vi.fn(),
  }),
}))

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({ copyToClipboard: vi.fn() }),
}))

vi.mock('@/api', () => ({
  keysAPI: {
    list: listKeys,
    create: vi.fn(),
    update: vi.fn(),
    delete: vi.fn(),
    toggleStatus: vi.fn(),
  },
  authAPI: { getPublicSettings },
  usageAPI: { getDashboardApiKeysUsage },
  userGroupsAPI: {
    getAvailable: getAvailableGroups,
    getUserGroupRates,
  },
  userAPI: {
    getTrialCreditStatus: vi.fn().mockResolvedValue(null),
  },
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  }
})

enableAutoUnmount(afterEach)

const makeKey = (id: number, name: string): ApiKey => ({
  id,
  user_id: authState.user?.id ?? 101,
  key: `sk-key-${id}`,
  name,
  group_id: 1,
  status: 'active',
  ip_whitelist: [],
  ip_blacklist: [],
  last_used_at: null,
  last_used_ip: null,
  quota: 0,
  quota_used: 0,
  expires_at: null,
  created_at: '2026-12-01T00:00:00Z',
  updated_at: '2026-12-01T00:00:00Z',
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
})

const mountKeys = () =>
  mount(KeysView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        TablePageLayout: {
          template: '<div><slot name="filters" /><slot name="actions" /><slot name="table" /><slot name="pagination" /></div>',
        },
        DataTable: {
          name: 'DataTable',
          props: ['data', 'loading', 'columns'],
          template: '<div data-test="keys-table" :data-loading="loading">{{ data.map((k) => k.name).join(",") }}</div>',
        },
        Pagination: true,
        BaseDialog: true,
        ConfirmDialog: true,
        EmptyState: true,
        Select: true,
        SearchInput: true,
        Icon: true,
        UseKeyModal: true,
        BulkEditKeysModal: true,
        AggregateKeyGroups: true,
        MagpieImportModal: true,
        EndpointPopover: true,
        GroupBadge: true,
        GroupOptionItem: true,
        Teleport: true,
      },
    },
  })

describe('KeysView viewer-scoped SWR cache', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    clearConsoleViewCaches()
    localStorage.clear()
    vi.clearAllMocks()
    authState.user = { id: 101, username: 'alice' }
    listKeys.mockResolvedValue({
      items: [makeKey(1, 'alice-key')],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    getPublicSettings.mockResolvedValue({})
    getDashboardApiKeysUsage.mockResolvedValue({
      stats: { 1: { api_key_id: 1, today_actual_cost: 1.5, total_actual_cost: 10 } },
    })
    getAvailableGroups.mockResolvedValue([{ id: 1, name: 'Default' }])
    getUserGroupRates.mockResolvedValue({ 1: 0.8 })
  })

  it('renders cached keys immediately with zero spinner flash when returning to /keys, then updates silently', async () => {
    const first = mountKeys()
    await flushPromises()
    expect(first.get('[data-test="keys-table"]').text()).toBe('alice-key')
    first.unmount()

    let resolveNextKeys!: (val: unknown) => void
    listKeys.mockReturnValueOnce(new Promise((resolve) => { resolveNextKeys = resolve }))

    const second = mountKeys()
    // Cached rows render synchronously with loading=false (zero spinner flash!)
    expect(second.get('[data-test="keys-table"]').attributes('data-loading')).toBe('false')
    expect(second.get('[data-test="keys-table"]').text()).toBe('alice-key')

    resolveNextKeys({
      items: [makeKey(1, 'alice-key'), makeKey(2, 'alice-key-2')],
      total: 2,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    await flushPromises()
    expect(second.get('[data-test="keys-table"]').text()).toBe('alice-key,alice-key-2')
  })

  it('never leaks cached keys across different users', async () => {
    const first = mountKeys()
    await flushPromises()
    expect(first.get('[data-test="keys-table"]').text()).toBe('alice-key')
    first.unmount()

    authState.user = { id: 202, username: 'bob' }
    let resolveBobKeys!: (val: unknown) => void
    listKeys.mockReturnValueOnce(new Promise((resolve) => { resolveBobKeys = resolve }))

    const bobView = mountKeys()
    // Must not show Alice's key and must show loading state for Bob's initial load
    expect(bobView.get('[data-test="keys-table"]').text()).toBe('')
    await nextTick()
    expect(bobView.get('[data-test="keys-table"]').attributes('data-loading')).toBe('true')

    resolveBobKeys({
      items: [makeKey(9, 'bob-key')],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    await flushPromises()
    expect(bobView.get('[data-test="keys-table"]').text()).toBe('bob-key')
  })
})

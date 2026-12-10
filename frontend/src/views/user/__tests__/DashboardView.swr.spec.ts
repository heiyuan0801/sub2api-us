import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { nextTick, reactive } from 'vue'
import DashboardView from '../DashboardView.vue'
import { clearConsoleViewCaches, getDashboardCache, setDashboardCache } from '@/utils/consoleViewCache'

const {
  refreshUser,
  getDashboardStats,
  getDashboardTrend,
  getDashboardModels,
  getByDateRange,
  getMyPlatformQuotas,
  getTrialCreditStatus,
} = vi.hoisted(() => ({
  refreshUser: vi.fn(),
  getDashboardStats: vi.fn(),
  getDashboardTrend: vi.fn(),
  getDashboardModels: vi.fn(),
  getByDateRange: vi.fn(),
  getMyPlatformQuotas: vi.fn(),
  getTrialCreditStatus: vi.fn(),
}))

const authState = reactive({
  user: { id: 101, username: 'alice', email: 'alice@example.com', balance: 42.5 } as any,
  isSimpleMode: false,
  refreshUser,
})

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => authState,
}))

vi.mock('@/api/usage', () => ({
  usageAPI: {
    getDashboardStats,
    getDashboardTrend,
    getDashboardModels,
    getByDateRange,
  },
}))

vi.mock('@/api/user', () => ({
  getMyPlatformQuotas,
  getTrialCreditStatus,
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  }
})

enableAutoUnmount(afterEach)

const mountDashboard = () =>
  mount(DashboardView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        ATag: { template: '<span><slot /></span>' },
        Button: { template: '<button><slot /></button>' },
        Icon: true,
        Skeleton: { template: '<div data-test="skeleton" />' },
        RouterLink: { template: '<a><slot /></a>' },
        UserDashboardStats: {
          name: 'UserDashboardStats',
          props: ['stats', 'balance', 'platformQuotas', 'trialCreditStatus'],
          template: '<div data-test="dashboard-stats">{{ stats?.total_requests }}</div>',
        },
        UserDashboardCharts: {
          name: 'UserDashboardCharts',
          props: ['loading', 'trend', 'models'],
          template: '<div data-test="dashboard-charts" :data-loading="loading">{{ trend?.length }}</div>',
        },
        UserDashboardRecentUsage: {
          name: 'UserDashboardRecentUsage',
          props: ['loading', 'data'],
          template: '<div data-test="dashboard-recent" :data-loading="loading">{{ data?.length }}</div>',
        },
        UserDashboardQuickActions: true,
      },
    },
  })

describe('DashboardView parallel fetch & viewer-scoped SWR cache', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    clearConsoleViewCaches()
    vi.clearAllMocks()
    authState.user = { id: 101, username: 'alice', email: 'alice@example.com', balance: 42.5 }
    refreshUser.mockResolvedValue(authState.user)
    getDashboardStats.mockResolvedValue({ total_requests: 123 })
    getDashboardTrend.mockResolvedValue({ trend: [{ date: '2026-12-01', requests: 10 }] })
    getDashboardModels.mockResolvedValue({ models: [{ model: 'claude-sonnet-4', requests: 10 }] })
    getByDateRange.mockResolvedValue({ items: [{ id: 1 }] })
    getMyPlatformQuotas.mockResolvedValue({ platform_quotas: [] })
    getTrialCreditStatus.mockResolvedValue({
      enabled: false,
      signup_amount: 0,
      oauth_bind_amount: 0,
      oauth_providers: [],
      max_per_user: 0,
      signup_claimed: false,
      oauth_bind_claimed: false,
      total_claimed: 0,
      remaining_claimable: 0,
      remaining_trial_balance: 0,
      allowed_group_ids: [],
      allowed_groups: [],
    })
  })

  it('fetches dashboard stats immediately in parallel without waiting for refreshUser', async () => {
    let resolveUser!: (val: unknown) => void
    refreshUser.mockReturnValueOnce(new Promise((resolve) => { resolveUser = resolve }))

    const wrapper = mountDashboard()
    await flushPromises()

    // Even while refreshUser is still pending, dashboard stats have already fired and rendered.
    expect(refreshUser).toHaveBeenCalledTimes(1)
    expect(getDashboardStats).toHaveBeenCalledTimes(1)
    expect(wrapper.get('[data-test="dashboard-stats"]').text()).toBe('123')

    resolveUser(authState.user)
    await flushPromises()
  })

  it('paints cached dashboard instantly on return (0ms, no skeleton flash) while refreshing silently in background', async () => {
    const first = mountDashboard()
    await flushPromises()
    expect(first.get('[data-test="dashboard-stats"]').text()).toBe('123')
    first.unmount()

    let resolveNextStats!: (val: { total_requests: number }) => void
    getDashboardStats.mockReturnValueOnce(new Promise((resolve) => { resolveNextStats = resolve }))

    const second = mountDashboard()
    // Before the network request resolves, cached stats render immediately with zero skeleton!
    expect(second.find('[data-test="skeleton"]').exists()).toBe(false)
    expect(second.get('[data-test="dashboard-stats"]').text()).toBe('123')
    expect(second.get('[data-test="dashboard-charts"]').attributes('data-loading')).toBe('false')
    expect(second.get('[data-test="dashboard-recent"]').attributes('data-loading')).toBe('false')

    resolveNextStats({ total_requests: 456 })
    await flushPromises()
    expect(second.get('[data-test="dashboard-stats"]').text()).toBe('456')
  })

  it('isolates SWR cache by user.id so switching users never leaks previous user stats', async () => {
    const first = mountDashboard()
    await flushPromises()
    expect(first.get('[data-test="dashboard-stats"]').text()).toBe('123')
    first.unmount()

    // Switch to another user before remounting
    authState.user = { id: 202, username: 'bob', email: 'bob@example.com', balance: 5 }
    let resolveBobStats!: (val: { total_requests: number }) => void
    getDashboardStats.mockReturnValueOnce(new Promise((resolve) => { resolveBobStats = resolve }))

    const bobView = mountDashboard()
    // Must NOT show Alice's cached 123 stats; shows skeleton while Bob's stats load.
    expect(bobView.find('[data-test="dashboard-stats"]').exists()).toBe(false)
    await nextTick()
    expect(bobView.find('[data-test="skeleton"]').exists()).toBe(true)

    resolveBobStats({ total_requests: 7 })
    await flushPromises()
    expect(bobView.get('[data-test="dashboard-stats"]').text()).toBe('7')
  })

  it('evicts expired cache entries and does not revive stale fields on partial patch', () => {
    vi.useFakeTimers()
    try {
      const start = new Date('2026-12-06T00:00:00Z')
      vi.setSystemTime(start)
      setDashboardCache(101, {
        stats: { total_requests: 12 } as any,
        chartsKey: 'k1',
        trendData: [{ date: '2026-12-01', requests: 12 } as any],
      })
      expect(getDashboardCache(101)?.trendData).toHaveLength(1)

      // Advance past the 5-minute SWR TTL
      vi.setSystemTime(new Date(start.getTime() + 6 * 60 * 1000))
      expect(getDashboardCache(101)).toBeNull()

      // Patching only stats after expiry must NOT revive the expired trendData
      setDashboardCache(101, { stats: { total_requests: 99 } as any })
      const refreshed = getDashboardCache(101)
      expect(refreshed?.stats?.total_requests).toBe(99)
      expect(refreshed?.chartsKey).toBe('')
      expect(refreshed?.trendData).toEqual([])
    } finally {
      vi.useRealTimers()
    }
  })
})

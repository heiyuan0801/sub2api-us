import { beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, h } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import enRewards from '@/i18n/locales/en/rewards'
import UserRewardActivitiesView from '../RewardActivitiesView.vue'
import AdminRewardActivitiesView from '../../admin/RewardActivitiesView.vue'
import type { RewardActivityConfig, RewardActivityStatus } from '@/api/rewardActivities'

const {
  getRewardActivityStatus,
  claimReward,
  getRewardActivityConfig,
  saveRewardActivityConfig,
  listRewardActivityClaims,
  getFestival,
  manageFestival,
  showError,
  showSuccess,
  refreshUser,
} = vi.hoisted(() => ({
  getRewardActivityStatus: vi.fn(),
  claimReward: vi.fn(),
  getRewardActivityConfig: vi.fn(),
  saveRewardActivityConfig: vi.fn(),
  listRewardActivityClaims: vi.fn(),
  getFestival: vi.fn(),
  manageFestival: vi.fn(),
  showError: vi.fn(),
  showSuccess: vi.fn(),
  refreshUser: vi.fn(),
}))

vi.mock('@/api/rewardActivities', () => ({
  getRewardActivityStatus,
  claimReward,
  getRewardActivityConfig,
  saveRewardActivityConfig,
  listRewardActivityClaims,
}))

vi.mock('@/api/festival', () => ({
  getFestival,
  manageFestival,
}))

vi.mock('@/stores', () => ({
  useAppStore: () => ({ showError, showSuccess }),
  useAuthStore: () => ({ refreshUser }),
}))

const AppLayoutStub = defineComponent({
  name: 'AppLayout',
  setup(_, { slots }) {
    return () => h('div', slots.default?.())
  },
})

const RouterLinkStub = defineComponent({
  name: 'RouterLink',
  props: { to: { type: String, required: true } },
  setup(props, { slots }) {
    return () => h('a', { href: props.to }, slots.default?.())
  },
})

const createTestI18n = () =>
  createI18n({
    legacy: false,
    locale: 'en',
    messages: { en: { rewards: enRewards } },
  })

function sampleStatus(overrides?: Partial<RewardActivityStatus>): RewardActivityStatus {
  return {
    config: {
      check_in: {
        enabled: true,
        threshold_cents: 200,
        min_reward_cents: 5,
        max_reward_cents: 20,
      },
      wheel: {
        enabled: true,
        threshold_cents: 500,
        daily_limit: 3,
        prizes: [
          { name: 'Candy Cane', reward_cents: 10 },
          { name: 'Holiday Bell', reward_cents: 20 },
          { name: 'Grand Holiday Prize', reward_cents: 2500 },
        ],
      },
    },
    day: '2026-12-23',
    spent_cents: 350,
    checked_in: false,
    draws_used: 0,
    draw_spend_used_cents: 0,
    draws_available: 0,
    history: [
      {
        id: 1,
        user_id: 42,
        day: '2026-12-22',
        kind: 'check_in',
        reward_cents: 15,
        prize_index: -1,
        prize_name: '',
        created_at: '2026-12-22T10:00:00Z',
      },
      {
        id: 2,
        user_id: 42,
        day: '2026-12-22',
        kind: 'wheel',
        reward_cents: 100,
        prize_index: 2,
        prize_name: 'Surprise Stocking',
        created_at: '2026-12-22T11:00:00Z',
      },
    ],
    ...overrides,
  }
}

function sampleAdminConfig(): RewardActivityConfig {
  return {
    check_in: {
      enabled: true,
      threshold_cents: 200,
      min_reward_cents: 10,
      max_reward_cents: 30,
    },
    wheel: {
      enabled: true,
      threshold_cents: 500,
      daily_limit: 3,
      prizes: [
        { name: 'Try Again', reward_cents: 0, weight: 3000 },
        { name: 'Spark Credit', reward_cents: 10, weight: 5000 },
        { name: 'Pro Credit', reward_cents: 100, weight: 2000 },
      ],
    },
  }
}

describe('RewardActivitiesView (user & admin)', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    refreshUser.mockResolvedValue({})
    getFestival.mockResolvedValue(null)
    manageFestival.mockResolvedValue(null)
    window.matchMedia = vi.fn().mockReturnValue({ matches: true }) as unknown as typeof window.matchMedia
  })

  it('renders USD currency amounts, prize badges alongside custom prize names, next-draw progress, and history filter', async () => {
    getRewardActivityStatus.mockResolvedValue(sampleStatus())

    const wrapper = mount(UserRewardActivitiesView, {
      global: {
        plugins: [createTestI18n()],
        stubs: { AppLayout: AppLayoutStub, RouterLink: RouterLinkStub, Icon: true },
      },
    })
    await flushPromises()

    const text = wrapper.text()
    expect(text).toContain('$3.50')
    expect(text).toContain('$0.05 – $0.20')
    // Custom prize names must still display explicit USD values
    expect(text).toContain('Candy Cane')
    expect(text).toContain('+$0.10')
    expect(text).toContain('Grand Holiday Prize')
    expect(text).toContain('+$25.00')
    // Next-draw progress shows $3.50 / $5.00 and $1.50 more
    expect(text).toContain('$3.50 / $5.00')
    expect(text).toContain('$1.50 more to qualify')
    // History total ($0.15 + $1.00 = $1.15)
    expect(text).toContain('+$1.15')

    // History filter switches to check-in only
    const checkInTab = wrapper.findAll('[role="tab"]').find((el) => el.text() === 'Daily Check-in')
    expect(checkInTab).toBeDefined()
    await checkInTab!.trigger('click')
    expect(wrapper.findAll('tbody tr')).toHaveLength(1)
    expect(wrapper.text()).toContain('+$0.15')

    wrapper.unmount()
  })

  it('spins the wheel, highlights winning prize, refreshes balance, and displays win banner', async () => {
    getRewardActivityStatus
      .mockResolvedValueOnce(sampleStatus({ spent_cents: 600, draws_available: 1 }))
      .mockResolvedValueOnce(sampleStatus({ spent_cents: 600, draws_used: 1, draw_spend_used_cents: 500, draws_available: 0 }))

    claimReward.mockResolvedValue({
      id: 99,
      user_id: 42,
      day: '2026-12-23',
      kind: 'wheel',
      reward_cents: 2500,
      prize_index: 2,
      prize_name: 'Grand Holiday Prize',
      created_at: '2026-12-23T12:00:00Z',
    })

    const wrapper = mount(UserRewardActivitiesView, {
      global: {
        plugins: [createTestI18n()],
        stubs: { AppLayout: AppLayoutStub, RouterLink: RouterLinkStub, Icon: true },
      },
    })
    await flushPromises()

    const spinBtn = wrapper.findAll('button').find((btn) => btn.text().includes('Spin the wheel'))
    expect(spinBtn).toBeDefined()
    await spinBtn!.trigger('click')
    await flushPromises()

    expect(claimReward).toHaveBeenCalledWith('wheel', expect.any(String))
    expect(refreshUser).toHaveBeenCalledTimes(1)
    expect(wrapper.text()).toContain('Congratulations!')
    expect(wrapper.text()).toContain('Added $25.00 to your balance')

    wrapper.unmount()
  })

  it('shows active festival override warning, live EV cashback rate, and one-click presets in admin view', async () => {
    getRewardActivityConfig.mockResolvedValue(sampleAdminConfig())
    listRewardActivityClaims.mockResolvedValue(sampleStatus().history)
    manageFestival.mockResolvedValue({
      now: '2026-12-23T08:00:00Z',
      config: {
        key: 'christmas-2026',
        title: 'Christmas Holiday Gala 2026',
        enabled: true,
        archived: false,
        paused: false,
        starts_at: '2026-12-20T00:00:00Z',
        ends_at: '2027-01-02T00:00:00Z',
      },
    })

    const wrapper = mount(AdminRewardActivitiesView, {
      global: {
        plugins: [createTestI18n()],
        stubs: { AppLayout: AppLayoutStub, RouterLink: RouterLinkStub, Icon: true },
      },
    })
    await flushPromises()

    const text = wrapper.text()
    expect(text).toContain('Christmas Holiday Gala 2026')
    // EV = (0*3000 + 0.1*5000 + 1.0*2000) / 10000 = $0.250, cashback = 0.25 / 5.0 = 5.0%
    expect(text).toContain('$0.250')
    expect(text).toContain('5.0%')
    expect(text).toContain('+$1.15')

    // Apply Standard (~6%) preset and verify EV updates to $0.300 (6.0%) and unsaved indicator appears
    const presetBtn = wrapper.findAll('button').find((btn) => btn.text().includes('Standard (~6%)'))
    expect(presetBtn).toBeDefined()
    await presetBtn!.trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('$0.300')
    expect(wrapper.text()).toContain('6.0%')
    expect(wrapper.text()).toContain('Unsaved changes')

    wrapper.unmount()
  })
})

import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import UserDashboardStats from '../UserDashboardStats.vue'
import type { UserDashboardStats as UserStatsType } from '@/api/usage'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string, params?: Record<string, string>) => {
      if (key === 'dashboard.trialCreditNotice.balanceTag' && params) {
        return `Includes $${params.amount} trial credit · Only in: ${params.groups}`
      }
      return key
    },
  }),
}))

const baseStats = {
  total_api_keys: 2,
  active_api_keys: 1,
  today_requests: 0,
  total_requests: 0,
  today_tokens: 0,
  today_input_tokens: 0,
  today_output_tokens: 0,
  today_cache_creation_tokens: 0,
  today_cache_read_tokens: 0,
  total_tokens: 0,
  total_input_tokens: 0,
  total_output_tokens: 0,
  total_cache_creation_tokens: 0,
  total_cache_read_tokens: 0,
  today_cost: 0,
  today_actual_cost: 0,
  total_cost: 0,
  total_actual_cost: 0,
  rpm: 0,
  tpm: 0,
  average_duration_ms: 0,
} as UserStatsType

describe('UserDashboardStats trial credit allowed groups hint', () => {
  it('displays remaining trial credit and allowed group names inside the balance card', () => {
    const wrapper = mount(UserDashboardStats, {
      props: {
        stats: baseStats,
        balance: 5,
        isSimple: false,
        trialCreditStatus: {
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
          allowed_group_ids: [1, 2],
          allowed_groups: [
            { id: 1, name: 'Trial Claude', platform: 'anthropic' },
            { id: 2, name: 'Trial GPT', platform: 'openai' },
          ],
        },
      },
      global: { stubs: { Icon: true } },
    })

    const hint = wrapper.get('[data-testid="dashboard-trial-credit-groups-hint"]')
    expect(hint.text()).toContain('$5.00')
    expect(hint.text()).toContain('Trial Claude, Trial GPT')
  })

  it('hides the hint when allowed_groups is empty or remaining trial credit is 0', () => {
    const wrapper = mount(UserDashboardStats, {
      props: {
        stats: baseStats,
        balance: 5,
        isSimple: false,
        trialCreditStatus: {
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
          allowed_group_ids: [],
          allowed_groups: [],
        },
      },
      global: { stubs: { Icon: true } },
    })

    expect(wrapper.find('[data-testid="dashboard-trial-credit-groups-hint"]').exists()).toBe(false)
  })
})

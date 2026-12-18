import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import ProfileView from '@/views/user/ProfileView.vue'

const {
  fetchPublicSettingsMock,
  refreshUserMock,
  authState
} = vi.hoisted(() => ({
  fetchPublicSettingsMock: vi.fn(),
  refreshUserMock: vi.fn(),
  authState: {
    user: null as Record<string, unknown> | null,
    refreshUser: vi.fn()
  }
}))

vi.mock('@/api/festival', () => ({ getBadges: async () => ['圣诞星收藏家'] }))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => authState
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    fetchPublicSettings: fetchPublicSettingsMock
  })
}))

vi.mock('@/utils/format', () => ({
  formatDate: () => 'April 2026'
}))

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key
    })
  }
})

describe('ProfileView', () => {
  beforeEach(() => {
    refreshUserMock.mockReset()
    fetchPublicSettingsMock.mockReset()
    refreshUserMock.mockResolvedValue(undefined)
    authState.refreshUser = refreshUserMock
    authState.user = {
      id: 1,
      username: 'alice',
      email: 'alice@example.com',
      role: 'user',
      balance: 10,
      concurrency: 2,
      status: 'active',
      allowed_groups: null,
      balance_notify_enabled: true,
      balance_notify_threshold: null,
      balance_notify_extra_emails: [],
      created_at: '2026-04-20T00:00:00Z',
      updated_at: '2026-04-20T00:00:00Z'
    }
    fetchPublicSettingsMock.mockResolvedValue({
      contact_info: '',
      balance_low_notify_enabled: false,
      balance_low_notify_threshold: 0,
      google_oauth_enabled: true,
      github_oauth_enabled: true,
      linuxdo_oauth_enabled: false,
      dingtalk_oauth_enabled: false,
      wechat_oauth_enabled: false,
      wechat_oauth_open_enabled: false,
      wechat_oauth_mp_enabled: false,
      oidc_oauth_enabled: false,
      oidc_oauth_provider_name: 'OIDC',
      totp_enabled: true,
      passkey_enabled: true
    })
  })

  it('renders the simplified single-column profile shell without separate stat cards', async () => {
    const wrapper = mount(ProfileView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          StatCard: { template: '<div class="stat-card" />' },
          ProfileInfoCard: {
            props: [
              'googleEnabled',
              'githubEnabled',
              'linuxdoEnabled',
              'dingtalkEnabled',
              'wechatEnabled',
              'oidcEnabled',
            ],
            template:
              '<div data-testid="profile-info-card" :data-google="String(googleEnabled)" :data-github="String(githubEnabled)" :data-linuxdo="String(linuxdoEnabled)" :data-wechat="String(wechatEnabled)" />',
          },
          ProfileBillingCard: { template: '<div data-testid="profile-billing-card" />' },
          ProfileBalanceNotifyCard: { template: '<div data-testid="profile-balance-notify-card" />' },
          ProfilePasswordForm: { template: '<div data-testid="profile-password-form" />' },
          ProfileTotpCard: { template: '<div data-testid="profile-totp-card" />' },
          ProfilePasskeyCard: {
            props: ['enabled'],
            template: '<div data-testid="profile-passkey-card" :data-enabled="String(enabled)" />',
          },
          ProfileGdprCard: { template: '<div data-testid="profile-gdpr-card" />' },
          Icon: true
        }
      }
    })

    await flushPromises()

    expect(wrapper.text()).toContain('圣诞星收藏家')
    expect(wrapper.findAll('.stat-card')).toHaveLength(0)
    expect(wrapper.get('[data-testid="profile-shell"]').exists()).toBe(true)
    const infoCard = wrapper.get('[data-testid="profile-info-card"]')
    expect(infoCard.attributes('data-google')).toBe('true')
    expect(infoCard.attributes('data-github')).toBe('true')
    expect(infoCard.attributes('data-linuxdo')).toBe('false')
    expect(infoCard.attributes('data-wechat')).toBe('false')
    expect(wrapper.get('[data-testid="profile-shell"]').html()).toContain('profile-billing-card')
    expect(wrapper.get('[data-testid="profile-shell"]').html()).toContain('profile-password-form')
    expect(wrapper.get('[data-testid="profile-shell"]').html()).toContain('profile-totp-card')
    expect(wrapper.get('[data-testid="profile-passkey-card"]').attributes('data-enabled')).toBe('true')
    expect(wrapper.get('[data-testid="profile-shell"]').html()).toContain('profile-gdpr-card')
  })
})

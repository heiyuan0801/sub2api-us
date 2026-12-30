import { flushPromises, mount } from '@vue/test-utils'
import { reactive } from 'vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import MobileOAuthAuthorizeView from '../MobileOAuthAuthorizeView.vue'

const challenge = 'A'.repeat(43)
const state = vi.hoisted(() => ({
  route: null as unknown as { fullPath: string; query: Record<string, string> },
  user: { id: 42, email: 'mobile@openmo.dev', username: 'OpenMo' },
  decide: vi.fn()
}))

vi.mock('vue-router', () => ({ useRoute: () => state.route }))
vi.mock('vue-i18n', () => ({
  createI18n: () => ({ global: { t: (key: string) => key } }),
  useI18n: () => ({ t: (key: string) => key })
}))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ user: state.user }) }))
vi.mock('@/api/mobileAuth', () => ({
  mobileAuthAPI: {
    decide: (...args: unknown[]) => state.decide(...args)
  }
}))

const originalLocation = window.location

function setQuery(query: Record<string, string>) {
  const qs = new URLSearchParams(query).toString()
  state.route = reactive({ fullPath: '/oauth/authorize?' + qs, query })
}

function mountView() {
  return mount(MobileOAuthAuthorizeView, {
    global: {
      stubs: {
        AuthLayout: { template: '<div><slot /></div>' },
        UIcon: true,
        Button: {
          props: ['disabled'],
          template: '<button :disabled="disabled" @click="$emit(\'click\')"><slot /></button>'
        }
      }
    }
  })
}

describe('MobileOAuthAuthorizeView', () => {
  const assign = vi.fn()

  beforeEach(() => {
    vi.clearAllMocks()
    Object.defineProperty(window, 'location', {
      configurable: true,
      value: { ...originalLocation, assign }
    })
  })

  afterEach(() => {
    Object.defineProperty(window, 'location', { configurable: true, value: originalLocation })
  })

  it('approves valid openmo-ios request and redirects to openmo://auth callback', async () => {
    setQuery({
      response_type: 'code',
      client_id: 'openmo-ios',
      redirect_uri: 'openmo://auth',
      state: 'xyz-state',
      code_challenge: challenge,
      code_challenge_method: 'S256',
      scope: 'profile offline_access devices billing:read'
    })
    state.decide.mockResolvedValue({
      status: 'approved',
      redirect_url: 'openmo://auth?code=omc_test&state=xyz-state'
    })

    const wrapper = mountView()
    expect(wrapper.get('[data-testid="client-label"]').text()).toContain('mobileAuth.clientIos')
    expect(wrapper.get('[data-testid="account"]').text()).toContain('mobile@openmo.dev')

    await wrapper.get('[data-testid="approve"]').trigger('click')
    await flushPromises()

    expect(state.decide).toHaveBeenCalledWith(
      {
        response_type: 'code',
        client_id: 'openmo-ios',
        redirect_uri: 'openmo://auth',
        state: 'xyz-state',
        code_challenge: challenge,
        code_challenge_method: 'S256',
        scope: 'profile offline_access devices billing:read'
      },
      true
    )
    expect(assign).toHaveBeenCalledWith('openmo://auth?code=omc_test&state=xyz-state')
    expect(wrapper.get('[data-testid="return-app"]').attributes('href')).toBe(
      'openmo://auth?code=omc_test&state=xyz-state'
    )
  })

  it('denies request and redirects with access_denied', async () => {
    setQuery({
      response_type: 'code',
      client_id: 'openmo-android',
      redirect_uri: 'openmo://auth',
      state: 'deny-state',
      code_challenge: challenge,
      code_challenge_method: 'S256',
      scope: 'profile'
    })
    state.decide.mockResolvedValue({
      status: 'denied',
      redirect_url: 'openmo://auth?error=access_denied&state=deny-state'
    })

    const wrapper = mountView()
    await wrapper.get('[data-testid="deny"]').trigger('click')
    await flushPromises()

    expect(state.decide).toHaveBeenCalledWith(expect.objectContaining({ client_id: 'openmo-android' }), false)
    expect(assign).toHaveBeenCalledWith('openmo://auth?error=access_denied&state=deny-state')
  })

  it('rejects invalid client_id or redirect_uri without submitting', () => {
    setQuery({
      response_type: 'code',
      client_id: 'unknown-client',
      redirect_uri: 'https://evil.invalid/cb',
      state: 'bad',
      code_challenge: challenge,
      code_challenge_method: 'S256'
    })

    const wrapper = mountView()
    expect(wrapper.text()).toContain('mobileAuth.invalid')
    expect(wrapper.find('[data-testid="approve"]').exists()).toBe(false)
  })
})

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import LoginView from '../LoginView.vue'
import EmailOAuthButtons from '@/components/auth/EmailOAuthButtons.vue'
import LinuxDoOAuthSection from '@/components/auth/LinuxDoOAuthSection.vue'
import OidcOAuthSection from '@/components/auth/OidcOAuthSection.vue'
import DingTalkOAuthSection from '@/components/auth/DingTalkOAuthSection.vue'
import WechatOAuthSection from '@/components/auth/WechatOAuthSection.vue'
import OAuthCallbackView from '../OAuthCallbackView.vue'

const { route, login, login2FA, push, replace, exchangeCompletion } = vi.hoisted(() => ({
  route: { path: '/login', query: {} as Record<string, unknown> },
  login: vi.fn(), login2FA: vi.fn(), push: vi.fn(), replace: vi.fn(), exchangeCompletion: vi.fn()
}))
vi.mock('vue-router', () => ({ useRoute: () => route, useRouter: () => ({ push, replace, currentRoute: { value: route } }) }))
vi.mock('vue-i18n', () => ({
  createI18n: () => ({ global: { t: (key: string) => key } }),
  useI18n: () => ({ t: (key: string) => key, locale: { value: 'en' } })
}))
vi.mock('@/stores', () => ({
  useAuthStore: () => ({ login, loginWithPasskey: vi.fn(), login2FA, setToken: vi.fn() }),
  useAppStore: () => ({ showError: vi.fn(), showSuccess: vi.fn(), showWarning: vi.fn(), cachedPublicSettings: {}, publicSettingsLoaded: true })
}))
vi.mock('@/api/client', () => ({ apiClient: { post: vi.fn() } }))
vi.mock('@/api/auth', async () => {
  const actual = await vi.importActual<typeof import('@/api/auth')>('@/api/auth')
  return {
    ...actual,
    getPublicSettings: vi.fn().mockResolvedValue({ registration_enabled: false }),
    resolveWeChatOAuthStart: () => ({ mode: 'open' }),
    exchangePendingOAuthCompletion: exchangeCompletion,
    persistOAuthTokenContext: vi.fn()
  }
})
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard: vi.fn() }) }))

const mcpAuthorizationPath = '/oauth/mcp/authorize?' + new URLSearchParams({
  response_type: 'code', client_id: 'desktop', redirect_uri: 'http://127.0.0.1:54321/callback',
  resource: 'https://api.example.com/api/v1/mcp', state: 'opaque+a&b=c',
  code_challenge: 'a'.repeat(43), code_challenge_method: 'S256'
}).toString()
const mounted: ReturnType<typeof mount>[] = []
const originalLocation = window.location
beforeEach(() => {
  vi.clearAllMocks()
  route.path = '/login'
  route.query = {}
  login.mockResolvedValue({})
  Object.defineProperty(window, 'location', { configurable: true, value: { ...originalLocation, href: 'https://platform.example.com/auth/callback', hash: '' } })
})
afterEach(() => {
  mounted.splice(0).forEach(wrapper => wrapper.unmount())
  Object.defineProperty(window, 'location', { configurable: true, value: originalLocation })
})

const mobileAuthorizationPath = '/oauth/authorize?' + new URLSearchParams({
  response_type: 'code', client_id: 'openmo-ios', redirect_uri: 'openmo://auth',
  state: 'mobile-state', code_challenge: 'a'.repeat(43), code_challenge_method: 'S256',
  scope: 'profile offline_access devices billing:read'
}).toString()

describe.each([
  ['MCP', mcpAuthorizationPath],
  ['Desktop', '/desktop/authorize?request_id=' + 'a'.repeat(43)],
  ['Mobile', mobileAuthorizationPath]
])('%s authorization through existing sign-in flows', (_name, authorizationPath) => {
  beforeEach(() => {
    route.query = { redirect: authorizationPath }
  })
  it.each([true, false])('returns to the original request after password login (2FA=%s)', async secondFactor => {
    if (secondFactor) login.mockResolvedValueOnce({ requires_2fa: true, temp_token: 'test-request' })
    const wrapper = mount(LoginView, {
      global: { stubs: {
        AuthLayout: { template: '<div><slot /><slot name="footer" /></div>' },
        DingTalkOAuthSection: true, EmailOAuthButtons: true, Icon: true, LinuxDoOAuthSection: true,
        LoginAgreementPrompt: true, OidcOAuthSection: true, RouterLink: true,
        TotpLoginModal: {
          template: '<button id="verify" @click="$emit(\'verify\', \'000000\')"></button>',
          methods: { setVerifying: vi.fn() }
        },
        TurnstileWidget: true, WechatOAuthSection: true
      } }
    })
    mounted.push(wrapper)
    await flushPromises()
    await wrapper.get('#email').setValue('user@example.com')
    await wrapper.get('#password').setValue('local-test-password')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(login).toHaveBeenCalledTimes(1)
    if (secondFactor) {
      expect(push).not.toHaveBeenCalled()
      await wrapper.get('#verify').trigger('click')
      await flushPromises()
      expect(login2FA).toHaveBeenCalledWith('test-request', '000000')
    }
    expect(push).toHaveBeenCalledWith(authorizationPath)
  })

  it.each([
    ['github', EmailOAuthButtons, { githubEnabled: true }],
    ['google', EmailOAuthButtons, { googleEnabled: true }],
    ['linuxdo', LinuxDoOAuthSection, {}],
    ['oidc', OidcOAuthSection, {}],
    ['dingtalk', DingTalkOAuthSection, {}],
    ['wechat', WechatOAuthSection, {}]
  ] as const)('preserves the entire return path when starting %s sign-in', async (provider, component, props) => {
    const wrapper = mount(component, { props, global: { stubs: { Icon: true } } })
    mounted.push(wrapper)
    await wrapper.get('button').trigger('click')
    const event = wrapper.emitted('start')?.[0]?.[0] as { provider: string; params: Record<string, string> }
    expect(event.provider).toBe(provider)
    expect(event.params.redirect).toBe(authorizationPath)
    const { buildOAuthLoginStartURL } = await import('@/api/auth')
    const start = new URL(buildOAuthLoginStartURL(event), 'https://platform.example.com')
    expect(start.searchParams.get('redirect')).toBe(authorizationPath)
  })

  it('returns from successful social sign-in to the intact OAuth consent request', async () => {
    route.path = '/auth/oauth/callback'
    route.query = {}
    exchangeCompletion.mockResolvedValue({ access_token: 'test-session', redirect: authorizationPath })
    const wrapper = mount(OAuthCallbackView)
    mounted.push(wrapper)
    await flushPromises()
    expect(replace).toHaveBeenCalledWith(authorizationPath)
  })
})

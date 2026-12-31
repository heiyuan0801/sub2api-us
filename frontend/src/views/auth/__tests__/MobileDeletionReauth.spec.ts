import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import MobileDeletionReauth from '../MobileDeletionReauth.vue'

const session = vi.hoisted(() => ({
  state: 's'.repeat(43),
  reauth: vi.fn(),
  logout: vi.fn(),
  replace: vi.fn()
}))
vi.mock('vue-i18n', () => ({
  createI18n: () => ({ global: { t: (key: string) => key } }),
  useI18n: () => ({ t: (key: string) => key })
}))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ user: { id: 42 }, logout: session.logout }) }))
vi.mock('@/api/mobileAuth', () => ({ mobileAuthAPI: { deletionReauth: session.reauth } }))
vi.mock('vue-router', () => ({
  useRoute: () => ({ query: { client_id: 'openmo-ios', state: session.state, redirect_uri: 'openmo://auth' } }),
  useRouter: () => ({ replace: session.replace })
}))

function render() {
  return mount(MobileDeletionReauth, { global: { stubs: {
    AuthLayout: { template: '<div><slot /></div>' },
    Button: { template: '<button><slot /></button>' }
  } } })
}

describe('mobile deletion proof', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    session.state = 's'.repeat(43)
  })

  it('refuses an invalid state before requesting account details', async () => {
    session.state = 'short'
    const view = render()
    await flushPromises()
    expect(view.text()).toContain('mobileAuth.wrongAccount')
    expect(session.reauth).not.toHaveBeenCalled()
  })

  it('verifies in the website and rejects a mismatched callback without leaving the page', async () => {
    session.reauth.mockResolvedValueOnce({ password_required: true, totp_required: true })
      .mockResolvedValueOnce({ redirect_url: 'https://invalid.example/' })
    const view = render()
    await flushPromises()
    const fields = view.findAll('input')
    expect(fields).toHaveLength(2)
    await fields[0].setValue('test-password')
    await fields[1].setValue('123456')
    await view.get('form').trigger('submit')
    await flushPromises()
    expect(session.reauth).toHaveBeenLastCalledWith(expect.objectContaining({ state: session.state }),
      { approve: true, password: 'test-password', totp_code: '123456' })
    expect(view.text()).toContain('mobileAuth.verifyFailed')
    expect(fields.every(input => input.element.value === '')).toBe(true)
    expect(session.logout).not.toHaveBeenCalled()
  })
})

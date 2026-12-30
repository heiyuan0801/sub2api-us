import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { reactive } from 'vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import DesktopAuthorizeView from '../DesktopAuthorizeView.vue'

const { post, state } = vi.hoisted(() => ({
  post: vi.fn(),
  state: { route: {} as { query: Record<string, unknown>; fullPath: string; hash: string } }
}))
vi.mock('@/components/layout/AuthLayout.vue', () => ({ default: { template: '<div><slot /></div>' } }))
vi.mock('vue-router', () => ({ useRoute: () => state.route }))
vi.mock('@/api/client', () => ({ apiClient: { post } }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ user: { id: 18, email: 'user@example.test' } }) }))
vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string, params?: { time: string }) => params?.time || key })
}))

const id = 'a'.repeat(43)
const pending = { data: { status: 'pending', user_code: 'ABCD-1234', expires_in: 65 } }
let wrapper: VueWrapper

async function render() {
  wrapper = mount(DesktopAuthorizeView, {
    global: { stubs: { UIcon: true } }
  })
  await flushPromises()
}

beforeEach(() => {
  vi.useFakeTimers({ toFake: ['Date', 'setInterval', 'clearInterval'] })
  state.route = reactive({ fullPath: '/desktop/authorize?request_id=' + id, query: { request_id: id }, hash: '' })
  localStorage.setItem('auth_user', JSON.stringify({ id: 18 }))
  post.mockReset()
  post.mockResolvedValue(pending)
})

afterEach(() => {
  wrapper?.unmount()
  localStorage.removeItem('auth_user')
  vi.useRealTimers()
})

describe('OpenMo Desktop approval', () => {
  it.each([
    ['approve', true, 'approved'],
    ['deny', false, 'denied']
  ] as const)('submits one explicit %s decision for the displayed request', async (button, approve, result) => {
    await render()
    expect(post).toHaveBeenCalledTimes(1)
    expect(post).toHaveBeenCalledWith('/auth/desktop/info', { request_id: id })
    expect(wrapper.get('[data-testid="account"]').text()).toBe('user@example.test')
    expect(wrapper.get('[data-testid="confirmation-code"]').text()).toBe('ABCD-1234')
    expect(wrapper.get('[role=timer]').text()).toContain('1:05')
    expect(wrapper.text()).toContain('desktopAuth.access')
    expect(wrapper.text()).toContain('desktopAuth.confirm')
    expect(wrapper.text()).not.toContain(id)
    let finish!: (response: unknown) => void
    post.mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
    const target = wrapper.get(`[data-testid="${button}"]`)
    await target.trigger('click')
    await target.trigger('click')
    expect(post).toHaveBeenCalledTimes(2)
    expect(post).toHaveBeenLastCalledWith('/auth/desktop/decision', { request_id: id, approve })
    expect(wrapper.findAll('button:disabled')).toHaveLength(2)
    finish({ data: { status: result } })
    await flushPromises()
    expect(wrapper.text()).toContain('desktopAuth.' + result)
    expect(wrapper.find('button').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('ABCD-1234')
  })

  it.each([{}, { request_id: 'a' }, { request_id: [id, id] }, { request_id: id + '=' }, { request_id: id, redirect_uri: 'https://example.com/' }])(
    'does not send malformed or extra parameters (%o)', async query => {
      state.route.query = query
      await render()
      expect(post).not.toHaveBeenCalled()
      expect(wrapper.text()).toContain('desktopAuth.invalid')
      expect(wrapper.find('button').exists()).toBe(false)
    }
  )

  it.each(['approved', 'denied', 'expired'])('does not reopen a %s request', async status => {
    post.mockResolvedValueOnce({ data: { status } })
    await render()
    expect(wrapper.text()).toContain('desktopAuth.' + status)
    expect(wrapper.find('button').exists()).toBe(false)
  })

  it('expires locally and checks wall time again if the timer was suspended', async () => {
    await render()
    vi.setSystemTime(Date.now() + 66000)
    await wrapper.get('[data-testid="approve"]').trigger('click')
    expect(post).toHaveBeenCalledTimes(1)
    expect(wrapper.text()).toContain('desktopAuth.expired')
    expect(wrapper.find('button').exists()).toBe(false)
  })

  it('counts down without granting access', async () => {
    await render()
    await vi.advanceTimersByTimeAsync(65000)
    expect(wrapper.text()).toContain('desktopAuth.expired')
    expect(post).toHaveBeenCalledTimes(1)
  })

  it('fails closed after an account switch in another tab', async () => {
    await render()
    localStorage.setItem('auth_user', JSON.stringify({ id: 20 }))
    await wrapper.get('[data-testid="approve"]').trigger('click')
    expect(post).toHaveBeenCalledTimes(1)
    expect(wrapper.text()).toContain('desktopAuth.changed')
  })

  it('only rechecks the status after a failed decision and never resends it automatically', async () => {
    await render()
    post.mockRejectedValueOnce(new Error('offline'))
    await wrapper.get('[data-testid="approve"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[role=alert]').text()).toContain('desktopAuth.failed')
    post.mockResolvedValueOnce({ data: { status: 'approved' } })
    await wrapper.get('button').trigger('click')
    await flushPromises()
    expect(post).toHaveBeenCalledTimes(3)
    expect(post).toHaveBeenLastCalledWith('/auth/desktop/info', { request_id: id })
    expect(wrapper.text()).toContain('desktopAuth.approved')
  })

  it('ignores an old response when the request changes', async () => {
    let resolveFirst!: (response: unknown) => void
    post.mockImplementationOnce(() => new Promise(resolve => { resolveFirst = resolve }))
    await render()
    state.route.query = { request_id: 'b'.repeat(43) }
    state.route.fullPath = '/desktop/authorize?request_id=' + state.route.query.request_id
    await flushPromises()
    resolveFirst({ data: { status: 'approved' } })
    await flushPromises()
    expect(wrapper.get('[data-testid="confirmation-code"]').text()).toBe('ABCD-1234')
    expect(post).toHaveBeenCalledTimes(2)
  })
})

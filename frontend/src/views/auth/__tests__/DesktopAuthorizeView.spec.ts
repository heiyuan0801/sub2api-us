import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { reactive } from 'vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import DesktopAuthorizeView from '../DesktopAuthorizeView.vue'

const { get, post, state } = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
  state: { route: {} as { query: Record<string, unknown>; fullPath: string; hash: string } }
}))
vi.mock('@/components/layout/AuthLayout.vue', () => ({ default: { template: '<div><slot /></div>' } }))
vi.mock('vue-router', () => ({ useRoute: () => state.route }))
vi.mock('@/api/client', () => ({ apiClient: { get, post } }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ user: { id: 18, email: 'user@example.test' } }) }))
vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string, params?: { time: string }) => params?.time || key })
}))

const id = 'a'.repeat(43)
const pending = { data: { status: 'pending', user_code: 'ABCD-1234', expires_in: 65 } }
const key = { id: 52, name: 'Workstation', group_id: 23, group_name: 'Team Basic', platform: 'openai' }
const otherKey = { id: 81, name: 'Studio', group_id: 29, group_name: 'Creative', platform: 'anthropic' }
const empty = { data: { ...pending.data, model_keys: [] } }
const group = { id: 23, name: 'Team Basic', platform: 'openai', status: 'active' }
const keyCalls = () => post.mock.calls.filter(([path]) => path === '/keys')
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
  get.mockReset().mockResolvedValue({ data: [] })
  post.mockReset()
  post.mockResolvedValue(pending)
})

afterEach(() => {
  wrapper?.unmount()
  localStorage.removeItem('auth_user')
  vi.useRealTimers()
})

describe('OpenMo Desktop approval', () => {
  it('only creates a desktop key by explicit choice and asks for a separate model approval', async () => {
    post.mockResolvedValue(empty)
    get.mockResolvedValueOnce({ data: [
      group,
      { id: 29, name: 'Creative', platform: 'anthropic', status: 'active' },
      { ...group, id: 30, platform: 'gemini' },
      { ...group, id: 31, status: 'inactive' },
    ] })
    await render()
    expect(get).toHaveBeenCalledWith('/groups/available')
    expect(wrapper.findAll('[name=billing-group]')).toHaveLength(2)
    expect(wrapper.text()).toContain('desktopAuth.createHint')
    const create = wrapper.get<HTMLButtonElement>('[data-testid="create-key"]')
    expect(create.element.disabled).toBe(true)
    await wrapper.get('[data-testid="group-23"]').setValue(true)
    expect(keyCalls()).toHaveLength(0)
    let resolveCreation!: (value: unknown) => void
    post.mockResolvedValueOnce(empty)
      .mockImplementationOnce(() => new Promise(resolve => { resolveCreation = resolve }))
      .mockResolvedValueOnce({ data: { ...pending.data, model_keys: [otherKey, key] } })
    await create.trigger('click')
    await create.trigger('click')
    await flushPromises()
    expect(create.element.disabled).toBe(true)
    expect(wrapper.get<HTMLButtonElement>('[data-testid="approve"]').element.disabled).toBe(true)
    expect(keyCalls()).toEqual([['/keys', { name: 'OpenMo Desktop', group_id: 23 },
      { headers: { 'Idempotency-Key': `openmo-desktop-${id}-23` } }]])
    resolveCreation({ data: { id: 52, key: 'never-displayed' } })
    await flushPromises()
    expect(wrapper.text()).not.toContain('never-displayed')
    expect(wrapper.get<HTMLInputElement>('[data-testid="model-key-52"]').element.checked).toBe(true)
    expect(post.mock.calls.map(([url]) => url)).toEqual([
      '/auth/desktop/info', '/auth/desktop/info', '/keys', '/auth/desktop/info'
    ])
    post.mockResolvedValueOnce({ data: { status: 'approved' } })
    await wrapper.get('[data-testid="approve"]').trigger('click')
    expect(post).toHaveBeenLastCalledWith('/auth/desktop/decision', { request_id: id, approve: true, model_key_id: 52 })
  })

  it.each(['groupError', 'noGroups'])('keeps key management, refresh and profile-only login on %s', async reason => {
    post.mockResolvedValueOnce(empty)
    if (reason === 'groupError') get.mockRejectedValueOnce(new Error('offline'))
    await render()
    expect(wrapper.text()).toContain('desktopAuth.' + reason)
    expect(wrapper.find('[data-testid="create-key"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="manage-keys"]').attributes('href')).toBe('/keys')
    expect(wrapper.find('[data-testid="reload-keys"]').exists()).toBe(true)
    await wrapper.get('[data-testid="approve"]').trigger('click')
    expect(post).toHaveBeenLastCalledWith('/auth/desktop/decision', { request_id: id, approve: true })
    expect(keyCalls()).toHaveLength(0)
  })

  it('keeps a stable idempotency key on explicit retries and never sends the key to a decision', async () => {
    get.mockResolvedValueOnce({ data: [group] })
    post.mockResolvedValue(empty)
    await render()
    for (let tryNumber = 0; tryNumber < 2; tryNumber++) {
      post.mockResolvedValueOnce(empty).mockRejectedValueOnce(new Error('offline'))
      await wrapper.get('[data-testid="create-key"]').trigger('click')
      await flushPromises()
      expect(wrapper.get('[role=alert]').text()).toContain('desktopAuth.createFailed')
      expect(keyCalls()).toHaveLength(tryNumber + 1)
    }
    expect(keyCalls()[1]).toEqual(keyCalls()[0])
    await wrapper.get('[data-testid="approve"]').trigger('click')
    expect(post).toHaveBeenLastCalledWith('/auth/desktop/decision', { request_id: id, approve: true })
  })

  it.each([
    ['expired', { status: 'expired' }],
    ['invalid', { ...empty.data, user_code: 'XYZZ-1234' }],
    ['invalid', null],
    ['modelAccess', { ...pending.data, model_keys: [key] }]
  ] as const)('rechecks the request before creating and stops on %s', async (expected, data) => {
    get.mockResolvedValue({ data: [group] })
    post.mockResolvedValueOnce(empty).mockResolvedValueOnce({ data })
    await render()
    await wrapper.get('[data-testid="create-key"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('desktopAuth.' + expected)
    expect(keyCalls()).toHaveLength(0)
  })

  it.each(['before', 'after', 'expired', 'request'])('guards account or request changes %s key creation', async when => {
    get.mockResolvedValue({ data: [group] })
    post.mockResolvedValue(empty)
    await render()
    let complete!: (value: unknown) => void
    if (when !== 'before') post.mockResolvedValueOnce(empty)
    post.mockImplementationOnce(() => new Promise(resolve => { complete = resolve }))
    await wrapper.get('[data-testid="create-key"]').trigger('click')
    await flushPromises()
    if (when === 'expired') vi.setSystemTime(Date.now() + 66000)
    else if (when === 'request') {
      state.route.query = { request_id: 'b'.repeat(43) }
      state.route.fullPath = '/desktop/authorize?request_id=' + state.route.query.request_id
      await flushPromises()
    } else localStorage.setItem('auth_user', JSON.stringify({ id: 20 }))
    const posted = post.mock.calls.length
    complete(when === 'before' ? empty : { data: { id: 52 } })
    await flushPromises()
    expect(post).toHaveBeenCalledTimes(posted)
    expect(keyCalls()).toHaveLength(when === 'before' ? 0 : 1)
    if (when === 'request') expect(wrapper.find('[data-testid="create-key"]').exists()).toBe(true)
    else expect(wrapper.text()).toContain(when === 'expired' ? 'desktopAuth.expired' : 'desktopAuth.changed')
  })

  it('does not create again when the created key has not reached the available list', async () => {
    get.mockResolvedValue({ data: [group] })
    post.mockResolvedValue(empty)
    await render()
    post.mockResolvedValueOnce(empty).mockResolvedValueOnce({ data: { id: 52 } })
    await wrapper.get('[data-testid="create-key"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="create-key"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('desktopAuth.waitForKey')
    post.mockResolvedValueOnce({ data: { ...pending.data, model_keys: [otherKey, key] } })
    await wrapper.get('[data-testid="reload-keys"]').trigger('click')
    await flushPromises()
    expect(wrapper.get<HTMLInputElement>('[data-testid="model-key-52"]').element.checked).toBe(true)
    expect(keyCalls()).toHaveLength(1)
  })

  it('shows the only eligible key and sends its ID only after explicit approval', async () => {
    post.mockResolvedValueOnce({ data: { ...pending.data, model_keys: [{ ...key, key: 'never-displayed' }] } })
    await render()
    expect(post).toHaveBeenCalledTimes(1)
    expect(wrapper.get<HTMLInputElement>('[data-testid="model-key-52"]').element.checked).toBe(true)
    expect(wrapper.text()).toContain('Workstation')
    expect(wrapper.text()).toContain('Team Basic')
    expect(wrapper.text()).toContain('OpenAI')
    expect(wrapper.text()).toContain('desktopAuth.modelAccess')
    expect(wrapper.text()).not.toContain('never-displayed')
    expect(wrapper.get('[data-testid="approve"]').text()).toBe('desktopAuth.allowModels')
    post.mockResolvedValueOnce({ data: { status: 'approved' } })
    await wrapper.get('[data-testid="approve"]').trigger('click')
    await flushPromises()
    expect(post).toHaveBeenLastCalledWith('/auth/desktop/decision', { request_id: id, approve: true, model_key_id: 52 })
    expect(wrapper.text()).toContain('desktopAuth.approved')
  })

  it('requires an explicit choice when several billing groups are available', async () => {
    post.mockResolvedValueOnce({ data: { ...pending.data, model_keys: [key, otherKey] } })
    await render()
    const approve = wrapper.get<HTMLButtonElement>('[data-testid="approve"]')
    expect(approve.element.disabled).toBe(true)
    await approve.trigger('click')
    expect(post).toHaveBeenCalledTimes(1)
    expect(wrapper.text()).toContain('Anthropic')
    await wrapper.get('[data-testid="model-key-81"]').setValue(true)
    expect(approve.element.disabled).toBe(false)
    await approve.trigger('click')
    expect(post).toHaveBeenLastCalledWith('/auth/desktop/decision', { request_id: id, approve: true, model_key_id: 81 })
  })

  it.each(['approve', 'deny'])('never sends an ID for %s without model access', async action => {
    post.mockResolvedValueOnce({ data: { ...pending.data, model_keys: [key] } })
    await render()
    if (action === 'approve') {
      await wrapper.get('[data-testid="profile-only"]').setValue(true)
      expect(wrapper.text()).not.toContain('desktopAuth.modelAccess')
      expect(wrapper.text()).toContain('desktopAuth.access')
    }
    await wrapper.get(`[data-testid="${action}"]`).trigger('click')
    expect(post).toHaveBeenLastCalledWith('/auth/desktop/decision', { request_id: id, approve: action === 'approve' })
  })

  it('opens key management separately and can refresh eligible keys without granting access', async () => {
    post.mockResolvedValueOnce({ data: { ...pending.data, model_keys: [] } })
    await render()
    const link = wrapper.get('[data-testid="manage-keys"]')
    expect(link.attributes()).toMatchObject({ href: '/keys', target: '_blank', rel: 'noopener noreferrer' })
    expect(wrapper.get<HTMLButtonElement>('[data-testid="approve"]').element.disabled).toBe(false)
    post.mockResolvedValueOnce({ data: { ...pending.data, expires_in: 38, model_keys: [key] } })
    await wrapper.get('[data-testid="reload-keys"]').trigger('click')
    await flushPromises()
    expect(post).toHaveBeenCalledTimes(2)
    expect(post).toHaveBeenLastCalledWith('/auth/desktop/info', { request_id: id })
    expect(wrapper.get('[role=timer]').text()).toContain('0:38')
    expect(wrapper.text()).toContain('Workstation')
  })

  it('does not switch to another account when refreshing the list', async () => {
    post.mockResolvedValueOnce({ data: { ...pending.data, model_keys: [] } })
    await render()
    localStorage.setItem('auth_user', JSON.stringify({ id: 202 }))
    await wrapper.get('[data-testid="reload-keys"]').trigger('click')
    expect(post).toHaveBeenCalledTimes(1)
    expect(wrapper.text()).toContain('desktopAuth.changed')
  })

  it.each([[key, key], [{ ...key, platform: 'other' }], [{ ...key, id: 0 }], [{ ...key, group_id: -1 }]])(
    'rejects an invalid or ambiguous key choice', async (...model_keys) => {
      post.mockResolvedValueOnce({ data: { ...pending.data, model_keys } })
      await render()
      expect(wrapper.text()).toContain('desktopAuth.invalid')
      expect(wrapper.find('[data-testid="approve"]').exists()).toBe(false)
    }
  )

  it.each([
    ['approve', true, 'approved'],
    ['deny', false, 'denied']
  ] as const)('submits one explicit %s decision for the displayed request', async (button, approve, result) => {
    await render()
    expect(post).toHaveBeenCalledTimes(1)
    expect(post).toHaveBeenCalledWith('/auth/desktop/info', { request_id: id })
    expect(get).not.toHaveBeenCalled()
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

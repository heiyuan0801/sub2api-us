import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { nextTick } from 'vue'
import FestivalPromo from '../FestivalPromo.vue'
import { inviteMessage, registrationLink, phaseAt } from '../promotion'
import type { FestivalConfig } from '@/api/festival'
import enFestival from '@/i18n/locales/en/festival'

const state = vi.hoisted(() => ({
  get: vi.fn(),
  inbox: vi.fn(),
  route: { path: '/home' },
  auth: { isAuthenticated: false, user: null as { id: number } | null },
}))
vi.mock('vue-router', () => ({ useRoute: () => state.route }))
vi.mock('@/api/client', () => ({ apiClient: { get: state.get } }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => state.auth }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ cachedPublicSettings: { registration_enabled: true } }) }))
vi.mock('@/stores/announcements', () => ({ useAnnouncementStore: () => ({ fetchAnnouncements: state.inbox }) }))

const t0 = Date.parse('2026-12-19T15:59:58Z')
function config() {
  const stage = { popup: true, frequency: 'once', notify: true }
  return {
    enabled: true,
    key: 'dec',
    theme: 'christmas',
    title: 'Christmas Eve',
    starts_at: new Date(t0 + 2000).toISOString(),
    ends_at: new Date(t0 + 7202000).toISOString(),
    rewards: { signup: { invitee: 1, inviter: 0.5 } },
    ops: {
      banner: true,
      popup: true,
      reminders: {
        home: true,
        floating: true,
        warmup_hours: 10,
        end_hours: 24,
        invite_text: '',
        warmup: { ...stage, text: 'Early preview' },
        started: { ...stage, text: 'Join right now' },
        ending: { ...stage, text: 'Final chance' },
      },
    },
  } as unknown as FestivalConfig
}
let c: FestivalConfig

async function render() {
  const i18n = createI18n({
    legacy: false,
    locale: 'en',
    messages: { en: { festival: enFestival } },
  })
  const page = mount(FestivalPromo, {
    attachTo: document.body,
    global: {
      plugins: [i18n],
      stubs: { RouterLink: { template: '<a><slot/></a>' }, WinterScene: true },
    },
  })
  await flushPromises()
  await nextTick()
  return page
}
beforeEach(() => {
  vi.clearAllMocks()
  localStorage.clear()
  sessionStorage.clear()
  vi.useFakeTimers({ toFake: ['Date', 'setInterval', 'clearInterval'] })
  vi.setSystemTime(t0)
  Object.defineProperty(HTMLDialogElement.prototype, 'showModal', {
    configurable: true,
    value: function (this: HTMLDialogElement) {
      this.setAttribute('open', '')
    },
  })
  Object.defineProperty(HTMLDialogElement.prototype, 'close', {
    configurable: true,
    value: function (this: HTMLDialogElement) {
      this.removeAttribute('open')
    },
  })
  state.auth.user = null
  state.auth.isAuthenticated = false
  state.route.path = '/home'
  c = config()
  state.get.mockImplementation(async () => ({ data: { config: c, now: new Date().toISOString(), warmup_invite: true } }))
})
afterEach(() => {
  vi.useRealTimers()
  document.body.innerHTML = ''
})

describe('festival promotion', () => {
  it('opens a guest poster once, then reopens at launch and exposes a foldable gift', async () => {
    const page = await render()
    expect(page.get('dialog[open]').text()).toContain('Early preview')
    expect(page.find('.parcel').exists()).toBe(false)
    await page.get('.close').trigger('click')
    page.unmount()
    const next = await render()
    expect(next.find('dialog[open]').exists()).toBe(false)
    await vi.advanceTimersByTimeAsync(2000)
    await flushPromises()
    expect(next.get('dialog[open]').text()).toContain('Join right now')
    await next.get('.close').trigger('click')
    await next.get('.parcel button').trigger('click')
    expect(next.find('.parcel').exists()).toBe(false)
    await next.get('.handle').trigger('click')
    expect(next.find('.parcel').exists()).toBe(true)
    next.unmount()
  })
  it('mutes repeat visits for one phase only and refreshes the bell for members', async () => {
    state.auth.user = { id: 4 }
    state.auth.isAuthenticated = true
    state.route.path = '/dashboard'
    c.ops!.reminders!.warmup.frequency = 'visit'
    const page = await render()
    expect(state.inbox).toHaveBeenCalled()
    await page.get('.mute').trigger('click')
    page.unmount()
    const next = await render()
    expect(next.find('dialog[open]').exists()).toBe(false)
    vi.setSystemTime(t0 + 3602000)
    await vi.advanceTimersByTimeAsync(1000)
    await flushPromises()
    expect(next.get('dialog[open]').text()).toContain('Final chance')
    vi.setSystemTime(t0 + 7202000)
    await vi.advanceTimersByTimeAsync(1000)
    expect(next.find('dialog').exists()).toBe(false)
    expect(next.find('.parcel').exists()).toBe(false)
    next.unmount()
  })
  it('respects schedules, disabled channels, paused and archived states', async () => {
    expect(phaseAt(c, t0 - 36000000)).toBeUndefined()
    expect(phaseAt({ ...c, paused: true }, t0)).toBeUndefined()
    expect(phaseAt({ ...c, archived: true }, t0)).toBeUndefined()
    expect(phaseAt({ ...c, enabled: false }, t0)).toBeUndefined()
    c.ops!.reminders!.home = false
    const page = await render()
    expect(page.find('dialog[open]').exists()).toBe(false)
    expect(page.get('.ribbon').text()).toContain('Starts in')
    page.unmount()
  })
  it('keeps the poster but hides the reward when the budget is insufficient', async () => {
    state.get.mockResolvedValue({ data: { config: c, now: new Date().toISOString(), warmup_invite: true, exhausted: true } })
    const page = await render()
    expect(page.get('dialog[open]').text()).toContain('Early preview')
    expect(page.find('.bonus').exists()).toBe(false)
    page.unmount()
  })
  it('builds the personal link and inserts it once even for custom copy (both EN and ZH tokens)', () => {
    const link = registrationLink(c, 'A1B23')
    expect(new URL(link).searchParams.get('aff')).toBe('A1B23')
    expect(inviteMessage(c, link)).toContain('$1.00')
    c.ops!.reminders!.invite_text = '{event_name} / {friend_reward} / {inviter_reward}'
    expect(inviteMessage(c, link)).toBe('Christmas Eve / $1.00 / $0.50\n' + link)
    c.ops!.reminders!.invite_text = 'Join {invite_link}'
    expect(inviteMessage(c, link)).toBe('Join ' + link)
    c.ops!.reminders!.invite_text = '{活动名称} / {好友奖励} / {邀请人奖励}'
    expect(inviteMessage(c, link)).toBe('Christmas Eve / $1.00 / $0.50\n' + link)
  })
})

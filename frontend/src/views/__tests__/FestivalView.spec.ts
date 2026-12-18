import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import FestivalView from '../FestivalView.vue'
import { shanghai } from '@/api/festival'
import enFestival from '@/i18n/locales/en/festival'
import zhFestival from '@/i18n/locales/zh/festival'

const state = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn(),
  copy: vi.fn(),
  push: vi.fn(),
  status: vi.fn(),
  claim: vi.fn(),
  route: { name: 'Festival', query: {} as Record<string, string> },
  auth: { isAuthenticated: true, refreshUser: vi.fn().mockResolvedValue({}) },
}))
vi.mock('@/api/client', () => ({ apiClient: { get: state.get, post: state.post } }))
vi.mock('@/api/rewardActivities', () => ({ getRewardActivityStatus: state.status, claimReward: state.claim }))
vi.mock('@/api/user', () => ({ getAffiliateDetail: vi.fn(async () => ({ aff_code: 'ABC123' })) }))
vi.mock('vue-router', () => ({ useRoute: () => state.route, useRouter: () => ({ push: state.push }) }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ siteName: 'OpenMo' }) }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => state.auth }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard: state.copy }) }))

const payload = () => ({
  now: '2026-12-24T01:00:00Z',
  config: {
    enabled: true,
    theme: 'christmas',
    title: 'Christmas Holiday Gala',
    starts_at: '2026-12-20T00:00:00+08:00',
    ends_at: '2026-12-29T00:00:00+08:00',
    activities: {
      check_in: { enabled: true, threshold_cents: 200, min_reward_cents: 5, max_reward_cents: 20 },
      wheel: { enabled: true, threshold_cents: 500, daily_limit: 3, prizes: [{ reward_cents: 10 }, { reward_cents: 20 }] },
    },
  },
  stats: { earned: 100, invited: 2 },
  exhausted: false,
})

function makeI18n(locale: 'en' | 'zh' = 'en') {
  return createI18n({
    legacy: false,
    locale,
    messages: {
      en: { festival: enFestival },
      zh: { festival: zhFestival },
    },
  })
}

async function render(locale: 'en' | 'zh' = 'en') {
  const wrapper = mount(FestivalView, {
    global: {
      plugins: [makeI18n(locale)],
      stubs: { RouterLink: true, WinterScene: true },
    },
  })
  await flushPromises()
  return wrapper
}

describe('festival', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    state.route.name = 'Festival'
    state.route.query = {}
    state.auth.isAuthenticated = true
    state.get.mockResolvedValue({ data: payload() })
    state.status.mockResolvedValue({ spent_cents: 520, checked_in: true, draws_available: 1, draws_used: 0 })
  })

  it('uses Beijing time for both the editor and the public schedule', () => {
    expect(shanghai('2026-12-28T16:00:00Z')).toBe('2026-12-29T00:00')
  })

  it('keeps the saved admin preview read only', async () => {
    state.route.name = 'AdminFestivalPreview'
    const page = await render()
    expect(state.get).toHaveBeenCalledWith('/admin/festival', { params: { key: undefined } })
    expect(state.status).not.toHaveBeenCalled()
    expect(page.findAll('button.action:disabled')).toHaveLength(2)
    page.unmount()
  })

  it('copies a signup invitation while warming up without opening daily rewards', async () => {
    const data = payload()
    const config = {
      ...data.config,
      key: 'pre',
      invite: true,
      rewards: { signup: { invitee: 1, inviter: 1 }, recharge: { invitee: 0, inviter: 0 } },
    }
    state.get.mockResolvedValue({
      data: { ...data, now: '2026-12-19T04:00:00Z', config, warmup_invite: true, affiliate_enabled: true },
    })
    state.copy.mockResolvedValue(true)
    const page = await render('en')
    expect(page.get('#invite').text()).toContain('Christmas Preheat Invites Are Live')
    await page.get('.invite-actions .message').trigger('click')
    await flushPromises()
    expect(state.copy.mock.calls[0][0]).toContain('$1.00')
    expect(state.copy.mock.calls[0][0]).toContain('/register?aff=ABC123')
    expect(page.get('.invite-preview p').text()).toBe(state.copy.mock.calls[0][0])
    state.copy.mockResolvedValue(false)
    await page.get('.invite-actions .action:not(.message)').trigger('click')
    await flushPromises()
    expect(page.get<HTMLTextAreaElement>('.invite-preview textarea').element.value).toContain('/register?aff=ABC123')
    expect(state.copy.mock.calls[1][0]).not.toContain('invited')
    expect(state.status).not.toHaveBeenCalled()
    page.unmount()
  })

  it('does not request a guest’s private progress', async () => {
    state.auth.isAuthenticated = false
    const page = await render()
    expect(state.get).toHaveBeenCalledWith('/festival', { params: { key: undefined, visit: 1 } })
    expect(state.status).not.toHaveBeenCalled()
    await page.get('button.action').trigger('click')
    expect(state.push).toHaveBeenCalledWith('/login?redirect=/christmas')
    expect(state.claim).not.toHaveBeenCalled()
    page.unmount()
  })

  it('respects server claim status and budget exhaustion', async () => {
    const page = await render('en')
    expect(page.text()).toContain('Opened Today')
    expect(page.text()).toContain('1 spins ready')
    expect(page.findAll('button.action:disabled')).toHaveLength(1)
    page.unmount()
    state.get.mockResolvedValue({ data: { ...payload(), exhausted: true } })
    const paused = await render('en')
    expect(paused.findAll('button.action:disabled')).toHaveLength(2)
    paused.unmount()
  })

  it('counts down until the start without allowing early claims', async () => {
    state.get.mockResolvedValue({ data: { ...payload(), now: '2026-12-19T15:59:12Z' } })
    const page = await render('en')
    expect(page.text()).toContain('Starts In')
    expect(page.text()).toContain('48')
    expect(page.findAll('button.action:disabled')).toHaveLength(2)
    expect(state.status).not.toHaveBeenCalled()
    page.unmount()
  })

  it('shows one daily API task for all models and respects its claim state', async () => {
    const data = payload()
    const config = {
      ...data.config,
      key: 'example',
      invite: false,
      ops: {
        days: [],
        shop: [],
        ranking: [],
        calendar: 1,
        api_call: 4,
        packet_start: '',
        snow: false,
      },
    }
    const progress = {
      stars: 0,
      draws: 0,
      tasks: { api_call: true },
      badges: [],
      items: [],
      days: [],
      done: [] as string[],
      board: [],
      coupons: [],
      history: [],
    }
    state.get.mockImplementation(async (url: string) => ({
      data: url.endsWith('/progress') ? progress : { ...data, config },
    }))
    const page = await render('en')
    expect(page.findAll('.task')).toHaveLength(1)
    expect(page.get('.task').text()).toContain('First Daily API Call')
    expect(page.get('.task').text()).toContain('+4 Christmas Stars')
    expect(page.get('.task button').attributes('disabled')).toBeUndefined()
    page.unmount()

    progress.done.push('api_call')
    const claimed = await render('en')
    expect(claimed.get('.task button').text()).toBe('Claimed')
    expect(claimed.get('.task button').attributes('disabled')).toBeDefined()
    claimed.unmount()
  })

  it('shows the calendar and extra draws, keeping the shop locked during a pause', async () => {
    const data = payload()
    const config = {
      ...data.config,
      key: 'x',
      invite: false,
      paused: true,
      ops: { days: [], shop: [], ranking: [], calendar: 1, login: 1, packet_start: '', snow: false },
    }
    const progress = { stars: 12, draws: 2, tasks: {}, badges: [], items: [], days: [], done: [], board: [], coupons: [], history: [] }
    state.get.mockImplementation(async (url: string) => ({
      data: url.endsWith('/progress') ? progress : { ...data, config },
    }))
    const page = await render('zh')
    expect(page.text()).toContain('活动已暂停')
    expect(page.text()).toContain('节日打卡日历')
    expect(page.text()).toContain('含兑换 2 次')
    expect(page.find('.flakes').exists()).toBe(false)
    expect(page.findAll('.days button:enabled')).toHaveLength(0)
    expect(page.findAll('button.action:disabled')).toHaveLength(2)
    page.unmount()
  })

  const link = '7db44be4-8733-4725-8083-f836562c7d6d'
  function socialGame(own: boolean, saved = 25, helped = false, claimed = false) {
    const data = payload()
    const social = {
      boost_enabled: true,
      boost_stars: 2,
      boost_limit: 5,
      cut_enabled: true,
      cut_cents: 100,
      cut_min: 10,
      cut_max: 30,
      help_limit: 3,
    }
    const config = { ...data.config, key: 'demo', invite: false, revision: 'r1', ops: { days: [], shop: [], ranking: [], social } }
    const shares = [{ own, kind: 'cut', target: 100, low: 10, high: 30, code: link, saved, count: 1, claimed, helped, recent: [] }]
    const progress = { stars: 0, draws: 0, tasks: {}, badges: [], items: [], days: [], done: [], board: [], coupons: [], history: [], shares }
    state.route.query = own ? { key: 'demo' } : { key: 'demo', cut: link }
    state.get.mockImplementation(async (url: string) => ({
      data: url.endsWith('/progress') ? progress : { ...data, config },
    }))
  }

  it('starts an independent boost and copies the owner’s opaque cut link', async () => {
    socialGame(true)
    state.post.mockResolvedValue({ data: { share: link } })
    state.copy.mockResolvedValue(true)
    const page = await render()
    await page.get('.game.cut button').trigger('click')
    expect(state.copy).toHaveBeenCalledWith(location.origin + '/festival?key=demo&cut=' + link, expect.any(String))
    await page.get('.game:not(.cut) button').trigger('click')
    await flushPromises()
    expect(state.post).toHaveBeenCalledWith('/festival/actions', expect.objectContaining({ kind: 'boost_start', key: 'demo' }))
    page.unmount()
  })

  it('preserves guest links through login without auto-helping', async () => {
    socialGame(false)
    state.auth.isAuthenticated = false
    const page = await render()
    await page.get('.game.cut button').trigger('click')
    expect(state.push).toHaveBeenCalledWith('/login?redirect=/christmas' + encodeURIComponent('?key=demo&cut=' + link))
    expect(state.post).not.toHaveBeenCalled()
    expect(state.get).toHaveBeenCalledTimes(1)
    page.unmount()
  })

  it('requires an explicit click to help and disables duplicate cuts', async () => {
    socialGame(false)
    state.post.mockResolvedValue({ data: { cut: 12 } })
    const page = await render('en')
    expect(state.get).toHaveBeenCalledWith('/festival/progress', { params: { key: 'demo', share: link } })
    expect(state.post).not.toHaveBeenCalled()
    expect(page.get('.game.cut').text()).toContain('$0.75 left')
    await page.get('.game.cut button').trigger('click')
    await flushPromises()
    expect(state.post).toHaveBeenCalledWith('/festival/actions', expect.objectContaining({ kind: 'cut', share: link }))
    expect(page.text()).toContain('You slashed $0.12 off for your friend!')
    page.unmount()
    socialGame(false, 37, true)
    const helped = await render('en')
    expect(helped.get('.game.cut button:disabled').text()).toBe('Already Slashed')
    helped.unmount()
  })

  it('only offers the owner a single claim when the target is met', async () => {
    socialGame(true, 100)
    const page = await render('en')
    expect(page.get('.game.cut button').text()).toContain('Claim $1.00 Pack')
    page.unmount()
    socialGame(true, 100, false, true)
    const claimed = await render('en')
    expect(claimed.get('.game.cut button:disabled').text()).toBe('Pack Credited')
    claimed.unmount()
  })

  it('never substitutes day-to-day progress outside the campaign', async () => {
    state.get.mockResolvedValue({ data: { ...payload(), now: '2026-12-29T00:00:00+08:00' } })
    const page = await render('en')
    expect(page.text()).toContain('This Holiday Event Has Ended')
    expect(state.status).not.toHaveBeenCalled()
    expect(page.findAll('button.action:disabled')).toHaveLength(2)
    page.unmount()
  })

  it('renders the interactive Christmas share poster studio when card is enabled', async () => {
    const data = payload()
    const config = {
      ...data.config,
      key: 'christmas-2026',
      card: true,
      invite: true,
      rewards: { signup: { invitee: 1, inviter: 1 }, recharge: { invitee: 1, inviter: 1 }, min_recharge: 10 },
      recharge: true,
      tiers: [{ min_amount: 10, bonus_percent: 5 }, { min_amount: 300, bonus_percent: 25 }],
    }
    state.get.mockResolvedValue({ data: { ...data, config, affiliate_enabled: true } })
    const page = await render('en')
    expect(page.find('#card canvas.poster-canvas').exists()).toBe(true)
    expect(page.findAll('#card .style-pill')).toHaveLength(3)
    expect(page.get('#card').text()).toContain('Share Your Christmas Poster with Friends')
    expect(page.get('#card').text()).toContain('Personal referral QR embedded')
    page.unmount()
  })
})

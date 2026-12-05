import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import TeamInviteAcceptView from '../TeamInviteAcceptView.vue'
import type { TeamInvitePreview } from '@/api/teams'

const teamsApiMock = vi.hoisted(() => ({
  previewInvite: vi.fn(),
  acceptInvite: vi.fn(),
}))

const appStoreMock = vi.hoisted(() => ({
  showSuccess: vi.fn(),
  showError: vi.fn(),
}))

const routerPushMock = vi.hoisted(() => vi.fn())

vi.mock('@/api/teams', () => ({ teamsAPI: teamsApiMock }))
vi.mock('@/stores/app', () => ({ useAppStore: () => appStoreMock }))
vi.mock('vue-router', () => ({
  RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' },
  useRoute: () => ({ params: { token: 'tok_valid_123' } }),
  useRouter: () => ({ push: routerPushMock }),
}))
vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

enableAutoUnmount(afterEach)

const basePreview: TeamInvitePreview = {
  token: 'tok_valid_123',
  team_id: 42,
  team_name: 'Acme AI Eng',
  inviter_email: 'owner@acme.example',
  inviter_username: 'owner',
  email: 'dev@acme.example',
  role: 'member',
  budget_limit: 50,
  status: 'pending',
  expires_at: '2026-12-12T00:00:00Z',
  expired: false,
  email_matches: true,
}

function mountView() {
  return mount(TeamInviteAcceptView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
      },
    },
  })
}

describe('TeamInviteAcceptView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('previews a valid matching invite and redirects to /teams on accept', async () => {
    teamsApiMock.previewInvite.mockResolvedValue(basePreview)
    teamsApiMock.acceptInvite.mockResolvedValue({ id: 42, name: 'Acme AI Eng' })

    const wrapper = mountView()
    await flushPromises()

    expect(teamsApiMock.previewInvite).toHaveBeenCalledWith('tok_valid_123')
    expect(wrapper.get('[data-testid="invite-team-name"]').text()).toBe('Acme AI Eng')

    const acceptBtn = wrapper.get('[data-testid="accept-invite-btn"]')
    expect((acceptBtn.element as HTMLButtonElement).disabled).toBe(false)

    await acceptBtn.trigger('click')
    await flushPromises()

    expect(teamsApiMock.acceptInvite).toHaveBeenCalledWith('tok_valid_123')
    expect(routerPushMock).toHaveBeenCalledWith({ path: '/teams', query: { team: '42' } })
  })

  it('shows mismatch warning and disables accept when logged-in email does not match', async () => {
    teamsApiMock.previewInvite.mockResolvedValue({ ...basePreview, email_matches: false })

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('[data-testid="invite-email-mismatch-banner"]').exists()).toBe(true)
    expect((wrapper.get('[data-testid="accept-invite-btn"]').element as HTMLButtonElement).disabled).toBe(true)
  })

  it('shows unavailable banner and disables accept when invite is expired or revoked', async () => {
    teamsApiMock.previewInvite.mockResolvedValue({ ...basePreview, expired: true, status: 'expired' })

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.get('[data-testid="invite-unavailable-banner"]').text()).toBe('teams.invitePage.statusExpired')
    expect((wrapper.get('[data-testid="accept-invite-btn"]').element as HTMLButtonElement).disabled).toBe(true)
  })
})

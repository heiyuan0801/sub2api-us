import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import TeamsView from '../TeamsView.vue'
import type { TeamAPIKey, TeamDetail, TeamSummary, TeamUsageReport } from '@/api/teams'

const teamsApiMock = vi.hoisted(() => ({
  listTeams: vi.fn(),
  createTeam: vi.fn(),
  getTeam: vi.fn(),
  updateTeam: vi.fn(),
  deleteTeam: vi.fn(),
  createInvite: vi.fn(),
  revokeInvite: vi.fn(),
  updateMember: vi.fn(),
  removeMember: vi.fn(),
  listKeys: vi.fn(),
  createKey: vi.fn(),
  revokeKey: vi.fn(),
  getUsage: vi.fn(),
}))

const groupsApiMock = vi.hoisted(() => ({
  getAvailable: vi.fn(),
}))

const appStoreMock = vi.hoisted(() => ({
  showSuccess: vi.fn(),
  showError: vi.fn(),
}))

const authState = vi.hoisted(() => ({
  user: { id: 1, email: 'owner@acme.example', username: 'owner' },
}))

vi.mock('@/api/teams', () => ({ teamsAPI: teamsApiMock }))
vi.mock('@/api/groups', () => ({ userGroupsAPI: groupsApiMock }))
vi.mock('@/stores/app', () => ({ useAppStore: () => appStoreMock }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => authState }))
vi.mock('vue-router', () => ({ useRoute: () => ({ query: {} }) }))
vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({
    t: (key: string, params?: Record<string, unknown>) =>
      `${key}${params ? ` ${Object.entries(params).map(([k, v]) => `${k}=${v}`).join(' ')}` : ''}`,
  }),
}))

enableAutoUnmount(afterEach)

const ownerTeamSummary: TeamSummary = {
  id: 10,
  name: 'Acme AI Eng',
  owner_user_id: 1,
  monthly_budget: 500,
  status: 'active',
  my_role: 'owner',
  my_budget_limit: 0,
  member_count: 2,
  owner_balance: 245.5,
  created_at: '2026-12-01T00:00:00Z',
  updated_at: '2026-12-01T00:00:00Z',
}

const ownerTeamDetail: TeamDetail = {
  ...ownerTeamSummary,
  members: [
    {
      id: 1,
      team_id: 10,
      user_id: 1,
      email: 'owner@acme.example',
      username: 'owner',
      role: 'owner',
      budget_limit: 0,
      budget_used: 12.5,
      status: 'active',
      joined_at: '2026-12-01T00:00:00Z',
    },
    {
      id: 2,
      team_id: 10,
      user_id: 2,
      email: 'dev@acme.example',
      username: 'dev',
      role: 'member',
      budget_limit: 50,
      budget_used: 18.0,
      status: 'active',
      joined_at: '2026-12-02T00:00:00Z',
    },
  ],
  invites: [
    {
      id: 99,
      team_id: 10,
      email: 'newbie@acme.example',
      role: 'member',
      budget_limit: 25,
      token: 'tok_abc123',
      status: 'pending',
      expires_at: '2026-12-12T00:00:00Z',
      created_at: '2026-12-05T00:00:00Z',
    },
  ],
}

const sampleKeys: TeamAPIKey[] = [
  {
    id: 301,
    team_id: 10,
    member_user_id: 2,
    member_email: 'dev@acme.example',
    member_username: 'dev',
    name: 'Claude Code Dev',
    key: 'sk-team1234567890abcdef',
    group_id: 1,
    group_name: 'Claude Pro',
    status: 'active',
    quota: 40,
    quota_used: 18,
    created_at: '2026-12-02T00:00:00Z',
  },
]

const sampleUsage: TeamUsageReport = {
  team_id: 10,
  start_date: '2026-12-01',
  end_date: '2026-12-05',
  monthly_budget: 500,
  total_requests: 150,
  total_tokens: 420000,
  total_cost: 60,
  actual_cost: 30.5,
  saved_cost: 29.5,
  saved_percent: 49.2,
  members: [
    {
      user_id: 2,
      email: 'dev@acme.example',
      username: 'dev',
      role: 'member',
      requests: 100,
      total_tokens: 300000,
      total_cost: 40,
      actual_cost: 18,
      saved_cost: 22,
      saved_percent: 55.0,
      budget_limit: 50,
      budget_used: 18,
    },
  ],
}

function mountTeamsView() {
  return mount(TeamsView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        PageHeader: { template: '<div><slot name="actions" /></div>' },
        BaseDialog: {
          props: ['show', 'title'],
          template: '<div v-if="show"><slot /><slot name="footer" /></div>',
        },
      },
    },
  })
}

describe('TeamsView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    authState.user = { id: 1, email: 'owner@acme.example', username: 'owner' }
    groupsApiMock.getAvailable.mockResolvedValue([{ id: 1, name: 'Claude Pro' }])
    Object.defineProperty(navigator, 'clipboard', {
      value: { writeText: vi.fn().mockResolvedValue(undefined) },
      configurable: true,
    })
  })

  it('shows empty state and creates a new team workspace', async () => {
    teamsApiMock.listTeams.mockResolvedValueOnce([]).mockResolvedValueOnce([ownerTeamSummary])
    teamsApiMock.createTeam.mockResolvedValueOnce(ownerTeamDetail)
    teamsApiMock.getTeam.mockResolvedValue(ownerTeamDetail)

    const wrapper = mountTeamsView()
    await flushPromises()

    expect(wrapper.find('[data-testid="teams-empty-state"]').exists()).toBe(true)
    await wrapper.get('[data-testid="empty-create-team-btn"]').trigger('click')
    await wrapper.get('[data-testid="create-team-name-input"]').setValue('Acme AI Eng')
    await wrapper.get('[data-testid="create-team-budget-input"]').setValue('500')
    await wrapper.get('[data-testid="confirm-create-team-btn"]').trigger('click')
    await flushPromises()

    expect(teamsApiMock.createTeam).toHaveBeenCalledWith({ name: 'Acme AI Eng', monthly_budget: 500 })
    expect(wrapper.find('[data-testid="team-shared-balance"]').text()).toContain('$245.50')
  })

  it('manages invites, team keys with cap validation, and usage & savings breakdown for owner', async () => {
    teamsApiMock.listTeams.mockResolvedValue([ownerTeamSummary])
    teamsApiMock.getTeam.mockResolvedValue(ownerTeamDetail)
    teamsApiMock.createInvite.mockResolvedValue({
      id: 100,
      team_id: 10,
      email: 'alice@acme.example',
      role: 'member',
      budget_limit: 50,
      token: 'tok_new_alice',
      status: 'pending',
      expires_at: '2026-12-12T00:00:00Z',
      created_at: '2026-12-05T00:00:00Z',
    })
    teamsApiMock.listKeys.mockResolvedValue(sampleKeys)
    teamsApiMock.createKey.mockResolvedValue({
      ...sampleKeys[0],
      id: 302,
      name: 'New Key',
      quota: 30,
    })
    teamsApiMock.getUsage.mockResolvedValue(sampleUsage)

    const wrapper = mountTeamsView()
    await flushPromises()

    // Invite member & copy existing invite link
    expect(wrapper.find('[data-testid="team-invites-section"]').exists()).toBe(true)
    await wrapper.get('[data-testid="copy-invite-link-99"]').trigger('click')
    expect(navigator.clipboard.writeText).toHaveBeenCalledWith(expect.stringContaining('/teams/invite/tok_abc123'))

    await wrapper.get('[data-testid="invite-email-input"]').setValue('alice@acme.example')
    await wrapper.get('[data-testid="team-invites-section"] form').trigger('submit.prevent')
    await flushPromises()
    expect(teamsApiMock.createInvite).toHaveBeenCalledWith(10, {
      email: 'alice@acme.example',
      role: 'member',
      budget_limit: 50,
    })

    // Switch to Team API Keys tab
    await wrapper.get('[data-testid="team-tab-keys"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="team-keys-panel"]').text()).toContain('sk-team...cdef')
    expect(wrapper.get('[data-testid="team-keys-panel"]').text()).not.toContain('sk-team1234567890abcdef')

    // Open Create Team Key modal and test member budget cap validation
    await wrapper.get('[data-testid="open-create-team-key-btn"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-testid="create-team-key-name-input"]').setValue('New Key')
    await wrapper.get('[data-testid="create-team-key-member-select"]').setValue('2')
    await wrapper.get('[data-testid="create-team-key-quota-input"]').setValue('80')
    expect(wrapper.text()).toContain('teams.keys.quotaExceedsMemberCap')

    await wrapper.get('[data-testid="create-team-key-quota-input"]').setValue('30')
    await wrapper.get('[data-testid="confirm-create-team-key-btn"]').trigger('click')
    await flushPromises()
    expect(teamsApiMock.createKey).toHaveBeenCalledWith(10, {
      name: 'New Key',
      group_id: undefined,
      quota: 30,
      member_user_id: 2,
    })

    // Switch to Usage & Savings tab
    await wrapper.get('[data-testid="team-tab-usage"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="team-usage-panel"]').text()).toContain('$30.50')
    expect(wrapper.get('[data-testid="team-usage-panel"]').text()).toContain('$29.50')
    expect(wrapper.get('[data-testid="team-usage-panel"]').text()).toContain('49.2%')
  })

  it('hides management controls and shows Leave Team for regular members', async () => {
    authState.user = { id: 2, email: 'dev@acme.example', username: 'dev' }
    const memberTeam: TeamSummary = {
      ...ownerTeamSummary,
      my_role: 'member',
      my_budget_limit: 50,
      owner_balance: null,
    }
    teamsApiMock.listTeams.mockResolvedValue([memberTeam])
    teamsApiMock.getTeam.mockResolvedValue({ ...ownerTeamDetail, ...memberTeam, invites: [] })

    const wrapper = mountTeamsView()
    await flushPromises()

    expect(wrapper.find('[data-testid="team-settings-btn"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="team-invites-section"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="leave-team-btn"]').exists()).toBe(true)
  })
})

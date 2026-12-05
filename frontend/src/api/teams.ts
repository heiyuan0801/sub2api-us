/**
 * Lightweight Team Workspace API endpoints
 * All endpoints require authenticated JWT under /api/v1/teams
 */

import { apiClient } from './client'

export type TeamRole = 'owner' | 'admin' | 'member'
export type InvitableTeamRole = 'admin' | 'member'
export type TeamInviteStatus = 'pending' | 'accepted' | 'revoked' | 'expired'

export interface TeamSummary {
  id: number
  name: string
  owner_user_id: number
  monthly_budget: number
  status: string
  my_role: TeamRole
  my_budget_limit: number
  member_count: number
  owner_balance?: number | null
  created_at: string
  updated_at: string
}

export interface TeamMember {
  id: number
  team_id: number
  user_id: number
  email: string
  username: string
  role: TeamRole
  budget_limit: number
  budget_used: number
  status: string
  joined_at: string
}

export interface TeamInvite {
  id: number
  team_id: number
  email: string
  role: InvitableTeamRole | TeamRole
  budget_limit: number
  token: string
  status: TeamInviteStatus | string
  expires_at: string
  created_at: string
}

export interface TeamDetail extends TeamSummary {
  members: TeamMember[]
  invites: TeamInvite[]
}

export interface TeamInvitePreview {
  token: string
  team_id: number
  team_name: string
  inviter_email: string
  inviter_username: string
  email: string
  role: TeamRole
  budget_limit: number
  status: TeamInviteStatus | string
  expires_at: string
  expired: boolean
  email_matches: boolean
}

export interface TeamAPIKey {
  id: number
  team_id: number
  member_user_id: number
  member_email: string
  member_username: string
  name: string
  key: string
  group_id: number | null
  group_name: string
  status: string
  quota: number
  quota_used: number
  last_used_at?: string | null
  created_at: string
}

export interface TeamMemberUsage {
  user_id: number
  email: string
  username: string
  role: TeamRole
  requests: number
  total_tokens: number
  total_cost: number
  actual_cost: number
  saved_cost: number
  saved_percent: number
  budget_limit: number
  budget_used: number
}

export interface TeamUsageReport {
  team_id: number
  start_date: string
  end_date: string
  monthly_budget: number
  total_requests: number
  total_tokens: number
  total_cost: number
  actual_cost: number
  saved_cost: number
  saved_percent: number
  members: TeamMemberUsage[]
}

export interface CreateTeamRequest {
  name: string
  monthly_budget?: number
}

export interface UpdateTeamRequest {
  name?: string
  monthly_budget?: number
}

export interface CreateTeamInviteRequest {
  email: string
  role: InvitableTeamRole
  budget_limit: number
}

export interface UpdateTeamMemberRequest {
  role?: InvitableTeamRole
  budget_limit?: number
}

export interface CreateTeamKeyRequest {
  name: string
  group_id?: number | null
  quota: number
  member_user_id?: number
}

export const teamsAPI = {
  async listTeams(): Promise<TeamSummary[]> {
    const { data } = await apiClient.get<{ items: TeamSummary[] }>('/teams')
    return data.items || []
  },

  async createTeam(payload: CreateTeamRequest): Promise<TeamDetail> {
    const { data } = await apiClient.post<TeamDetail>('/teams', payload)
    return data
  },

  async getTeam(teamId: number): Promise<TeamDetail> {
    const { data } = await apiClient.get<TeamDetail>(`/teams/${teamId}`)
    return data
  },

  async updateTeam(teamId: number, payload: UpdateTeamRequest): Promise<TeamDetail> {
    const { data } = await apiClient.put<TeamDetail>(`/teams/${teamId}`, payload)
    return data
  },

  async deleteTeam(teamId: number): Promise<{ message: string }> {
    const { data } = await apiClient.delete<{ message: string }>(`/teams/${teamId}`)
    return data
  },

  async createInvite(teamId: number, payload: CreateTeamInviteRequest): Promise<TeamInvite> {
    const { data } = await apiClient.post<TeamInvite>(`/teams/${teamId}/invites`, payload)
    return data
  },

  async revokeInvite(teamId: number, inviteId: number): Promise<{ message: string }> {
    const { data } = await apiClient.delete<{ message: string }>(`/teams/${teamId}/invites/${inviteId}`)
    return data
  },

  async previewInvite(token: string): Promise<TeamInvitePreview> {
    const { data } = await apiClient.get<TeamInvitePreview>(`/teams/invites/${encodeURIComponent(token)}`)
    return data
  },

  async acceptInvite(token: string): Promise<TeamDetail> {
    const { data } = await apiClient.post<TeamDetail>(`/teams/invites/${encodeURIComponent(token)}/accept`)
    return data
  },

  async updateMember(
    teamId: number,
    userId: number,
    payload: UpdateTeamMemberRequest
  ): Promise<TeamMember> {
    const { data } = await apiClient.put<TeamMember>(`/teams/${teamId}/members/${userId}`, payload)
    return data
  },

  async removeMember(teamId: number, userId: number): Promise<{ message: string }> {
    const { data } = await apiClient.delete<{ message: string }>(`/teams/${teamId}/members/${userId}`)
    return data
  },

  async listKeys(teamId: number): Promise<TeamAPIKey[]> {
    const { data } = await apiClient.get<{ items: TeamAPIKey[] }>(`/teams/${teamId}/keys`)
    return data.items || []
  },

  async createKey(teamId: number, payload: CreateTeamKeyRequest): Promise<TeamAPIKey> {
    const { data } = await apiClient.post<TeamAPIKey>(`/teams/${teamId}/keys`, payload)
    return data
  },

  async revokeKey(teamId: number, keyId: number): Promise<{ message: string }> {
    const { data } = await apiClient.delete<{ message: string }>(`/teams/${teamId}/keys/${keyId}`)
    return data
  },

  async getUsage(
    teamId: number,
    params?: { start_date?: string; end_date?: string }
  ): Promise<TeamUsageReport> {
    const { data } = await apiClient.get<TeamUsageReport>(`/teams/${teamId}/usage`, { params })
    return data
  },
}

export default teamsAPI

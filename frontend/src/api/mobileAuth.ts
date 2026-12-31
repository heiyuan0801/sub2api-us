import { apiClient } from './client'

export type MobileOAuthClientID = 'openmo-ios' | 'openmo-android'

export interface MobileOAuthRequest {
  response_type: 'code'
  client_id: MobileOAuthClientID
  redirect_uri: 'openmo://auth'
  state: string
  code_challenge: string
  code_challenge_method: 'S256'
  scope: string
}

export interface MobileOAuthDecisionResult {
  status: 'approved' | 'denied'
  redirect_url: string
}

export const mobileAuthAPI = {
  async deletionReauth(
    request: Pick<MobileOAuthRequest, 'state' | 'redirect_uri' | 'client_id'>,
    verification?: { approve: boolean; password?: string; totp_code?: string }
  ) {
    const { data } = await apiClient.post<{
      password_required?: boolean
      totp_required?: boolean
      redirect_url?: string
    }>('/mobile/account/deletion/reauth', { ...request, ...verification })
    return data
  },
  async decide(
    request: MobileOAuthRequest,
    approve: boolean
  ): Promise<MobileOAuthDecisionResult> {
    const { data } = await apiClient.post<MobileOAuthDecisionResult>('/mobile/oauth/decision', {
      ...request,
      approve
    })
    return data
  }
}

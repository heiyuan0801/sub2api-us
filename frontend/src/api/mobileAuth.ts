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

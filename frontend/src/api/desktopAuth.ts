import { apiClient } from './client'

export type DesktopDecision = 'approved' | 'denied' | 'expired'
export type DesktopRequestInfo =
  | { status: 'pending'; user_code: string; expires_in: number }
  | { status: DesktopDecision }

export const desktopAuthAPI = {
  async info(requestID: string): Promise<DesktopRequestInfo> {
    const { data } = await apiClient.post<DesktopRequestInfo>('/auth/desktop/info', { request_id: requestID })
    return data
  },
  async decide(requestID: string, approve: boolean): Promise<{ status: DesktopDecision }> {
    const { data } = await apiClient.post<{ status: DesktopDecision }>('/auth/desktop/decision', {
      request_id: requestID,
      approve
    })
    return data
  }
}

import { apiClient } from './client'

export type DesktopDecision = 'approved' | 'denied' | 'expired'
export interface DesktopModelKey {
  id: number
  name: string
  group_id: number
  group_name: string
  platform: 'openai' | 'anthropic'
}
export type DesktopRequestInfo =
  | { status: 'pending'; user_code: string; expires_in: number; model_keys?: DesktopModelKey[] }
  | { status: DesktopDecision }

export const desktopAuthAPI = {
  async info(requestID: string): Promise<DesktopRequestInfo> {
    const { data } = await apiClient.post<DesktopRequestInfo>('/auth/desktop/info', { request_id: requestID })
    return data
  },
  async createKey(requestID: string, groupID: number): Promise<number> {
    const { data: { id } } = await apiClient.post<{ id: number }>('/keys', {
      name: 'OpenMo Desktop', group_id: groupID
    }, { headers: { 'Idempotency-Key': `openmo-desktop-${requestID}-${groupID}` } })
    if (!Number.isSafeInteger(id) || id <= 0) throw new Error('Missing key ID')
    return id
  },
  async decide(requestID: string, approve: boolean, modelKeyID?: number): Promise<{ status: DesktopDecision }> {
    const { data } = await apiClient.post<{ status: DesktopDecision }>('/auth/desktop/decision', {
      request_id: requestID,
      approve,
      ...(approve && modelKeyID !== undefined ? { model_key_id: modelKeyID } : {})
    })
    return data
  }
}

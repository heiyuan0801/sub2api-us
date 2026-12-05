import { apiClient } from './client'

export interface AutoTopUpConfig {
  enabled: boolean
  paused: boolean
  stripe_available: boolean
  publishable_key: string
  has_payment_method: boolean
  card_brand: string
  card_last4: string
  card_exp_month: number
  card_exp_year: number
  threshold_amount: number
  topup_amount: number
  monthly_cap: number
  monthly_spent: number
  consecutive_failures: number
  last_error: string
  last_triggered_at?: string | null
}

export interface AutoTopUpSetupIntent {
  client_secret: string
  publishable_key: string
  customer_id: string
}

export interface UpdateAutoTopUpRequest {
  enabled: boolean
  threshold_amount: number
  topup_amount: number
  monthly_cap: number
  payment_method_id?: string
}

export const autoTopUpAPI = {
  async getConfig(): Promise<AutoTopUpConfig> {
    const { data } = await apiClient.get<AutoTopUpConfig>('/payment/auto-topup')
    return data
  },

  async createSetupIntent(): Promise<AutoTopUpSetupIntent> {
    const { data } = await apiClient.post<AutoTopUpSetupIntent>('/payment/auto-topup/setup-intent')
    return data
  },

  async updateConfig(payload: UpdateAutoTopUpRequest): Promise<AutoTopUpConfig> {
    const { data } = await apiClient.put<AutoTopUpConfig>('/payment/auto-topup', payload)
    return data
  },

  async removePaymentMethod(): Promise<AutoTopUpConfig> {
    const { data } = await apiClient.delete<AutoTopUpConfig>('/payment/auto-topup/payment-method')
    return data
  },
}

export default autoTopUpAPI

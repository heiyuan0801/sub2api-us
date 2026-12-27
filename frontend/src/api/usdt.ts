import { apiClient } from './client'

export const networks: Record<string, string> = {
  tron: 'TRON · TRC20',
  polygon: 'Polygon PoS',
  ethereum: 'Ethereum · ERC20',
  bsc: 'BNB Smart Chain · BEP20',
  arbitrum: 'Arbitrum One',
  xlayer: 'X Layer · USDT0',
  plasma: 'Plasma · USDT0',
}

export function networkLabel(chain: string): string {
  return networks[chain] || chain
}

export interface LocalUSDTNetwork {
  chain: string
  contract: string
  confirmations: number
  enabled: boolean
  address: string
  revision: number
  last_height: number
  checked_at: string | null
  healthy: boolean
  watching: number
}

export type LocalUSDTConfig = Pick<LocalUSDTNetwork, 'chain' | 'enabled' | 'address' | 'revision'> & {
  endpoint: string
  api_key: string
}

export interface LocalUSDTReportResponse {
  ready: boolean
  networks: LocalUSDTNetwork[]
}

export const usdtAPI = {
  localReport: () => apiClient.get<LocalUSDTReportResponse>('/admin/payment/bepusdt-local'),
  saveLocal: (config: LocalUSDTConfig) => apiClient.put<{ saved: boolean }>('/admin/payment/bepusdt-local', config, { timeout: 25000 }),
}

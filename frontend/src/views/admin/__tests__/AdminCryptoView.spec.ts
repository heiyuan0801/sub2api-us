import { describe, expect, it, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import AdminCryptoView from '../AdminCryptoView.vue'
import * as cryptoAdminApi from '@/api/admin/crypto'

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key,
      locale: { value: 'zh' },
    }),
  }
})

vi.mock('@/components/layout/AppLayout.vue', () => ({
  default: { template: '<div><slot /></div>' },
}))

vi.mock('@/components/common/BaseDialog.vue', () => ({
  default: {
    props: ['show', 'title'],
    template: '<div v-if="show"><slot /><slot name="footer" /></div>',
  },
}))

vi.mock('@/api/admin/crypto', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/api/admin/crypto')>()
  return {
    ...actual,
    getCryptoSecurityStatus: vi.fn().mockResolvedValue({
      enabled: true,
      feature_enabled: true,
      can_setup: false,
      read_only: false,
    }),
    getCryptoConfig: vi.fn().mockResolvedValue({
      enabled: true,
      chains: ['bsc', 'ethereum'],
      rpc: {},
      rpc_configured: ['bsc'],
      sweep_global_threshold: 50,
      sweep_min_per_address: {},
      gas_topup: {},
      hot_wallet_evm: '0x1111111111111111111111111111111111111111',
      hot_wallet_solana: '',
      hot_index: 0,
      sweep_auto: true,
      confirmations: {},
      scan_range: {},
      scan_concurrency: {},
      credit_min_amount: 1,
      credit_max_amount: 10000,
      credit_multiplier: 1,
      credit_rate_mode: 'custom',
      native_price_url: '',
      evm_forwarder: {
        enabled: true,
        auto_rotate_legacy: true,
        treasury: '0x2222222222222222222222222222222222222222',
        init_code_hash: '0x' + 'ab'.repeat(32),
        hub_addresses: { bsc: '0x3333333333333333333333333333333333333333' },
      },
    }),
    getCryptoCreditRate: vi.fn().mockResolvedValue({
      mode: 'custom',
      configured_mode: 'custom',
      custom_rate: 1,
      effective_rate: 1.02,
      cached: false,
      cache_ttl_seconds: 600,
    }),
    getWalletStatus: vi.fn().mockResolvedValue({
      ok: true,
      configured: true,
      ready: true,
      enabled: true,
    }),
    getEVMForwarderStatus: vi.fn().mockResolvedValue({
      enabled: true,
      mode: 'create2_forwarder',
      treasury: '0x2222222222222222222222222222222222222222',
      init_code_hash: '0x' + 'ab'.repeat(32),
      operator_configured: true,
      operator_address: '0x4444444444444444444444444444444444444444',
      legacy_hd_eoa_count: 5,
      forwarder_count: 12,
      chains: [
        {
          chain: 'bsc',
          hub_address: '0x3333333333333333333333333333333333333333',
          status: 'verified',
          verified: true,
          paused: false,
          operator_authorized: true,
          hub_version: 2,
        },
      ],
    }),
    getPoolStatus: vi.fn().mockResolvedValue({
      free: { evm: 240 },
      low_watermark: 50,
    }),
    getChainStatus: vi.fn().mockResolvedValue({
      generated_at: '2026-12-26T00:00:00Z',
      summary: { enabled: 1, lagging: 0, stalled: 0, error: 0 },
      chains: [
        {
          chain: 'bsc',
          enabled: true,
          state: 'synced',
          confirmations: 3,
          scan_range: 100,
          head: 50000000,
          confirmed_head: 49999997,
          cursor: 49999997,
          unscanned: 0,
          progress_pct: 100,
          scan_speed_bpm: 20,
          head_speed_bpm: 20,
          eta_seconds: 0,
          cursor_updated_at: '2026-12-26T00:00:00Z',
          stalled_seconds: 0,
          pending_deposits: 0,
          last_error: null,
          nodes: [],
        },
      ],
    }),
    getHotWalletStatus: vi.fn().mockResolvedValue([]),
    getHotWalletAddress: vi.fn().mockResolvedValue({
      index: 0,
      evm: '0x4444444444444444444444444444444444444444',
      solana: '',
    }),
  }
})

vi.mock('@/api/admin/cryptoSigner', () => ({
  getSignerShardStatus: vi.fn().mockResolvedValue({
    configured: true,
    vault_version: 3,
    locked: false,
    auto_enabled: false,
  }),
  getSignerRiskNotice: vi.fn().mockResolvedValue({
    points: { zh: [], en: [] },
    phrases: { zh: 'I UNDERSTAND', en: 'I UNDERSTAND' },
    display_once: true,
    schemes: [],
  }),
}))

describe('AdminCryptoView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('renders Mode 3 CREATE2 forwarder status, KPI cards, and chain scanner health', async () => {
    const wrapper = mount(AdminCryptoView)
    await flushPromises()

    const text = wrapper.text()
    expect(text).toContain('admin.crypto.overview.mode3')
    expect(text).toContain('EVM 240')
    expect(text).toContain('1 USDT = $1.02')
    expect(text).toContain('create2_forwarder')
    expect(text).toContain('v2')
    expect(text).toContain('synced')
  })

  it('surfaces load error banner instead of silently hiding 403 CRYPTO_HTTPS_REQUIRED', async () => {
    const httpsErr = { status: 403, reason: 'CRYPTO_HTTPS_REQUIRED', message: 'HTTPS or a loopback tunnel is required' }
    vi.mocked(cryptoAdminApi.getCryptoSecurityStatus).mockRejectedValueOnce(httpsErr)
    vi.mocked(cryptoAdminApi.getCryptoConfig).mockRejectedValueOnce(httpsErr)

    const wrapper = mount(AdminCryptoView)
    await flushPromises()

    expect(wrapper.text()).toContain('HTTPS or a loopback tunnel is required (CRYPTO_HTTPS_REQUIRED)')
  })

  it('omits untouched Mode 2 / Mode 3 objects when saving basic config and prompts 2FA on CRYPTO_TOTP_REQUIRED', async () => {
    vi.mocked(cryptoAdminApi.getCryptoConfig).mockResolvedValueOnce({
      enabled: false,
      chains: ['bsc'],
      rpc: {},
      rpc_configured: [],
      sweep_global_threshold: 50,
      sweep_min_per_address: {},
      gas_topup: {},
      hot_wallet_evm: '',
      hot_wallet_solana: '',
      hot_index: 0,
      sweep_auto: false,
      confirmations: {},
      scan_range: {},
      scan_concurrency: {},
      credit_min_amount: 1,
      credit_max_amount: 10000,
      credit_multiplier: 1,
      credit_rate_mode: 'custom',
      native_price_url: '',
    })
    const updateSpy = vi.spyOn(cryptoAdminApi, 'updateCryptoConfig').mockRejectedValueOnce({
      status: 403,
      reason: 'CRYPTO_TOTP_REQUIRED',
      message: 'a fresh six-digit payment TOTP code is required',
    })

    const wrapper = mount(AdminCryptoView)
    await flushPromises()

    const saveBtn = wrapper.findAll('button').find(b => b.text().includes('admin.crypto.saveConfig'))
    expect(saveBtn).toBeTruthy()
    await saveBtn!.trigger('click')
    await flushPromises()

    expect(updateSpy).toHaveBeenCalledTimes(1)
    const sentPatch = updateSpy.mock.calls[0][0]
    expect(sentPatch.evm_forwarder).toBeUndefined()
    expect(sentPatch.shared_address).toBeUndefined()
    expect(wrapper.text()).toContain('admin.crypto.security.verifyDesc')
  })
})

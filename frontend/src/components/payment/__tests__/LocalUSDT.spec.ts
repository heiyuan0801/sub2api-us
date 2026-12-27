import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { decidePaymentLaunch } from '../paymentFlow'
import LocalUSDTSettings from '@/components/admin/payment/LocalUSDTSettings.vue'
import LocalUSDTInstructions from '../LocalUSDTInstructions.vue'
import LocalUSDTNetworkPicker from '../LocalUSDTNetworkPicker.vue'

const mocks = vi.hoisted(() => ({
  get: vi.fn(),
  put: vi.fn(),
  copy: vi.fn(),
  saved: vi.fn(),
}))

vi.mock('@/api/client', () => ({ apiClient: mocks }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard: mocks.copy }) }))
vi.mock('@/stores', () => ({ useAppStore: () => ({ showSuccess: mocks.saved }) }))

enableAutoUnmount(afterEach)
beforeEach(() => {
  vi.clearAllMocks()
})

const invoice = { chain: 'polygon', address: '0x' + 'a'.repeat(40), amount: '2.251108' }
const result = { order_id: 50, fee_rate: 0, pay_amount: 2.25, amount: 2.25, expires_at: '2099-01-01T01:00:00Z' }

describe('Local USDT checkout', () => {
  it.each([false, true])('uses the server invoice on mobile=%s and never persists a payment address', (isMobile) => {
    const context = { visibleMethod: 'bepusdt_local', orderType: 'balance' as const, isMobile }
    const decision = decidePaymentLaunch({
      ...result,
      payment_mode: 'redirect',
      pay_url: 'https://example.org',
      qr_code: 'stale',
      usdt_invoice: invoice,
    }, context)
    expect(decision.kind).toBe('qr_waiting')
    expect(decision.paymentState.qrCode).toBe(invoice.address)
    expect(decision.paymentState.payUrl).toBe('')
    expect(JSON.stringify(decision.recovery)).not.toContain(invoice.address)
    expect(decidePaymentLaunch(result, context).kind).toBe('unhandled')
    expect(decidePaymentLaunch({ ...result, usdt_invoice: { ...invoice, amount: '2.25' } }, context).kind).toBe('unhandled')
  })

  it('copies the full decimal string without conversion and copies the address separately', async () => {
    const wrapper = mount(LocalUSDTInstructions, { props: { invoice } })
    await wrapper.get('[title="usdt.local.copyAmount"]').trigger('click')
    expect(mocks.copy).toHaveBeenCalledWith('2.251108')
    await wrapper.get('[aria-label="usdt.copy"]').trigger('click')
    expect(mocks.copy).toHaveBeenCalledWith(invoice.address)
  })

  it('offers only the configured networks', async () => {
    const wrapper = mount(LocalUSDTNetworkPicker, { props: { modelValue: '', choices: ['tron', 'polygon'] } })
    expect(wrapper.text()).not.toContain('Ethereum')
    await wrapper.get('input[value="polygon"]').setValue()
    expect(wrapper.emitted('update:modelValue')).toEqual([['polygon']])
  })

  it('requires address approval, uses a revision and resets secrets after saving', async () => {
    const row = {
      chain: 'polygon',
      contract: '0xc2132D05D31c914a87C6611C10748AEb04B58e8F',
      confirmations: 32,
      enabled: false,
      address: '',
      revision: 0,
      last_height: 0,
      checked_at: null,
      healthy: false,
      watching: 0,
    }
    mocks.get.mockResolvedValue({ data: { ready: true, networks: [row] } })
    mocks.put.mockResolvedValue({ data: { saved: true } })

    const wrapper = mount(LocalUSDTSettings, {
      global: { stubs: { TotpStepUpDialog: true } },
    })
    await flushPromises()

    await wrapper.get('button[role="switch"]').trigger('click')
    await wrapper.get('input[placeholder="0x…"]').setValue(invoice.address)
    await wrapper.get('input[type="password"]').setValue('https://example.org/v2/fake')

    const saveBtn = wrapper.get('[data-testid="local-usdt-save"]')
    expect(saveBtn.attributes('disabled')).toBeDefined()

    await wrapper.get('[data-testid="local-usdt-approve"]').setValue(true)
    expect(saveBtn.attributes('disabled')).toBeUndefined()

    await saveBtn.trigger('click')
    await flushPromises()

    expect(mocks.put).toHaveBeenCalledWith('/admin/payment/bepusdt-local', {
      revision: 0,
      chain: 'polygon',
      enabled: true,
      address: invoice.address,
      endpoint: 'https://example.org/v2/fake',
      api_key: '',
    }, expect.anything())
    expect((wrapper.get('input[type="password"]').element as HTMLInputElement).value).toBe('')
  })
})

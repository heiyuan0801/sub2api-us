import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import UserOrdersView from '../UserOrdersView.vue'
import type { OrderReceipt, PaymentOrder } from '@/types/payment'

const paymentApiMock = vi.hoisted(() => ({
  getMyOrders: vi.fn(),
  getRefundEligibleProviders: vi.fn(),
  getOrderReceipt: vi.fn(),
}))

const userApiMock = vi.hoisted(() => ({
  updateBillingProfile: vi.fn(),
}))

const pdfMock = vi.hoisted(() => ({
  downloadReceiptPdf: vi.fn(),
  openPrintableReceipt: vi.fn().mockReturnValue(true),
  hasNonLatinReceiptContent: vi.fn().mockReturnValue(false),
}))

const appStoreMock = vi.hoisted(() => ({
  showError: vi.fn(),
  showSuccess: vi.fn(),
}))

vi.mock('@/api/payment', () => ({ paymentAPI: paymentApiMock }))
vi.mock('@/api/user', () => ({ userAPI: userApiMock }))
vi.mock('@/utils/receiptPdf', () => pdfMock)
vi.mock('@/stores', () => ({ useAppStore: () => appStoreMock }))
vi.mock('vue-router', () => ({ useRouter: () => ({ push: vi.fn() }) }))
vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ locale: { value: 'en' }, t: (key: string) => key }),
}))

enableAutoUnmount(afterEach)

const sampleOrders: PaymentOrder[] = [
  {
    id: 101,
    user_id: 7,
    amount: 50,
    pay_amount: 50,
    currency: 'USD',
    fee_rate: 0,
    payment_type: 'stripe',
    out_trade_no: 'sub2_101',
    status: 'COMPLETED',
    order_type: 'balance',
    created_at: '2026-12-05T01:00:00Z',
    expires_at: '2026-12-05T01:30:00Z',
    paid_at: '2026-12-05T01:02:00Z',
    refund_amount: 0,
  },
  {
    id: 102,
    user_id: 7,
    amount: 20,
    pay_amount: 20,
    currency: 'USD',
    fee_rate: 0,
    payment_type: 'stripe',
    out_trade_no: 'sub2_102',
    status: 'PENDING',
    order_type: 'balance',
    created_at: '2026-12-05T02:00:00Z',
    expires_at: '2026-12-05T02:30:00Z',
    refund_amount: 0,
  },
  {
    id: 103,
    user_id: 7,
    amount: 100,
    pay_amount: 100,
    currency: 'USD',
    fee_rate: 0,
    payment_type: 'stripe',
    out_trade_no: 'sub2_103',
    status: 'REFUNDED',
    order_type: 'balance',
    created_at: '2026-12-04T02:00:00Z',
    expires_at: '2026-12-04T02:30:00Z',
    paid_at: '2026-12-04T02:05:00Z',
    refund_amount: 100,
  },
]

const sampleReceipt: OrderReceipt = {
  document_title: 'Payment Receipt',
  receipt_number: 'REC-101-20261205',
  issued_at: '2026-12-05T03:00:00Z',
  paid_at: '2026-12-05T01:02:00Z',
  order_id: 101,
  out_trade_no: 'sub2_101',
  order_type: 'balance',
  item_description: 'API Credit Top-up ($50.00 USD)',
  payment_method: 'stripe',
  status: 'COMPLETED',
  currency: 'USD',
  pay_amount: 50,
  credit_amount: 50,
  bonus_amount: 0,
  refund_amount: 0,
  seller: {
    name: 'CloudGateway Inc.',
    address: '548 Market St, San Francisco',
    email: 'billing@cloudgateway.example',
    tax_id: '',
    footer_note: '',
  },
  buyer: {
    name: 'alice',
    email: 'alice@example.com',
    address: '',
    country: '',
    tax_id: '',
  },
}

describe('UserOrdersView payment receipt download', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    paymentApiMock.getMyOrders.mockResolvedValue({ data: { items: sampleOrders, total: 3 } })
    paymentApiMock.getRefundEligibleProviders.mockResolvedValue({ data: { provider_instance_ids: [] } })
    paymentApiMock.getOrderReceipt.mockResolvedValue({ data: sampleReceipt })
    userApiMock.updateBillingProfile.mockResolvedValue({
      billing_name: 'Acme LLC',
      billing_address: '100 Main St',
      billing_country: 'United States',
      billing_tax_id: 'US-999',
    })
  })

  it('shows Receipt button for completed/refunded orders, hides for pending, allows editing billing info and downloading PDF', async () => {
    const wrapper = mount(UserOrdersView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          OrderTable: {
            props: ['orders'],
            template: '<div><div v-for="row in orders" :key="row.id"><slot name="actions" :row="row" /></div></div>',
          },
          BaseDialog: {
            props: ['show', 'title'],
            template: '<div v-if="show"><slot /><slot name="footer" /></div>',
          },
          Select: true,
          Icon: true,
          Pagination: true,
        },
      },
    })
    await flushPromises()

    expect(wrapper.find('[data-testid="download-receipt-btn-101"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="download-receipt-btn-103"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="download-receipt-btn-102"]').exists()).toBe(false)

    await wrapper.get('[data-testid="download-receipt-btn-101"]').trigger('click')
    await flushPromises()

    expect(paymentApiMock.getOrderReceipt).toHaveBeenCalledWith(101)
    expect(wrapper.get('[data-testid="receipt-preview"]').text()).toContain('REC-101-20261205')
    expect(wrapper.get('[data-testid="receipt-preview"]').text()).toContain('payment.receipt.billingEmptyPrompt')

    // Edit buyer billing info inline
    await wrapper.get('[data-testid="toggle-receipt-billing-edit"]').trigger('click')
    expect(wrapper.find('[data-testid="receipt-billing-editor"]').exists()).toBe(true)
    const inputs = wrapper.findAll('[data-testid="receipt-billing-editor"] input')
    await inputs[0].setValue('Acme LLC')
    await inputs[1].setValue('United States')
    await inputs[2].setValue('US-999')
    await wrapper.get('[data-testid="receipt-billing-editor"] textarea').setValue('100 Main St')

    await wrapper.get('[data-testid="save-receipt-billing-btn"]').trigger('click')
    await flushPromises()

    expect(userApiMock.updateBillingProfile).toHaveBeenCalledWith({
      billing_name: 'Acme LLC',
      billing_address: '100 Main St',
      billing_country: 'United States',
      billing_tax_id: 'US-999',
    })
    expect(paymentApiMock.getOrderReceipt).toHaveBeenCalledTimes(2)

    // Download PDF and Print fallback
    await wrapper.get('[data-testid="confirm-download-receipt-pdf-btn"]').trigger('click')
    expect(pdfMock.downloadReceiptPdf).toHaveBeenCalledTimes(1)

    await wrapper.get('[data-testid="print-receipt-btn"]').trigger('click')
    expect(pdfMock.openPrintableReceipt).toHaveBeenCalledTimes(1)
  })
})

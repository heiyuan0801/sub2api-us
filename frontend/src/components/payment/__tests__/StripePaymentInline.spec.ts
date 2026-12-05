import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, shallowMount } from '@vue/test-utils'

enableAutoUnmount(afterEach)

const loadStripe = vi.hoisted(() => vi.fn())
const stripeElements = vi.hoisted(() => ({
  create: vi.fn(),
}))
const stripePaymentElement = vi.hoisted(() => ({
  mount: vi.fn(),
  on: vi.fn(),
}))
const stripeInstance = vi.hoisted(() => ({
  elements: vi.fn(),
  confirmPayment: vi.fn(),
}))

vi.mock('vue-router', async () => {
  const actual = await vi.importActual<typeof import('vue-router')>('vue-router')
  return {
    ...actual,
    useRouter: () => ({ resolve: vi.fn(() => ({ href: '/payment/stripe-popup' })) }),
  }
})

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  }
})

vi.mock('@/stores', () => ({
  useAppStore: () => ({ showError: vi.fn() }),
}))

vi.mock('@/api/payment', () => ({
  paymentAPI: { cancelOrder: vi.fn() },
}))

vi.mock('@stripe/stripe-js/pure', () => ({
  loadStripe,
}))

import StripePaymentInline from '../StripePaymentInline.vue'

function mountInline(props: Record<string, unknown> = {}) {
  return shallowMount(StripePaymentInline, {
    props: {
      orderId: 42,
      amount: 20,
      payAmount: 20,
      clientSecret: 'pi_secret_inline',
      publishableKey: 'pk_test_inline',
      currency: 'USD',
      ...props,
    },
    global: {
      stubs: { Icon: true },
    },
  })
}

describe('StripePaymentInline dynamic payment method ordering', () => {
  beforeEach(() => {
    loadStripe.mockReset().mockResolvedValue(stripeInstance)
    stripeElements.create.mockReset().mockReturnValue(stripePaymentElement)
    stripePaymentElement.mount.mockReset()
    stripePaymentElement.on.mockReset()
    stripeInstance.elements.mockReset().mockReturnValue(stripeElements)
  })

  it('omits paymentMethodOrder by default for general Stripe checkout', async () => {
    mountInline()
    await flushPromises()
    await flushPromises()

    expect(stripeElements.create).toHaveBeenCalledWith('payment', { layout: 'tabs' })
    const [, options] = stripeElements.create.mock.calls[0] as [string, Record<string, unknown>]
    expect(options).not.toHaveProperty('paymentMethodOrder')
  })

  it.each(['alipay', 'wechat_pay'])('keeps explicit single-method preference when method=%s', async (method) => {
    mountInline({ method })
    await flushPromises()
    await flushPromises()

    expect(stripeElements.create).toHaveBeenCalledWith('payment', {
      layout: 'tabs',
      paymentMethodOrder: [method],
    })
  })
})

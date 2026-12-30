import { describe, expect, it } from 'vitest'
import {
  METHOD_ORDER,
  PAYMENT_CURRENCY_OPTIONS,
  PROVIDER_CALLBACK_PATHS,
  PROVIDER_CONFIG_FIELDS,
  PROVIDER_SUPPORTED_TYPES,
  RETURN_PATH,
  WEBHOOK_PATHS,
  isBuiltInAlipayMethod,
  isBuiltInWxpayMethod,
  parseEasyPayCustomMethods,
  serializeEasyPayCustomMethods,
} from '@/components/payment/providerConfig'

function findField(providerKey: string, key: string) {
  const fields = PROVIDER_CONFIG_FIELDS[providerKey] || []
  return fields.find(field => field.key === key)
}

describe('PROVIDER_CONFIG_FIELDS.wxpay', () => {
  it('keeps admin form validation aligned with backend-required credentials', () => {
    expect(findField('wxpay', 'publicKeyId')?.optional).toBeFalsy()
    expect(findField('wxpay', 'certSerial')?.optional).toBeFalsy()
  })

  it('only keeps the simplified visible credential set in the admin form', () => {
    expect(findField('wxpay', 'mpAppId')).toBeUndefined()
    expect(findField('wxpay', 'h5AppName')).toBeUndefined()
    expect(findField('wxpay', 'h5AppUrl')).toBeUndefined()
  })
})

describe('PROVIDER_CONFIG_FIELDS.airwallex', () => {
  it('adds currency config with CNY as the default', () => {
    const currency = findField('airwallex', 'currency')

    expect(currency?.defaultValue).toBe('CNY')
    expect(currency?.hintKey).toBe('admin.settings.payment.field_paymentCurrencyHint')
    expect(currency?.options).toBe(PAYMENT_CURRENCY_OPTIONS)
  })

  it('marks accountId as optional and explains when it can be left blank', () => {
    const accountId = findField('airwallex', 'accountId')

    expect(accountId?.optional).toBe(true)
    expect(accountId?.clearable).toBe(true)
    expect(accountId?.hintKey).toBe('admin.settings.payment.field_accountIdHint')
  })

  it('explains that apiBase must match the Airwallex key environment', () => {
    expect(findField('airwallex', 'apiBase')?.hintKey).toBe('admin.settings.payment.field_airwallexApiBaseHint')
  })
})

describe('PROVIDER_CONFIG_FIELDS.stripe', () => {
  it('adds currency config with CNY as the default', () => {
    const currency = findField('stripe', 'currency')

    expect(currency?.defaultValue).toBe('CNY')
    expect(currency?.hintKey).toBe('admin.settings.payment.field_paymentCurrencyHint')
    expect(currency?.options).toBe(PAYMENT_CURRENCY_OPTIONS)
  })
})

describe('PROVIDER_CONFIG_FIELDS.waffo', () => {
  it('registers waffo types, method order, webhook path, and callback paths', () => {
    expect(PROVIDER_SUPPORTED_TYPES.waffo).toEqual(['waffo'])
    expect(METHOD_ORDER).toContain('waffo')
    expect(WEBHOOK_PATHS.waffo).toBe('/api/v1/payment/webhook/waffo')
    expect(PROVIDER_CALLBACK_PATHS.waffo).toEqual({
      notifyUrl: '/api/v1/payment/webhook/waffo',
      returnUrl: RETURN_PATH,
    })
  })

  it('defines the pinned 10 Waffo Pancake config fields with defaults and hints', () => {
    const keys = (PROVIDER_CONFIG_FIELDS.waffo || []).map(field => field.key)
    expect(keys).toEqual([
      'merchantId',
      'storeId',
      'privateKey',
      'productId',
      'currency',
      'taxCategory',
      'environment',
      'allowPromotionCodes',
      'webhookPublicKey',
      'apiBase',
    ])

    expect(findField('waffo', 'merchantId')).toMatchObject({
      label: 'Merchant ID',
      sensitive: false,
      placeholder: 'MER_...',
      hintKey: 'admin.settings.payment.field_waffoMerchantIdHint',
    })
    expect(findField('waffo', 'storeId')).toMatchObject({
      label: 'Store ID',
      sensitive: false,
      placeholder: 'STO_...',
      hintKey: 'admin.settings.payment.field_waffoStoreIdHint',
    })
    expect(findField('waffo', 'privateKey')).toMatchObject({
      label: '',
      sensitive: true,
      hintKey: 'admin.settings.payment.field_waffoPrivateKeyHint',
    })
    expect(findField('waffo', 'productId')).toMatchObject({
      label: 'Product ID',
      sensitive: false,
      optional: true,
      clearable: true,
      placeholder: 'PROD_...',
      hintKey: 'admin.settings.payment.field_waffoProductIdHint',
    })
    expect(findField('waffo', 'currency')).toMatchObject({
      defaultValue: 'USD',
      hintKey: 'admin.settings.payment.field_paymentCurrencyHint',
      options: PAYMENT_CURRENCY_OPTIONS,
    })
    expect(findField('waffo', 'taxCategory')?.defaultValue).toBe('saas')
    expect(findField('waffo', 'taxCategory')?.options?.map(opt => opt.value)).toEqual([
      'saas',
      'digital_goods',
      'software',
      'ebook',
      'online_course',
      'consulting',
      'professional_service',
    ])
    expect(findField('waffo', 'environment')?.defaultValue).toBe('auto')
    expect(findField('waffo', 'environment')?.options?.map(opt => opt.value)).toEqual(['auto', 'prod', 'test'])
    expect(findField('waffo', 'allowPromotionCodes')?.defaultValue).toBe('false')
    expect(findField('waffo', 'allowPromotionCodes')?.options?.map(opt => opt.value)).toEqual(['false', 'true'])
    expect(findField('waffo', 'webhookPublicKey')).toMatchObject({
      sensitive: false,
      optional: true,
      clearable: true,
      multiline: true,
      hintKey: 'admin.settings.payment.field_waffoWebhookPublicKeyHint',
    })
    expect(findField('waffo', 'apiBase')).toMatchObject({
      sensitive: false,
      optional: true,
      defaultValue: 'https://api.waffo.ai',
      placeholder: 'https://api.waffo.ai',
      hintKey: 'admin.settings.payment.field_waffoApiBaseHint',
    })
  })
})

describe('PROVIDER_CONFIG_FIELDS.easypay', () => {
  it('exposes optional clearable backupApiBase and usdToCnyRate fields with hints', () => {
    expect(findField('easypay', 'backupApiBase')).toMatchObject({
      sensitive: false,
      optional: true,
      clearable: true,
      hintKey: 'admin.settings.payment.field_backupApiBaseHint',
    })
    expect(findField('easypay', 'usdToCnyRate')).toMatchObject({
      sensitive: false,
      optional: true,
      clearable: true,
      placeholder: '7.2',
      hintKey: 'admin.settings.payment.field_usdToCnyRateHint',
    })
  })
})

describe('EasyPay custom methods config', () => {
  it('parses customMethods from the JSON string stored in provider config', () => {
    expect(parseEasyPayCustomMethods(
      '[{"type":"ldc","upstreamType":"epay","displayName":"LDC"},{"type":"usdt_trc20","upstreamType":"usdt","displayName":"USDT-TRC20"}]',
    )).toEqual([
      { type: 'ldc', upstreamType: 'epay', displayName: 'LDC' },
      { type: 'usdt_trc20', upstreamType: 'usdt', displayName: 'USDT-TRC20' },
    ])
  })

  it('serializes non-empty custom methods into the config string format', () => {
    expect(serializeEasyPayCustomMethods([
      { type: 'ldc', upstreamType: 'epay', displayName: 'LDC' },
      { type: '  ', upstreamType: 'ignored', displayName: 'Ignored' },
      { type: 'usdt_trc20', upstreamType: 'usdt', displayName: '' },
    ])).toBe('[{"type":"ldc","upstreamType":"epay","displayName":"LDC"},{"type":"usdt_trc20","upstreamType":"usdt","displayName":""}]')
  })

  it('returns an empty string for invalid or empty custom methods', () => {
    expect(parseEasyPayCustomMethods('not-json')).toEqual([])
    expect(serializeEasyPayCustomMethods([{ type: '', upstreamType: 'epay', displayName: 'LDC' }])).toBe('')
  })
})

describe('built-in payment method helpers', () => {
  it('only treats exact built-in aliases as Alipay or WeChat Pay', () => {
    expect(isBuiltInAlipayMethod('alipay')).toBe(true)
    expect(isBuiltInAlipayMethod('alipay_direct')).toBe(true)
    expect(isBuiltInAlipayMethod('card_alipay')).toBe(false)

    expect(isBuiltInWxpayMethod('wxpay')).toBe(true)
    expect(isBuiltInWxpayMethod('wxpay_direct')).toBe(true)
    expect(isBuiltInWxpayMethod('card_wxpay')).toBe(false)
  })
})

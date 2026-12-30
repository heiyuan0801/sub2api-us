/**
 * Payment System Type Definitions
 */

import type { PlazaModel } from '@/api/modelPlaza'

// ==================== Enums / Union Types ====================

export type OrderStatus =
  | 'PENDING'
  | 'PAID'
  | 'RECHARGING'
  | 'COMPLETED'
  | 'EXPIRED'
  | 'CANCELLED'
  | 'FAILED'
  | 'REFUND_REQUESTED'
  | 'REFUNDING'
  | 'REFUND_PENDING'
  | 'PARTIALLY_REFUNDED'
  | 'REFUNDED'
  | 'REFUND_FAILED'

export type PaymentType = 'alipay' | 'wxpay' | 'alipay_direct' | 'wxpay_direct' | 'stripe' | 'easypay' | 'airwallex' | 'bepusdt' | 'bepusdt_local' | 'waffo'

export type OrderType = 'balance' | 'subscription'

// ==================== Configuration ====================

/** 充值赠送档位：支付金额 ≥ min_amount 时在到账基数上赠送 bonus_percent% */
export interface RechargeBonusTier {
  min_amount: number
  bonus_percent: number
}

export interface PaymentConfig {
  payment_enabled: boolean
  min_amount: number
  max_amount: number
  daily_limit: number
  max_pending_orders: number
  order_timeout_minutes: number
  balance_disabled: boolean
  balance_recharge_multiplier: number
  subscription_usd_to_cny_rate: number
  enabled_payment_types: PaymentType[]
  help_image_url: string
  help_text: string
  stripe_publishable_key: string
}

export interface MethodLimit {
  networks?: string[]
  currency?: string
  exchange_rate?: number
  display_name?: string
  daily_limit: number
  daily_used: number
  daily_remaining: number
  single_min: number
  single_max: number
  fee_rate: number
  available: boolean
}

/** Response from /payment/limits API */
export interface MethodLimitsResponse {
  methods: Record<string, MethodLimit>
  global_min: number  // widest min across all methods; 0 = no minimum
  global_max: number  // widest max across all methods; 0 = no maximum
}

/** Response from /payment/checkout-info API — single call for the payment page */
export interface CheckoutInfoResponse {
  methods: Record<string, MethodLimit>
  global_min: number
  global_max: number
  plans: SubscriptionPlan[]
  balance_disabled: boolean
  balance_recharge_multiplier: number
  /** Subscription CNY conversion rate (1 USD = X CNY); 0 = disabled, plan price is charged as-is */
  subscription_usd_to_cny_rate: number
  recharge_fee_rate: number
  /** 充值赠送阶梯（按 min_amount 升序）；缺失/空数组 = 不赠送 */
  recharge_bonus_tiers?: RechargeBonusTier[]
  /** 阶梯模式：bonus 赠金 / discount 折扣；缺失按 bonus */
  recharge_bonus_mode?: string
  /** 充值页金额区顶部的 Markdown 活动文案；空 = 不展示 */
  recharge_bonus_notice?: string
  /** 首充固定赠金配置与当前用户是否具备资格 */
  first_recharge_bonus_enabled?: boolean
  first_recharge_bonus_mode?: 'fixed' | 'percent' | string
  first_recharge_bonus_min_amount?: number
  first_recharge_bonus_max_amount?: number
  first_recharge_bonus_amount?: number
  first_recharge_bonus_percent?: number
  first_recharge_bonus_eligible?: boolean
  help_text: string
  help_image_url: string
  stripe_publishable_key: string
  /** When true, Alipay payments on mobile always show the QR code instead of redirecting */
  alipay_force_qrcode?: boolean
  /** When true, official Alipay mobile orders use precreate plus an Alipay app deep link */
  alipay_mobile_precreate_deep_link?: boolean
}

// ==================== Orders ====================

export interface LocalUSDTInvoice {
  chain: string
  address: string
  amount: string
}

export interface PaymentOrder {
  payment_trade_no?: string
  usdt_invoice?: LocalUSDTInvoice
  id: number
  user_id: number
  amount: number
  pay_amount: number
  currency?: string
  fee_rate: number
  /** 充值赠送额度（USD），已计入 amount */
  bonus_amount?: number
  payment_type: string
  out_trade_no: string
  status: OrderStatus
  order_type: OrderType
  created_at: string
  expires_at: string
  paid_at?: string
  completed_at?: string
  refund_amount: number
  refund_reason?: string
  refund_requested_at?: string
  refund_requested_by?: number
  refund_request_reason?: string
  plan_id?: number
  provider_instance_id?: string
}

export interface ReceiptSellerInfo {
  name: string
  address: string
  email: string
  tax_id: string
  footer_note: string
}

export interface ReceiptBuyerInfo {
  name: string
  email: string
  address: string
  country: string
  tax_id: string
}

export interface OrderReceipt {
  document_title: string
  receipt_number: string
  issued_at: string
  paid_at?: string | null
  order_id: number
  out_trade_no: string
  order_type: string
  item_description: string
  payment_method: string
  status: OrderStatus | string
  currency: string
  pay_amount: number
  credit_amount: number
  bonus_amount: number
  refund_amount: number
  seller: ReceiptSellerInfo
  buyer: ReceiptBuyerInfo
}

// ==================== Plans & Channels ====================

export const subscriptionPlanTags = ['recommended', 'popular', 'new'] as const
export type SubscriptionPlanTag = typeof subscriptionPlanTags[number]
export type PlanVisibilityScope = 'all' | 'users' | 'groups'

export interface PlanPriceChange {
  id: number
  plan_id: number
  plan_name: string
  group_id: number
  currency: string
  old_price: number
  new_price: number
  delta: number
  percent: number | null
  reason: string
  actor_id: number
  cancelled_by?: number
  status: 'pending' | 'applied' | 'cancelled' | 'conflict'
  effective_at: string
  created_at: string
  resolved_at?: string
}

export interface PlanPriceChangeRequest {
  expected_price: number
  new_price: number
  reason: string
  effective_at?: string
}

export interface SubscriptionPlan {
  id: number
  group_id: number
  group_platform?: string
  group_name?: string
  rate_multiplier?: number
  peak_rate_enabled?: boolean
  peak_start?: string
  peak_end?: string
  peak_rate_multiplier?: number
  window_hours?: number
  window_limit_usd?: number | null
  allow_balance_overflow?: boolean
  daily_limit_usd?: number | null
  weekly_limit_usd?: number | null
  monthly_limit_usd?: number | null
  supported_model_scopes?: string[]
  name: string
  description: string
  price: number
  original_price?: number
  /** Display-only ISO 4217 currency label (e.g. "NZD"); empty means no label */
  currency?: string
  validity_days: number
  validity_unit: string
  /** Stored as JSON string in backend; API layer should parse before use */
  features: string[]
  /** Optional Waffo Pancake Subscription Product ID for native recurring billing (admin config) */
  waffo_product_id?: string
  /** True when the plan uses Waffo Pancake native recurring subscription checkout */
  waffo_recurring?: boolean
  for_sale: boolean
  sort_order: number
  display_tags?: SubscriptionPlanTag[]
  visibility_scope?: PlanVisibilityScope
  visibility_user_ids?: number[]
  visibility_group_ids?: number[]
}

export interface PublicSubscriptionPlan extends Omit<SubscriptionPlan, 'for_sale' | 'sort_order' | 'waffo_product_id'> {
  group_description?: string
  image_rate_independent?: boolean
  image_rate_multiplier?: number
  video_rate_independent?: boolean
  video_rate_multiplier?: number
  long_context_pricing_enabled?: boolean
  product_name?: string
  models: PlazaModel[]
}

export interface PublicSubscriptionPlansResponse {
  subscription_enabled: boolean
  payment_enabled: boolean
  subscription_usd_to_cny_rate: number
  plans: PublicSubscriptionPlan[]
}

export interface PaymentChannel {
  id: number
  group_id?: number
  name: string
  platform: string
  rate_multiplier: number
  description: string
  models: string[]
  features: string[]
  enabled: boolean
}

// ==================== Providers ====================

export interface ProviderInstance {
  id: number
  provider_key: string
  name: string
  config: Record<string, string>
  supported_types: string[]
  enabled: boolean
  payment_mode: string
  refund_enabled: boolean
  allow_user_refund: boolean
  limits: string
  sort_order: number
}

// ==================== Request / Response ====================

export interface CreateOrderRequest {
  usdt_chain?: string
  amount: number
  payment_type: string
  order_type: string
  plan_id?: number
  return_url?: string
  payment_source?: string
  openid?: string
  wechat_resume_token?: string
  is_mobile?: boolean
}

export type CreateOrderResultType = 'order_created' | 'oauth_required' | 'jsapi_ready'

export interface WechatOAuthInfo {
  authorize_url?: string
  appid?: string
  openid?: string
  scope?: string
  state?: string
  redirect_url?: string
}

export interface WechatJSAPIPayload {
  appId?: string
  timeStamp?: string
  nonceStr?: string
  package?: string
  signType?: string
  paySign?: string
}

export interface CreateOrderResult {
  usdt_invoice?: LocalUSDTInvoice
  order_id: number
  amount: number
  pay_url?: string
  qr_code?: string
  client_secret?: string
  intent_id?: string
  currency?: string
  country_code?: string
  payment_env?: string
  pay_amount: number
  fee_rate: number
  bonus_amount?: number
  expires_at: string
  result_type?: CreateOrderResultType
  payment_type?: string
  out_trade_no?: string
  payment_mode?: string
  resume_token?: string
  alipay_mobile_precreate_deep_link?: boolean
  oauth?: WechatOAuthInfo
  jsapi?: WechatJSAPIPayload
  jsapi_payload?: WechatJSAPIPayload
}

export type CurrencyAmounts = Record<string, number>

export interface DailyPaymentStats {
  date: string
  amount: CurrencyAmounts
  count: number
}

export interface PaymentMethodStats {
  type: string
  amount: CurrencyAmounts
  count: number
}

export interface TopUserPaymentStats {
  user_id: number
  email: string
  amount: number
}

export interface DashboardStats {
  today_amount: CurrencyAmounts
  total_amount: CurrencyAmounts
  today_count: number
  total_count: number
  avg_amount: CurrencyAmounts
  daily_series: DailyPaymentStats[]
  payment_methods: PaymentMethodStats[]
  top_users: Record<string, TopUserPaymentStats[]>
}

// ==================== Stripe Disputes & Payment Exceptions ====================

export type StripeDisputeResolveAction = 'release' | 'restrict' | 'retry_alert' | 'rematch'

export interface StripeDisputeRecord {
  id: number
  provider_instance_id: number | string | null
  stripe_dispute_id: string
  charge_id: string
  payment_intent_id: string
  order_id: number | null
  user_id: number | null
  status: string
  match_status: 'matched' | 'unmatched' | string
  restricted: boolean
  restriction_override?: string | null
  /** Stripe smallest currency unit (e.g. cents for USD) */
  amount: number
  amount_major: number
  currency: string
  reason: string
  last_event_at?: string | null
  alert_status: 'pending' | 'sent' | 'failed' | string
  alert_attempts?: number
  alert_error?: string
  updated_at: string
  created_at?: string
}

export interface StripeDisputeEvent {
  id?: number
  stripe_event_id?: string
  event_type?: string
  status?: string
  charge_id?: string
  payment_intent_id?: string
  detail?: string | null
  event_at?: string | null
  received_at?: string | null
  applied?: boolean
  created_at?: string
}

export interface StripeDisputeActionLog {
  id?: number
  action: string
  reason?: string | null
  operator?: string | null
  actor_id?: number | null
  admin_user_id?: number | null
  restricted_before?: boolean
  restricted_after?: boolean
  created_at?: string
}

export interface StripeDisputeDetailResponse extends Partial<StripeDisputeRecord> {
  dispute?: StripeDisputeRecord
  events?: StripeDisputeEvent[]
  actions?: StripeDisputeActionLog[]
}

export type StripeExceptionReason =
  | 'unmatched_payment_intent'
  | 'unsupported_stripe_account'
  | 'ambiguous_provider'
  | 'order_reference_mismatch'
  | 'currency_mismatch'
  | 'amount_mismatch'
  | 'charge_mismatch'
  | 'payment_after_expiry'

export interface StripePaymentException {
  id: number
  /** 0 indicates verification provider instance ambiguity */
  provider_instance_id: number
  stripe_account: string
  livemode: boolean
  stripe_event_id: string
  payment_intent_id: string
  charge_id: string
  order_id: number | null
  expected_order_ref: string
  /** Major currency unit */
  amount: number
  currency: string
  reason: StripeExceptionReason | string
  event_at?: string | null
  created_at: string
}

/**
 * User Subscription API
 * API for regular users to view their own subscriptions and progress
 */

import { apiClient } from './client'
import type { UserSubscription, SubscriptionProgress } from '@/types'

/**
 * Subscription summary for user dashboard
 */
export interface SubscriptionSummary {
  active_count: number
  total_used_usd: number
  subscriptions: Array<{
    id: number
    group_id: number
    group_name: string
    status: string
    window_hours?: number
    window_used_usd?: number
    window_limit_usd?: number | null
    allow_balance_overflow?: boolean
    overflow_to_balance?: boolean
    daily_used_usd?: number
    daily_limit_usd?: number
    weekly_used_usd?: number
    weekly_limit_usd?: number
    monthly_used_usd?: number
    monthly_limit_usd?: number
    daily_progress?: number | null
    weekly_progress?: number | null
    monthly_progress?: number | null
    expires_at?: string | null
    days_remaining?: number | null
  }>
}

/**
 * Get list of current user's subscriptions
 */
export async function getMySubscriptions(): Promise<UserSubscription[]> {
  const response = await apiClient.get<UserSubscription[]>('/subscriptions')
  return response.data
}

/**
 * Get current user's active subscriptions
 */
export async function getActiveSubscriptions(): Promise<UserSubscription[]> {
  const response = await apiClient.get<UserSubscription[]>('/subscriptions/active')
  return response.data
}

export interface SubscriptionProgressInfo {
  subscription: UserSubscription
  progress: SubscriptionProgress
}

/** Get the active subscriptions and progress calculated from the same snapshot. */
export async function getSubscriptionsProgress(): Promise<SubscriptionProgressInfo[]> {
  const response = await apiClient.get<SubscriptionProgressInfo[]>('/subscriptions/progress')
  return response.data
}

/**
 * Get subscription summary for dashboard display
 */
export async function getSubscriptionSummary(): Promise<SubscriptionSummary> {
  const response = await apiClient.get<SubscriptionSummary>('/subscriptions/summary')
  return response.data
}

/**
 * Get progress for a specific subscription
 */
export async function getSubscriptionProgress(
  subscriptionId: number
): Promise<SubscriptionProgress> {
  const response = await apiClient.get<SubscriptionProgress>(
    `/subscriptions/${subscriptionId}/progress`
  )
  return response.data
}

/**
 * Toggle Extra Usage (wallet balance overflow) for a subscription
 */
export async function updateSubscriptionOverflow(
  subscriptionId: number,
  overflowToBalance: boolean
): Promise<UserSubscription> {
  const response = await apiClient.put<UserSubscription>(
    `/subscriptions/${subscriptionId}/overflow`,
    { overflow_to_balance: overflowToBalance }
  )
  return response.data
}

/**
 * Enable or disable wallet/saved-card auto-renewal on a user subscription
 */
export async function updateSubscriptionAutoRenew(
  subscriptionId: number,
  payload: { auto_renew: boolean; plan_id?: number | null }
): Promise<UserSubscription> {
  const response = await apiClient.put<UserSubscription>(
    `/subscriptions/${subscriptionId}/auto-renew`,
    payload
  )
  return response.data
}

/**
 * Mint a short-lived Waffo Pancake Customer Portal URL for managing a Waffo recurring subscription
 */
export async function createWaffoPortalSession(
  subscriptionId: number
): Promise<{ portal_url: string }> {
  const response = await apiClient.post<{ portal_url: string }>(
    `/subscriptions/${subscriptionId}/waffo-portal`
  )
  return response.data
}

export default {
  getMySubscriptions,
  getActiveSubscriptions,
  getSubscriptionsProgress,
  getSubscriptionSummary,
  getSubscriptionProgress,
  updateSubscriptionOverflow,
  updateSubscriptionAutoRenew,
  createWaffoPortalSession
}

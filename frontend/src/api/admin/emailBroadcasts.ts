/**
 * Admin Email Broadcasts API endpoints (Resend Broadcasts + Contacts / Segments)
 */

import { apiClient } from '../client'

export type EmailBroadcastAudienceFilter =
  | 'all_active'
  | 'positive_balance'
  | 'group'
  | 'recent_active'

export type EmailBroadcastStatus =
  | 'draft'
  | 'queued'
  | 'sending'
  | 'sent'
  | 'scheduled'
  | 'cancelled'
  | (string & {})

export interface EmailBroadcastConfig {
  resend_configured: boolean
  email_provider: 'smtp' | 'resend' | string
  broadcast_from_email: string
  broadcast_from_name: string
  broadcast_reply_to: string
  using_dedicated_broadcast_from: boolean
  transactional_from_email: string
  marketing_unsubscribed_count?: number
}

export interface EmailBroadcastSegment {
  id: string
  name: string
  created_at: string
}

export interface EmailBroadcastSegmentListResponse {
  items: EmailBroadcastSegment[]
  has_more: boolean
}

export interface SyncContactsPreviewRequest {
  audience_filter: EmailBroadcastAudienceFilter
  group_id?: number
  days?: number
}

export interface SyncContactsPreviewResponse {
  total_matched: number
  sample_emails: string[]
  free_tier_limit: number
  exceeds_free_tier: boolean
}

export interface SyncContactsRequest {
  segment_id?: string
  create_segment_name?: string
  audience_filter: EmailBroadcastAudienceFilter
  group_id?: number
  days?: number
  limit?: number
}

export type SyncContactsJobStatus = 'running' | 'completed' | 'failed' | 'cancelled'

export interface SyncContactsResponse {
  job_id?: string
  status?: SyncContactsJobStatus
  segment_id: string
  segment_name: string
  audience_filter?: EmailBroadcastAudienceFilter | string
  total_matched: number
  processed?: number
  created: number
  linked_existing: number
  preserved_unsubscribed: number
  skipped_invalid: number
  failed: number
  errors: string[]
  error_message?: string
  error_reason?: string
  started_at?: string
  finished_at?: string
}

export interface EmailBroadcast {
  id: string
  name: string
  segment_id: string
  from: string
  subject: string
  reply_to: string[]
  preview_text: string
  status: EmailBroadcastStatus
  created_at: string
  scheduled_at: string
  sent_at: string
  html: string
  text: string
}

export interface EmailBroadcastListResponse {
  items: EmailBroadcast[]
  has_more: boolean
}

export interface CreateEmailBroadcastRequest {
  name?: string
  segment_id: string
  subject: string
  preview_text?: string
  html: string
  text?: string
  from_email?: string
  from_name?: string
  reply_to?: string
  send_now?: boolean
  scheduled_at?: string
}

export interface SendEmailBroadcastRequest {
  scheduled_at?: string
}

export interface SendEmailBroadcastResponse {
  id: string
  status: string
  scheduled_at: string
}

export interface DeleteEmailBroadcastResourceResponse {
  id: string
  deleted: boolean
}

export interface SendBroadcastTestRequest {
  to_email: string
  subject: string
  preview_text?: string
  html: string
  text?: string
  from_email?: string
  from_name?: string
  reply_to?: string
}

export interface SendBroadcastTestResponse {
  email_id: string
  from: string
  to: string
  subject: string
}

export interface DirectBatchPreviewRequest {
  audience_filter: EmailBroadcastAudienceFilter
  group_id?: number
  days?: number
  limit?: number
}

export interface DirectBatchPreviewResponse {
  total_matched: number
  eligible_recipients: number
  skipped_unsubscribed: number
  skipped_invalid: number
  batch_count: number
  batch_size: number
  sample_emails: string[]
  unsubscribed_total: number
}

export interface DirectBatchSendRequest {
  name?: string
  audience_filter: EmailBroadcastAudienceFilter
  group_id?: number
  days?: number
  limit?: number
  subject: string
  preview_text?: string
  html: string
  text?: string
  from_email?: string
  from_name?: string
  reply_to?: string
}

export interface DirectBatchJob {
  job_id: string
  status: SyncContactsJobStatus
  name: string
  subject: string
  audience_filter: EmailBroadcastAudienceFilter | string
  total_matched: number
  processed: number
  sent: number
  failed: number
  skipped_unsubscribed: number
  skipped_invalid: number
  batches_total: number
  batches_completed: number
  errors: string[]
  error_message?: string
  error_reason?: string
  started_at: string
  finished_at?: string
}

export interface DirectBatchJobListResponse {
  items: DirectBatchJob[]
}

export const RESEND_FULL_ACCESS_KEY_REQUIRED_CODE = 'RESEND_FULL_ACCESS_KEY_REQUIRED'

export function isResendFullAccessKeyError(error: unknown): boolean {
  if (!error || typeof error !== 'object') return false
  const err = error as Record<string, unknown>
  return (
    err.reason === RESEND_FULL_ACCESS_KEY_REQUIRED_CODE ||
    err.code === RESEND_FULL_ACCESS_KEY_REQUIRED_CODE
  )
}

export function extractBroadcastErrorMessage(error: unknown, fallback: string): string {
  if (error && typeof error === 'object') {
    const err = error as Record<string, unknown>
    if (typeof err.message === 'string' && err.message.trim()) {
      return err.message.trim()
    }
  }
  return fallback
}

export async function getConfig(): Promise<EmailBroadcastConfig> {
  const { data } = await apiClient.get<EmailBroadcastConfig>('/admin/email-broadcasts/config')
  return data
}

export async function listSegments(): Promise<EmailBroadcastSegmentListResponse> {
  const { data } = await apiClient.get<EmailBroadcastSegmentListResponse>(
    '/admin/email-broadcasts/segments'
  )
  return data
}

export async function createSegment(name: string): Promise<EmailBroadcastSegment> {
  const { data } = await apiClient.post<EmailBroadcastSegment>(
    '/admin/email-broadcasts/segments',
    { name }
  )
  return data
}

export async function deleteSegment(id: string): Promise<DeleteEmailBroadcastResourceResponse> {
  const { data } = await apiClient.delete<DeleteEmailBroadcastResourceResponse>(
    `/admin/email-broadcasts/segments/${encodeURIComponent(id)}`
  )
  return data
}

export async function previewSync(
  payload: SyncContactsPreviewRequest
): Promise<SyncContactsPreviewResponse> {
  const { data } = await apiClient.post<SyncContactsPreviewResponse>(
    '/admin/email-broadcasts/sync/preview',
    payload
  )
  return data
}

export async function syncContacts(payload: SyncContactsRequest): Promise<SyncContactsResponse> {
  const { data } = await apiClient.post<SyncContactsResponse>(
    '/admin/email-broadcasts/sync',
    payload
  )
  return data
}

export async function getSyncStatus(): Promise<SyncContactsResponse | null> {
  const { data } = await apiClient.get<SyncContactsResponse | null>(
    '/admin/email-broadcasts/sync/status'
  )
  return data ?? null
}

export async function getSyncJob(jobId: string): Promise<SyncContactsResponse> {
  const { data } = await apiClient.get<SyncContactsResponse>(
    `/admin/email-broadcasts/sync/jobs/${encodeURIComponent(jobId)}`
  )
  return data
}

export async function cancelSyncJob(jobId: string): Promise<SyncContactsResponse> {
  const { data } = await apiClient.post<SyncContactsResponse>(
    `/admin/email-broadcasts/sync/jobs/${encodeURIComponent(jobId)}/cancel`
  )
  return data
}

export async function listBroadcasts(): Promise<EmailBroadcastListResponse> {
  const { data } = await apiClient.get<EmailBroadcastListResponse>('/admin/email-broadcasts')
  return data
}

export async function getBroadcast(id: string): Promise<EmailBroadcast> {
  const { data } = await apiClient.get<EmailBroadcast>(
    `/admin/email-broadcasts/${encodeURIComponent(id)}`
  )
  return data
}

export async function createBroadcast(
  payload: CreateEmailBroadcastRequest
): Promise<EmailBroadcast> {
  const { data } = await apiClient.post<EmailBroadcast>('/admin/email-broadcasts', payload)
  return data
}

export async function sendBroadcast(
  id: string,
  payload: SendEmailBroadcastRequest = {}
): Promise<SendEmailBroadcastResponse> {
  const { data } = await apiClient.post<SendEmailBroadcastResponse>(
    `/admin/email-broadcasts/${encodeURIComponent(id)}/send`,
    payload
  )
  return data
}

export async function deleteBroadcast(id: string): Promise<DeleteEmailBroadcastResourceResponse> {
  const { data } = await apiClient.delete<DeleteEmailBroadcastResourceResponse>(
    `/admin/email-broadcasts/${encodeURIComponent(id)}`
  )
  return data
}

export async function sendTestPreview(
  payload: SendBroadcastTestRequest
): Promise<SendBroadcastTestResponse> {
  const { data } = await apiClient.post<SendBroadcastTestResponse>(
    '/admin/email-broadcasts/test-send',
    payload
  )
  return data
}

export async function previewDirectBatch(
  payload: DirectBatchPreviewRequest
): Promise<DirectBatchPreviewResponse> {
  const { data } = await apiClient.post<DirectBatchPreviewResponse>(
    '/admin/email-broadcasts/direct/preview',
    payload
  )
  return data
}

export async function startDirectBatch(
  payload: DirectBatchSendRequest
): Promise<DirectBatchJob> {
  const { data } = await apiClient.post<DirectBatchJob>(
    '/admin/email-broadcasts/direct/send',
    payload
  )
  return data
}

export async function getDirectBatchStatus(): Promise<DirectBatchJob | null> {
  const { data } = await apiClient.get<DirectBatchJob | null>(
    '/admin/email-broadcasts/direct/status'
  )
  return data ?? null
}

export async function listDirectBatchJobs(): Promise<DirectBatchJobListResponse> {
  const { data } = await apiClient.get<DirectBatchJobListResponse>(
    '/admin/email-broadcasts/direct/jobs'
  )
  return data
}

export async function getDirectBatchJob(jobId: string): Promise<DirectBatchJob> {
  const { data } = await apiClient.get<DirectBatchJob>(
    `/admin/email-broadcasts/direct/jobs/${encodeURIComponent(jobId)}`
  )
  return data
}

export async function cancelDirectBatchJob(jobId: string): Promise<DirectBatchJob> {
  const { data } = await apiClient.post<DirectBatchJob>(
    `/admin/email-broadcasts/direct/jobs/${encodeURIComponent(jobId)}/cancel`
  )
  return data
}

export const emailBroadcastsAPI = {
  getConfig,
  listSegments,
  createSegment,
  deleteSegment,
  previewSync,
  syncContacts,
  getSyncStatus,
  getSyncJob,
  cancelSyncJob,
  listBroadcasts,
  getBroadcast,
  createBroadcast,
  sendBroadcast,
  deleteBroadcast,
  sendTestPreview,
  previewDirectBatch,
  startDirectBatch,
  getDirectBatchStatus,
  listDirectBatchJobs,
  getDirectBatchJob,
  cancelDirectBatchJob,
  isResendFullAccessKeyError,
  extractBroadcastErrorMessage,
}

export default emailBroadcastsAPI

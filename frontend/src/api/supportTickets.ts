import { apiClient } from './client'

export type SupportTicketStatus = 'open' | 'answered' | 'closed'
export type SupportTicketMessageRole = 'user' | 'staff' | 'assistant'
export type SupportTicketAIProviderMode = 'systemone' | 'openai' | 'hybrid'
export type SupportTicketEmailMode = 'smart' | 'every_reply' | 'create_only' | 'off'

export interface SupportTicketEmailSettings {
  mode: SupportTicketEmailMode
  debounce_seconds: number
  cooldown_minutes: number
  notify_on_ai_reply: boolean
  admin_notify_only_human: boolean
  skip_if_read: boolean
}

export interface SupportTicketAITriage {
  provider_mode: SupportTicketAIProviderMode | string
  model?: string
  category?: string
  root_cause?: string
  urgency?: string
  language?: string
  needs_human: boolean
  confidence?: number
  diagnostics_checked?: string[]
  summary?: string
  diagnosed_at: string
}

export interface SupportTicketAISettings {
  enabled: boolean
  auto_reply_on_create: boolean
  auto_reply_on_user_reply: boolean
  keep_open_on_ai_reply: boolean
  max_auto_replies_per_ticket: number
  provider_mode: SupportTicketAIProviderMode
  systemone_url: string
  systemone_model: string
  has_systemone_api_key: boolean
  openai_base_url: string
  openai_model: string
  has_openai_api_key: boolean
  system_prompt: string
}

export interface SupportTicketAISettingsInput {
  enabled: boolean
  auto_reply_on_create: boolean
  auto_reply_on_user_reply: boolean
  keep_open_on_ai_reply: boolean
  max_auto_replies_per_ticket: number
  provider_mode: SupportTicketAIProviderMode
  systemone_url: string
  systemone_model: string
  systemone_api_key?: string
  openai_base_url: string
  openai_model: string
  openai_api_key?: string
  system_prompt: string
}

export interface TicketDiagAccount {
  status: string
  balance_usd: number
  concurrency: number
  active_api_keys: number
  disabled_api_keys: number
  total_api_keys: number
}

export interface TicketDiagErrorLog {
  created_at: string
  request_id?: string
  model?: string
  platform?: string
  status_code: number
  upstream_status_code?: number
  error_phase?: string
  error_type?: string
  is_business_limited?: boolean
  error_message?: string
  upstream_error_message?: string
}

export interface TicketDiagUsageLog {
  created_at: string
  request_id?: string
  model: string
  input_tokens: number
  output_tokens: number
  cache_read_tokens: number
  duration_ms?: number
  first_token_ms?: number
  actual_cost_usd: number
}

export interface TicketDiagPaymentOrder {
  created_at: string
  status: string
  order_type: string
  payment_type: string
  amount_usd: number
  pay_amount_usd: number
  failed_reason?: string
}

export interface TicketDiagChannelHealth {
  provider: string
  model: string
  status: string
  latency_ms?: number
  checked_at?: string
}

export interface SupportTicketDiagnostics {
  user_account?: TicketDiagAccount
  matched_request_id?: string
  matched_error?: TicketDiagErrorLog
  matched_usage?: TicketDiagUsageLog
  recent_errors?: TicketDiagErrorLog[]
  recent_usage?: TicketDiagUsageLog[]
  recent_orders?: TicketDiagPaymentOrder[]
  channel_issues?: TicketDiagChannelHealth[]
  checked_scopes?: string[]
}

export interface SupportTicketAIReplyResult {
  mode: 'draft' | 'send'
  reply: string
  triage?: SupportTicketAITriage | null
  diagnostics?: SupportTicketDiagnostics | null
  detail?: SupportTicketDetailResponse
}

export interface SupportTicketAIProviderTest {
  ok: boolean
  model?: string
  latency_ms: number
  summary?: string
  error?: string
}

export interface SupportTicketAITestResult {
  ok: boolean
  provider_mode: SupportTicketAIProviderMode | string
  systemone?: SupportTicketAIProviderTest
  openai?: SupportTicketAIProviderTest
}

export interface SupportTicketAttachment {
  id: number
  file_name: string
  content_type: string
  size: number
  width?: number
  height?: number
}

export interface SupportTicket {
  id: number
  user_id: number
  subject: string
  request_id: string
  status: SupportTicketStatus
  ai_triage?: SupportTicketAITriage | null
  created_at: string
  updated_at: string
}

export interface SupportTicketMessage {
  id: number
  role: SupportTicketMessageRole
  body: string
  created_at: string
  attachments?: SupportTicketAttachment[]
}

export interface SupportTicketDetailResponse {
  ticket: SupportTicket
  messages: SupportTicketMessage[]
}

export interface SupportTicketListResponse {
  items: SupportTicket[]
  total: number
  page: number
  page_size: number
  pages: number
}

export interface SupportTicketListParams {
  page?: number
  page_size?: number
  status?: SupportTicketStatus | ''
}

export interface CreateSupportTicketPayload {
  subject: string
  body?: string
  request_id?: string
  images?: File[]
}

export interface TicketReplyPayload {
  body?: string
  images?: File[]
}

export const TICKET_LIMITS = {
  subjectMax: 160,
  bodyMax: 6000,
  requestIdMax: 128,
  maxImages: 4,
  maxImageBytes: 5 * 1024 * 1024,
} as const

export const TICKET_ALLOWED_IMAGE_TYPES = [
  'image/png',
  'image/jpeg',
  'image/webp',
  'image/gif',
] as const

export const TICKET_IMAGE_ACCEPT = TICKET_ALLOWED_IMAGE_TYPES.join(',')

// Passing Content-Type: false removes apiClient's default application/json header
// without sending a boundary-less multipart/form-data header, so the browser XHR/fetch
// sets the proper multipart/form-data; boundary=... header automatically.
const MULTIPART_REQUEST_CONFIG = {
  headers: {
    'Content-Type': false,
  },
} as const

function buildListParams(params?: SupportTicketListParams): Record<string, string | number> {
  const query: Record<string, string | number> = {
    page: params?.page ?? 1,
    page_size: params?.page_size ?? 20,
  }
  if (params?.status) {
    query.status = params.status
  }
  return query
}

function normalizeReplyInput(input: string | TicketReplyPayload): { body: string; images: File[] } {
  if (typeof input === 'string') {
    return { body: input.trim() ? input : '', images: [] }
  }
  const rawBody = input.body ?? ''
  return {
    body: rawBody.trim() ? rawBody : '',
    images: (input.images ?? []).filter((file): file is File => Boolean(file)),
  }
}

function appendImagesToFormData(form: FormData, images: File[]): void {
  for (const file of images) {
    form.append('images', file, file.name || 'image')
  }
}

export function extractTicketErrorMessage(error: unknown, fallback: string): string {
  if (!error || typeof error !== 'object') return fallback
  const err = error as {
    message?: unknown
    detail?: unknown
    response?: { data?: { message?: unknown; detail?: unknown; error?: unknown } }
  }
  const candidates = [
    err.response?.data?.message,
    err.response?.data?.detail,
    err.response?.data?.error,
    err.detail,
    err.message,
  ]
  for (const candidate of candidates) {
    if (typeof candidate === 'string' && candidate.trim().length > 0) {
      return candidate.trim()
    }
  }
  return fallback
}

export const userTicketsAPI = {
  async list(params?: SupportTicketListParams): Promise<SupportTicketListResponse> {
    const { data } = await apiClient.get<SupportTicketListResponse>('/support/tickets', {
      params: buildListParams(params),
    })
    return data
  },

  async create(payload: CreateSupportTicketPayload): Promise<SupportTicketDetailResponse> {
    const subject = payload.subject.trim()
    const rawBody = payload.body ?? ''
    const body = rawBody.trim() ? rawBody : ''
    const trimmedRequestId = payload.request_id?.trim() ?? ''
    const images = (payload.images ?? []).filter((file): file is File => Boolean(file))

    if (images.length > 0) {
      const form = new FormData()
      form.append('subject', subject)
      if (body) {
        form.append('body', body)
      }
      if (trimmedRequestId) {
        form.append('request_id', trimmedRequestId)
      }
      appendImagesToFormData(form, images)
      const { data } = await apiClient.post<SupportTicketDetailResponse>(
        '/support/tickets',
        form,
        MULTIPART_REQUEST_CONFIG
      )
      return data
    }

    const jsonBody: { subject: string; body: string; request_id?: string } = {
      subject,
      body,
    }
    if (trimmedRequestId) {
      jsonBody.request_id = trimmedRequestId
    }
    const { data } = await apiClient.post<SupportTicketDetailResponse>('/support/tickets', jsonBody)
    return data
  },

  async getById(id: number): Promise<SupportTicketDetailResponse> {
    const { data } = await apiClient.get<SupportTicketDetailResponse>(`/support/tickets/${id}`)
    return data
  },

  async reply(id: number, input: string | TicketReplyPayload): Promise<SupportTicketDetailResponse> {
    const { body, images } = normalizeReplyInput(input)
    if (images.length > 0) {
      const form = new FormData()
      if (body) {
        form.append('body', body)
      }
      appendImagesToFormData(form, images)
      const { data } = await apiClient.post<SupportTicketDetailResponse>(
        `/support/tickets/${id}/messages`,
        form,
        MULTIPART_REQUEST_CONFIG
      )
      return data
    }

    const { data } = await apiClient.post<SupportTicketDetailResponse>(
      `/support/tickets/${id}/messages`,
      { body }
    )
    return data
  },

  async close(id: number): Promise<SupportTicketDetailResponse> {
    const { data } = await apiClient.post<SupportTicketDetailResponse>(
      `/support/tickets/${id}/close`,
      {}
    )
    return data
  },

  async getAttachment(ticketId: number, attachmentId: number, signal?: AbortSignal): Promise<Blob> {
    const { data } = await apiClient.get<Blob>(
      `/support/tickets/${ticketId}/attachments/${attachmentId}`,
      { responseType: 'blob', signal }
    )
    return data
  },
}

export const adminTicketsAPI = {
  async list(params?: SupportTicketListParams): Promise<SupportTicketListResponse> {
    const { data } = await apiClient.get<SupportTicketListResponse>('/admin/support/tickets', {
      params: buildListParams(params),
    })
    return data
  },

  async getById(id: number): Promise<SupportTicketDetailResponse> {
    const { data } = await apiClient.get<SupportTicketDetailResponse>(`/admin/support/tickets/${id}`)
    return data
  },

  async reply(id: number, input: string | TicketReplyPayload): Promise<SupportTicketDetailResponse> {
    const { body, images } = normalizeReplyInput(input)
    if (images.length > 0) {
      const form = new FormData()
      if (body) {
        form.append('body', body)
      }
      appendImagesToFormData(form, images)
      const { data } = await apiClient.post<SupportTicketDetailResponse>(
        `/admin/support/tickets/${id}/messages`,
        form,
        MULTIPART_REQUEST_CONFIG
      )
      return data
    }

    const { data } = await apiClient.post<SupportTicketDetailResponse>(
      `/admin/support/tickets/${id}/messages`,
      { body }
    )
    return data
  },

  async close(id: number): Promise<SupportTicketDetailResponse> {
    const { data } = await apiClient.post<SupportTicketDetailResponse>(
      `/admin/support/tickets/${id}/close`,
      {}
    )
    return data
  },

  async getAttachment(ticketId: number, attachmentId: number, signal?: AbortSignal): Promise<Blob> {
    const { data } = await apiClient.get<Blob>(
      `/admin/support/tickets/${ticketId}/attachments/${attachmentId}`,
      { responseType: 'blob', signal }
    )
    return data
  },

  async getAISettings(config?: { signal?: AbortSignal }): Promise<SupportTicketAISettings> {
    const { data } = await apiClient.get<SupportTicketAISettings>(
      '/admin/support/tickets/ai-settings',
      config
    )
    return data
  },

  async updateAISettings(payload: SupportTicketAISettingsInput): Promise<SupportTicketAISettings> {
    const { data } = await apiClient.put<SupportTicketAISettings>(
      '/admin/support/tickets/ai-settings',
      payload
    )
    return data
  },

  async testAISettings(payload?: SupportTicketAISettingsInput): Promise<SupportTicketAITestResult> {
    const { data } = await apiClient.post<SupportTicketAITestResult>(
      '/admin/support/tickets/ai-settings/test',
      payload ?? {}
    )
    return data
  },

  async aiReply(id: number, mode: 'draft' | 'send'): Promise<SupportTicketAIReplyResult> {
    const { data } = await apiClient.post<SupportTicketAIReplyResult>(
      `/admin/support/tickets/${id}/ai-reply`,
      { mode }
    )
    return data
  },

  async recallMessage(ticketId: number, messageId: number): Promise<SupportTicketDetailResponse> {
    const { data } = await apiClient.post<SupportTicketDetailResponse>(
      `/admin/support/tickets/${ticketId}/messages/${messageId}/recall`,
      {}
    )
    return data
  },

  async getEmailSettings(config?: { signal?: AbortSignal }): Promise<SupportTicketEmailSettings> {
    const { data } = await apiClient.get<SupportTicketEmailSettings>(
      '/admin/support/tickets/email-settings',
      config
    )
    return data
  },

  async updateEmailSettings(
    payload: SupportTicketEmailSettings
  ): Promise<SupportTicketEmailSettings> {
    const { data } = await apiClient.put<SupportTicketEmailSettings>(
      '/admin/support/tickets/email-settings',
      payload
    )
    return data
  },
}

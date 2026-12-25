import { onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  extractTicketErrorMessage,
  type SupportTicket,
  type SupportTicketDetailResponse,
  type SupportTicketListParams,
  type SupportTicketListResponse,
  type SupportTicketMessage,
  type SupportTicketStatus,
  type TicketReplyPayload,
} from '@/api/supportTickets'
import { useAppStore } from '@/stores/app'

export const TICKET_POLL_INTERVAL_MS = 4000

export interface TicketWorkspaceAPI {
  list(params?: SupportTicketListParams): Promise<SupportTicketListResponse>
  getById(id: number): Promise<SupportTicketDetailResponse>
  reply(id: number, input: string | TicketReplyPayload): Promise<SupportTicketDetailResponse>
  close(id: number): Promise<SupportTicketDetailResponse>
}

function messagesSignature(messages: SupportTicketMessage[]): string {
  return messages
    .map((msg) => {
      const attSig = (msg.attachments ?? []).map((att) => att.id).join(',')
      return `${msg.id}:${msg.role}:${msg.created_at}:${msg.body.length}:${attSig}`
    })
    .join('|')
}

function hasDetailChanged(
  prevTicket: SupportTicket | null,
  prevMessages: SupportTicketMessage[],
  nextTicket: SupportTicket,
  nextMessages: SupportTicketMessage[]
): boolean {
  if (!prevTicket) return true
  if (
    prevTicket.id !== nextTicket.id ||
    prevTicket.status !== nextTicket.status ||
    prevTicket.updated_at !== nextTicket.updated_at ||
    prevTicket.subject !== nextTicket.subject ||
    prevTicket.request_id !== nextTicket.request_id ||
    prevTicket.ai_triage?.diagnosed_at !== nextTicket.ai_triage?.diagnosed_at
  ) {
    return true
  }
  if (prevMessages.length !== nextMessages.length) return true
  return messagesSignature(prevMessages) !== messagesSignature(nextMessages)
}

function isPageVisible(): boolean {
  if (typeof document === 'undefined') return true
  return document.visibilityState !== 'hidden' && !document.hidden
}

export function useTicketWorkspace(options: {
  mode: 'user' | 'admin'
  api: TicketWorkspaceAPI
}) {
  const { mode, api } = options
  const { t } = useI18n()
  const appStore = useAppStore()

  const tickets = ref<SupportTicket[]>([])
  const loading = ref(false)
  const listError = ref('')
  let listRequest = 0
  const statusFilter = ref<SupportTicketStatus | ''>('')
  const pagination = reactive({
    page: 1,
    page_size: 20,
    total: 0,
    pages: 0,
  })

  const activeTicket = ref<SupportTicket | null>(null)
  const activeMessages = ref<SupportTicketMessage[]>([])
  const detailLoading = ref(false)
  const detailReady = ref(false)
  let detailRequest = 0
  const detailError = ref('')
  const replySubmitting = ref(false)
  const closingTicket = ref(false)
  const replySuccessToken = ref(0)

  let pollTimer: ReturnType<typeof setInterval> | null = null
  let pollInFlight = false
  let unmounted = false

  const syncTicketIntoList = (updated: SupportTicket) => {
    const matchesFilter = !statusFilter.value || statusFilter.value === updated.status
    const idx = tickets.value.findIndex((item) => item.id === updated.id)
    if (!matchesFilter) {
      if (idx !== -1) {
        tickets.value = tickets.value.filter((item) => item.id !== updated.id)
        pagination.total = Math.max(0, pagination.total - 1)
      }
      return
    }
    if (idx !== -1) {
      const next = [...tickets.value]
      next[idx] = updated
      tickets.value = next
    } else if (mode === 'user' && pagination.page === 1) {
      tickets.value = [updated, ...tickets.value]
      pagination.total += 1
    }
  }

  const loadTickets = async (opts?: { silent?: boolean }) => {
    const silent = opts?.silent === true
    const request = ++listRequest
    if (!silent) {
      loading.value = true
      listError.value = ''
    }
    try {
      const res = await api.list({
        page: pagination.page,
        page_size: pagination.page_size,
        status: statusFilter.value,
      })
      if (unmounted || request !== listRequest) return
      tickets.value = res.items ?? []
      pagination.total = res.total ?? 0
      pagination.page = res.page ?? pagination.page
      pagination.page_size = res.page_size ?? pagination.page_size
      pagination.pages = res.pages ?? 0
    } catch (error) {
      if (!unmounted && request === listRequest && !silent) {
        listError.value = extractTicketErrorMessage(error, t('tickets.errors.loadFailed'))
      }
    } finally {
      if (!unmounted && request === listRequest) {
        loading.value = false
      }
    }
  }

  const stopPolling = () => {
    if (pollTimer !== null) {
      clearInterval(pollTimer)
      pollTimer = null
    }
  }

  const shouldPoll = (): boolean => {
    if (unmounted) return false
    if (!isPageVisible()) return false
    const ticket = activeTicket.value
    if (!ticket || ticket.status === 'closed') return false
    if (!detailReady.value) return false
    return true
  }

  const pollActiveTicket = async () => {
    if (!shouldPoll()) {
      stopPolling()
      return
    }
    if (pollInFlight || detailLoading.value || replySubmitting.value || closingTicket.value) {
      return
    }

    const currentTicket = activeTicket.value
    if (!currentTicket) return

    const targetTicketId = currentTicket.id
    const request = detailRequest
    pollInFlight = true
    try {
      const res = await api.getById(targetTicketId)
      if (unmounted || request !== detailRequest || activeTicket.value?.id !== targetTicketId) {
        return
      }
      const nextMessages = res.messages ?? []
      const prevTicket = activeTicket.value
      if (hasDetailChanged(prevTicket, activeMessages.value, res.ticket, nextMessages)) {
        const statusChanged = prevTicket?.status !== res.ticket.status
        activeTicket.value = res.ticket
        activeMessages.value = nextMessages
        syncTicketIntoList(res.ticket)
        if (statusChanged) {
          void loadTickets({ silent: true })
        }
        if (res.ticket.status === 'closed') {
          stopPolling()
        }
      }
    } catch {
      // Silent poll: never clobber an active conversation or draft on transient failures
    } finally {
      pollInFlight = false
    }
  }

  const syncPolling = () => {
    if (shouldPoll()) {
      if (pollTimer === null) {
        pollTimer = setInterval(() => {
          void pollActiveTicket()
        }, TICKET_POLL_INTERVAL_MS)
      }
    } else {
      stopPolling()
    }
  }

  const handleVisibilityChange = () => {
    if (!isPageVisible()) {
      stopPolling()
    } else {
      syncPolling()
    }
  }

  const handleFilterChange = (nextStatus?: SupportTicketStatus | '') => {
    if (typeof nextStatus === 'string') {
      statusFilter.value = nextStatus
    }
    pagination.page = 1
    void loadTickets()
  }

  const handlePageChange = (page: number) => {
    pagination.page = page
    void loadTickets()
  }

  const handlePageSizeChange = (size: number) => {
    pagination.page_size = size
    pagination.page = 1
    void loadTickets()
  }

  const clearActiveTicket = () => {
    detailRequest += 1
    stopPolling()
    detailLoading.value = false
    detailReady.value = false
    activeTicket.value = null
    activeMessages.value = []
    detailError.value = ''
  }

  const selectCreatedTicket = (detail: SupportTicketDetailResponse) => {
    detailRequest += 1
    detailLoading.value = false
    detailReady.value = true
    activeTicket.value = detail.ticket
    activeMessages.value = detail.messages ?? []
    detailError.value = ''
    syncTicketIntoList(detail.ticket)
    syncPolling()
  }

  const openTicketDetail = async (row: SupportTicket) => {
    if (replySubmitting.value || closingTicket.value) return
    const request = ++detailRequest
    const targetTicketId = row.id
    stopPolling()
    detailReady.value = false
    activeTicket.value = row
    activeMessages.value = []
    detailError.value = ''
    detailLoading.value = true
    try {
      const res = await api.getById(targetTicketId)
      if (unmounted || request !== detailRequest || activeTicket.value?.id !== targetTicketId) {
        return
      }
      detailReady.value = true
      activeTicket.value = res.ticket
      activeMessages.value = res.messages ?? []
      syncTicketIntoList(res.ticket)
      syncPolling()
    } catch (error) {
      if (!unmounted && request === detailRequest && activeTicket.value?.id === targetTicketId) {
        detailReady.value = false
        detailError.value = extractTicketErrorMessage(error, t('tickets.errors.loadDetailFailed'))
      }
    } finally {
      if (!unmounted && request === detailRequest) {
        detailLoading.value = false
      }
    }
  }

  const handleReply = async (payload: string | TicketReplyPayload) => {
    const ticket = activeTicket.value
    if (
      !ticket ||
      ticket.status === 'closed' ||
      !detailReady.value ||
      detailLoading.value ||
      replySubmitting.value ||
      closingTicket.value
    ) {
      return
    }

    const normalized: TicketReplyPayload =
      typeof payload === 'string'
        ? { body: payload, images: [] }
        : { body: payload.body ?? '', images: payload.images ?? [] }

    if (!normalized.body?.trim() && !normalized.images?.length) {
      return
    }

    const targetTicketId = ticket.id
    const request = ++detailRequest
    replySubmitting.value = true
    detailError.value = ''
    try {
      const res =
        normalized.images && normalized.images.length > 0
          ? await api.reply(targetTicketId, normalized)
          : await api.reply(targetTicketId, normalized.body ?? '')
      syncTicketIntoList(res.ticket)
      if (!unmounted && request === detailRequest && activeTicket.value?.id === targetTicketId) {
        activeTicket.value = res.ticket
        activeMessages.value = res.messages ?? []
        replySuccessToken.value += 1
        syncPolling()
      }
      appStore.showSuccess(t('tickets.replySuccess'))
      void loadTickets({ silent: true })
    } catch (error) {
      if (!unmounted && request === detailRequest && activeTicket.value?.id === targetTicketId) {
        detailError.value = extractTicketErrorMessage(error, t('tickets.errors.replyFailed'))
      }
    } finally {
      replySubmitting.value = false
    }
  }

  const handleCloseTicket = async () => {
    const ticket = activeTicket.value
    if (
      !ticket ||
      ticket.status === 'closed' ||
      !detailReady.value ||
      detailLoading.value ||
      replySubmitting.value ||
      closingTicket.value
    ) {
      return
    }
    const targetTicketId = ticket.id
    const request = ++detailRequest
    closingTicket.value = true
    detailError.value = ''
    try {
      const res = await api.close(targetTicketId)
      syncTicketIntoList(res.ticket)
      if (!unmounted && request === detailRequest && activeTicket.value?.id === targetTicketId) {
        activeTicket.value = res.ticket
        activeMessages.value = res.messages ?? []
        stopPolling()
      }
      appStore.showSuccess(t('tickets.closedSuccess'))
      void loadTickets({ silent: true })
    } catch (error) {
      if (!unmounted && request === detailRequest && activeTicket.value?.id === targetTicketId) {
        detailError.value = extractTicketErrorMessage(error, t('tickets.errors.closeFailed'))
      }
    } finally {
      closingTicket.value = false
    }
  }

  watch(
    () => [activeTicket.value?.id ?? null, activeTicket.value?.status ?? null, detailReady.value],
    () => {
      syncPolling()
    }
  )

  onMounted(() => {
    if (typeof document !== 'undefined') {
      document.addEventListener('visibilitychange', handleVisibilityChange)
    }
  })

  onBeforeUnmount(() => {
    unmounted = true
    detailRequest += 1
    listRequest += 1
    stopPolling()
    if (typeof document !== 'undefined') {
      document.removeEventListener('visibilitychange', handleVisibilityChange)
    }
  })

  return {
    tickets,
    loading,
    listError,
    statusFilter,
    pagination,
    activeTicket,
    activeMessages,
    detailLoading,
    detailReady,
    detailError,
    replySubmitting,
    closingTicket,
    replySuccessToken,
    syncTicketIntoList,
    loadTickets,
    handleFilterChange,
    handlePageChange,
    handlePageSizeChange,
    openTicketDetail,
    clearActiveTicket,
    selectCreatedTicket,
    handleReply,
    handleCloseTicket,
  }
}

<template>
  <AppLayout>
    <TicketChatWorkspace
      mode="admin"
      :tickets="tickets"
      :list-loading="loading"
      :list-error="listError"
      v-model:status-filter="statusFilter"
      :page="pagination.page"
      :page-size="pagination.page_size"
      :total="pagination.total"
      :active-ticket="activeTicket"
      :messages="activeMessages"
      :detail-loading="detailLoading"
      :can-act="detailReady"
      :submitting="replySubmitting"
      :closing="closingTicket"
      :detail-error="detailError"
      :reply-success-token="replySuccessToken"
      :ai-generating="aiGenerating"
      :ai-draft-text="aiDraftText"
      :ai-draft-token="aiDraftToken"
      :ai-diagnostics="aiDiagnostics"
      :recalling-message-id="recallingMessageId"
      @filter-change="handleFilterChange"
      @refresh="loadTickets()"
      @open-ai-settings="aiSettingsVisible = true"
      @open-email-settings="emailSettingsVisible = true"
      @ai-reply="handleAIReply"
      @dismiss-ai-diagnostics="aiDiagnostics = null"
      @recall-message="handleRecallMessage"
      @select-ticket="handleSelectTicket"
      @back="handleBack"
      @update:page="handlePageChange"
      @reply="handleReply"
      @close-ticket="handleCloseTicket"
    />

    <TicketAISettingsModal
      :show="aiSettingsVisible"
      @close="aiSettingsVisible = false"
    />

    <TicketEmailSettingsModal
      :show="emailSettingsVisible"
      @close="emailSettingsVisible = false"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  adminTicketsAPI,
  extractTicketErrorMessage,
  type SupportTicket,
  type SupportTicketDiagnostics,
} from '@/api/supportTickets'
import AppLayout from '@/components/layout/AppLayout.vue'
import TicketAISettingsModal from '@/components/tickets/TicketAISettingsModal.vue'
import TicketEmailSettingsModal from '@/components/tickets/TicketEmailSettingsModal.vue'
import TicketChatWorkspace from '@/components/tickets/TicketChatWorkspace.vue'
import { useTicketWorkspace } from '@/composables/useTicketWorkspace'
import { useAppStore } from '@/stores/app'

const { t } = useI18n()
const appStore = useAppStore()

const {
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
  openTicketDetail,
  clearActiveTicket,
  handleReply,
  handleCloseTicket,
} = useTicketWorkspace({
  mode: 'admin',
  api: adminTicketsAPI,
})

const aiSettingsVisible = ref(false)
const emailSettingsVisible = ref(false)
const aiGenerating = ref<'' | 'draft' | 'send'>('')
const aiDraftText = ref('')
const aiDraftToken = ref(0)
const aiDiagnostics = ref<SupportTicketDiagnostics | null>(null)
const recallingMessageId = ref<number | null>(null)

const handleRecallMessage = async (messageId: number) => {
  const ticket = activeTicket.value
  if (!ticket || ticket.status === 'closed' || recallingMessageId.value !== null) {
    return
  }
  const targetTicketId = ticket.id
  recallingMessageId.value = messageId
  try {
    const detail = await adminTicketsAPI.recallMessage(targetTicketId, messageId)
    if (activeTicket.value?.id !== targetTicketId) {
      return
    }
    activeTicket.value = detail.ticket
    activeMessages.value = detail.messages ?? []
    syncTicketIntoList(detail.ticket)
    appStore.showSuccess(t('tickets.recallSuccess'))
    void loadTickets({ silent: true })
  } catch (error: unknown) {
    appStore.showError(extractTicketErrorMessage(error, t('tickets.recallFailed')))
  } finally {
    recallingMessageId.value = null
  }
}

const handleSelectTicket = (ticket: SupportTicket) => {
  if (activeTicket.value?.id !== ticket.id) {
    aiDiagnostics.value = null
  }
  void openTicketDetail(ticket)
}

const handleBack = () => {
  aiDiagnostics.value = null
  clearActiveTicket()
}

const handleAIReply = async (actionMode: 'draft' | 'send') => {
  const ticket = activeTicket.value
  if (!ticket || ticket.status === 'closed' || aiGenerating.value !== '' || replySubmitting.value || closingTicket.value) {
    return
  }
  const targetTicketId = ticket.id
  aiGenerating.value = actionMode
  try {
    const res = await adminTicketsAPI.aiReply(targetTicketId, actionMode)
    if (activeTicket.value?.id !== targetTicketId) {
      return
    }
    aiDiagnostics.value = res.diagnostics ?? null

    if (actionMode === 'send' && res.detail) {
      activeTicket.value = res.detail.ticket
      activeMessages.value = res.detail.messages ?? []
      syncTicketIntoList(res.detail.ticket)
      appStore.showSuccess(t('tickets.ai.sendSuccess'))
      void loadTickets({ silent: true })
    } else {
      if (res.triage && activeTicket.value) {
        activeTicket.value = { ...activeTicket.value, ai_triage: res.triage }
        syncTicketIntoList(activeTicket.value)
      }
      if (res.reply) {
        aiDraftText.value = res.reply
        aiDraftToken.value += 1
      }
      appStore.showSuccess(t('tickets.ai.draftSuccess'))
    }
  } catch (error: unknown) {
    appStore.showError(extractTicketErrorMessage(error, t('tickets.ai.generateFailed')))
  } finally {
    aiGenerating.value = ''
  }
}

onMounted(() => {
  void loadTickets()
})
</script>

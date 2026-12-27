<template>
  <AppLayout>
    <TicketChatWorkspace
      mode="user"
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
      @filter-change="handleFilterChange"
      @refresh="loadTickets()"
      @create="openCreateModal()"
      @select-ticket="openTicketDetail"
      @back="clearActiveTicket"
      @update:page="handlePageChange"
      @reply="handleReply"
      @close-ticket="handleCloseTicket"
    />

    <!-- Create Ticket Modal -->
    <BaseDialog
      :show="createModalVisible"
      :title="t('tickets.createModalTitle')"
      width="normal"
      @close="closeCreateModal"
    >
      <form id="ticket-create-form" class="space-y-4" data-testid="ticket-create-form" @submit.prevent="submitCreateTicket">
        <UAlert
          v-if="createError"
          color="error"
          variant="subtle"
          icon="i-kubai-circle-alert"
          :description="createError"
          data-testid="ticket-create-error"
        />

        <div class="space-y-1.5">
          <div class="flex items-center justify-between gap-2">
            <label for="ticket-subject-input" class="block text-sm font-medium text-highlighted">
              {{ t('tickets.fields.subject') }} <span class="text-error">*</span>
            </label>
            <span class="text-[11px] tabular-nums text-muted">
              {{ createForm.subject.length }} / {{ TICKET_LIMITS.subjectMax }}
            </span>
          </div>
          <div data-testid="ticket-subject-input">
            <UInput
              id="ticket-subject-input"
              v-model="createForm.subject"
              :maxlength="TICKET_LIMITS.subjectMax"
              :placeholder="t('tickets.placeholders.subject')"
              :disabled="creating"
              class="w-full"
            />
          </div>
          <p v-if="createFieldErrors.subject" class="text-xs text-error" data-testid="ticket-subject-error">
            {{ createFieldErrors.subject }}
          </p>
        </div>

        <div class="space-y-1.5">
          <div class="flex items-center justify-between gap-2">
            <label for="ticket-request-id-input" class="block text-sm font-medium text-highlighted">
              {{ t('tickets.fields.requestId') }}
              <span class="text-xs font-normal text-muted">({{ t('common.optional') }})</span>
            </label>
            <span class="text-[11px] tabular-nums text-muted">
              {{ createForm.request_id.length }} / {{ TICKET_LIMITS.requestIdMax }}
            </span>
          </div>
          <div data-testid="ticket-request-id-input">
            <UInput
              id="ticket-request-id-input"
              v-model="createForm.request_id"
              :maxlength="TICKET_LIMITS.requestIdMax"
              :placeholder="t('tickets.placeholders.requestId')"
              :disabled="creating"
              class="w-full"
            />
          </div>
          <p v-if="createFieldErrors.request_id" class="text-xs text-error" data-testid="ticket-request-id-error">
            {{ createFieldErrors.request_id }}
          </p>
        </div>

        <div class="space-y-1.5">
          <div class="flex items-center justify-between gap-2">
            <label for="ticket-body-input" class="block text-sm font-medium text-highlighted">
              {{ t('tickets.fields.body') }}
              <span class="text-xs font-normal text-muted">({{ t('tickets.bodyOrImagesHint') }})</span>
            </label>
            <span class="text-[11px] tabular-nums text-muted">
              {{ createForm.body.length }} / {{ TICKET_LIMITS.bodyMax }}
            </span>
          </div>
          <div data-testid="ticket-body-input" @paste="handleCreatePaste">
            <UTextarea
              id="ticket-body-input"
              v-model="createForm.body"
              :maxlength="TICKET_LIMITS.bodyMax"
              :rows="5"
              :maxrows="10"
              autoresize
              :placeholder="t('tickets.placeholders.body')"
              :disabled="creating"
              class="w-full"
            />
          </div>
          <p v-if="createFieldErrors.body" class="text-xs text-error" data-testid="ticket-body-error">
            {{ createFieldErrors.body }}
          </p>
        </div>

        <!-- Optional initial images upload / paste -->
        <div class="space-y-2">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <span class="text-sm font-medium text-highlighted">
              {{ t('tickets.fields.images') }}
              <span class="text-xs font-normal text-muted">
                ({{ t('tickets.imagesCount', { count: createImageDraft.count.value, max: TICKET_LIMITS.maxImages }) }})
              </span>
            </span>

            <input
              ref="createFileInputRef"
              type="file"
              :accept="TICKET_IMAGE_ACCEPT"
              multiple
              class="sr-only"
              tabindex="-1"
              :disabled="creating || createImageDraft.isFull.value"
              data-testid="ticket-create-file-input"
              @change="handleCreateFileInputChange"
            />

            <UButton
              type="button"
              color="neutral"
              variant="outline"
              size="sm"
              icon="i-kubai-image"
              :disabled="creating || createImageDraft.isFull.value"
              :aria-label="t('tickets.attachImagesAria', { max: TICKET_LIMITS.maxImages })"
              data-testid="ticket-create-upload-btn"
              @click="triggerCreateFilePicker"
            >
              {{ t('tickets.attachImages') }}
            </UButton>
          </div>

          <p class="text-xs text-muted">
            {{ t('tickets.pasteOrUploadHint', { max: TICKET_LIMITS.maxImages, size: maxImageSizeMb }) }}
          </p>

          <TicketPendingImageList
            :items="createImageDraft.items.value"
            :disabled="creating"
            test-id-prefix="ticket-create"
            @remove="createImageDraft.remove"
            @preview="openCreateImagePreview"
          />

          <p
            v-if="createImageDraft.error.value"
            class="text-xs text-error"
            data-testid="ticket-create-image-error"
          >
            {{ createImageDraft.error.value }}
          </p>
        </div>

        <div class="flex flex-wrap items-center justify-end gap-2 pt-2">
          <UButton type="button" color="neutral" variant="outline" :disabled="creating" @click="closeCreateModal">
            {{ t('common.cancel') }}
          </UButton>
          <UButton
            type="submit"
            color="primary"
            :loading="creating"
            data-testid="ticket-create-submit-btn"
          >
            {{ t('tickets.submitTicket') }}
          </UButton>
        </div>
      </form>
    </BaseDialog>

    <!-- Preview modal for pending images inside create dialog -->
    <TicketImagePreviewModal
      v-model:visible="createPreviewVisible"
      :items="createPreviewItems"
      :initial-index="createPreviewIndex"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  TICKET_IMAGE_ACCEPT,
  TICKET_LIMITS,
  extractTicketErrorMessage,
  userTicketsAPI,
} from '@/api/supportTickets'
import BaseDialog from '@/components/common/BaseDialog.vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import TicketChatWorkspace from '@/components/tickets/TicketChatWorkspace.vue'
import TicketImagePreviewModal, {
  type TicketPreviewImageItem,
} from '@/components/tickets/TicketImagePreviewModal.vue'
import TicketPendingImageList from '@/components/tickets/TicketPendingImageList.vue'
import { useTicketImageDraft } from '@/composables/useTicketImageDraft'
import { useTicketWorkspace } from '@/composables/useTicketWorkspace'
import { useAppStore } from '@/stores/app'
import {
  extractClipboardImageFiles,
  type PendingTicketImage,
} from '@/utils/ticketImages'

const { t } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const maxImageSizeMb = Math.round(TICKET_LIMITS.maxImageBytes / (1024 * 1024))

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
  loadTickets,
  handleFilterChange,
  handlePageChange,
  openTicketDetail,
  clearActiveTicket,
  selectCreatedTicket,
  handleReply,
  handleCloseTicket,
} = useTicketWorkspace({
  mode: 'user',
  api: userTicketsAPI,
})

const createModalVisible = ref(false)
const creating = ref(false)
const createError = ref('')
const createFileInputRef = ref<HTMLInputElement | null>(null)
const createImageDraft = useTicketImageDraft()
const createPreviewVisible = ref(false)
const createPreviewItems = ref<TicketPreviewImageItem[]>([])
const createPreviewIndex = ref(0)

const createForm = reactive({
  subject: '',
  request_id: '',
  body: '',
})
const createFieldErrors = reactive({
  subject: '',
  request_id: '',
  body: '',
})

const resetCreateErrors = () => {
  createError.value = ''
  createFieldErrors.subject = ''
  createFieldErrors.request_id = ''
  createFieldErrors.body = ''
  createImageDraft.clearError()
}

interface TicketModalPrefill {
  requestId?: string
  subject?: string
  body?: string
}

const openCreateModal = (prefill?: string | TicketModalPrefill) => {
  resetCreateErrors()
  if (typeof prefill === 'string') {
    createForm.request_id = prefill.trim().slice(0, TICKET_LIMITS.requestIdMax)
  } else if (prefill) {
    if (typeof prefill.requestId === 'string' && prefill.requestId.trim()) {
      createForm.request_id = prefill.requestId.trim().slice(0, TICKET_LIMITS.requestIdMax)
    }
    if (typeof prefill.subject === 'string' && prefill.subject.trim()) {
      createForm.subject = prefill.subject.trim().slice(0, TICKET_LIMITS.subjectMax)
    }
    if (typeof prefill.body === 'string' && prefill.body.trim()) {
      createForm.body = prefill.body.trim().slice(0, TICKET_LIMITS.bodyMax)
    }
  }
  createModalVisible.value = true
}

const closeCreateModal = () => {
  createModalVisible.value = false
  createPreviewVisible.value = false
  resetCreateErrors()
}

const triggerCreateFilePicker = () => {
  if (creating.value || createImageDraft.isFull.value) return
  createFileInputRef.value?.click()
}

const handleCreateFileInputChange = async (event: Event) => {
  const input = event.target as HTMLInputElement | null
  if (!input?.files || input.files.length === 0) return
  await createImageDraft.addFiles(input.files)
  input.value = ''
  if (createFieldErrors.body && createImageDraft.count.value > 0) {
    createFieldErrors.body = ''
  }
}

const handleCreatePaste = async (event: ClipboardEvent) => {
  if (creating.value) return
  const files = extractClipboardImageFiles(event.clipboardData)
  if (files.length === 0) return
  const plainText = event.clipboardData?.getData('text/plain') ?? ''
  if (!plainText) {
    event.preventDefault()
  }
  await createImageDraft.addFiles(files)
  if (createFieldErrors.body && createImageDraft.count.value > 0) {
    createFieldErrors.body = ''
  }
}

const openCreateImagePreview = (clicked: PendingTicketImage) => {
  createPreviewItems.value = createImageDraft.items.value.map((item) => ({
    url: item.previewUrl,
    name: item.name,
    size: item.size,
  }))
  const idx = createImageDraft.items.value.findIndex((item) => item.uid === clicked.uid)
  createPreviewIndex.value = Math.max(0, idx)
  createPreviewVisible.value = true
}

const validateCreateForm = (): boolean => {
  resetCreateErrors()
  const subject = createForm.subject.trim()
  const body = createForm.body
  const requestId = createForm.request_id.trim()
  const files = createImageDraft.getFiles()
  let ok = true

  if (!subject) {
    createFieldErrors.subject = t('tickets.validation.subjectRequired')
    ok = false
  } else if (subject.length > TICKET_LIMITS.subjectMax) {
    createFieldErrors.subject = t('tickets.validation.subjectTooLong', { max: TICKET_LIMITS.subjectMax })
    ok = false
  }

  if (requestId.length > TICKET_LIMITS.requestIdMax) {
    createFieldErrors.request_id = t('tickets.validation.requestIdTooLong', { max: TICKET_LIMITS.requestIdMax })
    ok = false
  }

  if (!body.trim() && files.length === 0) {
    createFieldErrors.body = t('tickets.validation.bodyOrImagesRequired')
    ok = false
  } else if (body.length > TICKET_LIMITS.bodyMax) {
    createFieldErrors.body = t('tickets.validation.bodyTooLong', { max: TICKET_LIMITS.bodyMax })
    ok = false
  }

  return ok
}

const submitCreateTicket = async () => {
  if (creating.value || !validateCreateForm()) return
  creating.value = true
  createError.value = ''
  try {
    const files = createImageDraft.getFiles()
    const body = createForm.body.trim() ? createForm.body : ''
    const payload =
      files.length > 0
        ? {
            subject: createForm.subject,
            body,
            request_id: createForm.request_id,
            images: files,
          }
        : {
            subject: createForm.subject,
            body,
            request_id: createForm.request_id,
          }
    const res = await userTicketsAPI.create(payload)
    createForm.subject = ''
    createForm.request_id = ''
    createForm.body = ''
    createImageDraft.clear()
    createModalVisible.value = false
    createPreviewVisible.value = false
    appStore.showSuccess(t('tickets.createdSuccess'))
    selectCreatedTicket(res)
    void loadTickets({ silent: true })
  } catch (error) {
    createError.value = extractTicketErrorMessage(error, t('tickets.errors.createFailed'))
  } finally {
    creating.value = false
  }
}

const readQueryParam = (raw: unknown): string => {
  if (typeof raw === 'string') return raw.trim()
  if (Array.isArray(raw) && typeof raw[0] === 'string') return raw[0].trim()
  return ''
}

const applyQueryPrefill = () => {
  const requestId = readQueryParam(route.query.request_id)
  const subject = readQueryParam(route.query.subject)
  const body = readQueryParam(route.query.body)
  if (requestId || subject || body) {
    openCreateModal({ requestId, subject, body })
  }
}

watch(() => [route.query.request_id, route.query.subject, route.query.body], applyQueryPrefill)

onMounted(() => {
  applyQueryPrefill()
  void loadTickets()
})
</script>

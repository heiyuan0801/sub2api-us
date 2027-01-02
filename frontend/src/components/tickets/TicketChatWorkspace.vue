<template>
  <section
    class="ticket-chat-workspace flex h-[calc(100dvh-132px)] min-h-[480px] flex-col overflow-hidden rounded-xl border border-default bg-default md:grid md:h-[calc(100dvh-116px)] md:min-h-[520px] md:grid-cols-[336px_minmax(0,1fr)] lg:grid-cols-[364px_minmax(0,1fr)]"
    data-testid="ticket-chat-workspace"
  >
    <!-- Left Pane: Ticket List (Full width on mobile when no ticket is open) -->
    <aside
      :class="[
        'min-h-0 flex-col border-default bg-default md:flex md:border-r',
        activeTicket ? 'hidden' : 'flex flex-1',
      ]"
      data-testid="ticket-list-pane"
    >
      <!-- Filter & action toolbar -->
      <div class="shrink-0 space-y-2.5 border-b border-default p-3">
        <div class="flex items-center gap-2">
          <Select
            :model-value="statusFilter"
            :options="statusFilterOptions"
            :placeholder="t('tickets.filters.allStatuses')"
            :aria-label="t('tickets.filters.statusLabel')"
            :data-testid="mode === 'admin' ? 'admin-tickets-status-filter' : 'tickets-status-filter'"
            class="min-w-0 flex-1"
            @update:model-value="handleStatusSelect"
            @change="handleStatusChange"
          />

          <UButton
            type="button"
            color="neutral"
            variant="outline"
            size="sm"
            square
            icon="i-kubai-rotate-cw"
            class="shrink-0"
            :loading="listLoading"
            :title="t('common.refresh')"
            :aria-label="t('common.refresh')"
            :data-testid="mode === 'admin' ? 'admin-tickets-refresh-btn' : 'tickets-refresh-btn'"
            @click="$emit('refresh')"
          />
        </div>

        <UButton
          v-if="mode === 'user'"
          type="button"
          color="primary"
          size="sm"
          block
          icon="i-kubai-plus"
          data-testid="tickets-create-btn"
          @click="$emit('create')"
        >
          {{ t('tickets.createNew') }}
        </UButton>

        <div v-else class="grid grid-cols-2 gap-2">
          <UButton
            type="button"
            color="neutral"
            variant="outline"
            size="sm"
            block
            icon="i-kubai-cpu"
            data-testid="admin-tickets-ai-settings-btn"
            @click="$emit('open-ai-settings')"
          >
            {{ t('tickets.ai.settingsButton') }}
          </UButton>

          <UButton
            type="button"
            color="neutral"
            variant="outline"
            size="sm"
            block
            icon="i-kubai-mail"
            data-testid="admin-tickets-email-settings-btn"
            @click="$emit('open-email-settings')"
          >
            {{ t('tickets.email.settingsButton') }}
          </UButton>
        </div>

        <UAlert
          v-if="listError"
          color="error"
          variant="subtle"
          icon="i-kubai-circle-alert"
          :description="listError"
          :data-testid="mode === 'admin' ? 'admin-tickets-list-error' : 'tickets-list-error'"
        />
      </div>

      <!-- Ticket items list -->
      <div
        class="min-h-0 flex-1 overflow-y-auto p-2"
        role="list"
        data-testid="ticket-list-scroll"
      >
        <div
          v-if="listLoading && tickets.length === 0"
          class="flex h-full min-h-[200px] items-center justify-center"
        >
          <LoadingSpinner size="md" :text="t('common.loading')" />
        </div>

        <div
          v-else-if="tickets.length === 0"
          class="flex h-full min-h-[220px] flex-col items-center justify-center px-4 text-center"
        >
          <UEmpty
            icon="i-kubai-inbox"
            :description="mode === 'admin' ? t('tickets.adminEmpty') : t('tickets.empty')"
            variant="naked"
            size="sm"
          />
          <UButton
            v-if="mode === 'user'"
            type="button"
            color="primary"
            size="sm"
            class="mt-3"
            @click="$emit('create')"
          >
            {{ t('tickets.createNew') }}
          </UButton>
        </div>

        <div v-else class="space-y-1.5">
          <button
            v-for="row in tickets"
            :key="row.id"
            type="button"
            role="listitem"
            :disabled="submitting || closing"
            :aria-current="activeTicket?.id === row.id ? 'true' : undefined"
            :data-testid="mode === 'admin' ? `admin-ticket-open-${row.id}` : `ticket-row-open-${row.id}`"
            :class="[
              'group flex w-full flex-col gap-1.5 rounded-lg border px-3 py-2.5 text-left transition-colors focus-visible:outline-2 focus-visible:outline-primary disabled:cursor-not-allowed disabled:opacity-60',
              activeTicket?.id === row.id
                ? 'border-primary/35 border-l-[3px] border-l-primary bg-primary/8'
                : 'border-transparent bg-transparent hover:border-default hover:bg-elevated/55',
            ]"
            @click="$emit('select-ticket', row)"
          >
            <div class="flex items-center justify-between gap-2">
              <div class="flex min-w-0 items-center gap-1.5">
                <span class="shrink-0 font-mono text-xs tabular-nums text-muted">
                  #{{ row.id }}
                </span>
                <span
                  v-if="mode === 'admin'"
                  class="shrink-0 rounded bg-elevated px-1.5 py-0.5 font-mono text-[11px] tabular-nums text-toned ring-1 ring-inset ring-default"
                  :data-testid="`admin-ticket-user-${row.id}`"
                >
                  #{{ row.user_id }}
                </span>
              </div>

              <div class="flex shrink-0 items-center gap-1">
                <UBadge
                  v-if="mode === 'admin' && row.ai_triage?.needs_human"
                  color="warning"
                  variant="subtle"
                  size="xs"
                  class="shrink-0"
                  :data-testid="`admin-ticket-ai-human-${row.id}`"
                >
                  {{ t('tickets.ai.needsHuman') }}
                </UBadge>
                <UBadge
                  :color="statusBadgeColor(row.status)"
                  variant="subtle"
                  size="xs"
                  class="shrink-0"
                  :data-testid="mode === 'admin' ? `admin-ticket-status-${row.id}` : `ticket-row-status-${row.id}`"
                >
                  {{ t(`tickets.status.${row.status}`) }}
                </UBadge>
              </div>
            </div>

            <p
              class="line-clamp-2 break-words text-sm font-medium leading-snug text-highlighted"
              :data-testid="mode === 'admin' ? `admin-ticket-subject-${row.id}` : `ticket-row-subject-${row.id}`"
            >
              {{ row.subject }}
            </p>

            <div class="flex items-center justify-between gap-2 text-[11px] text-muted">
              <code
                v-if="row.request_id"
                class="min-w-0 max-w-[165px] truncate rounded bg-elevated px-1.5 py-0.5 font-mono text-[11px] text-toned"
                :title="row.request_id"
              >{{ row.request_id }}</code>
              <span v-else class="truncate"></span>

              <time class="shrink-0 tabular-nums">{{ formatDateTime(row.updated_at) }}</time>
            </div>
          </button>
        </div>
      </div>

      <!-- Compact pagination footer -->
      <div
        v-if="total > 0"
        class="flex shrink-0 items-center justify-between gap-2 border-t border-default bg-default px-3 py-2 text-xs text-toned"
        data-testid="tickets-pagination"
      >
        <span class="truncate tabular-nums text-muted">
          {{ t('tickets.totalCount', { total }) }}
        </span>
        <div class="flex shrink-0 items-center gap-1.5">
          <UButton
            type="button"
            color="neutral"
            variant="outline"
            size="xs"
            square
            icon="i-kubai-chevron-left"
            :disabled="page <= 1 || listLoading"
            :aria-label="t('pagination.previous')"
            data-testid="tickets-page-prev"
            @click="$emit('update:page', page - 1)"
          />
          <span class="min-w-[44px] text-center tabular-nums">
            {{ page }} / {{ totalPages }}
          </span>
          <UButton
            type="button"
            color="neutral"
            variant="outline"
            size="xs"
            square
            icon="i-kubai-chevron-right"
            :disabled="page >= totalPages || listLoading"
            :aria-label="t('pagination.next')"
            data-testid="tickets-page-next"
            @click="$emit('update:page', page + 1)"
          />
        </div>
      </div>
    </aside>

    <!-- Right Pane: Inline Chat Conversation (Full width on mobile when a ticket is open) -->
    <main
      :class="[
        'min-h-0 min-w-0 flex-col bg-default md:flex',
        activeTicket ? 'flex flex-1' : 'hidden',
      ]"
      data-testid="ticket-chat-pane"
    >
      <!-- Empty state when no ticket is selected -->
      <div
        v-if="!activeTicket"
        class="flex flex-1 flex-col items-center justify-center gap-3 px-6 text-center"
        data-testid="ticket-chat-empty"
      >
        <div
          class="flex size-11 items-center justify-center rounded-xl bg-primary/10 text-primary ring-1 ring-inset ring-primary/20"
        >
          <UIcon name="i-kubai-message-square" class="size-5" aria-hidden="true" />
        </div>
        <div class="max-w-sm space-y-1">
          <h2 class="text-base font-semibold text-highlighted">
            {{ t('tickets.selectPrompt') }}
          </h2>
          <p class="text-sm text-muted">
            {{ mode === 'admin' ? t('tickets.adminSelectPromptDesc') : t('tickets.selectPromptDesc') }}
          </p>
        </div>
        <UButton
          v-if="mode === 'user'"
          type="button"
          color="primary"
          size="sm"
          icon="i-kubai-plus"
          class="mt-1"
          @click="$emit('create')"
        >
          {{ t('tickets.createNew') }}
        </UButton>
      </div>

      <!-- Active conversation -->
      <template v-else>
        <!-- Sticky Chat Header -->
        <header
          class="shrink-0 space-y-2 border-b border-default bg-default px-3 py-3 sm:px-4"
          data-testid="ticket-detail-meta"
        >
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="flex min-w-0 items-center gap-2">
              <UButton
                type="button"
                color="neutral"
                variant="ghost"
                size="xs"
                icon="i-kubai-arrow-left"
                class="md:hidden"
                :disabled="submitting || closing"
                :aria-label="t('tickets.backToList')"
                data-testid="ticket-chat-back-btn"
                @click="$emit('back')"
              >
                {{ t('tickets.backToList') }}
              </UButton>

              <span class="shrink-0 font-mono text-xs font-medium tabular-nums text-muted">
                {{ t('tickets.detailTitle', { id: activeTicket.id }) }}
              </span>

              <UBadge
                :color="statusBadgeColor(activeTicket.status)"
                variant="subtle"
                size="sm"
                class="shrink-0"
                data-testid="ticket-detail-status"
              >
                {{ t(`tickets.status.${activeTicket.status}`) }}
              </UBadge>
            </div>

            <!-- Close ticket controls -->
            <div
              v-if="canAct && !detailLoading && activeTicket.status !== 'closed'"
              class="flex flex-wrap items-center gap-1.5"
            >
              <template v-if="confirmingClose">
                <span class="text-xs text-muted">
                  {{ t('tickets.closeConfirmPrompt') }}
                </span>
                <UButton
                  type="button"
                  color="error"
                  size="xs"
                  :loading="closing"
                  :disabled="submitting"
                  data-testid="ticket-confirm-close-btn"
                  @click="confirmCloseTicket"
                >
                  {{ t('tickets.confirmClose') }}
                </UButton>
                <UButton
                  type="button"
                  color="neutral"
                  variant="outline"
                  size="xs"
                  :disabled="closing"
                  data-testid="ticket-cancel-close-btn"
                  @click="confirmingClose = false"
                >
                  {{ t('common.cancel') }}
                </UButton>
              </template>
              <UButton
                v-else
                type="button"
                color="error"
                variant="outline"
                size="xs"
                :disabled="submitting || closing"
                data-testid="ticket-close-btn"
                @click="confirmingClose = true"
              >
                {{ t('tickets.closeTicket') }}
              </UButton>
            </div>
          </div>

          <h2
            class="break-words text-base font-semibold leading-snug text-highlighted"
            data-testid="ticket-detail-subject"
          >
            {{ activeTicket.subject }}
          </h2>

          <dl class="flex flex-wrap items-center gap-x-4 gap-y-1.5 text-xs text-muted">
            <div v-if="mode === 'admin'" class="flex items-center gap-1">
              <dt>{{ t('tickets.fields.userId') }}:</dt>
              <dd class="font-mono font-medium tabular-nums text-highlighted" data-testid="ticket-detail-user-id">
                #{{ activeTicket.user_id }}
              </dd>
            </div>

            <div class="flex items-center gap-1">
              <dt>{{ t('tickets.fields.createdAt') }}:</dt>
              <dd class="tabular-nums text-toned">
                {{ formatDateTime(activeTicket.created_at) }}
              </dd>
            </div>

            <div class="flex items-center gap-1">
              <dt>{{ t('tickets.fields.updatedAt') }}:</dt>
              <dd class="tabular-nums text-toned">
                {{ formatDateTime(activeTicket.updated_at) }}
              </dd>
            </div>

            <div v-if="activeTicket.request_id" class="flex min-w-0 items-center gap-1.5">
              <dt class="shrink-0">{{ t('tickets.fields.requestId') }}:</dt>
              <dd class="flex min-w-0 items-center gap-1">
                <code
                  class="max-w-[180px] truncate rounded bg-elevated px-1.5 py-0.5 font-mono text-xs text-highlighted ring-1 ring-inset ring-default sm:max-w-[260px]"
                  :title="activeTicket.request_id"
                  data-testid="ticket-detail-request-id"
                >{{ activeTicket.request_id }}</code>
                <UButton type="button" color="neutral" variant="ghost" size="xs" class="shrink-0" @click="copyRequestId">
                  {{ copied ? t('common.copied') : t('common.copy') }}
                </UButton>
              </dd>
            </div>
          </dl>

          <!-- Admin-only AI Triage Summary Strip -->
          <div
            v-if="mode === 'admin' && activeTicket.ai_triage"
            class="flex flex-wrap items-center gap-1.5 rounded-lg border border-primary/25 bg-primary/5 px-2.5 py-1.5 text-xs"
            data-testid="ticket-ai-triage-strip"
          >
            <span class="inline-flex items-center gap-1 font-medium text-primary">
              <UIcon name="i-kubai-sparkles" class="size-3.5" aria-hidden="true" />
              {{ t('tickets.ai.triageBadge') }}
            </span>

            <UBadge v-if="activeTicket.ai_triage.category" color="primary" variant="subtle" size="xs">
              {{ formatTriageLabel('categories', activeTicket.ai_triage.category) }}
            </UBadge>

            <UBadge v-if="activeTicket.ai_triage.root_cause" color="info" variant="subtle" size="xs">
              {{ formatTriageLabel('rootCauses', activeTicket.ai_triage.root_cause) }}
            </UBadge>

            <UBadge v-if="activeTicket.ai_triage.urgency" color="neutral" variant="subtle" size="xs">
              {{ formatTriageLabel('urgencies', activeTicket.ai_triage.urgency) }}
            </UBadge>

            <UBadge
              :color="activeTicket.ai_triage.needs_human ? 'warning' : 'success'"
              variant="subtle"
              size="xs"
            >
              {{ activeTicket.ai_triage.needs_human ? t('tickets.ai.needsHuman') : t('tickets.ai.selfService') }}
            </UBadge>

            <span
              v-if="activeTicket.ai_triage.model"
              class="ml-auto max-w-[200px] truncate font-mono text-[11px] text-muted"
              :title="activeTicket.ai_triage.model"
            >
              {{ activeTicket.ai_triage.model }}
            </span>
          </div>
        </header>

        <!-- Error alert -->
        <div v-if="detailError" class="shrink-0 px-3 pt-3 sm:px-4">
          <UAlert
            color="error"
            variant="subtle"
            icon="i-kubai-circle-alert"
            data-testid="ticket-detail-error"
          >
            <template #description>
              <div class="flex flex-wrap items-center justify-between gap-2">
                <span class="break-words">{{ detailError }}</span>
                <UButton
                  v-if="canRetryReply"
                  type="button"
                  color="error"
                  variant="ghost"
                  size="xs"
                  :loading="submitting"
                  data-testid="ticket-reply-retry-btn"
                  @click="submitReply"
                >
                  {{ t('tickets.retrySend') }}
                </UButton>
              </div>
            </template>
          </UAlert>
        </div>

        <!-- Scrollable message stream -->
        <div class="relative flex min-h-0 flex-1 flex-col">
          <section
            ref="messageListRef"
            class="min-h-0 flex-1 space-y-4 overflow-y-auto px-3 py-4 sm:px-5"
            data-testid="ticket-message-list"
            @scroll="handleMessageListScroll"
          >
            <div
              v-if="detailLoading && messages.length === 0"
              class="flex h-full min-h-[180px] items-center justify-center"
            >
              <LoadingSpinner size="md" :text="t('common.loading')" />
            </div>

            <div
              v-else-if="messages.length === 0"
              class="flex h-full min-h-[180px] items-center justify-center"
            >
              <UEmpty
                icon="i-kubai-message-square"
                :description="t('tickets.noMessages')"
                variant="naked"
                size="sm"
              />
            </div>

            <article
              v-for="msg in messages"
              :key="msg.id"
              :data-testid="`ticket-message-${msg.id}`"
              :data-sender="isSelfMessage(msg) ? 'self' : 'other'"
              :data-role="msg.role"
              :class="[
                'flex flex-col gap-1',
                isSelfMessage(msg) ? 'items-end' : 'items-start',
              ]"
            >
              <div
                :class="[
                  'flex flex-wrap items-center gap-2 px-1 text-xs',
                  isSelfMessage(msg) ? 'flex-row-reverse' : 'flex-row',
                ]"
              >
                <span
                  :class="[
                    'inline-flex items-center gap-1 font-medium',
                    msg.role === 'assistant'
                      ? 'rounded-md bg-primary/10 px-2 py-0.5 text-[11px] text-primary'
                      : 'text-toned',
                  ]"
                >
                  <UIcon v-if="msg.role === 'assistant'" name="i-kubai-cpu" class="size-3" aria-hidden="true" />
                  {{ senderDisplayLabel(msg) }}
                </span>
                <time class="tabular-nums text-muted">
                  {{ formatDateTime(msg.created_at) }}
                </time>
                <button
                  v-if="mode === 'admin' && activeTicket.status !== 'closed' && (msg.role === 'staff' || msg.role === 'assistant')"
                  type="button"
                  class="text-[11px] text-muted transition-colors hover:text-error"
                  :disabled="recallingMessageId === msg.id"
                  :data-testid="`ticket-recall-msg-${msg.id}`"
                  @click="$emit('recall-message', msg.id)"
                >
                  {{ t('tickets.recallMessage') }}
                </button>
              </div>

              <div
                :class="[
                  'max-w-[92%] space-y-2.5 border px-3.5 py-2.5 sm:max-w-[80%]',
                  msg.role === 'assistant'
                    ? isSelfMessage(msg)
                      ? 'rounded-2xl rounded-br-sm border-primary/25 bg-primary/8'
                      : 'rounded-2xl rounded-bl-sm border-primary/25 bg-primary/8'
                    : isSelfMessage(msg)
                      ? 'rounded-2xl rounded-br-sm border-primary/25 bg-primary/8'
                      : 'rounded-2xl rounded-bl-sm border-default bg-elevated/60',
                ]"
              >
                <!-- Pure plain-text rendering only (never v-html); preserves multiline error/stack indentation -->
                <p
                  v-if="msg.body"
                  class="whitespace-pre-wrap break-words text-sm leading-relaxed text-highlighted [overflow-wrap:anywhere] [tab-size:2]"
                  data-testid="ticket-message-body"
                >{{ msg.body }}</p>

                <!-- Authenticated Blob image attachments -->
                <div
                  v-if="msg.attachments && msg.attachments.length > 0"
                  class="flex flex-wrap gap-2"
                  data-testid="ticket-message-attachments"
                >
                  <template v-for="att in msg.attachments" :key="att.id">
                    <div
                      v-if="getAttachmentEntry(att.id)?.status === 'error'"
                      class="flex h-24 w-32 flex-col items-center justify-center gap-1.5 rounded-xl border border-default bg-default p-2 text-center"
                      :data-testid="`ticket-attachment-error-${att.id}`"
                    >
                      <span class="text-[11px] text-muted">
                        {{ t('tickets.imageLoadFailed') }}
                      </span>
                      <UButton
                        type="button"
                        color="neutral"
                        variant="outline"
                        size="xs"
                        :data-testid="`ticket-attachment-retry-${att.id}`"
                        @click="retryAttachment(att.id)"
                      >
                        {{ t('tickets.retryLoadImage') }}
                      </UButton>
                    </div>

                    <button
                      v-else-if="getAttachmentEntry(att.id)?.status === 'loaded' && getAttachmentEntry(att.id)?.url"
                      type="button"
                      class="group relative overflow-hidden rounded-xl border border-default bg-default transition-opacity hover:opacity-95 focus-visible:outline-2 focus-visible:outline-primary"
                      :aria-label="t('tickets.viewFullImage', { name: att.file_name })"
                      :title="att.file_name"
                      :data-testid="`ticket-attachment-${att.id}`"
                      @click="openMessageAttachmentPreview(msg, att.id)"
                    >
                      <img
                        :src="getAttachmentEntry(att.id)!.url!"
                        :alt="att.file_name"
                        class="block max-h-44 min-h-[64px] min-w-[64px] max-w-[220px] object-contain sm:max-w-[260px]"
                      />
                    </button>

                    <div
                      v-else
                      class="flex h-24 w-28 items-center justify-center rounded-xl border border-default bg-default"
                      :aria-label="t('tickets.imageLoading')"
                      :data-testid="`ticket-attachment-loading-${att.id}`"
                    >
                      <LoadingSpinner size="sm" />
                    </div>
                  </template>
                </div>
              </div>
            </article>
          </section>

          <!-- Jump to latest pill when user scrolled up and new messages arrived -->
          <div
            v-if="hasUnreadBelow"
            class="pointer-events-none absolute inset-x-0 bottom-3 flex justify-center"
          >
            <UButton
              type="button"
              color="primary"
              size="xs"
              icon="i-kubai-arrow-down"
              class="pointer-events-auto rounded-full"
              data-testid="ticket-scroll-to-bottom-btn"
              @click="scrollToBottom(true)"
            >
              {{ t('tickets.jumpToLatest') }}
            </UButton>
          </div>
        </div>

        <!-- Fixed Bottom Composer -->
        <footer
          class="shrink-0 border-t border-default bg-default px-3 py-3 sm:px-4"
          data-testid="ticket-composer-bar"
        >
          <UAlert
            v-if="activeTicket.status === 'closed'"
            color="info"
            variant="subtle"
            icon="i-kubai-info"
            :description="t('tickets.closedReadOnly')"
            data-testid="ticket-closed-notice"
          />

          <div
            v-else-if="canAct && !detailLoading"
            class="space-y-2.5"
            data-testid="ticket-reply-composer"
          >
            <p
              v-if="mode === 'user' && activeTicket.status === 'answered'"
              class="text-xs text-muted"
            >
              {{ t('tickets.replyReopensHint') }}
            </p>

            <!-- Admin Live Diagnostic Evidence Summary collected by AI -->
            <div
              v-if="mode === 'admin' && aiDiagnostics"
              class="space-y-1.5 rounded-xl border border-primary/25 bg-primary/5 px-3 py-2 text-xs"
              data-testid="ticket-ai-diagnostics-panel"
            >
              <div class="flex items-center justify-between gap-2">
                <span class="inline-flex items-center gap-1.5 font-medium text-primary">
                  <UIcon name="i-kubai-sparkles" class="size-3.5" aria-hidden="true" />
                  {{ t('tickets.ai.diagPanelTitle') }}
                </span>
                <button
                  type="button"
                  class="text-[11px] text-muted transition-colors hover:text-highlighted"
                  @click="$emit('dismiss-ai-diagnostics')"
                >
                  {{ t('tickets.ai.diagDismiss') }}
                </button>
              </div>

              <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-[11px] text-toned">
                <span v-if="aiDiagnostics.user_account">
                  {{
                    t('tickets.ai.diagAccount', {
                      status: aiDiagnostics.user_account.status,
                      balance: aiDiagnostics.user_account.balance_usd.toFixed(4),
                      concurrency: aiDiagnostics.user_account.concurrency,
                      keys: aiDiagnostics.user_account.active_api_keys,
                    })
                  }}
                </span>
                <span v-if="aiDiagnostics.matched_request_id" class="font-mono">
                  {{ t('tickets.ai.diagMatchedRequest', { id: aiDiagnostics.matched_request_id }) }}
                  <template v-if="aiDiagnostics.matched_error">
                    (HTTP {{ aiDiagnostics.matched_error.status_code }} {{ aiDiagnostics.matched_error.model }})
                  </template>
                </span>
                <span v-if="(aiDiagnostics.recent_errors?.length ?? 0) > 0">
                  {{ t('tickets.ai.diagRecentErrors', { count: aiDiagnostics.recent_errors?.length ?? 0 }) }}
                </span>
                <span v-else>
                  {{ t('tickets.ai.diagNoErrors') }}
                </span>
                <span v-if="(aiDiagnostics.recent_usage?.length ?? 0) > 0">
                  {{ t('tickets.ai.diagRecentUsage', { count: aiDiagnostics.recent_usage?.length ?? 0 }) }}
                </span>
                <span v-if="(aiDiagnostics.recent_orders?.length ?? 0) > 0">
                  {{ t('tickets.ai.diagRecentOrders', { count: aiDiagnostics.recent_orders?.length ?? 0 }) }}
                </span>
                <span
                  v-if="(aiDiagnostics.channel_issues?.length ?? 0) > 0"
                  class="font-medium text-warning"
                >
                  {{ t('tickets.ai.diagChannelIssues', { count: aiDiagnostics.channel_issues?.length ?? 0 }) }}
                </span>
              </div>
            </div>

            <!-- Pending uploaded/pasted image thumbnails -->
            <TicketPendingImageList
              :items="imageDraft.items.value"
              :disabled="submitting || closing"
              test-id-prefix="ticket-reply"
              @remove="imageDraft.remove"
              @preview="openPendingImagePreview"
            />

            <p
              v-if="imageDraft.error.value"
              class="text-xs text-error"
              data-testid="ticket-reply-image-error"
            >
              {{ imageDraft.error.value }}
            </p>

            <!-- Composer textarea with Enter/Shift+Enter, IME guard, and image/error paste -->
            <div
              data-testid="ticket-reply-input"
              @keydown="handleComposerKeydown"
              @paste="handleComposerPaste"
              @compositionstart="handleCompositionStart"
              @compositionend="handleCompositionEnd"
            >
              <UTextarea
                v-model="replyDraft"
                :aria-label="t('tickets.fields.body')"
                enterkeyhint="send"
                :placeholder="mode === 'admin' ? t('tickets.adminReplyPlaceholder') : t('tickets.replyPlaceholder')"
                :maxlength="TICKET_LIMITS.bodyMax"
                :rows="2"
                :maxrows="6"
                autoresize
                :disabled="submitting || closing"
                class="w-full"
              />
            </div>

            <div class="flex items-center justify-between gap-2">
              <p
                v-if="replyValidationError"
                class="text-xs text-error"
                data-testid="ticket-reply-validation"
              >
                {{ replyValidationError }}
              </p>
              <span v-else />
              <span class="text-[11px] tabular-nums text-muted">
                {{ replyDraft.length }} / {{ TICKET_LIMITS.bodyMax }}
              </span>
            </div>

            <!-- Composer action bar -->
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex min-w-0 items-center gap-2">
                <input
                  ref="fileInputRef"
                  type="file"
                  :accept="TICKET_IMAGE_ACCEPT"
                  multiple
                  class="sr-only"
                  tabindex="-1"
                  :disabled="submitting || closing || imageDraft.isFull.value"
                  data-testid="ticket-reply-file-input"
                  @change="handleFileInputChange"
                />

                <UButton
                  type="button"
                  color="neutral"
                  variant="outline"
                  size="sm"
                  icon="i-kubai-image"
                  class="shrink-0"
                  :disabled="submitting || closing || imageDraft.isFull.value"
                  :aria-label="t('tickets.attachImagesAria', { max: TICKET_LIMITS.maxImages })"
                  data-testid="ticket-reply-upload-btn"
                  @click="triggerFilePicker"
                >
                  <span>{{ t('tickets.attachImages') }}</span>
                  <span
                    v-if="imageDraft.count.value > 0"
                    class="ml-1 tabular-nums text-muted"
                  >
                    ({{ imageDraft.count.value }}/{{ TICKET_LIMITS.maxImages }})
                  </span>
                </UButton>

                <span class="hidden truncate text-xs text-muted lg:inline">
                  {{ t('tickets.composerHint') }}
                </span>
              </div>

              <div class="flex flex-wrap items-center gap-2">
                <template v-if="mode === 'admin'">
                  <UButton
                    type="button"
                    color="neutral"
                    variant="outline"
                    size="sm"
                    icon="i-kubai-sparkles"
                    class="shrink-0"
                    :loading="aiGenerating === 'draft'"
                    :disabled="submitting || closing || aiGenerating !== ''"
                    data-testid="ticket-ai-draft-btn"
                    @click="$emit('ai-reply', 'draft')"
                  >
                    {{ t('tickets.ai.draftButton') }}
                  </UButton>

                  <UButton
                    type="button"
                    color="neutral"
                    variant="outline"
                    size="sm"
                    icon="i-kubai-cpu"
                    class="shrink-0"
                    :loading="aiGenerating === 'send'"
                    :disabled="submitting || closing || aiGenerating !== ''"
                    data-testid="ticket-ai-send-btn"
                    @click="$emit('ai-reply', 'send')"
                  >
                    {{ t('tickets.ai.sendButton') }}
                  </UButton>
                </template>

                <UButton
                  type="button"
                  color="primary"
                  size="sm"
                  icon="i-kubai-arrow-up"
                  class="shrink-0 px-4"
                  :loading="submitting"
                  :disabled="closing || aiGenerating !== ''"
                  data-testid="ticket-reply-submit-btn"
                  @click="submitReply"
                >
                  {{ mode === 'admin' ? t('tickets.sendStaffReply') : t('tickets.sendReply') }}
                </UButton>
              </div>
            </div>
          </div>
        </footer>
      </template>
    </main>

    <!-- Full-size image lightbox modal -->
    <TicketImagePreviewModal
      v-model:visible="previewVisible"
      :items="previewItems"
      :initial-index="previewIndex"
    />
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  TICKET_IMAGE_ACCEPT,
  TICKET_LIMITS,
  type SupportTicket,
  type SupportTicketAttachment,
  type SupportTicketDiagnostics,
  type SupportTicketMessage,
  type SupportTicketStatus,
  type TicketReplyPayload,
} from '@/api/supportTickets'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Select from '@/components/common/Select.vue'
import TicketImagePreviewModal, {
  type TicketPreviewImageItem,
} from '@/components/tickets/TicketImagePreviewModal.vue'
import TicketPendingImageList from '@/components/tickets/TicketPendingImageList.vue'
import { useClipboard } from '@/composables/useClipboard'
import { useTicketAttachmentBlobs } from '@/composables/useTicketAttachmentBlobs'
import { useTicketImageDraft } from '@/composables/useTicketImageDraft'
import { formatDateTime } from '@/utils/format'
import {
  extractClipboardImageFiles,
  type PendingTicketImage,
} from '@/utils/ticketImages'

const NEAR_BOTTOM_THRESHOLD_PX = 80

const props = withDefaults(
  defineProps<{
    mode: 'user' | 'admin'
    tickets: SupportTicket[]
    listLoading?: boolean
    listError?: string
    statusFilter: SupportTicketStatus | ''
    page: number
    pageSize: number
    total: number
    activeTicket: SupportTicket | null
    messages: SupportTicketMessage[]
    detailLoading?: boolean
    canAct?: boolean
    submitting?: boolean
    closing?: boolean
    detailError?: string
    replySuccessToken?: number
    aiGenerating?: '' | 'draft' | 'send'
    aiDraftText?: string
    aiDraftToken?: number
    aiDiagnostics?: SupportTicketDiagnostics | null
    recallingMessageId?: number | null
  }>(),
  {
    listLoading: false,
    listError: '',
    detailLoading: false,
    canAct: false,
    submitting: false,
    closing: false,
    detailError: '',
    replySuccessToken: 0,
    aiGenerating: '',
    aiDraftText: '',
    aiDraftToken: 0,
    aiDiagnostics: null,
    recallingMessageId: null,
  }
)

const emit = defineEmits<{
  (e: 'update:statusFilter', value: SupportTicketStatus | ''): void
  (e: 'filter-change', value: SupportTicketStatus | ''): void
  (e: 'refresh'): void
  (e: 'create'): void
  (e: 'open-ai-settings'): void
  (e: 'open-email-settings'): void
  (e: 'ai-reply', mode: 'draft' | 'send'): void
  (e: 'dismiss-ai-diagnostics'): void
  (e: 'recall-message', messageId: number): void
  (e: 'select-ticket', ticket: SupportTicket): void
  (e: 'back'): void
  (e: 'update:page', page: number): void
  (e: 'reply', payload: TicketReplyPayload): void
  (e: 'close-ticket'): void
}>()

const { t } = useI18n()
const { copied, copyToClipboard } = useClipboard()
const imageDraft = useTicketImageDraft()
const blobStore = useTicketAttachmentBlobs()

const replyDraft = ref('')
const replyValidationError = ref('')
const confirmingClose = ref(false)
const fileInputRef = ref<HTMLInputElement | null>(null)
const messageListRef = ref<HTMLElement | null>(null)

// Scroll state
const isNearBottom = ref(true)
const hasUnreadBelow = ref(false)
let forceScrollNext = false

// IME composition tracking (handles both Chrome/Firefox and Safari Enter timing)
const isComposing = ref(false)
let lastCompositionEndAt = 0

// Full-size image lightbox state
const previewVisible = ref(false)
const previewItems = ref<TicketPreviewImageItem[]>([])
const previewIndex = ref(0)

const totalPages = computed(() => Math.max(1, Math.ceil(props.total / Math.max(1, props.pageSize))))

const statusFilterOptions = computed(() => [
  { value: '', label: t('tickets.filters.allStatuses') },
  { value: 'open', label: t('tickets.status.open') },
  { value: 'answered', label: t('tickets.status.answered') },
  { value: 'closed', label: t('tickets.status.closed') },
])

const canRetryReply = computed(() => {
  if (!props.activeTicket || props.activeTicket.status === 'closed' || !props.canAct || props.detailLoading) {
    return false
  }
  return replyDraft.value.trim().length > 0 || imageDraft.count.value > 0
})

const statusBadgeColor = (status: SupportTicketStatus): 'primary' | 'success' | 'neutral' => {
  switch (status) {
    case 'open':
      return 'primary'
    case 'answered':
      return 'success'
    case 'closed':
      return 'neutral'
  }
}

const isSelfMessage = (msg: SupportTicketMessage): boolean => {
  return props.mode === 'admin'
    ? msg.role === 'staff' || msg.role === 'assistant'
    : msg.role === 'user'
}

const senderDisplayLabel = (msg: SupportTicketMessage): string => {
  if (msg.role === 'assistant') {
    return t('tickets.roles.assistant')
  }
  if (isSelfMessage(msg)) {
    return props.mode === 'admin'
      ? `${t('tickets.roles.staff')} (${t('tickets.roles.me')})`
      : t('tickets.roles.me')
  }
  if (msg.role === 'staff') {
    return t('tickets.roles.staff')
  }
  if (props.mode === 'admin' && props.activeTicket) {
    return `${t('tickets.roles.user')} #${props.activeTicket.user_id}`
  }
  return t('tickets.roles.user')
}

const formatTriageLabel = (
  group: 'categories' | 'rootCauses' | 'urgencies',
  code: string
): string => {
  const key = `tickets.ai.${group}.${code}`
  const translated = t(key)
  return translated === key ? code : translated
}

const handleStatusSelect = (value: unknown) => {
  const next = (typeof value === 'string' ? value : '') as SupportTicketStatus | ''
  emit('update:statusFilter', next)
}

const handleStatusChange = (value: unknown) => {
  const next = (typeof value === 'string' ? value : '') as SupportTicketStatus | ''
  emit('filter-change', next)
}

const copyRequestId = async () => {
  if (!props.activeTicket?.request_id) return
  await copyToClipboard(props.activeTicket.request_id)
}

const getAttachmentEntry = (attachmentId: number) => {
  if (!props.activeTicket) return undefined
  return blobStore.getEntry(props.mode, props.activeTicket.id, attachmentId)
}

const retryAttachment = (attachmentId: number) => {
  if (!props.activeTicket) return
  blobStore.retry(props.mode, props.activeTicket.id, attachmentId)
}

const openMessageAttachmentPreview = (msg: SupportTicketMessage, clickedId: number) => {
  if (!props.activeTicket || !msg.attachments) return
  const loadedItems: TicketPreviewImageItem[] = []
  let targetIdx = 0

  for (const att of msg.attachments) {
    const entry = blobStore.getEntry(props.mode, props.activeTicket.id, att.id)
    if (entry?.status === 'loaded' && entry.url) {
      if (att.id === clickedId) {
        targetIdx = loadedItems.length
      }
      loadedItems.push({
        url: entry.url,
        name: att.file_name,
        size: att.size,
        width: att.width,
        height: att.height,
      })
    }
  }

  if (loadedItems.length === 0) return
  previewItems.value = loadedItems
  previewIndex.value = targetIdx
  previewVisible.value = true
}

const openPendingImagePreview = (clicked: PendingTicketImage) => {
  const list: TicketPreviewImageItem[] = imageDraft.items.value.map((item) => ({
    url: item.previewUrl,
    name: item.name,
    size: item.size,
  }))
  const idx = imageDraft.items.value.findIndex((item) => item.uid === clicked.uid)
  previewItems.value = list
  previewIndex.value = Math.max(0, idx)
  previewVisible.value = true
}

const triggerFilePicker = () => {
  if (props.submitting || props.closing || imageDraft.isFull.value) return
  fileInputRef.value?.click()
}

const handleFileInputChange = async (event: Event) => {
  const input = event.target as HTMLInputElement | null
  if (!input?.files || input.files.length === 0) return
  await imageDraft.addFiles(input.files)
  input.value = ''
  if (replyValidationError.value && imageDraft.count.value > 0) {
    replyValidationError.value = ''
  }
}

const handleComposerPaste = async (event: ClipboardEvent) => {
  if (props.submitting || props.closing) return
  const files = extractClipboardImageFiles(event.clipboardData)
  if (files.length === 0) return

  const plainText = event.clipboardData?.getData('text/plain') ?? ''
  // Only prevent default when pasting pure image(s), so pasted text/stack traces remain intact
  if (!plainText) {
    event.preventDefault()
  }
  await imageDraft.addFiles(files)
  if (replyValidationError.value && imageDraft.count.value > 0) {
    replyValidationError.value = ''
  }
}

const handleCompositionStart = () => {
  isComposing.value = true
}

const handleCompositionEnd = () => {
  isComposing.value = false
  lastCompositionEndAt = Date.now()
}

const handleComposerKeydown = (event: KeyboardEvent) => {
  if (event.key !== 'Enter') return
  if (event.shiftKey || event.ctrlKey || event.metaKey || event.altKey) return
  if (
    event.isComposing ||
    isComposing.value ||
    event.keyCode === 229 ||
    Date.now() - lastCompositionEndAt < 50
  ) {
    return
  }
  event.preventDefault()
  submitReply()
}

const submitReply = () => {
  if (
    !props.canAct ||
    props.detailLoading ||
    props.submitting ||
    props.closing ||
    !props.activeTicket ||
    props.activeTicket.status === 'closed'
  ) {
    return
  }

  const body = replyDraft.value
  const hasBody = body.trim().length > 0
  const files = imageDraft.getFiles()

  if (!hasBody && files.length === 0) {
    replyValidationError.value = t('tickets.validation.bodyOrImagesRequired')
    return
  }
  if (body.length > TICKET_LIMITS.bodyMax) {
    replyValidationError.value = t('tickets.validation.bodyTooLong', { max: TICKET_LIMITS.bodyMax })
    return
  }

  replyValidationError.value = ''
  emit('reply', { body: hasBody ? body : '', images: files })
}

const confirmCloseTicket = () => {
  if (
    !props.canAct ||
    props.detailLoading ||
    props.submitting ||
    props.closing ||
    !props.activeTicket ||
    props.activeTicket.status === 'closed'
  ) {
    return
  }
  confirmingClose.value = false
  emit('close-ticket')
}

const computeIsNearBottom = (el: HTMLElement): boolean => {
  return el.scrollHeight - el.scrollTop - el.clientHeight <= NEAR_BOTTOM_THRESHOLD_PX
}

const handleMessageListScroll = () => {
  const el = messageListRef.value
  if (!el) return
  const near = computeIsNearBottom(el)
  isNearBottom.value = near
  if (near) {
    hasUnreadBelow.value = false
  }
}

const scrollToBottom = async (force = false) => {
  await nextTick()
  const el = messageListRef.value
  if (!el) return
  if (force || isNearBottom.value) {
    el.scrollTop = el.scrollHeight
    isNearBottom.value = true
    hasUnreadBelow.value = false
  }
}

// Sync authenticated attachment blobs whenever active ticket or messages change
watch(
  [() => props.mode, () => props.activeTicket?.id ?? null, () => props.messages],
  ([mode, ticketId, messages]) => {
    const allAttachments: SupportTicketAttachment[] = []
    for (const msg of messages) {
      if (msg.attachments && msg.attachments.length > 0) {
        for (const att of msg.attachments) {
          allAttachments.push(att)
        }
      }
    }
    blobStore.syncAttachments(mode, ticketId, allAttachments)
  },
  { immediate: true }
)

// Reset composer & scroll state when switching tickets (NOT on 4s silent polling!)
watch(
  () => props.activeTicket?.id ?? null,
  (nextId, prevId) => {
    if (nextId !== prevId) {
      confirmingClose.value = false
      replyValidationError.value = ''
      replyDraft.value = ''
      imageDraft.clear()
      previewVisible.value = false
      previewItems.value = []
      isNearBottom.value = true
      hasUnreadBelow.value = false
      forceScrollNext = true
    }
  }
)

// Clear draft & pending images ONLY when parent confirms reply succeeded
watch(
  () => props.replySuccessToken,
  (nextVal, prevVal) => {
    if (nextVal !== prevVal && nextVal > 0) {
      replyDraft.value = ''
      replyValidationError.value = ''
      imageDraft.clear()
      forceScrollNext = true
      void scrollToBottom(true)
    }
  }
)

// Scroll behavior when messages update (initial load, new reply, or 4s silent poll)
watch(
  () => [props.activeTicket?.id ?? null, props.detailLoading, props.messages.length, props.messages[props.messages.length - 1]?.id ?? null],
  async ([ticketId, loading, len, lastId], [prevTicketId, prevLoading, prevLen, prevLastId]) => {
    if (!ticketId || loading) return

    const switchedOrLoaded =
      ticketId !== prevTicketId || (prevLoading && !loading)

    if (switchedOrLoaded || forceScrollNext) {
      forceScrollNext = false
      await scrollToBottom(true)
      return
    }

    const hasNewMessages =
      (typeof len === 'number' && typeof prevLen === 'number' && len > prevLen) ||
      (lastId !== null && lastId !== prevLastId)

    if (hasNewMessages) {
      const el = messageListRef.value
      const near = el ? computeIsNearBottom(el) : isNearBottom.value
      isNearBottom.value = near
      if (near) {
        await scrollToBottom(true)
      } else {
        hasUnreadBelow.value = true
      }
    }
  },
  { flush: 'post' }
)

// Inject AI-generated reply draft when admin clicks "AI Diagnose & Draft"
watch(
  () => props.aiDraftToken,
  (nextVal, prevVal) => {
    if (nextVal !== prevVal && nextVal > 0 && props.aiDraftText) {
      replyDraft.value = props.aiDraftText
      replyValidationError.value = ''
    }
  }
)

watch(replyDraft, () => {
  if (replyValidationError.value) {
    replyValidationError.value = ''
  }
})
</script>

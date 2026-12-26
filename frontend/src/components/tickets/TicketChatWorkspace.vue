<template>
  <section
    class="ticket-chat-workspace flex h-[calc(100dvh-132px)] min-h-[480px] flex-col overflow-hidden rounded-2xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] shadow-sm md:grid md:h-[calc(100dvh-116px)] md:min-h-[520px] md:grid-cols-[336px_minmax(0,1fr)] lg:grid-cols-[364px_minmax(0,1fr)]"
    data-testid="ticket-chat-workspace"
  >
    <!-- Left Pane: Ticket List (Full width on mobile when no ticket is open) -->
    <aside
      :class="[
        'min-h-0 flex-col border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] md:flex md:border-r',
        activeTicket ? 'hidden' : 'flex flex-1',
      ]"
      data-testid="ticket-list-pane"
    >
      <!-- Filter & action toolbar -->
      <div class="shrink-0 space-y-2.5 border-b border-[var(--app-border-subtle)] p-3">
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

          <AButton
            type="outline"
            class="shrink-0"
            :loading="listLoading"
            :title="t('common.refresh')"
            :aria-label="t('common.refresh')"
            :data-testid="mode === 'admin' ? 'admin-tickets-refresh-btn' : 'tickets-refresh-btn'"
            @click="$emit('refresh')"
          >
            <template #icon>
              <Icon name="refresh" size="sm" :class="listLoading ? 'animate-spin' : ''" />
            </template>
          </AButton>
        </div>

        <AButton
          v-if="mode === 'user'"
          type="primary"
          long
          data-testid="tickets-create-btn"
          @click="$emit('create')"
        >
          <template #icon>
            <Icon name="plus" size="sm" />
          </template>
          {{ t('tickets.createNew') }}
        </AButton>

        <AButton
          v-else
          type="outline"
          size="small"
          long
          data-testid="admin-tickets-ai-settings-btn"
          @click="$emit('open-ai-settings')"
        >
          <template #icon>
            <Bot :size="14" aria-hidden="true" />
          </template>
          {{ t('tickets.ai.settingsButton') }}
        </AButton>

        <AAlert
          v-if="listError"
          type="error"
          :show-icon="true"
          :data-testid="mode === 'admin' ? 'admin-tickets-list-error' : 'tickets-list-error'"
        >
          {{ listError }}
        </AAlert>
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
          <ASpin :tip="t('common.loading')" />
        </div>

        <div
          v-else-if="tickets.length === 0"
          class="flex h-full min-h-[220px] flex-col items-center justify-center px-4 text-center"
        >
          <AEmpty :description="mode === 'admin' ? t('tickets.adminEmpty') : t('tickets.empty')" />
          <AButton
            v-if="mode === 'user'"
            type="primary"
            size="small"
            class="mt-3"
            @click="$emit('create')"
          >
            {{ t('tickets.createNew') }}
          </AButton>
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
              'group flex w-full flex-col gap-1.5 rounded-xl border px-3 py-2.5 text-left transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[rgb(var(--primary-6))] disabled:cursor-not-allowed disabled:opacity-60',
              activeTicket?.id === row.id
                ? 'border-[rgba(var(--primary-6),0.36)] bg-[rgba(var(--primary-6),0.08)]'
                : 'border-transparent bg-transparent hover:border-[var(--app-border-subtle)] hover:bg-[var(--app-surface-subtle)]',
            ]"
            @click="$emit('select-ticket', row)"
          >
            <div class="flex items-center justify-between gap-2">
              <div class="flex min-w-0 items-center gap-1.5">
                <span class="shrink-0 font-mono text-xs text-[var(--app-text-muted)]">
                  #{{ row.id }}
                </span>
                <span
                  v-if="mode === 'admin'"
                  class="shrink-0 rounded bg-[var(--app-surface-subtle)] px-1.5 py-0.5 font-mono text-[11px] text-[var(--app-text-secondary)] ring-1 ring-[var(--app-border-subtle)]"
                  :data-testid="`admin-ticket-user-${row.id}`"
                >
                  #{{ row.user_id }}
                </span>
              </div>

              <div class="flex shrink-0 items-center gap-1">
                <ATag
                  v-if="mode === 'admin' && row.ai_triage?.needs_human"
                  color="orangered"
                  size="small"
                  class="shrink-0"
                  :data-testid="`admin-ticket-ai-human-${row.id}`"
                >
                  {{ t('tickets.ai.needsHuman') }}
                </ATag>
                <ATag
                  :color="statusTagColor(row.status)"
                  size="small"
                  class="shrink-0"
                  :data-testid="mode === 'admin' ? `admin-ticket-status-${row.id}` : `ticket-row-status-${row.id}`"
                >
                  {{ t(`tickets.status.${row.status}`) }}
                </ATag>
              </div>
            </div>

            <p
              class="line-clamp-2 break-words text-sm font-medium leading-snug text-[var(--app-text-primary)]"
              :data-testid="mode === 'admin' ? `admin-ticket-subject-${row.id}` : `ticket-row-subject-${row.id}`"
            >
              {{ row.subject }}
            </p>

            <div class="flex items-center justify-between gap-2 text-[11px] text-[var(--app-text-muted)]">
              <code
                v-if="row.request_id"
                class="min-w-0 max-w-[165px] truncate rounded bg-[var(--app-surface-subtle)] px-1.5 py-0.5 font-mono text-[11px] text-[var(--app-text-secondary)]"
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
        class="flex shrink-0 items-center justify-between gap-2 border-t border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] px-3 py-2 text-xs text-[var(--app-text-secondary)]"
        data-testid="tickets-pagination"
      >
        <span class="truncate tabular-nums text-[var(--app-text-muted)]">
          {{ t('tickets.totalCount', { total }) }}
        </span>
        <div class="flex shrink-0 items-center gap-1.5">
          <AButton
            type="outline"
            size="mini"
            :disabled="page <= 1 || listLoading"
            :aria-label="t('pagination.previous')"
            data-testid="tickets-page-prev"
            @click="$emit('update:page', page - 1)"
          >
            <ChevronLeft :size="14" aria-hidden="true" />
          </AButton>
          <span class="min-w-[44px] text-center tabular-nums">
            {{ page }} / {{ totalPages }}
          </span>
          <AButton
            type="outline"
            size="mini"
            :disabled="page >= totalPages || listLoading"
            :aria-label="t('pagination.next')"
            data-testid="tickets-page-next"
            @click="$emit('update:page', page + 1)"
          >
            <ChevronRight :size="14" aria-hidden="true" />
          </AButton>
        </div>
      </div>
    </aside>

    <!-- Right Pane: Inline Chat Conversation (Full width on mobile when a ticket is open) -->
    <main
      :class="[
        'min-h-0 min-w-0 flex-col bg-[var(--app-surface-card)] md:flex',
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
          class="flex h-12 w-12 items-center justify-center rounded-2xl bg-[rgba(var(--primary-6),0.09)] text-[rgb(var(--primary-6))]"
        >
          <MessageSquare :size="24" aria-hidden="true" />
        </div>
        <div class="max-w-sm space-y-1">
          <h2 class="text-base font-semibold text-[var(--app-text-primary)]">
            {{ t('tickets.selectPrompt') }}
          </h2>
          <p class="text-sm text-[var(--app-text-muted)]">
            {{ mode === 'admin' ? t('tickets.adminSelectPromptDesc') : t('tickets.selectPromptDesc') }}
          </p>
        </div>
        <AButton
          v-if="mode === 'user'"
          type="primary"
          size="small"
          class="mt-1"
          @click="$emit('create')"
        >
          <template #icon>
            <Icon name="plus" size="sm" />
          </template>
          {{ t('tickets.createNew') }}
        </AButton>
      </div>

      <!-- Active conversation -->
      <template v-else>
        <!-- Sticky Chat Header -->
        <header
          class="shrink-0 space-y-2 border-b border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] px-3 py-3 sm:px-4"
          data-testid="ticket-detail-meta"
        >
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="flex min-w-0 items-center gap-2">
              <AButton
                type="text"
                size="small"
                class="!px-1.5 md:!hidden"
                :disabled="submitting || closing"
                :aria-label="t('tickets.backToList')"
                data-testid="ticket-chat-back-btn"
                @click="$emit('back')"
              >
                <template #icon>
                  <ArrowLeft :size="16" aria-hidden="true" />
                </template>
                <span>{{ t('tickets.backToList') }}</span>
              </AButton>

              <span class="shrink-0 font-mono text-xs font-medium text-[var(--app-text-muted)]">
                {{ t('tickets.detailTitle', { id: activeTicket.id }) }}
              </span>

              <ATag
                :color="statusTagColor(activeTicket.status)"
                size="small"
                class="shrink-0"
                data-testid="ticket-detail-status"
              >
                {{ t(`tickets.status.${activeTicket.status}`) }}
              </ATag>
            </div>

            <!-- Close ticket controls -->
            <div
              v-if="canAct && !detailLoading && activeTicket.status !== 'closed'"
              class="flex flex-wrap items-center gap-1.5"
            >
              <template v-if="confirmingClose">
                <span class="text-xs text-[var(--app-text-muted)]">
                  {{ t('tickets.closeConfirmPrompt') }}
                </span>
                <AButton
                  type="primary"
                  status="danger"
                  size="mini"
                  :loading="closing"
                  :disabled="submitting"
                  data-testid="ticket-confirm-close-btn"
                  @click="confirmCloseTicket"
                >
                  {{ t('tickets.confirmClose') }}
                </AButton>
                <AButton
                  type="outline"
                  size="mini"
                  :disabled="closing"
                  data-testid="ticket-cancel-close-btn"
                  @click="confirmingClose = false"
                >
                  {{ t('common.cancel') }}
                </AButton>
              </template>
              <AButton
                v-else
                type="outline"
                status="danger"
                size="mini"
                :disabled="submitting || closing"
                data-testid="ticket-close-btn"
                @click="confirmingClose = true"
              >
                {{ t('tickets.closeTicket') }}
              </AButton>
            </div>
          </div>

          <h2
            class="break-words text-base font-semibold leading-snug text-[var(--app-text-primary)]"
            data-testid="ticket-detail-subject"
          >
            {{ activeTicket.subject }}
          </h2>

          <dl class="flex flex-wrap items-center gap-x-4 gap-y-1.5 text-xs text-[var(--app-text-muted)]">
            <div v-if="mode === 'admin'" class="flex items-center gap-1">
              <dt>{{ t('tickets.fields.userId') }}:</dt>
              <dd class="font-mono font-medium text-[var(--app-text-primary)]" data-testid="ticket-detail-user-id">
                #{{ activeTicket.user_id }}
              </dd>
            </div>

            <div class="flex items-center gap-1">
              <dt>{{ t('tickets.fields.createdAt') }}:</dt>
              <dd class="tabular-nums text-[var(--app-text-secondary)]">
                {{ formatDateTime(activeTicket.created_at) }}
              </dd>
            </div>

            <div class="flex items-center gap-1">
              <dt>{{ t('tickets.fields.updatedAt') }}:</dt>
              <dd class="tabular-nums text-[var(--app-text-secondary)]">
                {{ formatDateTime(activeTicket.updated_at) }}
              </dd>
            </div>

            <div v-if="activeTicket.request_id" class="flex min-w-0 items-center gap-1.5">
              <dt class="shrink-0">{{ t('tickets.fields.requestId') }}:</dt>
              <dd class="flex min-w-0 items-center gap-1">
                <code
                  class="max-w-[180px] truncate rounded bg-[var(--app-surface-subtle)] px-1.5 py-0.5 font-mono text-xs text-[var(--app-text-primary)] ring-1 ring-[var(--app-border-subtle)] sm:max-w-[260px]"
                  :title="activeTicket.request_id"
                  data-testid="ticket-detail-request-id"
                >{{ activeTicket.request_id }}</code>
                <AButton type="text" size="mini" class="shrink-0 !px-1" @click="copyRequestId">
                  {{ copied ? t('common.copied') : t('common.copy') }}
                </AButton>
              </dd>
            </div>
          </dl>

          <!-- Admin-only AI Triage Summary Strip -->
          <div
            v-if="mode === 'admin' && activeTicket.ai_triage"
            class="flex flex-wrap items-center gap-1.5 rounded-lg border border-violet-500/25 bg-violet-500/5 px-2.5 py-1.5 text-xs"
            data-testid="ticket-ai-triage-strip"
          >
            <span class="inline-flex items-center gap-1 font-medium text-violet-700 dark:text-violet-300">
              <Sparkles :size="12" aria-hidden="true" />
              {{ t('tickets.ai.triageBadge') }}
            </span>

            <ATag v-if="activeTicket.ai_triage.category" color="purple" size="small">
              {{ formatTriageLabel('categories', activeTicket.ai_triage.category) }}
            </ATag>

            <ATag v-if="activeTicket.ai_triage.root_cause" color="arcoblue" size="small">
              {{ formatTriageLabel('rootCauses', activeTicket.ai_triage.root_cause) }}
            </ATag>

            <ATag v-if="activeTicket.ai_triage.urgency" color="gray" size="small">
              {{ formatTriageLabel('urgencies', activeTicket.ai_triage.urgency) }}
            </ATag>

            <ATag
              :color="activeTicket.ai_triage.needs_human ? 'orangered' : 'green'"
              size="small"
            >
              {{ activeTicket.ai_triage.needs_human ? t('tickets.ai.needsHuman') : t('tickets.ai.selfService') }}
            </ATag>

            <span
              v-if="activeTicket.ai_triage.model"
              class="ml-auto max-w-[200px] truncate font-mono text-[11px] text-[var(--app-text-muted)]"
              :title="activeTicket.ai_triage.model"
            >
              {{ activeTicket.ai_triage.model }}
            </span>
          </div>
        </header>

        <!-- Error alert -->
        <div v-if="detailError" class="shrink-0 px-3 pt-3 sm:px-4">
          <AAlert type="error" :show-icon="true" data-testid="ticket-detail-error">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <span class="break-words">{{ detailError }}</span>
              <AButton
                v-if="canRetryReply"
                type="text"
                size="mini"
                status="danger"
                :loading="submitting"
                data-testid="ticket-reply-retry-btn"
                @click="submitReply"
              >
                {{ t('tickets.retrySend') }}
              </AButton>
            </div>
          </AAlert>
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
              <ASpin :tip="t('common.loading')" />
            </div>

            <div
              v-else-if="messages.length === 0"
              class="flex h-full min-h-[180px] items-center justify-center"
            >
              <AEmpty :description="t('tickets.noMessages')" />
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
                      ? 'rounded-full bg-violet-500/12 px-2 py-0.5 text-[11px] text-violet-700 dark:text-violet-300'
                      : 'text-[var(--app-text-secondary)]',
                  ]"
                >
                  <Bot v-if="msg.role === 'assistant'" :size="12" aria-hidden="true" />
                  {{ senderDisplayLabel(msg) }}
                </span>
                <time class="tabular-nums text-[var(--app-text-muted)]">
                  {{ formatDateTime(msg.created_at) }}
                </time>
                <button
                  v-if="mode === 'admin' && activeTicket.status !== 'closed' && (msg.role === 'staff' || msg.role === 'assistant')"
                  type="button"
                  class="text-[11px] text-[var(--app-text-muted)] hover:text-destructive"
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
                      ? 'rounded-2xl rounded-br-sm border-violet-500/30 bg-violet-500/8 dark:bg-violet-500/12'
                      : 'rounded-2xl rounded-bl-sm border-violet-500/30 bg-violet-500/8 dark:bg-violet-500/12'
                    : isSelfMessage(msg)
                      ? 'rounded-2xl rounded-br-sm border-[rgba(var(--primary-6),0.26)] bg-[rgba(var(--primary-6),0.09)]'
                      : 'rounded-2xl rounded-bl-sm border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)]',
                ]"
              >
                <!-- Pure plain-text rendering only (never v-html); preserves multiline error/stack indentation -->
                <p
                  v-if="msg.body"
                  class="whitespace-pre-wrap break-words text-sm leading-relaxed text-[var(--app-text-primary)] [overflow-wrap:anywhere] [tab-size:2]"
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
                      class="flex h-24 w-32 flex-col items-center justify-center gap-1.5 rounded-xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] p-2 text-center"
                      :data-testid="`ticket-attachment-error-${att.id}`"
                    >
                      <span class="text-[11px] text-[var(--app-text-muted)]">
                        {{ t('tickets.imageLoadFailed') }}
                      </span>
                      <AButton
                        type="outline"
                        size="mini"
                        :data-testid="`ticket-attachment-retry-${att.id}`"
                        @click="retryAttachment(att.id)"
                      >
                        {{ t('tickets.retryLoadImage') }}
                      </AButton>
                    </div>

                    <button
                      v-else-if="getAttachmentEntry(att.id)?.status === 'loaded' && getAttachmentEntry(att.id)?.url"
                      type="button"
                      class="group relative overflow-hidden rounded-xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] transition-transform hover:opacity-95 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[rgb(var(--primary-6))]"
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
                      class="flex h-24 w-28 items-center justify-center rounded-xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-card)]"
                      :aria-label="t('tickets.imageLoading')"
                      :data-testid="`ticket-attachment-loading-${att.id}`"
                    >
                      <ASpin :size="20" />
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
            <AButton
              type="primary"
              size="mini"
              shape="round"
              class="pointer-events-auto shadow-md"
              data-testid="ticket-scroll-to-bottom-btn"
              @click="scrollToBottom(true)"
            >
              <template #icon>
                <ArrowDown :size="13" aria-hidden="true" />
              </template>
              {{ t('tickets.jumpToLatest') }}
            </AButton>
          </div>
        </div>

        <!-- Fixed Bottom Composer -->
        <footer
          class="shrink-0 border-t border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] px-3 py-3 sm:px-4"
          data-testid="ticket-composer-bar"
        >
          <AAlert
            v-if="activeTicket.status === 'closed'"
            type="info"
            :show-icon="true"
            data-testid="ticket-closed-notice"
          >
            {{ t('tickets.closedReadOnly') }}
          </AAlert>

          <div
            v-else-if="canAct && !detailLoading"
            class="space-y-2.5"
            data-testid="ticket-reply-composer"
          >
            <p
              v-if="mode === 'user' && activeTicket.status === 'answered'"
              class="text-xs text-[var(--app-text-muted)]"
            >
              {{ t('tickets.replyReopensHint') }}
            </p>

            <!-- Admin Live Diagnostic Evidence Summary collected by AI -->
            <div
              v-if="mode === 'admin' && aiDiagnostics"
              class="space-y-1.5 rounded-xl border border-violet-500/25 bg-violet-500/5 px-3 py-2 text-xs"
              data-testid="ticket-ai-diagnostics-panel"
            >
              <div class="flex items-center justify-between gap-2">
                <span class="inline-flex items-center gap-1.5 font-medium text-violet-700 dark:text-violet-300">
                  <Sparkles :size="13" aria-hidden="true" />
                  {{ t('tickets.ai.diagPanelTitle') }}
                </span>
                <button
                  type="button"
                  class="text-[11px] text-[var(--app-text-muted)] hover:text-[var(--app-text-primary)]"
                  @click="$emit('dismiss-ai-diagnostics')"
                >
                  {{ t('tickets.ai.diagDismiss') }}
                </button>
              </div>

              <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-[11px] text-[var(--app-text-secondary)]">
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
                  class="font-medium text-amber-600 dark:text-amber-400"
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
              class="text-xs text-destructive"
              data-testid="ticket-reply-image-error"
            >
              {{ imageDraft.error.value }}
            </p>

            <!-- Composer textarea with Enter/Shift+Enter, IME guard, and image/error paste -->
            <div
              @keydown="handleComposerKeydown"
              @paste="handleComposerPaste"
              @compositionstart="handleCompositionStart"
              @compositionend="handleCompositionEnd"
            >
              <ATextarea
                v-model="replyDraft"
                :textarea-attrs="{
                  'aria-label': t('tickets.fields.body'),
                  enterkeyhint: 'send',
                }"
                :placeholder="mode === 'admin' ? t('tickets.adminReplyPlaceholder') : t('tickets.replyPlaceholder')"
                :max-length="TICKET_LIMITS.bodyMax"
                show-word-limit
                :auto-size="{ minRows: 2, maxRows: 6 }"
                :disabled="submitting || closing"
                data-testid="ticket-reply-input"
              />
            </div>

            <p
              v-if="replyValidationError"
              class="text-xs text-destructive"
              data-testid="ticket-reply-validation"
            >
              {{ replyValidationError }}
            </p>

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

                <AButton
                  type="outline"
                  size="small"
                  class="min-h-[34px] shrink-0"
                  :disabled="submitting || closing || imageDraft.isFull.value"
                  :aria-label="t('tickets.attachImagesAria', { max: TICKET_LIMITS.maxImages })"
                  data-testid="ticket-reply-upload-btn"
                  @click="triggerFilePicker"
                >
                  <template #icon>
                    <ImagePlus :size="15" aria-hidden="true" />
                  </template>
                  <span>{{ t('tickets.attachImages') }}</span>
                  <span
                    v-if="imageDraft.count.value > 0"
                    class="ml-1 tabular-nums text-[var(--app-text-muted)]"
                  >
                    ({{ imageDraft.count.value }}/{{ TICKET_LIMITS.maxImages }})
                  </span>
                </AButton>

                <span class="hidden truncate text-xs text-[var(--app-text-muted)] lg:inline">
                  {{ t('tickets.composerHint') }}
                </span>
              </div>

              <div class="flex flex-wrap items-center gap-2">
                <template v-if="mode === 'admin'">
                  <AButton
                    type="outline"
                    size="small"
                    class="min-h-[34px] shrink-0"
                    :loading="aiGenerating === 'draft'"
                    :disabled="submitting || closing || aiGenerating !== ''"
                    data-testid="ticket-ai-draft-btn"
                    @click="$emit('ai-reply', 'draft')"
                  >
                    <template #icon>
                      <Sparkles :size="14" aria-hidden="true" />
                    </template>
                    {{ t('tickets.ai.draftButton') }}
                  </AButton>

                  <AButton
                    type="outline"
                    size="small"
                    class="min-h-[34px] shrink-0"
                    :loading="aiGenerating === 'send'"
                    :disabled="submitting || closing || aiGenerating !== ''"
                    data-testid="ticket-ai-send-btn"
                    @click="$emit('ai-reply', 'send')"
                  >
                    <template #icon>
                      <Bot :size="14" aria-hidden="true" />
                    </template>
                    {{ t('tickets.ai.sendButton') }}
                  </AButton>
                </template>

                <AButton
                  type="primary"
                  size="small"
                  class="min-h-[34px] shrink-0 px-4"
                  :loading="submitting"
                  :disabled="closing || aiGenerating !== ''"
                  data-testid="ticket-reply-submit-btn"
                  @click="submitReply"
                >
                  <template #icon>
                    <Send :size="14" aria-hidden="true" />
                  </template>
                  {{ mode === 'admin' ? t('tickets.sendStaffReply') : t('tickets.sendReply') }}
                </AButton>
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
  ArrowDown,
  ArrowLeft,
  Bot,
  ChevronLeft,
  ChevronRight,
  ImagePlus,
  MessageSquare,
  Send,
  Sparkles,
} from '@lucide/vue'
import AAlert from '@arco-design/web-vue/es/alert'
import AButton from '@arco-design/web-vue/es/button'
import AEmpty from '@arco-design/web-vue/es/empty'
import ASpin from '@arco-design/web-vue/es/spin'
import ATag from '@arco-design/web-vue/es/tag'
import ATextarea from '@arco-design/web-vue/es/textarea'
import '@arco-design/web-vue/es/alert/style/css.js'
import '@arco-design/web-vue/es/button/style/css.js'
import '@arco-design/web-vue/es/empty/style/css.js'
import '@arco-design/web-vue/es/spin/style/css.js'
import '@arco-design/web-vue/es/tag/style/css.js'
import '@arco-design/web-vue/es/textarea/style/css.js'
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
import Select from '@/components/common/Select.vue'
import { Icon } from '@/components/icons'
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

const statusTagColor = (status: SupportTicketStatus) => {
  switch (status) {
    case 'open':
      return 'arcoblue'
    case 'answered':
      return 'green'
    case 'closed':
      return 'gray'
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

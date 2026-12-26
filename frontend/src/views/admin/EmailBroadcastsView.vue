<template>
  <AppLayout>
    <div class="space-y-6">
      <!-- Page Header -->
      <div class="space-y-3">
        <PageHeader
          :title="t('admin.emailBroadcasts.title')"
          :description="t('admin.emailBroadcasts.description')"
        >
          <template #actions>
            <router-link
              to="/admin/settings"
              data-testid="goto-email-settings-link"
              class="btn btn-secondary h-9 px-3 text-sm"
            >
              <UIcon name="i-kubai-settings" class="size-4" aria-hidden="true" />
              <span>{{ t('admin.emailBroadcasts.actions.emailSettings') }}</span>
            </router-link>
            <a
              :href="RESEND_DASHBOARD_BROADCASTS_URL"
              target="_blank"
              rel="noopener noreferrer"
              data-testid="open-resend-dashboard-link"
              class="btn btn-secondary h-9 px-3 text-sm"
            >
              <UIcon name="i-kubai-external-link" class="size-4" aria-hidden="true" />
              <span>{{ t('admin.emailBroadcasts.actions.openResendDashboard') }}</span>
            </a>
            <button
              type="button"
              class="btn btn-secondary h-9 w-9 p-0"
              :disabled="loadingConfig || loadingBroadcasts || loadingSegments"
              :title="t('admin.emailBroadcasts.actions.refresh')"
              data-testid="refresh-all-btn"
              @click="refreshAll"
            >
              <UIcon
                name="i-kubai-rotate-cw"
                class="size-4"
                :class="(loadingConfig || loadingBroadcasts || loadingSegments) ? 'animate-spin' : ''"
                aria-hidden="true"
              />
              <span class="sr-only">{{ t('admin.emailBroadcasts.actions.refresh') }}</span>
            </button>
          </template>
        </PageHeader>

        <!-- Broadcast Sender & Subdomain Isolation Readiness Strip -->
        <div
          v-if="config"
          data-testid="broadcast-readiness-strip"
          class="flex flex-wrap items-center gap-2.5 rounded-xl border border-border/80 bg-card px-4 py-3 text-xs"
        >
          <div class="flex items-center gap-1.5 text-foreground">
            <UIcon name="i-kubai-mail" class="size-3.5 text-primary" aria-hidden="true" />
            <span class="font-medium text-muted-foreground">
              {{ t('admin.emailBroadcasts.status.fromLabel') }}:
            </span>
            <span class="font-mono font-medium" data-testid="broadcast-from-display">
              {{ formattedBroadcastFrom || t('admin.emailBroadcasts.status.notConfigured') }}
            </span>
          </div>

          <template v-if="config.broadcast_reply_to">
            <span class="text-border">·</span>
            <div class="flex items-center gap-1.5 text-muted-foreground">
              <span>{{ t('admin.emailBroadcasts.status.replyToLabel') }}:</span>
              <span class="font-mono text-foreground">{{ config.broadcast_reply_to }}</span>
            </div>
          </template>

          <template v-if="config.marketing_unsubscribed_count !== undefined">
            <span class="text-border">·</span>
            <span
              data-testid="marketing-unsubscribed-badge"
              class="inline-flex items-center gap-1 rounded-full border border-border bg-muted/50 px-2.5 py-0.5 font-medium text-muted-foreground"
            >
              {{ t('admin.emailBroadcasts.status.unsubscribedBadge', { count: config.marketing_unsubscribed_count }) }}
            </span>
          </template>

          <template v-if="config.resend_configured">
            <span
              v-if="config.using_dedicated_broadcast_from"
              data-testid="dedicated-broadcast-domain-badge"
              class="ml-auto inline-flex items-center gap-1 rounded-full border border-emerald-500/30 bg-emerald-500/10 px-2.5 py-0.5 font-medium text-emerald-700 dark:text-emerald-300"
            >
              <UIcon name="i-kubai-shield-check" class="size-3.5" aria-hidden="true" />
              {{ t('admin.emailBroadcasts.status.dedicatedDomainBadge') }}
            </span>
            <span
              v-else
              data-testid="subdomain-isolation-tip-badge"
              :title="t('admin.emailBroadcasts.status.subdomainTipHint')"
              class="ml-auto inline-flex items-center gap-1 rounded-full border border-amber-500/30 bg-amber-500/10 px-2.5 py-0.5 font-medium text-amber-800 dark:text-amber-300"
            >
              <UIcon name="i-kubai-info" class="size-3.5" aria-hidden="true" />
              {{ t('admin.emailBroadcasts.status.subdomainTipBadge') }}
            </span>
          </template>
        </div>
      </div>

      <!-- Amber Setup Callout when Resend is not configured -->
      <div
        v-if="config && !config.resend_configured"
        data-testid="resend-not-configured-callout"
        class="flex flex-col gap-3 rounded-2xl border border-amber-500/35 bg-amber-500/10 px-5 py-4 text-sm text-amber-950 dark:text-amber-200 sm:flex-row sm:items-center sm:justify-between"
      >
        <div class="flex items-start gap-3">
          <UIcon name="i-kubai-triangle-alert" class="size-4.5 mt-0.5 shrink-0 text-amber-600 dark:text-amber-400" aria-hidden="true" />
          <div class="space-y-1">
            <p class="font-semibold">{{ t('admin.emailBroadcasts.alerts.notConfiguredTitle') }}</p>
            <p class="text-xs leading-5 opacity-90">
              {{ t('admin.emailBroadcasts.alerts.notConfiguredDesc') }}
            </p>
          </div>
        </div>
        <router-link
          to="/admin/settings"
          class="btn btn-primary btn-sm shrink-0 self-start sm:self-center"
        >
          {{ t('admin.emailBroadcasts.alerts.goToSettings') }}
        </router-link>
      </div>

      <!-- Full Access API Key Callout -->
      <div
        v-if="fullAccessKeyRequired"
        data-testid="resend-full-access-callout"
        class="flex flex-col gap-3 rounded-2xl border border-red-500/35 bg-red-500/10 px-5 py-4 text-sm text-red-950 dark:text-red-200 sm:flex-row sm:items-center sm:justify-between"
      >
        <div class="flex items-start gap-3">
          <UIcon name="i-kubai-key" class="size-4.5 mt-0.5 shrink-0 text-red-600 dark:text-red-400" aria-hidden="true" />
          <div class="space-y-1">
            <p class="font-semibold">{{ t('admin.emailBroadcasts.alerts.fullAccessTitle') }}</p>
            <p class="text-xs leading-5 opacity-90">
              {{ t('admin.emailBroadcasts.alerts.fullAccessDesc') }}
            </p>
          </div>
        </div>
        <div class="flex shrink-0 flex-wrap items-center gap-2 self-start sm:self-center">
          <a
            :href="RESEND_API_KEYS_URL"
            target="_blank"
            rel="noopener noreferrer"
            data-testid="full-access-api-keys-link"
            class="btn btn-secondary btn-sm"
          >
            <UIcon name="i-kubai-external-link" class="size-3.5" aria-hidden="true" />
            <span>{{ t('admin.emailBroadcasts.alerts.openResendApiKeys') }}</span>
          </a>
          <router-link to="/admin/settings" class="btn btn-primary btn-sm">
            {{ t('admin.emailBroadcasts.alerts.goToSettings') }}
          </router-link>
        </div>
      </div>

      <!-- Main Tabs -->
      <div class="border-b border-border">
        <nav class="-mb-px flex gap-6" role="tablist">
          <button
            type="button"
            role="tab"
            :aria-selected="activeTab === 'broadcasts'"
            data-testid="tab-broadcasts"
            class="inline-flex items-center gap-2 border-b-2 pb-3 text-sm font-medium transition-colors"
            :class="
              activeTab === 'broadcasts'
                ? 'border-primary text-primary'
                : 'border-transparent text-muted-foreground hover:border-border hover:text-foreground'
            "
            @click="activeTab = 'broadcasts'"
          >
            <UIcon name="i-kubai-arrow-up-right" class="size-4" aria-hidden="true" />
            <span>{{ t('admin.emailBroadcasts.tabs.broadcasts') }}</span>
            <span class="rounded-full bg-muted px-2 py-0.5 text-xs tabular-nums text-muted-foreground">
              {{ broadcasts.length }}
            </span>
          </button>

          <button
            type="button"
            role="tab"
            :aria-selected="activeTab === 'directBatch'"
            data-testid="tab-direct-batch"
            class="inline-flex items-center gap-2 border-b-2 pb-3 text-sm font-medium transition-colors"
            :class="
              activeTab === 'directBatch'
                ? 'border-primary text-primary'
                : 'border-transparent text-muted-foreground hover:border-border hover:text-foreground'
            "
            @click="switchToDirectBatchTab"
          >
            <UIcon name="i-kubai-zap" class="size-4" aria-hidden="true" />
            <span>{{ t('admin.emailBroadcasts.tabs.directBatch') }}</span>
            <span
              v-if="directBatchJob?.status === 'running'"
              class="inline-flex items-center gap-1 rounded-full bg-sky-500/15 px-2 py-0.5 text-[11px] font-medium text-sky-700 dark:text-sky-300"
            >
              <UIcon name="i-kubai-rotate-cw" class="size-2.5 animate-spin" aria-hidden="true" />
              {{ directBatchProgressPercent }}%
            </span>
            <span
              v-else-if="directBatchJobs.length > 0"
              class="rounded-full bg-muted px-2 py-0.5 text-xs tabular-nums text-muted-foreground"
            >
              {{ directBatchJobs.length }}
            </span>
          </button>

          <button
            type="button"
            role="tab"
            :aria-selected="activeTab === 'segments'"
            data-testid="tab-segments"
            class="inline-flex items-center gap-2 border-b-2 pb-3 text-sm font-medium transition-colors"
            :class="
              activeTab === 'segments'
                ? 'border-primary text-primary'
                : 'border-transparent text-muted-foreground hover:border-border hover:text-foreground'
            "
            @click="switchToSegmentsTab"
          >
            <UIcon name="i-kubai-users" class="size-4" aria-hidden="true" />
            <span>{{ t('admin.emailBroadcasts.tabs.segmentsSync') }}</span>
            <span class="rounded-full bg-muted px-2 py-0.5 text-xs tabular-nums text-muted-foreground">
              {{ segments.length }}
            </span>
          </button>
        </nav>
      </div>

      <!-- ==================== TAB 1: BROADCASTS ==================== -->
      <section v-if="activeTab === 'broadcasts'" class="space-y-4">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <p class="text-xs text-muted-foreground">
            {{ t('admin.emailBroadcasts.composer.complianceNote') }}
          </p>
          <div class="flex items-center gap-2">
            <button
              type="button"
              class="btn btn-primary h-9 px-3.5 text-sm"
              :disabled="config !== null && !config.resend_configured"
              data-testid="new-broadcast-btn"
              @click="openComposer"
            >
              <UIcon name="i-kubai-plus" class="size-4" aria-hidden="true" />
              <span>{{ t('admin.emailBroadcasts.actions.newBroadcast') }}</span>
            </button>
          </div>
        </div>

        <div class="overflow-hidden rounded-2xl border border-border/80 bg-card shadow-sm">
          <div v-if="loadingBroadcasts" class="space-y-3 p-6">
            <Skeleton class="h-10 w-full" />
            <Skeleton class="h-10 w-full" />
            <Skeleton class="h-10 w-full" />
          </div>

          <div
            v-else-if="broadcasts.length === 0"
            data-testid="broadcasts-empty-state"
            class="flex min-h-56 flex-col items-center justify-center px-6 py-12 text-center"
          >
            <UIcon name="i-kubai-mail" class="size-8 text-muted-foreground/50" aria-hidden="true" />
            <p class="mt-3 font-medium text-foreground">
              {{ t('admin.emailBroadcasts.table.emptyTitle') }}
            </p>
            <p class="mt-1 max-w-md text-sm text-muted-foreground">
              {{ t('admin.emailBroadcasts.table.emptyDesc') }}
            </p>
            <button
              type="button"
              class="btn btn-primary mt-4 h-9 px-4 text-sm"
              :disabled="config !== null && !config.resend_configured"
              @click="openComposer"
            >
              <UIcon name="i-kubai-plus" class="size-4" aria-hidden="true" />
              <span>{{ t('admin.emailBroadcasts.actions.newBroadcast') }}</span>
            </button>
          </div>

          <div v-else class="overflow-x-auto">
            <table data-testid="broadcasts-table" class="min-w-full divide-y divide-border text-sm">
              <thead class="bg-muted/40 text-left text-xs font-medium uppercase tracking-wider text-muted-foreground">
                <tr>
                  <th class="px-4 py-3">{{ t('admin.emailBroadcasts.table.name') }}</th>
                  <th class="px-4 py-3">{{ t('admin.emailBroadcasts.table.subject') }}</th>
                  <th class="px-4 py-3">{{ t('admin.emailBroadcasts.table.segment') }}</th>
                  <th class="px-4 py-3">{{ t('admin.emailBroadcasts.table.status') }}</th>
                  <th class="px-4 py-3">{{ t('admin.emailBroadcasts.table.time') }}</th>
                  <th class="px-4 py-3 text-right">{{ t('admin.emailBroadcasts.table.actions') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-border/70">
                <tr
                  v-for="item in broadcasts"
                  :key="item.id"
                  :data-testid="`broadcast-row-${item.id}`"
                  class="transition-colors hover:bg-muted/20"
                >
                  <td class="px-4 py-3.5 align-top">
                    <div class="font-medium text-foreground">
                      {{ item.name || t('admin.emailBroadcasts.table.untitled') }}
                    </div>
                    <div class="mt-0.5 font-mono text-xs text-muted-foreground">
                      {{ item.id }}
                    </div>
                  </td>
                  <td class="max-w-xs px-4 py-3.5 align-top">
                    <div class="truncate font-medium text-foreground" :title="item.subject">
                      {{ item.subject || '-' }}
                    </div>
                    <div
                      v-if="item.preview_text"
                      class="mt-0.5 truncate text-xs text-muted-foreground"
                      :title="item.preview_text"
                    >
                      {{ item.preview_text }}
                    </div>
                  </td>
                  <td class="px-4 py-3.5 align-top">
                    <span class="inline-flex items-center rounded-md bg-muted px-2 py-0.5 text-xs font-medium text-foreground">
                      {{ resolveSegmentName(item.segment_id) }}
                    </span>
                  </td>
                  <td class="px-4 py-3.5 align-top">
                    <span
                      class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium"
                      :class="broadcastStatusClass(item.status)"
                    >
                      {{ broadcastStatusLabel(item.status) }}
                    </span>
                  </td>
                  <td class="whitespace-nowrap px-4 py-3.5 align-top text-xs tabular-nums text-muted-foreground">
                    <div v-if="item.sent_at">
                      <span class="font-medium text-foreground">{{ t('admin.emailBroadcasts.table.sentAt') }}:</span>
                      {{ formatTimestamp(item.sent_at) }}
                    </div>
                    <div v-else-if="item.scheduled_at">
                      <span class="font-medium text-foreground">{{ t('admin.emailBroadcasts.table.scheduledAt') }}:</span>
                      {{ formatTimestamp(item.scheduled_at) }}
                    </div>
                    <div v-else>
                      <span class="font-medium text-foreground">{{ t('admin.emailBroadcasts.table.createdAt') }}:</span>
                      {{ formatTimestamp(item.created_at) }}
                    </div>
                  </td>
                  <td class="whitespace-nowrap px-4 py-3.5 text-right align-top">
                    <div class="inline-flex items-center justify-end gap-1.5">
                      <button
                        type="button"
                        class="btn btn-secondary btn-sm"
                        :data-testid="`view-broadcast-${item.id}`"
                        @click="openBroadcastDetail(item.id)"
                      >
                        <UIcon name="i-kubai-eye" class="size-3.5" aria-hidden="true" />
                        <span>{{ t('admin.emailBroadcasts.table.viewDetail') }}</span>
                      </button>

                      <template v-if="item.status === 'draft'">
                        <button
                          type="button"
                          class="btn btn-primary btn-sm"
                          :data-testid="`send-draft-${item.id}`"
                          @click="promptSendDraft(item)"
                        >
                          <UIcon name="i-kubai-arrow-up-right" class="size-3.5" aria-hidden="true" />
                          <span>{{ t('admin.emailBroadcasts.table.sendNow') }}</span>
                        </button>
                        <button
                          type="button"
                          class="btn btn-secondary btn-sm"
                          :data-testid="`schedule-draft-${item.id}`"
                          @click="openScheduleDraftDialog(item)"
                        >
                          <UIcon name="i-kubai-calendar" class="size-3.5" aria-hidden="true" />
                          <span>{{ t('admin.emailBroadcasts.table.schedule') }}</span>
                        </button>
                      </template>

                      <button
                        v-if="item.status === 'draft' || item.status === 'scheduled'"
                        type="button"
                        class="inline-flex items-center justify-center rounded-md p-1.5 text-muted-foreground transition-colors hover:bg-destructive/10 hover:text-destructive"
                        :title="t('admin.emailBroadcasts.table.delete')"
                        :data-testid="`delete-broadcast-${item.id}`"
                        @click="promptDeleteBroadcast(item)"
                      >
                        <UIcon name="i-kubai-trash" class="size-3.5" aria-hidden="true" />
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </section>

      <!-- ==================== TAB 2: DIRECT BATCH SEND (NO CONTACTS LIMIT) ==================== -->
      <section v-else-if="activeTab === 'directBatch'" data-testid="direct-batch-section" class="space-y-6">
        <!-- Zero-Contacts Info Banner -->
        <div class="flex items-start gap-3 rounded-2xl border border-emerald-500/30 bg-emerald-500/10 px-5 py-4 text-sm text-emerald-950 dark:text-emerald-200">
          <UIcon name="i-kubai-zap" class="size-4.5 mt-0.5 shrink-0 text-emerald-600 dark:text-emerald-400" aria-hidden="true" />
          <div class="space-y-1">
            <p class="font-semibold">{{ t('admin.emailBroadcasts.directBatch.bannerTitle') }}</p>
            <p class="text-xs leading-5 opacity-90">
              {{ t('admin.emailBroadcasts.directBatch.bannerDesc') }}
            </p>
          </div>
        </div>

        <!-- Live / Latest Direct Batch Job Progress Card -->
        <div
          v-if="directBatchJob"
          data-testid="direct-batch-progress-card"
          class="space-y-4 rounded-2xl border border-border/80 bg-card p-5 shadow-sm"
        >
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="flex flex-wrap items-center gap-2">
              <h3 class="text-base font-semibold text-foreground">
                {{ t('admin.emailBroadcasts.directBatch.progressTitle') }}
              </h3>
              <span
                data-testid="direct-batch-status-badge"
                class="inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-xs font-medium"
                :class="directBatchStatusBadgeClass(directBatchJob.status)"
              >
                <UIcon name="i-kubai-rotate-cw"
                  v-if="directBatchJob.status === 'running'"
                  
                  class="size-3 animate-spin"
                  aria-hidden="true"
                />
                <span>{{ directBatchStatusLabel(directBatchJob.status) }}</span>
              </span>
            </div>
            <div class="flex items-center gap-2">
              <button
                v-if="directBatchJob.status === 'running'"
                type="button"
                class="btn btn-secondary h-8 px-3 text-xs"
                data-testid="cancel-direct-batch-btn"
                :disabled="cancellingDirectBatch"
                @click="handleCancelDirectBatch"
              >
                {{
                  cancellingDirectBatch
                    ? t('admin.emailBroadcasts.directBatch.cancelling')
                    : t('admin.emailBroadcasts.directBatch.cancelButton')
                }}
              </button>
              <span class="font-mono text-xs text-muted-foreground">{{ directBatchJob.job_id }}</span>
            </div>
          </div>

          <div class="text-xs text-muted-foreground">
            <span class="font-medium text-foreground">{{ directBatchJob.name || directBatchJob.subject }}</span>
            <span class="mx-1.5">·</span>
            <span>{{ directBatchJob.subject }}</span>
          </div>

          <!-- Progress Bar -->
          <div class="space-y-1.5 rounded-xl border border-sky-500/25 bg-sky-500/5 p-3.5">
            <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
              <span class="font-medium text-sky-700 dark:text-sky-300" data-testid="direct-batch-progress-text">
                {{
                  t('admin.emailBroadcasts.sync.progressLabel', {
                    processed: directBatchJob.processed,
                    total: directBatchJob.total_matched,
                  })
                }}
                ·
                {{
                  t('admin.emailBroadcasts.directBatch.progressBatches', {
                    completed: directBatchJob.batches_completed,
                    total: directBatchJob.batches_total,
                  })
                }}
              </span>
              <span class="font-mono text-xs font-semibold text-foreground">{{ directBatchProgressPercent }}%</span>
            </div>
            <div class="h-2.5 w-full overflow-hidden rounded-full bg-muted">
              <div
                class="h-full rounded-full transition-all duration-300"
                :class="directBatchJob.status === 'failed' ? 'bg-destructive' : directBatchJob.status === 'completed' ? 'bg-emerald-500' : 'bg-sky-500'"
                :style="{ width: `${directBatchProgressPercent}%` }"
              />
            </div>
            <p v-if="directBatchJob.status === 'running'" class="text-[11px] text-muted-foreground">
              {{ t('admin.emailBroadcasts.directBatch.backgroundHint') }}
            </p>
          </div>

          <!-- Fatal Error Banner -->
          <div
            v-if="directBatchJob.status === 'failed' && directBatchJob.error_message"
            data-testid="direct-batch-error-banner"
            class="rounded-lg border border-destructive/30 bg-destructive/5 p-3 text-xs text-destructive"
          >
            {{ directBatchJob.error_message }}
          </div>

          <!-- Metrics -->
          <div class="grid grid-cols-2 gap-2.5 sm:grid-cols-3 lg:grid-cols-6">
            <div class="rounded-lg border border-border/70 bg-background p-2.5">
              <div class="text-[11px] text-muted-foreground">{{ t('admin.emailBroadcasts.directBatch.metrics.totalMatched') }}</div>
              <div class="mt-0.5 text-lg font-semibold tabular-nums text-foreground" data-testid="direct-metric-total">
                {{ directBatchJob.total_matched }}
              </div>
            </div>
            <div class="rounded-lg border border-border/70 bg-background p-2.5">
              <div class="text-[11px] text-muted-foreground">{{ t('admin.emailBroadcasts.directBatch.metrics.sent') }}</div>
              <div class="mt-0.5 text-lg font-semibold tabular-nums text-emerald-600 dark:text-emerald-400" data-testid="direct-metric-sent">
                {{ directBatchJob.sent }}
              </div>
            </div>
            <div class="rounded-lg border border-border/70 bg-background p-2.5">
              <div class="text-[11px] text-muted-foreground">{{ t('admin.emailBroadcasts.directBatch.metrics.failed') }}</div>
              <div
                class="mt-0.5 text-lg font-semibold tabular-nums"
                :class="directBatchJob.failed > 0 ? 'text-destructive' : 'text-muted-foreground'"
                data-testid="direct-metric-failed"
              >
                {{ directBatchJob.failed }}
              </div>
            </div>
            <div class="rounded-lg border border-border/70 bg-background p-2.5">
              <div class="text-[11px] text-muted-foreground">{{ t('admin.emailBroadcasts.directBatch.metrics.skippedUnsubscribed') }}</div>
              <div class="mt-0.5 text-lg font-semibold tabular-nums text-amber-600 dark:text-amber-400">
                {{ directBatchJob.skipped_unsubscribed }}
              </div>
            </div>
            <div class="rounded-lg border border-border/70 bg-background p-2.5">
              <div class="text-[11px] text-muted-foreground">{{ t('admin.emailBroadcasts.directBatch.metrics.skippedInvalid') }}</div>
              <div class="mt-0.5 text-lg font-semibold tabular-nums text-muted-foreground">
                {{ directBatchJob.skipped_invalid }}
              </div>
            </div>
            <div class="rounded-lg border border-border/70 bg-background p-2.5">
              <div class="text-[11px] text-muted-foreground">{{ t('admin.emailBroadcasts.directBatch.metrics.batches') }}</div>
              <div class="mt-0.5 text-lg font-semibold tabular-nums text-sky-600 dark:text-sky-400">
                {{ directBatchJob.batches_completed }} / {{ directBatchJob.batches_total }}
              </div>
            </div>
          </div>

          <div
            v-if="directBatchJob.errors && directBatchJob.errors.length > 0"
            class="rounded-lg border border-destructive/30 bg-destructive/5 p-3 text-xs text-destructive"
          >
            <p class="font-medium">{{ t('admin.emailBroadcasts.directBatch.errorsTitle') }}</p>
            <ul class="mt-1 list-disc space-y-0.5 pl-4 font-mono">
              <li v-for="(errMsg, idx) in directBatchJob.errors" :key="idx">{{ errMsg }}</li>
            </ul>
          </div>
        </div>

        <!-- Step 1: Audience Filter + Preview -->
        <div class="rounded-2xl border border-border/80 bg-card shadow-sm">
          <div class="border-b border-border/70 px-5 py-4">
            <h3 class="text-base font-semibold text-foreground">
              {{ t('admin.emailBroadcasts.directBatch.audienceTitle') }}
            </h3>
            <p class="mt-1 text-xs text-muted-foreground">
              {{ t('admin.emailBroadcasts.directBatch.audienceDesc') }}
            </p>
          </div>
          <div class="space-y-4 p-5">
            <div class="grid grid-cols-1 gap-4 md:grid-cols-3">
              <div>
                <label class="mb-1.5 block text-sm font-medium text-foreground">
                  {{ t('admin.emailBroadcasts.sync.audienceFilterLabel') }}
                </label>
                <select
                  v-model="directForm.audienceFilter"
                  data-testid="direct-audience-filter-select"
                  class="input"
                  @change="handleDirectAudienceFilterChange"
                >
                  <option value="all_active">{{ t('admin.emailBroadcasts.sync.filters.all_active') }}</option>
                  <option value="positive_balance">{{ t('admin.emailBroadcasts.sync.filters.positive_balance') }}</option>
                  <option value="group">{{ t('admin.emailBroadcasts.sync.filters.group') }}</option>
                  <option value="recent_active">{{ t('admin.emailBroadcasts.sync.filters.recent_active') }}</option>
                </select>
              </div>

              <div v-if="directForm.audienceFilter === 'group'">
                <label class="mb-1.5 block text-sm font-medium text-foreground">
                  {{ t('admin.emailBroadcasts.sync.groupLabel') }}
                </label>
                <select
                  v-model.number="directForm.groupId"
                  data-testid="direct-group-select"
                  class="input"
                  :disabled="loadingGroups"
                >
                  <option :value="0">{{ t('admin.emailBroadcasts.sync.groupPlaceholder') }}</option>
                  <option v-for="group in groups" :key="group.id" :value="group.id">
                    {{ group.name }} (#{{ group.id }})
                  </option>
                </select>
              </div>

              <div v-else-if="directForm.audienceFilter === 'recent_active'">
                <label class="mb-1.5 block text-sm font-medium text-foreground">
                  {{ t('admin.emailBroadcasts.sync.daysLabel') }}
                </label>
                <div class="flex items-center gap-2">
                  <input
                    v-model.number="directForm.days"
                    type="number"
                    min="1"
                    max="365"
                    data-testid="direct-days-input"
                    class="input w-24"
                  />
                  <span class="text-xs text-muted-foreground">{{ t('admin.emailBroadcasts.sync.daysUnit') }}</span>
                </div>
              </div>

              <div>
                <label class="mb-1.5 block text-sm font-medium text-foreground">
                  {{ t('admin.emailBroadcasts.directBatch.limitLabel') }}
                </label>
                <input
                  v-model.number="directForm.limit"
                  type="number"
                  min="1"
                  max="50000"
                  data-testid="direct-limit-input"
                  class="input"
                />
                <p class="mt-1 text-xs text-muted-foreground">
                  {{ t('admin.emailBroadcasts.directBatch.limitHint') }}
                </p>
              </div>
            </div>

            <div class="flex flex-wrap items-center gap-2.5">
              <button
                type="button"
                class="btn btn-secondary h-9 px-3.5 text-sm"
                data-testid="preview-direct-batch-btn"
                :disabled="previewingDirectBatch"
                @click="handlePreviewDirectBatch"
              >
                <UIcon name="i-kubai-eye" class="size-4" aria-hidden="true" />
                <span>
                  {{
                    previewingDirectBatch
                      ? t('admin.emailBroadcasts.directBatch.previewing')
                      : t('admin.emailBroadcasts.directBatch.previewButton')
                  }}
                </span>
              </button>
            </div>

            <div
              v-if="directBatchPreview"
              data-testid="direct-batch-preview-result"
              class="space-y-3 rounded-xl border border-border bg-muted/30 p-4"
            >
              <div class="flex flex-wrap items-center justify-between gap-2">
                <p class="text-sm font-semibold text-foreground">
                  {{
                    t('admin.emailBroadcasts.directBatch.previewSummary', {
                      eligible: directBatchPreview.eligible_recipients,
                      batches: directBatchPreview.batch_count,
                      batchSize: directBatchPreview.batch_size,
                    })
                  }}
                </p>
                <div class="flex flex-wrap items-center gap-2 text-xs">
                  <span class="rounded-full border border-amber-500/30 bg-amber-500/10 px-2.5 py-0.5 font-medium text-amber-800 dark:text-amber-300">
                    {{ t('admin.emailBroadcasts.directBatch.previewSkippedUnsub', { count: directBatchPreview.skipped_unsubscribed }) }}
                  </span>
                  <span
                    v-if="directBatchPreview.skipped_invalid > 0"
                    class="rounded-full border border-border bg-background px-2.5 py-0.5 text-muted-foreground"
                  >
                    {{ t('admin.emailBroadcasts.directBatch.previewSkippedInvalid', { count: directBatchPreview.skipped_invalid }) }}
                  </span>
                </div>
              </div>

              <div v-if="directBatchPreview.sample_emails.length > 0" class="space-y-1">
                <p class="text-xs font-medium text-muted-foreground">
                  {{ t('admin.emailBroadcasts.sync.previewSampleLabel') }}
                </p>
                <div class="flex flex-wrap gap-1.5">
                  <span
                    v-for="sample in directBatchPreview.sample_emails"
                    :key="sample"
                    class="rounded-md border border-border bg-background px-2 py-0.5 font-mono text-xs text-foreground"
                  >
                    {{ sample }}
                  </span>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Step 2: Direct Batch Email Composer -->
        <div class="rounded-2xl border border-border/80 bg-card shadow-sm">
          <div class="border-b border-border/70 px-5 py-4">
            <h3 class="text-base font-semibold text-foreground">
              {{ t('admin.emailBroadcasts.directBatch.composerTitle') }}
            </h3>
            <p class="mt-1 text-xs text-muted-foreground">
              {{ t('admin.emailBroadcasts.directBatch.composerDesc') }}
            </p>
          </div>
          <div class="space-y-5 p-5">
            <!-- Quick Starter Templates -->
            <div class="space-y-2">
              <label class="block text-xs font-semibold uppercase tracking-wide text-muted-foreground">
                {{ t('admin.emailBroadcasts.composer.starterTemplates') }}
              </label>
              <div class="flex flex-wrap gap-2">
                <button
                  v-for="tpl in starterTemplates"
                  :key="tpl.id"
                  type="button"
                  :data-testid="`direct-template-btn-${tpl.id}`"
                  class="inline-flex items-center gap-1.5 rounded-lg border border-border bg-muted/40 px-3 py-1.5 text-xs font-medium text-foreground transition-colors hover:border-primary/50 hover:bg-primary/5 hover:text-primary"
                  @click="applyDirectStarterTemplate(tpl)"
                >
                  <UIcon name="i-kubai-sparkles" class="size-3.5" aria-hidden="true" />
                  <span>{{ starterTemplateLabel(tpl.id) }}</span>
                </button>
              </div>
            </div>

            <div class="grid grid-cols-1 gap-4 md:grid-cols-3">
              <div>
                <label class="mb-1.5 block text-sm font-medium text-foreground">
                  {{ t('admin.emailBroadcasts.composer.nameLabel') }}
                </label>
                <input
                  v-model="directForm.name"
                  type="text"
                  data-testid="direct-name-input"
                  class="input"
                  :placeholder="t('admin.emailBroadcasts.composer.namePlaceholder')"
                />
              </div>
              <div>
                <label class="mb-1.5 block text-sm font-medium text-foreground">
                  {{ t('admin.emailBroadcasts.composer.subjectLabel') }} *
                </label>
                <input
                  v-model="directForm.subject"
                  type="text"
                  data-testid="direct-subject-input"
                  class="input"
                  :placeholder="t('admin.emailBroadcasts.composer.subjectPlaceholder')"
                />
              </div>
              <div>
                <label class="mb-1.5 block text-sm font-medium text-foreground">
                  {{ t('admin.emailBroadcasts.composer.previewTextLabel') }}
                </label>
                <input
                  v-model="directForm.preview_text"
                  type="text"
                  data-testid="direct-preview-text-input"
                  class="input"
                  :placeholder="t('admin.emailBroadcasts.composer.previewTextPlaceholder')"
                />
              </div>
            </div>

            <!-- Optional Sender Overrides -->
            <div class="rounded-xl border border-border/80 bg-muted/20 p-3.5">
              <button
                type="button"
                class="flex w-full items-center justify-between text-left text-xs font-semibold text-foreground"
                @click="showDirectSenderOverrides = !showDirectSenderOverrides"
              >
                <span>{{ t('admin.emailBroadcasts.composer.senderOverridesToggle') }}</span>
                <UIcon name="i-kubai-chevron-down"
                  
                  class="size-4 transition-transform"
                  :class="showDirectSenderOverrides ? 'rotate-180' : ''"
                  aria-hidden="true"
                />
              </button>
              <div v-if="showDirectSenderOverrides" class="mt-3 grid grid-cols-1 gap-3 md:grid-cols-3">
                <div>
                  <label class="mb-1 block text-xs font-medium text-muted-foreground">
                    {{ t('admin.emailBroadcasts.composer.fromEmailLabel') }}
                  </label>
                  <input
                    v-model="directForm.from_email"
                    type="email"
                    class="input text-xs"
                    :placeholder="config?.broadcast_from_email || ''"
                  />
                </div>
                <div>
                  <label class="mb-1 block text-xs font-medium text-muted-foreground">
                    {{ t('admin.emailBroadcasts.composer.fromNameLabel') }}
                  </label>
                  <input
                    v-model="directForm.from_name"
                    type="text"
                    class="input text-xs"
                    :placeholder="config?.broadcast_from_name || ''"
                  />
                </div>
                <div>
                  <label class="mb-1 block text-xs font-medium text-muted-foreground">
                    {{ t('admin.emailBroadcasts.composer.replyToLabel') }}
                  </label>
                  <input
                    v-model="directForm.reply_to"
                    type="email"
                    class="input text-xs"
                    :placeholder="config?.broadcast_reply_to || ''"
                  />
                </div>
              </div>
            </div>

            <!-- HTML Editor + Sandboxed Live Preview -->
            <div class="space-y-2.5">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <label class="text-sm font-medium text-foreground">
                  {{ t('admin.emailBroadcasts.composer.htmlContentLabel') }} *
                </label>
                <div class="flex flex-wrap items-center gap-2">
                  <span class="text-xs text-muted-foreground">
                    {{ t('admin.emailBroadcasts.composer.mergeTagsLabel') }}:
                  </span>
                  <button
                    type="button"
                    class="rounded-md border border-border bg-muted/50 px-2 py-0.5 font-mono text-[11px] text-foreground transition-colors hover:border-primary hover:text-primary"
                    @click="insertDirectMergeTag(MERGE_TAG_FIRST_NAME)"
                  >
                    {{ MERGE_TAG_FIRST_NAME }}
                  </button>
                  <button
                    type="button"
                    class="rounded-md border border-border bg-muted/50 px-2 py-0.5 font-mono text-[11px] text-foreground transition-colors hover:border-primary hover:text-primary"
                    @click="insertDirectMergeTag(MERGE_TAG_UNSUBSCRIBE_URL)"
                  >
                    {{ MERGE_TAG_UNSUBSCRIBE_URL }}
                  </button>
                  <div class="inline-flex rounded-lg border border-border bg-muted/40 p-0.5 text-xs">
                    <button
                      type="button"
                      class="rounded-md px-2 py-0.5 font-medium"
                      :class="directViewMode === 'split' ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground'"
                      @click="directViewMode = 'split'"
                    >
                      {{ t('admin.emailBroadcasts.composer.viewSplit') }}
                    </button>
                    <button
                      type="button"
                      class="rounded-md px-2 py-0.5 font-medium"
                      :class="directViewMode === 'html' ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground'"
                      @click="directViewMode = 'html'"
                    >
                      {{ t('admin.emailBroadcasts.composer.viewHtml') }}
                    </button>
                    <button
                      type="button"
                      class="rounded-md px-2 py-0.5 font-medium"
                      :class="directViewMode === 'preview' ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground'"
                      @click="directViewMode = 'preview'"
                    >
                      {{ t('admin.emailBroadcasts.composer.viewPreview') }}
                    </button>
                  </div>
                </div>
              </div>

              <div
                class="grid gap-4"
                :class="directViewMode === 'split' ? 'grid-cols-1 lg:grid-cols-2' : 'grid-cols-1'"
              >
                <div v-show="directViewMode !== 'preview'">
                  <textarea
                    ref="directHtmlTextareaRef"
                    v-model="directForm.html"
                    rows="14"
                    data-testid="direct-html-textarea"
                    class="input h-[340px] resize-y font-mono text-xs leading-5"
                    :placeholder="t('admin.emailBroadcasts.composer.htmlPlaceholder')"
                  />
                </div>
                <div
                  v-show="directViewMode !== 'html'"
                  class="flex h-[340px] flex-col overflow-hidden rounded-xl border border-border bg-white"
                >
                  <div class="flex items-center justify-between border-b border-border bg-muted/40 px-3 py-1.5 text-xs font-medium text-muted-foreground">
                    <span>{{ t('admin.emailBroadcasts.composer.previewHeading') }}</span>
                    <span class="truncate pl-2 font-normal">{{ directForm.subject }}</span>
                  </div>
                  <iframe
                    data-testid="direct-preview-iframe"
                    sandbox=""
                    :srcdoc="directPreviewHtml"
                    :title="t('admin.emailBroadcasts.composer.previewHeading')"
                    class="h-full w-full flex-1 border-0 bg-white"
                  />
                </div>
              </div>
            </div>

            <!-- Inline Test Send + Launch Direct Batch -->
            <div class="flex flex-col gap-3 rounded-xl border border-border/80 bg-muted/20 p-3.5 lg:flex-row lg:items-end lg:justify-between">
              <div class="flex flex-1 flex-col gap-2 sm:flex-row sm:items-end">
                <div class="flex-1">
                  <label class="mb-1 block text-xs font-medium text-foreground">
                    {{ t('admin.emailBroadcasts.composer.testPreviewLabel') }}
                  </label>
                  <input
                    v-model="directTestEmail"
                    type="email"
                    data-testid="direct-test-email-input"
                    class="input text-sm"
                    :placeholder="t('admin.emailBroadcasts.composer.testPreviewPlaceholder')"
                  />
                </div>
                <button
                  type="button"
                  class="btn btn-secondary h-9 shrink-0 px-3.5 text-sm"
                  data-testid="direct-send-test-btn"
                  :disabled="sendingDirectTest || !directTestEmail.trim()"
                  @click="handleSendDirectTestPreview"
                >
                  <UIcon name="i-kubai-mail" class="size-3.5" aria-hidden="true" />
                  <span>
                    {{
                      sendingDirectTest
                        ? t('admin.emailBroadcasts.composer.sendingTest')
                        : t('admin.emailBroadcasts.composer.sendTestPreview')
                    }}
                  </span>
                </button>
              </div>

              <button
                type="button"
                class="btn btn-primary h-9 shrink-0 px-5 text-sm"
                data-testid="launch-direct-batch-btn"
                :disabled="
                  launchingDirectBatch ||
                  directBatchJob?.status === 'running' ||
                  (config !== null && !config.resend_configured)
                "
                @click="promptConfirmDirectBatch"
              >
                <UIcon name="i-kubai-zap" class="size-4" aria-hidden="true" />
                <span>
                  {{
                    launchingDirectBatch
                      ? t('admin.emailBroadcasts.directBatch.launching')
                      : t('admin.emailBroadcasts.directBatch.launchButton')
                  }}
                </span>
              </button>
            </div>
          </div>
        </div>

        <!-- Recent Direct Batch Runs Table -->
        <div class="overflow-hidden rounded-2xl border border-border/80 bg-card shadow-sm">
          <div class="border-b border-border/70 px-5 py-4">
            <h3 class="text-base font-semibold text-foreground">
              {{ t('admin.emailBroadcasts.directBatch.historyTitle') }}
            </h3>
          </div>
          <div
            v-if="directBatchJobs.length === 0"
            class="px-5 py-8 text-center text-xs text-muted-foreground"
          >
            {{ t('admin.emailBroadcasts.directBatch.historyEmpty') }}
          </div>
          <div v-else class="overflow-x-auto">
            <table class="min-w-full divide-y divide-border text-sm">
              <thead class="bg-muted/40 text-left text-xs font-medium uppercase tracking-wider text-muted-foreground">
                <tr>
                  <th class="px-4 py-3">{{ t('admin.emailBroadcasts.directBatch.historyColumns.campaign') }}</th>
                  <th class="px-4 py-3">{{ t('admin.emailBroadcasts.directBatch.historyColumns.audience') }}</th>
                  <th class="px-4 py-3">{{ t('admin.emailBroadcasts.directBatch.historyColumns.progress') }}</th>
                  <th class="px-4 py-3">{{ t('admin.emailBroadcasts.directBatch.historyColumns.status') }}</th>
                  <th class="px-4 py-3">{{ t('admin.emailBroadcasts.directBatch.historyColumns.startedAt') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-border/70">
                <tr v-for="job in directBatchJobs" :key="job.job_id" class="hover:bg-muted/20">
                  <td class="px-4 py-3 align-top">
                    <div class="font-medium text-foreground">{{ job.name || job.subject }}</div>
                    <div class="mt-0.5 text-xs text-muted-foreground">{{ job.subject }}</div>
                  </td>
                  <td class="px-4 py-3 align-top text-xs text-muted-foreground">
                    {{ audienceFilterLabel(job.audience_filter) }}
                  </td>
                  <td class="whitespace-nowrap px-4 py-3 align-top text-xs tabular-nums">
                    <span class="font-semibold text-emerald-600 dark:text-emerald-400">{{ job.sent }}</span>
                    <span class="text-muted-foreground"> / {{ job.total_matched }}</span>
                    <span v-if="job.failed > 0" class="ml-1.5 text-destructive">({{ job.failed }} err)</span>
                  </td>
                  <td class="px-4 py-3 align-top">
                    <span
                      class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium"
                      :class="directBatchStatusBadgeClass(job.status)"
                    >
                      {{ directBatchStatusLabel(job.status) }}
                    </span>
                  </td>
                  <td class="whitespace-nowrap px-4 py-3 align-top text-xs tabular-nums text-muted-foreground">
                    {{ formatTimestamp(job.started_at) }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </section>

      <!-- ==================== TAB 3: SEGMENTS & CUSTOMER SYNC ==================== -->
      <section v-else class="grid grid-cols-1 gap-6 xl:grid-cols-12">
        <!-- Segments Panel -->
        <div class="rounded-2xl border border-border/80 bg-card shadow-sm xl:col-span-5">
          <div class="border-b border-border/70 px-5 py-4">
            <h3 class="text-base font-semibold text-foreground">
              {{ t('admin.emailBroadcasts.segments.title') }}
            </h3>
            <p class="mt-1 text-xs text-muted-foreground">
              {{ t('admin.emailBroadcasts.segments.description') }}
            </p>
          </div>

          <div class="space-y-4 p-5">
            <!-- Create Segment Form -->
            <form class="flex items-center gap-2" @submit.prevent="handleCreateSegment">
              <input
                v-model="newSegmentName"
                type="text"
                class="input flex-1"
                data-testid="create-segment-input"
                :placeholder="t('admin.emailBroadcasts.segments.createPlaceholder')"
                :disabled="creatingSegment || (config !== null && !config.resend_configured)"
              />
              <button
                type="submit"
                class="btn btn-primary h-9 shrink-0 px-3.5 text-sm"
                data-testid="create-segment-btn"
                :disabled="creatingSegment || !newSegmentName.trim() || (config !== null && !config.resend_configured)"
              >
                <UIcon name="i-kubai-plus" class="size-4" aria-hidden="true" />
                <span>{{ t('admin.emailBroadcasts.segments.createButton') }}</span>
              </button>
            </form>

            <!-- Segments List -->
            <div v-if="loadingSegments" class="space-y-2.5">
              <Skeleton class="h-14 w-full" />
              <Skeleton class="h-14 w-full" />
            </div>

            <div
              v-else-if="segments.length === 0"
              data-testid="segments-empty-state"
              class="rounded-xl border border-dashed border-border bg-muted/20 px-4 py-8 text-center"
            >
              <p class="text-sm font-medium text-foreground">
                {{ t('admin.emailBroadcasts.segments.emptyTitle') }}
              </p>
              <p class="mt-1 text-xs text-muted-foreground">
                {{ t('admin.emailBroadcasts.segments.emptyDesc') }}
              </p>
            </div>

            <ul v-else data-testid="segments-list" class="divide-y divide-border/70 rounded-xl border border-border/70">
              <li
                v-for="segment in segments"
                :key="segment.id"
                :data-testid="`segment-item-${segment.id}`"
                class="flex items-center justify-between gap-3 px-3.5 py-3"
              >
                <div class="min-w-0">
                  <div class="truncate text-sm font-medium text-foreground">
                    {{ segment.name }}
                  </div>
                  <div class="mt-0.5 flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                    <span class="font-mono">{{ segment.id }}</span>
                    <button
                      type="button"
                      class="inline-flex items-center gap-1 text-primary hover:underline"
                      :data-testid="`copy-segment-id-${segment.id}`"
                      @click="copySegmentId(segment.id)"
                    >
                      <UIcon name="i-kubai-copy" class="size-3" aria-hidden="true" />
                      <span>
                        {{ copiedSegmentId === segment.id
                          ? t('admin.emailBroadcasts.segments.copiedId')
                          : t('admin.emailBroadcasts.segments.copyId') }}
                      </span>
                    </button>
                  </div>
                  <div v-if="segment.created_at" class="mt-0.5 text-[11px] tabular-nums text-muted-foreground">
                    {{ t('admin.emailBroadcasts.segments.createdAt') }}: {{ formatTimestamp(segment.created_at) }}
                  </div>
                </div>
                <button
                  type="button"
                  class="inline-flex shrink-0 items-center justify-center rounded-md p-1.5 text-muted-foreground transition-colors hover:bg-destructive/10 hover:text-destructive"
                  :title="t('admin.emailBroadcasts.segments.delete')"
                  :data-testid="`delete-segment-${segment.id}`"
                  @click="promptDeleteSegment(segment)"
                >
                  <UIcon name="i-kubai-trash" class="size-3.5" aria-hidden="true" />
                </button>
              </li>
            </ul>
          </div>
        </div>

        <!-- Customer Sync Card -->
        <div
          data-testid="customer-sync-card"
          class="rounded-2xl border border-border/80 bg-card shadow-sm xl:col-span-7"
        >
          <div class="border-b border-border/70 px-5 py-4">
            <h3 class="text-base font-semibold text-foreground">
              {{ t('admin.emailBroadcasts.sync.title') }}
            </h3>
            <p class="mt-1 text-xs text-muted-foreground">
              {{ t('admin.emailBroadcasts.sync.description') }}
            </p>
          </div>

          <div class="space-y-5 p-5">
            <!-- Target Segment Mode -->
            <div class="space-y-2.5">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <label class="text-sm font-medium text-foreground">
                  {{ t('admin.emailBroadcasts.sync.targetSegmentLabel') }}
                </label>
                <div class="inline-flex rounded-lg border border-border bg-muted/40 p-0.5 text-xs">
                  <button
                    type="button"
                    data-testid="sync-mode-existing-btn"
                    class="rounded-md px-2.5 py-1 font-medium transition-colors"
                    :class="!syncForm.createNewSegment ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground'"
                    @click="syncForm.createNewSegment = false"
                  >
                    {{ t('admin.emailBroadcasts.sync.modeExisting') }}
                  </button>
                  <button
                    type="button"
                    data-testid="sync-create-new-toggle"
                    class="rounded-md px-2.5 py-1 font-medium transition-colors"
                    :class="syncForm.createNewSegment ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground'"
                    @click="syncForm.createNewSegment = true"
                  >
                    {{ t('admin.emailBroadcasts.sync.modeCreateNew') }}
                  </button>
                </div>
              </div>

              <select
                v-if="!syncForm.createNewSegment"
                v-model="syncForm.segmentId"
                data-testid="sync-segment-select"
                class="input"
              >
                <option value="">{{ t('admin.emailBroadcasts.composer.segmentPlaceholder') }}</option>
                <option v-for="seg in segments" :key="seg.id" :value="seg.id">
                  {{ seg.name }} ({{ seg.id }})
                </option>
              </select>

              <input
                v-else
                v-model="syncForm.createSegmentName"
                type="text"
                data-testid="sync-new-segment-name-input"
                class="input"
                :placeholder="t('admin.emailBroadcasts.sync.newSegmentNamePlaceholder')"
              />
            </div>

            <!-- Audience Filter -->
            <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
              <div>
                <label class="mb-1.5 block text-sm font-medium text-foreground">
                  {{ t('admin.emailBroadcasts.sync.audienceFilterLabel') }}
                </label>
                <select
                  v-model="syncForm.audienceFilter"
                  data-testid="sync-audience-filter-select"
                  class="input"
                  @change="handleAudienceFilterChange"
                >
                  <option value="all_active">{{ t('admin.emailBroadcasts.sync.filters.all_active') }}</option>
                  <option value="positive_balance">{{ t('admin.emailBroadcasts.sync.filters.positive_balance') }}</option>
                  <option value="group">{{ t('admin.emailBroadcasts.sync.filters.group') }}</option>
                  <option value="recent_active">{{ t('admin.emailBroadcasts.sync.filters.recent_active') }}</option>
                </select>
              </div>

              <div>
                <label class="mb-1.5 block text-sm font-medium text-foreground">
                  {{ t('admin.emailBroadcasts.sync.limitLabel') }}
                </label>
                <input
                  v-model.number="syncForm.limit"
                  type="number"
                  min="1"
                  max="5000"
                  data-testid="sync-limit-input"
                  class="input"
                />
                <p class="mt-1 text-xs text-muted-foreground">
                  {{ t('admin.emailBroadcasts.sync.limitHint') }}
                </p>
              </div>
            </div>

            <!-- Conditional Group Selector -->
            <div v-if="syncForm.audienceFilter === 'group'">
              <label class="mb-1.5 block text-sm font-medium text-foreground">
                {{ t('admin.emailBroadcasts.sync.groupLabel') }}
              </label>
              <select
                v-model.number="syncForm.groupId"
                data-testid="sync-group-select"
                class="input"
                :disabled="loadingGroups"
              >
                <option :value="0">{{ t('admin.emailBroadcasts.sync.groupPlaceholder') }}</option>
                <option v-for="group in groups" :key="group.id" :value="group.id">
                  {{ group.name }} (#{{ group.id }})
                </option>
              </select>
            </div>

            <!-- Conditional Recent Active Days -->
            <div v-if="syncForm.audienceFilter === 'recent_active'" class="space-y-2">
              <label class="block text-sm font-medium text-foreground">
                {{ t('admin.emailBroadcasts.sync.daysLabel') }}
              </label>
              <div class="flex flex-wrap items-center gap-2">
                <input
                  v-model.number="syncForm.days"
                  type="number"
                  min="1"
                  max="365"
                  data-testid="sync-days-input"
                  class="input w-28"
                />
                <span class="text-xs text-muted-foreground">{{ t('admin.emailBroadcasts.sync.daysUnit') }}</span>
                <div class="flex items-center gap-1.5">
                  <button
                    v-for="preset in [7, 30, 90]"
                    :key="preset"
                    type="button"
                    class="rounded-md border px-2.5 py-1 text-xs font-medium transition-colors"
                    :class="
                      syncForm.days === preset
                        ? 'border-primary bg-primary/10 text-primary'
                        : 'border-border text-muted-foreground hover:text-foreground'
                    "
                    @click="syncForm.days = preset"
                  >
                    {{ preset }} {{ t('admin.emailBroadcasts.sync.daysUnit') }}
                  </button>
                </div>
              </div>
            </div>

            <!-- Unsubscribe preservation reassurance -->
            <div class="flex items-start gap-2.5 rounded-xl border border-emerald-500/25 bg-emerald-500/5 px-3.5 py-2.5 text-xs text-emerald-900 dark:text-emerald-200">
              <UIcon name="i-kubai-shield-check" class="size-4 mt-0.5 shrink-0 text-emerald-600 dark:text-emerald-400" aria-hidden="true" />
              <span>{{ t('admin.emailBroadcasts.sync.unsubscribeNote') }}</span>
            </div>

            <!-- Action buttons -->
            <div class="flex flex-wrap items-center gap-2.5">
              <button
                type="button"
                class="btn btn-secondary h-9 px-3.5 text-sm"
                data-testid="preview-sync-btn"
                :disabled="previewingSync"
                @click="handlePreviewSync"
              >
                <UIcon name="i-kubai-eye" class="size-4" aria-hidden="true" />
                <span>
                  {{ previewingSync
                    ? t('admin.emailBroadcasts.sync.previewing')
                    : t('admin.emailBroadcasts.sync.previewButton') }}
                </span>
              </button>

              <button
                type="button"
                class="btn btn-primary h-9 px-4 text-sm"
                data-testid="run-sync-btn"
                :disabled="syncingContacts || (config !== null && !config.resend_configured)"
                @click="handleRunSync"
              >
                <UIcon name="i-kubai-rotate-cw" class="size-4" :class="syncingContacts ? 'animate-spin' : ''" aria-hidden="true" />
                <span>
                  {{ syncingContacts
                    ? t('admin.emailBroadcasts.sync.syncing')
                    : t('admin.emailBroadcasts.sync.syncButton') }}
                </span>
              </button>
            </div>

            <!-- Preview Matching Users Box -->
            <div
              v-if="syncPreview"
              data-testid="sync-preview-result"
              class="space-y-3 rounded-xl border border-border bg-muted/30 p-4"
            >
              <div class="flex flex-wrap items-center justify-between gap-2">
                <p class="text-sm font-semibold text-foreground">
                  {{ t('admin.emailBroadcasts.sync.previewMatchedCount', { count: syncPreview.total_matched }) }}
                </p>
                <span
                  v-if="syncPreview.exceeds_free_tier"
                  data-testid="free-tier-warning"
                  class="inline-flex items-center gap-1 rounded-full border border-amber-500/40 bg-amber-500/15 px-2.5 py-0.5 text-xs font-medium text-amber-800 dark:text-amber-300"
                >
                  <UIcon name="i-kubai-triangle-alert" class="size-3.5" aria-hidden="true" />
                  {{ t('admin.emailBroadcasts.sync.freeTierWarning', { limit: syncPreview.free_tier_limit }) }}
                </span>
              </div>

              <div v-if="syncPreview.sample_emails.length > 0" class="space-y-1">
                <p class="text-xs font-medium text-muted-foreground">
                  {{ t('admin.emailBroadcasts.sync.previewSampleLabel') }}
                </p>
                <div class="flex flex-wrap gap-1.5">
                  <span
                    v-for="sample in syncPreview.sample_emails"
                    :key="sample"
                    class="rounded-md border border-border bg-background px-2 py-0.5 font-mono text-xs text-foreground"
                  >
                    {{ sample }}
                  </span>
                </div>
              </div>
            </div>

            <!-- Sync Result Summary / Live Async Progress -->
            <div
              v-if="syncResult"
              data-testid="sync-result-summary"
              class="space-y-3 rounded-xl border border-border bg-muted/20 p-4"
            >
              <div class="flex flex-wrap items-center justify-between gap-2">
                <div class="flex flex-wrap items-center gap-2">
                  <h4 class="text-sm font-semibold text-foreground">
                    {{ t('admin.emailBroadcasts.sync.resultTitle', { segment: syncResult.segment_name || syncResult.segment_id }) }}
                  </h4>
                  <span
                    v-if="syncResult.status"
                    data-testid="sync-job-status-badge"
                    class="inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[11px] font-medium"
                    :class="syncStatusBadgeClass"
                  >
                    <UIcon name="i-kubai-rotate-cw"
                      v-if="syncResult.status === 'running'"
                      
                      class="size-3 animate-spin"
                      aria-hidden="true"
                    />
                    <span>{{ syncStatusLabel }}</span>
                  </span>
                </div>
                <div class="flex items-center gap-2">
                  <button
                    v-if="syncResult.status === 'running' && syncResult.job_id"
                    type="button"
                    class="btn btn-secondary h-7 px-2.5 text-xs"
                    data-testid="cancel-sync-btn"
                    :disabled="cancellingSync"
                    @click="handleCancelSync"
                  >
                    {{ cancellingSync
                      ? t('admin.emailBroadcasts.sync.cancelling')
                      : t('admin.emailBroadcasts.sync.cancelButton') }}
                  </button>
                  <span class="font-mono text-xs text-muted-foreground">{{ syncResult.segment_id }}</span>
                </div>
              </div>

              <!-- Async Progress Bar -->
              <div
                v-if="syncResult.status === 'running'"
                data-testid="sync-progress-box"
                class="space-y-1.5 rounded-lg border border-sky-500/25 bg-sky-500/5 p-3"
              >
                <div class="flex items-center justify-between text-xs">
                  <span class="font-medium text-sky-700 dark:text-sky-300" data-testid="sync-progress-text">
                    {{
                      t('admin.emailBroadcasts.sync.progressLabel', {
                        processed: syncResult.processed ?? 0,
                        total: syncResult.total_matched,
                      })
                    }}
                  </span>
                  <span class="font-mono text-xs text-muted-foreground">{{ syncProgressPercent }}%</span>
                </div>
                <div class="h-2 w-full overflow-hidden rounded-full bg-muted">
                  <div
                    class="h-full rounded-full bg-sky-500 transition-all duration-300"
                    :style="{ width: `${syncProgressPercent}%` }"
                  />
                </div>
                <p class="text-[11px] text-muted-foreground">
                  {{ t('admin.emailBroadcasts.sync.backgroundHint') }}
                </p>
              </div>

              <!-- Fatal Job Error Banner -->
              <div
                v-if="syncResult.status === 'failed' && syncResult.error_message"
                data-testid="sync-job-error"
                class="rounded-lg border border-destructive/30 bg-destructive/5 p-3 text-xs text-destructive"
              >
                {{ syncResult.error_message }}
              </div>

              <div class="grid grid-cols-2 gap-2.5 sm:grid-cols-3">
                <div class="rounded-lg border border-border/70 bg-background p-2.5">
                  <div class="text-[11px] text-muted-foreground">{{ t('admin.emailBroadcasts.sync.metrics.totalMatched') }}</div>
                  <div class="mt-0.5 text-lg font-semibold tabular-nums text-foreground" data-testid="metric-total-matched">
                    {{ syncResult.total_matched }}
                  </div>
                </div>
                <div class="rounded-lg border border-border/70 bg-background p-2.5">
                  <div class="text-[11px] text-muted-foreground">{{ t('admin.emailBroadcasts.sync.metrics.created') }}</div>
                  <div class="mt-0.5 text-lg font-semibold tabular-nums text-emerald-600 dark:text-emerald-400" data-testid="metric-created">
                    {{ syncResult.created }}
                  </div>
                </div>
                <div class="rounded-lg border border-border/70 bg-background p-2.5">
                  <div class="text-[11px] text-muted-foreground">{{ t('admin.emailBroadcasts.sync.metrics.linkedExisting') }}</div>
                  <div class="mt-0.5 text-lg font-semibold tabular-nums text-sky-600 dark:text-sky-400" data-testid="metric-linked-existing">
                    {{ syncResult.linked_existing }}
                  </div>
                </div>
                <div class="rounded-lg border border-border/70 bg-background p-2.5">
                  <div class="text-[11px] text-muted-foreground">{{ t('admin.emailBroadcasts.sync.metrics.preservedUnsubscribed') }}</div>
                  <div class="mt-0.5 text-lg font-semibold tabular-nums text-amber-600 dark:text-amber-400" data-testid="metric-preserved-unsubscribed">
                    {{ syncResult.preserved_unsubscribed }}
                  </div>
                </div>
                <div class="rounded-lg border border-border/70 bg-background p-2.5">
                  <div class="text-[11px] text-muted-foreground">{{ t('admin.emailBroadcasts.sync.metrics.skippedInvalid') }}</div>
                  <div class="mt-0.5 text-lg font-semibold tabular-nums text-muted-foreground" data-testid="metric-skipped-invalid">
                    {{ syncResult.skipped_invalid }}
                  </div>
                </div>
                <div class="rounded-lg border border-border/70 bg-background p-2.5">
                  <div class="text-[11px] text-muted-foreground">{{ t('admin.emailBroadcasts.sync.metrics.failed') }}</div>
                  <div
                    class="mt-0.5 text-lg font-semibold tabular-nums"
                    :class="syncResult.failed > 0 ? 'text-destructive' : 'text-muted-foreground'"
                    data-testid="metric-failed"
                  >
                    {{ syncResult.failed }}
                  </div>
                </div>
              </div>

              <div
                v-if="syncResult.errors && syncResult.errors.length > 0"
                class="rounded-lg border border-destructive/30 bg-destructive/5 p-3 text-xs text-destructive"
              >
                <p class="font-medium">{{ t('admin.emailBroadcasts.sync.errorsTitle') }}</p>
                <ul class="mt-1 list-disc space-y-0.5 pl-4 font-mono">
                  <li v-for="(errMsg, idx) in syncResult.errors" :key="idx">{{ errMsg }}</li>
                </ul>
              </div>
            </div>
          </div>
        </div>
      </section>
    </div>

    <!-- ==================== NEW BROADCAST COMPOSER MODAL ==================== -->
    <BaseDialog
      :show="showComposer"
      :title="t('admin.emailBroadcasts.composer.title')"
      width="extra-wide"
      @close="closeComposer"
    >
      <div class="space-y-5" data-testid="broadcast-composer-body">
        <!-- 3 Quick Starter Templates -->
        <div class="space-y-2">
          <label class="block text-xs font-semibold uppercase tracking-wide text-muted-foreground">
            {{ t('admin.emailBroadcasts.composer.starterTemplates') }}
          </label>
          <div class="flex flex-wrap gap-2">
            <button
              v-for="tpl in starterTemplates"
              :key="tpl.id"
              type="button"
              :data-testid="`template-btn-${tpl.id}`"
              class="inline-flex items-center gap-1.5 rounded-lg border border-border bg-muted/40 px-3 py-1.5 text-xs font-medium text-foreground transition-colors hover:border-primary/50 hover:bg-primary/5 hover:text-primary"
              @click="applyStarterTemplate(tpl)"
            >
              <UIcon name="i-kubai-sparkles" class="size-3.5" aria-hidden="true" />
              <span>{{ starterTemplateLabel(tpl.id) }}</span>
            </button>
          </div>
        </div>

        <!-- Core Campaign Fields -->
        <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
          <div>
            <label class="mb-1.5 block text-sm font-medium text-foreground">
              {{ t('admin.emailBroadcasts.composer.nameLabel') }}
            </label>
            <input
              v-model="composerForm.name"
              type="text"
              data-testid="composer-name-input"
              class="input"
              :placeholder="t('admin.emailBroadcasts.composer.namePlaceholder')"
            />
          </div>

          <div>
            <div class="mb-1.5 flex items-center justify-between gap-2">
              <label class="block text-sm font-medium text-foreground">
                {{ t('admin.emailBroadcasts.composer.segmentLabel') }} *
              </label>
              <button
                type="button"
                class="inline-flex items-center gap-1 text-xs text-primary hover:underline"
                :disabled="loadingSegments"
                @click="loadSegments"
              >
                <UIcon name="i-kubai-rotate-cw" class="size-3" :class="loadingSegments ? 'animate-spin' : ''" aria-hidden="true" />
                <span>{{ t('admin.emailBroadcasts.actions.refresh') }}</span>
              </button>
            </div>
            <select
              v-model="composerForm.segment_id"
              data-testid="composer-segment-select"
              class="input"
            >
              <option value="">{{ t('admin.emailBroadcasts.composer.segmentPlaceholder') }}</option>
              <option v-for="seg in segments" :key="seg.id" :value="seg.id">
                {{ seg.name }}
              </option>
            </select>
            <p v-if="segments.length === 0" class="mt-1 text-xs text-muted-foreground">
              {{ t('admin.emailBroadcasts.composer.noSegmentsHint') }}
              <button
                type="button"
                class="font-medium text-primary hover:underline"
                @click="closeComposer(); switchToSegmentsTab()"
              >
                {{ t('admin.emailBroadcasts.composer.manageSegmentsLink') }}
              </button>
            </p>
          </div>

          <div>
            <label class="mb-1.5 block text-sm font-medium text-foreground">
              {{ t('admin.emailBroadcasts.composer.subjectLabel') }} *
            </label>
            <input
              v-model="composerForm.subject"
              type="text"
              data-testid="composer-subject-input"
              class="input"
              :placeholder="t('admin.emailBroadcasts.composer.subjectPlaceholder')"
            />
          </div>

          <div>
            <label class="mb-1.5 block text-sm font-medium text-foreground">
              {{ t('admin.emailBroadcasts.composer.previewTextLabel') }}
            </label>
            <input
              v-model="composerForm.preview_text"
              type="text"
              data-testid="composer-preview-text-input"
              class="input"
              :placeholder="t('admin.emailBroadcasts.composer.previewTextPlaceholder')"
            />
          </div>
        </div>

        <!-- Optional From Override -->
        <div class="rounded-xl border border-border/80 bg-muted/20 p-3.5">
          <button
            type="button"
            class="flex w-full items-center justify-between text-left text-xs font-semibold text-foreground"
            @click="showSenderOverrides = !showSenderOverrides"
          >
            <span>{{ t('admin.emailBroadcasts.composer.senderOverridesToggle') }}</span>
            <UIcon name="i-kubai-chevron-down"
              
              class="size-4 transition-transform"
              :class="showSenderOverrides ? 'rotate-180' : ''"
              aria-hidden="true"
            />
          </button>

          <div v-if="showSenderOverrides" class="mt-3 grid grid-cols-1 gap-3 md:grid-cols-3">
            <div>
              <label class="mb-1 block text-xs font-medium text-muted-foreground">
                {{ t('admin.emailBroadcasts.composer.fromEmailLabel') }}
              </label>
              <input
                v-model="composerForm.from_email"
                type="email"
                data-testid="composer-from-email-input"
                class="input text-xs"
                :placeholder="config?.broadcast_from_email || ''"
              />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-muted-foreground">
                {{ t('admin.emailBroadcasts.composer.fromNameLabel') }}
              </label>
              <input
                v-model="composerForm.from_name"
                type="text"
                data-testid="composer-from-name-input"
                class="input text-xs"
                :placeholder="config?.broadcast_from_name || ''"
              />
            </div>
            <div>
              <label class="mb-1 block text-xs font-medium text-muted-foreground">
                {{ t('admin.emailBroadcasts.composer.replyToLabel') }}
              </label>
              <input
                v-model="composerForm.reply_to"
                type="email"
                data-testid="composer-reply-to-input"
                class="input text-xs"
                :placeholder="config?.broadcast_reply_to || ''"
              />
            </div>
          </div>
        </div>

        <!-- HTML Editor + Sandboxed Live Preview -->
        <div class="space-y-2.5">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <label class="text-sm font-medium text-foreground">
              {{ t('admin.emailBroadcasts.composer.htmlContentLabel') }} *
            </label>

            <div class="flex flex-wrap items-center gap-2">
              <!-- Merge Tag Helper Pills (plain JS constants, never passed through t()) -->
              <span class="text-xs text-muted-foreground">
                {{ t('admin.emailBroadcasts.composer.mergeTagsLabel') }}:
              </span>
              <button
                type="button"
                data-testid="merge-tag-first-name"
                :title="t('admin.emailBroadcasts.composer.mergeTagFirstNameTitle')"
                class="rounded-md border border-border bg-muted/50 px-2 py-0.5 font-mono text-[11px] text-foreground transition-colors hover:border-primary hover:text-primary"
                @click="insertMergeTag(MERGE_TAG_FIRST_NAME)"
              >
                {{ MERGE_TAG_FIRST_NAME }}
              </button>
              <button
                type="button"
                data-testid="merge-tag-unsubscribe"
                :title="t('admin.emailBroadcasts.composer.mergeTagUnsubscribeTitle')"
                class="rounded-md border border-border bg-muted/50 px-2 py-0.5 font-mono text-[11px] text-foreground transition-colors hover:border-primary hover:text-primary"
                @click="insertMergeTag(MERGE_TAG_UNSUBSCRIBE_URL)"
              >
                {{ MERGE_TAG_UNSUBSCRIBE_URL }}
              </button>

              <!-- Editor view mode toggle -->
              <div class="inline-flex rounded-lg border border-border bg-muted/40 p-0.5 text-xs">
                <button
                  type="button"
                  class="rounded-md px-2 py-0.5 font-medium"
                  :class="composerViewMode === 'split' ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground'"
                  @click="composerViewMode = 'split'"
                >
                  {{ t('admin.emailBroadcasts.composer.viewSplit') }}
                </button>
                <button
                  type="button"
                  class="rounded-md px-2 py-0.5 font-medium"
                  :class="composerViewMode === 'html' ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground'"
                  @click="composerViewMode = 'html'"
                >
                  {{ t('admin.emailBroadcasts.composer.viewHtml') }}
                </button>
                <button
                  type="button"
                  class="rounded-md px-2 py-0.5 font-medium"
                  :class="composerViewMode === 'preview' ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground'"
                  @click="composerViewMode = 'preview'"
                >
                  {{ t('admin.emailBroadcasts.composer.viewPreview') }}
                </button>
              </div>
            </div>
          </div>

          <div
            class="grid gap-4"
            :class="composerViewMode === 'split' ? 'grid-cols-1 lg:grid-cols-2' : 'grid-cols-1'"
          >
            <div v-show="composerViewMode !== 'preview'">
              <textarea
                ref="htmlTextareaRef"
                v-model="composerForm.html"
                rows="14"
                data-testid="composer-html-textarea"
                class="input h-[340px] resize-y font-mono text-xs leading-5"
                :placeholder="t('admin.emailBroadcasts.composer.htmlPlaceholder')"
              />
            </div>

            <div
              v-show="composerViewMode !== 'html'"
              class="flex h-[340px] flex-col overflow-hidden rounded-xl border border-border bg-white"
            >
              <div class="flex items-center justify-between border-b border-border bg-muted/40 px-3 py-1.5 text-xs font-medium text-muted-foreground">
                <span>{{ t('admin.emailBroadcasts.composer.previewHeading') }}</span>
                <span class="truncate pl-2 font-normal">{{ composerForm.subject }}</span>
              </div>
              <!-- Strictly sandboxed iframe: no allow-scripts, no allow-same-origin -->
              <iframe
                data-testid="broadcast-preview-iframe"
                sandbox=""
                :srcdoc="composerPreviewHtml"
                :title="t('admin.emailBroadcasts.composer.previewHeading')"
                class="h-full w-full flex-1 border-0 bg-white"
              />
            </div>
          </div>

          <p class="flex items-center gap-1.5 text-xs text-muted-foreground">
            <UIcon name="i-kubai-shield-check" class="size-3.5 shrink-0 text-emerald-600 dark:text-emerald-400" aria-hidden="true" />
            <span>{{ t('admin.emailBroadcasts.composer.complianceNote') }}</span>
          </p>
        </div>

        <!-- Inline Send Test Preview Bar -->
        <div class="rounded-xl border border-border/80 bg-muted/20 p-3.5">
          <div class="flex flex-col gap-2.5 sm:flex-row sm:items-end">
            <div class="flex-1">
              <label class="mb-1 block text-xs font-medium text-foreground">
                {{ t('admin.emailBroadcasts.composer.testPreviewLabel') }}
              </label>
              <input
                v-model="testPreviewEmail"
                type="email"
                data-testid="test-preview-email-input"
                class="input text-sm"
                :placeholder="t('admin.emailBroadcasts.composer.testPreviewPlaceholder')"
              />
            </div>
            <button
              type="button"
              class="btn btn-secondary h-9 shrink-0 px-3.5 text-sm"
              data-testid="send-test-preview-btn"
              :disabled="sendingTestPreview || !testPreviewEmail.trim()"
              @click="handleSendTestPreview"
            >
              <UIcon name="i-kubai-mail" class="size-3.5" aria-hidden="true" />
              <span>
                {{ sendingTestPreview
                  ? t('admin.emailBroadcasts.composer.sendingTest')
                  : t('admin.emailBroadcasts.composer.sendTestPreview') }}
              </span>
            </button>
          </div>
        </div>

        <!-- Optional Schedule Time Picker -->
        <div v-if="showComposerSchedulePicker" class="rounded-xl border border-primary/30 bg-primary/5 p-3.5">
          <div class="flex flex-col gap-2.5 sm:flex-row sm:items-end">
            <div class="flex-1">
              <label class="mb-1 block text-xs font-medium text-foreground">
                {{ t('admin.emailBroadcasts.composer.scheduleAtLabel') }}
              </label>
              <input
                v-model="composerForm.scheduled_at"
                type="datetime-local"
                max="9999-12-31T23:59"
                data-testid="composer-schedule-input"
                class="input text-sm"
              />
            </div>
            <button
              type="button"
              class="btn btn-primary h-9 shrink-0 px-4 text-sm"
              data-testid="composer-confirm-schedule-btn"
              :disabled="submittingBroadcast || !composerForm.scheduled_at"
              @click="handleCreateScheduledBroadcast"
            >
              <UIcon name="i-kubai-calendar" class="size-3.5" aria-hidden="true" />
              <span>{{ t('admin.emailBroadcasts.composer.scheduleSend') }}</span>
            </button>
          </div>
        </div>
      </div>

      <template #footer>
        <div class="flex w-full flex-wrap items-center justify-between gap-2">
          <button
            type="button"
            class="btn btn-secondary"
            :disabled="submittingBroadcast"
            @click="closeComposer"
          >
            {{ t('common.cancel') }}
          </button>

          <div class="flex flex-wrap items-center gap-2">
            <button
              type="button"
              class="btn btn-secondary"
              data-testid="composer-save-draft-btn"
              :disabled="submittingBroadcast"
              @click="handleSaveDraft"
            >
              <span>
                {{ submittingBroadcast
                  ? t('admin.emailBroadcasts.composer.saving')
                  : t('admin.emailBroadcasts.composer.saveDraft') }}
              </span>
            </button>

            <button
              type="button"
              class="btn btn-secondary"
              data-testid="composer-schedule-toggle-btn"
              :disabled="submittingBroadcast"
              @click="showComposerSchedulePicker = !showComposerSchedulePicker"
            >
              <UIcon name="i-kubai-calendar" class="size-3.5" aria-hidden="true" />
              <span>{{ t('admin.emailBroadcasts.composer.scheduleSend') }}</span>
            </button>

            <button
              type="button"
              class="btn btn-primary"
              data-testid="composer-send-now-btn"
              :disabled="submittingBroadcast"
              @click="promptConfirmSendComposer"
            >
              <UIcon name="i-kubai-arrow-up-right" class="size-3.5" aria-hidden="true" />
              <span>
                {{ submittingBroadcast
                  ? t('admin.emailBroadcasts.composer.sending')
                  : t('admin.emailBroadcasts.composer.sendNow') }}
              </span>
            </button>
          </div>
        </div>
      </template>
    </BaseDialog>

    <!-- ==================== BROADCAST DETAIL MODAL ==================== -->
    <BaseDialog
      :show="showDetailModal"
      :title="t('admin.emailBroadcasts.detail.title')"
      width="wide"
      @close="showDetailModal = false"
    >
      <div v-if="loadingDetail" class="space-y-3 py-4">
        <Skeleton class="h-6 w-2/3" />
        <Skeleton class="h-4 w-full" />
        <Skeleton class="h-64 w-full" />
      </div>

      <div v-else-if="selectedBroadcast" data-testid="broadcast-detail-content" class="space-y-4">
        <dl class="grid grid-cols-1 gap-3 rounded-xl border border-border bg-muted/20 p-4 text-xs sm:grid-cols-2">
          <div>
            <dt class="text-muted-foreground">{{ t('admin.emailBroadcasts.detail.subject') }}</dt>
            <dd class="mt-0.5 font-medium text-foreground">{{ selectedBroadcast.subject || '-' }}</dd>
          </div>
          <div>
            <dt class="text-muted-foreground">{{ t('admin.emailBroadcasts.detail.status') }}</dt>
            <dd class="mt-0.5">
              <span
                class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium"
                :class="broadcastStatusClass(selectedBroadcast.status)"
              >
                {{ broadcastStatusLabel(selectedBroadcast.status) }}
              </span>
            </dd>
          </div>
          <div>
            <dt class="text-muted-foreground">{{ t('admin.emailBroadcasts.detail.from') }}</dt>
            <dd class="mt-0.5 font-mono text-foreground">{{ selectedBroadcast.from || '-' }}</dd>
          </div>
          <div>
            <dt class="text-muted-foreground">{{ t('admin.emailBroadcasts.detail.segment') }}</dt>
            <dd class="mt-0.5 font-medium text-foreground">{{ resolveSegmentName(selectedBroadcast.segment_id) }}</dd>
          </div>
          <div v-if="selectedBroadcast.reply_to && selectedBroadcast.reply_to.length > 0">
            <dt class="text-muted-foreground">{{ t('admin.emailBroadcasts.detail.replyTo') }}</dt>
            <dd class="mt-0.5 font-mono text-foreground">{{ selectedBroadcast.reply_to.join(', ') }}</dd>
          </div>
          <div v-if="selectedBroadcast.preview_text">
            <dt class="text-muted-foreground">{{ t('admin.emailBroadcasts.detail.previewText') }}</dt>
            <dd class="mt-0.5 text-foreground">{{ selectedBroadcast.preview_text }}</dd>
          </div>
          <div>
            <dt class="text-muted-foreground">{{ t('admin.emailBroadcasts.detail.createdAt') }}</dt>
            <dd class="mt-0.5 tabular-nums text-foreground">{{ formatTimestamp(selectedBroadcast.created_at) }}</dd>
          </div>
          <div v-if="selectedBroadcast.sent_at">
            <dt class="text-muted-foreground">{{ t('admin.emailBroadcasts.detail.sentAt') }}</dt>
            <dd class="mt-0.5 tabular-nums text-foreground">{{ formatTimestamp(selectedBroadcast.sent_at) }}</dd>
          </div>
          <div v-else-if="selectedBroadcast.scheduled_at">
            <dt class="text-muted-foreground">{{ t('admin.emailBroadcasts.detail.scheduledAt') }}</dt>
            <dd class="mt-0.5 tabular-nums text-foreground">{{ formatTimestamp(selectedBroadcast.scheduled_at) }}</dd>
          </div>
        </dl>

        <div class="overflow-hidden rounded-xl border border-border bg-white">
          <div class="border-b border-border bg-muted/40 px-3 py-1.5 text-xs font-medium text-muted-foreground">
            {{ t('admin.emailBroadcasts.detail.htmlPreview') }}
          </div>
          <!-- Strictly sandboxed iframe: no allow-scripts, no allow-same-origin -->
          <iframe
            data-testid="detail-preview-iframe"
            sandbox=""
            :srcdoc="detailPreviewHtml"
            :title="t('admin.emailBroadcasts.detail.htmlPreview')"
            class="h-[360px] w-full border-0 bg-white"
          />
        </div>
      </div>
    </BaseDialog>

    <!-- ==================== CONFIRM SEND MODAL (COMPOSER OR DRAFT) ==================== -->
    <BaseDialog
      :show="confirmSendModal.show"
      :title="t('admin.emailBroadcasts.confirmSend.title')"
      width="narrow"
      @close="confirmSendModal.show = false"
    >
      <div class="space-y-3 text-sm" data-testid="confirm-send-modal">
        <p class="text-muted-foreground">
          {{ t('admin.emailBroadcasts.confirmSend.message') }}
        </p>
        <div class="space-y-1.5 rounded-xl border border-border bg-muted/30 p-3 text-xs">
          <div>
            <span class="font-medium text-muted-foreground">
              {{ t('admin.emailBroadcasts.confirmSend.segmentLabel') }}:
            </span>
            <span class="ml-1 font-semibold text-foreground" data-testid="confirm-send-segment-name">
              {{ confirmSendModal.segmentName }}
            </span>
          </div>
          <div>
            <span class="font-medium text-muted-foreground">
              {{ t('admin.emailBroadcasts.confirmSend.subjectLabel') }}:
            </span>
            <span class="ml-1 font-semibold text-foreground" data-testid="confirm-send-subject">
              {{ confirmSendModal.subject }}
            </span>
          </div>
        </div>
      </div>

      <template #footer>
        <div class="flex justify-end gap-2">
          <button
            type="button"
            class="btn btn-secondary"
            :disabled="submittingBroadcast"
            @click="confirmSendModal.show = false"
          >
            {{ t('common.cancel') }}
          </button>
          <button
            type="button"
            class="btn btn-primary"
            data-testid="confirm-send-submit-btn"
            :disabled="submittingBroadcast"
            @click="executeConfirmedSend"
          >
            <UIcon name="i-kubai-arrow-up-right" class="size-3.5" aria-hidden="true" />
            <span>{{ t('admin.emailBroadcasts.confirmSend.confirmButton') }}</span>
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- ==================== SCHEDULE EXISTING DRAFT MODAL ==================== -->
    <BaseDialog
      :show="scheduleDraftModal.show"
      :title="t('admin.emailBroadcasts.scheduleDialog.title')"
      width="narrow"
      @close="scheduleDraftModal.show = false"
    >
      <div class="space-y-3 text-sm" data-testid="schedule-draft-modal">
        <p class="text-muted-foreground">
          {{ t('admin.emailBroadcasts.scheduleDialog.message') }}
        </p>
        <div>
          <label class="mb-1.5 block text-xs font-medium text-foreground">
            {{ t('admin.emailBroadcasts.scheduleDialog.datetimeLabel') }}
          </label>
          <input
            v-model="scheduleDraftModal.scheduledAt"
            type="datetime-local"
            max="9999-12-31T23:59"
            data-testid="schedule-draft-datetime-input"
            class="input"
          />
        </div>
      </div>

      <template #footer>
        <div class="flex justify-end gap-2">
          <button
            type="button"
            class="btn btn-secondary"
            :disabled="submittingBroadcast"
            @click="scheduleDraftModal.show = false"
          >
            {{ t('common.cancel') }}
          </button>
          <button
            type="button"
            class="btn btn-primary"
            data-testid="schedule-draft-submit-btn"
            :disabled="submittingBroadcast || !scheduleDraftModal.scheduledAt"
            @click="executeScheduleDraft"
          >
            <UIcon name="i-kubai-calendar" class="size-3.5" aria-hidden="true" />
            <span>{{ t('admin.emailBroadcasts.scheduleDialog.confirmButton') }}</span>
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- ==================== CONFIRM DIRECT BATCH SEND MODAL ==================== -->
    <BaseDialog
      :show="confirmDirectBatchModal.show"
      :title="t('admin.emailBroadcasts.directBatch.confirmTitle')"
      width="narrow"
      @close="confirmDirectBatchModal.show = false"
    >
      <div class="space-y-3 text-sm" data-testid="confirm-direct-batch-modal">
        <p class="text-muted-foreground">
          {{ t('admin.emailBroadcasts.directBatch.confirmMessage') }}
        </p>
        <div class="space-y-1.5 rounded-xl border border-border bg-muted/30 p-3 text-xs">
          <div>
            <span class="font-medium text-muted-foreground">
              {{ t('admin.emailBroadcasts.directBatch.confirmAudienceLabel') }}:
            </span>
            <span class="ml-1 font-semibold text-foreground">
              {{ audienceFilterLabel(directForm.audienceFilter) }}
            </span>
          </div>
          <div v-if="directBatchPreview">
            <span class="font-medium text-muted-foreground">
              {{ t('admin.emailBroadcasts.directBatch.confirmEstimatedLabel') }}:
            </span>
            <span class="ml-1 font-semibold text-foreground">
              {{ directBatchPreview.eligible_recipients }} ({{ directBatchPreview.batch_count }} × {{ directBatchPreview.batch_size }})
            </span>
          </div>
          <div>
            <span class="font-medium text-muted-foreground">
              {{ t('admin.emailBroadcasts.directBatch.confirmSubjectLabel') }}:
            </span>
            <span class="ml-1 font-semibold text-foreground">
              {{ directForm.subject.trim() }}
            </span>
          </div>
        </div>
      </div>
      <template #footer>
        <div class="flex justify-end gap-2">
          <button
            type="button"
            class="btn btn-secondary"
            :disabled="launchingDirectBatch"
            @click="confirmDirectBatchModal.show = false"
          >
            {{ t('common.cancel') }}
          </button>
          <button
            type="button"
            class="btn btn-primary"
            data-testid="confirm-direct-batch-submit-btn"
            :disabled="launchingDirectBatch"
            @click="executeDirectBatchSend"
          >
            <UIcon name="i-kubai-zap" class="size-3.5" aria-hidden="true" />
            <span>{{ t('admin.emailBroadcasts.directBatch.confirmButton') }}</span>
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- ==================== CONFIRM DELETE BROADCAST ==================== -->
    <ConfirmDialog
      :show="deleteBroadcastModal.show"
      :title="t('admin.emailBroadcasts.confirmDeleteBroadcast.title')"
      :message="t('admin.emailBroadcasts.confirmDeleteBroadcast.message', { name: deleteBroadcastModal.label })"
      :danger="true"
      @cancel="deleteBroadcastModal.show = false"
      @confirm="executeDeleteBroadcast"
    />

    <!-- ==================== CONFIRM DELETE SEGMENT ==================== -->
    <ConfirmDialog
      :show="deleteSegmentModal.show"
      :title="t('admin.emailBroadcasts.segments.confirmDeleteTitle')"
      :message="t('admin.emailBroadcasts.segments.confirmDeleteMessage', { name: deleteSegmentModal.label })"
      :danger="true"
      @cancel="deleteSegmentModal.show = false"
      @confirm="executeDeleteSegment"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import UIcon from '@nuxt/ui/components/Icon.vue'

import { adminAPI } from '@/api/admin'
import {
  extractBroadcastErrorMessage,
  isResendFullAccessKeyError,
  type CreateEmailBroadcastRequest,
  type DirectBatchJob,
  type DirectBatchPreviewResponse,
  type DirectBatchSendRequest,
  type EmailBroadcast,
  type EmailBroadcastAudienceFilter,
  type EmailBroadcastConfig,
  type EmailBroadcastSegment,
  type SyncContactsPreviewResponse,
  type SyncContactsRequest,
  type SyncContactsResponse,
} from '@/api/admin/emailBroadcasts'
import type { AdminGroup } from '@/types'
import { useAppStore } from '@/stores'
import AppLayout from '@/components/layout/AppLayout.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Skeleton from '@/components/common/Skeleton.vue'
import { formatDateTime } from '@/utils/format'
import {
  MERGE_TAG_FIRST_NAME,
  MERGE_TAG_UNSUBSCRIBE_URL,
  RESEND_API_KEYS_URL,
  RESEND_DASHBOARD_BROADCASTS_URL,
  buildBroadcastStarterTemplates,
  renderBroadcastPreviewHtml,
  type BroadcastStarterTemplate,
  type BroadcastStarterTemplateId,
} from './emailBroadcastTemplates'

const { t } = useI18n()
const appStore = useAppStore()

// Page tabs & global readiness state
const activeTab = ref<'broadcasts' | 'directBatch' | 'segments'>('broadcasts')
const config = ref<EmailBroadcastConfig | null>(null)
const fullAccessKeyRequired = ref(false)

const loadingConfig = ref(false)
const loadingBroadcasts = ref(false)
const loadingSegments = ref(false)
const loadingGroups = ref(false)

const broadcasts = ref<EmailBroadcast[]>([])
const segments = ref<EmailBroadcastSegment[]>([])
const groups = ref<AdminGroup[]>([])

const segmentNameMap = computed(() => {
  const map = new Map<string, string>()
  for (const seg of segments.value) {
    map.set(seg.id, seg.name)
  }
  return map
})

const formattedBroadcastFrom = computed(() => {
  if (!config.value || !config.value.broadcast_from_email) return ''
  const name = config.value.broadcast_from_name?.trim()
  return name
    ? `${name} <${config.value.broadcast_from_email}>`
    : config.value.broadcast_from_email
})

function resolveSegmentName(segmentId: string): string {
  if (!segmentId) return '-'
  return segmentNameMap.value.get(segmentId) || segmentId
}

function formatTimestamp(value: string): string {
  if (!value) return '-'
  return formatDateTime(value)
}

function broadcastStatusLabel(status: string): string {
  switch (status) {
    case 'draft':
      return t('admin.emailBroadcasts.broadcastStatuses.draft')
    case 'queued':
      return t('admin.emailBroadcasts.broadcastStatuses.queued')
    case 'sending':
      return t('admin.emailBroadcasts.broadcastStatuses.sending')
    case 'sent':
      return t('admin.emailBroadcasts.broadcastStatuses.sent')
    case 'scheduled':
      return t('admin.emailBroadcasts.broadcastStatuses.scheduled')
    case 'cancelled':
      return t('admin.emailBroadcasts.broadcastStatuses.cancelled')
    default:
      return status || '-'
  }
}

function broadcastStatusClass(status: string): string {
  switch (status) {
    case 'sent':
      return 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
    case 'scheduled':
    case 'queued':
    case 'sending':
      return 'bg-sky-500/15 text-sky-700 dark:text-sky-300'
    case 'cancelled':
      return 'bg-red-500/15 text-red-700 dark:text-red-300'
    default:
      return 'bg-muted text-muted-foreground'
  }
}

function starterTemplateLabel(id: BroadcastStarterTemplateId): string {
  switch (id) {
    case 'model_launch':
      return t('admin.emailBroadcasts.composer.templates.model_launch')
    case 'product_update':
      return t('admin.emailBroadcasts.composer.templates.product_update')
    case 'promo_offer':
      return t('admin.emailBroadcasts.composer.templates.promo_offer')
  }
}

function handleApiError(error: unknown, fallbackKey: string): void {
  if (isResendFullAccessKeyError(error)) {
    fullAccessKeyRequired.value = true
  }
  appStore.showError(extractBroadcastErrorMessage(error, t(fallbackKey)))
}

async function loadConfig(): Promise<void> {
  loadingConfig.value = true
  try {
    config.value = await adminAPI.emailBroadcasts.getConfig()
  } catch (error) {
    handleApiError(error, 'admin.emailBroadcasts.toasts.loadFailed')
  } finally {
    loadingConfig.value = false
  }
}

async function loadSegments(): Promise<void> {
  if (config.value && !config.value.resend_configured) {
    segments.value = []
    return
  }
  loadingSegments.value = true
  try {
    const res = await adminAPI.emailBroadcasts.listSegments()
    segments.value = Array.isArray(res?.items) ? res.items : []
  } catch (error) {
    handleApiError(error, 'admin.emailBroadcasts.toasts.loadFailed')
  } finally {
    loadingSegments.value = false
  }
}

async function loadBroadcasts(): Promise<void> {
  if (config.value && !config.value.resend_configured) {
    broadcasts.value = []
    return
  }
  loadingBroadcasts.value = true
  try {
    const res = await adminAPI.emailBroadcasts.listBroadcasts()
    broadcasts.value = Array.isArray(res?.items) ? res.items : []
  } catch (error) {
    handleApiError(error, 'admin.emailBroadcasts.toasts.loadFailed')
  } finally {
    loadingBroadcasts.value = false
  }
}

async function loadGroups(): Promise<void> {
  if (groups.value.length > 0 || loadingGroups.value) return
  loadingGroups.value = true
  try {
    const list = await adminAPI.groups.getAll()
    groups.value = Array.isArray(list) ? list : []
  } catch (error) {
    appStore.showError(extractBroadcastErrorMessage(error, t('admin.emailBroadcasts.toasts.loadFailed')))
  } finally {
    loadingGroups.value = false
  }
}

async function refreshAll(): Promise<void> {
  fullAccessKeyRequired.value = false
  await loadConfig()
  if (config.value?.resend_configured) {
    await Promise.all([
      loadSegments(),
      loadBroadcasts(),
      loadSyncStatus(),
      loadDirectBatchStatus(),
      loadDirectBatchJobs(),
    ])
  } else {
    segments.value = []
    broadcasts.value = []
  }
}

function switchToDirectBatchTab(): void {
  activeTab.value = 'directBatch'
  if (directForm.audienceFilter === 'group') {
    void loadGroups()
  }
  void loadDirectBatchStatus()
  void loadDirectBatchJobs()
}

function switchToSegmentsTab(): void {
  activeTab.value = 'segments'
  if (syncForm.audienceFilter === 'group') {
    void loadGroups()
  }
}

// ==================== COMPOSER STATE ====================
const showComposer = ref(false)
const showSenderOverrides = ref(false)
const showComposerSchedulePicker = ref(false)
const composerViewMode = ref<'split' | 'html' | 'preview'>('split')
const htmlTextareaRef = ref<HTMLTextAreaElement | null>(null)
const submittingBroadcast = ref(false)
const sendingTestPreview = ref(false)
const testPreviewEmail = ref('')

const composerForm = reactive({
  name: '',
  segment_id: '',
  subject: '',
  preview_text: '',
  from_email: '',
  from_name: '',
  reply_to: '',
  html: '',
  scheduled_at: '',
})

const composerPreviewHtml = computed(() => renderBroadcastPreviewHtml(composerForm.html))

const starterTemplates = computed<BroadcastStarterTemplate[]>(() => {
  const settings = appStore.cachedPublicSettings
  const siteName = settings?.site_name?.trim() || appStore.siteName?.trim() || 'Sub2API'
  const configuredUrl = settings?.api_base_url?.trim() || appStore.apiBaseUrl?.trim() || ''
  const originUrl = typeof window !== 'undefined' && window.location?.origin ? window.location.origin : ''
  const siteLogo = settings?.site_logo?.trim() || appStore.siteLogo?.trim() || ''
  return buildBroadcastStarterTemplates({
    siteName,
    siteUrl: configuredUrl || originUrl,
    siteLogo,
  })
})

function openComposer(): void {
  composerForm.name = ''
  composerForm.segment_id = segments.value[0]?.id || ''
  composerForm.subject = ''
  composerForm.preview_text = ''
  composerForm.from_email = ''
  composerForm.from_name = ''
  composerForm.reply_to = ''
  composerForm.html = ''
  composerForm.scheduled_at = ''
  showSenderOverrides.value = false
  showComposerSchedulePicker.value = false
  composerViewMode.value = 'split'
  showComposer.value = true
}

function closeComposer(): void {
  showComposer.value = false
}

function applyStarterTemplate(template: BroadcastStarterTemplate): void {
  if (!composerForm.name.trim()) {
    composerForm.name = template.name
  }
  composerForm.subject = template.subject
  composerForm.preview_text = template.previewText
  composerForm.html = template.html
}

function insertMergeTag(tag: string): void {
  const el = htmlTextareaRef.value
  if (el && typeof el.selectionStart === 'number' && typeof el.selectionEnd === 'number') {
    const start = el.selectionStart
    const end = el.selectionEnd
    const current = composerForm.html
    composerForm.html = current.slice(0, start) + tag + current.slice(end)
    void nextTick(() => {
      el.focus()
      const cursor = start + tag.length
      el.setSelectionRange(cursor, cursor)
    })
  } else {
    composerForm.html = composerForm.html ? `${composerForm.html}${tag}` : tag
  }
}

function buildCreateBroadcastPayload(options: { sendNow: boolean; scheduledAtIso?: string }): CreateEmailBroadcastRequest {
  const payload: CreateEmailBroadcastRequest = {
    segment_id: composerForm.segment_id.trim(),
    subject: composerForm.subject.trim(),
    html: composerForm.html,
    send_now: options.sendNow,
  }
  if (composerForm.name.trim()) payload.name = composerForm.name.trim()
  if (composerForm.preview_text.trim()) payload.preview_text = composerForm.preview_text.trim()
  if (composerForm.from_email.trim()) payload.from_email = composerForm.from_email.trim()
  if (composerForm.from_name.trim()) payload.from_name = composerForm.from_name.trim()
  if (composerForm.reply_to.trim()) payload.reply_to = composerForm.reply_to.trim()
  if (options.scheduledAtIso) payload.scheduled_at = options.scheduledAtIso
  return payload
}

function validateComposerRequired(): boolean {
  if (!composerForm.segment_id.trim() || !composerForm.subject.trim() || !composerForm.html.trim()) {
    appStore.showError(t('admin.emailBroadcasts.composer.validationRequired'))
    return false
  }
  return true
}

function toIsoDateTime(localValue: string): string | null {
  if (!localValue.trim()) return null
  const parsed = new Date(localValue)
  if (Number.isNaN(parsed.getTime())) return null
  return parsed.toISOString()
}

async function handleSendTestPreview(): Promise<void> {
  const toEmail = testPreviewEmail.value.trim()
  if (!toEmail) {
    appStore.showError(t('admin.emailBroadcasts.composer.validationTestEmail'))
    return
  }
  if (!composerForm.subject.trim() || !composerForm.html.trim()) {
    appStore.showError(t('admin.emailBroadcasts.composer.validationRequired'))
    return
  }

  sendingTestPreview.value = true
  try {
    const res = await adminAPI.emailBroadcasts.sendTestPreview({
      to_email: toEmail,
      subject: composerForm.subject.trim(),
      preview_text: composerForm.preview_text.trim() || undefined,
      html: composerForm.html,
      from_email: composerForm.from_email.trim() || undefined,
      from_name: composerForm.from_name.trim() || undefined,
      reply_to: composerForm.reply_to.trim() || undefined,
    })
    appStore.showSuccess(
      t('admin.emailBroadcasts.toasts.testSent', {
        email: res.to || toEmail,
        id: res.email_id || '-',
      })
    )
  } catch (error) {
    handleApiError(error, 'admin.emailBroadcasts.toasts.loadFailed')
  } finally {
    sendingTestPreview.value = false
  }
}

async function handleSaveDraft(): Promise<void> {
  if (!validateComposerRequired()) return
  submittingBroadcast.value = true
  try {
    await adminAPI.emailBroadcasts.createBroadcast(buildCreateBroadcastPayload({ sendNow: false }))
    appStore.showSuccess(t('admin.emailBroadcasts.toasts.broadcastCreatedDraft'))
    closeComposer()
    await loadBroadcasts()
  } catch (error) {
    handleApiError(error, 'admin.emailBroadcasts.toasts.loadFailed')
  } finally {
    submittingBroadcast.value = false
  }
}

async function handleCreateScheduledBroadcast(): Promise<void> {
  if (!validateComposerRequired()) return
  const iso = toIsoDateTime(composerForm.scheduled_at)
  if (!iso) {
    appStore.showError(t('admin.emailBroadcasts.composer.validationScheduleTime'))
    return
  }
  submittingBroadcast.value = true
  try {
    await adminAPI.emailBroadcasts.createBroadcast(
      buildCreateBroadcastPayload({ sendNow: true, scheduledAtIso: iso })
    )
    appStore.showSuccess(t('admin.emailBroadcasts.toasts.broadcastScheduled'))
    closeComposer()
    await loadBroadcasts()
  } catch (error) {
    handleApiError(error, 'admin.emailBroadcasts.toasts.loadFailed')
  } finally {
    submittingBroadcast.value = false
  }
}

// ==================== CONFIRM SEND MODAL ====================
const confirmSendModal = reactive<{
  show: boolean
  mode: 'composer' | 'draft'
  draftId: string
  segmentName: string
  subject: string
}>({
  show: false,
  mode: 'composer',
  draftId: '',
  segmentName: '',
  subject: '',
})

function promptConfirmSendComposer(): void {
  if (!validateComposerRequired()) return
  confirmSendModal.mode = 'composer'
  confirmSendModal.draftId = ''
  confirmSendModal.segmentName = resolveSegmentName(composerForm.segment_id)
  confirmSendModal.subject = composerForm.subject.trim()
  confirmSendModal.show = true
}

function promptSendDraft(item: EmailBroadcast): void {
  confirmSendModal.mode = 'draft'
  confirmSendModal.draftId = item.id
  confirmSendModal.segmentName = resolveSegmentName(item.segment_id)
  confirmSendModal.subject = item.subject || item.name || item.id
  confirmSendModal.show = true
}

async function executeConfirmedSend(): Promise<void> {
  submittingBroadcast.value = true
  try {
    if (confirmSendModal.mode === 'composer') {
      await adminAPI.emailBroadcasts.createBroadcast(buildCreateBroadcastPayload({ sendNow: true }))
      closeComposer()
    } else if (confirmSendModal.draftId) {
      await adminAPI.emailBroadcasts.sendBroadcast(confirmSendModal.draftId, {})
    }
    confirmSendModal.show = false
    appStore.showSuccess(t('admin.emailBroadcasts.toasts.broadcastSent'))
    await loadBroadcasts()
  } catch (error) {
    handleApiError(error, 'admin.emailBroadcasts.toasts.loadFailed')
  } finally {
    submittingBroadcast.value = false
  }
}

// ==================== SCHEDULE EXISTING DRAFT ====================
const scheduleDraftModal = reactive({
  show: false,
  draftId: '',
  scheduledAt: '',
})

function openScheduleDraftDialog(item: EmailBroadcast): void {
  scheduleDraftModal.draftId = item.id
  scheduleDraftModal.scheduledAt = ''
  scheduleDraftModal.show = true
}

async function executeScheduleDraft(): Promise<void> {
  const iso = toIsoDateTime(scheduleDraftModal.scheduledAt)
  if (!iso || !scheduleDraftModal.draftId) {
    appStore.showError(t('admin.emailBroadcasts.composer.validationScheduleTime'))
    return
  }
  submittingBroadcast.value = true
  try {
    await adminAPI.emailBroadcasts.sendBroadcast(scheduleDraftModal.draftId, {
      scheduled_at: iso,
    })
    scheduleDraftModal.show = false
    appStore.showSuccess(t('admin.emailBroadcasts.toasts.broadcastScheduled'))
    await loadBroadcasts()
  } catch (error) {
    handleApiError(error, 'admin.emailBroadcasts.toasts.loadFailed')
  } finally {
    submittingBroadcast.value = false
  }
}

// ==================== BROADCAST DETAIL & DELETE ====================
const showDetailModal = ref(false)
const loadingDetail = ref(false)
const selectedBroadcast = ref<EmailBroadcast | null>(null)
const detailPreviewHtml = computed(() =>
  renderBroadcastPreviewHtml(selectedBroadcast.value?.html || '')
)

async function openBroadcastDetail(id: string): Promise<void> {
  showDetailModal.value = true
  loadingDetail.value = true
  selectedBroadcast.value = null
  try {
    selectedBroadcast.value = await adminAPI.emailBroadcasts.getBroadcast(id)
  } catch (error) {
    showDetailModal.value = false
    handleApiError(error, 'admin.emailBroadcasts.toasts.loadFailed')
  } finally {
    loadingDetail.value = false
  }
}

const deleteBroadcastModal = reactive({
  show: false,
  id: '',
  label: '',
})

function promptDeleteBroadcast(item: EmailBroadcast): void {
  deleteBroadcastModal.id = item.id
  deleteBroadcastModal.label = item.name || item.subject || item.id
  deleteBroadcastModal.show = true
}

async function executeDeleteBroadcast(): Promise<void> {
  if (!deleteBroadcastModal.id) return
  const targetId = deleteBroadcastModal.id
  deleteBroadcastModal.show = false
  try {
    await adminAPI.emailBroadcasts.deleteBroadcast(targetId)
    appStore.showSuccess(t('admin.emailBroadcasts.toasts.broadcastDeleted'))
    await loadBroadcasts()
  } catch (error) {
    handleApiError(error, 'admin.emailBroadcasts.toasts.loadFailed')
  }
}

// ==================== SEGMENTS CRUD ====================
const newSegmentName = ref('')
const creatingSegment = ref(false)
const copiedSegmentId = ref('')

const deleteSegmentModal = reactive({
  show: false,
  id: '',
  label: '',
})

async function handleCreateSegment(): Promise<void> {
  const name = newSegmentName.value.trim()
  if (!name) return
  creatingSegment.value = true
  try {
    const created = await adminAPI.emailBroadcasts.createSegment(name)
    newSegmentName.value = ''
    appStore.showSuccess(t('admin.emailBroadcasts.toasts.segmentCreated', { name: created.name }))
    await loadSegments()
    if (!syncForm.segmentId && created.id) {
      syncForm.segmentId = created.id
    }
  } catch (error) {
    handleApiError(error, 'admin.emailBroadcasts.toasts.loadFailed')
  } finally {
    creatingSegment.value = false
  }
}

async function copySegmentId(id: string): Promise<void> {
  try {
    if (navigator?.clipboard?.writeText) {
      await navigator.clipboard.writeText(id)
    }
    copiedSegmentId.value = id
    setTimeout(() => {
      if (copiedSegmentId.value === id) copiedSegmentId.value = ''
    }, 1800)
  } catch {
    // Ignore clipboard write failures in non-secure test contexts
  }
}

function promptDeleteSegment(segment: EmailBroadcastSegment): void {
  deleteSegmentModal.id = segment.id
  deleteSegmentModal.label = segment.name || segment.id
  deleteSegmentModal.show = true
}

async function executeDeleteSegment(): Promise<void> {
  if (!deleteSegmentModal.id) return
  const targetId = deleteSegmentModal.id
  deleteSegmentModal.show = false
  try {
    await adminAPI.emailBroadcasts.deleteSegment(targetId)
    if (syncForm.segmentId === targetId) {
      syncForm.segmentId = ''
    }
    appStore.showSuccess(t('admin.emailBroadcasts.toasts.segmentDeleted'))
    await loadSegments()
  } catch (error) {
    handleApiError(error, 'admin.emailBroadcasts.toasts.loadFailed')
  }
}

// ==================== CUSTOMER SYNC ====================
const syncForm = reactive<{
  createNewSegment: boolean
  segmentId: string
  createSegmentName: string
  audienceFilter: EmailBroadcastAudienceFilter
  groupId: number
  days: number
  limit: number
}>({
  createNewSegment: false,
  segmentId: '',
  createSegmentName: '',
  audienceFilter: 'all_active',
  groupId: 0,
  days: 30,
  limit: 1000,
})

const previewingSync = ref(false)
const syncingContacts = ref(false)
const cancellingSync = ref(false)
const syncPreview = ref<SyncContactsPreviewResponse | null>(null)
const syncResult = ref<SyncContactsResponse | null>(null)

const SYNC_POLL_INTERVAL_MS = 2000
let syncPollTimer: ReturnType<typeof setTimeout> | null = null
let activePollingJobId = ''
let isComponentUnmounted = false

const syncProgressPercent = computed(() => {
  const total = syncResult.value?.total_matched ?? 0
  const processed = syncResult.value?.processed ?? 0
  if (total <= 0) return 0
  return Math.min(100, Math.max(0, Math.round((processed / total) * 100)))
})

const syncStatusLabel = computed(() => {
  switch (syncResult.value?.status) {
    case 'running':
      return t('admin.emailBroadcasts.sync.statusRunning')
    case 'completed':
      return t('admin.emailBroadcasts.sync.statusCompleted')
    case 'failed':
      return t('admin.emailBroadcasts.sync.statusFailed')
    case 'cancelled':
      return t('admin.emailBroadcasts.sync.statusCancelled')
    default:
      return ''
  }
})

const syncStatusBadgeClass = computed(() => {
  switch (syncResult.value?.status) {
    case 'running':
      return 'bg-sky-500/15 text-sky-700 dark:text-sky-300'
    case 'completed':
      return 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
    case 'failed':
      return 'bg-destructive/15 text-destructive'
    case 'cancelled':
      return 'bg-amber-500/15 text-amber-800 dark:text-amber-300'
    default:
      return 'bg-muted text-muted-foreground'
  }
})

function stopSyncPolling(): void {
  if (syncPollTimer !== null) {
    clearTimeout(syncPollTimer)
    syncPollTimer = null
  }
  activePollingJobId = ''
}

function finalizeSyncJobUI(job: SyncContactsResponse, notify: boolean): void {
  stopSyncPolling()
  syncResult.value = job
  syncingContacts.value = false
  cancellingSync.value = false
  if (job.error_reason === 'RESEND_FULL_ACCESS_KEY_REQUIRED') {
    fullAccessKeyRequired.value = true
  }
  if (!notify) return
  if (job.status === 'completed' || !job.status) {
    appStore.showSuccess(
      t('admin.emailBroadcasts.toasts.syncCompleted', {
        created: job.created,
        linked: job.linked_existing,
      })
    )
  } else if (job.status === 'cancelled') {
    appStore.showSuccess(t('admin.emailBroadcasts.toasts.syncCancelled'))
  } else if (job.status === 'failed') {
    appStore.showError(job.error_message || t('admin.emailBroadcasts.toasts.loadFailed'))
  }
}

function scheduleSyncPoll(jobId: string): void {
  if (isComponentUnmounted || !jobId) return
  stopSyncPolling()
  activePollingJobId = jobId
  syncPollTimer = setTimeout(async () => {
    if (isComponentUnmounted || activePollingJobId !== jobId) return
    try {
      const getJob = adminAPI.emailBroadcasts.getSyncJob
      if (typeof getJob !== 'function') {
        stopSyncPolling()
        syncingContacts.value = false
        return
      }
      const updated = await getJob(jobId)
      if (isComponentUnmounted || activePollingJobId !== jobId) return
      syncResult.value = updated
      if (updated.status === 'running') {
        scheduleSyncPoll(jobId)
      } else {
        finalizeSyncJobUI(updated, true)
      }
    } catch {
      // Transient network errors shouldn't break polling for a live background job; retry next tick.
      if (!isComponentUnmounted && activePollingJobId === jobId) {
        scheduleSyncPoll(jobId)
      }
    }
  }, SYNC_POLL_INTERVAL_MS)
}

async function loadSyncStatus(): Promise<void> {
  const getStatus = adminAPI.emailBroadcasts.getSyncStatus
  if (typeof getStatus !== 'function') return
  try {
    const job = await getStatus()
    if (!job || isComponentUnmounted) return
    syncResult.value = job
    if (job.status === 'running' && job.job_id) {
      syncingContacts.value = true
      scheduleSyncPoll(job.job_id)
    } else {
      syncingContacts.value = false
    }
  } catch {
    // Non-fatal on initial load
  }
}

async function handleCancelSync(): Promise<void> {
  const jobId = syncResult.value?.job_id
  const cancelJob = adminAPI.emailBroadcasts.cancelSyncJob
  if (!jobId || typeof cancelJob !== 'function') return
  cancellingSync.value = true
  try {
    const updated = await cancelJob(jobId)
    finalizeSyncJobUI(updated, true)
  } catch (error) {
    cancellingSync.value = false
    handleApiError(error, 'admin.emailBroadcasts.toasts.loadFailed')
  }
}

function handleAudienceFilterChange(): void {
  syncPreview.value = null
  if (syncForm.audienceFilter === 'group') {
    void loadGroups()
  }
}

async function handlePreviewSync(): Promise<void> {
  if (syncForm.audienceFilter === 'group' && (!syncForm.groupId || syncForm.groupId <= 0)) {
    appStore.showError(t('admin.emailBroadcasts.sync.validationGroup'))
    return
  }
  previewingSync.value = true
  try {
    syncPreview.value = await adminAPI.emailBroadcasts.previewSync({
      audience_filter: syncForm.audienceFilter,
      group_id: syncForm.audienceFilter === 'group' ? syncForm.groupId : undefined,
      days: syncForm.audienceFilter === 'recent_active' ? syncForm.days : undefined,
    })
  } catch (error) {
    handleApiError(error, 'admin.emailBroadcasts.toasts.loadFailed')
  } finally {
    previewingSync.value = false
  }
}

async function handleRunSync(): Promise<void> {
  if (syncForm.createNewSegment) {
    if (!syncForm.createSegmentName.trim()) {
      appStore.showError(t('admin.emailBroadcasts.sync.validationTarget'))
      return
    }
  } else if (!syncForm.segmentId.trim()) {
    appStore.showError(t('admin.emailBroadcasts.sync.validationTarget'))
    return
  }

  if (syncForm.audienceFilter === 'group' && (!syncForm.groupId || syncForm.groupId <= 0)) {
    appStore.showError(t('admin.emailBroadcasts.sync.validationGroup'))
    return
  }

  const payload: SyncContactsRequest = {
    audience_filter: syncForm.audienceFilter,
    limit: Math.min(5000, Math.max(1, Number(syncForm.limit) || 1000)),
  }
  if (syncForm.createNewSegment) {
    payload.create_segment_name = syncForm.createSegmentName.trim()
  } else {
    payload.segment_id = syncForm.segmentId.trim()
  }
  if (syncForm.audienceFilter === 'group') {
    payload.group_id = syncForm.groupId
  }
  if (syncForm.audienceFilter === 'recent_active') {
    payload.days = Math.min(365, Math.max(1, Number(syncForm.days) || 30))
  }

  syncingContacts.value = true
  try {
    const res = await adminAPI.emailBroadcasts.syncContacts(payload)
    syncResult.value = res
    fullAccessKeyRequired.value = false
    if (syncForm.createNewSegment) {
      syncForm.createSegmentName = ''
      syncForm.createNewSegment = false
      syncForm.segmentId = res.segment_id
      await loadSegments()
    }
    if (res.status === 'running' && res.job_id) {
      appStore.showSuccess(
        t('admin.emailBroadcasts.toasts.syncStarted', {
          total: res.total_matched,
        })
      )
      scheduleSyncPoll(res.job_id)
      return
    }
    finalizeSyncJobUI(res, true)
  } catch (error) {
    syncingContacts.value = false
    handleApiError(error, 'admin.emailBroadcasts.toasts.loadFailed')
  }
}

// ==================== DIRECT BATCH SEND (NO CONTACTS LIMIT) ====================
const directForm = reactive<{
  audienceFilter: EmailBroadcastAudienceFilter
  groupId: number
  days: number
  limit: number
  name: string
  subject: string
  preview_text: string
  from_email: string
  from_name: string
  reply_to: string
  html: string
}>({
  audienceFilter: 'all_active',
  groupId: 0,
  days: 30,
  limit: 5000,
  name: '',
  subject: '',
  preview_text: '',
  from_email: '',
  from_name: '',
  reply_to: '',
  html: '',
})

const showDirectSenderOverrides = ref(false)
const directViewMode = ref<'split' | 'html' | 'preview'>('split')
const directHtmlTextareaRef = ref<HTMLTextAreaElement | null>(null)
const directTestEmail = ref('')
const sendingDirectTest = ref(false)
const previewingDirectBatch = ref(false)
const launchingDirectBatch = ref(false)
const cancellingDirectBatch = ref(false)
const directBatchPreview = ref<DirectBatchPreviewResponse | null>(null)
const directBatchJob = ref<DirectBatchJob | null>(null)
const directBatchJobs = ref<DirectBatchJob[]>([])
const confirmDirectBatchModal = reactive({ show: false })

let directBatchPollTimer: ReturnType<typeof setTimeout> | null = null
let activeDirectBatchPollingJobId = ''

const directPreviewHtml = computed(() => renderBroadcastPreviewHtml(directForm.html))

const directBatchProgressPercent = computed(() => {
  const total = directBatchJob.value?.total_matched ?? 0
  const processed = directBatchJob.value?.processed ?? 0
  if (total <= 0) return directBatchJob.value?.status === 'completed' ? 100 : 0
  return Math.min(100, Math.max(0, Math.round((processed / total) * 100)))
})

function audienceFilterLabel(filter: string): string {
  switch (filter) {
    case 'all_active':
      return t('admin.emailBroadcasts.sync.filters.all_active')
    case 'positive_balance':
      return t('admin.emailBroadcasts.sync.filters.positive_balance')
    case 'group':
      return t('admin.emailBroadcasts.sync.filters.group')
    case 'recent_active':
      return t('admin.emailBroadcasts.sync.filters.recent_active')
    default:
      return filter || '-'
  }
}

function directBatchStatusLabel(status: string): string {
  switch (status) {
    case 'running':
      return t('admin.emailBroadcasts.directBatch.statusRunning')
    case 'completed':
      return t('admin.emailBroadcasts.directBatch.statusCompleted')
    case 'failed':
      return t('admin.emailBroadcasts.directBatch.statusFailed')
    case 'cancelled':
      return t('admin.emailBroadcasts.directBatch.statusCancelled')
    default:
      return status || '-'
  }
}

function directBatchStatusBadgeClass(status: string): string {
  switch (status) {
    case 'running':
      return 'bg-sky-500/15 text-sky-700 dark:text-sky-300'
    case 'completed':
      return 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
    case 'failed':
      return 'bg-destructive/15 text-destructive'
    case 'cancelled':
      return 'bg-amber-500/15 text-amber-800 dark:text-amber-300'
    default:
      return 'bg-muted text-muted-foreground'
  }
}

function stopDirectBatchPolling(): void {
  if (directBatchPollTimer !== null) {
    clearTimeout(directBatchPollTimer)
    directBatchPollTimer = null
  }
  activeDirectBatchPollingJobId = ''
}

function finalizeDirectBatchUI(job: DirectBatchJob, notify: boolean): void {
  stopDirectBatchPolling()
  directBatchJob.value = job
  launchingDirectBatch.value = false
  cancellingDirectBatch.value = false
  void loadDirectBatchJobs()
  void loadConfig()
  if (!notify) return
  if (job.status === 'completed') {
    if (job.total_matched === 0) {
      appStore.showError(t('admin.emailBroadcasts.toasts.directBatchEmpty'))
    } else {
      appStore.showSuccess(
        t('admin.emailBroadcasts.toasts.directBatchCompleted', {
          sent: job.sent,
          failed: job.failed,
        })
      )
    }
  } else if (job.status === 'cancelled') {
    appStore.showSuccess(t('admin.emailBroadcasts.toasts.directBatchCancelled'))
  } else if (job.status === 'failed') {
    appStore.showError(job.error_message || t('admin.emailBroadcasts.toasts.loadFailed'))
  }
}

function scheduleDirectBatchPoll(jobId: string): void {
  if (isComponentUnmounted || !jobId) return
  stopDirectBatchPolling()
  activeDirectBatchPollingJobId = jobId
  directBatchPollTimer = setTimeout(async () => {
    if (isComponentUnmounted || activeDirectBatchPollingJobId !== jobId) return
    try {
      const getJob = adminAPI.emailBroadcasts.getDirectBatchJob
      if (typeof getJob !== 'function') {
        stopDirectBatchPolling()
        return
      }
      const updated = await getJob(jobId)
      if (isComponentUnmounted || activeDirectBatchPollingJobId !== jobId) return
      directBatchJob.value = updated
      if (updated.status === 'running') {
        scheduleDirectBatchPoll(jobId)
      } else {
        finalizeDirectBatchUI(updated, true)
      }
    } catch {
      if (!isComponentUnmounted && activeDirectBatchPollingJobId === jobId) {
        scheduleDirectBatchPoll(jobId)
      }
    }
  }, SYNC_POLL_INTERVAL_MS)
}

async function loadDirectBatchStatus(): Promise<void> {
  const getStatus = adminAPI.emailBroadcasts.getDirectBatchStatus
  if (typeof getStatus !== 'function') return
  try {
    const job = await getStatus()
    if (!job || isComponentUnmounted) return
    directBatchJob.value = job
    if (job.status === 'running' && job.job_id) {
      scheduleDirectBatchPoll(job.job_id)
    }
  } catch {
    // Non-fatal on initial load
  }
}

async function loadDirectBatchJobs(): Promise<void> {
  const listJobs = adminAPI.emailBroadcasts.listDirectBatchJobs
  if (typeof listJobs !== 'function') return
  try {
    const res = await listJobs()
    if (!isComponentUnmounted) {
      directBatchJobs.value = Array.isArray(res?.items) ? res.items : []
    }
  } catch {
    // Non-fatal on initial load
  }
}

function handleDirectAudienceFilterChange(): void {
  directBatchPreview.value = null
  if (directForm.audienceFilter === 'group') {
    void loadGroups()
  }
}

function applyDirectStarterTemplate(template: BroadcastStarterTemplate): void {
  if (!directForm.name.trim()) {
    directForm.name = template.name
  }
  directForm.subject = template.subject
  directForm.preview_text = template.previewText
  directForm.html = template.html
}

function insertDirectMergeTag(tag: string): void {
  const el = directHtmlTextareaRef.value
  if (el && typeof el.selectionStart === 'number' && typeof el.selectionEnd === 'number') {
    const start = el.selectionStart
    const end = el.selectionEnd
    const current = directForm.html
    directForm.html = current.slice(0, start) + tag + current.slice(end)
    void nextTick(() => {
      el.focus()
      const cursor = start + tag.length
      el.setSelectionRange(cursor, cursor)
    })
  } else {
    directForm.html = directForm.html ? `${directForm.html}${tag}` : tag
  }
}

async function handlePreviewDirectBatch(): Promise<void> {
  if (directForm.audienceFilter === 'group' && (!directForm.groupId || directForm.groupId <= 0)) {
    appStore.showError(t('admin.emailBroadcasts.sync.validationGroup'))
    return
  }
  const previewFn = adminAPI.emailBroadcasts.previewDirectBatch
  if (typeof previewFn !== 'function') return
  previewingDirectBatch.value = true
  try {
    directBatchPreview.value = await previewFn({
      audience_filter: directForm.audienceFilter,
      group_id: directForm.audienceFilter === 'group' ? directForm.groupId : undefined,
      days: directForm.audienceFilter === 'recent_active' ? directForm.days : undefined,
      limit: Math.min(50000, Math.max(1, Number(directForm.limit) || 5000)),
    })
  } catch (error) {
    handleApiError(error, 'admin.emailBroadcasts.toasts.loadFailed')
  } finally {
    previewingDirectBatch.value = false
  }
}

async function handleSendDirectTestPreview(): Promise<void> {
  const toEmail = directTestEmail.value.trim()
  if (!toEmail) {
    appStore.showError(t('admin.emailBroadcasts.composer.validationTestEmail'))
    return
  }
  if (!directForm.subject.trim() || !directForm.html.trim()) {
    appStore.showError(t('admin.emailBroadcasts.directBatch.validationRequired'))
    return
  }
  sendingDirectTest.value = true
  try {
    const res = await adminAPI.emailBroadcasts.sendTestPreview({
      to_email: toEmail,
      subject: directForm.subject.trim(),
      preview_text: directForm.preview_text.trim() || undefined,
      html: directForm.html,
      from_email: directForm.from_email.trim() || undefined,
      from_name: directForm.from_name.trim() || undefined,
      reply_to: directForm.reply_to.trim() || undefined,
    })
    appStore.showSuccess(
      t('admin.emailBroadcasts.toasts.testSent', {
        email: res.to || toEmail,
        id: res.email_id || '-',
      })
    )
  } catch (error) {
    handleApiError(error, 'admin.emailBroadcasts.toasts.loadFailed')
  } finally {
    sendingDirectTest.value = false
  }
}

function promptConfirmDirectBatch(): void {
  if (directForm.audienceFilter === 'group' && (!directForm.groupId || directForm.groupId <= 0)) {
    appStore.showError(t('admin.emailBroadcasts.sync.validationGroup'))
    return
  }
  if (!directForm.subject.trim() || !directForm.html.trim()) {
    appStore.showError(t('admin.emailBroadcasts.directBatch.validationRequired'))
    return
  }
  confirmDirectBatchModal.show = true
}

async function executeDirectBatchSend(): Promise<void> {
  const startFn = adminAPI.emailBroadcasts.startDirectBatch
  if (typeof startFn !== 'function') return
  const payload: DirectBatchSendRequest = {
    audience_filter: directForm.audienceFilter,
    limit: Math.min(50000, Math.max(1, Number(directForm.limit) || 5000)),
    subject: directForm.subject.trim(),
    html: directForm.html,
  }
  if (directForm.name.trim()) payload.name = directForm.name.trim()
  if (directForm.preview_text.trim()) payload.preview_text = directForm.preview_text.trim()
  if (directForm.from_email.trim()) payload.from_email = directForm.from_email.trim()
  if (directForm.from_name.trim()) payload.from_name = directForm.from_name.trim()
  if (directForm.reply_to.trim()) payload.reply_to = directForm.reply_to.trim()
  if (directForm.audienceFilter === 'group') payload.group_id = directForm.groupId
  if (directForm.audienceFilter === 'recent_active') {
    payload.days = Math.min(365, Math.max(1, Number(directForm.days) || 30))
  }

  launchingDirectBatch.value = true
  try {
    const job = await startFn(payload)
    confirmDirectBatchModal.show = false
    directBatchJob.value = job
    if (job.status === 'running' && job.job_id) {
      launchingDirectBatch.value = false
      appStore.showSuccess(
        t('admin.emailBroadcasts.toasts.directBatchStarted', {
          total: job.total_matched,
          batches: job.batches_total,
        })
      )
      scheduleDirectBatchPoll(job.job_id)
      void loadDirectBatchJobs()
      return
    }
    finalizeDirectBatchUI(job, true)
  } catch (error) {
    launchingDirectBatch.value = false
    handleApiError(error, 'admin.emailBroadcasts.toasts.loadFailed')
  }
}

async function handleCancelDirectBatch(): Promise<void> {
  const jobId = directBatchJob.value?.job_id
  const cancelFn = adminAPI.emailBroadcasts.cancelDirectBatchJob
  if (!jobId || typeof cancelFn !== 'function') return
  cancellingDirectBatch.value = true
  try {
    const updated = await cancelFn(jobId)
    finalizeDirectBatchUI(updated, true)
  } catch (error) {
    cancellingDirectBatch.value = false
    handleApiError(error, 'admin.emailBroadcasts.toasts.loadFailed')
  }
}

onBeforeUnmount(() => {
  isComponentUnmounted = true
  stopSyncPolling()
  stopDirectBatchPolling()
})

onMounted(() => {
  if (!appStore.publicSettingsLoaded && typeof appStore.fetchPublicSettings === 'function') {
    void appStore.fetchPublicSettings()
  }
  void refreshAll()
})
</script>

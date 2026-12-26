<template>
  <AppLayout>
    <div class="space-y-4">
      <!-- Header -->
      <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 class="text-xl font-semibold tracking-tight text-highlighted">
            {{ t('payment.admin.disputes.title') }}
          </h1>
          <p class="mt-0.5 text-sm text-muted">
            {{ t('payment.admin.disputes.subtitle') }}
          </p>
        </div>
        <div class="flex items-center gap-2">
          <UButton to="/admin/orders" color="neutral" variant="outline" size="sm">
            {{ t('nav.orderManagement') }}
          </UButton>
        </div>
      </div>

      <UTabs
        :model-value="activeTab"
        :items="tabItems"
        color="neutral"
        variant="pill"
        size="sm"
        :content="false"
        class="w-fit"
        @update:model-value="(val: string | number) => switchTab(val as ActiveTab)"
      >
        <template #default="{ item }">
          <span :data-testid="item.testId">{{ item.label }}</span>
        </template>
      </UTabs>

      <!-- ==================== Disputes Tab ==================== -->
      <template v-if="activeTab === 'disputes'">
        <UAlert
          color="warning"
          variant="subtle"
          icon="i-kubai-triangle-alert"
          :description="t('payment.admin.disputes.policyNote')"
        />

        <!-- Filters -->
        <div class="rounded-xl border border-default bg-default p-3.5 shadow-none">
          <div class="flex flex-wrap items-center gap-2.5">
            <Select
              v-model="disputeFilters.status"
              :options="disputeStatusOptions"
              class="w-full sm:w-48"
              @change="onDisputeFilterChange"
            />
            <Select
              v-model="disputeFilters.match_status"
              :options="matchStatusOptions"
              class="w-full sm:w-40"
              @change="onDisputeFilterChange"
            />
            <Select
              v-model="disputeFilters.restricted"
              :options="restrictedOptions"
              class="w-full sm:w-40"
              @change="onDisputeFilterChange"
            />
            <div class="flex flex-1 items-center justify-end gap-2">
              <UButton
                type="button"
                color="neutral"
                variant="outline"
                square
                size="sm"
                :disabled="disputesLoading"
                :title="t('common.refresh')"
                @click="loadDisputes"
              >
                <Icon name="refresh" size="sm" :class="disputesLoading ? 'animate-spin' : ''" />
              </UButton>
            </div>
          </div>
        </div>

        <!-- Disputes Table -->
        <div
          data-testid="stripe-disputes-table"
          class="min-w-0 overflow-hidden rounded-xl border border-default bg-default shadow-none"
        >
          <DataTable
            :columns="disputeColumns"
            :data="disputes"
            :loading="disputesLoading"
            row-key="id"
          >
            <template #empty>
              <div class="flex flex-col items-center justify-center gap-2 py-10 text-center">
                <UIcon name="i-kubai-inbox" class="size-8 text-dimmed" aria-hidden="true" />
                <p class="text-sm text-muted">{{ t('payment.admin.disputes.empty') }}</p>
              </div>
            </template>

            <template #cell-stripe_dispute_id="{ row }">
              <div class="break-all font-mono text-xs font-medium text-highlighted">{{ row.stripe_dispute_id }}</div>
              <div class="mt-0.5 font-mono text-[11px] tabular-nums text-muted">#{{ row.id }}</div>
            </template>

            <template #cell-status="{ row }">
              <UBadge
                size="sm"
                variant="subtle"
                :color="disputeStatusBadgeColor(row.status)"
                :title="row.status"
              >
                {{ stripeCodeLabel('disputes.status', row.status) }}
              </UBadge>
            </template>

            <template #cell-match_status="{ row }">
              <UBadge
                size="sm"
                variant="subtle"
                :color="row.match_status === 'matched' ? 'success' : 'warning'"
              >
                {{ stripeCodeLabel('disputes.matchStatus', row.match_status) }}
              </UBadge>
            </template>

            <template #cell-restricted="{ row }">
              <UBadge
                size="sm"
                variant="subtle"
                :color="row.restricted ? 'error' : 'neutral'"
              >
                {{
                  row.restricted
                    ? t('payment.admin.disputes.restrictedBadge')
                    : t('payment.admin.disputes.unrestrictedBadge')
                }}
              </UBadge>
              <div v-if="row.restriction_override" class="mt-1 text-[11px] text-muted">
                {{ t('payment.admin.disputes.overrideLabel', { value: stripeCodeLabel('disputes.overrides', row.restriction_override) }) }}
              </div>
            </template>

            <template #cell-amount_major="{ row }">
              <span class="font-mono text-xs font-medium tabular-nums text-highlighted">
                {{ formatMajorAmount(row.amount_major, row.currency) }}
              </span>
            </template>

            <template #cell-reason="{ row }">
              <span class="text-xs text-muted" :title="row.reason">
                {{ stripeCodeLabel('disputes.reasons', row.reason) }}
              </span>
            </template>

            <template #cell-order_id="{ row }">
              <UButton
                v-if="row.order_id"
                type="button"
                variant="link"
                color="primary"
                size="xs"
                class="h-auto p-0 font-mono font-medium underline-offset-4 hover:underline"
                @click="openLinkedOrder(row.order_id)"
              >
                {{ t('payment.admin.disputes.openOrder', { id: row.order_id }) }}
              </UButton>
              <span v-else class="text-xs text-muted">
                {{ t('payment.admin.disputes.unlinkedOrder') }}
              </span>
              <div v-if="row.user_id" class="mt-0.5 font-mono text-[11px] tabular-nums text-muted">
                {{ t('payment.admin.disputes.columns.user') }} #{{ row.user_id }}
              </div>
            </template>

            <template #cell-alert_status="{ row }">
              <UBadge size="sm" variant="subtle" :color="alertStatusBadgeColor(row.alert_status)">
                {{ alertStatusLabel(row.alert_status) }}
              </UBadge>
            </template>

            <template #cell-updated_at="{ row }">
              <div class="text-xs tabular-nums text-muted">
                <div>{{ formatDateTime(row.updated_at) }}</div>
                <div v-if="row.last_event_at" class="mt-0.5 text-[11px]">
                  {{ formatDateTime(row.last_event_at) }}
                </div>
              </div>
            </template>

            <template #cell-actions="{ row }">
              <div class="flex justify-end">
                <UButton
                  type="button"
                  color="primary"
                  variant="ghost"
                  size="xs"
                  data-testid="dispute-open-detail"
                  @click="openDisputeDetail(row as StripeDisputeRecord)"
                >
                  <Icon name="eye" size="xs" />
                  {{ t('payment.admin.disputes.viewDetail') }}
                </UButton>
              </div>
            </template>
          </DataTable>
        </div>

        <Pagination
          v-if="disputePagination.total > 0"
          :page="disputePagination.page"
          :total="disputePagination.total"
          :page-size="disputePagination.page_size"
          @update:page="handleDisputePageChange"
          @update:pageSize="handleDisputePageSizeChange"
        />
      </template>

      <!-- ==================== Exceptions Tab ==================== -->
      <template v-else>
        <!-- Filters -->
        <div class="rounded-xl border border-default bg-default p-3.5 shadow-none">
          <div class="flex flex-wrap items-center gap-2.5">
            <Select
              v-model="exceptionFilters.reason"
              :options="exceptionReasonOptions"
              class="w-full sm:w-64"
              @change="onExceptionFilterChange"
            />
            <div class="w-full sm:w-48">
              <UInput
                v-model="exceptionFilters.order_id"
                inputmode="numeric"
                :aria-label="t('payment.admin.exceptions.columns.order')"
                :placeholder="t('payment.admin.exceptions.orderIdPlaceholder')"
                class="w-full"
                @keydown.enter="onExceptionFilterChange"
              />
            </div>
            <UButton
              type="button"
              color="neutral"
              variant="outline"
              size="sm"
              @click="onExceptionFilterChange"
            >
              {{ t('common.search') }}
            </UButton>
            <div class="flex flex-1 items-center justify-end gap-2">
              <UButton
                type="button"
                color="neutral"
                variant="outline"
                square
                size="sm"
                :disabled="exceptionsLoading"
                :title="t('common.refresh')"
                @click="loadExceptions"
              >
                <Icon name="refresh" size="sm" :class="exceptionsLoading ? 'animate-spin' : ''" />
              </UButton>
            </div>
          </div>
        </div>

        <!-- Exceptions Table -->
        <div
          data-testid="stripe-exceptions-table"
          class="min-w-0 overflow-hidden rounded-xl border border-default bg-default shadow-none"
        >
          <DataTable
            :columns="exceptionColumns"
            :data="exceptions"
            :loading="exceptionsLoading"
            row-key="id"
          >
            <template #empty>
              <div class="flex flex-col items-center justify-center gap-2 py-10 text-center">
                <UIcon name="i-kubai-inbox" class="size-8 text-dimmed" aria-hidden="true" />
                <p class="text-sm text-muted">{{ t('payment.admin.exceptions.empty') }}</p>
              </div>
            </template>

            <template #cell-id="{ row: item }">
              <span class="font-mono text-xs tabular-nums text-muted">#{{ item.id }}</span>
            </template>

            <template #cell-reason="{ row: item }">
              <UBadge size="sm" variant="subtle" color="error" :title="item.reason">
                {{ stripeCodeLabel('exceptions.reasons', item.reason) }}
              </UBadge>
            </template>

            <template #cell-order_id="{ row: item }">
              <UButton
                v-if="item.order_id"
                type="button"
                variant="link"
                color="primary"
                size="xs"
                class="h-auto p-0 font-mono font-medium underline-offset-4 hover:underline"
                @click="openLinkedOrder(item.order_id)"
              >
                {{ t('payment.admin.disputes.openOrder', { id: item.order_id }) }}
              </UButton>
              <span v-else class="text-xs text-muted">
                {{ t('payment.admin.disputes.unlinkedOrder') }}
              </span>
              <div v-if="item.expected_order_ref" class="mt-0.5 break-all font-mono text-[11px] text-muted">
                {{ item.expected_order_ref }}
              </div>
            </template>

            <template #cell-amount="{ row: item }">
              <span class="font-mono text-xs font-medium tabular-nums text-highlighted">
                {{ formatMajorAmount(item.amount, item.currency) }}
              </span>
            </template>

            <template #cell-stripe_event_id="{ row: item }">
              <div class="space-y-0.5 break-all font-mono text-[11px] text-muted">
                <div v-if="item.stripe_event_id">{{ t('payment.admin.exceptions.stripeEventId') }} {{ item.stripe_event_id }}</div>
                <div v-if="item.payment_intent_id">{{ t('payment.admin.disputes.paymentIntentId') }} {{ item.payment_intent_id }}</div>
                <div v-if="item.charge_id">{{ t('payment.admin.disputes.chargeId') }} {{ item.charge_id }}</div>
              </div>
            </template>

            <template #cell-provider_instance_id="{ row: item }">
              <div class="flex flex-wrap items-center gap-1.5">
                <UBadge v-if="item.provider_instance_id === 0" size="sm" variant="subtle" color="warning">
                  {{ t('payment.admin.exceptions.ambiguousProviderBadge') }}
                </UBadge>
                <span v-else class="font-mono text-xs tabular-nums text-highlighted">#{{ item.provider_instance_id }}</span>
                <UBadge size="sm" variant="subtle" :color="item.livemode ? 'success' : 'neutral'">
                  {{
                    item.livemode
                      ? t('payment.admin.exceptions.livemodeLive')
                      : t('payment.admin.exceptions.livemodeTest')
                  }}
                </UBadge>
              </div>
              <div v-if="item.stripe_account" class="mt-0.5 break-all font-mono text-[11px] text-muted">
                {{ item.stripe_account }}
              </div>
            </template>

            <template #cell-event_at="{ row: item }">
              <div class="text-xs tabular-nums text-muted">
                <div v-if="item.event_at">{{ formatDateTime(item.event_at) }}</div>
                <div class="mt-0.5 text-[11px]">{{ formatDateTime(item.created_at) }}</div>
              </div>
            </template>
          </DataTable>
        </div>

        <Pagination
          v-if="exceptionPagination.total > 0"
          :page="exceptionPagination.page"
          :total="exceptionPagination.total"
          :page-size="exceptionPagination.page_size"
          @update:page="handleExceptionPageChange"
          @update:pageSize="handleExceptionPageSizeChange"
        />
      </template>
    </div>

    <!-- ==================== Dispute Detail & Resolve Right Drawer ==================== -->
    <USlideover
      :open="showDetailDialog"
      side="right"
      :title="t('payment.admin.disputes.detailTitle')"
      :description="t('payment.admin.disputes.subtitle')"
      :dismissible="!resolving"
      :close="!resolving"
      :ui="{
        overlay: 'bg-elevated/75 dark:bg-black/68 backdrop-blur-none',
        content: 'w-full max-w-[min(640px,100vw)]',
        body: 'pb-[max(1.5rem,env(safe-area-inset-bottom))]'
      }"
      @update:open="handleDetailOpenChange"
    >
      <template #body>
        <div :aria-label="t('payment.admin.disputes.detailTitle')">
        <div v-if="detailLoading" class="flex items-center justify-center py-12">
          <LoadingSpinner size="md" />
        </div>

        <div v-else-if="selectedDispute" class="space-y-5">
          <!-- Dispute Summary Grid -->
          <dl class="grid grid-cols-1 overflow-hidden rounded-xl border border-default bg-default sm:grid-cols-2">
            <div class="border-b border-default px-3.5 py-2.5 sm:border-r">
              <dt class="text-[11px] font-medium text-muted">{{ t('payment.admin.disputes.columns.disputeId') }}</dt>
              <dd class="mt-1 break-all font-mono text-xs font-medium text-highlighted">
                {{ selectedDispute.stripe_dispute_id }}
              </dd>
            </div>
            <div class="border-b border-default px-3.5 py-2.5">
              <dt class="text-[11px] font-medium text-muted">{{ t('payment.admin.disputes.columns.status') }}</dt>
              <dd class="mt-1">
                <UBadge
                  size="sm"
                  variant="subtle"
                  :color="disputeStatusBadgeColor(selectedDispute.status)"
                  :title="selectedDispute.status"
                >
                  {{ stripeCodeLabel('disputes.status', selectedDispute.status) }}
                </UBadge>
              </dd>
            </div>
            <div class="border-b border-default px-3.5 py-2.5 sm:border-r">
              <dt class="text-[11px] font-medium text-muted">{{ t('payment.admin.disputes.columns.amount') }}</dt>
              <dd class="mt-1 font-mono text-sm font-semibold tabular-nums text-highlighted">
                {{ formatMajorAmount(selectedDispute.amount_major, selectedDispute.currency) }}
              </dd>
            </div>
            <div class="border-b border-default px-3.5 py-2.5">
              <dt class="text-[11px] font-medium text-muted">{{ t('payment.admin.disputes.columns.restriction') }}</dt>
              <dd class="mt-1 flex flex-wrap items-center gap-1.5">
                <UBadge size="sm" variant="subtle" :color="selectedDispute.restricted ? 'error' : 'neutral'">
                  {{
                    selectedDispute.restricted
                      ? t('payment.admin.disputes.restrictedBadge')
                      : t('payment.admin.disputes.unrestrictedBadge')
                  }}
                </UBadge>
                <span v-if="selectedDispute.restriction_override" class="text-[11px] text-muted">
                  {{ t('payment.admin.disputes.overrideLabel', { value: stripeCodeLabel('disputes.overrides', selectedDispute.restriction_override) }) }}
                </span>
              </dd>
            </div>
            <div class="border-b border-default px-3.5 py-2.5 sm:border-r">
              <dt class="text-[11px] font-medium text-muted">{{ t('payment.admin.disputes.columns.order') }}</dt>
              <dd class="mt-1">
                <UButton
                  v-if="selectedDispute.order_id"
                  type="button"
                  variant="link"
                  color="primary"
                  size="xs"
                  class="h-auto p-0 font-mono font-medium underline-offset-4 hover:underline"
                  @click="openLinkedOrder(selectedDispute.order_id)"
                >
                  {{ t('payment.admin.disputes.openOrder', { id: selectedDispute.order_id }) }}
                </UButton>
                <span v-else class="text-xs text-muted">
                  {{ t('payment.admin.disputes.unlinkedOrder') }}
                </span>
              </dd>
            </div>
            <div class="border-b border-default px-3.5 py-2.5">
              <dt class="text-[11px] font-medium text-muted">{{ t('payment.admin.disputes.columns.user') }}</dt>
              <dd class="mt-1 font-mono text-xs tabular-nums text-highlighted">
                {{ selectedDispute.user_id ? `#${selectedDispute.user_id}` : '-' }}
              </dd>
            </div>
            <div class="border-b border-default px-3.5 py-2.5 sm:border-r">
              <dt class="text-[11px] font-medium text-muted">{{ t('payment.admin.disputes.chargeId') }}</dt>
              <dd class="mt-1 break-all font-mono text-xs text-highlighted">
                {{ selectedDispute.charge_id || '-' }}
              </dd>
            </div>
            <div class="border-b border-default px-3.5 py-2.5">
              <dt class="text-[11px] font-medium text-muted">{{ t('payment.admin.disputes.paymentIntentId') }}</dt>
              <dd class="mt-1 break-all font-mono text-xs text-highlighted">
                {{ selectedDispute.payment_intent_id || '-' }}
              </dd>
            </div>
            <div class="border-b border-default px-3.5 py-2.5 sm:border-r">
              <dt class="text-[11px] font-medium text-muted">{{ t('payment.admin.disputes.providerInstance') }}</dt>
              <dd class="mt-1 font-mono text-xs tabular-nums text-highlighted">
                {{ selectedDispute.provider_instance_id ?? '-' }}
              </dd>
            </div>
            <div class="border-b border-default px-3.5 py-2.5">
              <dt class="text-[11px] font-medium text-muted">{{ t('payment.admin.disputes.columns.reason') }}</dt>
              <dd class="mt-1 text-xs text-highlighted" :title="selectedDispute.reason">
                {{ stripeCodeLabel('disputes.reasons', selectedDispute.reason) }}
              </dd>
            </div>
            <div class="border-b border-default px-3.5 py-2.5 sm:border-b-0 sm:border-r">
              <dt class="text-[11px] font-medium text-muted">{{ t('payment.admin.disputes.columns.alert') }}</dt>
              <dd class="mt-1 space-y-1">
                <UBadge size="sm" variant="subtle" :color="alertStatusBadgeColor(selectedDispute.alert_status)">
                  {{ alertStatusLabel(selectedDispute.alert_status) }}
                </UBadge>
                <p
                  v-if="selectedDispute.alert_error"
                  class="whitespace-pre-line break-all text-xs text-error"
                  :title="selectedDispute.alert_error"
                >
                  {{ alertErrorLabel(selectedDispute.alert_error) }}
                </p>
              </dd>
            </div>
            <div class="px-3.5 py-2.5">
              <dt class="text-[11px] font-medium text-muted">{{ t('payment.admin.disputes.lastEventAt') }}</dt>
              <dd class="mt-1 text-xs tabular-nums text-highlighted">
                {{ selectedDispute.last_event_at ? formatDateTime(selectedDispute.last_event_at) : '-' }}
              </dd>
            </div>
          </dl>

          <!-- Resolve Action Form -->
          <form
            class="space-y-3 rounded-xl border border-default bg-muted/35 p-4"
            @submit.prevent="handleResolveDispute"
          >
            <p class="text-xs font-semibold text-highlighted">
              {{ t('payment.admin.disputes.resolveSectionTitle') }}
            </p>
            <div class="grid gap-3 sm:grid-cols-2">
              <div>
                <label class="input-label">{{ t('payment.admin.disputes.resolveActionLabel') }}</label>
                <Select v-model="resolveForm.action" :options="resolveActionOptions" />
              </div>
              <div>
                <label class="input-label" for="dispute-resolve-reason">
                  {{ t('payment.admin.disputes.resolveReasonLabel') }}
                </label>
                <UTextarea
                  id="dispute-resolve-reason"
                  v-model="resolveForm.reason"
                  data-testid="dispute-resolve-reason"
                  :rows="2"
                  :maxrows="5"
                  autoresize
                  required
                  class="w-full"
                  :placeholder="t('payment.admin.disputes.resolveReasonPlaceholder')"
                />
              </div>
            </div>
            <div class="flex justify-end">
              <UButton
                type="submit"
                color="primary"
                size="sm"
                data-testid="dispute-resolve-submit"
                :loading="resolving"
                :disabled="resolving || !detailReady || !resolveForm.reason.trim()"
              >
                {{ resolving ? t('common.submitting') : t('payment.admin.disputes.resolveSubmit') }}
              </UButton>
            </div>
          </form>

          <!-- Unified Chronological Timeline (Stripe Events & Manual Actions) -->
          <div class="border-t border-default pt-4">
            <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
              <p class="text-xs font-semibold text-highlighted">
                {{ t('payment.admin.disputes.eventsTitle') }} / {{ t('payment.admin.disputes.actionsHistoryTitle') }}
              </p>
              <div class="flex items-center gap-1.5">
                <UBadge size="xs" variant="subtle" color="info">{{ disputeEvents.length }}</UBadge>
                <UBadge
                  size="xs"
                  variant="subtle"
                  color="neutral"
                  class="bg-purple-500/10 text-purple-700 ring-purple-500/20 dark:bg-purple-400/10 dark:text-purple-300 dark:ring-purple-400/20"
                >
                  {{ disputeActions.length }}
                </UBadge>
              </div>
            </div>

            <div
              v-if="chronologicalTimeline.length === 0"
              class="flex flex-col items-center justify-center gap-2 rounded-xl border border-dashed border-default py-8 text-center"
            >
              <UIcon name="i-kubai-inbox" class="size-6 text-dimmed" aria-hidden="true" />
              <p class="text-xs text-muted">{{ t('payment.admin.disputes.noEvents') }}</p>
            </div>

            <ol v-else class="relative ml-2 mt-2 space-y-3 border-l border-default pl-4">
              <li
                v-for="entry in chronologicalTimeline"
                :key="entry.key"
                class="relative"
              >
                <span
                  :class="[
                    'absolute -left-[21px] top-1.5 size-2.5 rounded-full border-2 border-default',
                    entry.kind === 'event' ? 'bg-primary' : 'bg-purple-500',
                  ]"
                  aria-hidden="true"
                />
                <div class="rounded-lg border border-default bg-muted/25 p-3 text-xs">
                  <div class="flex flex-wrap items-center justify-between gap-2">
                    <div class="flex flex-wrap items-center gap-2">
                      <UBadge
                        size="xs"
                        variant="subtle"
                        :color="entry.kind === 'event' ? 'info' : 'neutral'"
                        :class="entry.kind === 'action'
                          ? 'bg-purple-500/10 text-purple-700 ring-purple-500/20 dark:bg-purple-400/10 dark:text-purple-300 dark:ring-purple-400/20'
                          : undefined"
                      >
                        {{
                          entry.kind === 'event'
                            ? t('payment.admin.disputes.eventsTitle')
                            : t('payment.admin.disputes.actionsHistoryTitle')
                        }}
                      </UBadge>
                      <span class="font-semibold text-highlighted" :title="entry.code">
                        {{ entry.title }}
                      </span>
                      <span v-if="entry.subtitle" class="text-muted">
                        ({{ entry.subtitle }})
                      </span>
                    </div>
                    <span class="text-[11px] tabular-nums text-muted">
                      {{ entry.timestamp ? formatDateTime(entry.timestamp) : '-' }}
                    </span>
                  </div>
                  <p v-if="entry.stripeEventId" class="mt-1 break-all font-mono text-[11px] text-muted">
                    {{ entry.stripeEventId }}
                  </p>
                  <p v-if="entry.receivedAt" class="mt-0.5 tabular-nums text-muted">
                    {{ t('payment.admin.disputes.receivedAt', { time: formatDateTime(entry.receivedAt) }) }}
                  </p>
                  <p v-if="entry.reason" class="mt-1 whitespace-pre-wrap break-words text-default">{{ entry.reason }}</p>
                  <p v-if="entry.detail" class="mt-1 break-all text-muted">{{ entry.detail }}</p>
                  <p v-if="entry.operator" class="mt-1 text-[11px] text-dimmed">
                    {{ t('payment.admin.disputes.operator', { operator: entry.operator }) }}
                  </p>
                </div>
              </li>
            </ol>
          </div>
        </div>
        </div>
      </template>
    </USlideover>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import DataTable from '@/components/common/DataTable.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Pagination from '@/components/common/Pagination.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import type { Column } from '@/components/common/types'
import { adminPaymentAPI } from '@/api/admin/payment'
import { useAppStore } from '@/stores/app'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { formatOrderDateTime } from '@/components/payment/orderUtils'
import { formatPaymentAmount } from '@/components/payment/currency'
import type {
  StripeDisputeActionLog,
  StripeDisputeDetailResponse,
  StripeDisputeEvent,
  StripeDisputeRecord,
  StripeDisputeResolveAction,
  StripeExceptionReason,
  StripePaymentException
} from '@/types/payment'

type ActiveTab = 'disputes' | 'exceptions'
type BadgeColor = 'primary' | 'secondary' | 'success' | 'info' | 'warning' | 'error' | 'neutral'

interface DisputeTimelineEntry {
  key: string
  kind: 'event' | 'action'
  timestamp: string
  sortMs: number
  title: string
  code?: string
  subtitle?: string
  stripeEventId?: string
  receivedAt?: string
  reason?: string
  detail?: string
  operator?: string
}

const EXCEPTION_REASONS: StripeExceptionReason[] = [
  'unmatched_payment_intent',
  'unsupported_stripe_account',
  'ambiguous_provider',
  'order_reference_mismatch',
  'currency_mismatch',
  'amount_mismatch',
  'charge_mismatch',
  'payment_after_expiry'
]

const DISPUTE_STATUSES = [
  'needs_response',
  'under_review',
  'appeal_needs_response',
  'appeal_under_review',
  'lost',
  'won',
  'prevented',
  'warning_needs_response',
  'warning_under_review',
  'warning_closed'
] as const

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const appStore = useAppStore()

const activeTab = ref<ActiveTab>(route.query.tab === 'exceptions' ? 'exceptions' : 'disputes')

const tabItems = computed(() => [
  {
    value: 'disputes' as ActiveTab,
    label: t('payment.admin.disputes.tabDisputes'),
    testId: 'tab-stripe-disputes',
  },
  {
    value: 'exceptions' as ActiveTab,
    label: t('payment.admin.disputes.tabExceptions'),
    testId: 'tab-stripe-exceptions',
  },
])

const disputeColumns = computed<Column[]>(() => [
  { key: 'stripe_dispute_id', label: t('payment.admin.disputes.columns.disputeId') },
  { key: 'status', label: t('payment.admin.disputes.columns.status') },
  { key: 'match_status', label: t('payment.admin.disputes.columns.match') },
  { key: 'restricted', label: t('payment.admin.disputes.columns.restriction') },
  { key: 'amount_major', label: t('payment.admin.disputes.columns.amount') },
  { key: 'reason', label: t('payment.admin.disputes.columns.reason') },
  { key: 'order_id', label: t('payment.admin.disputes.columns.order') },
  { key: 'alert_status', label: t('payment.admin.disputes.columns.alert') },
  { key: 'updated_at', label: t('payment.admin.disputes.columns.updatedAt') },
  { key: 'actions', label: t('common.actions') },
])

const exceptionColumns = computed<Column[]>(() => [
  { key: 'id', label: t('payment.admin.exceptions.columns.id') },
  { key: 'reason', label: t('payment.admin.exceptions.columns.reason') },
  { key: 'order_id', label: t('payment.admin.exceptions.columns.order') },
  { key: 'amount', label: t('payment.admin.exceptions.columns.amount') },
  { key: 'stripe_event_id', label: t('payment.admin.exceptions.columns.identifiers') },
  { key: 'provider_instance_id', label: t('payment.admin.exceptions.columns.provider') },
  { key: 'event_at', label: t('payment.admin.exceptions.columns.eventAt') },
])

// Disputes state
const disputesLoading = ref(false)
const disputes = ref<StripeDisputeRecord[]>([])
const disputeFilters = reactive({
  status: '',
  match_status: '',
  restricted: ''
})
const disputePagination = reactive({ page: 1, page_size: 20, total: 0 })

// Dispute detail & resolve drawer
const showDetailDialog = ref(false)
const detailLoading = ref(false)
const detailReady = ref(false)
let detailRequest = 0
const selectedDispute = ref<StripeDisputeRecord | null>(null)
const disputeEvents = ref<StripeDisputeEvent[]>([])
const disputeActions = ref<StripeDisputeActionLog[]>([])
const resolving = ref(false)
const resolveForm = reactive<{ action: StripeDisputeResolveAction; reason: string }>({
  action: 'release',
  reason: ''
})

// Exceptions state
const exceptionsLoading = ref(false)
const exceptions = ref<StripePaymentException[]>([])
const exceptionFilters = reactive({
  reason: '',
  order_id: ''
})
const exceptionPagination = reactive({ page: 1, page_size: 20, total: 0 })

const disputeStatusOptions = computed(() => [
  { value: '', label: t('payment.admin.disputes.allStatuses') },
  ...DISPUTE_STATUSES.map((status) => ({ value: status, label: stripeCodeLabel('disputes.status', status) }))
])

const matchStatusOptions = computed(() => [
  { value: '', label: t('payment.admin.disputes.allMatchStatuses') },
  { value: 'matched', label: t('payment.admin.disputes.matchStatus.matched') },
  { value: 'unmatched', label: t('payment.admin.disputes.matchStatus.unmatched') }
])

const restrictedOptions = computed(() => [
  { value: '', label: t('payment.admin.disputes.allRestrictions') },
  { value: 'true', label: t('payment.admin.disputes.restrictedOnly') },
  { value: 'false', label: t('payment.admin.disputes.unrestrictedOnly') }
])

const resolveActionOptions = computed(() => [
  { value: 'release', label: t('payment.admin.disputes.actions.release') },
  { value: 'restrict', label: t('payment.admin.disputes.actions.restrict') },
  { value: 'retry_alert', label: t('payment.admin.disputes.actions.retry_alert') },
  { value: 'rematch', label: t('payment.admin.disputes.actions.rematch') }
])

const exceptionReasonOptions = computed(() => [
  { value: '', label: t('payment.admin.exceptions.allReasons') },
  ...EXCEPTION_REASONS.map((reason) => ({
    value: reason,
    label: stripeCodeLabel('exceptions.reasons', reason)
  }))
])

const chronologicalTimeline = computed<DisputeTimelineEntry[]>(() => {
  const parseTs = (value?: string) => {
    if (!value) return 0
    const ms = Date.parse(value)
    return Number.isFinite(ms) ? ms : 0
  }

  const eventEntries: DisputeTimelineEntry[] = disputeEvents.value.map((evt, idx) => {
    const timestamp = evt.event_at || evt.created_at || ''
    return {
      key: `evt-${evt.id ?? evt.stripe_event_id ?? idx}`,
      kind: 'event',
      timestamp,
      sortMs: parseTs(timestamp),
      title: evt.event_type
        ? stripeCodeLabel('disputes.eventTypes', evt.event_type, evt.event_type.replace(/\./g, '_'))
        : evt.status ? stripeCodeLabel('disputes.status', evt.status) : evt.stripe_event_id || '-',
      code: evt.event_type || evt.status || undefined,
      subtitle: evt.status && evt.event_type ? stripeCodeLabel('disputes.status', evt.status) : undefined,
      stripeEventId: evt.stripe_event_id || undefined,
      receivedAt: evt.received_at || undefined,
      detail: evt.detail || undefined
    }
  })

  const actionEntries: DisputeTimelineEntry[] = disputeActions.value.map((act, idx) => {
    const timestamp = act.created_at || ''
    let subtitle: string | undefined
    if (typeof act.restricted_before === 'boolean' && typeof act.restricted_after === 'boolean') {
      const before = t(
        act.restricted_before
          ? 'payment.admin.disputes.restrictedBadge'
          : 'payment.admin.disputes.unrestrictedBadge'
      )
      const after = t(
        act.restricted_after
          ? 'payment.admin.disputes.restrictedBadge'
          : 'payment.admin.disputes.unrestrictedBadge'
      )
      subtitle = `${before} → ${after}`
    }
    const operator = act.operator || (act.actor_id ?? act.admin_user_id ? `#${act.actor_id ?? act.admin_user_id}` : undefined)
    return {
      key: `act-${act.id ?? idx}`,
      kind: 'action',
      timestamp,
      sortMs: parseTs(timestamp),
      title: stripeCodeLabel('disputes.actions', act.action),
      code: act.action,
      subtitle,
      reason: act.reason || undefined,
      operator
    }
  })

  return [...eventEntries, ...actionEntries].sort((a, b) => a.sortMs - b.sortMs)
})

function formatDateTime(value: string): string {
  return value ? formatOrderDateTime(value) : '-'
}

function formatMajorAmount(amount: number, currency: string): string {
  return `${formatPaymentAmount(amount, currency, locale.value)} ${currency.toUpperCase()}`.trim()
}

function disputeStatusBadgeColor(status: string): BadgeColor {
  if (status === 'needs_response' || status === 'appeal_needs_response' || status === 'lost') return 'error'
  if (status === 'under_review' || status === 'appeal_under_review' || status.startsWith('warning_')) return 'warning'
  if (status === 'won' || status === 'prevented') return 'success'
  return 'neutral'
}

function alertStatusBadgeColor(status: string): BadgeColor {
  if (status === 'sent') return 'success'
  if (status === 'failed') return 'error'
  return 'neutral'
}

function alertStatusLabel(status: string): string {
  return stripeCodeLabel('disputes.alertStatus', status)
}

function alertErrorLabel(error: string): string {
  return error.split('\n').map((line) => {
    const key = line.toLowerCase().replace(/ /g, '_')
    return stripeCodeLabel('disputes.alertErrors', line, key)
  }).join('\n')
}

function stripeCodeLabel(group: string, code: string, key = code): string {
  if (!code) return '-'
  const messageKey = `payment.admin.${group}.${key}`
  const label = t(messageKey)
  return label === messageKey ? code : label
}

function switchTab(tab: ActiveTab) {
  activeTab.value = tab
  void router.replace({ query: { ...route.query, tab } })
  if (tab === 'disputes') {
    void loadDisputes()
  } else {
    void loadExceptions()
  }
}

async function loadDisputes() {
  disputesLoading.value = true
  try {
    const res = await adminPaymentAPI.getDisputes({
      page: disputePagination.page,
      page_size: disputePagination.page_size,
      status: disputeFilters.status || undefined,
      match_status: disputeFilters.match_status || undefined,
      restricted: disputeFilters.restricted || undefined
    })
    disputes.value = res.data.items || []
    disputePagination.total = res.data.total || 0
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    disputesLoading.value = false
  }
}

function onDisputeFilterChange() {
  disputePagination.page = 1
  void loadDisputes()
}

function handleDisputePageChange(page: number) {
  disputePagination.page = page
  void loadDisputes()
}

function handleDisputePageSizeChange(size: number) {
  disputePagination.page_size = size
  disputePagination.page = 1
  void loadDisputes()
}

function applyDisputeDetailPayload(payload: StripeDisputeDetailResponse, fallback: StripeDisputeRecord) {
  const record = payload.dispute ?? ({
    ...fallback,
    ...payload
  } as StripeDisputeRecord)
  selectedDispute.value = record
  disputeEvents.value = Array.isArray(payload.events) ? payload.events : []
  disputeActions.value = Array.isArray(payload.actions) ? payload.actions : []
}

async function openDisputeDetail(row: StripeDisputeRecord) {
  const request = ++detailRequest
  selectedDispute.value = row
  disputeEvents.value = []
  disputeActions.value = []
  resolveForm.action = row.restricted ? 'release' : 'rematch'
  resolveForm.reason = ''
  showDetailDialog.value = true
  detailLoading.value = true
  detailReady.value = false
  try {
    const res = await adminPaymentAPI.getDispute(row.id)
    if (request !== detailRequest) return
    applyDisputeDetailPayload(res.data, row)
    detailReady.value = true
  } catch (err: unknown) {
    if (request === detailRequest) {
      appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
    }
  } finally {
    if (request === detailRequest) detailLoading.value = false
  }
}

function closeDisputeDetail() {
  if (resolving.value) return
  detailRequest++
  showDetailDialog.value = false
}

function handleDetailOpenChange(open: boolean) {
  if (!open) closeDisputeDetail()
}

async function handleResolveDispute() {
  if (!selectedDispute.value || !detailReady.value || resolving.value) return
  const reason = resolveForm.reason.trim()
  if (!reason) return

  resolving.value = true
  const current = selectedDispute.value
  try {
    const res = await adminPaymentAPI.resolveDispute(current.id, {
      action: resolveForm.action,
      reason
    })
    appStore.showSuccess(t('payment.admin.disputes.resolveSuccess'))
    resolveForm.reason = ''
    applyDisputeDetailPayload(res.data, current)
    void loadDisputes()
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    resolving.value = false
  }
}

async function loadExceptions() {
  exceptionsLoading.value = true
  try {
    const orderIdText = exceptionFilters.order_id.trim()
    const res = await adminPaymentAPI.getPaymentExceptions({
      page: exceptionPagination.page,
      page_size: exceptionPagination.page_size,
      reason: exceptionFilters.reason || undefined,
      order_id: orderIdText || undefined
    })
    exceptions.value = res.data.items || []
    exceptionPagination.total = res.data.total || 0
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    exceptionsLoading.value = false
  }
}

function onExceptionFilterChange() {
  exceptionPagination.page = 1
  void loadExceptions()
}

function handleExceptionPageChange(page: number) {
  exceptionPagination.page = page
  void loadExceptions()
}

function handleExceptionPageSizeChange(size: number) {
  exceptionPagination.page_size = size
  exceptionPagination.page = 1
  void loadExceptions()
}

function openLinkedOrder(orderId: number) {
  void router.push({ path: '/admin/orders', query: { order_id: String(orderId) } })
}

onMounted(() => {
  if (activeTab.value === 'exceptions') {
    void loadExceptions()
  } else {
    void loadDisputes()
  }
})
</script>

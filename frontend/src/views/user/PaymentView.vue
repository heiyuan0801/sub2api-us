<template>
  <AppLayout>
    <div ref="viewRoot" class="mx-auto max-w-4xl space-y-6">
      <div v-if="loading" class="flex items-center justify-center py-20">
        <div class="h-7 w-7 animate-spin rounded-full border-2 border-foreground/20 border-t-foreground"></div>
      </div>
      <template v-else>
        <!-- Tab Switcher (hide during payment and subscription confirm) -->
        <div
          v-if="tabs.length > 1 && paymentPhase === 'select' && !selectedPlan"
          class="flex gap-1 rounded-xl bg-elevated/95 p-1 ring-1 ring-default"
        >
          <button
            v-for="tab in tabs"
            :key="tab.key"
            type="button"
            class="flex-1 rounded-lg px-4 py-2 text-sm font-medium transition-colors"
            :class="activeTab === tab.key ? 'bg-default text-highlighted ring-1 ring-accented/70 shadow-none' : 'text-muted hover:text-highlighted'"
            @click="activeTab = tab.key"
          >{{ tab.label }}</button>
        </div>
        <!-- Payment in progress (shared by recharge and subscription) -->
        <template v-if="paymentPhase === 'paying'">
          <PaymentStatusPanel
            :order-id="paymentState.orderId"
            :amount="paymentState.amount"
            :pay-amount="paymentState.payAmount"
            :qr-code="paymentState.qrCode"
            :usdt-invoice="paymentState.usdtInvoice"
            :expires-at="paymentState.expiresAt"
            :payment-type="paymentState.paymentType"
            :pay-url="paymentState.payUrl"
            :order-type="paymentState.orderType"
            :currency="paymentState.currency || selectedCurrency"
            :out-trade-no="paymentState.outTradeNo"
            :mobile-alipay-deep-link="paymentState.alipayMobilePrecreateDeepLink"
            @done="onPaymentDone"
            @success="onPaymentSuccess"
            @settled="onPaymentSettled"
          />
        </template>
        <!-- Tab content (select phase) -->
        <template v-else>
          <!-- Neither top-up nor subscriptions available (balance recharge disabled via API while subscriptions are off) -->
          <div v-if="tabs.length === 0" class="card py-16 text-center">
            <p class="text-sm text-muted-foreground">{{ t('payment.billingUnavailable') }}</p>
          </div>
          <!-- Top-up Tab -->
          <template v-else-if="activeTab === 'recharge'">
            <!-- Recharge Account Card -->
            <div class="card p-5">
              <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                <div class="min-w-0">
                  <p class="text-xs font-medium text-muted-foreground">{{ t('payment.rechargeAccount') }}</p>
                  <p class="mt-1 truncate text-base font-semibold text-foreground">{{ user?.username || '' }}</p>
                </div>
                <div class="sm:text-right">
                  <p class="text-xs font-medium text-muted-foreground">{{ t('payment.currentBalance') }}</p>
                  <p
                    data-testid="current-balance-value"
                    class="mt-1 text-xl font-semibold tracking-tight tabular-nums text-emerald-600 dark:text-emerald-400"
                  >
                    ${{ Number.isFinite(user?.balance) ? user!.balance.toFixed(2) : '0.00' }}
                  </p>
                </div>
              </div>
            </div>
            <div v-if="enabledMethods.length === 0" class="card py-16 text-center">
              <p class="text-sm text-muted-foreground">{{ t('payment.notAvailable') }}</p>
            </div>
            <template v-else>
            <div class="card p-5 sm:p-6">
              <!-- 充值赠送活动文案（后台 Markdown 配置，空则不渲染） -->
              <div
                v-if="renderedBonusNotice"
                class="mb-5 rounded-lg border border-amber-500/30 bg-amber-50/80 px-4 py-3 text-sm leading-relaxed text-amber-900 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-100 [&_a]:font-medium [&_a]:underline [&_h1]:text-base [&_h1]:font-semibold [&_h2]:text-base [&_h2]:font-semibold [&_h3]:text-sm [&_h3]:font-semibold [&_ol]:my-1 [&_ol]:ml-5 [&_ol]:list-decimal [&_p]:my-1 [&_strong]:font-semibold [&_ul]:my-1 [&_ul]:ml-5 [&_ul]:list-disc"
                data-testid="recharge-bonus-notice"
                v-html="renderedBonusNotice"
              ></div>
              <!-- 首充固定赠金提示（用户具备首充资格且后台已开启时展示） -->
              <div
                v-if="showFirstRechargeBanner"
                class="mb-4 flex flex-wrap items-center gap-2 rounded-lg border border-emerald-500/30 bg-emerald-50/80 px-3.5 py-2.5 text-xs sm:text-sm text-emerald-900 dark:border-emerald-500/30 dark:bg-emerald-500/10 dark:text-emerald-100"
                data-testid="first-recharge-bonus-banner"
              >
                <span class="inline-flex shrink-0 items-center rounded-md bg-emerald-600/15 px-2 py-0.5 text-xs font-semibold text-emerald-700 dark:bg-emerald-400/20 dark:text-emerald-300">
                  {{ t('payment.rechargeBonus.firstRechargeBadge') }}
                </span>
                <span class="font-medium">
                  {{ firstRechargeBannerText }}
                </span>
              </div>
              <AmountInput
                v-model="amount"
                :amounts="quickRechargeAmounts"
                :min="globalMinAmount"
                :max="globalMaxAmount"
                :bonus-tiers="rechargeBonusTiers"
                :bonus-mode="rechargeBonusMode"
                :first-recharge-bonus="firstRechargeBonusOption"
                :multiplier="balanceRechargeMultiplier"
                :currency="inputCurrency"
              />
              <p v-if="amountError" class="mt-2 text-xs text-amber-600 dark:text-amber-400">{{ amountError }}</p>
              <div
                v-if="balanceRechargeMultiplier === 1"
                data-testid="overseas-usd-parity-note"
                class="mt-4 flex flex-wrap items-start gap-2.5 rounded-lg border border-emerald-500/20 bg-emerald-50/70 px-3.5 py-2.5 text-xs leading-relaxed text-emerald-900 dark:border-emerald-500/25 dark:bg-emerald-500/10 dark:text-emerald-100"
              >
                <span class="inline-flex shrink-0 items-center rounded-md bg-emerald-600/10 px-2 py-0.5 font-semibold text-emerald-700 dark:bg-emerald-400/15 dark:text-emerald-300">
                  {{ growthCopy.payment.parityBadge }}
                </span>
                <p class="min-w-0 flex-1 text-emerald-800 dark:text-emerald-200">
                  {{ growthCopy.payment.parityNote }}
                </p>
              </div>
            </div>
            <div v-if="enabledMethods.length >= 1" class="card p-5 sm:p-6">
              <PaymentMethodSelector
                :methods="methodOptions"
                :selected="selectedMethod"
                @select="selectedMethod = $event"
              />
              <LocalUSDTNetworkPicker
                v-if="selectedMethod === 'bepusdt_local'"
                v-model="usdtChain"
                :choices="availableChains"
              />
            </div>
            <div v-if="validAmount > 0" class="card p-5 sm:p-6">
              <div class="space-y-2.5 text-sm">
                <div class="flex items-center justify-between gap-4">
                  <span class="text-muted-foreground">{{ t('payment.paymentAmount') }}</span>
                  <span class="tabular-nums" :class="discountAmount > 0 ? 'text-muted-foreground line-through' : 'font-medium text-foreground'">{{ formatInputPaymentAmount(validAmount) }}</span>
                </div>
                <div v-if="discountAmount > 0" class="flex items-center justify-between gap-4" data-testid="recharge-discount-row">
                  <span class="text-muted-foreground">{{ t('payment.rechargeBonus.discountLabelWithPercent', { percent: formatRechargeBonusNumber(bonusQuote.percent) }) }}</span>
                  <span class="font-medium tabular-nums text-red-600 dark:text-red-400">-{{ formatInputPaymentAmount(discountAmount) }}</span>
                </div>
                <div v-if="usesExchangeRate" class="flex items-center justify-between gap-4" data-testid="recharge-exchange-rate-row">
                  <span class="text-muted-foreground">{{ t('payment.exchangeRate') }}</span>
                  <span class="tabular-nums text-foreground">1 USD = {{ formattedExchangeRate }}</span>
                </div>
                <div v-if="feeRate > 0" class="flex items-center justify-between gap-4">
                  <span class="text-muted-foreground">{{ t('payment.fee') }} ({{ feeRate }}%)</span>
                  <span class="tabular-nums text-foreground">{{ formatSelectedPaymentAmount(feeAmount) }}</span>
                </div>
                <div v-if="showActualPay" class="flex items-center justify-between gap-4 border-t border-border pt-2.5">
                  <span class="font-medium text-foreground">{{ t('payment.actualPay') }}</span>
                  <span class="text-lg font-semibold tracking-tight tabular-nums text-foreground">{{ formatSelectedPaymentAmount(totalAmount) }}</span>
                </div>
                <div v-if="showBonusRow" class="flex items-center justify-between gap-4" :class="{ 'border-t border-border pt-2.5': !showActualPay }" data-testid="recharge-bonus-row">
                  <span class="text-muted-foreground">{{ t('payment.rechargeBonus.amountLabelWithPercent', { percent: formatRechargeBonusNumber(bonusQuote.percent) }) }}</span>
                  <span class="font-medium tabular-nums text-red-600 dark:text-red-400">+${{ tierBonusAmount.toFixed(2) }}</span>
                </div>
                <div v-if="showFirstRechargeBonusRow" class="flex items-center justify-between gap-4" :class="{ 'border-t border-border pt-2.5': !showActualPay && !showBonusRow }" data-testid="first-recharge-bonus-row">
                  <span class="text-muted-foreground">
                    {{
                      bonusQuote.firstRechargeBonusPercent > 0
                        ? t('payment.rechargeBonus.firstRechargeLabelWithPercent', { percent: formatRechargeBonusNumber(bonusQuote.firstRechargeBonusPercent) })
                        : t('payment.rechargeBonus.firstRechargeLabel')
                    }}
                  </span>
                  <span class="font-medium tabular-nums text-emerald-600 dark:text-emerald-400">+${{ bonusQuote.firstRechargeBonus.toFixed(2) }}</span>
                </div>
                <div v-if="showCreditedBalance" class="flex items-center justify-between gap-4" :class="{ 'border-t border-border pt-2.5': !showActualPay && !showBonusRow && !showFirstRechargeBonusRow }" data-testid="recharge-credited-row">
                  <span class="text-muted-foreground">{{ t('payment.creditedBalance') }}</span>
                  <span class="tabular-nums" :class="bonusQuote.percent > 0 || bonusQuote.firstRechargeBonus > 0 ? 'font-semibold text-foreground' : 'text-foreground'">${{ creditedAmount.toFixed(2) }}</span>
                </div>
                <p v-if="balanceRechargeMultiplier !== 1" class="border-t border-border pt-2.5 text-xs text-muted-foreground">
                  {{ t('payment.rechargeRatePreview', { currency: selectedCurrency, usd: formatBalanceRechargeMultiplier(balanceRechargeMultiplier) }) }}
                </p>
              </div>
            </div>
            <button :class="['btn w-full py-3 text-base font-medium', paymentButtonClass]" :disabled="!canSubmit || submitting" @click="handleSubmitRecharge">
              <span v-if="submitting" class="flex items-center justify-center gap-2">
                <span class="h-4 w-4 animate-spin rounded-full border-2 border-white border-t-transparent"></span>
                {{ t('common.processing') }}
              </span>
              <span v-else class="tabular-nums">{{ t('payment.createOrder') }} {{ formatSelectedPaymentAmount(totalAmount) }}</span>
            </button>
            <AutoTopUpCard v-if="hasStripeAutoTopUp" />
            </template>
          </template>
          <!-- Subscribe Tab -->
          <template v-else-if="activeTab === 'subscription'">
            <!-- Subscription confirm (inline, replaces plan list) -->
            <template v-if="selectedPlan">
              <div class="card p-5 sm:p-6">
                <!-- Header: platform badge + plan name -->
                <div class="mb-3 flex flex-wrap items-center gap-2">
                  <span :class="['rounded-md border px-2 py-0.5 text-xs font-medium', planBadgeClass]">
                    {{ platformLabel(selectedPlan.group_platform || '') }}
                  </span>
                  <h3 class="text-lg font-semibold tracking-tight text-foreground">{{ selectedPlan.name }}</h3>
                </div>
                <!-- Price -->
                <div class="flex items-baseline gap-2 tabular-nums">
                  <span v-if="selectedPlan.original_price" class="text-sm text-muted-foreground line-through">
                    {{ formatSelectedSubscriptionPaymentAmount(selectedPlan.original_price) }}
                  </span>
                  <span :class="['text-3xl font-semibold tracking-tight', planTextClass]">{{ formatSelectedSubscriptionPaymentAmount(selectedPlan.price) }}</span>
                  <span class="text-sm text-muted-foreground">/ {{ planValiditySuffix }}</span>
                </div>
                <!-- Description -->
                <p v-if="selectedPlan.description" class="mt-2 text-sm leading-relaxed text-muted-foreground">
                  {{ selectedPlan.description }}
                </p>
                <!-- Rate + Limits grid -->
                <div class="mt-4 grid grid-cols-2 gap-3 border-t border-border pt-4">
                  <div>
                    <span class="text-xs text-muted-foreground">{{ t('payment.planCard.rate') }}</span>
                    <div class="flex items-baseline">
                      <span :class="['text-lg font-semibold tabular-nums', planTextClass]">×{{ selectedPlan.rate_multiplier ?? 1 }}</span>
                    </div>
                  </div>
                  <div v-if="planHasPeakRate(selectedPlan)">
                    <span class="text-xs text-muted-foreground">{{ t('payment.planCard.peakRate') }}</span>
                    <div class="text-sm font-semibold text-amber-700 dark:text-amber-300">
                      {{ planPeakRateLabel(selectedPlan) }}
                    </div>
                  </div>
                  <div v-if="hasRollingWindowLimit(selectedPlan)">
                    <span class="text-xs text-muted-foreground">{{ t('payment.planCard.windowLimit') }}</span>
                    <div class="text-lg font-semibold tabular-nums text-foreground">${{ selectedPlan.window_limit_usd }} / {{ selectedPlan.window_hours }}h</div>
                  </div>
                  <div v-if="selectedPlan.daily_limit_usd != null">
                    <span class="text-xs text-muted-foreground">{{ t('payment.planCard.dailyLimit') }}</span>
                    <div class="text-lg font-semibold tabular-nums text-foreground">${{ selectedPlan.daily_limit_usd }}</div>
                  </div>
                  <div v-if="selectedPlan.weekly_limit_usd != null">
                    <span class="text-xs text-muted-foreground">{{ t('payment.planCard.weeklyLimit') }}</span>
                    <div class="text-lg font-semibold tabular-nums text-foreground">${{ selectedPlan.weekly_limit_usd }}</div>
                  </div>
                  <div v-if="selectedPlan.monthly_limit_usd != null">
                    <span class="text-xs text-muted-foreground">{{ t('payment.planCard.monthlyLimit') }}</span>
                    <div class="text-lg font-semibold tabular-nums text-foreground">${{ selectedPlan.monthly_limit_usd }}</div>
                  </div>
                  <div v-if="!hasRollingWindowLimit(selectedPlan) && selectedPlan.daily_limit_usd == null && selectedPlan.weekly_limit_usd == null && selectedPlan.monthly_limit_usd == null">
                    <span class="text-xs text-muted-foreground">{{ t('payment.planCard.quota') }}</span>
                    <div class="text-lg font-semibold text-foreground">{{ t('payment.planCard.unlimited') }}</div>
                  </div>
                  <div v-if="selectedPlan.allow_balance_overflow" class="col-span-2 pt-1">
                    <span class="inline-flex items-center gap-1 rounded-full border border-emerald-500/25 bg-emerald-500/10 px-2.5 py-0.5 text-xs font-medium text-emerald-700 dark:text-emerald-400">
                      {{ t('payment.planCard.extraUsageSupported') }}
                    </span>
                  </div>
                </div>
              </div>
              <div v-if="enabledMethods.length >= 1" class="card p-5 sm:p-6">
                <PaymentMethodSelector
                  :methods="subMethodOptions"
                  :selected="selectedMethod"
                  @select="selectedMethod = $event"
                />
                <LocalUSDTNetworkPicker
                  v-if="selectedMethod === 'bepusdt_local'"
                  v-model="usdtChain"
                  :choices="availableChains"
                />
              </div>
              <div v-if="feeRate > 0 && selectedPlan.price > 0" class="card p-5 sm:p-6">
                <div class="space-y-2.5 text-sm">
                  <div class="flex items-center justify-between gap-4">
                    <span class="text-muted-foreground">{{ t('payment.amountLabel') }}</span>
                    <span class="tabular-nums text-foreground">{{ formatSelectedPaymentAmount(subPaymentAmount) }}</span>
                  </div>
                  <div class="flex items-center justify-between gap-4">
                    <span class="text-muted-foreground">{{ t('payment.fee') }} ({{ feeRate }}%)</span>
                    <span class="tabular-nums text-foreground">{{ formatSelectedPaymentAmount(subFeeAmount) }}</span>
                  </div>
                  <div class="flex items-center justify-between gap-4 border-t border-border pt-2.5">
                    <span class="font-medium text-foreground">{{ t('payment.actualPay') }}</span>
                    <span class="text-lg font-semibold tracking-tight tabular-nums text-foreground">{{ formatSelectedPaymentAmount(subTotalAmount) }}</span>
                  </div>
                </div>
              </div>
              <button :class="['btn w-full py-3 text-base font-medium', paymentButtonClass]" :disabled="!canSubmitSubscription || submitting" @click="confirmSubscribe">
                <span v-if="submitting" class="flex items-center justify-center gap-2">
                  <span class="h-4 w-4 animate-spin rounded-full border-2 border-white border-t-transparent"></span>
                  {{ t('common.processing') }}
                </span>
                <span v-else class="tabular-nums">{{ t('payment.createOrder') }} {{ formatSelectedPaymentAmount(subTotalAmount) }}</span>
              </button>
              <button class="btn btn-secondary w-full" @click="selectedPlan = null">{{ t('common.cancel') }}</button>
            </template>
            <!-- Plan list -->
            <template v-else>
              <div v-if="checkout.plans.length === 0" class="card py-16 text-center">
                <Icon name="gift" size="xl" class="mx-auto mb-3 text-muted-foreground/50" />
                <p class="text-sm text-muted-foreground">{{ t('payment.noPlans') }}</p>
              </div>
              <div v-else :class="planGridClass">
                <SubscriptionPlanCard v-for="plan in checkout.plans" :key="plan.id" :plan="plan" :active-subscriptions="activeSubscriptions" @select="selectPlan" />
              </div>
              <!-- Active subscriptions (compact, below plan list) -->
              <div v-if="activeSubscriptions.length > 0">
                <p class="mb-2 text-xs font-medium text-muted">{{ t('payment.activeSubscription') }}</p>
                <div class="space-y-2">
                  <div v-for="sub in activeSubscriptions" :key="sub.id"
                    class="flex items-center gap-3 rounded-xl border border-default bg-default px-3.5 py-2.5 shadow-none">
                    <div :class="['h-6 w-1 shrink-0 rounded-full', platformAccentBarClass(sub.group?.platform || '')]" />
                    <div class="min-w-0 flex-1">
                      <div class="flex items-center gap-1.5">
                        <span class="truncate text-xs font-semibold text-highlighted">{{ sub.group?.name || t('payment.groupFallback', { id: sub.group_id }) }}</span>
                        <span :class="['shrink-0 rounded-md px-1.5 py-0.5 text-[10px] font-medium', platformBadgeLightClass(sub.group?.platform || '')]">{{ platformLabel(sub.group?.platform || '') }}</span>
                      </div>
                      <div class="flex flex-wrap gap-x-3 text-[11px] tabular-nums text-muted">
                        <span>{{ t('payment.planCard.rate') }}: ×{{ sub.group?.rate_multiplier ?? 1 }}</span>
                        <span v-if="subscriptionHasPeakRate(sub)">{{ t('payment.planCard.peakRate') }}: {{ subscriptionPeakRateLabel(sub) }}</span>
                        <span v-if="hasRollingWindowLimit(sub.group)">{{ t('payment.planCard.windowLimit') }}: ${{ sub.group!.window_limit_usd }} / {{ sub.group!.window_hours }}h</span>
                        <span v-if="!hasRollingWindowLimit(sub.group) && sub.group?.daily_limit_usd == null && sub.group?.weekly_limit_usd == null && sub.group?.monthly_limit_usd == null">{{ t('payment.planCard.quota') }}: {{ t('payment.planCard.unlimited') }}</span>
                        <span v-if="sub.group?.allow_balance_overflow" class="text-success">{{ t('payment.planCard.extraUsageSupported') }}</span>
                        <span v-if="sub.expires_at">{{ t('userSubscriptions.daysRemaining', { days: getDaysRemaining(sub.expires_at) }) }}</span>
                        <span v-else>{{ t('userSubscriptions.noExpiration') }}</span>
                      </div>
                    </div>
                    <UBadge color="success" variant="subtle" size="xs" class="shrink-0">
                      {{ t('userSubscriptions.status.active') }}
                    </UBadge>
                  </div>
                </div>
              </div>
            </template>
          </template>
        </template>
        <div v-if="(checkout.help_text || checkout.help_image_url) && paymentPhase === 'select' && !selectedPlan" class="card p-5">
          <div class="flex flex-col items-center gap-3">
            <img v-if="checkout.help_image_url" :src="checkout.help_image_url" alt=""
              class="h-40 max-w-full cursor-pointer rounded-lg object-contain transition-opacity hover:opacity-80"
              @click="previewImage = checkout.help_image_url" />
            <div v-if="checkout.help_text" class="markdown-body w-full overflow-x-auto break-words" v-html="renderedHelpText"></div>
          </div>
        </div>
      </template>
    </div>
    <!-- Renewal Plan Selection Modal -->
    <Teleport to="body">
      <Transition name="modal">
        <div v-if="showRenewalModal" class="fixed inset-0 z-50 flex items-center justify-center bg-elevated/75 p-4 dark:bg-black/68" @click.self="closeRenewalModal">
          <div class="relative flex max-h-full w-full max-w-lg flex-col rounded-2xl border border-default bg-default p-6 shadow-(--app-shadow-dialog)">
            <!-- Close button -->
            <button class="absolute right-4 top-4 rounded-lg p-1 text-muted transition-colors hover:bg-elevated hover:text-highlighted" @click="closeRenewalModal">
              <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" /></svg>
            </button>
            <h3 class="mb-4 shrink-0 text-base font-semibold tracking-tight text-highlighted">{{ t('payment.selectPlan') }}</h3>
            <div class="min-h-0 space-y-4 overflow-y-auto">
              <SubscriptionPlanCard v-for="plan in renewalPlans" :key="plan.id" :plan="plan" :active-subscriptions="activeSubscriptions" @select="selectPlanFromModal" />
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
    <!-- Image Preview Overlay -->
    <Teleport to="body">
      <Transition name="modal">
        <div v-if="previewImage" class="fixed inset-0 z-[60] flex items-center justify-center bg-black/75 p-4" @click="previewImage = ''">
          <img :src="previewImage" alt="" class="max-h-[85vh] max-w-[90vw] rounded-xl object-contain ring-1 ring-white/15" />
        </div>
      </Transition>
    </Teleport>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import '@/styles/announcement-markdown.css'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { usePaymentStore } from '@/stores/payment'
import { useSubscriptionStore } from '@/stores/subscriptions'
import { useAppStore } from '@/stores'
import { FeatureFlags, resolveFeatureFlag } from '@/utils/featureFlags'
import { paymentAPI } from '@/api/payment'
import { extractApiErrorMessage, extractI18nErrorMessage } from '@/utils/apiError'
import { isMobileDevice } from '@/utils/device'
import { hasPeakRate, formatPeakRateWindow, serverTimezoneLabel, type PeakRateFields } from '@/utils/peak-rate'
import { hasRollingWindowLimit } from '@/utils/subscriptionQuota'
import type { SubscriptionPlan, CheckoutInfoResponse, CreateOrderResult, OrderType } from '@/types/payment'
import { formatBalanceRechargeMultiplier, formatRechargeBonusNumber, hasActiveFirstRechargeBonus, normalizeFirstRechargeBonusMode, normalizeRechargeBonusMode, normalizeRechargeBonusTiers, quoteRechargeBonus, roundRechargeAmount, type FirstRechargeBonusOption } from '@/utils/rechargeBonus'
import AppLayout from '@/components/layout/AppLayout.vue'
import AmountInput from '@/components/payment/AmountInput.vue'
import AutoTopUpCard from '@/components/payment/AutoTopUpCard.vue'
import PaymentMethodSelector from '@/components/payment/PaymentMethodSelector.vue'
import { METHOD_ORDER, getPaymentPopupFeatures, isBuiltInAlipayMethod, isBuiltInWxpayMethod } from '@/components/payment/providerConfig'
import {
  PAYMENT_RECOVERY_STORAGE_KEY,
  buildCreateOrderPayload,
  clearPaymentRecoverySnapshot,
  decidePaymentLaunch,
  getVisibleMethods,
  normalizeVisibleMethod,
  readPaymentRecoverySnapshot,
  type PaymentRecoverySnapshot,
  writePaymentRecoverySnapshot,
} from '@/components/payment/paymentFlow'
import { platformAccentBarClass, platformBadgeLightClass, platformBadgeClass, platformTextClass, platformLabel } from '@/utils/platformColors'
import SubscriptionPlanCard from '@/components/payment/SubscriptionPlanCard.vue'
import LocalUSDTNetworkPicker from '@/components/payment/LocalUSDTNetworkPicker.vue'
import PaymentStatusPanel from '@/components/payment/PaymentStatusPanel.vue'
import Icon from '@/components/icons/Icon.vue'
import { DEFAULT_PAYMENT_CURRENCY, currencySymbol, formatPaymentAmount, normalizePaymentCurrency } from '@/components/payment/currency'
import { planValiditySuffix as validitySuffixOf } from '@/components/payment/validity'
import type { PaymentMethodOption } from '@/components/payment/PaymentMethodSelector.vue'
import { buildPaymentErrorToastMessage, describePaymentScenarioError } from './paymentUx'
import { hasWechatResumeQuery, parseWechatResumeRoute, stripWechatResumeQuery } from './paymentWechatResume'
import { getGrowthCopy } from '@/features/overseas/growthCopy'

const i18n = useI18n()
const { t } = i18n
const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const paymentStore = usePaymentStore()
const subscriptionStore = useSubscriptionStore()
const appStore = useAppStore()

const user = computed(() => authStore.user)
const activeSubscriptions = computed(() => subscriptionStore.activeSubscriptions)

function getDaysRemaining(expiresAt: string): number {
  const diff = new Date(expiresAt).getTime() - Date.now()
  return Math.max(0, Math.ceil(diff / (1000 * 60 * 60 * 24)))
}

function subscriptionHasPeakRate(sub: { group?: PeakRateFields | null }): boolean {
  return hasPeakRate(sub.group)
}

function subscriptionPeakRateLabel(sub: { group?: PeakRateFields | null }): string {
  return formatPeakRateWindow(sub.group, serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset))
}

const loading = ref(true)
const submitting = ref(false)
const errorMessage = ref('')
const errorHintMessage = ref('')
const activeTab = ref<'recharge' | 'subscription'>('recharge')
const amount = ref<number | null>(null)
const selectedMethod = ref('')
const selectedPlan = ref<SubscriptionPlan | null>(null)
const previewImage = ref('')

const viewRoot = ref<HTMLElement | null>(null)
const paymentPhase = ref<'select' | 'paying'>('select')

function scrollViewToTop() {
  if (typeof window === 'undefined') return
  let node: HTMLElement | null = viewRoot.value
  while (node) {
    if (node.scrollTop > 0) node.scrollTop = 0
    node = node.parentElement
  }
  const panelBody = document.querySelector<HTMLElement>('.console-panel-body')
  if (panelBody && panelBody.scrollTop > 0) panelBody.scrollTop = 0
  if (window.scrollY > 0 && typeof window.scrollTo === 'function') {
    window.scrollTo({ top: 0, behavior: 'auto' })
  }
}

watch(paymentPhase, async (phase) => {
  if (phase === 'paying') {
    await nextTick()
    scrollViewToTop()
  }
})

interface CreateOrderOptions {
  withoutFestival?: boolean
  openid?: string
  wechatResumeToken?: string
  paymentType?: string
  isResume?: boolean
  mobileQrFallbackAttempted?: boolean
}

interface WeixinJSBridgeLike {
  invoke(
    action: string,
    payload: Record<string, unknown>,
    callback: (result: Record<string, unknown>) => void,
  ): void
}

function emptyPaymentState(): PaymentRecoverySnapshot {
  return {
    orderId: 0,
    amount: 0,
    qrCode: '',
    expiresAt: '',
    paymentType: '',
    payUrl: '',
    outTradeNo: '',
    clientSecret: '',
    intentId: '',
    currency: '',
    countryCode: '',
    paymentEnv: '',
    payAmount: 0,
    orderType: '',
    paymentMode: '',
    resumeToken: '',
    alipayMobilePrecreateDeepLink: false,
    createdAt: 0,
  }
}

function getWeixinJSBridge(): WeixinJSBridgeLike | undefined {
  return (window as Window & { WeixinJSBridge?: WeixinJSBridgeLike }).WeixinJSBridge
}

function waitForWeixinJSBridge(timeoutMs = 4000): Promise<WeixinJSBridgeLike | null> {
  const existing = getWeixinJSBridge()
  if (existing) return Promise.resolve(existing)

  return new Promise((resolve) => {
    let settled = false
    const finish = (bridge: WeixinJSBridgeLike | null) => {
      if (settled) return
      settled = true
      document.removeEventListener('WeixinJSBridgeReady', handleReady)
      document.removeEventListener('onWeixinJSBridgeReady', handleReady)
      window.clearTimeout(timer)
      resolve(bridge)
    }
    const handleReady = () => finish(getWeixinJSBridge() ?? null)
    const timer = window.setTimeout(() => finish(getWeixinJSBridge() ?? null), timeoutMs)
    document.addEventListener('WeixinJSBridgeReady', handleReady, false)
    document.addEventListener('onWeixinJSBridgeReady', handleReady, false)
  })
}

async function invokeWechatJsapiPayment(payload: Record<string, unknown>): Promise<Record<string, unknown>> {
  const bridge = await waitForWeixinJSBridge()
  if (!bridge) {
    throw new Error('WECHAT_JSAPI_UNAVAILABLE')
  }
  return new Promise((resolve) => {
    bridge.invoke('getBrandWCPayRequest', payload, (result) => resolve(result || {}))
  })
}

const paymentState = ref<PaymentRecoverySnapshot>(emptyPaymentState())

function persistRecoverySnapshot(snapshot: PaymentRecoverySnapshot) {
  if (typeof window === 'undefined' || !snapshot.orderId) return
  writePaymentRecoverySnapshot(window.localStorage, snapshot, PAYMENT_RECOVERY_STORAGE_KEY)
}

function removeRecoverySnapshot() {
  if (typeof window === 'undefined') return
  clearPaymentRecoverySnapshot(window.localStorage, PAYMENT_RECOVERY_STORAGE_KEY)
}

function resetPayment() {
  paymentPhase.value = 'select'
  paymentState.value = emptyPaymentState()
  removeRecoverySnapshot()
}

async function redirectToPaymentResult(state: PaymentRecoverySnapshot): Promise<void> {
  const query: Record<string, string | undefined> = {}
  if (state.orderId > 0) {
    query.order_id = String(state.orderId)
  }
  if (state.outTradeNo) {
    query.out_trade_no = state.outTradeNo
  }
  if (state.resumeToken) {
    query.resume_token = state.resumeToken
  }
  await router.push({
    path: '/payment/result',
    query,
  })
}

function buildWechatOAuthAuthorizeUrl(
  authorizeUrl: string,
  context: { paymentType: string; orderType: OrderType; planId?: number; orderAmount: number },
): string {
  const normalizedUrl = authorizeUrl.trim()
  if (!normalizedUrl || typeof window === 'undefined') {
    return normalizedUrl
  }

  try {
    const targetUrl = new URL(normalizedUrl, window.location.origin)
    const redirectPath = targetUrl.searchParams.get('redirect') || '/purchase'
    const redirectUrl = new URL(redirectPath, window.location.origin)
    const paymentType = normalizeVisibleMethod(context.paymentType) || context.paymentType.trim() || 'wxpay'

    redirectUrl.searchParams.set('payment_type', paymentType)
    redirectUrl.searchParams.set('order_type', context.orderType)

    if (context.planId) {
      redirectUrl.searchParams.set('plan_id', String(context.planId))
    } else {
      redirectUrl.searchParams.delete('plan_id')
    }

    if (context.orderAmount > 0) {
      redirectUrl.searchParams.set('amount', String(context.orderAmount))
    } else {
      redirectUrl.searchParams.delete('amount')
    }

    targetUrl.searchParams.set('redirect', `${redirectUrl.pathname}${redirectUrl.search}`)
    return targetUrl.toString()
  } catch {
    return normalizedUrl
  }
}

function onPaymentDone() {
  const wasSubscription = paymentState.value.orderType === 'subscription'
  resetPayment()
  selectedPlan.value = null
  if (wasSubscription) {
    subscriptionStore.fetchActiveSubscriptions(true).catch(() => {})
  }
}

async function onPaymentSuccess() {
  const completedPayment = { ...paymentState.value }
  removeRecoverySnapshot()
  authStore.refreshUser()
  if (paymentState.value.orderType === 'subscription') {
    subscriptionStore.fetchActiveSubscriptions(true).catch(() => {})
  }
  await redirectToPaymentResult(completedPayment)
}

function onPaymentSettled() {
  removeRecoverySnapshot()
}

// All checkout data from single API call
const checkout = ref<CheckoutInfoResponse>({
  methods: {}, global_min: 0, global_max: 0,
  plans: [], balance_disabled: false, balance_recharge_multiplier: 1, subscription_usd_to_cny_rate: 0, recharge_fee_rate: 0, help_text: '', help_image_url: '', stripe_publishable_key: '',
  recharge_bonus_tiers: [], recharge_bonus_mode: 'bonus', recharge_bonus_notice: '',
  first_recharge_bonus_enabled: false, first_recharge_bonus_mode: 'fixed', first_recharge_bonus_min_amount: 1, first_recharge_bonus_max_amount: 0, first_recharge_bonus_amount: 0, first_recharge_bonus_percent: 0, first_recharge_bonus_eligible: false,
})

const renderedHelpText = computed(() => DOMPurify.sanitize(
  marked.parse(checkout.value.help_text || '', { async: false, gfm: true, breaks: false }),
))

// 充值赠送活动文案：后台 Markdown 配置，空字符串时金额卡顶部不渲染
const renderedBonusNotice = computed(() => {
  const raw = (checkout.value.recharge_bonus_notice || '').trim()
  if (!raw) return ''
  return DOMPurify.sanitize(marked.parse(raw, { async: false, gfm: true, breaks: true }))
})

// 订阅功能开关（public settings 的 subscription_enabled，opt-out）。关闭后购买页只保留充值：
// 不再渲染「订阅」tab，只剩单个 tab 时顶部切换器也随之隐藏。
const subscriptionEnabled = computed(() => resolveFeatureFlag(appStore.cachedPublicSettings, FeatureFlags.subscription))

const tabs = computed(() => {
  const result: { key: 'recharge' | 'subscription'; label: string }[] = []
  if (!checkout.value.balance_disabled) result.push({ key: 'recharge', label: t('payment.tabTopUp') })
  if (subscriptionEnabled.value) result.push({ key: 'subscription', label: t('payment.tabSubscribe') })
  return result
})

// tab 列表随 checkout（balance_disabled）与订阅开关变化。当前 tab 不在列表里时收敛到第一个可用 tab，
// 两个方向都覆盖：关闭订阅 → 回到充值；仅订阅站点重新打开订阅 → 进入订阅。列表为空时模板展示不可用提示。
watch(tabs, (available) => {
  if (available.some((tab) => tab.key === activeTab.value)) return
  const leavingSubscription = activeTab.value === 'subscription'
  activeTab.value = available[0]?.key ?? 'recharge'
  if (leavingSubscription) selectedPlan.value = null
})

const visibleMethods = computed(() => getVisibleMethods(checkout.value.methods))
const enabledMethods = computed(() => Object.keys(visibleMethods.value))
const hasStripeAutoTopUp = computed(() =>
  Boolean(checkout.value.stripe_publishable_key)
  || Object.keys(checkout.value.methods || {}).some(method => method === 'stripe' || method.startsWith('stripe_'))
)
const validAmount = computed(() => amount.value ?? 0)
const balanceRechargeMultiplier = computed(() => {
  const multiplier = checkout.value.balance_recharge_multiplier
  return Number.isFinite(multiplier) && multiplier > 0 ? multiplier : 1
})
// 订阅 CNY 换算汇率（1 USD = X CNY）。0 = 未配置，订阅保持 price 直付（与后端 opt-in 条件严格镜像）。
const subscriptionUsdToCnyRate = computed(() => {
  const rate = checkout.value.subscription_usd_to_cny_rate
  return Number.isFinite(rate) && rate > 0 ? rate : 0
})
const rechargeBonusTiers = computed(() => normalizeRechargeBonusTiers(checkout.value.recharge_bonus_tiers))
const rechargeBonusMode = computed(() => normalizeRechargeBonusMode(checkout.value.recharge_bonus_mode))
const firstRechargeBonusOption = computed<FirstRechargeBonusOption>(() => ({
  enabled: checkout.value.first_recharge_bonus_enabled === true,
  eligible: checkout.value.first_recharge_bonus_eligible === true,
  mode: normalizeFirstRechargeBonusMode(checkout.value.first_recharge_bonus_mode),
  minAmount: Number(checkout.value.first_recharge_bonus_min_amount ?? 0) || 0,
  maxAmount: Number(checkout.value.first_recharge_bonus_max_amount ?? 0) || 0,
  amount: Number(checkout.value.first_recharge_bonus_amount ?? 0) || 0,
  percent: Number(checkout.value.first_recharge_bonus_percent ?? 0) || 0,
}))
const showFirstRechargeBanner = computed(() => hasActiveFirstRechargeBonus(firstRechargeBonusOption.value))
const firstRechargeBannerText = computed(() => {
  const opt = firstRechargeBonusOption.value
  const minText = formatInputPaymentAmount(opt.minAmount || 0)
  const maxAmt = Number(opt.maxAmount ?? 0) || 0
  const maxText = formatInputPaymentAmount(maxAmt)
  if (normalizeFirstRechargeBonusMode(opt.mode) === 'percent') {
    const pctText = formatRechargeBonusNumber(opt.percent || 0)
    return maxAmt > 0
      ? t('payment.rechargeBonus.firstRechargeBannerPercentRange', { min: minText, max: maxText, percent: pctText })
      : t('payment.rechargeBonus.firstRechargeBannerPercent', { min: minText, percent: pctText })
  }
  const bonusText = formatRechargeBonusNumber(opt.amount || 0)
  return maxAmt > 0
    ? t('payment.rechargeBonus.firstRechargeBannerRange', { min: minText, max: maxText, bonus: bonusText })
    : t('payment.rechargeBonus.firstRechargeBanner', { min: minText, bonus: bonusText })
})
const quickRechargeAmounts = computed(() => {
  const base = [5, 10, 25, 50, 100, 250, 500]
  const minThreshold = Number(firstRechargeBonusOption.value.minAmount ?? 0)
  if (
    showFirstRechargeBanner.value &&
    minThreshold > 0 &&
    minThreshold <= 1 &&
    (globalMinAmount.value <= 0 || globalMinAmount.value <= 1)
  ) {
    return [1, ...base]
  }
  return base
})

// Adaptive grid: center single card, 2-col for 2 plans, 3-col for 3+
const planGridClass = computed(() => {
  const n = checkout.value.plans.length
  if (n <= 2) return 'grid grid-cols-1 gap-5 sm:grid-cols-2'
  return 'grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-3'
})

// Check if an amount fits a method's [min, max]. 0 = no limit.
function amountFitsMethod(amt: number, methodType: string): boolean {
  if (amt <= 0) return true
  const ml = visibleMethods.value[methodType]
  if (!ml) return false
  if (ml.single_min > 0 && amt < ml.single_min) return false
  if (ml.single_max > 0 && amt > ml.single_max) return false
  return true
}

function methodExchangeRate(methodType: string): number {
  const ml = visibleMethods.value[methodType]
  if (!ml) return 0
  const currency = normalizePaymentCurrency(ml.currency)
  const rate = Number(ml.exchange_rate ?? 0)
  return currency === DEFAULT_PAYMENT_CURRENCY && Number.isFinite(rate) && rate > 0 ? rate : 0
}

function balanceGatewayAmountForMethod(payBase: number, methodType: string): number {
  const rate = methodExchangeRate(methodType)
  if (rate <= 0) return payBase
  return roundPaymentAmount(payBase * rate, DEFAULT_PAYMENT_CURRENCY)
}

// Visible methods decide the amount range shown to users.
const globalMinAmount = computed(() => {
  const entries = Object.entries(visibleMethods.value)
  if (entries.length === 0) return 0
  if (entries.some(([, limit]) => limit.single_min <= 0)) return 0
  return Math.min(...entries.map(([method, limit]) => {
    const rate = methodExchangeRate(method)
    return rate > 0 ? Math.ceil((limit.single_min / rate) * 100) / 100 : limit.single_min
  }))
})
const globalMaxAmount = computed(() => {
  const entries = Object.entries(visibleMethods.value)
  if (entries.length === 0) return 0
  if (entries.some(([, limit]) => limit.single_max <= 0)) return 0
  return Math.max(...entries.map(([method, limit]) => {
    const rate = methodExchangeRate(method)
    return rate > 0 ? Math.floor((limit.single_max / rate) * 100) / 100 : limit.single_max
  }))
})

// Selected method's limits (for validation and error messages)
const selectedLimit = computed(() => visibleMethods.value[selectedMethod.value])
const usdtChain = ref('')
const availableChains = computed(() => visibleMethods.value.bepusdt_local?.networks || [])
watch(availableChains, (chains) => {
  if (!chains.includes(usdtChain.value)) {
    usdtChain.value = chains.length === 1 ? chains[0] : ''
  }
}, { immediate: true })
const hasNetwork = computed(() =>
  selectedMethod.value !== 'bepusdt_local' || availableChains.value.includes(usdtChain.value)
)
const selectedCurrency = computed(() => normalizePaymentCurrency(selectedLimit.value?.currency))
const selectedExchangeRate = computed(() => methodExchangeRate(selectedMethod.value))
const usesExchangeRate = computed(() => selectedExchangeRate.value > 0)
const inputCurrency = computed(() => (usesExchangeRate.value ? 'USD' : selectedCurrency.value))
const formattedExchangeRate = computed(() => {
  const rate = selectedExchangeRate.value
  if (rate <= 0) return ''
  if (Math.abs(rate * 100 - Math.round(rate * 100)) < 1e-6) {
    return formatPaymentAmount(rate, selectedCurrency.value, localeCode.value)
  }
  return `${currencySymbol(selectedCurrency.value)}${rate.toFixed(6).replace(/0+$/, '').replace(/\.$/, '')}`
})
const localeCode = computed(() => {
  const raw = i18n.locale as unknown
  if (typeof raw === 'string') return raw
  if (raw && typeof raw === 'object' && 'value' in raw) {
    return String((raw as { value?: string }).value || '')
  }
  return undefined
})
const growthCopy = computed(() => getGrowthCopy(localeCode.value))

function currencyFractionDigits(currency: string): number {
  try {
    return new Intl.NumberFormat(undefined, {
      style: 'currency',
      currency,
    }).resolvedOptions().maximumFractionDigits ?? 2
  } catch {
    return 2
  }
}

function roundPaymentAmount(value: number, currency: string): number {
  if (!Number.isFinite(value)) return 0
  const factor = 10 ** currencyFractionDigits(currency)
  return Math.round(value * factor) / factor
}

function ceilPaymentAmount(value: number, currency: string): number {
  if (!Number.isFinite(value)) return 0
  const factor = 10 ** currencyFractionDigits(currency)
  return Math.ceil(value * factor) / factor
}

function subscriptionPaymentAmountForCurrency(value: number, currency: string, fallbackMethodRate = 0): number {
  const effectiveRate = subscriptionUsdToCnyRate.value > 0
    ? subscriptionUsdToCnyRate.value
    : (Number.isFinite(fallbackMethodRate) && fallbackMethodRate > 0 ? fallbackMethodRate : 0)
  if (effectiveRate <= 0 || currency !== DEFAULT_PAYMENT_CURRENCY) return roundPaymentAmount(value, currency)
  return roundPaymentAmount(value * effectiveRate, currency)
}

function formatInputPaymentAmount(value: number): string {
  return formatPaymentAmount(value, inputCurrency.value, localeCode.value)
}

function formatSelectedPaymentAmount(value: number): string {
  return formatPaymentAmount(value, selectedCurrency.value, localeCode.value)
}

function formatSelectedSubscriptionPaymentAmount(value: number): string {
  return formatSelectedPaymentAmount(subscriptionPaymentAmountForCurrency(value, selectedCurrency.value, selectedExchangeRate.value))
}

// 充值优惠：阈值按输入金额命中；赠金模式按到账基数（输入 × 倍率）加赠送，折扣模式按百分比减实付。
// 与后端 quoteRechargeBonus 一致；渠道限额、手续费、实付都按折后基数（payBaseAmount）计算，提交仍发送输入金额。
const bonusQuote = computed(() => quoteRechargeBonus(rechargeBonusTiers.value, validAmount.value, {
  multiplier: balanceRechargeMultiplier.value,
  mode: rechargeBonusMode.value,
  currencyDigits: currencyFractionDigits(inputCurrency.value),
  firstRechargeBonus: firstRechargeBonusOption.value,
}))
const payBaseAmount = computed(() => bonusQuote.value.payBase)
const discountAmount = computed(() => roundPaymentAmount(validAmount.value - payBaseAmount.value, inputCurrency.value))
const gatewayPayBaseAmount = computed(() => balanceGatewayAmountForMethod(payBaseAmount.value, selectedMethod.value))
const creditedAmount = computed(() => bonusQuote.value.credited)
const tierBonusAmount = computed(() =>
  bonusQuote.value.mode !== 'discount'
    ? Math.max(0, roundRechargeAmount(bonusQuote.value.bonus - bonusQuote.value.firstRechargeBonus))
    : 0
)
const showBonusRow = computed(() => tierBonusAmount.value > 0)
const showFirstRechargeBonusRow = computed(() => bonusQuote.value.firstRechargeBonus > 0)
const showCreditedBalance = computed(() =>
  balanceRechargeMultiplier.value !== 1 || bonusQuote.value.percent > 0 || bonusQuote.value.firstRechargeBonus > 0 || usesExchangeRate.value
)

const methodOptions = computed<PaymentMethodOption[]>(() =>
  enabledMethods.value.map((type) => {
    const ml = visibleMethods.value[type]
    const methodPayBase = balanceGatewayAmountForMethod(payBaseAmount.value, type)
    return {
      type,
      display_name: ml?.display_name,
      fee_rate: ml?.fee_rate ?? 0,
      available: ml?.available !== false && amountFitsMethod(methodPayBase, type),
    }
  })
)

const feeRate = computed(() => checkout.value?.recharge_fee_rate ?? 0)
const feeAmount = computed(() =>
  feeRate.value > 0 && gatewayPayBaseAmount.value > 0
    ? ceilPaymentAmount((gatewayPayBaseAmount.value * feeRate.value) / 100, selectedCurrency.value)
    : 0
)
const totalAmount = computed(() =>
  feeRate.value > 0 && gatewayPayBaseAmount.value > 0
    ? roundPaymentAmount(gatewayPayBaseAmount.value + feeAmount.value, selectedCurrency.value)
    : gatewayPayBaseAmount.value
)
const showActualPay = computed(() => feeRate.value > 0 || discountAmount.value > 0 || usesExchangeRate.value)

const amountError = computed(() => {
  if (validAmount.value <= 0) return ''
  // No method can handle this amount
  if (!enabledMethods.value.some((m) => amountFitsMethod(balanceGatewayAmountForMethod(payBaseAmount.value, m), m))) {
    return t('payment.amountNoMethod')
  }
  // Selected method can't handle this amount (but others can)
  const ml = selectedLimit.value
  if (ml) {
    if (ml.single_min > 0 && gatewayPayBaseAmount.value < ml.single_min) return t('payment.amountTooLow', { min: formatSelectedPaymentAmount(ml.single_min) })
    if (ml.single_max > 0 && gatewayPayBaseAmount.value > ml.single_max) return t('payment.amountTooHigh', { max: formatSelectedPaymentAmount(ml.single_max) })
  }
  return ''
})

const canSubmit = computed(() =>
  validAmount.value > 0
    && amountFitsMethod(gatewayPayBaseAmount.value, selectedMethod.value)
    && hasNetwork.value
    && selectedLimit.value?.available !== false
)

const subPaymentAmount = computed(() => {
  const price = selectedPlan.value?.price ?? 0
  return subscriptionPaymentAmountForCurrency(price, selectedCurrency.value, selectedExchangeRate.value)
})

const subFeeAmount = computed(() => {
  if (feeRate.value <= 0 || subPaymentAmount.value <= 0) return 0
  return ceilPaymentAmount((subPaymentAmount.value * feeRate.value) / 100, selectedCurrency.value)
})

const subTotalAmount = computed(() => {
  if (feeRate.value <= 0 || subPaymentAmount.value <= 0) return subPaymentAmount.value
  return roundPaymentAmount(subPaymentAmount.value + subFeeAmount.value, selectedCurrency.value)
})

function subscriptionTotalAmountForCurrency(value: number, currency: string, fallbackMethodRate = 0): number {
  const paymentAmount = subscriptionPaymentAmountForCurrency(value, currency, fallbackMethodRate)
  if (feeRate.value <= 0 || paymentAmount <= 0) return paymentAmount
  const fee = ceilPaymentAmount((paymentAmount * feeRate.value) / 100, currency)
  return roundPaymentAmount(paymentAmount + fee, currency)
}

// Subscription-specific: method options based on gateway pay amount
const subMethodOptions = computed<PaymentMethodOption[]>(() => {
  const price = selectedPlan.value?.price ?? 0
  return enabledMethods.value.map((type) => {
    const ml = visibleMethods.value[type]
    const currency = normalizePaymentCurrency(ml?.currency)
    return {
      type,
      display_name: ml?.display_name,
      fee_rate: ml?.fee_rate ?? 0,
      available: ml?.available !== false && amountFitsMethod(subscriptionTotalAmountForCurrency(price, currency, methodExchangeRate(type)), type),
    }
  })
})

const canSubmitSubscription = computed(() =>
  selectedPlan.value !== null
    && amountFitsMethod(subTotalAmount.value, selectedMethod.value)
    && hasNetwork.value
    && selectedLimit.value?.available !== false
)

// Auto-switch to first available method when current selection can't handle the amount
watch(() => [payBaseAmount.value, selectedMethod.value] as const, ([amt, method]) => {
  if (amt <= 0 || amountFitsMethod(balanceGatewayAmountForMethod(amt, method), method)) return
  const available = enabledMethods.value.find((m) => amountFitsMethod(balanceGatewayAmountForMethod(amt, m), m))
  if (available) selectedMethod.value = available
})

// Payment button class: follows selected payment method color
const paymentButtonClass = computed(() => {
  const m = selectedMethod.value
  if (!m) return 'btn-primary'
  if (isBuiltInAlipayMethod(m)) return 'btn-alipay'
  if (isBuiltInWxpayMethod(m)) return 'btn-wxpay'
  if (m === 'stripe') return 'btn-stripe'
  if (m === 'airwallex') return 'btn-airwallex'
  if (m === 'waffo') return 'btn-waffo'
  return 'btn-primary'
})

// Subscription confirm: platform accent colors (clean card, no gradient)
const planBadgeClass = computed(() => platformBadgeClass(selectedPlan.value?.group_platform || ''))
const planTextClass = computed(() => platformTextClass(selectedPlan.value?.group_platform || ''))

// Renewal modal state
const showRenewalModal = ref(false)
const renewGroupId = ref<number | null>(null)
const renewalPlans = computed(() => {
  if (renewGroupId.value == null) return []
  return checkout.value.plans.filter(p => p.group_id === renewGroupId.value)
})

const planValiditySuffix = computed(() => {
  if (!selectedPlan.value) return ''
  return validitySuffixOf(selectedPlan.value, t)
})

function planHasPeakRate(plan: SubscriptionPlan): boolean {
  return hasPeakRate(plan)
}

function planPeakRateLabel(plan: SubscriptionPlan): string {
  return formatPeakRateWindow(plan, serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset))
}

function selectPlan(plan: SubscriptionPlan) {
  selectedPlan.value = plan
  errorMessage.value = ''
}

function selectPlanFromModal(plan: SubscriptionPlan) {
  showRenewalModal.value = false
  renewGroupId.value = null
  selectedPlan.value = plan
  errorMessage.value = ''
}

function closeRenewalModal() {
  showRenewalModal.value = false
  renewGroupId.value = null
}

async function handleSubmitRecharge() {
  if (!canSubmit.value || submitting.value) return
  await createOrder(validAmount.value, 'balance')
}

async function confirmSubscribe() {
  if (!selectedPlan.value || submitting.value) return
  await createOrder(selectedPlan.value.price, 'subscription', selectedPlan.value.id)
}

async function createOrder(orderAmount: number, orderType: OrderType, planId?: number, options: CreateOrderOptions = {}) {
  submitting.value = true
  errorMessage.value = ''
  errorHintMessage.value = ''
  const requestType = normalizeVisibleMethod(options.paymentType || selectedMethod.value) || options.paymentType || selectedMethod.value
  try {
    const payload = buildCreateOrderPayload({
      amount: orderAmount,
      paymentType: requestType,
      orderType,
      planId,
      origin: typeof window !== 'undefined' ? window.location.origin : '',
      isMobile: isMobileDevice(),
      isWechatBrowser: typeof window !== 'undefined' && /MicroMessenger/i.test(window.navigator.userAgent),
      forceQRCode: !!(checkout.value.alipay_force_qrcode && normalizeVisibleMethod(requestType) === 'alipay'),
      mobilePrecreateDeepLink: checkout.value.alipay_mobile_precreate_deep_link === true,
    })
    if (requestType === 'bepusdt_local') payload.usdt_chain = usdtChain.value
    if (options.withoutFestival) Object.assign(payload, { without_festival: true })
    if (options.openid) {
      payload.openid = options.openid
    }
    if (options.wechatResumeToken) {
      payload.wechat_resume_token = options.wechatResumeToken
    }

    const result = await paymentStore.createOrder(payload) as CreateOrderResult & { resume_token?: string }
    const openWindow = (url: string) => {
      const win = window.open(url, 'paymentPopup', getPaymentPopupFeatures())
      if (!win || win.closed) {
        window.location.href = url
      }
    }
    const visibleMethod = normalizeVisibleMethod(requestType) || requestType
    // When user clicks the dedicated Stripe button, leave method blank so the
    // landing page renders Stripe's full Payment Element (card/link/alipay/wxpay).
    const stripeMethod = visibleMethod === 'stripe'
      ? ''
      : visibleMethod === 'wxpay' ? 'wechat_pay' : 'alipay'
    const stripeRouteUrl = result.client_secret && visibleMethod !== 'airwallex'
      ? router.resolve({
        path: '/payment/stripe',
        query: {
          order_id: String(result.order_id),
          method: stripeMethod || undefined,
          resume_token: result.resume_token || undefined,
        },
      }).href
      : ''
    const airwallexRouteUrl = result.client_secret && result.intent_id
      ? router.resolve({
        path: '/payment/airwallex',
        query: {
          order_id: String(result.order_id),
          out_trade_no: result.out_trade_no || undefined,
          resume_token: result.resume_token || undefined,
        },
      }).href
      : ''
    const decision = decidePaymentLaunch(result, {
      visibleMethod,
      orderType,
      isMobile: isMobileDevice(),
      isWechatBrowser: typeof window !== 'undefined' && /MicroMessenger/i.test(window.navigator.userAgent),
      forceQRCode: !!(checkout.value.alipay_force_qrcode && visibleMethod === 'alipay'),
      mobilePrecreateDeepLink: checkout.value.alipay_mobile_precreate_deep_link === true,
      stripePopupUrl: stripeRouteUrl,
      stripeRouteUrl,
      airwallexRouteUrl,
    })

    if (decision.kind === 'wechat_oauth' && decision.oauth?.authorize_url) {
      window.location.href = buildWechatOAuthAuthorizeUrl(decision.oauth.authorize_url, {
        paymentType: visibleMethod,
        orderType,
        planId,
        orderAmount,
      })
      return
    }

    if (decision.kind === 'unhandled') {
      applyScenarioError({ reason: 'UNHANDLED_PAYMENT_SCENARIO' }, visibleMethod)
      return
    }

    paymentState.value = decision.paymentState
    paymentPhase.value = 'paying'
    persistRecoverySnapshot(decision.recovery)

    if (decision.kind === 'stripe_popup') {
      openWindow(decision.paymentState.payUrl)
      return
    }
    if (decision.kind === 'stripe_route') {
      window.location.href = decision.paymentState.payUrl
      return
    }
    if (decision.kind === 'airwallex_route') {
      window.location.href = decision.paymentState.payUrl
      return
    }
    if (decision.kind === 'wechat_jsapi' && decision.jsapi) {
      try {
        const jsapiResult = await invokeWechatJsapiPayment(decision.jsapi as Record<string, unknown>)
        const errMsg = String(jsapiResult.err_msg || '').toLowerCase()
        if (errMsg.includes('cancel')) {
          appStore.showInfo(t('payment.qr.cancelled'))
          resetPayment()
        } else if (errMsg && !errMsg.includes('ok')) {
          resetPayment()
          const fallbackApplied = await attemptMobileQrFallback(
            { reason: 'WECHAT_JSAPI_FAILED', message: errMsg },
            {
              orderAmount,
              orderType,
              planId,
              paymentType: visibleMethod,
              attempted: options.mobileQrFallbackAttempted === true,
            },
          )
          if (!fallbackApplied) {
            applyScenarioError({ reason: 'WECHAT_JSAPI_FAILED', message: errMsg }, visibleMethod)
          }
        } else {
          const resultState = { ...decision.paymentState }
          resetPayment()
          await redirectToPaymentResult(resultState)
        }
      } catch (err: unknown) {
        resetPayment()
        const fallbackApplied = await attemptMobileQrFallback(err, {
          orderAmount,
          orderType,
          planId,
          paymentType: visibleMethod,
          attempted: options.mobileQrFallbackAttempted === true,
        })
        if (!fallbackApplied) {
          throw err
        }
      }
      return
    }
    if (decision.kind === 'redirect_waiting' && decision.paymentState.payUrl) {
      if (isMobileDevice()) {
        window.location.href = decision.paymentState.payUrl
        return
      }
      openWindow(decision.paymentState.payUrl)
    }
  } catch (err: unknown) {
    const apiErr = err as Record<string, unknown>
    if (orderType === 'balance' && !options.withoutFestival && apiErr.reason === 'FESTIVAL_BUDGET' &&
      window.confirm(t('festival.payment.budgetFallbackConfirm'))) {
      return await createOrder(orderAmount, orderType, planId, { ...options, withoutFestival: true })
    }
    if (apiErr.reason === 'TOO_MANY_PENDING') {
      const metadata = apiErr.metadata as Record<string, unknown> | undefined
      errorMessage.value = t('payment.errors.tooManyPending', { max: metadata?.max || '' })
      errorHintMessage.value = ''
    } else if (apiErr.reason === 'CANCEL_RATE_LIMITED') {
      errorMessage.value = t('payment.errors.cancelRateLimited')
      errorHintMessage.value = ''
    } else if (await attemptMobileQrFallback(err, {
      orderAmount,
      orderType,
      planId,
      paymentType: requestType,
      attempted: options.mobileQrFallbackAttempted === true,
    })) {
      return
    } else {
      const handled = applyScenarioError(
        err,
        normalizeVisibleMethod(options.paymentType || selectedMethod.value) || selectedMethod.value,
      )
      if (!handled) {
        errorMessage.value = extractI18nErrorMessage(err, t, 'payment.errors', extractApiErrorMessage(err, t('payment.result.failed')))
        errorHintMessage.value = ''
      }
      if (handled) {
        return
      }
    }
    appStore.showError(buildPaymentErrorToastMessage(errorMessage.value, errorHintMessage.value))
  } finally {
    submitting.value = false
  }
}

interface MobileQrFallbackContext {
  orderAmount: number
  orderType: OrderType
  planId?: number
  paymentType: string
  attempted: boolean
}

function shouldFallbackToDesktopQr(err: unknown, paymentMethod: string, attempted: boolean): boolean {
  if (attempted || !isMobileDevice()) {
    return false
  }

  const normalizedMethod = normalizeVisibleMethod(paymentMethod) || paymentMethod
  const reason = typeof err === 'object' && err && 'reason' in err && typeof err.reason === 'string'
    ? err.reason
    : ''
  const message = err instanceof Error
    ? err.message
    : (typeof err === 'object' && err && 'message' in err && typeof err.message === 'string'
      ? err.message
      : '')
  const normalizedMessage = message.toLowerCase()

  if (normalizedMethod === 'wxpay') {
    return reason === 'WECHAT_H5_NOT_AUTHORIZED'
      || reason === 'WECHAT_PAYMENT_MP_NOT_CONFIGURED'
      || reason === 'WECHAT_JSAPI_FAILED'
      || reason === 'PAYMENT_GATEWAY_ERROR'
      || reason === 'UNHANDLED_PAYMENT_SCENARIO'
      || normalizedMessage.includes('weixinjsbridge is unavailable')
      || normalizedMessage.includes('wechat_jsapi_unavailable')
  }

  if (normalizedMethod === 'alipay') {
    return reason === 'PAYMENT_GATEWAY_ERROR' || reason === 'UNHANDLED_PAYMENT_SCENARIO'
  }

  return false
}

async function attemptMobileQrFallback(err: unknown, context: MobileQrFallbackContext): Promise<boolean> {
  if (!shouldFallbackToDesktopQr(err, context.paymentType, context.attempted)) {
    return false
  }

  try {
    const visibleMethod = normalizeVisibleMethod(context.paymentType) || context.paymentType
    const payload = buildCreateOrderPayload({
      amount: context.orderAmount,
      paymentType: visibleMethod,
      orderType: context.orderType,
      planId: context.planId,
      origin: typeof window !== 'undefined' ? window.location.origin : '',
      isMobile: false,
      isWechatBrowser: false,
    })
    const result = await paymentStore.createOrder(payload) as CreateOrderResult & { resume_token?: string }
    const stripeMethod = visibleMethod === 'wxpay' ? 'wechat_pay' : 'alipay'
    const stripeRouteUrl = result.client_secret
      ? router.resolve({
        path: '/payment/stripe',
        query: {
          order_id: String(result.order_id),
          method: stripeMethod,
          resume_token: result.resume_token || undefined,
        },
      }).href
      : ''
    const decision = decidePaymentLaunch(result, {
      visibleMethod,
      orderType: context.orderType,
      isMobile: false,
      isWechatBrowser: false,
      stripePopupUrl: stripeRouteUrl,
      stripeRouteUrl,
    })

    if (decision.kind !== 'qr_waiting' || !decision.paymentState.qrCode) {
      return false
    }

    errorMessage.value = ''
    errorHintMessage.value = ''
    paymentState.value = decision.paymentState
    paymentPhase.value = 'paying'
    persistRecoverySnapshot(decision.recovery)
    appStore.showWarning(t('payment.errors.mobilePaymentFallbackToQr'))
    return true
  } catch {
    return false
  }
}

function applyScenarioError(err: unknown, paymentMethod: string): boolean {
  const descriptor = describePaymentScenarioError(err, {
    paymentMethod,
    isMobile: isMobileDevice(),
    isWechatBrowser: typeof window !== 'undefined' && /MicroMessenger/i.test(window.navigator.userAgent),
  })
  if (!descriptor) {
    errorMessage.value = ''
    errorHintMessage.value = ''
    return false
  }
  errorMessage.value = t(descriptor.messageKey)
  errorHintMessage.value = descriptor.hintKey ? t(descriptor.hintKey) : ''
  appStore.showError(buildPaymentErrorToastMessage(errorMessage.value, errorHintMessage.value))
  return true
}

async function resumeWechatPaymentFromQuery() {
  const resume = parseWechatResumeRoute(route.query, checkout.value.plans, validAmount.value)
  if (!resume) {
    return
  }

  selectedMethod.value = resume.paymentType
  if (resume.orderType === 'balance' && resume.orderAmount > 0) {
    amount.value = resume.orderAmount
  }
  if (resume.orderType === 'subscription' && resume.planId) {
    selectedPlan.value = checkout.value.plans.find(plan => plan.id === resume.planId) ?? null
  }

  await router.replace({ path: route.path, query: stripWechatResumeQuery(route.query) })

  if (resume.wechatResumeToken) {
    await createOrder(0, resume.orderType, resume.planId, {
      wechatResumeToken: resume.wechatResumeToken,
      paymentType: resume.paymentType,
      isResume: true,
    })
    return
  }

  if (resume.orderAmount > 0 && resume.openid) {
    await createOrder(resume.orderAmount, resume.orderType, resume.planId, {
      openid: resume.openid,
      paymentType: resume.paymentType,
      isResume: true,
    })
  }
}

async function reopenLocalOrder(id: number) {
  try {
    const { data: order } = await paymentAPI.getOrder(id)
    if (
      order.payment_type !== 'bepusdt_local'
      || order.status !== 'PENDING'
      || !order.usdt_invoice
      || !(Date.parse(order.expires_at) > Date.now())
    ) {
      throw new Error('Order unavailable')
    }
    const decision = decidePaymentLaunch({
      order_id: order.id,
      out_trade_no: order.out_trade_no,
      amount: order.amount,
      pay_amount: order.pay_amount,
      fee_rate: order.fee_rate,
      currency: order.currency,
      expires_at: order.expires_at,
      usdt_invoice: order.usdt_invoice,
    }, { visibleMethod: 'bepusdt_local', orderType: order.order_type, isMobile: isMobileDevice() })
    if (decision.kind !== 'qr_waiting') throw new Error('Missing payment instructions')
    paymentState.value = decision.paymentState
    paymentPhase.value = 'paying'
    persistRecoverySnapshot(decision.recovery)
  } catch {
    removeRecoverySnapshot()
    appStore.showError(t('usdt.local.unavailable'))
  }
}

onMounted(async () => {
  try {
    const res = await paymentAPI.getCheckoutInfo()
    checkout.value = res.data
    if (enabledMethods.value.length) {
      const order: readonly string[] = METHOD_ORDER
      const sorted = [...enabledMethods.value].sort((a, b) => {
        const ai = order.indexOf(a)
        const bi = order.indexOf(b)
        return (ai === -1 ? 999 : ai) - (bi === -1 ? 999 : bi)
      })
      selectedMethod.value = sorted[0]
    }
    if (typeof window !== 'undefined') {
      if (hasWechatResumeQuery(route.query)) {
        removeRecoverySnapshot()
      }
      const routeResumeToken = typeof route.query.resume_token === 'string'
        ? route.query.resume_token
        : typeof route.query.wechat_resume_token === 'string'
          ? route.query.wechat_resume_token
          : undefined
      const restored = readPaymentRecoverySnapshot(
        window.localStorage.getItem(PAYMENT_RECOVERY_STORAGE_KEY),
        { resumeToken: routeResumeToken },
      )
      const linkedOrder = typeof route.query.usdt_order === 'string' && /^\d+$/.test(route.query.usdt_order)
        ? Number(route.query.usdt_order)
        : 0
      if (linkedOrder && !hasWechatResumeQuery(route.query)) {
        await reopenLocalOrder(linkedOrder)
        await router.replace({ query: { ...route.query, usdt_order: undefined } })
      } else if (restored?.paymentType === 'bepusdt_local') {
        await reopenLocalOrder(restored.orderId)
      } else if (restored) {
        paymentState.value = restored
        paymentPhase.value = 'paying'
        const restoredMethod = normalizeVisibleMethod(restored.paymentType)
          || (visibleMethods.value[restored.paymentType] ? restored.paymentType : '')
        if (restoredMethod) {
          selectedMethod.value = restoredMethod
        }
      } else {
        removeRecoverySnapshot()
      }
    }
    await resumeWechatPaymentFromQuery()
    // Notice links can select only plans present in this user's checkout catalog.
    const linkedPlanId = typeof route.query.plan_id === 'string' && /^[1-9][0-9]*$/.test(route.query.plan_id)
      ? Number(route.query.plan_id)
      : 0
    if (subscriptionEnabled.value && paymentPhase.value === 'select' && !hasWechatResumeQuery(route.query) && linkedPlanId) {
      activeTab.value = 'subscription'
      selectedPlan.value = checkout.value.plans.find(plan => plan.id === linkedPlanId) ?? null
      if (!selectedPlan.value) appStore.showError(t('operations.planUnavailable'))
    }
    // balance_disabled → the tabs watcher above moves activeTab to the subscription tab (when enabled).
    // Handle renewal navigation: ?tab=subscription&group=123 (ignored when subscriptions are disabled)
    if (!linkedPlanId && route.query.tab === 'subscription' && subscriptionEnabled.value) {
      activeTab.value = 'subscription'
      if (route.query.group) {
        const groupId = Number(route.query.group)
        const groupPlans = checkout.value.plans.filter(p => p.group_id === groupId)
        if (groupPlans.length === 1) {
          selectedPlan.value = groupPlans[0]
        } else if (groupPlans.length > 1) {
          renewGroupId.value = groupId
          showRenewalModal.value = true
        }
      }
    }
  } catch (err: unknown) { appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error'))) }
  finally { loading.value = false }
  // Fetch active subscriptions (uses cache, non-blocking); skipped when the subscription feature is off
  if (subscriptionEnabled.value) {
    subscriptionStore.fetchActiveSubscriptions().catch(() => {})
  }
})
</script>

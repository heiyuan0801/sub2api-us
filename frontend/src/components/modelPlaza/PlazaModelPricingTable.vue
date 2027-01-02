<template>
  <div class="plaza-pricing-table" :class="isDesktopViewport ? 'overflow-x-auto' : ''" :style="accentStyle">
    <!-- 移动端（< 768px）：卡片视图，避免宽表在手机屏上裁切实付/官方参考价/倍率 -->
    <div
      v-if="!isDesktopViewport"
      class="divide-y divide-default tabular-nums"
      data-testid="plaza-mobile-cards"
    >
      <article
        v-for="row in sortedRows"
        :key="`mobile:${row.key}`"
        class="space-y-2.5 px-3.5 py-3.5 sm:px-4"
        data-testid="plaza-mobile-card"
      >
        <!-- 顶部：模型名 + 操作 + 徽章 + 生效倍率 -->
        <div class="flex items-start justify-between gap-2.5">
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-1.5">
              <template v-if="row.toolSpec">
                <span class="inline-flex min-w-0 flex-wrap items-center gap-1.5">
                  <span
                    class="inline-flex items-center rounded bg-sky-500/12 px-1.5 py-0.5 font-mono text-xs font-semibold tracking-wide text-sky-700 ring-1 ring-inset ring-sky-500/20 dark:bg-sky-400/15 dark:text-sky-300 dark:ring-sky-400/25"
                  >
                    {{ row.toolSpec.method }}
                  </span>
                  <button
                    v-if="modelDetails"
                    type="button"
                    class="plaza-model-btn wrap-anywhere text-left font-mono text-sm font-semibold text-highlighted"
                    :aria-label="t('publicSite.models.priceDetailsLabel', { model: row.model.name })"
                    @click="emit('selectModel', row.model)"
                  >
                    {{ row.toolSpec.path }}
                  </button>
                  <span v-else class="wrap-anywhere font-mono text-sm font-semibold text-highlighted">
                    {{ row.toolSpec.path }}
                  </span>
                  <span class="rounded-md bg-elevated px-1.5 py-0.5 text-xs font-medium text-default">
                    {{ t(row.toolSpec.titleKey) }}
                  </span>
                  <button
                    type="button"
                    class="plaza-row-action"
                    :title="t('modelPlaza.table.copyModelId', { model: row.model.name })"
                    :aria-label="t('modelPlaza.table.copyModelId', { model: row.model.name })"
                    @click="handleCopyModelId(row.model.name)"
                  >
                    <Icon
                      v-if="copiedModel === row.model.name"
                      name="check"
                      size="xs"
                      class="text-emerald-600 dark:text-emerald-400"
                      aria-hidden="true"
                    />
                    <Icon v-else name="copy" size="xs" aria-hidden="true" />
                  </button>
                </span>
              </template>
              <span v-else class="inline-flex min-w-0 items-center gap-1">
                <button
                  v-if="modelDetails"
                  type="button"
                  class="plaza-model-btn wrap-anywhere text-left text-sm font-semibold text-highlighted"
                  :aria-label="t('publicSite.models.priceDetailsLabel', { model: row.model.name })"
                  @click="emit('selectModel', row.model)"
                >
                  {{ row.model.name }}
                </button>
                <span v-else class="wrap-anywhere text-sm font-semibold text-highlighted">{{ row.model.name }}</span>
                <button
                  type="button"
                  class="plaza-row-action"
                  :title="t('modelPlaza.table.copyModelId', { model: row.model.name })"
                  :aria-label="t('modelPlaza.table.copyModelId', { model: row.model.name })"
                  @click="handleCopyModelId(row.model.name)"
                >
                  <Icon
                    v-if="copiedModel === row.model.name"
                    name="check"
                    size="xs"
                    class="text-emerald-600 dark:text-emerald-400"
                    aria-hidden="true"
                  />
                  <Icon v-else name="copy" size="xs" aria-hidden="true" />
                </button>
                <RouterLink
                  v-if="modelDetails"
                  :to="modelPagePath(row.model.name)"
                  class="plaza-row-action"
                  data-testid="offer-model-link"
                  :title="t('publicSite.modelPage.openDedicatedPage', { model: row.model.name })"
                  :aria-label="t('publicSite.modelPage.openDedicatedPage', { model: row.model.name })"
                  @pointerenter="prefetchPath(modelPagePath(row.model.name))"
                  @focus="prefetchPath(modelPagePath(row.model.name))"
                >
                  <Icon name="externalLink" size="xs" aria-hidden="true" />
                </RouterLink>
              </span>
              <span
                v-if="row.videoVendor"
                :class="[
                  'inline-flex items-center rounded-md px-1.5 py-0.5 text-xs font-medium',
                  row.videoVendor.badgeClass
                ]"
                data-testid="plaza-video-vendor-badge"
              >
                {{ getVideoVendorLabel(row.videoVendor, activeLocale) }}
              </span>
              <span
                v-if="platform && row.model.platform !== platform"
                :class="[
                  'inline-flex items-center rounded-md px-1.5 py-0.5 text-xs font-medium',
                  platformBadgeLightClass(row.model.platform)
                ]"
              >
                {{ platformLabel(row.model.platform) }}
              </span>
              <span
                v-if="row.billingMode !== BILLING_MODE_TOKEN"
                class="rounded-md bg-muted px-1.5 py-0.5 text-xs font-medium text-muted"
              >
                {{ row.billingModeLabel }}
              </span>
              <span
                v-if="row.model.official_pricing?.custom"
                class="rounded-md bg-emerald-50 px-1.5 py-0.5 text-xs font-medium text-emerald-700 dark:bg-emerald-900/20 dark:text-emerald-300"
                :title="t('modelPlaza.table.customReferenceHint')"
              >
                {{ t('modelPlaza.table.customReference') }}
              </span>
              <span
                v-if="row.model.long_context_basis === 'marginal'"
                class="rounded-md bg-muted px-1.5 py-0.5 text-xs font-medium text-muted"
                :title="t('modelPlaza.table.tierHintMarginal')"
              >
                {{ t('modelPlaza.table.marginalBadge') }}
              </span>
              <span
                v-for="([effort, multiplier]) in row.reasoningMultipliers"
                :key="effort"
                class="rounded-md bg-amber-50 px-1.5 py-0.5 text-xs font-medium text-amber-700 dark:bg-amber-900/20 dark:text-amber-300"
                :title="t('modelPlaza.table.reasoningMultiplierHint', { effort, multiplier })"
                :data-reasoning-effort="effort"
              >
                {{ t('modelPlaza.table.reasoningMultiplierBadge', { effort, multiplier }) }}
              </span>
            </div>
            <div
              v-if="row.toolSpec"
              class="mt-1 flex flex-wrap items-center gap-x-1.5 gap-y-0.5 text-[11px] leading-4 text-dimmed"
              data-testid="plaza-tool-billing-label"
            >
              <span>{{ t('modelPlaza.table.billingLabel') }}:</span>
              <code class="rounded bg-elevated px-1.5 py-px font-mono text-[10.5px] text-muted">{{ row.model.name }}</code>
            </div>
            <div
              v-if="row.videoMeta"
              class="mt-1.5 flex flex-wrap items-center gap-1 text-[11px] leading-4"
              data-testid="plaza-video-capabilities"
            >
              <span
                v-if="row.videoMeta.durationRange"
                class="rounded bg-elevated px-1.5 py-0.5 font-mono text-muted"
              >
                {{ row.videoMeta.durationRange }}
              </span>
              <span
                v-if="row.videoMeta.resolutions.length"
                class="rounded bg-elevated px-1.5 py-0.5 font-mono text-muted"
              >
                {{ row.videoMeta.resolutions.join(' / ') }}
              </span>
              <span
                v-if="row.videoRefSummary"
                class="rounded bg-elevated px-1.5 py-0.5 text-muted"
                :title="row.videoRefTooltip"
              >
                {{ row.videoRefSummary }}
              </span>
              <span
                v-if="row.videoMeta.firstLastFrame === true"
                class="rounded bg-sky-500/12 px-1.5 py-0.5 font-medium text-sky-700 dark:bg-sky-500/20 dark:text-sky-300"
                :title="row.videoMeta.firstLastFrameNote || t('modelPlaza.table.videoFirstLastFrame')"
              >
                {{ t('modelPlaza.table.videoFirstLastFrameShort') }}
              </span>
              <span
                v-if="row.videoMeta.videoEditExtend === true"
                class="rounded bg-violet-500/12 px-1.5 py-0.5 font-medium text-violet-700 dark:bg-violet-500/20 dark:text-violet-300"
                :title="row.videoMeta.videoEditExtendNote || t('modelPlaza.table.videoEditExtend')"
              >
                {{ t('modelPlaza.table.videoEditExtendShort') }}
              </span>
            </div>
            <p
              v-if="row.videoMeta?.refVideoBillingNote"
              class="mt-1 text-[11px] leading-4 text-dimmed"
            >
              {{ row.videoMeta.refVideoBillingNote }}
            </p>
          </div>

          <!-- 右上角倍率 + Save XX% -->
          <div v-if="!pricesOnly" class="flex shrink-0 flex-col items-end gap-1">
            <div class="whitespace-nowrap rounded-md bg-elevated px-2 py-0.5 text-right font-mono text-xs" data-testid="plaza-mobile-rate">
              <span v-if="row.usesIndependentMediaRate" class="font-bold text-default">{{ row.requestRate }}x</span>
              <template v-else-if="hasCustomRate">
                <span class="mr-1 text-dimmed line-through">{{ rateMultiplier }}x</span>
                <span class="font-bold text-primary">{{ effectiveRate }}x</span>
              </template>
              <span v-else class="font-bold text-default">{{ effectiveRate }}x</span>
            </div>
            <span
              v-if="row.savingsBadgeText"
              class="plaza-savings-pill"
              data-testid="plaza-savings-badge"
            >
              {{ row.savingsBadgeText }}
            </span>
          </div>
        </div>

        <!-- 分时倍率芯片:优惠时段展示折后倍率,高峰时段仅展示「高峰 + 时间段」不显示倍率 -->
        <div v-if="row.timeGroups.length" class="flex flex-wrap gap-1">
          <span
            v-for="g in row.timeGroups"
            :key="g.multiplier"
            :class="[
              'inline-flex flex-wrap items-center gap-x-1 rounded-md px-1.5 py-0.5 text-xs font-medium leading-4',
              g.rate > effectiveRate
                ? 'bg-rose-50 text-rose-700 dark:bg-rose-900/20 dark:text-rose-300'
                : 'bg-emerald-50 text-emerald-700 dark:bg-emerald-900/20 dark:text-emerald-300'
            ]"
            :title="timePricingHint(row.model, g)"
          >
            <span v-if="g.multiplier < 1" class="font-mono font-bold">{{ g.rate }}x</span>
            <span v-else class="font-semibold">{{ t('modelPlaza.table.timePricingPeak') }}</span>
            <span v-if="row.model.time_pricing?.weekdays_only">{{ t('modelPlaza.table.timePricingWeekdays') }}</span>
            <span class="font-mono">{{ g.windows.join(' · ') }}</span>
          </span>
        </div>

        <!-- 实付价格区 -->
        <div class="pz-bg space-y-2 rounded-xl px-3 py-2.5">
          <div class="flex items-baseline justify-between gap-2">
            <span class="pz-title text-xs font-semibold">{{ t('modelPlaza.table.paidPrice') }}</span>
            <span v-if="row.billingMode === BILLING_MODE_TOKEN" class="pz-unit text-[11px]">
              {{ unitPerMillionLabel(row.paidCurrency) }}
            </span>
          </div>

          <template v-if="row.billingMode === BILLING_MODE_TOKEN">
            <!-- 阶梯价 -->
            <div v-if="row.paidIntervals.length" class="space-y-1.5">
              <div
                v-for="(iv, idx) in row.paidIntervals"
                :key="idx"
                class="rounded-lg bg-default/70 px-2.5 py-1.5 text-xs"
              >
                <div class="flex flex-wrap items-center justify-between gap-x-3 gap-y-1">
                  <span class="font-medium text-dimmed" :title="row.tierHint">{{ pricingTierLabel(iv) }}</span>
                  <div class="flex flex-wrap items-center gap-x-3 gap-y-0.5 font-mono font-semibold text-highlighted">
                    <span class="whitespace-nowrap">
                      <span class="mr-1 font-sans text-[11px] font-normal text-dimmed">{{ t('modelPlaza.table.input') }}</span>
                      {{ paidPerMillion(row.model, iv.input_price) }}
                    </span>
                    <span class="whitespace-nowrap">
                      <span class="mr-1 font-sans text-[11px] font-normal text-dimmed">{{ t('modelPlaza.table.output') }}</span>
                      {{ paidPerMillion(row.model, iv.output_price) }}
                    </span>
                  </div>
                </div>
                <div
                  v-if="row.hasPaidTierCache && hasIntervalCache(iv)"
                  class="mt-1 flex flex-wrap items-center gap-x-2 gap-y-0.5 font-mono text-[11px] text-default"
                >
                  <span class="whitespace-nowrap">
                    <span class="font-sans text-dimmed">{{ t('modelPlaza.table.cacheWriteShort') }}</span>
                    {{ paidPerMillion(row.model, iv.cache_write_price) }}
                  </span>
                  <span v-if="iv.cache_write_1h_price != null" class="whitespace-nowrap text-dimmed">
                    (1h <span class="text-default">{{ paidPerMillion(row.model, iv.cache_write_1h_price) }}</span>)
                  </span>
                  <span v-if="iv.cache_write_12h_price != null" class="whitespace-nowrap text-dimmed">
                    (12h <span class="text-default">{{ paidPerMillion(row.model, iv.cache_write_12h_price) }}</span>)
                  </span>
                  <span class="whitespace-nowrap">
                    <span class="font-sans text-dimmed">{{ t('modelPlaza.table.cacheReadShort') }}</span>
                    {{ paidPerMillion(row.model, iv.cache_read_price) }}
                  </span>
                </div>
              </div>
              <div
                v-if="!row.hasPaidTierCache && row.hasCachePricing"
                class="flex flex-wrap items-center gap-x-2.5 gap-y-1 rounded-lg bg-default/55 px-2.5 py-1.5 font-mono text-xs text-default"
              >
                <span class="font-sans text-[11px] text-dimmed">{{ t('modelPlaza.table.cache') }}:</span>
                <span class="whitespace-nowrap">
                  <span class="mr-1 font-sans text-dimmed">{{ t('modelPlaza.table.cacheWrite') }}</span>
                  {{ paidPerMillion(row.model, row.model.pricing?.cache_write_price) }}
                </span>
                <span v-if="row.model.pricing?.cache_write_1h_price != null" class="whitespace-nowrap text-[11px] text-dimmed">
                  (1h <span class="text-default">{{ paidPerMillion(row.model, row.model.pricing.cache_write_1h_price) }}</span>)
                </span>
                <span v-if="row.model.pricing?.cache_write_12h_price != null" class="whitespace-nowrap text-[11px] text-dimmed">
                  (12h <span class="text-default">{{ paidPerMillion(row.model, row.model.pricing.cache_write_12h_price) }}</span>)
                </span>
                <span class="whitespace-nowrap">
                  <span class="mr-1 font-sans text-dimmed">{{ t('modelPlaza.table.cacheRead') }}</span>
                  {{ paidPerMillion(row.model, row.model.pricing?.cache_read_price) }}
                </span>
              </div>
            </div>

            <!-- 平价 token 模式 -->
            <template v-else>
              <div class="grid grid-cols-2 gap-2 text-xs">
                <div class="rounded-lg bg-default/70 px-2.5 py-1.5">
                  <div class="text-[11px] text-dimmed">{{ t('modelPlaza.table.input') }}</div>
                  <div class="mt-0.5 font-mono text-sm font-semibold text-highlighted">
                    {{ paidPerMillion(row.model, row.model.pricing?.input_price) }}
                  </div>
                </div>
                <div class="rounded-lg bg-default/70 px-2.5 py-1.5">
                  <div class="text-[11px] text-dimmed">{{ t('modelPlaza.table.output') }}</div>
                  <div class="mt-0.5 font-mono text-sm font-semibold text-highlighted">
                    {{ paidPerMillion(row.model, row.model.pricing?.output_price) }}
                  </div>
                </div>
              </div>
              <div
                v-if="row.hasCachePricing"
                class="flex flex-wrap items-center gap-x-2.5 gap-y-1 rounded-lg bg-default/55 px-2.5 py-1.5 font-mono text-xs text-default"
              >
                <span class="font-sans text-[11px] text-dimmed">{{ t('modelPlaza.table.cache') }}:</span>
                <span class="whitespace-nowrap">
                  <span class="mr-1 font-sans text-dimmed">{{ t('modelPlaza.table.cacheWrite') }}</span>
                  {{ paidPerMillion(row.model, row.model.pricing?.cache_write_price) }}
                </span>
                <span v-if="row.model.pricing?.cache_write_1h_price != null" class="whitespace-nowrap text-[11px] text-dimmed">
                  (1h <span class="text-default">{{ paidPerMillion(row.model, row.model.pricing.cache_write_1h_price) }}</span>)
                </span>
                <span v-if="row.model.pricing?.cache_write_12h_price != null" class="whitespace-nowrap text-[11px] text-dimmed">
                  (12h <span class="text-default">{{ paidPerMillion(row.model, row.model.pricing.cache_write_12h_price) }}</span>)
                </span>
                <span class="whitespace-nowrap">
                  <span class="mr-1 font-sans text-dimmed">{{ t('modelPlaza.table.cacheRead') }}</span>
                  {{ paidPerMillion(row.model, row.model.pricing?.cache_read_price) }}
                </span>
              </div>
            </template>
          </template>

          <!-- 按次 / 按图 / 按秒模式 -->
          <template v-else>
            <div v-if="row.requestIntervals.length" class="flex flex-wrap items-center gap-1.5">
              <span
                v-for="(iv, idx) in row.requestIntervals"
                :key="idx"
                class="inline-flex items-center gap-1 rounded-md bg-default/80 px-2 py-0.5 font-mono text-xs text-highlighted"
              >
                <span class="font-sans text-dimmed">{{ pricingTierLabel(iv) }}</span>
                {{ paidRequestPrice(row.model, iv.per_request_price) }}<span class="font-sans text-dimmed">{{ tierPerUnitSuffix(row, iv) }}</span>
              </span>
              <span
                v-if="row.model.pricing?.per_request_price != null"
                class="inline-flex items-center gap-1 rounded-md bg-default/80 px-2 py-0.5 font-mono text-xs text-highlighted"
              >
                <span class="font-sans text-dimmed">{{ t('admin.channels.form.defaultPrices') }}</span>
                {{ paidRequestPrice(row.model, row.model.pricing.per_request_price) }}
                <span class="font-sans text-dimmed">{{ row.perUnitSuffix }}</span>
              </span>
            </div>
            <div v-else-if="row.model.pricing?.per_request_price != null" class="flex items-baseline gap-1">
              <span class="font-mono text-sm font-semibold text-highlighted">
                {{ paidRequestPrice(row.model, row.model.pricing.per_request_price) }}
              </span>
              <span class="text-xs text-dimmed">{{ row.perUnitSuffix }}</span>
            </div>
            <span v-else class="text-xs text-dimmed">-</span>
          </template>
        </div>

        <!-- 官方参考价区（仅在非 pricesOnly 且有同口径官方价时展示） -->
        <div
          v-if="!pricesOnly && row.hasMobileOfficialPricing && row.model.official_pricing"
          class="space-y-1.5 rounded-xl bg-elevated/55 px-3 py-2 text-xs text-muted"
          data-testid="plaza-mobile-official"
        >
          <div class="flex items-baseline justify-between gap-2 text-[11px] text-dimmed">
            <span class="font-medium">{{ t('modelPlaza.table.officialPrice') }}</span>
            <span v-if="row.billingMode === BILLING_MODE_TOKEN">{{ unitPerMillionLabel(row.officialCurrency) }}</span>
          </div>

          <template v-if="row.billingMode === BILLING_MODE_TOKEN">
            <div v-if="row.officialIntervals.length" class="space-y-1.5">
              <div
                v-for="(iv, idx) in row.officialIntervals"
                :key="idx"
                class="space-y-0.5 font-mono text-[11px]"
              >
                <div class="flex flex-wrap items-center justify-between gap-x-3 gap-y-0.5">
                  <span class="font-sans text-dimmed" :title="t('modelPlaza.table.tierHint')">{{ pricingTierLabel(iv) }}</span>
                  <div class="flex flex-wrap items-center gap-x-2.5 gap-y-0.5">
                    <span class="whitespace-nowrap">
                      <span class="mr-1 font-sans text-dimmed">{{ t('modelPlaza.table.input') }}</span>
                      <span :class="{ 'plaza-official-struck': isTierOfficialDiscounted(row, idx, 'input') }">{{ official(row.model, iv.input_price) }}</span>
                    </span>
                    <span class="whitespace-nowrap">
                      <span class="mr-1 font-sans text-dimmed">{{ t('modelPlaza.table.output') }}</span>
                      <span :class="{ 'plaza-official-struck': isTierOfficialDiscounted(row, idx, 'output') }">{{ official(row.model, iv.output_price) }}</span>
                    </span>
                  </div>
                </div>
                <div
                  v-if="row.hasOfficialTierCache && hasIntervalCache(iv)"
                  class="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-[11px]"
                >
                  <span class="whitespace-nowrap">
                    <span class="font-sans text-dimmed">{{ t('modelPlaza.table.cacheWriteShort') }}</span>
                    {{ official(row.model, iv.cache_write_price) }}
                  </span>
                  <span v-if="iv.cache_write_1h_price != null" class="whitespace-nowrap text-dimmed">
                    (1h <span class="text-muted">{{ official(row.model, iv.cache_write_1h_price) }}</span>)
                  </span>
                  <span v-if="iv.cache_write_12h_price != null" class="whitespace-nowrap text-dimmed">
                    (12h <span class="text-muted">{{ official(row.model, iv.cache_write_12h_price) }}</span>)
                  </span>
                  <span class="whitespace-nowrap">
                    <span class="font-sans text-dimmed">{{ t('modelPlaza.table.cacheReadShort') }}</span>
                    {{ official(row.model, iv.cache_read_price) }}
                  </span>
                </div>
              </div>
              <div
                v-if="!row.hasOfficialTierCache && row.hasOfficialCache"
                class="flex flex-wrap items-center gap-x-2.5 gap-y-0.5 pt-0.5 font-mono text-[11px]"
              >
                <span class="whitespace-nowrap">
                  <span class="mr-1 font-sans text-dimmed">{{ t('modelPlaza.table.cacheWrite') }}</span>{{ official(row.model, row.model.official_pricing.cache_write_price) }}
                </span>
                <span v-if="row.model.official_pricing.cache_write_1h_price != null" class="whitespace-nowrap text-dimmed">
                  (1h <span class="text-muted">{{ official(row.model, row.model.official_pricing.cache_write_1h_price) }}</span>)
                </span>
                <span v-if="row.model.official_pricing.cache_write_12h_price != null" class="whitespace-nowrap text-dimmed">
                  (12h <span class="text-muted">{{ official(row.model, row.model.official_pricing.cache_write_12h_price) }}</span>)
                </span>
                <span class="whitespace-nowrap">
                  <span class="mr-1 font-sans text-dimmed">{{ t('modelPlaza.table.cacheRead') }}</span>{{ official(row.model, row.model.official_pricing.cache_read_price) }}
                </span>
              </div>
            </div>

            <div v-else class="flex flex-wrap items-center gap-x-2.5 gap-y-1 font-mono text-xs">
              <span class="whitespace-nowrap">
                <span class="mr-1 font-sans text-dimmed">{{ t('modelPlaza.table.input') }}</span>
                <span :class="{ 'plaza-official-struck': row.isFlatOfficialInputDiscounted }">{{ official(row.model, row.model.official_pricing.input_price) }}</span>
              </span>
              <span class="whitespace-nowrap">
                <span class="mr-1 font-sans text-dimmed">{{ t('modelPlaza.table.output') }}</span>
                <span :class="{ 'plaza-official-struck': row.isFlatOfficialOutputDiscounted }">{{ official(row.model, row.model.official_pricing.output_price) }}</span>
              </span>
              <template v-if="row.hasOfficialCache">
                <span class="whitespace-nowrap">
                  <span class="mr-1 font-sans text-dimmed">{{ t('modelPlaza.table.cacheWrite') }}</span>{{ official(row.model, row.model.official_pricing.cache_write_price) }}
                </span>
                <span v-if="row.model.official_pricing.cache_write_1h_price != null" class="whitespace-nowrap text-[11px] text-dimmed">
                  (1h <span class="text-muted">{{ official(row.model, row.model.official_pricing.cache_write_1h_price) }}</span>)
                </span>
                <span v-if="row.model.official_pricing.cache_write_12h_price != null" class="whitespace-nowrap text-[11px] text-dimmed">
                  (12h <span class="text-muted">{{ official(row.model, row.model.official_pricing.cache_write_12h_price) }}</span>)
                </span>
                <span class="whitespace-nowrap">
                  <span class="mr-1 font-sans text-dimmed">{{ t('modelPlaza.table.cacheRead') }}</span>{{ official(row.model, row.model.official_pricing.cache_read_price) }}
                </span>
              </template>
            </div>
          </template>

          <div v-else-if="row.model.official_pricing.per_request_price != null" class="flex items-baseline gap-1">
            <span
              class="font-mono text-xs font-medium text-default"
              :class="{ 'plaza-official-struck': row.isFlatOfficialRequestDiscounted }"
            >
              {{ officialRequestPrice(row.model, row.model.official_pricing.per_request_price) }}
            </span>
            <span class="text-[11px] text-dimmed">{{ row.perUnitSuffix }}</span>
          </div>
        </div>
      </article>
    </div>

    <!-- 桌面端（>= 768px）：发丝线 Studio 平面表 -->
    <table
      v-else
      class="w-full table-auto border-collapse text-sm tabular-nums"
      :class="pricesOnly ? 'min-w-[490px]' : 'min-w-[980px]'"
    >
      <colgroup>
        <col :class="pricesOnly ? 'w-[34%]' : 'w-[26%]'" />
        <col :class="pricesOnly ? 'w-[20%]' : 'w-[10%]'" />
        <col :class="pricesOnly ? 'w-[20%]' : 'w-[8%]'" />
        <col :class="pricesOnly ? 'w-[26%]' : 'w-[15%]'" />
        <col v-if="!pricesOnly" class="w-[10%]" />
        <col v-if="!pricesOnly" class="w-[8%]" />
        <col v-if="!pricesOnly" class="w-[14%]" />
        <col v-if="!pricesOnly" class="w-[9%]" />
      </colgroup>
      <thead>
        <tr class="text-xs font-semibold uppercase tracking-wider text-muted">
          <th
            rowspan="2"
            class="min-w-[240px] whitespace-nowrap border-r border-muted py-2.5 pl-5 pr-4 text-left align-middle"
          >
            {{ t('modelPlaza.table.model') }}
          </th>
          <th colspan="3" class="pz-bg px-3 pt-2 text-center">
            <div class="pz-title whitespace-nowrap border-b pb-2 font-semibold">
              {{ t('modelPlaza.table.paidPrice') }}
              <span v-if="hasTokenModels" class="pz-unit ml-1 normal-case font-normal">{{ paidHeaderUnitPerMillion }}</span>
            </div>
          </th>
          <th
            v-if="!pricesOnly"
            colspan="3"
            class="border-l border-muted px-3 pt-2 text-center"
          >
            <div class="whitespace-nowrap border-b border-default pb-2 text-dimmed">
              {{ t('modelPlaza.table.officialPrice') }}
              <span v-if="hasTokenModels" class="ml-1 normal-case font-normal text-dimmed">{{ officialHeaderUnitPerMillion }}</span>
            </div>
          </th>
          <th
            v-if="!pricesOnly"
            rowspan="2"
            class="whitespace-nowrap border-l border-muted py-2.5 pl-3 pr-5 text-right align-middle"
          >
            {{ t('modelPlaza.table.rate') }}
          </th>
        </tr>
        <tr class="border-b border-default text-left text-[11px] font-medium uppercase leading-4 tracking-wide text-dimmed">
          <th class="pz-bg whitespace-nowrap px-3 py-2 font-medium">{{ t('modelPlaza.table.input') }}</th>
          <th class="pz-bg whitespace-nowrap px-3 py-2 font-medium">{{ t('modelPlaza.table.output') }}</th>
          <th class="pz-bg whitespace-nowrap px-3 py-2 font-medium">{{ t('modelPlaza.table.cache') }}</th>
          <template v-if="!pricesOnly">
            <th class="whitespace-nowrap border-l border-muted px-3 py-2 font-medium">
              {{ t('modelPlaza.table.input') }}
            </th>
            <th class="whitespace-nowrap px-3 py-2 font-medium">{{ t('modelPlaza.table.output') }}</th>
            <th class="whitespace-nowrap px-3 py-2 font-medium">{{ t('modelPlaza.table.cache') }}</th>
          </template>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="row in sortedRows"
          :key="row.key"
          class="border-b border-muted transition-colors last:border-b-0 hover:bg-elevated/50"
        >
          <!-- 模型名 + 1-click Copy + 可爬取 /models/:modelId 图标链接 + 徽章 + 分时芯片 -->
          <td class="border-r border-muted py-3 pl-5 pr-4 align-middle">
            <div class="min-w-[228px] max-w-[320px]">
              <div class="flex flex-wrap items-center gap-1.5">
                <template v-if="row.toolSpec">
                  <span class="inline-flex min-w-0 flex-wrap items-center gap-1.5">
                    <span
                      class="inline-flex items-center rounded bg-sky-500/12 px-1.5 py-0.5 font-mono text-[10px] font-semibold tracking-wide text-sky-700 ring-1 ring-inset ring-sky-500/20 dark:bg-sky-400/15 dark:text-sky-300 dark:ring-sky-400/25"
                    >
                      {{ row.toolSpec.method }}
                    </span>
                    <button
                      v-if="modelDetails"
                      type="button"
                      class="plaza-model-btn font-mono text-[13px] font-semibold leading-5 text-highlighted"
                      :aria-label="t('publicSite.models.priceDetailsLabel', { model: row.model.name })"
                      @click="emit('selectModel', row.model)"
                    >
                      {{ row.toolSpec.path }}
                    </button>
                    <span v-else class="font-mono text-[13px] font-semibold leading-5 text-highlighted">
                      {{ row.toolSpec.path }}
                    </span>
                    <span class="rounded-md bg-elevated px-1.5 py-0.5 text-[10px] font-medium text-default">
                      {{ t(row.toolSpec.titleKey) }}
                    </span>
                    <button
                      type="button"
                      class="plaza-row-action"
                      :title="t('modelPlaza.table.copyModelId', { model: row.model.name })"
                      :aria-label="t('modelPlaza.table.copyModelId', { model: row.model.name })"
                      @click="handleCopyModelId(row.model.name)"
                    >
                      <Icon
                        v-if="copiedModel === row.model.name"
                        name="check"
                        size="xs"
                        class="text-emerald-600 dark:text-emerald-400"
                        aria-hidden="true"
                      />
                      <Icon v-else name="copy" size="xs" aria-hidden="true" />
                    </button>
                  </span>
                </template>
                <span v-else class="inline-flex min-w-0 items-center gap-1">
                  <button
                    v-if="modelDetails"
                    type="button"
                    class="plaza-model-btn wrap-anywhere text-left font-medium leading-5 text-highlighted"
                    :aria-label="t('publicSite.models.priceDetailsLabel', { model: row.model.name })"
                    @click="emit('selectModel', row.model)"
                  >
                    {{ row.model.name }}
                  </button>
                  <span v-else class="wrap-anywhere font-medium leading-5 text-highlighted">{{ row.model.name }}</span>
                  <button
                    type="button"
                    class="plaza-row-action"
                    :title="t('modelPlaza.table.copyModelId', { model: row.model.name })"
                    :aria-label="t('modelPlaza.table.copyModelId', { model: row.model.name })"
                    @click="handleCopyModelId(row.model.name)"
                  >
                    <Icon
                      v-if="copiedModel === row.model.name"
                      name="check"
                      size="xs"
                      class="text-emerald-600 dark:text-emerald-400"
                      aria-hidden="true"
                    />
                    <Icon v-else name="copy" size="xs" aria-hidden="true" />
                  </button>
                  <RouterLink
                    v-if="modelDetails"
                    :to="modelPagePath(row.model.name)"
                    class="plaza-row-action"
                    data-testid="offer-model-link"
                    :title="t('publicSite.modelPage.openDedicatedPage', { model: row.model.name })"
                    :aria-label="t('publicSite.modelPage.openDedicatedPage', { model: row.model.name })"
                    @pointerenter="prefetchPath(modelPagePath(row.model.name))"
                    @focus="prefetchPath(modelPagePath(row.model.name))"
                  >
                    <Icon name="externalLink" size="xs" aria-hidden="true" />
                  </RouterLink>
                </span>
                <span
                  v-if="row.videoVendor"
                  :class="[
                    'inline-flex whitespace-nowrap items-center rounded-md px-1.5 py-0.5 text-[10px] font-medium',
                    row.videoVendor.badgeClass
                  ]"
                  data-testid="plaza-video-vendor-badge"
                >
                  {{ getVideoVendorLabel(row.videoVendor, activeLocale) }}
                </span>
                <span
                  v-if="platform && row.model.platform !== platform"
                  :class="[
                    'inline-flex whitespace-nowrap items-center rounded-md px-1.5 py-0.5 text-[10px] font-medium',
                    platformBadgeLightClass(row.model.platform)
                  ]"
                >
                  {{ platformLabel(row.model.platform) }}
                </span>
                <span
                  v-if="row.billingMode !== BILLING_MODE_TOKEN"
                  class="whitespace-nowrap rounded-md bg-muted px-1.5 py-0.5 text-[10px] font-medium text-muted"
                >
                  {{ row.billingModeLabel }}
                </span>
                <span
                  v-if="row.model.official_pricing?.custom"
                  class="whitespace-nowrap rounded-md bg-emerald-50 px-1.5 py-0.5 text-[11px] font-medium text-emerald-700 dark:bg-emerald-900/20 dark:text-emerald-300"
                  :title="t('modelPlaza.table.customReferenceHint')"
                >
                  {{ t('modelPlaza.table.customReference') }}
                </span>
                <span
                  v-if="row.model.long_context_basis === 'marginal'"
                  class="whitespace-nowrap rounded-md bg-muted px-1.5 py-0.5 text-[10px] font-medium text-muted"
                  :title="t('modelPlaza.table.tierHintMarginal')"
                >
                  {{ t('modelPlaza.table.marginalBadge') }}
                </span>
                <span
                  v-for="([effort, multiplier]) in row.reasoningMultipliers"
                  :key="effort"
                  class="whitespace-nowrap rounded-md bg-amber-50 px-1.5 py-0.5 text-[10px] font-medium text-amber-700 dark:bg-amber-900/20 dark:text-amber-300"
                  :title="t('modelPlaza.table.reasoningMultiplierHint', { effort, multiplier })"
                  :data-reasoning-effort="effort"
                >
                  {{ t('modelPlaza.table.reasoningMultiplierBadge', { effort, multiplier }) }}
                </span>
              </div>
              <div
                v-if="row.toolSpec"
                class="mt-1 flex flex-wrap items-center gap-x-1.5 gap-y-0.5 text-[11px] leading-4 text-dimmed"
                data-testid="plaza-tool-billing-label"
              >
                <span>{{ t('modelPlaza.table.billingLabel') }}:</span>
                <code class="rounded bg-elevated px-1.5 py-px font-mono text-[10.5px] text-muted">{{ row.model.name }}</code>
              </div>
              <div
                v-if="row.videoMeta"
                class="mt-1.5 flex flex-wrap items-center gap-1 text-[10.5px] leading-4"
                data-testid="plaza-video-capabilities"
              >
                <span
                  v-if="row.videoMeta.durationRange"
                  class="rounded bg-elevated px-1.5 py-px font-mono text-muted"
                >
                  {{ row.videoMeta.durationRange }}
                </span>
                <span
                  v-if="row.videoMeta.resolutions.length"
                  class="rounded bg-elevated px-1.5 py-px font-mono text-muted"
                >
                  {{ row.videoMeta.resolutions.join(' / ') }}
                </span>
                <span
                  v-if="row.videoRefSummary"
                  class="rounded bg-elevated px-1.5 py-px text-muted"
                  :title="row.videoRefTooltip"
                >
                  {{ row.videoRefSummary }}
                </span>
                <span
                  v-if="row.videoMeta.firstLastFrame === true"
                  class="rounded bg-sky-500/12 px-1.5 py-px font-medium text-sky-700 dark:bg-sky-500/20 dark:text-sky-300"
                  :title="row.videoMeta.firstLastFrameNote || t('modelPlaza.table.videoFirstLastFrame')"
                >
                  {{ t('modelPlaza.table.videoFirstLastFrameShort') }}
                </span>
                <span
                  v-if="row.videoMeta.videoEditExtend === true"
                  class="rounded bg-violet-500/12 px-1.5 py-px font-medium text-violet-700 dark:bg-violet-500/20 dark:text-violet-300"
                  :title="row.videoMeta.videoEditExtendNote || t('modelPlaza.table.videoEditExtend')"
                >
                  {{ t('modelPlaza.table.videoEditExtendShort') }}
                </span>
              </div>
              <p
                v-if="row.videoMeta?.refVideoBillingNote"
                class="mt-0.5 text-[10.5px] leading-4 text-dimmed"
              >
                {{ row.videoMeta.refVideoBillingNote }}
              </p>
              <!-- 分时倍率:相同倍率的时段合并成一个芯片,优惠时段展示折后倍率,高峰时段仅展示「高峰 + 时间段」不显示倍率 -->
              <div v-if="row.timeGroups.length" class="mt-1.5 flex flex-wrap gap-1" data-testid="plaza-time-pricing">
                <span
                  v-for="g in row.timeGroups"
                  :key="g.multiplier"
                  data-testid="plaza-time-chip"
                  :class="[
                    'inline-flex flex-wrap items-center gap-x-1 rounded-md px-1.5 py-0.5 text-xs font-medium leading-4',
                    g.rate > effectiveRate
                      ? 'bg-rose-50 text-rose-700 dark:bg-rose-900/20 dark:text-rose-300'
                      : 'bg-emerald-50 text-emerald-700 dark:bg-emerald-900/20 dark:text-emerald-300'
                  ]"
                  :title="timePricingHint(row.model, g)"
                >
                  <span v-if="g.multiplier < 1" class="font-mono font-bold">{{ g.rate }}x</span>
                  <span v-else class="font-semibold">{{ t('modelPlaza.table.timePricingPeak') }}</span>
                  <span v-if="row.model.time_pricing?.weekdays_only">{{ t('modelPlaza.table.timePricingWeekdays') }}</span>
                  <span class="font-mono">{{ g.windows.join(' · ') }}</span>
                </span>
              </div>
            </div>
          </td>

          <!-- token 计费:输入 / 输出 / 缓存(写/读),有阶梯时每档一行;长 TTL 缓存折到次行并与输入/输出等高对齐 -->
          <template v-if="row.billingMode === BILLING_MODE_TOKEN">
            <td class="pz-cell px-3 py-3 align-middle font-mono font-semibold text-highlighted">
              <template v-if="row.paidIntervals.length">
                <div
                  v-for="(iv, idx) in row.paidIntervals"
                  :key="idx"
                  :class="tierRowClass(row, idx, 'whitespace-nowrap text-xs leading-5')"
                >
                  <span class="mr-1.5 inline-block min-w-[3.25rem] font-sans font-normal text-dimmed" :title="row.tierHint">{{ pricingTierLabel(iv) }}</span>
                  {{ paidPerMillion(row.model, iv.input_price) }}
                </div>
              </template>
              <template v-else>{{ paidPerMillion(row.model, row.model.pricing?.input_price) }}</template>
            </td>
            <td class="pz-cell px-3 py-3 align-middle font-mono font-semibold text-highlighted">
              <template v-if="row.paidIntervals.length">
                <div
                  v-for="(iv, idx) in row.paidIntervals"
                  :key="idx"
                  :class="tierRowClass(row, idx, 'whitespace-nowrap text-xs leading-5')"
                  :title="row.tierHint"
                >
                  {{ paidPerMillion(row.model, iv.output_price) }}
                </div>
              </template>
              <template v-else>{{ paidPerMillion(row.model, row.model.pricing?.output_price) }}</template>
            </td>
            <td class="pz-cell px-3 py-3 align-middle">
              <template v-if="row.hasPaidTierCache">
                <div
                  v-for="(iv, idx) in row.paidIntervals"
                  :key="idx"
                  :class="tierRowClass(row, idx, 'font-mono text-xs leading-5 text-default')"
                  :title="row.tierHint"
                >
                  <template v-if="hasIntervalCache(iv)">
                    <div class="whitespace-nowrap">
                      <span class="font-sans font-normal text-dimmed">{{ t('modelPlaza.table.cacheWriteShort') }}</span>
                      {{ paidPerMillion(row.model, iv.cache_write_price) }}
                      <span class="ml-2 font-sans font-normal text-dimmed">{{ t('modelPlaza.table.cacheReadShort') }}</span>
                      {{ paidPerMillion(row.model, iv.cache_read_price) }}
                    </div>
                    <div
                      v-if="intervalHasExtendedCache(iv)"
                      class="mt-0.5 whitespace-nowrap text-[11px] leading-4 text-dimmed"
                    >
                      <span v-if="iv.cache_write_1h_price != null"
                        >(1h <span class="text-default">{{ paidPerMillion(row.model, iv.cache_write_1h_price) }}</span
                        >)</span
                      ><span
                        v-if="iv.cache_write_12h_price != null"
                        :class="iv.cache_write_1h_price != null ? 'ml-1.5' : ''"
                        >(12h <span class="text-default">{{ paidPerMillion(row.model, iv.cache_write_12h_price) }}</span
                        >)</span
                      >
                    </div>
                  </template>
                  <span v-else class="text-dimmed">-</span>
                </div>
              </template>
              <div
                v-else-if="row.hasCachePricing"
                class="space-y-0.5 font-mono text-xs text-default"
              >
                <div class="flex flex-wrap items-baseline gap-x-1.5 gap-y-0.5">
                  <span class="whitespace-nowrap">
                    <span class="mr-1 font-sans font-normal text-dimmed">{{ t('modelPlaza.table.cacheWrite') }}</span>
                    {{ paidPerMillion(row.model, row.model.pricing?.cache_write_price) }}
                  </span>
                  <span v-if="row.model.pricing?.cache_write_1h_price != null" class="whitespace-nowrap text-[11px] text-dimmed">
                    (1h <span class="text-default">{{ paidPerMillion(row.model, row.model.pricing.cache_write_1h_price) }}</span>)
                  </span>
                  <span v-if="row.model.pricing?.cache_write_12h_price != null" class="whitespace-nowrap text-[11px] text-dimmed">
                    (12h <span class="text-default">{{ paidPerMillion(row.model, row.model.pricing.cache_write_12h_price) }}</span>)
                  </span>
                </div>
                <div class="whitespace-nowrap">
                  <span class="mr-1 font-sans font-normal text-dimmed">{{ t('modelPlaza.table.cacheRead') }}</span>
                  {{ paidPerMillion(row.model, row.model.pricing?.cache_read_price) }}
                </div>
              </div>
              <span v-else class="text-dimmed">-</span>
            </td>
          </template>

          <!-- 按次 / 按图片 / 按视频计费:实付区整体合并,阶梯芯片 + 默认回退价或单一按次价 -->
          <template v-else>
            <td colspan="3" class="pz-cell px-3 py-3 align-middle">
              <div
                v-if="row.requestIntervals.length"
                class="flex flex-wrap items-center gap-1.5"
              >
                <span
                  v-for="(iv, idx) in row.requestIntervals"
                  :key="idx"
                  class="inline-flex items-center gap-1 rounded-md bg-muted px-2 py-0.5 font-mono text-xs text-default"
                >
                  <span class="font-sans text-dimmed">{{ pricingTierLabel(iv) }}</span>
                  {{ paidRequestPrice(row.model, iv.per_request_price)
                  }}<span class="font-sans text-dimmed">{{ tierPerUnitSuffix(row, iv) }}</span>
                </span>
                <span
                  v-if="row.model.pricing?.per_request_price != null"
                  class="inline-flex items-center gap-1 rounded-md bg-muted px-2 py-0.5 font-mono text-xs text-default"
                >
                  <span class="font-sans text-dimmed">{{ t('admin.channels.form.defaultPrices') }}</span>
                  {{ paidRequestPrice(row.model, row.model.pricing.per_request_price) }}
                  <span class="font-sans text-dimmed">{{ row.perUnitSuffix }}</span>
                </span>
              </div>
              <template v-else-if="row.model.pricing?.per_request_price != null">
                <span class="font-mono font-semibold text-highlighted">
                  {{ paidRequestPrice(row.model, row.model.pricing.per_request_price) }}
                </span>
                <span class="ml-1 text-xs text-dimmed">{{ row.perUnitSuffix }}</span>
              </template>
              <span v-else class="text-dimmed">-</span>
            </td>
          </template>

          <template v-if="!pricesOnly">
            <!-- 官方价格(参考价,不乘倍率;token 行拆三列,非 token 行合并展示同单位官方价或单个 -) -->
            <template v-if="row.billingMode === BILLING_MODE_TOKEN">
              <td class="border-l border-muted px-3 py-3 align-middle font-mono text-xs text-muted">
                <template v-if="row.officialIntervals.length">
                  <div
                    v-for="(iv, idx) in row.officialIntervals"
                    :key="idx"
                    :class="tierRowClass(row, idx, 'whitespace-nowrap leading-5')"
                  >
                    <span class="mr-1.5 inline-block min-w-[3.25rem] font-sans text-dimmed" :title="t('modelPlaza.table.tierHint')">{{ pricingTierLabel(iv) }}</span>
                    <span :class="{ 'plaza-official-struck': isTierOfficialDiscounted(row, idx, 'input') }">{{ official(row.model, iv.input_price) }}</span>
                  </div>
                </template>
                <span v-else :class="{ 'plaza-official-struck': row.isFlatOfficialInputDiscounted }">
                  {{ official(row.model, row.model.official_pricing?.input_price) }}
                </span>
              </td>
              <td class="px-3 py-3 align-middle font-mono text-xs text-muted">
                <template v-if="row.officialIntervals.length">
                  <div
                    v-for="(iv, idx) in row.officialIntervals"
                    :key="idx"
                    :class="tierRowClass(row, idx, 'whitespace-nowrap leading-5')"
                    :title="t('modelPlaza.table.tierHint')"
                  >
                    <span :class="{ 'plaza-official-struck': isTierOfficialDiscounted(row, idx, 'output') }">{{ official(row.model, iv.output_price) }}</span>
                  </div>
                </template>
                <span v-else :class="{ 'plaza-official-struck': row.isFlatOfficialOutputDiscounted }">
                  {{ official(row.model, row.model.official_pricing?.output_price) }}
                </span>
              </td>
              <td class="px-3 py-3 align-middle">
                <template v-if="row.hasOfficialTierCache">
                  <div
                    v-for="(iv, idx) in row.officialIntervals"
                    :key="idx"
                    :class="tierRowClass(row, idx, 'font-mono text-xs leading-5 text-muted')"
                    :title="t('modelPlaza.table.tierHint')"
                  >
                    <template v-if="hasIntervalCache(iv)">
                      <div class="whitespace-nowrap">
                        <span class="font-sans text-dimmed">{{ t('modelPlaza.table.cacheWriteShort') }}</span>
                        {{ official(row.model, iv.cache_write_price) }}
                        <span class="ml-2 font-sans text-dimmed">{{ t('modelPlaza.table.cacheReadShort') }}</span>
                        {{ official(row.model, iv.cache_read_price) }}
                      </div>
                      <div
                        v-if="intervalHasExtendedCache(iv)"
                        class="mt-0.5 whitespace-nowrap text-[11px] leading-4 text-dimmed"
                      >
                        <span v-if="iv.cache_write_1h_price != null"
                          >(1h <span class="text-muted">{{ official(row.model, iv.cache_write_1h_price) }}</span
                          >)</span
                        ><span
                          v-if="iv.cache_write_12h_price != null"
                          :class="iv.cache_write_1h_price != null ? 'ml-1.5' : ''"
                          >(12h <span class="text-muted">{{ official(row.model, iv.cache_write_12h_price) }}</span
                          >)</span
                        >
                      </div>
                    </template>
                    <span v-else class="text-dimmed">-</span>
                  </div>
                </template>
                <div
                  v-else-if="row.model.official_pricing && row.hasOfficialCache"
                  class="space-y-0.5 font-mono text-xs text-muted"
                >
                  <div class="flex flex-wrap items-baseline gap-x-1.5 gap-y-0.5">
                    <span class="whitespace-nowrap">
                      <span class="mr-1 font-sans font-normal text-dimmed">{{ t('modelPlaza.table.cacheWrite') }}</span>
                      {{ official(row.model, row.model.official_pricing.cache_write_price) }}
                    </span>
                    <span v-if="row.model.official_pricing.cache_write_1h_price != null" class="whitespace-nowrap text-[11px] text-dimmed">
                      (1h <span class="text-muted">{{ official(row.model, row.model.official_pricing.cache_write_1h_price) }}</span>)
                    </span>
                    <span v-if="row.model.official_pricing.cache_write_12h_price != null" class="whitespace-nowrap text-[11px] text-dimmed">
                      (12h <span class="text-muted">{{ official(row.model, row.model.official_pricing.cache_write_12h_price) }}</span>)
                    </span>
                  </div>
                  <div class="whitespace-nowrap">
                    <span class="mr-1 font-sans font-normal text-dimmed">{{ t('modelPlaza.table.cacheRead') }}</span>
                    {{ official(row.model, row.model.official_pricing.cache_read_price) }}
                  </div>
                </div>
                <span v-else class="text-dimmed">-</span>
              </td>
            </template>
            <template v-else>
              <td
                colspan="3"
                class="border-l border-muted px-3 py-3 align-middle"
                data-testid="plaza-official-non-token"
              >
                <template v-if="row.model.official_pricing?.per_request_price != null">
                  <span
                    class="font-mono text-xs font-medium text-muted"
                    :class="{ 'plaza-official-struck': row.isFlatOfficialRequestDiscounted }"
                  >
                    {{ officialRequestPrice(row.model, row.model.official_pricing.per_request_price) }}
                  </span>
                  <span class="ml-1 text-xs text-dimmed">{{ row.perUnitSuffix }}</span>
                </template>
                <span v-else class="font-mono text-xs text-dimmed">-</span>
              </td>
            </template>

            <!-- 折扣倍率 + Save XX% 徽章 -->
            <td class="whitespace-nowrap border-l border-muted py-3 pl-3 pr-5 text-right align-middle font-mono text-xs">
              <div class="inline-flex flex-col items-end gap-1">
                <div>
                  <span v-if="row.usesIndependentMediaRate" class="font-bold text-default">{{ row.requestRate }}x</span>
                  <template v-else-if="hasCustomRate">
                    <span class="mr-1 text-dimmed line-through">{{ rateMultiplier }}x</span>
                    <span class="font-bold text-primary">{{ effectiveRate }}x</span>
                  </template>
                  <span v-else class="font-bold text-default">{{ effectiveRate }}x</span>
                </div>
                <span
                  v-if="row.savingsBadgeText"
                  class="plaza-savings-pill"
                  data-testid="plaza-savings-badge"
                >
                  {{ row.savingsBadgeText }}
                </span>
              </div>
            </td>
          </template>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, unref } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useClipboard } from '@/composables/useClipboard'
import { prefetchPath } from '@/composables/useRoutePrefetch'
import { formatSavePercent } from '@/features/overseas/growthCopy'
import { localizedPublicPath } from '@/i18n/localeConfig'
import { formatScaled, resolveIntervalPrices } from '@/utils/pricing'
import { deepSeekToolSortOrder, getDeepSeekToolSpec, isDeepSeekToolModel } from '@/utils/deepseekTools'
import {
  getVideoVendor,
  getVideoVendorLabel,
  isVideoRefSecondTierLabel,
  resolveVideoDisplayMetadata,
  videoVendorSortOrder,
  type ResolvedVideoDisplayMetadata,
  type VideoVendorSpec,
} from '@/utils/videoModels'
import { platformAccentColor, platformBadgeLightClass, platformLabel } from '@/utils/platformColors'
import { computeSavingsPercent, modelRate, pricingTierLabel, unitPriceSuffixKey } from './catalogPricing'
import {
  BILLING_MODE_TOKEN,
  BILLING_MODE_IMAGE,
  BILLING_MODE_VIDEO,
  REASONING_EFFORT_LEVELS,
  type BillingMode
} from '@/constants/channel'
import type { PlazaModel, PlazaTimePricingPeriod } from '@/api/modelPlaza'
import type { UserPricingInterval } from '@/api/channels'

const props = defineProps<{
  models: PlazaModel[]
  pricesOnly?: boolean
  modelDetails?: boolean
  /** 分组平台;实付分区底色随平台着色,未知平台回退品牌青。 */
  platform?: string
  /** 分组默认倍率。 */
  rateMultiplier: number
  /** 用户专属倍率;与默认不同,实付价按此计算并划线展示原倍率。 */
  userRateMultiplier?: number | null
  /** 生图独立倍率:true 时图片计费模型的实付倍率取 imageRateMultiplier,不取分组/专属倍率。 */
  imageRateIndependent?: boolean
  imageRateMultiplier?: number | null
  /** 视频独立倍率:true 时视频按秒计费模型的实付倍率取 videoRateMultiplier,不取分组/专属倍率。 */
  videoRateIndependent?: boolean
  videoRateMultiplier?: number | null
  /** 工具独立倍率:true 时 DeepSeek 工具端点的实付倍率取 toolRateMultiplier,不取分组/专属倍率。 */
  toolRateIndependent?: boolean
  toolRateMultiplier?: number | null
  /**
   * 高峰窗口描述(含倍率与服务器时区标注),空串/缺省 = 分组未启用高峰。
   * 表格所有价格均为不含高峰因子的口径,该窗口仅用于分时时段芯片的 tooltip 披露:
   * 与高峰重叠的部分实付还会再乘高峰倍率。
   */
  peakWindow?: string
  peakRateMultiplier?: number | null
}>()

const emit = defineEmits<{ selectModel: [model: PlazaModel] }>()

const i18n = useI18n()
const { t } = i18n
const activeLocale = computed(() => unref(i18n.locale) || 'en')
const { copyToClipboard } = useClipboard()

const copiedModel = ref<string | null>(null)
let copyResetTimer: ReturnType<typeof setTimeout> | null = null

async function handleCopyModelId(name: string) {
  const ok = await copyToClipboard(name)
  if (!ok) return
  if (copyResetTimer) clearTimeout(copyResetTimer)
  copiedModel.value = name
  copyResetTimer = setTimeout(() => {
    copiedModel.value = null
    copyResetTimer = null
  }, 1800)
}

function modelPagePath(modelName: string) {
  return localizedPublicPath(`/models/${encodeURIComponent(modelName)}`, activeLocale.value)
}

const desktopViewportQuery = '(min-width: 768px)'
const isDesktopViewport = ref(
  typeof window === 'undefined' || typeof window.matchMedia !== 'function'
    ? true
    : window.matchMedia(desktopViewportQuery).matches
)
let desktopViewportMedia: MediaQueryList | null = null

function onDesktopViewportChange(event: MediaQueryListEvent) {
  isDesktopViewport.value = event.matches
}

onMounted(() => {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') return
  desktopViewportMedia = window.matchMedia(desktopViewportQuery)
  isDesktopViewport.value = desktopViewportMedia.matches
  if (typeof desktopViewportMedia.addEventListener === 'function') {
    desktopViewportMedia.addEventListener('change', onDesktopViewportChange)
  } else if (typeof desktopViewportMedia.addListener === 'function') {
    desktopViewportMedia.addListener(onDesktopViewportChange)
  }
})

onBeforeUnmount(() => {
  if (copyResetTimer) clearTimeout(copyResetTimer)
  if (!desktopViewportMedia) return
  if (typeof desktopViewportMedia.removeEventListener === 'function') {
    desktopViewportMedia.removeEventListener('change', onDesktopViewportChange)
  } else if (typeof desktopViewportMedia.removeListener === 'function') {
    desktopViewportMedia.removeListener(onDesktopViewportChange)
  }
  desktopViewportMedia = null
})

function reasoningEffortMultipliers(model: PlazaModel): [string, number][] {
  const multipliers = model.pricing?.reasoning_effort_multipliers
  return REASONING_EFFORT_LEVELS.flatMap((effort) => {
    const multiplier = multipliers?.[effort]
    return typeof multiplier === 'number' && Number.isFinite(multiplier) && multiplier > 0
      ? [[effort, multiplier] as [string, number]]
      : []
  })
}

/** 实付分区只从平台拿一个主色,浅底/标题/下划线全部由 scoped CSS 用 color-mix 派生。 */
const accentStyle = computed(() => ({ '--plaza-accent': platformAccentColor(props.platform ?? '') }))

const PER_MILLION = 1_000_000
const MIN_DECIMALS = 2

function billingMode(m: PlazaModel): BillingMode {
  return (m.pricing?.billing_mode || BILLING_MODE_TOKEN) as BillingMode
}

const hasTokenModels = computed(() =>
  props.models.some((model) => billingMode(model) === BILLING_MODE_TOKEN)
)

/**
 * 展示顺序:
 * 1. token 计费的排在前,按图/按视频/按次计费的沉到末尾;
 * 2. 组内按官方输出价从高到低,无官方价的排最后;
 * 3. 同价按名称降序(新版本号在前,如 gpt-5.6 先于 gpt-5.5)。
 */
const sortedModels = computed(() => {
  return [...props.models].sort((a, b) => {
    const ta = billingMode(a) === BILLING_MODE_TOKEN
    const tb = billingMode(b) === BILLING_MODE_TOKEN
    if (ta !== tb) return ta ? -1 : 1
    if (!ta && !tb) {
      if (props.platform === 'video' || a.platform === 'video' || b.platform === 'video') {
        const va = videoVendorSortOrder(a.name)
        const vb = videoVendorSortOrder(b.name)
        if (va !== vb) return va - vb
      }
      const da = deepSeekToolSortOrder(a.name)
      const db = deepSeekToolSortOrder(b.name)
      if (da !== db) return da - db
    }
    const pa = a.official_pricing?.output_price ?? null
    const pb = b.official_pricing?.output_price ?? null
    if (pa != null && pb != null && pa !== pb) return pb - pa
    if (pa != null && pb == null) return -1
    if (pa == null && pb != null) return 1
    return b.name.localeCompare(a.name)
  })
})

const effectiveRate = computed(() => props.userRateMultiplier ?? props.rateMultiplier)
const hasCustomRate = computed(
  () => props.userRateMultiplier != null && props.userRateMultiplier !== props.rateMultiplier
)

function billingModeLabel(m: PlazaModel): string {
  if (isDeepSeekToolModel(m.name)) {
    return t('modelPlaza.table.perTool')
  }
  switch (billingMode(m)) {
    case BILLING_MODE_IMAGE:
      return t('modelPlaza.table.perImage')
    case BILLING_MODE_VIDEO:
      return t('publicSite.models.videoBilling')
    default:
      return t('modelPlaza.table.perRequest')
  }
}

function paidCurrency(m: PlazaModel): 'CNY' | 'USD' {
  const c = m.pricing_currency ?? m.pricing?.pricing_currency
  return c === 'CNY' ? 'CNY' : 'USD'
}

function officialCurrency(m: PlazaModel): 'CNY' | 'USD' {
  const c = m.official_pricing?.pricing_currency ?? m.pricing_currency ?? m.pricing?.pricing_currency
  return c === 'CNY' ? 'CNY' : 'USD'
}

function unitPerMillionLabel(currency: 'CNY' | 'USD'): string {
  return currency === 'CNY'
    ? t('modelPlaza.table.unitPerMillionCny')
    : t('modelPlaza.table.unitPerMillion')
}

function resolveHeaderUnitPerMillion(currencies: Array<'CNY' | 'USD'>): string {
  if (currencies.length === 0) return t('modelPlaza.table.unitPerMillion')
  const hasCny = currencies.includes('CNY')
  const hasUsd = currencies.includes('USD')
  if (hasCny && hasUsd) return t('modelPlaza.table.unitPerMillionNeutral')
  if (hasCny) return t('modelPlaza.table.unitPerMillionCny')
  return t('modelPlaza.table.unitPerMillion')
}

const paidHeaderUnitPerMillion = computed(() =>
  resolveHeaderUnitPerMillion(
    sortedModels.value
      .filter((m) => billingMode(m) === BILLING_MODE_TOKEN)
      .map((m) => paidCurrency(m))
  )
)

const officialHeaderUnitPerMillion = computed(() =>
  resolveHeaderUnitPerMillion(
    sortedModels.value
      .filter((m) => billingMode(m) === BILLING_MODE_TOKEN && m.official_pricing != null)
      .map((m) => officialCurrency(m))
  )
)

/** 实付价 = 渠道单价 × 生效倍率,按 $/1M 或 ¥/1M token 展示。分时倍率不进这里,见 timeGroups。 */
function paidPerMillion(m: PlazaModel, value: number | null | undefined): string {
  if (value == null) return '-'
  return formatScaled(value * effectiveRate.value, PER_MILLION, MIN_DECIMALS, paidCurrency(m))
}

function usesIndependentToolRate(m: PlazaModel): boolean {
  return isDeepSeekToolModel(m.name) && props.toolRateIndependent === true
}

function usesIndependentMediaRate(m: PlazaModel): boolean {
  return (
    (billingMode(m) === BILLING_MODE_IMAGE && props.imageRateIndependent === true) ||
    (billingMode(m) === BILLING_MODE_VIDEO && props.videoRateIndependent === true) ||
    usesIndependentToolRate(m)
  )
}

function requestRate(m: PlazaModel): number {
  return modelRate(m, {
    rate_multiplier: props.rateMultiplier,
    user_rate_multiplier: props.userRateMultiplier ?? undefined,
    image_rate_independent: props.imageRateIndependent,
    image_rate_multiplier: props.imageRateMultiplier,
    video_rate_independent: props.videoRateIndependent,
    video_rate_multiplier: props.videoRateMultiplier,
    tool_rate_independent: props.toolRateIndependent,
    tool_rate_multiplier: props.toolRateMultiplier,
  })
}

function paidRequestPrice(m: PlazaModel, value: number | null | undefined): string {
  if (value == null) return '-'
  return formatScaled(value * requestRate(m), 1, MIN_DECIMALS, paidCurrency(m))
}

function official(m: PlazaModel, value: number | null | undefined): string {
  if (value == null) return '-'
  return formatScaled(value, PER_MILLION, MIN_DECIMALS, officialCurrency(m))
}

function officialRequestPrice(m: PlazaModel, value: number | null | undefined): string {
  if (value == null) return '-'
  return formatScaled(value, 1, MIN_DECIMALS, officialCurrency(m))
}

function hasMobileOfficialPricing(m: PlazaModel): boolean {
  if (!m.official_pricing) return false
  if (billingMode(m) === BILLING_MODE_TOKEN) return true
  return m.official_pricing.per_request_price != null
}

function perUnitSuffix(m: PlazaModel): string {
  return t(unitPriceSuffixKey(billingMode(m), m.name))
}

function hasCachePricing(m: PlazaModel): boolean {
  return (
    m.pricing?.cache_write_price != null ||
    m.pricing?.cache_write_1h_price != null ||
    m.pricing?.cache_write_12h_price != null ||
    m.pricing?.cache_read_price != null
  )
}

function hasOfficialCache(o: NonNullable<PlazaModel['official_pricing']>): boolean {
  return (
    o.cache_write_price != null ||
    o.cache_read_price != null ||
    o.cache_write_1h_price != null ||
    o.cache_write_12h_price != null
  )
}

interface TimeGroup {
  multiplier: number
  rate: number
  windows: string[]
}

/** 分时倍率分组(后端只给出倍率 ≠ 1 的时段,已按开始时间升序):相同倍率的时段合并。 */
function timeGroups(m: PlazaModel): TimeGroup[] {
  const groups = new Map<number, TimeGroup>()
  for (const p of m.time_pricing?.periods ?? []) {
    let g = groups.get(p.multiplier)
    if (!g) {
      g = {
        multiplier: p.multiplier,
        rate: Number((effectiveRate.value * p.multiplier).toPrecision(10)),
        windows: [],
      }
      groups.set(p.multiplier, g)
    }
    g.windows.push(formatTimeWindow(p))
  }
  return [...groups.values()]
}

function timePricingHint(m: PlazaModel, g: TimeGroup): string {
  const key = m.time_pricing?.weekdays_only
    ? 'modelPlaza.table.timePricingHintWeekdays'
    : 'modelPlaza.table.timePricingHint'
  let hint = t(key, {
    timezone: m.time_pricing?.timezone,
    rate: g.rate,
    base: effectiveRate.value,
    multiplier: g.multiplier,
  })
  if (props.peakWindow) {
    hint += t('modelPlaza.table.timePricingHintPeak', {
      window: props.peakWindow,
      multiplier: props.peakRateMultiplier ?? 1,
    })
  }
  return hint
}

function formatTimeWindow(p: PlazaTimePricingPeriod): string {
  const clock = (v: string) => v.replace(/^(\d{2}:\d{2}):00$/, '$1')
  return `${clock(p.start_time)}–${clock(p.end_time)}`
}

function sortByContext(intervals: UserPricingInterval[]): UserPricingInterval[] {
  return [...intervals].sort((a, b) => a.min_tokens - b.min_tokens)
}

function tokenIntervals(m: PlazaModel): UserPricingInterval[] {
  return sortByContext(m.pricing?.intervals ?? []).map((iv) => resolveIntervalPrices(iv, m.pricing!))
}

function officialIntervals(m: PlazaModel): UserPricingInterval[] {
  return sortByContext(m.official_pricing?.intervals ?? [])
}

function hasTierCachePricing(intervals: UserPricingInterval[]): boolean {
  return intervals.some(
    (iv) =>
      iv.cache_write_price != null ||
      iv.cache_write_1h_price != null ||
      iv.cache_write_12h_price != null ||
      iv.cache_read_price != null ||
      iv.cache_write_multiplier != null ||
      iv.cache_read_multiplier != null
  )
}

function hasIntervalCache(iv: UserPricingInterval): boolean {
  return (
    iv.cache_write_price != null ||
    iv.cache_write_1h_price != null ||
    iv.cache_write_12h_price != null ||
    iv.cache_read_price != null
  )
}

function intervalHasExtendedCache(iv: UserPricingInterval | undefined): boolean {
  return Boolean(iv && (iv.cache_write_1h_price != null || iv.cache_write_12h_price != null))
}

function requestIntervals(m: PlazaModel): UserPricingInterval[] {
  return (m.pricing?.intervals ?? []).filter((iv) => iv.per_request_price != null)
}

function tierHint(m: PlazaModel): string {
  return m.long_context_basis === 'marginal'
    ? t('modelPlaza.table.tierHintMarginal')
    : t('modelPlaza.table.tierHint')
}

interface PlazaModelRow {
  key: string
  model: PlazaModel
  toolSpec: ReturnType<typeof getDeepSeekToolSpec>
  videoVendor?: VideoVendorSpec
  videoMeta?: ResolvedVideoDisplayMetadata
  videoRefSummary: string
  videoRefTooltip: string
  billingMode: BillingMode
  billingModeLabel: string
  reasoningMultipliers: [string, number][]
  timeGroups: TimeGroup[]
  paidCurrency: 'CNY' | 'USD'
  officialCurrency: 'CNY' | 'USD'
  hasCachePricing: boolean
  hasOfficialCache: boolean
  hasMobileOfficialPricing: boolean
  usesIndependentMediaRate: boolean
  requestRate: number
  perUnitSuffix: string
  tierHint: string
  requestIntervals: UserPricingInterval[]
  paidIntervals: UserPricingInterval[]
  officialIntervals: UserPricingInterval[]
  hasPaidTierCache: boolean
  hasOfficialTierCache: boolean
  tierExtendedFlags: boolean[]
  hasAnyExtendedTierCache: boolean
  savingsPercent: number | null
  savingsBadgeText: string
  isFlatOfficialInputDiscounted: boolean
  isFlatOfficialOutputDiscounted: boolean
  isFlatOfficialRequestDiscounted: boolean
}

const sortedRows = computed<PlazaModelRow[]>(() =>
  sortedModels.value.map((model) => {
    const spec = getDeepSeekToolSpec(model.name)
    const mode = billingMode(model)
    const paidIvs = tokenIntervals(model)
    const offIvs = officialIntervals(model)
    const reqIvs = requestIntervals(model)
    const hasPaidTier = hasTierCachePricing(paidIvs)
    const hasOfficialTier = hasTierCachePricing(offIvs)
    const tierCount = Math.max(paidIvs.length, offIvs.length)
    const tierExtendedFlags: boolean[] = []
    for (let i = 0; i < tierCount; i++) {
      tierExtendedFlags.push(
        (hasPaidTier && intervalHasExtendedCache(paidIvs[i])) ||
          (hasOfficialTier && intervalHasExtendedCache(offIvs[i]))
      )
    }

    const reqRate = requestRate(model)
    let savingsPercent: number | null = null
    if (mode === BILLING_MODE_TOKEN) {
      const baseChannelIn = paidIvs[0]?.input_price ?? model.pricing?.input_price ?? null
      const baseChannelOut = paidIvs[0]?.output_price ?? model.pricing?.output_price ?? null
      const paidIn = baseChannelIn != null ? baseChannelIn * effectiveRate.value : null
      const paidOut = baseChannelOut != null ? baseChannelOut * effectiveRate.value : null
      const refIn = offIvs[0]?.input_price ?? model.official_pricing?.input_price ?? baseChannelIn
      const refOut = offIvs[0]?.output_price ?? model.official_pricing?.output_price ?? baseChannelOut
      savingsPercent =
        computeSavingsPercent(refIn, paidIn) ?? computeSavingsPercent(refOut, paidOut)
    } else {
      const baseReq = reqIvs[0]?.per_request_price ?? model.pricing?.per_request_price ?? null
      const paidReq = baseReq != null ? baseReq * reqRate : null
      const refReq = model.official_pricing?.per_request_price ?? baseReq
      savingsPercent = computeSavingsPercent(refReq, paidReq)
    }

    const flatPaidIn =
      model.pricing?.input_price != null ? model.pricing.input_price * effectiveRate.value : null
    const flatPaidOut =
      model.pricing?.output_price != null ? model.pricing.output_price * effectiveRate.value : null
    const flatOffIn = model.official_pricing?.input_price ?? null
    const flatOffOut = model.official_pricing?.output_price ?? null
    const flatPaidReq =
      model.pricing?.per_request_price != null ? model.pricing.per_request_price * reqRate : null
    const flatOffReq = model.official_pricing?.per_request_price ?? null

    const isVideoRow =
      props.platform === 'video' ||
      model.platform === 'video' ||
      mode === BILLING_MODE_VIDEO ||
      Boolean(model.pricing?.video_metadata)
    const videoMeta = isVideoRow
      ? resolveVideoDisplayMetadata(model.name, model.pricing?.video_metadata, activeLocale.value)
      : undefined
    const refParts: string[] = []
    const tooltipParts: string[] = []
    if (videoMeta) {
      if (videoMeta.maxRefImages != null && videoMeta.maxRefImages > 0) {
        refParts.push(t('modelPlaza.table.videoRefImagesShort', { count: videoMeta.maxRefImages }))
        tooltipParts.push(
          `${t('modelPlaza.table.videoRefImages')}: ${t('modelPlaza.table.videoRefImagesLimit', { count: videoMeta.maxRefImages })}${videoMeta.refImagesNote ? ` (${videoMeta.refImagesNote})` : ''}`
        )
      }
      if (videoMeta.maxRefVideos != null && videoMeta.maxRefVideos > 0) {
        refParts.push(t('modelPlaza.table.videoRefVideosShort', { count: videoMeta.maxRefVideos }))
        tooltipParts.push(
          `${t('modelPlaza.table.videoRefVideos')}: ${t('modelPlaza.table.videoRefVideosLimit', { count: videoMeta.maxRefVideos })}${videoMeta.refVideosNote ? ` (${videoMeta.refVideosNote})` : ''}`
        )
      }
      if (videoMeta.maxRefAudios != null && videoMeta.maxRefAudios > 0) {
        refParts.push(t('modelPlaza.table.videoRefAudiosShort', { count: videoMeta.maxRefAudios }))
        tooltipParts.push(
          `${t('modelPlaza.table.videoRefAudios')}: ${t('modelPlaza.table.videoRefAudiosLimit', { count: videoMeta.maxRefAudios })}${videoMeta.refAudiosNote ? ` (${videoMeta.refAudiosNote})` : ''}`
        )
      }
    }

    return {
      key: `${model.platform}:${model.name}`,
      model,
      toolSpec: spec,
      videoVendor:
        props.platform === 'video' || model.platform === 'video'
          ? getVideoVendor(model.name)
          : undefined,
      videoMeta,
      videoRefSummary: refParts.join(' · '),
      videoRefTooltip: tooltipParts.join(' | '),
      billingMode: mode,
      billingModeLabel: billingModeLabel(model),
      reasoningMultipliers: reasoningEffortMultipliers(model),
      timeGroups: timeGroups(model),
      paidCurrency: paidCurrency(model),
      officialCurrency: officialCurrency(model),
      hasCachePricing: hasCachePricing(model),
      hasOfficialCache: Boolean(model.official_pricing && hasOfficialCache(model.official_pricing)),
      hasMobileOfficialPricing: hasMobileOfficialPricing(model),
      usesIndependentMediaRate: usesIndependentMediaRate(model),
      requestRate: reqRate,
      perUnitSuffix: perUnitSuffix(model),
      tierHint: tierHint(model),
      requestIntervals: reqIvs,
      paidIntervals: paidIvs,
      officialIntervals: offIvs,
      hasPaidTierCache: hasPaidTier,
      hasOfficialTierCache: hasOfficialTier,
      tierExtendedFlags,
      hasAnyExtendedTierCache: tierExtendedFlags.some(Boolean),
      savingsPercent,
      savingsBadgeText:
        savingsPercent != null ? formatSavePercent(activeLocale.value, savingsPercent) : '',
      isFlatOfficialInputDiscounted:
        flatPaidIn != null && flatOffIn != null && flatPaidIn < flatOffIn,
      isFlatOfficialOutputDiscounted:
        flatPaidOut != null && flatOffOut != null && flatPaidOut < flatOffOut,
      isFlatOfficialRequestDiscounted:
        flatPaidReq != null && flatOffReq != null && flatPaidReq < flatOffReq,
    }
  })
)

function tierPerUnitSuffix(row: PlazaModelRow, iv: UserPricingInterval): string {
  if (isVideoRefSecondTierLabel(iv.tier_label)) {
    return t('modelPlaza.table.perUnitVideo')
  }
  return row.perUnitSuffix
}

function isTierOfficialDiscounted(
  row: PlazaModelRow,
  idx: number,
  field: 'input' | 'output'
): boolean {
  const offTier = row.officialIntervals[idx]
  if (!offTier) return false
  const offVal = field === 'input' ? offTier.input_price : offTier.output_price
  if (offVal == null) return false
  const paidTier = row.paidIntervals[idx]
  const baseVal =
    paidTier != null
      ? field === 'input'
        ? paidTier.input_price
        : paidTier.output_price
      : idx === 0
        ? field === 'input'
          ? row.model.pricing?.input_price ?? null
          : row.model.pricing?.output_price ?? null
        : null
  if (baseVal == null) return false
  return baseVal * effectiveRate.value < offVal
}

function tierRowClass(row: PlazaModelRow, idx: number, baseClass: string): string {
  const classes = [baseClass]
  const hasDivider = idx > 0 && row.hasAnyExtendedTierCache
  if (row.tierExtendedFlags[idx]) {
    classes.push(hasDivider ? 'min-h-[45px]' : 'min-h-[38px]')
  }
  if (idx > 0) {
    classes.push(
      hasDivider
        ? 'mt-1.5 border-t border-black/[0.06] pt-1.5 dark:border-white/[0.08]'
        : 'mt-0.5'
    )
  }
  return classes.join(' ')
}
</script>

<style scoped>
/* 实付分区配色统一从 --plaza-accent(平台主色)派生,新增平台无需扩展样式 */
.plaza-pricing-table {
  --pz-title: color-mix(in srgb, var(--plaza-accent) 88%, black);
  --pz-bg: color-mix(in srgb, var(--plaza-accent) 7%, transparent);
  --pz-bg-hover: color-mix(in srgb, var(--plaza-accent) 13%, transparent);
}

.pz-bg,
.pz-cell {
  background-color: var(--pz-bg);
}

.pz-cell {
  transition: background-color 140ms var(--motion-out, cubic-bezier(0.23, 1, 0.32, 1));
}

@media (hover: hover) and (pointer: fine) {
  tbody tr:hover .pz-cell {
    background-color: var(--pz-bg-hover);
  }
}

.pz-title {
  color: var(--plaza-accent);
  color: var(--pz-title);
  border-color: color-mix(in srgb, var(--pz-title) 30%, transparent);
}

.pz-unit {
  color: color-mix(in srgb, var(--pz-title) 82%, transparent);
}

.plaza-model-btn {
  padding: 0;
  border: 0;
  background: transparent;
  cursor: pointer;
  transition: color 140ms ease;
}

@media (hover: hover) and (pointer: fine) {
  .plaza-model-btn:hover {
    color: var(--signal-accent, var(--ui-primary));
    text-decoration: underline;
    text-underline-offset: 3px;
  }
}

.plaza-model-btn:focus-visible,
.plaza-row-action:focus-visible {
  outline: 2px solid var(--signal-accent, var(--ui-primary));
  outline-offset: 2px;
  border-radius: 4px;
}

.plaza-row-action {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  flex: none;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--signal-muted, var(--ui-text-muted));
  cursor: pointer;
  transition: background-color 140ms ease, color 140ms ease;
}

@media (hover: hover) and (pointer: fine) {
  .plaza-row-action:hover {
    background: var(--signal-hover, var(--ui-bg-elevated));
    color: var(--signal-text, var(--ui-text-highlighted));
  }
}

.plaza-official-struck {
  text-decoration: line-through;
  text-decoration-color: color-mix(in srgb, currentColor 55%, transparent);
}

.plaza-savings-pill {
  display: inline-flex;
  align-items: center;
  padding: 1px 6px;
  border-radius: 999px;
  background: color-mix(in oklab, var(--ui-success) 13%, transparent);
  color: var(--ui-success);
  font-family: var(--font-sans, inherit);
  font-size: 10.5px;
  font-weight: 600;
  line-height: 1.45;
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
}
</style>

<style>
html.dark .plaza-pricing-table {
  --pz-title: color-mix(in srgb, var(--plaza-accent) 72%, white);
  --pz-bg: color-mix(in srgb, var(--plaza-accent) 8%, transparent);
  --pz-bg-hover: color-mix(in srgb, var(--plaza-accent) 14%, transparent);
}
</style>

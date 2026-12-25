<template>
  <AppLayout class="availability-layout">
    <div class="availability-page space-y-4 pb-10">
      <!-- Top Command Header -->
      <header class="availability-header">
        <div class="monitor-header-brand">
          <div class="monitor-title-row">
            <h1 class="monitor-page-title">{{ t('channelMonitorV2.channels.title') }}</h1>
            <ATag
              size="small"
              :color="monitorDisabled ? 'orangered' : 'arcoblue'"
              class="shrink-0"
            >
              {{ t(monitorDisabled ? 'channelMonitorV2.availability.disabled' : 'channelMonitorV2.channels.source') }}
            </ATag>
            <ATag
              v-if="snapshot && !snapshot.coverage.coverage_complete && !bootstrapActive"
              size="small"
              color="gold"
              class="shrink-0"
            >
              {{ t('channelMonitorV2.partialCoverage') }}
            </ATag>
          </div>
          <div class="monitor-meta-row" aria-live="polite">
            <span class="monitor-freshness-line">
              <span
                class="monitor-live-dot"
                :class="refreshing ? 'dot-syncing' : dataStale ? 'dot-stale' : snapshot ? 'dot-live' : 'dot-idle'"
                aria-hidden="true"
              />
              <template v-if="refreshing">{{ t('channelMonitorV2.updating') }}</template>
              <template v-else-if="snapshot?.coverage.data_through">
                {{ t('channelMonitorV2.updatedTo', { time: formatTime(snapshot.coverage.data_through) }) }}
              </template>
              <template v-else>{{ t('channelMonitorV2.availability.noData') }}</template>
            </span>
            <span v-if="snapshot && refreshSeconds > 0 && !dataStale" class="monitor-meta-sep" aria-hidden="true">·</span>
            <span v-if="snapshot && refreshSeconds > 0 && !dataStale" class="tabular-nums">
              {{ t('channelMonitorV2.channels.refreshIn', { seconds: refreshSeconds }) }}
            </span>
            <div v-if="snapshot" class="availability-summary" :aria-label="t('channelMonitorV2.summaryAria')">
              <span class="monitor-meta-sep" aria-hidden="true">·</span>
              <span>{{ t('channelMonitorV2.cards.availabilityValue', { value: successValue(snapshot.metrics) }) }}</span>
              <span aria-hidden="true">·</span>
              <span>{{ t('channelMonitorV2.metrics.cacheRateValue', { value: cacheValue(snapshot.metrics) }) }}</span>
            </div>
          </div>
        </div>

        <div class="monitor-header-controls">
          <div class="availability-ranges" role="group" :aria-label="t('channelMonitorV2.timeRange')">
            <button
              v-for="range in ranges"
              :key="range"
              type="button"
              :class="{ selected: filter.range === range }"
              :aria-pressed="filter.range === range"
              @click="setRange(range)"
            >
              {{ t(`channelMonitorV2.ranges.${range}`) }}
            </button>
          </div>

          <button
            class="availability-settings monitor-refresh-btn"
            type="button"
            :aria-label="t('common.refresh')"
            :title="t('common.refresh')"
            :disabled="loading || refreshing"
            @click="reload(false)"
          >
            <Icon name="refresh" size="sm" :class="{ 'animate-spin': loading || refreshing }" />
            <span class="hidden sm:inline">{{ t('common.refresh') }}</span>
          </button>

          <template v-if="isAdmin">
            <router-link to="/admin/ops?open_alert_rules=1" class="availability-settings">
              <Icon name="bell" size="sm" />
              <span class="hidden md:inline">{{ t('channelMonitorV2.preferences.alerts') }}</span>
            </router-link>
            <router-link to="/admin/channels/monitor" class="availability-settings">
              <Icon name="cog" size="sm" />
              <span>{{ t('channelMonitorV2.availability.settings') }}</span>
            </router-link>
          </template>

          <WebsiteStatusLink class="monitor-header-status" />
        </div>
      </header>

      <!-- Alerts & Freshness / Bootstrap Banners -->
      <div v-if="loadError" class="availability-notice availability-notice-error" role="alert">
        <Icon name="exclamationCircle" size="sm" class="mt-0.5 shrink-0" />
        <div class="min-w-0 flex-1">
          <p class="font-medium">{{ monitorDisabled ? t('channelMonitorV2.availability.disabled') : loadError }}</p>
          <p v-if="snapshot && !monitorDisabled" class="mt-1 text-xs opacity-90">{{ t('channelMonitorV2.availability.stale') }}</p>
        </div>
        <button
          type="button"
          class="availability-notice-action shrink-0"
          :disabled="refreshing"
          @click="reload(false)"
        >
          {{ t('channelMonitorV2.availability.retry') }}
        </button>
      </div>

      <div v-if="dataStale && !monitorDisabled" class="availability-notice" role="status" data-testid="freshness-warning">
        <Icon name="clock" size="sm" class="mt-0.5 shrink-0" />
        <div class="min-w-0 flex-1">
          <p class="font-medium">{{ t('channelMonitorV2.freshness.title') }}</p>
          <p class="mt-1 text-xs opacity-90">
            {{ t('channelMonitorV2.freshness.description', { minutes: Math.max(1, Math.floor(freshness.ageSeconds / 60)) }) }}
          </p>
        </div>
        <button
          type="button"
          class="availability-notice-action shrink-0"
          :disabled="refreshing"
          @click="reload(false)"
        >
          {{ t('common.refresh') }}
        </button>
      </div>

      <div
        v-if="bootstrapActive"
        class="rounded-2xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] p-4 shadow-sm"
        role="status"
        aria-live="polite"
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <p class="text-sm font-semibold text-[var(--app-text-primary)]">{{ t('channelMonitorV2.bootstrap.title') }}</p>
          <ATag size="small" color="arcoblue">{{ t('channelMonitorV2.bootstrap.progress', { percent: bootstrapPercent }) }}</ATag>
        </div>
        <p class="mt-1 text-xs leading-relaxed text-[var(--app-text-muted)]">{{ t('channelMonitorV2.bootstrap.description') }}</p>
        <div class="mt-3">
          <AProgress
            :percent="bootstrapPercent / 100"
            :show-text="false"
            size="small"
            :aria-label="t('channelMonitorV2.bootstrap.working')"
          />
        </div>
      </div>

      <!-- Top-Level Real KPI Overview Strip (Always Visible Above the Fold) -->
      <section
        v-if="snapshot"
        class="monitor-kpi-strip grid grid-cols-2 gap-3 sm:grid-cols-3"
        :class="showThroughput ? 'xl:grid-cols-5' : 'xl:grid-cols-4'"
        :aria-label="t('channelMonitorV2.summaryAria')"
      >
        <MetricCell
          :label="t('channelMonitorV2.metrics.successRate')"
          :value="successValue(snapshot.metrics)"
          :detail="hasMetricData(snapshot.metrics) ? t('channelMonitorV2.metrics.errorRateValue', { value: formatPercent(snapshot.metrics.error_rate) }) : t('channelMonitorV2.availability.noData')"
          :state="dataStale ? 'unknown' : snapshot.health.success_rate || snapshot.health.error_rate"
        />
        <MetricCell
          :label="t('channelMonitorV2.metrics.ttftP50')"
          :value="hasMetricData(snapshot.metrics) ? formatMs(snapshot.metrics.ttft.p50_ms) : '—'"
          :detail="hasMetricData(snapshot.metrics) ? latencyKpiSecondary(snapshot.metrics.ttft) : t('channelMonitorV2.availability.noData')"
          :title="latencyDetail(snapshot.metrics.ttft)"
          :state="dataStale ? 'unknown' : ttftCellState(snapshot.health.ttft, snapshot.metrics.ttft)"
        />
        <MetricCell
          v-if="showThroughput"
          :label="t('channelMonitorV2.metrics.tps')"
          :value="hasMetricData(snapshot.metrics) ? formatTps(snapshot.metrics.tpm) : '—'"
          :detail="t('channelMonitorV2.metrics.tpsDetail')"
          :title="exactTps(snapshot.metrics.tpm)"
        />
        <MetricCell
          :label="t('channelMonitorV2.metrics.cacheRate')"
          :value="cacheValue(snapshot.metrics)"
          :detail="t('channelMonitorV2.metrics.cacheDetail')"
          :state="dataStale ? 'unknown' : snapshot.health.cache || snapshot.health.overall"
        />
        <MetricCell
          v-if="showThroughput"
          :label="t('channelMonitorV2.metrics.rpm')"
          :value="hasMetricData(snapshot.metrics) ? formatRate(snapshot.metrics.rpm) : '—'"
          :detail="t('channelMonitorV2.metrics.rpmDetail')"
          :title="exactRate(snapshot.metrics.rpm)"
        />
      </section>
      <section
        v-else-if="loading && !monitorDisabled"
        class="monitor-kpi-strip grid grid-cols-2 gap-3 sm:grid-cols-3"
        :class="showThroughput ? 'xl:grid-cols-5' : 'xl:grid-cols-4'"
        aria-hidden="true"
      >
        <div
          v-for="i in (showThroughput ? 5 : 4)"
          :key="i"
          class="availability-placeholder h-[5.75rem] animate-pulse rounded-2xl"
        />
      </section>

      <!-- Main Availability Workspace: Unified Arco Filter Bar + Matrix / Trend -->
      <section class="availability-workspace" :aria-label="t('channelMonitorV2.channels.title')">
        <div class="channel-filters" :class="{ 'mobile-filters-expanded': mobileFiltersOpen }">
          <!-- Row 1: Platform Quick Filter + View Mode & Health Metric Switchers -->
          <div class="channel-filters-top">
            <div class="availability-platforms" role="group" :aria-label="t('channelMonitorV2.filters.platform')">
              <button
                type="button"
                :class="{ selected: filter.platforms.length === 0 }"
                :aria-pressed="filter.platforms.length === 0"
                :disabled="!dimensionsLoaded"
                data-testid="platform-all"
                @click="selectPlatforms([])"
              >
                {{ t('channelMonitorV2.filters.allPlatforms') }}
              </button>
              <button
                v-for="platform in platformShortcuts"
                :key="platform.value"
                type="button"
                :class="{ selected: filter.platforms.length === 1 && filter.platforms[0] === platform.value }"
                :aria-pressed="filter.platforms.length === 1 && filter.platforms[0] === platform.value"
                :data-testid="`platform-${platform.value}`"
                @click="selectPlatforms([platform.value])"
              >
                {{ platform.label }}
              </button>
            </div>

            <div class="monitor-view-modes">
              <button
                v-if="trendView === 'pulse'"
                type="button"
                data-testid="model-breakdown"
                class="btn btn-secondary btn-sm"
                :aria-pressed="byModel"
                @click="byModel = !byModel"
              >{{ t(byModel ? 'channelMonitorV2.showGroups' : 'channelMonitorV2.showModels') }}</button>
              <div class="tabs inline-flex" role="group" :aria-label="t('channelMonitorV2.trendView.label')">
                <button
                  type="button"
                  class="tab !px-2.5 !py-1 text-xs"
                  :class="trendView === 'pulse' ? 'tab-active' : ''"
                  :aria-pressed="trendView === 'pulse'"
                  @click="trendView = 'pulse'"
                >
                  {{ t('channelMonitorV2.cards.cardView') }}
                </button>
                <button
                  type="button"
                  class="tab !px-2.5 !py-1 text-xs"
                  :class="trendView === 'line' ? 'tab-active' : ''"
                  :aria-pressed="trendView === 'line'"
                  @click="trendView = 'line'"
                >
                  {{ t('channelMonitorV2.trendView.line') }}
                </button>
              </div>
              <div
                v-if="trendView === 'pulse'"
                class="monitor-health-modes tabs inline-flex flex-wrap"
                role="group"
                :aria-label="t('channelMonitorV2.healthMode.label')"
              >
                <button
                  v-for="option in healthModeOptions"
                  :key="option.value"
                  type="button"
                  class="tab !px-2.5 !py-1 text-xs"
                  :class="healthMode === option.value ? 'tab-active' : ''"
                  :aria-pressed="healthMode === option.value"
                  @click="healthMode = option.value"
                >
                  {{ option.label }}
                </button>
              </div>
            </div>
          </div>

          <!-- Row 2: Search + Multi-select & Status/Sort Controls -->
          <div class="availability-toolbar monitor-toolbar" data-testid="monitor-filter-toolbar">
            <form class="availability-search" role="search" @submit.prevent="applySearch">
              <label for="monitor-group-search" class="sr-only">{{ t(byModel ? 'channelMonitorV2.availability.searchPlaceholder' : 'channelMonitorV2.channels.search') }}</label>
              <AInput
                v-model="searchDraft"
                :input-attrs="{ id: 'monitor-group-search', type: 'search' }"
                class="availability-search-input"
                :placeholder="t(byModel ? 'channelMonitorV2.availability.searchPlaceholder' : 'channelMonitorV2.channels.search')"
                @update:model-value="onSearchInput"
              />
              <AButton html-type="submit" type="primary" class="shrink-0">
                <template #icon><Icon name="search" size="sm" /></template>
                {{ t('channelMonitorV2.availability.search') }}
              </AButton>
            </form>

            <button
              type="button"
              class="availability-settings monitor-mobile-filters-toggle"
              :aria-expanded="mobileFiltersOpen"
              aria-controls="monitor-secondary-filters"
              @click="mobileFiltersOpen = !mobileFiltersOpen"
            >
              <Icon name="filter" size="sm" />
              {{ t('channelMonitorV2.cards.viewSettings') }}
            </button>
            <div
              id="monitor-secondary-filters"
              class="monitor-secondary-filters"
              :class="{ 'is-expanded': mobileFiltersOpen }"
            >
              <FilterMultiSelect
                v-model="selectedPlatformIds"
                compact
                :label="t('channelMonitorV2.filters.platform')"
                :all-label="t('channelMonitorV2.filters.allPlatforms')"
                :options="platformOptions"
              />
              <FilterMultiSelect
                v-model="selectedGroupIds"
                compact
                :label="t('channelMonitorV2.filters.group')"
                :all-label="t('channelMonitorV2.availability.allGroups')"
                :options="groupOptions"
              />
              <div class="availability-status">
                <Select
                  v-model="statusFilter"
                  :options="statusOptions"
                  :aria-label="t('channelMonitorV2.availability.filterStatus')"
                />
              </div>
              <div class="availability-status">
                <Select
                  v-model="sortOrder"
                  :options="sortOptions"
                  :aria-label="t('channelMonitorV2.preferences.sortLabel')"
                />
              </div>
              <AButton
                type="outline"
                class="monitor-favorites shrink-0"
                :aria-pressed="favoritesOnly"
                @click="favoritesOnly = !favoritesOnly"
              >{{ t('channelMonitorV2.preferences.favoritesOnly') }}</AButton>
            </div>
          </div>

          <!-- Row 3: Legend, Real Sample Coverage & Reset -->
          <div class="availability-legend" :class="{ 'has-reset': hasDimensionFilter || appliedSearch || statusFilter !== 'all' || favoritesOnly }">
            <div class="flex flex-wrap items-center gap-x-4 gap-y-1.5">
              <span v-for="item in legendItems" :key="item.state" class="inline-flex items-center gap-1.5">
                <i class="h-2 w-2 rounded-sm" :class="`legend-${item.state}`" aria-hidden="true" />
                {{ item.label }}
              </span>
            </div>
            <div class="ml-auto flex flex-wrap items-center gap-x-3 gap-y-1">
              <span v-if="summary.total > 0" class="tabular-nums">
                {{ t(byModel ? 'channelMonitorV2.modelCount' : 'channelMonitorV2.channels.summaryCounts', { total: summary.total }) }}
              </span>
              <span v-if="summary.noData || summary.insufficient" class="tabular-nums">
                {{ t('channelMonitorV2.availability.pendingSummary', { empty: summary.noData, insufficient: summary.insufficient }) }}
              </span>
              <button
                v-if="hasDimensionFilter || appliedSearch || statusFilter !== 'all' || favoritesOnly"
                type="button"
                class="availability-reset"
                @click="resetAllFilters"
              >
                {{ t('channelMonitorV2.clearFilters') }}
              </button>
            </div>
          </div>
        </div>

        <!-- Primary Scannable Channel Matrix or Line Trend -->
        <div class="availability-results" :aria-busy="refreshing">
          <MonitorTrendChart
            v-if="trendView === 'line'"
            :trend="snapshot?.trend || []"
            :coverage="snapshot?.coverage || null"
            :loading="loading && !snapshot"
          />
          <MonitorChannelCards
            v-else-if="matrix"
            :rows="visibleMatrixRows"
            :coverage="matrix.coverage"
            :health-mode="healthMode"
            :show-throughput="showThroughput"
            :loading="loading"
            :favorite-keys="favoriteKeys"
            :stale="dataStale"
            :group-rates="groupRates"
            :refresh-seconds="refreshSeconds"
            :empty-description="hasDimensionFilter || appliedSearch || statusFilter !== 'all' || favoritesOnly ? t('channelMonitorV2.channels.emptyFiltered') : undefined"
            @toggle-favorite="toggleFavorite"
            @inspect="inspectIncident"
            @select-group="selectGroup"
          />
          <div v-else-if="loading" class="grid min-h-[260px] grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3" aria-hidden="true">
            <div v-for="i in 3" :key="i" class="availability-placeholder h-44 animate-pulse rounded-xl" />
          </div>
          <div v-else class="monitor-fallback-empty">
            <p class="text-sm font-medium text-[var(--app-text-primary)]">
              {{ monitorDisabled ? t('channelMonitorV2.availability.disabled') : loadError || t('channelMonitorV2.channels.emptyNoTrafficTitle') }}
            </p>
            <p class="mt-1.5 max-w-lg text-xs leading-relaxed text-[var(--app-text-muted)]">
              {{ monitorDisabled ? t('channelMonitorV2.availability.disabledHint') : t('channelMonitorV2.channels.emptyNoTrafficDesc') }}
            </p>
          </div>
        </div>
      </section>

      <!-- Errors & User Ranking Breakdown -->
      <section class="card availability-details min-h-0 overflow-hidden !rounded-3xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] p-0 shadow-sm ring-1 ring-gray-900/5 dark:ring-white/5">
        <div class="flex flex-wrap items-center justify-between gap-3 border-b border-[var(--app-border-subtle)] px-5 py-3.5 sm:px-6">
          <h2 class="text-sm font-semibold text-[var(--app-text-primary)]">
            {{ t('channelMonitorV2.cards.details') }}
          </h2>
          <nav class="tabs w-full max-w-md sm:w-auto" role="tablist" :aria-label="t('channelMonitorV2.tabs.aria')">
            <button
              v-for="item in tabs"
              :key="item.value"
              type="button"
              role="tab"
              class="tab flex-1 sm:flex-none"
              :aria-selected="activeTab === item.value"
              :class="activeTab === item.value ? 'tab-active' : ''"
              @click="activeTab = item.value"
            >
              {{ item.label }}
            </button>
          </nav>
        </div>
        <div class="min-h-0 max-h-[min(52vh,520px)] overflow-auto p-4 sm:p-5">
          <div v-if="activeTab === 'errors'" class="space-y-2.5">
            <div
              v-for="row in errorRows"
              :key="row.category"
              class="rounded-xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)] p-3.5 text-sm"
              :class="row.ignored ? 'opacity-65' : ''"
            >
              <button
                type="button"
                class="grid w-full grid-cols-[minmax(100px,200px)_1fr_auto_auto] items-center gap-3 text-left"
                @click="toggleError(row.category)"
              >
                <span class="flex min-w-0 items-center gap-1.5 truncate text-[var(--app-text-primary)]">
                  <span class="truncate font-medium">{{ errorLabel(row.category) }}</span>
                  <span v-if="row.ignored" class="badge badge-gray shrink-0 !px-1.5 !py-0 text-[10px]">{{ t('channelMonitorV2.ignored') }}</span>
                </span>
                <span class="h-2 overflow-hidden rounded-full bg-slate-200 dark:bg-slate-700">
                  <i
                    class="block h-full rounded-full"
                    :class="row.ignored ? 'bg-slate-400 dark:bg-slate-500' : 'bg-gradient-to-r from-red-400 to-red-500'"
                    :style="{ width: `${Math.max(2, row.rate * 100)}%` }"
                  ></i>
                </span>
                <small
                  class="w-14 text-right text-xs tabular-nums"
                  :class="row.ignored ? 'text-[var(--app-text-muted)]' : 'text-[var(--app-text-secondary)]'"
                >{{ formatPercent(row.rate) }}</small>
                <Icon name="chevronDown" size="sm" :class="['text-[var(--app-text-muted)] transition-transform', expandedErrors.has(row.category) ? 'rotate-180' : '']" />
              </button>
              <div v-if="expandedErrors.has(row.category)" class="mt-3 space-y-2 border-t border-[var(--app-border-subtle)] pt-3">
                <template v-if="isAdmin && (row.details || []).length">
                  <div
                    v-for="(detail, index) in row.details || []"
                    :key="`${row.category}:${index}:${detail.message}`"
                    class="rounded-lg border border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] px-3 py-2 text-xs text-[var(--app-text-secondary)]"
                  >
                    <div class="mb-1 flex flex-wrap items-center gap-2">
                      <span class="badge badge-gray !px-1.5 !py-0 text-[10px]">{{ detail.platform || '-' }}</span>
                      <span class="truncate font-medium text-[var(--app-text-primary)]">{{ detail.model || '-' }}</span>
                      <span v-if="detail.status_code" class="text-[var(--app-text-muted)]">{{ t('channelMonitorV2.errorDetail.http', { code: detail.status_code }) }}</span>
                      <span v-if="detail.upstream_status_code" class="text-[var(--app-text-muted)]">{{ t('channelMonitorV2.errorDetail.upstream', { code: detail.upstream_status_code }) }}</span>
                      <span class="ml-auto text-[var(--app-text-muted)]">×{{ detail.count }}</span>
                    </div>
                    <p class="break-words leading-relaxed">{{ detail.message || detail.error_type || t('channelMonitorV2.errorDetail.noMessage') }}</p>
                  </div>
                </template>
                <p v-else class="text-xs text-[var(--app-text-muted)]">{{ t('channelMonitorV2.errorDetail.empty') }}</p>
              </div>
            </div>
          </div>

          <div v-else class="table-container border-0">
            <table class="table monitor-table min-w-[640px]">
              <thead>
                <tr>
                  <th class="w-16">{{ t('channelMonitorV2.table.rank') }}</th>
                  <th>{{ t('channelMonitorV2.table.user') }}</th>
                  <th>{{ t('channelMonitorV2.metrics.successRate') }}</th>
                  <th>{{ t('channelMonitorV2.metrics.ttftP50') }}</th>
                  <th v-if="showThroughput">{{ t('channelMonitorV2.metrics.tps') }}</th>
                  <th>{{ t('channelMonitorV2.metrics.cacheRate') }}</th>
                  <th v-if="showThroughput">{{ t('channelMonitorV2.metrics.rpm') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="row in userRows"
                  :key="row.user_id || row.display_label"
                  :class="row.is_self
                    ? 'bg-primary-50 ring-1 ring-inset ring-primary-200/80 dark:bg-primary-900/25 dark:ring-primary-700/50'
                    : ''"
                >
                  <td><MonitorRankBadge :rank="row.rank" /></td>
                  <td>
                    <strong
                      class="font-semibold"
                      :class="row.is_self ? 'text-primary-700 dark:text-primary-300' : 'text-[var(--app-text-primary)]'"
                    >
                      {{ row.display_label }}
                      <span
                        v-if="row.is_self"
                        class="badge badge-primary ml-2 !px-1.5 !py-0 text-[10px]"
                      >{{ t('channelMonitorV2.currentUser') }}</span>
                    </strong>
                  </td>
                  <td>
                    <span class="block tabular-nums">{{ successValue(row.metrics, row) }}</span>
                    <small class="text-xs text-[var(--app-text-muted)]">{{ t('channelMonitorV2.metrics.errorRateValue', { value: formatPercent(row.metrics.error_rate) }) }}</small>
                  </td>
                  <td>
                    <span class="block tabular-nums">{{ formatMs(row.metrics.ttft.p50_ms) }}</span>
                    <small class="text-xs text-[var(--app-text-muted)]">{{ latencyDetail(row.metrics.ttft) }}</small>
                  </td>
                  <td v-if="showThroughput" class="tabular-nums" :title="exactTps(row.metrics.tpm)">{{ formatTps(row.metrics.tpm) }}</td>
                  <td class="tabular-nums">{{ cacheValue(row.metrics, row) }}</td>
                  <td v-if="showThroughput" class="tabular-nums">{{ formatRate(row.metrics.rpm) }}</td>
                </tr>
              </tbody>
            </table>
          </div>

          <div v-if="tabLoading" class="empty-state py-10 text-sm text-[var(--app-text-muted)]">{{ t('common.loading') }}</div>
          <div v-else-if="activeRowsEmpty" class="empty-state py-8">
            <p class="empty-state-title text-sm font-semibold text-[var(--app-text-primary)]">
              {{
                bootstrapActive
                  ? t('channelMonitorV2.bootstrap.title')
                  : t('channelMonitorV2.empty.title')
              }}
            </p>
            <p class="empty-state-description text-xs text-[var(--app-text-muted)]">
              {{
                bootstrapActive
                  ? t('channelMonitorV2.bootstrap.description')
                  : t('channelMonitorV2.empty.description')
              }}
            </p>
          </div>
        </div>
      </section>

      <MonitorIncidentDialog
        :show="Boolean(incidentRow)"
        :row="incidentRow"
        :coverage="incidentCoverage"
        :window="incidentWindow"
        :metrics="incidentMetrics"
        :health="incidentHealth"
        :errors="incidentErrors"
        :loading="incidentLoading"
        :error="incidentError"
        :is-admin="isAdmin"
        :stale="dataStale"
        @close="closeIncident"
        @retry="loadIncident"
      />
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AButton from '@arco-design/web-vue/es/button'
import AInput from '@arco-design/web-vue/es/input'
import ATag from '@arco-design/web-vue/es/tag'
import AProgress from '@arco-design/web-vue/es/progress'
import '@arco-design/web-vue/es/button/style/css.js'
import '@arco-design/web-vue/es/input/style/css.js'
import '@arco-design/web-vue/es/tag/style/css.js'
import '@arco-design/web-vue/es/progress/style/css.js'
import AppLayout from '@/components/layout/AppLayout.vue'
import WebsiteStatusLink from '@/components/user/monitor/WebsiteStatusLink.vue'
import Icon from '@/components/icons/Icon.vue'
import Select from '@/components/common/Select.vue'
import { CONCRETE_PLATFORM_OPTIONS } from '@/constants/platforms'
import FilterMultiSelect from '@/features/channel-monitor-v2/FilterMultiSelect.vue'
import MetricCell from '@/features/channel-monitor-v2/MetricCell.vue'
import MonitorRankBadge from '@/features/channel-monitor-v2/MonitorRankBadge.vue'
import MonitorTrendChart from '@/features/channel-monitor-v2/MonitorTrendChart.vue'
import MonitorChannelCards from '@/features/channel-monitor-v2/MonitorChannelCards.vue'
import MonitorIncidentDialog from '@/features/channel-monitor-v2/MonitorIncidentDialog.vue'
import { monitorFreshness, monitorRowKey, preferenceKey, readPreferences, savePreferences, sortMonitorRows, type MonitorSort } from '@/features/channel-monitor-v2/monitorPreferences'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import { isChannelMonitorThroughputHidden, isChannelMonitorUserRankingHidden } from '@/utils/featureFlags'
import * as api from '@/api/channelMonitorV2'
import { getAvailable, getUserGroupRates } from '@/api/groups'
import { useChannelMonitorFormat } from '@/composables/useChannelMonitorFormat'
import type {
  HealthState,
  MonitorCoverage,
  MonitorDimensions,
  MonitorErrorRow,
  MonitorFilter,
  MonitorHealth,
  MonitorMatrixRow,
  MonitorMetric,
  MonitorMatrixResponse,
  MonitorRange,
  MonitorSnapshot,
  MonitorUserRow,
} from '@/api/channelMonitorV2'
import {
  formatLatencyKpiSecondary,
  formatLatencyPrivacy,
  formatMonitorMs,
  formatMonitorPercent,
  formatMonitorThroughput,
  formatMonitorTokensPerSecond,
  tokensPerSecondFromTpm,
  monitorErrorCategoryLabel,
  ttftDisplayState,
} from '@/features/channel-monitor-v2/monitorFormat'

type Tab = 'errors' | 'users'
type HealthMode = 'overall' | 'success' | 'ttft' | 'cache'
type TrendView = 'pulse' | 'line'

const route = useRoute()
const router = useRouter()
const MATRIX_GROUP_BY = 'platform_group' as const
const byModel = ref(route.query.breakdown === 'model')
const matrixGroupBy = computed(() => byModel.value ? 'platform_group_model' as const : MATRIX_GROUP_BY)
const authStore = useAuthStore()
const appStore = useAppStore()
const { t, te, locale } = useI18n()
const { providerLabel } = useChannelMonitorFormat()
const isAdmin = computed(() => authStore.isAdmin)
/** Admins always see RPM/TPM; users honor the hide-throughput system setting. */
const showThroughput = computed(() => isAdmin.value || !isChannelMonitorThroughputHidden())
/** Admins always see ranking; users honor the hide-user-ranking system setting. */
const showUserRanking = computed(() => isAdmin.value || !isChannelMonitorUserRankingHidden())

const ranges: MonitorRange[] = ['90m', '24h', '7d', '30d']
const tabs = computed(() => {
  const items: Array<{ value: Tab; label: string }> = [{ value: 'errors', label: t('channelMonitorV2.tabs.errors') }]
  if (showUserRanking.value) items.push({ value: 'users', label: t('channelMonitorV2.tabs.users') })
  return items
})
const healthModeOptions = computed(() => [
  { value: 'overall' as HealthMode, label: t('channelMonitorV2.healthMode.overall') },
  { value: 'success' as HealthMode, label: t('channelMonitorV2.healthMode.success') },
  { value: 'ttft' as HealthMode, label: t('channelMonitorV2.healthMode.ttft') },
  { value: 'cache' as HealthMode, label: t('channelMonitorV2.healthMode.cache') },
])

const saved = readPreferences(preferenceKey(authStore.user?.id))
function initialValue(key: keyof typeof saved): unknown {
  return Object.prototype.hasOwnProperty.call(route.query, key) ? route.query[key] : saved[key]
}
const filter = ref<MonitorFilter>({
  range: parseRange(initialValue('range')),
  platforms: csv(initialValue('platform')),
  groupIds: csv(initialValue('group')).map(Number).filter(id => Number.isSafeInteger(id) && id > 0),
  models: [],
})
const activeTab = ref<Tab>(parseTab(initialValue('tab'), showUserRanking.value))
const healthMode = ref<HealthMode>(parseHealthMode(initialValue('health_mode')))
const trendView = ref<TrendView>(parseTrendView(initialValue('trend_view')))
const dimensions = ref<MonitorDimensions>({ platforms: [], groups: [], models: [] })
const dimensionsLoaded = ref(false)
const snapshot = ref<MonitorSnapshot | null>(null)
const matrix = ref<MonitorMatrixResponse | null>(null)
const errorRows = ref<MonitorErrorRow[]>([])
const userRows = ref<MonitorUserRow[]>([])
const loading = ref(false)
const tabLoading = ref(false)
const refreshing = ref(false)
const mobileFiltersOpen = ref(false)
const loadError = ref('')
const monitorDisabled = ref(false)
type AvailabilityStatus = 'all' | 'healthy' | 'warning' | 'critical' | 'noData' | 'insufficient'
const legacyGrouping = initialValue('group_by')
const searchDraft = ref(!['platform_group_model', 'platform_model'].includes(String(legacyGrouping)) && typeof initialValue('q') === 'string' ? String(initialValue('q')) : '')
const appliedSearch = ref(searchDraft.value.trim())
const statusFilter = ref<AvailabilityStatus>(parseStatus(initialValue('status')))
const sortOrder = ref<MonitorSort>(['health', 'success', 'latency', 'name'].includes(String(initialValue('sort'))) ? initialValue('sort') as MonitorSort : 'health')
const favoritesOnly = ref(initialValue('favorites_only') === true || initialValue('favorites_only') === '1')
// Promote older model favorites to their corresponding channel group.
const favoriteKeys = ref([...new Set((saved.favorites || []).flatMap(key => {
  const [platform, , groupId] = JSON.parse(key)
  return groupId ? [monitorRowKey({ platform, group_id: groupId })] : []
}))])
const groupRates = ref<Record<number, number>>({})
const nextRefresh = ref(0)
const refreshSeconds = computed(() => Math.max(0, Math.ceil((nextRefresh.value - now.value) / 1000)))
const now = ref(Date.now())
const freshness = computed(() => monitorFreshness(snapshot.value?.coverage, snapshot.value?.config.refresh_interval_seconds || 300, now.value))
const dataStale = computed(() => !monitorDisabled.value && freshness.value.stale)
const sortOptions = computed(() => (['health', 'success', 'latency', 'name'] as const).map(value => ({ value, label: t(`channelMonitorV2.preferences.sort.${value}`) })))
const expandedErrors = ref(new Set<string>())
const incidentRow = ref<MonitorMatrixRow | null>(null)
const incidentWindow = ref<{start: string; end: string} | null>(null)
const incidentCoverage = ref<MonitorCoverage | null>(null)
const incidentMetrics = ref<MonitorMetric | null>(null)
const incidentHealth = ref<MonitorHealth | null>(null)
const incidentErrors = ref<MonitorErrorRow[]>([])
const incidentLoading = ref(false)
const incidentError = ref('')
let incidentController: AbortController | null = null
let incidentSequence = 0
let freshnessTimer: number | null = null
let controller: AbortController | null = null
let sequence = 0
let autoRefreshTimer: number | null = null

const hasDimensionFilter = computed(
  () => filter.value.platforms.length + filter.value.groupIds.length > 0
)
const platformOptions = computed(() =>
  (dimensions.value.platforms || []).map((item) => ({
    value: item.value,
    label: item.label && item.label !== item.value
      ? item.label
      : item.value === 'anthropic'
        ? 'Claude'
        : CONCRETE_PLATFORM_OPTIONS.find(option => option.value === item.value)?.label || item.value,
  }))
)
const platformShortcuts = computed(() => {
  const priority = ['openai', 'anthropic', 'grok', 'deepseek']
  return [...platformOptions.value].sort((a, b) => {
    const rank = (value: string) => priority.includes(value) ? priority.indexOf(value) : priority.length
    return rank(a.value) - rank(b.value) || a.label.localeCompare(b.label)
  })
})
function selectPlatforms(platforms: string[]) {
  const groups = new Set(dimensions.value.groups.filter(item => groupInScope(item, platforms)).map(item => item.id))
  const groupIds = dimensionsLoaded.value ? filter.value.groupIds.filter(id => groups.has(id)) : filter.value.groupIds
  filter.value = { ...filter.value, platforms, groupIds }
}
const selectedPlatformIds = computed({ get: () => filter.value.platforms, set: selectPlatforms })
function groupInScope(item: MonitorDimensions['groups'][number], platforms: string[]) {
  if (!platforms.length) return true
  return item.platforms === undefined
    ? !item.platform || platforms.includes(item.platform)
    : item.platforms.some(platform => platforms.includes(platform))
}
const groupOptions = computed(() =>
  (dimensions.value.groups || [])
    .filter(item => groupInScope(item, filter.value.platforms))
    .map((item) => ({
      value: String(item.id),
      label: item.platform ? `${item.platform} / ${item.name || `#${item.id}`}` : item.name || `#${item.id}`,
    }))
)
const selectedGroupIds = computed({
  get: () => filter.value.groupIds.map(String),
  set: (value: string[]) => { filter.value.groupIds = value.map(Number).filter(id => Number.isSafeInteger(id) && id > 0) },
})
watch([dimensionsLoaded, groupOptions], () => {
  if (!dimensionsLoaded.value) return
  const groups = new Set(groupOptions.value.map(item => item.value))
  const groupIds = filter.value.groupIds.filter(id => groups.has(String(id)))
  if (groupIds.length !== filter.value.groupIds.length) filter.value.groupIds = groupIds
}, { flush: 'post' })
const activeRowsEmpty = computed(() => (activeTab.value === 'errors' ? errorRows.value : userRows.value).length === 0)
const bootstrapActive = computed(() => Boolean(snapshot.value?.coverage?.bootstrap?.active))
const bootstrapPercent = computed(() => {
  const raw = snapshot.value?.coverage?.bootstrap?.progress_percent
  if (typeof raw !== 'number' || Number.isNaN(raw)) return 0
  return Math.min(100, Math.max(0, Math.round(raw)))
})
const matrixRows = computed(() => (matrix.value?.items || []).filter(row => row.group_id && row.group_id > 0 && Boolean(row.model) === byModel.value))

function hasMetricData(metrics: MonitorMetric, row?: { metrics: MonitorMetric; buckets?: unknown[] }) {
  return metrics.has_data ?? Boolean(row?.buckets?.length || metrics.request_count > 0 || metrics.ttft.p50_ms != null || metrics.duration.p50_ms != null || (metrics.success_rate ?? 0) > 0 || metrics.error_rate > 0)
}
function successValue(metrics: MonitorMetric, row?: { metrics: MonitorMetric; buckets?: unknown[] }) {
  if (!hasMetricData(metrics, row)) return '—'
  return formatPercent(metrics.success_rate ?? 1 - metrics.error_rate)
}
function cacheValue(metrics: MonitorMetric, row?: { metrics: MonitorMetric; buckets?: unknown[] }) {
  if (!hasMetricData(metrics, row) || metrics.cache_rate_available === false) return '—'
  return formatPercent(metrics.cache_rate)
}
function rowAvailability(row: MonitorMatrixRow): Exclude<AvailabilityStatus, 'all'> {
  if (!hasMetricData(row.metrics, row)) return 'noData'
  return row.health.overall === 'unknown' ? 'insufficient' : row.health.overall
}
function parseStatus(value: unknown): AvailabilityStatus {
  return ['healthy', 'warning', 'critical', 'noData', 'insufficient'].includes(String(value)) ? value as AvailabilityStatus : 'all'
}
const searchedMatrixRows = computed(() => {
  const query = appliedSearch.value.toLocaleLowerCase()
  return matrixRows.value.filter(row =>
    !query || [row.platform, providerLabel(row.platform), row.group_name, row.model, ...(row.affected_models ?? []), ...(row.unrated_model_errors ?? [])].some(value => value?.toLocaleLowerCase().includes(query))
  )
})
const visibleMatrixRows = computed(() => sortMonitorRows(searchedMatrixRows.value.filter(row =>
  (statusFilter.value === 'all' || rowAvailability(row) === statusFilter.value) &&
  (!favoritesOnly.value || favoriteKeys.value.includes(monitorRowKey(row)))
), sortOrder.value, favoriteKeys.value))
const summary = computed(() => {
  const counts = { total: 0, healthy: 0, warning: 0, critical: 0, noData: 0, insufficient: 0 }
  for (const row of searchedMatrixRows.value) { counts.total++; counts[rowAvailability(row)]++ }
  return counts
})
const legendItems = computed(() => [
  { state: 'healthy', label: t('channelMonitorV2.availability.healthy') },
  { state: 'warning', label: t('channelMonitorV2.availability.warning') },
  { state: 'critical', label: t('channelMonitorV2.availability.critical') },
  { state: 'unknown', label: t('channelMonitorV2.availability.unknownLegend') },
])
const statusOptions = computed(() => [
  { value: 'all', label: t('channelMonitorV2.availability.allStatuses') },
  ...(['healthy', 'warning', 'critical', 'noData', 'insufficient'] as const).map(value => ({ value, label: t(`channelMonitorV2.availability.${value}`) })),
])
function applySearch() { appliedSearch.value = searchDraft.value.trim() }
function onSearchInput(value: string) { if (!value) appliedSearch.value = '' }
function resetAllFilters() { searchDraft.value = ''; appliedSearch.value = ''; statusFilter.value = 'all'; favoritesOnly.value = false; clearDimensions() }
function selectGroup(row: MonitorMatrixRow) {
  if (row.group_id) selectedGroupIds.value = [String(row.group_id)]
}
function closeIncident() {
  incidentController?.abort()
  incidentSequence++
  incidentRow.value = null
  incidentLoading.value = false
}
function inspectIncident(selection: {row: MonitorMatrixRow; bucketStart?: string; bucketEnd?: string}) {
  const coverage = matrix.value?.coverage
  if (!coverage) return
  const start = selection.bucketStart || coverage.requested_start
  const end = selection.bucketEnd || coverage.requested_end || coverage.data_through
  if (!Number.isFinite(Date.parse(start)) || !Number.isFinite(Date.parse(end)) || Date.parse(start) >= Date.parse(end)) return
  incidentRow.value = selection.row
  incidentCoverage.value = coverage
  incidentWindow.value = { start, end }
  void loadIncident()
}
async function loadIncident() {
  if (!incidentRow.value || !incidentWindow.value) return
  incidentController?.abort()
  const request = new AbortController()
  incidentController = request
  const id = ++incidentSequence
  const row = incidentRow.value
  const scoped: MonitorFilter = {
    range: filter.value.range, platforms: [row.platform],
    groupIds: row.group_id ? [row.group_id] : [...filter.value.groupIds],
    models: row.model ? [row.model] : [], ...incidentWindow.value,
  }
  incidentLoading.value = true
  incidentError.value = ''
  incidentErrors.value = []
  incidentMetrics.value = null
  incidentHealth.value = null
  try {
    const [metrics, errors] = await Promise.all([
      api.getMatrix(scoped, row.model ? 'platform_group_model' : 'platform_group', isAdmin.value, request.signal),
      api.getErrors(scoped, isAdmin.value, request.signal),
    ])
    if (id !== incidentSequence) return
    const result = metrics.items.find(item => monitorRowKey(item) === monitorRowKey(row))
    incidentCoverage.value = metrics.coverage
    incidentMetrics.value = result?.metrics || null
    incidentHealth.value = result?.health || null
    incidentErrors.value = errors.items || []
  } catch (error) {
    const e = error as {name?: string; code?: string}
    if (id === incidentSequence && e.name !== 'AbortError' && e.name !== 'CanceledError' && e.code !== 'ERR_CANCELED') incidentError.value = extractApiErrorMessage(error, t('channelMonitorV2.detailLoadFailed'))
  } finally {
    if (id === incidentSequence) incidentLoading.value = false
  }
}
function handleLoadFailure(error: unknown, id: number) {
  const e = error as { name?: string; code?: string; reason?: string }
  if (id !== sequence || e.name === 'AbortError' || e.name === 'CanceledError' || e.code === 'ERR_CANCELED') return
  monitorDisabled.value = e.reason === 'CHANNEL_MONITOR_DISABLED'
  loadError.value = extractApiErrorMessage(error, t('channelMonitorV2.loadFailed'))
  if (monitorDisabled.value) { closeIncident(); snapshot.value = null; matrix.value = null; errorRows.value = []; userRows.value = [] }
  scheduleAutoRefresh()
}
function onVisibilityChange() {
  if (document.visibilityState === 'visible' && !loading.value && !refreshing.value) void reload(true)
}

function csv(value: unknown) {
  return Array.isArray(value) ? value.map(String).filter(Boolean) : typeof value === 'string' ? value.split(',').filter(Boolean) : []
}
function parseRange(value: unknown): MonitorRange {
  return ['90m', '24h', '7d', '30d'].includes(String(value)) ? (value as MonitorRange) : '90m'
}
function parseTab(value: unknown, allowUsers: boolean): Tab {
  return value === 'users' && allowUsers ? 'users' : 'errors'
}
function parseHealthMode(value: unknown): HealthMode {
  const allowed: HealthMode[] = ['overall', 'success', 'ttft', 'cache']
  return allowed.includes(value as HealthMode) ? (value as HealthMode) : 'overall'
}
function parseTrendView(value: unknown): TrendView {
  return value === 'line' ? 'line' : 'pulse'
}
function persistPreferences() {
  savePreferences(preferenceKey(authStore.user?.id), {
    range: filter.value.range, platform: filter.value.platforms, group: filter.value.groupIds,
    q: appliedSearch.value, status: statusFilter.value, group_by: MATRIX_GROUP_BY, health_mode: healthMode.value,
    trend_view: trendView.value, tab: activeTab.value, sort: sortOrder.value,
    favorites_only: favoritesOnly.value, favorites: favoriteKeys.value,
  })
}
function toggleFavorite(row: MonitorMatrixRow) {
  const key = monitorRowKey(row)
  favoriteKeys.value = favoriteKeys.value.includes(key) ? favoriteKeys.value.filter(item => item !== key) : [...favoriteKeys.value, key].slice(-500)
}
function syncQuery() {
  persistPreferences()
  void router.replace({
    query: {
      q: appliedSearch.value || undefined,
      status: statusFilter.value !== 'all' ? statusFilter.value : undefined,
      sort: sortOrder.value !== 'health' ? sortOrder.value : undefined,
      favorites_only: favoritesOnly.value ? '1' : undefined,
      range: filter.value.range,
      platform: filter.value.platforms.join(',') || undefined,
      group: filter.value.groupIds.join(',') || undefined,
      group_by: MATRIX_GROUP_BY,
      breakdown: byModel.value ? 'model' : undefined,
      health_mode: healthMode.value,
      trend_view: trendView.value === 'line' ? 'line' : undefined,
      tab: activeTab.value,
    },
  })
}
async function loadDimensions(signal?: AbortSignal, id = sequence) {
  const rangeOnly: MonitorFilter = {
    range: filter.value.range,
    platforms: [],
    groupIds: [],
    models: [],
  }
  const next = await api.getDimensions(rangeOnly, isAdmin.value, signal)
  if (id !== sequence) return
  dimensions.value = next
  dimensionsLoaded.value = true
}

async function loadMetrics(signal?: AbortSignal, id = sequence) {
  const [nextSnapshot, nextMatrix] = await Promise.all([
    api.getSnapshot(filter.value, isAdmin.value, signal),
    api.getMatrix(filter.value, matrixGroupBy.value, isAdmin.value, signal),
  ])
  if (id !== sequence) return
  now.value = Date.now()
  snapshot.value = nextSnapshot
  matrix.value = nextMatrix
  loadError.value = ''
  monitorDisabled.value = false
  scheduleAutoRefresh()
  await loadTab(signal, id)
}

async function reload(silent = true) {
  controller?.abort()
  const request = new AbortController()
  controller = request
  const id = ++sequence
  refreshing.value = true
  if (!silent) loading.value = true
  try {
    await Promise.all([
      loadDimensions(request.signal, id),
      loadMetrics(request.signal, id),
    ])
  } catch (error) {
    handleLoadFailure(error, id)
  } finally {
    if (id === sequence) {
      loading.value = false
      tabLoading.value = false
      refreshing.value = false
    }
  }
}

async function reloadMetricsOnly(silent = true) {
  controller?.abort()
  const request = new AbortController()
  controller = request
  const id = ++sequence
  refreshing.value = true
  if (!silent) loading.value = true
  try {
    await loadMetrics(request.signal, id)
  } catch (error) {
    handleLoadFailure(error, id)
  } finally {
    if (id === sequence) {
      loading.value = false
      tabLoading.value = false
      refreshing.value = false
    }
  }
}
async function loadTab(signal?: AbortSignal, id = sequence) {
  tabLoading.value = true
  try {
    if (activeTab.value === 'errors') {
      const result = await api.getErrors(filter.value, isAdmin.value, signal)
      if (id === sequence && activeTab.value === 'errors') errorRows.value = result.items || []
    } else if (showUserRanking.value) {
      const result = await api.getUsers(filter.value, isAdmin.value, signal)
      if (id === sequence && activeTab.value === 'users') userRows.value = result.items || []
    } else {
      userRows.value = []
    }
  } catch (error) {
    const e = error as { name?: string; code?: string }
    if (e?.name === 'AbortError' || e?.name === 'CanceledError' || e?.code === 'ERR_CANCELED') return
    if (id === sequence) appStore.showError(extractApiErrorMessage(error, t('channelMonitorV2.detailLoadFailed')))
  } finally {
    if (id === sequence) tabLoading.value = false
  }
}
function setRange(value: MonitorRange) {
  filter.value.range = value
}
function clearDimensions() {
  filter.value = {
    ...filter.value,
    platforms: [],
    groupIds: [],
    models: [],
  }
}
function scheduleAutoRefresh() {
  if (autoRefreshTimer) {
    window.clearInterval(autoRefreshTimer)
    autoRefreshTimer = null
  }
  const seconds = bootstrapActive.value
    ? 10
    : snapshot.value?.config?.refresh_interval_seconds || 300
  nextRefresh.value = Date.now() + seconds * 1000
  autoRefreshTimer = window.setInterval(() => {
    if (document.visibilityState !== 'hidden' && !loading.value && !refreshing.value) {
      void reload(true)
    }
  }, Math.max(bootstrapActive.value ? 10 : 60, seconds) * 1000)
}
function formatRate(value: number) {
  return formatMonitorThroughput(value)
}
function exactRate(value: number) {
  return Intl.NumberFormat(locale.value || undefined, { maximumFractionDigits: 2 }).format(value || 0)
}
function formatTps(tpm: number | null | undefined) {
  return formatMonitorTokensPerSecond(tpm)
}
function exactTps(tpm: number | null | undefined) {
  return Intl.NumberFormat(locale.value || undefined, { maximumFractionDigits: 3 }).format(
    tokensPerSecondFromTpm(tpm),
  )
}
function formatPercent(value: number) {
  return formatMonitorPercent(value)
}
function formatMs(value: number | null) {
  return formatMonitorMs(value)
}
function ttftCellState(state: HealthState | undefined, metric: { p50_ms: number | null; sample_count?: number }) {
  return ttftDisplayState(state, metric)
}
function latencyDetail(metric: {
  p50_ms: number | null
  p90_ms?: number | null
  p95_ms: number | null
  avg_ms?: number | null
}) {
  return formatLatencyPrivacy(metric.p50_ms, metric.p90_ms, metric.avg_ms, metric.p95_ms)
}
function latencyKpiSecondary(metric: {
  p90_ms?: number | null
  p95_ms: number | null
  avg_ms?: number | null
}) {
  return formatLatencyKpiSecondary(metric.avg_ms, metric.p90_ms, metric.p95_ms)
}
function formatTime(value: string) {
  if (!Number.isFinite(Date.parse(value))) return '—'
  return new Intl.DateTimeFormat(locale.value || undefined, {
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  }).format(new Date(value))
}
function errorLabel(value: string) {
  const key = `channelMonitorV2.errorCategories.${value}`
  return te(key) ? t(key) : monitorErrorCategoryLabel(value)
}
function toggleError(category: string) {
  const next = new Set(expandedErrors.value)
  if (next.has(category)) next.delete(category)
  else next.add(category)
  expandedErrors.value = next
}

let lastRange: MonitorRange = filter.value.range
watch(
  filter,
  () => {
    closeIncident()
    syncQuery()
    const rangeChanged = filter.value.range !== lastRange
    lastRange = filter.value.range
    if (rangeChanged) void reload(true)
    else void reloadMetricsOnly(true)
  },
  { deep: true }
)
watch(byModel, () => {
  closeIncident()
  matrix.value = null
  syncQuery()
  void reloadMetricsOnly(true)
})
watch(healthMode, syncQuery)
watch(trendView, syncQuery)
watch(activeTab, () => {
  syncQuery()
  void loadTab()
})
watch(showUserRanking, (allowed) => {
  if (!allowed && activeTab.value === 'users') {
    activeTab.value = 'errors'
  }
})
watch([appliedSearch, statusFilter, sortOrder, favoritesOnly], syncQuery)
watch(favoriteKeys, persistPreferences)
onMounted(() => {
  freshnessTimer = window.setInterval(() => { now.value = Date.now() }, 1000)
  document.addEventListener('visibilitychange', onVisibilityChange)
  void reload(false)
  void Promise.allSettled([getAvailable(), getUserGroupRates()]).then(([groups, overrides]) => {
    const baseRates = groups.status === 'fulfilled' ? Object.fromEntries(groups.value.map(group => [group.id, group.rate_multiplier])) : {}
    groupRates.value = { ...baseRates, ...(overrides.status === 'fulfilled' ? overrides.value : {}) }
  })
})
onBeforeUnmount(() => {
  document.removeEventListener('visibilitychange', onVisibilityChange)
  controller?.abort()
  incidentController?.abort()
  if (freshnessTimer) window.clearInterval(freshnessTimer)
  if (autoRefreshTimer) window.clearInterval(autoRefreshTimer)
})
</script>

<style scoped>
.availability-page {
  max-width: 100rem;
  margin-inline: auto;
  color: var(--app-text-primary);
}
.availability-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  flex-wrap: wrap;
  gap: .85rem 1.25rem;
  padding: 1rem 1.25rem;
  border: 1px solid var(--app-border-subtle);
  border-radius: 14px;
  background: var(--app-surface-card);
  box-shadow: 0 1px 2px rgb(15 23 42 / 4%);
}
.monitor-header-brand {
  display: flex;
  flex-direction: column;
  gap: .4rem;
  min-width: 0;
}
.monitor-title-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: .5rem .6rem;
}
.monitor-page-title {
  font-size: 1.25rem;
  font-weight: 650;
  letter-spacing: -.015em;
  line-height: 1.3;
  color: var(--app-text-primary);
}
.monitor-meta-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: .3rem .45rem;
  font-size: .75rem;
  color: var(--app-text-muted);
}
.monitor-freshness-line {
  display: inline-flex;
  align-items: center;
  gap: .38rem;
}
.monitor-live-dot {
  width: .45rem;
  height: .45rem;
  border-radius: 50%;
  flex: none;
}
.dot-live { background: #00b42a; }
.dot-syncing { background: rgb(var(--primary-6)); animation: pulse 1.2s ease-in-out infinite; }
.dot-stale { background: #ff7d00; }
.dot-idle { background: var(--app-border-strong); }
.monitor-meta-sep { opacity: .55; }
.availability-summary {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: .35rem;
  color: var(--app-text-secondary);
  font-variant-numeric: tabular-nums;
}
.monitor-header-controls {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: .5rem;
  min-width: 0;
}
.availability-ranges {
  display: inline-flex;
  align-items: center;
  gap: .15rem;
  border: 1px solid var(--app-border-subtle);
  border-radius: 8px;
  background: var(--app-surface-subtle);
  padding: .18rem;
}
.availability-ranges button {
  border: 1px solid transparent;
  border-radius: 6px;
  padding: .26rem .65rem;
  color: var(--app-text-secondary);
  font-size: .75rem;
  font-weight: 500;
  white-space: nowrap;
  transition: background-color .15s, color .15s;
}
.availability-ranges button:hover:not(.selected) {
  color: var(--app-text-primary);
}
.availability-ranges button.selected {
  border-color: var(--app-border-subtle);
  background: var(--app-surface-card);
  color: rgb(var(--primary-6));
  font-weight: 600;
  box-shadow: 0 1px 2px rgb(15 23 42 / 7%);
}
.availability-action,
.availability-settings {
  display: inline-flex;
  flex: none;
  min-height: 2rem;
  align-items: center;
  justify-content: center;
  gap: .35rem;
  border: 1px solid var(--app-border-subtle);
  border-radius: 8px;
  background: var(--app-surface-card);
  padding: .32rem .68rem;
  color: var(--app-text-secondary);
  font-size: .75rem;
  font-weight: 500;
  transition: border-color .15s, background-color .15s, color .15s;
}
.availability-action:hover:not(:disabled),
.availability-settings:hover:not(:disabled) {
  border-color: var(--app-border-strong);
  background: var(--app-surface-subtle);
  color: var(--app-text-primary);
}
.availability-settings:disabled {
  cursor: wait;
  opacity: .6;
}
.availability-settings[aria-pressed='true'] {
  border-color: rgb(var(--primary-6));
  background: rgb(var(--primary-6) / 10%);
  color: rgb(var(--primary-6));
  font-weight: 600;
}
.availability-action {
  border-color: rgb(var(--primary-6));
  background: rgb(var(--primary-6));
  color: #ffffff;
}
.availability-action:hover:not(:disabled) {
  border-color: rgb(var(--primary-7));
  background: rgb(var(--primary-7));
  color: #ffffff;
}
.availability-action:focus-visible,
.availability-ranges button:focus-visible,
.availability-settings:focus-visible {
  outline: 2px solid rgb(var(--primary-6));
  outline-offset: 2px;
}

.availability-workspace,
.availability-results { min-width: 0; }

.channel-filters {
  margin-bottom: 1rem;
  padding: .9rem 1rem;
  border: 1px solid var(--app-border-subtle);
  border-radius: 14px;
  background: var(--app-surface-card);
  box-shadow: 0 1px 2px rgb(15 23 42 / 3%);
}
.channel-filters-top {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: .6rem 1rem;
}
.availability-platforms {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: .4rem;
}
.availability-platforms button {
  border: 1px solid var(--app-border-subtle);
  border-radius: 7px;
  background: var(--app-surface-subtle);
  padding: .3rem .65rem;
  color: var(--app-text-secondary);
  font-size: .75rem;
  font-weight: 500;
  transition: border-color .15s, background-color .15s, color .15s;
}
.availability-platforms button:hover:not(:disabled):not(.selected) {
  border-color: var(--app-border-strong);
  color: var(--app-text-primary);
}
.availability-platforms button.selected {
  border-color: rgb(var(--primary-6));
  background: rgb(var(--primary-6));
  color: #ffffff;
  font-weight: 600;
}
.availability-platforms button:disabled { opacity: .55; }
.monitor-view-modes {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: .5rem;
}
.availability-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: .6rem;
  min-width: 0;
  margin-top: .75rem;
  padding-top: .75rem;
  border-top: 1px solid var(--app-border-subtle);
}
.availability-search {
  display: flex;
  flex: 0 1 20rem;
  min-width: 0;
  align-items: center;
  gap: .45rem;
}
.availability-search-input {
  flex: 1;
  min-width: 0;
  font-size: .8125rem;
}
.monitor-secondary-filters {
  display: flex;
  flex: 1 1 44rem;
  flex-wrap: wrap;
  align-items: center;
  justify-content: flex-end;
  gap: .5rem;
  min-width: 0;
  max-width: 100%;
  margin-inline-start: auto;
}
.availability-status { width: min(100%, 9.5rem); }
.monitor-favorites[aria-pressed="true"] {
  border-color: rgb(var(--primary-6));
  background: rgba(var(--primary-6), .1);
}
.availability-legend {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: .45rem 1rem;
  margin-top: .7rem;
  padding-top: .65rem;
  border-top: 1px dashed var(--app-border-subtle);
  color: var(--app-text-muted);
  font-size: .72rem;
}
.availability-reset {
  border-radius: 4px;
  color: rgb(var(--primary-6));
  font-weight: 600;
  text-decoration: underline;
  text-underline-offset: .2em;
}
.legend-healthy { background: #00b42a; }
.legend-warning { background: #ff9a2e; }
.legend-critical { background: #f53f3f; }
.legend-unknown { background: #94a3b8; }

.availability-notice {
  display: flex;
  align-items: flex-start;
  gap: .75rem;
  border: 1px solid rgb(255 125 0 / 35%);
  border-radius: 12px;
  background: rgb(255 125 0 / 8%);
  padding: .85rem 1rem;
  color: #b45309;
  font-size: .8125rem;
}
.dark .availability-notice {
  border-color: rgb(255 154 46 / 35%);
  background: rgb(255 125 0 / 14%);
  color: #fcd34d;
}
.availability-notice-error {
  border-color: rgb(245 63 63 / 35%);
  background: rgb(245 63 63 / 8%);
  color: #b91c1c;
}
.dark .availability-notice-error {
  border-color: rgb(245 63 63 / 40%);
  background: rgb(245 63 63 / 14%);
  color: #fca5a5;
}
.availability-notice-action {
  border-radius: 6px;
  padding: .2rem .5rem;
  font-weight: 600;
  text-decoration: underline;
  text-underline-offset: 3px;
}
.monitor-fallback-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  border: 1px dashed var(--app-border-strong);
  border-radius: 14px;
  background: var(--app-surface-card);
  padding: 3rem 1.25rem;
}
.availability-placeholder { background: var(--app-surface-subtle); }
.monitor-mobile-filters-toggle { display: none; }

@media (max-width: 1199px) {
  .monitor-secondary-filters { justify-content: flex-start; }
}

@media (max-width: 639px) {
  .availability-header { padding: .8rem 1rem; }
  .monitor-header-status,
  .availability-summary { display: none; }
  .monitor-kpi-strip {
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: .5rem;
  }
  .monitor-kpi-strip :deep(.monitor-kpi-card) {
    min-height: 0 !important;
    padding: .6rem !important;
    border-radius: 12px !important;
  }
  .monitor-kpi-strip :deep(.stat-value) { font-size: 1.125rem; }
  .monitor-kpi-strip :deep(.stat-label) {
    padding-right: 0;
    white-space: normal;
    line-height: 1.15;
  }
  .monitor-mobile-filters-toggle { display: inline-flex; }
  .availability-search { flex: 1 1 13rem; }
  .monitor-secondary-filters {
    display: grid;
    flex-basis: 100%;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    margin-inline-start: 0;
  }
  .monitor-secondary-filters > div { width: auto; }
  .monitor-favorites { justify-self: start; }
  .monitor-secondary-filters:not(.is-expanded),
  .channel-filters:not(.mobile-filters-expanded) .monitor-health-modes,
  .channel-filters:not(.mobile-filters-expanded) .availability-legend:not(.has-reset) { display: none; }
}

@media (prefers-reduced-motion: reduce) {
  .availability-page :deep(*) { animation: none !important; transition: none !important; }
}
</style>

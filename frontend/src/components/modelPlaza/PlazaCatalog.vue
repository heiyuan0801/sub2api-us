<template>
  <div class="model-catalog" :class="{ 'model-catalog-embedded': embedded }">
    <div class="catalog-page">
      <header class="catalog-hero">
        <div class="catalog-intro">
          <div>
            <h1>{{ t('publicSite.market.heading') }}</h1>
            <p>{{ embedded ? t('publicSite.market.featuredDescription') : t('seo.market.description') }}</p>
          </div>
          <div class="catalog-intro-actions">
            <RouterLink
              v-if="!embedded && showSubscriptions"
              :to="localizedPublicPath('/plans', locale)"
              class="market-guide"
              @pointerenter="prefetchPath(localizedPublicPath('/plans', locale))"
              @focus="prefetchPath(localizedPublicPath('/plans', locale))"
            >
              <Icon name="sparkles" size="sm" />{{ t('publicSite.nav.subscriptions') }}<Icon name="chevronRight" size="xs" />
            </RouterLink>
            <RouterLink :to="localizedPublicPath('/docs/api', locale)" class="market-guide">
              <Icon name="document" size="sm" />{{ t('publicSite.nav.apiDocs') }}<Icon name="chevronRight" size="xs" />
            </RouterLink>
          </div>
        </div>
        <div v-if="loading && !error" class="catalog-discovery catalog-discovery-skeleton" data-testid="market-filters-skeleton" aria-hidden="true">
          <div class="catalog-search catalog-skeleton-box" />
          <div class="catalog-facets">
            <div v-for="idx in 3" :key="idx" class="catalog-facet-skeleton catalog-skeleton-box" />
          </div>
        </div>
        <div v-else-if="!loading && !error && groups.length" class="catalog-discovery" data-testid="market-filters">
          <AInput
            ref="searchInput"
            v-model="searchQuery"
            class="catalog-search"
            :placeholder="t('publicSite.market.search')"
            :input-attrs="{ type: 'search', 'aria-label': t('publicSite.models.searchLabel'), autocomplete: 'off' }"
            allow-clear
          >
            <template #prefix><Icon name="search" size="sm" aria-hidden="true" /></template>
            <template v-if="!embedded && !searchQuery" #suffix><kbd aria-hidden="true">{{ searchShortcut }}</kbd></template>
          </AInput>
          <div class="catalog-facets">
            <Select v-model="selectedMode" :options="modeOptions" :aria-label="t('publicSite.market.type')" />
            <Select v-model="selectedGroupId" :options="groupOptions" :aria-label="t('publicSite.models.group')" />
            <Select v-model="selectedRate" :options="rateOptions" :aria-label="t('publicSite.models.rate')" />
          </div>
          <Button v-if="filtersActive" variant="ghost" size="sm" type="button" class="clear-filters" @click="resetFilters">{{ t('publicSite.models.clearFilters') }}</Button>
        </div>
        <div v-if="loading && !error" class="provider-navigation provider-navigation-skeleton" data-testid="provider-nav-skeleton" aria-hidden="true">
          <span v-for="idx in 4" :key="idx" class="provider-chip-skeleton catalog-skeleton-box" />
        </div>
        <nav v-else-if="!loading && !error && platforms.length" class="provider-navigation" :aria-label="t('publicSite.models.provider')">
          <button type="button" :aria-pressed="selectedPlatform === 'all'" @click="selectedPlatform = 'all'">{{ t('publicSite.models.allProviders') }}</button>
          <button v-for="platform in platforms" :key="platform" type="button" :aria-pressed="selectedPlatform === platform" @click="selectedPlatform = platform">
            <PlatformIcon :platform="platform as GroupPlatform" size="sm" />{{ platformLabel(platform) }}
          </button>
        </nav>
        <div
          v-if="!loading && !error && sortedFacetGroups.length > 1"
          class="group-navigation"
          role="group"
          data-testid="group-navigation"
          :aria-label="t('publicSite.models.group')"
        >
          <span class="group-navigation-label">{{ t('publicSite.models.group') }}</span>
          <button
            type="button"
            class="group-nav-chip"
            :aria-pressed="selectedGroupId === 'all'"
            @click="selectedGroupId = 'all'"
          >
            <span>{{ t('publicSite.models.allGroups') }}</span>
            <span class="group-nav-count">{{ n(sortedFacetGroups.length) }}</span>
          </button>
          <button
            v-for="group in sortedFacetGroups"
            :key="group.id"
            type="button"
            class="group-nav-chip"
            :aria-pressed="selectedGroupId === group.id"
            @click="toggleGroupFilter(group.id)"
          >
            <PlatformIcon :platform="group.platform as GroupPlatform" size="xs" />
            <span class="group-nav-name">{{ group.name.trim() }}</span>
            <span class="group-nav-rate">{{ effectiveRate(group) }}x</span>
            <span class="group-nav-count">{{ n(facetGroupModelCounts.get(group.id) ?? group.models.length) }}</span>
          </button>
        </div>
        <div
          v-if="!embedded && !loading && !error && platforms.length"
          class="provider-hub-strip"
          data-testid="provider-hub-links"
        >
          <span class="provider-hub-strip-label">{{ hubCopy.hubStripLabel }}:</span>
          <RouterLink
            v-for="platform in platforms"
            :key="`hub-${platform}`"
            :to="providerPricingPath(platform, locale)"
            class="provider-hub-link"
            @pointerenter="prefetchPath(providerPricingPath(platform, locale))"
            @focus="prefetchPath(providerPricingPath(platform, locale))"
          >
            {{ providerHubDisplayName(platform, platformLabel(platform)) }}
          </RouterLink>
          <RouterLink
            :to="providerPricingPath('claude-code', locale)"
            class="provider-hub-link"
            @pointerenter="prefetchPath(providerPricingPath('claude-code', locale))"
            @focus="prefetchPath(providerPricingPath('claude-code', locale))"
          >
            Claude Code
          </RouterLink>
          <RouterLink
            :to="comparePath('openrouter', locale)"
            class="provider-hub-link"
            @pointerenter="prefetchPath(comparePath('openrouter', locale))"
            @focus="prefetchPath(comparePath('openrouter', locale))"
          >
            vs OpenRouter
          </RouterLink>
          <RouterLink
            :to="guidePath('codex', locale)"
            class="provider-hub-link"
            @pointerenter="prefetchPath(guidePath('codex', locale))"
            @focus="prefetchPath(guidePath('codex', locale))"
          >
            Codex CLI
          </RouterLink>
          <RouterLink
            :to="guidePath('opencode', locale)"
            class="provider-hub-link"
            @pointerenter="prefetchPath(guidePath('opencode', locale))"
            @focus="prefetchPath(guidePath('opencode', locale))"
          >
            OpenCode
          </RouterLink>
          <span class="provider-hub-verified" data-testid="catalog-verified-date">{{ hubCopy.verifiedBadge(verifiedDate) }}</span>
        </div>
      </header>

      <div v-if="loading && !error" class="catalog-totals catalog-totals-skeleton" data-testid="catalog-totals-skeleton" aria-hidden="true">
        <div v-for="idx in 3" :key="idx" class="catalog-stat catalog-stat-skeleton">
          <div class="catalog-skeleton-box h-3.5 w-20 rounded" />
          <div class="catalog-skeleton-box h-7 w-12 rounded" />
        </div>
      </div>
      <dl v-else-if="!loading && !error && groups.length" class="catalog-totals">
        <div v-for="stat in catalogStats" :key="stat.label" class="catalog-stat">
          <dt>{{ t(stat.label) }}</dt>
          <dd>{{ n(stat.value) }}</dd>
        </div>
      </dl>
      <div v-if="hasDescription" class="catalog-description">
        <Button variant="ghost" size="sm" class="market-guide" @click="descriptionOpen = !descriptionOpen" :aria-expanded="descriptionOpen" aria-controls="market-description">
          <Icon name="document" size="sm" />{{ t('publicSite.models.priceDescription') }}
          <Icon name="chevronDown" size="xs" />
        </Button>
        <div v-show="descriptionOpen" id="market-description" class="description-markdown" v-html="descriptionHtml"></div>
      </div>

      <section class="market-results min-h-[560px]" :aria-labelledby="loading || error ? undefined : 'catalog-results-title'">
        <div v-if="loading && !error" class="catalog-toolbar catalog-toolbar-skeleton" data-testid="catalog-toolbar-skeleton" aria-hidden="true">
          <div class="catalog-skeleton-box h-6 w-36 rounded" />
          <div class="summary-actions">
            <div class="catalog-skeleton-box toolbar-sort-skeleton rounded-full" />
            <div class="catalog-skeleton-box toolbar-icon-skeleton rounded-full" />
            <div class="catalog-skeleton-box toolbar-btn-skeleton rounded-full" />
            <div class="catalog-skeleton-box toolbar-switch-skeleton rounded-full" />
          </div>
        </div>
        <div v-else-if="!loading && !error" class="catalog-toolbar">
          <h2 id="catalog-results-title" ref="resultsTitle" tabindex="-1" class="model-count" aria-live="polite">
            {{ viewMode === 'cards' && !isGroupedLayout ? t('publicSite.models.modelCount', { count: n(uniqueModelCount) }) : t('publicSite.market.offerCount', { count: n(entries.length) }) }}
          </h2>
          <div class="summary-actions">
            <Select
              v-model="sortOrder"
              class="market-sort-arco"
              :options="sortOptions"
              :aria-label="t('publicSite.market.sort')"
            />
            <Button variant="outline" size="sm" type="button" class="catalog-icon-button" :title="t('publicSite.models.exportCsv')" :aria-label="t('publicSite.models.exportCsvLabel')" :disabled="!entries.length" @click="exportCsv"><Icon name="download" size="sm" /></Button>
            <Button variant="outline" size="sm" type="button" class="catalog-button rate-toggle" :aria-pressed="showRate" @click="showRate = !showRate">{{ t('publicSite.models.rate') }}</Button>
            <div class="catalog-view-switch" :data-view="viewMode" role="group" :aria-label="t('publicSite.models.viewMode')">
              <button type="button" :class="{ active: viewMode === 'table' }" :aria-pressed="viewMode === 'table'" :aria-label="t('publicSite.models.tableView')" @click="viewMode = 'table'"><Icon name="menu" size="sm" /></button>
              <button type="button" :class="{ active: viewMode === 'cards' }" :aria-pressed="viewMode === 'cards'" :aria-label="t('publicSite.models.cardView')" @click="viewMode = 'cards'"><Icon name="grid" size="sm" /></button>
            </div>
          </div>
        </div>

        <div
          v-if="loading"
          class="catalog-loading-shell min-h-[560px]"
          data-testid="market-results-skeleton"
          role="status"
          aria-live="polite"
          aria-busy="true"
        >
          <span class="sr-only">{{ t('common.loading') }}</span>
          <div class="catalog-grid">
            <div v-for="idx in 6" :key="idx" class="catalog-card catalog-card-skeleton" aria-hidden="true">
              <div class="market-card-heading">
                <span class="catalog-skeleton-box card-brand-skeleton" />
                <div class="min-w-0 flex-1 space-y-2">
                  <div class="catalog-skeleton-box h-5 w-3/4 rounded" />
                  <div class="catalog-skeleton-box h-3.5 w-1/2 rounded" />
                </div>
              </div>
              <div class="card-badges">
                <span class="catalog-skeleton-box card-badge-skeleton" />
                <span class="catalog-skeleton-box card-badge-skeleton card-badge-skeleton-wide" />
              </div>
              <div class="catalog-skeleton-box card-desc-skeleton rounded-lg" />
              <div class="market-metrics">
                <div v-for="m in 4" :key="m" class="space-y-2">
                  <div class="catalog-skeleton-box h-2.5 w-12 rounded" />
                  <div class="catalog-skeleton-box h-6 w-20 rounded" />
                </div>
              </div>
              <div class="card-footer">
                <div class="catalog-skeleton-box h-4 w-24 rounded" />
                <div class="catalog-skeleton-box h-9 w-24 rounded-full" />
              </div>
            </div>
          </div>
        </div>
        <div v-else-if="error" class="catalog-state catalog-error" role="alert">
          <Icon name="exclamationCircle" size="lg" />
          <p>{{ t('modelPlaza.loadFailed') }}</p>
          <Button type="button" variant="outline" size="sm" @click="emit('retry')">{{ t('publicSite.performance.retry') }}</Button>
        </div>
        <template v-else>
          <div v-if="!entries.length" class="catalog-state catalog-empty">
            <Icon name="search" size="lg" />
            <p>{{ filtersActive ? t('modelPlaza.noSearchResult') : t('modelPlaza.empty') }}</p>
            <Button v-if="filtersActive" variant="outline" size="sm" @click="resetFilters">{{ t('publicSite.models.clearFilters') }}</Button>
          </div>
          <div v-else-if="viewMode === 'cards' && isGroupedLayout" class="catalog-group-stack" data-testid="catalog-grouped-cards">
            <section
              v-for="section in visibleGroupSections"
              :key="section.group.id"
              class="catalog-group-block catalog-group-block-cards"
              data-testid="catalog-group-section"
              :data-group-id="section.group.id"
            >
              <header class="catalog-group-header">
                <div class="catalog-group-heading-row">
                  <div class="catalog-group-title-wrap">
                    <span class="catalog-group-icon"><PlatformIcon :platform="section.group.platform as GroupPlatform" size="sm" /></span>
                    <h3 class="catalog-group-name">{{ section.group.name.trim() }}</h3>
                    <span class="catalog-group-rate">{{ effectiveRate(section.group) }}x</span>
                    <span class="catalog-group-count">
                      {{ section.entries.length === section.totalInGroup ? t('publicSite.models.modelCount', { count: n(section.totalInGroup) }) : `${n(section.entries.length)} / ${n(section.totalInGroup)}` }}
                    </span>
                    <span v-if="section.group.subscription_type === 'subscription'" class="catalog-group-pill catalog-group-pill-sub">{{ t('publicSite.models.subscription') }}</span>
                    <span v-if="section.group.is_exclusive" class="catalog-group-pill catalog-group-pill-exclusive">{{ t('publicSite.models.exclusive') }}</span>
                    <span v-if="section.group.peak_rate_enabled" class="catalog-group-pill">{{ t('publicSite.modelDetail.dynamicBilling') }}</span>
                    <GroupDisplayTags :tags="section.group.display_tags" :custom-tags="section.group.custom_display_tags" />
                  </div>
                  <button
                    v-if="sortedFacetGroups.length > 1"
                    type="button"
                    class="catalog-group-focus-btn"
                    @click="toggleGroupFilter(section.group.id)"
                  >
                    {{ selectedGroupId === section.group.id ? t('publicSite.models.allGroups') : t('publicSite.models.showModels', { count: n(section.totalInGroup) }) }}
                  </button>
                </div>
                <p v-if="section.group.description?.trim()" class="catalog-group-desc">{{ section.group.description.trim() }}</p>
              </header>
              <div class="catalog-grid catalog-group-grid">
                <article v-for="entry in section.entries" :key="entry.key" class="catalog-card">
                  <div class="market-card-heading">
                    <button type="button" class="card-main" @click="selectedEntry = entry">
                      <span class="card-brand"><PlatformIcon :platform="entry.model.platform as GroupPlatform" size="md" /></span>
                      <h3>{{ entry.model.name }}</h3>
                    </button>
                    <button type="button" class="market-copy" :aria-label="t('publicSite.models.copyNameLabel', { model: entry.model.name })" :title="t('publicSite.models.copyName')" @click="copyToClipboard(entry.model.name)"><Icon name="copy" size="sm" /></button>
                  </div>
                  <div class="card-badges">
                    <span>{{ platformLabel(entry.model.platform) }}</span><span>{{ modeLabel(entry.prices.mode) }}</span>
                    <span v-if="entry.model.time_pricing?.periods.length || entry.group.peak_rate_enabled">{{ t('publicSite.modelDetail.dynamicBilling') }}</span>
                    <span v-if="entry.group.is_exclusive">{{ t('publicSite.models.exclusive') }}</span>
                  </div>
                  <p class="card-description">{{ entry.group.description || entry.group.name }}</p>
                  <dl class="market-metrics">
                    <template v-if="entry.prices.mode === BILLING_MODE_TOKEN">
                      <div v-for="column in tokenColumns" :key="column.key">
                        <dt>{{ t(column.label) }}</dt>
                        <dd>
                          <PlazaPriceQuote :base-price="entry.prices.base[column.key]" :price="entry.prices[column.key]" :scale="1_000_000" />
                          <small v-if="entry.prices[column.key] != null">/M</small>
                        </dd>
                      </div>
                    </template>
                    <div v-else>
                      <dt>{{ billingLabel(entry.model) }}<template v-if="entry.prices.requestTierLabel"> · {{ entry.prices.requestTierLabel }}</template></dt>
                      <dd>
                        <PlazaPriceQuote :base-price="entry.prices.base.request" :price="entry.prices.request" />
                        <small v-if="entry.prices.request != null">{{ t(unitPriceSuffixKey(entry.prices.mode)) }}</small>
                      </dd>
                    </div>
                    <div class="metric-meta"><dt>{{ t(showRate ? 'publicSite.models.rate' : 'publicSite.market.billing') }}</dt><dd>{{ showRate ? entryRate(entry) + 'x' : billingLabel(entry.model) }}</dd></div>
                  </dl>
                  <footer class="card-footer">
                    <span class="card-group" :title="entry.group.name">{{ entry.group.name.trim() }} · {{ entryRate(entry) }}x</span>
                    <div class="card-footer-actions">
                      <RouterLink
                        :to="modelPagePath(entry.model.name)"
                        class="card-page-link"
                        data-testid="card-model-link"
                        :aria-label="t('publicSite.modelPage.openDedicatedPage', { model: entry.model.name })"
                        @pointerenter="prefetchPath(modelPagePath(entry.model.name))"
                        @focus="prefetchPath(modelPagePath(entry.model.name))"
                      >
                        {{ t('publicSite.modelPage.pageLink') }}
                        <Icon name="externalLink" size="xs" aria-hidden="true" />
                      </RouterLink>
                      <button type="button" :aria-label="t('publicSite.models.priceDetailsLabel', { model: entry.model.name })" @click="selectedEntry = entry">{{ t('publicSite.market.details') }} <Icon name="arrowRight" size="xs" /></button>
                    </div>
                  </footer>
                  <GroupDisplayTags :tags="entry.group.display_tags" :custom-tags="entry.group.custom_display_tags" class="mt-2" />
                </article>
              </div>
            </section>
          </div>
          <div v-else-if="viewMode === 'cards'" class="catalog-grid">
            <article v-for="{ entry, groupCount } in visibleCards" :key="entry.key" class="catalog-card">
              <div class="market-card-heading">
                <button type="button" class="card-main" @click="selectedEntry = entry">
                  <span class="card-brand"><PlatformIcon :platform="entry.model.platform as GroupPlatform" size="md" /></span>
                  <h3>{{ entry.model.name }}</h3>
                </button>
                <button type="button" class="market-copy" :aria-label="t('publicSite.models.copyNameLabel', { model: entry.model.name })" :title="t('publicSite.models.copyName')" @click="copyToClipboard(entry.model.name)"><Icon name="copy" size="sm" /></button>
              </div>
              <div class="card-badges">
                <span>{{ platformLabel(entry.model.platform) }}</span><span>{{ modeLabel(entry.prices.mode) }}</span>
                <span v-if="entry.model.time_pricing?.periods.length || entry.group.peak_rate_enabled">{{ t('publicSite.modelDetail.dynamicBilling') }}</span>
                <span v-if="entry.group.is_exclusive">{{ t('publicSite.models.exclusive') }}</span>
              </div>
              <p class="card-description">{{ entry.group.description || entry.group.name }}</p>
              <dl class="market-metrics">
                <template v-if="entry.prices.mode === BILLING_MODE_TOKEN">
                  <div v-for="column in tokenColumns" :key="column.key">
                    <dt>{{ t(column.label) }}</dt>
                    <dd>
                      <PlazaPriceQuote :base-price="entry.prices.base[column.key]" :price="entry.prices[column.key]" :scale="1_000_000" />
                      <small v-if="entry.prices[column.key] != null">/M</small>
                    </dd>
                  </div>
                </template>
                <div v-else>
                  <dt>{{ billingLabel(entry.model) }}<template v-if="entry.prices.requestTierLabel"> · {{ entry.prices.requestTierLabel }}</template></dt>
                  <dd>
                    <PlazaPriceQuote :base-price="entry.prices.base.request" :price="entry.prices.request" />
                    <small v-if="entry.prices.request != null">{{ t(unitPriceSuffixKey(entry.prices.mode)) }}</small>
                  </dd>
                </div>
                <div class="metric-meta"><dt>{{ t(showRate ? 'publicSite.models.rate' : 'publicSite.market.billing') }}</dt><dd>{{ showRate ? entryRate(entry) + 'x' : billingLabel(entry.model) }}</dd></div>
              </dl>
              <footer class="card-footer">
                <span class="card-group" :title="entry.group.name">{{ entry.group.name }}<template v-if="groupCount > 1"> · {{ t('publicSite.models.groupCount', { count: groupCount }) }}</template></span>
                <div class="card-footer-actions">
                  <RouterLink
                    :to="modelPagePath(entry.model.name)"
                    class="card-page-link"
                    data-testid="card-model-link"
                    :aria-label="t('publicSite.modelPage.openDedicatedPage', { model: entry.model.name })"
                    @pointerenter="prefetchPath(modelPagePath(entry.model.name))"
                    @focus="prefetchPath(modelPagePath(entry.model.name))"
                  >
                    {{ t('publicSite.modelPage.pageLink') }}
                    <Icon name="externalLink" size="xs" aria-hidden="true" />
                  </RouterLink>
                  <button type="button" :aria-label="t('publicSite.models.priceDetailsLabel', { model: entry.model.name })" @click="selectedEntry = entry">{{ t('publicSite.market.details') }} <Icon name="arrowRight" size="xs" /></button>
                </div>
              </footer>
              <GroupDisplayTags :tags="entry.group.display_tags" :custom-tags="entry.group.custom_display_tags" class="mt-2" />
            </article>
          </div>
          <div v-else-if="isGroupedLayout" class="catalog-group-stack" data-testid="catalog-grouped-tables">
            <section
              v-for="section in visibleGroupSections"
              :key="section.group.id"
              class="catalog-group-block"
              data-testid="catalog-group-section"
              :data-group-id="section.group.id"
            >
              <header class="catalog-group-header">
                <div class="catalog-group-heading-row">
                  <div class="catalog-group-title-wrap">
                    <span class="catalog-group-icon"><PlatformIcon :platform="section.group.platform as GroupPlatform" size="sm" /></span>
                    <h3 class="catalog-group-name">{{ section.group.name.trim() }}</h3>
                    <span class="catalog-group-rate">{{ effectiveRate(section.group) }}x</span>
                    <span class="catalog-group-count">
                      {{ section.entries.length === section.totalInGroup ? t('publicSite.models.modelCount', { count: n(section.totalInGroup) }) : `${n(section.entries.length)} / ${n(section.totalInGroup)}` }}
                    </span>
                    <span v-if="section.group.subscription_type === 'subscription'" class="catalog-group-pill catalog-group-pill-sub">{{ t('publicSite.models.subscription') }}</span>
                    <span v-if="section.group.is_exclusive" class="catalog-group-pill catalog-group-pill-exclusive">{{ t('publicSite.models.exclusive') }}</span>
                    <span v-if="section.group.peak_rate_enabled" class="catalog-group-pill">{{ t('publicSite.modelDetail.dynamicBilling') }}</span>
                    <GroupDisplayTags :tags="section.group.display_tags" :custom-tags="section.group.custom_display_tags" />
                  </div>
                  <button
                    v-if="sortedFacetGroups.length > 1"
                    type="button"
                    class="catalog-group-focus-btn"
                    @click="toggleGroupFilter(section.group.id)"
                  >
                    {{ selectedGroupId === section.group.id ? t('publicSite.models.allGroups') : t('publicSite.models.showModels', { count: n(section.totalInGroup) }) }}
                  </button>
                </div>
                <p v-if="section.group.description?.trim()" class="catalog-group-desc">{{ section.group.description.trim() }}</p>
              </header>
              <div class="catalog-table-scroll catalog-table-scroll-grouped" tabindex="0" role="region" :aria-label="section.group.name.trim()">
                <table class="catalog-table" :class="{ 'catalog-table-units': !hasTokenOffers, 'catalog-table-mixed': hasTokenOffers && hasUnitOffers }">
                  <thead>
                    <tr>
                      <th scope="col">{{ t('publicSite.modelDetail.modelId') }}</th>
                      <th scope="col">{{ t('publicSite.models.provider') }}</th>
                      <th scope="col">{{ t('publicSite.models.group') }}</th>
                      <template v-if="hasTokenOffers">
                        <th v-for="column in tokenColumns" :key="column.key" scope="col" class="catalog-number">
                          {{ t(column.label) }}
                          <small>{{ t('publicSite.modelDetail.perMillionTokens') }}</small>
                        </th>
                      </template>
                      <th v-if="hasUnitOffers" scope="col" class="catalog-number">{{ t('publicSite.market.unitPrice') }}</th>
                      <th scope="col">{{ t(showRate ? 'publicSite.models.rate' : 'publicSite.market.billing') }}</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="entry in section.entries" :key="entry.key">
                      <th scope="row">
                        <div class="offer-model">
                          <button type="button" class="offer-detail" @click="selectedEntry = entry">{{ entry.model.name }}</button>
                          <RouterLink
                            :to="modelPagePath(entry.model.name)"
                            class="offer-page-link"
                            data-testid="offer-model-link"
                            :title="t('publicSite.modelPage.openDedicatedPage', { model: entry.model.name })"
                            :aria-label="t('publicSite.modelPage.openDedicatedPage', { model: entry.model.name })"
                            @pointerenter="prefetchPath(modelPagePath(entry.model.name))"
                            @focus="prefetchPath(modelPagePath(entry.model.name))"
                          >
                            <Icon name="externalLink" size="xs" aria-hidden="true" />
                          </RouterLink>
                          <button type="button" class="market-copy" :aria-label="t('publicSite.models.copyNameLabel', { model: entry.model.name })" :title="t('publicSite.models.copyName')" @click="copyToClipboard(entry.model.name)">
                            <Icon name="copy" size="sm" />
                          </button>
                        </div>
                      </th>
                      <td><span class="offer-provider"><PlatformIcon :platform="entry.model.platform as GroupPlatform" size="sm" />{{ platformLabel(entry.model.platform) }}</span></td>
                      <td>
                        <div>{{ entry.group.name.trim() }}</div>
                        <GroupDisplayTags :tags="entry.group.display_tags" :custom-tags="entry.group.custom_display_tags" class="mt-1" />
                      </td>
                      <template v-if="hasTokenOffers">
                        <td v-for="column in tokenColumns" :key="column.key" class="catalog-number offer-price">
                          <PlazaPriceQuote v-if="entry.prices.mode === BILLING_MODE_TOKEN" :base-price="entry.prices.base[column.key]" :price="entry.prices[column.key]" :scale="1_000_000" />
                          <template v-else>—</template>
                        </td>
                      </template>
                      <td v-if="hasUnitOffers" class="catalog-number offer-unit">
                        <PlazaPriceQuote v-if="entry.prices.mode !== BILLING_MODE_TOKEN" :base-price="entry.prices.base.request" :price="entry.prices.request" />
                        <template v-else>—</template>
                        <small v-if="entry.prices.mode !== BILLING_MODE_TOKEN && entry.prices.request != null">
                          {{ t(unitPriceSuffixKey(entry.prices.mode)) }}<template v-if="entry.prices.requestTierLabel"> · {{ entry.prices.requestTierLabel }}</template>
                        </small>
                      </td>
                      <td>
                        <div class="offer-terms">
                          <span class="offer-mode">{{ showRate ? entryRate(entry) + 'x' : billingLabel(entry.model) }}</span>
                          <span v-if="entry.model.time_pricing?.periods.length || entry.group.peak_rate_enabled" class="offer-dynamic">{{ t('publicSite.modelDetail.dynamicBilling') }}</span>
                        </div>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </section>
          </div>
          <div v-else class="catalog-table-scroll" tabindex="0" role="region" aria-labelledby="catalog-results-title">
            <table class="catalog-table" :class="{ 'catalog-table-units': !hasTokenOffers, 'catalog-table-mixed': hasTokenOffers && hasUnitOffers }">
              <thead>
                <tr>
                  <th scope="col">{{ t('publicSite.modelDetail.modelId') }}</th>
                  <th scope="col">{{ t('publicSite.models.provider') }}</th>
                  <th scope="col">{{ t('publicSite.models.group') }}</th>
                  <template v-if="hasTokenOffers">
                    <th v-for="column in tokenColumns" :key="column.key" scope="col" class="catalog-number">
                      {{ t(column.label) }}
                      <small>{{ t('publicSite.modelDetail.perMillionTokens') }}</small>
                    </th>
                  </template>
                  <th v-if="hasUnitOffers" scope="col" class="catalog-number">{{ t('publicSite.market.unitPrice') }}</th>
                  <th scope="col">{{ t(showRate ? 'publicSite.models.rate' : 'publicSite.market.billing') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="entry in visibleEntries" :key="entry.key">
                  <th scope="row">
                    <div class="offer-model">
                      <button type="button" class="offer-detail" @click="selectedEntry = entry">{{ entry.model.name }}</button>
                      <RouterLink
                        :to="modelPagePath(entry.model.name)"
                        class="offer-page-link"
                        data-testid="offer-model-link"
                        :title="t('publicSite.modelPage.openDedicatedPage', { model: entry.model.name })"
                        :aria-label="t('publicSite.modelPage.openDedicatedPage', { model: entry.model.name })"
                        @pointerenter="prefetchPath(modelPagePath(entry.model.name))"
                        @focus="prefetchPath(modelPagePath(entry.model.name))"
                      >
                        <Icon name="externalLink" size="xs" aria-hidden="true" />
                      </RouterLink>
                      <button type="button" class="market-copy" :aria-label="t('publicSite.models.copyNameLabel', { model: entry.model.name })" :title="t('publicSite.models.copyName')" @click="copyToClipboard(entry.model.name)">
                        <Icon name="copy" size="sm" />
                      </button>
                    </div>
                  </th>
                  <td><span class="offer-provider"><PlatformIcon :platform="entry.model.platform as GroupPlatform" size="sm" />{{ platformLabel(entry.model.platform) }}</span></td>
                  <td>
                    <div>{{ entry.group.name }}</div>
                    <GroupDisplayTags :tags="entry.group.display_tags" :custom-tags="entry.group.custom_display_tags" class="mt-1" />
                  </td>
                  <template v-if="hasTokenOffers">
                    <td v-for="column in tokenColumns" :key="column.key" class="catalog-number offer-price">
                      <PlazaPriceQuote v-if="entry.prices.mode === BILLING_MODE_TOKEN" :base-price="entry.prices.base[column.key]" :price="entry.prices[column.key]" :scale="1_000_000" />
                      <template v-else>—</template>
                    </td>
                  </template>
                  <td v-if="hasUnitOffers" class="catalog-number offer-unit">
                    <PlazaPriceQuote v-if="entry.prices.mode !== BILLING_MODE_TOKEN" :base-price="entry.prices.base.request" :price="entry.prices.request" />
                    <template v-else>—</template>
                    <small v-if="entry.prices.mode !== BILLING_MODE_TOKEN && entry.prices.request != null">
                      {{ t(unitPriceSuffixKey(entry.prices.mode)) }}<template v-if="entry.prices.requestTierLabel"> · {{ entry.prices.requestTierLabel }}</template>
                    </small>
                  </td>
                  <td>
                    <div class="offer-terms">
                      <span class="offer-mode">{{ showRate ? entryRate(entry) + 'x' : billingLabel(entry.model) }}</span>
                      <span v-if="entry.model.time_pricing?.periods.length || entry.group.peak_rate_enabled" class="offer-dynamic">{{ t('publicSite.modelDetail.dynamicBilling') }}</span>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <p v-if="entries.length && viewMode === 'table'" class="catalog-scroll-hint">
            <Icon name="arrowRight" size="xs" aria-hidden="true" />{{ t('publicSite.market.scrollPrices') }}
          </p>
          <div v-if="pageCount > 1" class="catalog-pagination">
            <button type="button" class="catalog-page-button" :aria-label="t('pagination.previous')" :title="t('pagination.previous')" :disabled="page === 1" @click="changePage(page - 1)"><Icon name="chevronLeft" size="sm" /></button>
            <span aria-live="polite">{{ n(page) }} / {{ n(pageCount) }}</span>
            <button type="button" class="catalog-page-button" :aria-label="t('pagination.next')" :title="t('pagination.next')" :disabled="page === pageCount" @click="changePage(page + 1)"><Icon name="chevronRight" size="sm" /></button>
          </div>
          <p v-if="entries.length" class="catalog-price-note">{{ t(viewMode === 'cards' ? 'publicSite.market.priceNote' : 'publicSite.market.comparisonPriceNote') }}</p>
        </template>
      </section>
    </div>
    <PlazaModelDetail v-if="selectedEntry" :model="selectedEntry.model" :groups="detailGroups" :initial-group-id="selectedEntry.group.id" @close="selectedEntry = null" />
  </div>
</template>

<script setup lang="ts">
import { Button } from '@/components/ui/button'
import { computed, defineAsyncComponent, onMounted, onUnmounted, ref, unref, watch } from 'vue'
import { useMediaQuery } from '@vueuse/core'
import AInput from '@arco-design/web-vue/es/input'
import '@arco-design/web-vue/es/input/style/css.js'
import { useI18n } from 'vue-i18n'
import GroupDisplayTags from '@/components/common/GroupDisplayTags.vue'
import Select from '@/components/common/Select.vue'
import { useRoute } from 'vue-router'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import Icon from '@/components/icons/Icon.vue'
import { useClipboard } from '@/composables/useClipboard'
import { prefetchPath } from '@/composables/useRoutePrefetch'
import { useAppStore } from '@/stores/app'
import { FeatureFlags, resolveFeatureFlag } from '@/utils/featureFlags'
import { platformLabel } from '@/utils/platformColors'
import { BILLING_MODE_IMAGE, BILLING_MODE_TOKEN, BILLING_MODE_VIDEO } from '@/constants/channel'
import { localizedPublicPath } from '@/i18n/localeConfig'
import type { ModelPlazaGroup, ModelPlazaResponse, PlazaModel } from '@/api/modelPlaza'
import type { GroupPlatform } from '@/types'
import { catalogPrices, computeSavingsPercent, groupRate, groupsForPlazaModel, modelRate, unitPriceSuffixKey } from './catalogPricing'
import { getProviderPricingCopy, providerHubDisplayName, providerPricingPath } from '@/utils/providerPricing'
import { comparePath, guidePath } from '@/data/seoGrowthHubs'
import PlazaPriceQuote from './PlazaPriceQuote.vue'

const PlazaModelDetail = defineAsyncComponent(() => import('./PlazaModelDetail.vue'))

const props = defineProps<{ response: ModelPlazaResponse | null; loading: boolean; error?: boolean; embedded?: boolean }>()
const emit = defineEmits<{ retry: [] }>()
interface CatalogEntry { key: string; group: ModelPlazaGroup; model: PlazaModel; prices: ReturnType<typeof catalogPrices> }
const { t, n, locale } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const showSubscriptions = computed(() => resolveFeatureFlag(appStore.cachedPublicSettings, FeatureFlags.subscription))
const { copyToClipboard } = useClipboard()
const selectedPlatform = ref('all')
const selectedMode = ref('all')
const sortOrder = ref('default')
const hubCopy = computed(() => getProviderPricingCopy(locale.value))
const verifiedDate = computed(() => new Date().toISOString().slice(0, 10))
const sortOptions = computed(() => [
  { value: 'default', label: t('publicSite.market.defaultSort') },
  { value: 'price-input-asc', label: t('publicSite.market.byInputPrice') },
  { value: 'price-output-asc', label: t('publicSite.market.byOutputPrice') },
  { value: 'savings-desc', label: t('publicSite.market.bySavings') },
  { value: 'latest', label: t('publicSite.market.latest') },
  { value: 'name', label: t('publicSite.market.byName') },
])
const descriptionOpen = ref(false)
const selectedGroupId = ref<number | 'all'>('all')
const selectedRate = ref<number | 'all'>('all')
const searchQuery = ref(typeof route.query.search === 'string' ? route.query.search : '')
watch(() => route.query.search, search => {
  searchQuery.value = typeof search === 'string' ? search : ''
})
const searchInput = ref<{ focus: () => void } | null>(null)
const searchShortcut = typeof navigator !== 'undefined' && /Mac|iPhone|iPad/.test(navigator.platform) ? '⌘ K' : 'Ctrl K'
const selectedEntry = ref<CatalogEntry | null>(null)
const showRate = ref(false)
const isWide = useMediaQuery('(min-width: 641px)')
const viewPreference = ref<'cards' | 'table' | null>(null)
const viewMode = computed<'cards' | 'table'>({
  get: () => viewPreference.value ?? (isWide.value ? 'table' : 'cards'),
  set: value => { viewPreference.value = value },
})
const pageSize = 24
const page = ref(1)
const resultsTitle = ref<HTMLHeadingElement | null>(null)
const tokenColumns = [
  { key: 'input', label: 'publicSite.market.input' },
  { key: 'output', label: 'publicSite.market.output' },
  { key: 'cache', label: 'publicSite.market.cache' },
] as const
const groups = computed(() => props.response?.groups ?? [])
const effectiveRate = groupRate
const modes = computed(() => ['all', ...new Set(groups.value.flatMap(group => group.models
  .filter(model => selectedPlatform.value === 'all' || model.platform === selectedPlatform.value)
  .map(model => model.pricing?.billing_mode || BILLING_MODE_TOKEN)))])
const latestOrder = computed(() => new Map((props.response?.latest_models ?? []).map((model, index) => [modelKey(model), index])))
const platforms = computed(() => [...new Set(groups.value.flatMap(group => group.models.map(model => model.platform)).filter(Boolean))].sort())
const modeOptions = computed(() => modes.value.map(value => ({ value, label: modeLabel(value) })))
const facetGroups = computed(() => groups.value.filter(group => group.models.some(matchesPlatformAndMode)))
const sortedFacetGroups = computed(() =>
  [...facetGroups.value].sort((a, b) => effectiveRate(a) - effectiveRate(b) || a.name.trim().localeCompare(b.name.trim(), locale.value, { numeric: true }))
)
const facetGroupModelCounts = computed(() => {
  const counts = new Map<number, number>()
  for (const group of facetGroups.value) {
    counts.set(group.id, group.models.filter(matchesPlatformAndMode).length)
  }
  return counts
})
const groupOptions = computed(() => [
  { value: 'all', label: t('publicSite.models.allGroups') },
  ...facetGroups.value.map(group => ({ value: group.id, label: group.name.trim() }))
    .sort((a, b) => a.label.localeCompare(b.label, locale.value, { numeric: true })),
])
const groupMatches = (group: ModelPlazaGroup) => selectedGroupId.value === 'all' || group.id === selectedGroupId.value
const rates = computed(() => [...new Set(facetGroups.value.filter(groupMatches).flatMap(group =>
  group.models.filter(matchesPlatformAndMode).map(model => modelRate(model, group))
))].sort((a, b) => a - b))
const rateOptions = computed(() => [
  { value: 'all', label: t('publicSite.models.allRates') },
  ...rates.value.map(value => ({ value, label: `${value}x` })),
])
const filtersActive = computed(() => Boolean(searchQuery.value.trim()) || selectedMode.value !== 'all' ||
  selectedPlatform.value !== 'all' || selectedGroupId.value !== 'all' || selectedRate.value !== 'all')
const hasDescription = computed(() => Boolean(props.response?.description?.trim()))
const descriptionHtml = ref('')
let descriptionRenderSeq = 0

async function renderDescription(markdown: string) {
  const seq = ++descriptionRenderSeq
  const trimmed = markdown.trim()
  if (!trimmed) {
    descriptionHtml.value = ''
    return
  }
  const [{ marked }, { default: DOMPurify }] = await Promise.all([
    import('marked'),
    import('dompurify'),
  ])
  if (seq !== descriptionRenderSeq) return
  descriptionHtml.value = DOMPurify.sanitize(marked.parse(trimmed) as string)
}

watch([() => props.response?.description ?? '', descriptionOpen], ([description, open]) => {
  if (!description.trim()) {
    descriptionRenderSeq++
    descriptionHtml.value = ''
    return
  }
  if (open) {
    void renderDescription(description)
  }
})

watch(groups, () => {
  if (selectedPlatform.value !== 'all' && !platforms.value.includes(selectedPlatform.value)) selectedPlatform.value = 'all'
  if (selectedEntry.value && !detailGroups.value.length) selectedEntry.value = null
})
watch(modes, visible => {
  if (!visible.includes(selectedMode.value)) selectedMode.value = 'all'
})
watch(facetGroups, visible => {
  if (selectedGroupId.value !== 'all' && !visible.some(group => group.id === selectedGroupId.value)) selectedGroupId.value = 'all'
})
watch(rates, visible => {
  if (selectedRate.value !== 'all' && !visible.includes(selectedRate.value)) selectedRate.value = 'all'
})

function matchesPlatformAndMode(model: PlazaModel) {
  return (selectedPlatform.value === 'all' || model.platform === selectedPlatform.value) &&
    (selectedMode.value === 'all' || selectedMode.value === (model.pricing?.billing_mode || BILLING_MODE_TOKEN))
}

const filteredGroups = computed(() => {
  const terms = searchQuery.value.toLowerCase().trim().split(/\s+/).filter(Boolean)
  return facetGroups.value
    .filter(groupMatches)
    .map(group => ({ ...group, models: group.models.filter(model => {
      if (!matchesPlatformAndMode(model) || (selectedRate.value !== 'all' && modelRate(model, group) !== selectedRate.value)) return false
      if (!terms.length) return true
      const fields = [model.name, group.name, model.platform, platformLabel(model.platform)].map(value => value.toLowerCase())
      return terms.every(term => fields.some(field => field.includes(term)))
    }) }))
    .filter(group => group.models.length > 0)
    .sort((a, b) => effectiveRate(a) - effectiveRate(b) || a.name.localeCompare(b.name))
})
const entries = computed<CatalogEntry[]>(() => {
  const rows = filteredGroups.value.flatMap(group => group.models.map(model => ({
    key: `${group.id}:${model.platform}:${model.name}`, group, model, prices: catalogPrices(model, group),
  })))
  if (sortOrder.value === 'name') rows.sort((a, b) => a.model.name.localeCompare(b.model.name))
  if (sortOrder.value === 'price-input-asc') {
    const val = (e: CatalogEntry) => (e.prices.mode === BILLING_MODE_TOKEN ? e.prices.input : e.prices.request) ?? Number.POSITIVE_INFINITY
    rows.sort((a, b) => val(a) - val(b) || a.model.name.localeCompare(b.model.name))
  }
  if (sortOrder.value === 'price-output-asc') {
    const val = (e: CatalogEntry) => (e.prices.mode === BILLING_MODE_TOKEN ? e.prices.output : e.prices.request) ?? Number.POSITIVE_INFINITY
    rows.sort((a, b) => val(a) - val(b) || a.model.name.localeCompare(b.model.name))
  }
  if (sortOrder.value === 'savings-desc') {
    const pct = (e: CatalogEntry) => {
      if (e.prices.mode === BILLING_MODE_TOKEN) {
        return computeSavingsPercent(e.model.official_pricing?.input_price ?? e.prices.base.input, e.prices.input)
          ?? computeSavingsPercent(e.model.official_pricing?.output_price ?? e.prices.base.output, e.prices.output)
          ?? -1
      }
      return computeSavingsPercent(e.prices.base.request, e.prices.request) ?? -1
    }
    rows.sort((a, b) => pct(b) - pct(a) || a.model.name.localeCompare(b.model.name))
  }
  if (sortOrder.value === 'latest') {
    const order = (model: PlazaModel) => latestOrder.value.get(modelKey(model)) ?? Number.MAX_SAFE_INTEGER
    rows.sort((a, b) => order(a.model) - order(b.model))
  }
  return rows
})
const hasTokenOffers = computed(() => entries.value.some(entry => entry.prices.mode === BILLING_MODE_TOKEN))
const hasUnitOffers = computed(() => entries.value.some(entry => entry.prices.mode !== BILLING_MODE_TOKEN))
function modelKey(model: Pick<PlazaModel, 'platform' | 'name'>) {
  return model.platform + ':' + model.name
}
const entriesByModel = computed(() => {
  const grouped = new Map<string, CatalogEntry[]>()
  for (const entry of entries.value) {
    const key = modelKey(entry.model)
    const items = grouped.get(key)
    if (items) items.push(entry)
    else grouped.set(key, [entry])
  }
  return grouped
})
const cards = computed(() => [...entriesByModel.value.values()].map(items => ({ entry: items[0], groupCount: items.length })))
const uniqueModelCount = computed(() => entriesByModel.value.size)
const detailGroups = computed(() => groupsForPlazaModel(groups.value, selectedEntry.value?.model ?? null))
const catalogStats = computed(() => [
  { label: 'publicSite.market.availableModels', value: uniqueModelCount.value },
  { label: 'publicSite.market.providers', value: new Set(entries.value.map(entry => entry.model.platform)).size },
  { label: 'publicSite.market.groups', value: filteredGroups.value.length },
])
interface VisibleGroupSection {
  group: ModelPlazaGroup
  entries: CatalogEntry[]
  totalInGroup: number
}
const isGroupedLayout = computed(() => sortOrder.value === 'default')
const groupedPages = computed<VisibleGroupSection[][]>(() => {
  const pages: VisibleGroupSection[][] = []
  let currentPage: VisibleGroupSection[] = []
  let currentCount = 0

  for (const group of filteredGroups.value) {
    const groupEntries: CatalogEntry[] = group.models.map(model => ({
      key: `${group.id}:${model.platform}:${model.name}`,
      group,
      model,
      prices: catalogPrices(model, group),
    }))
    const totalInGroup = groupEntries.length
    if (!totalInGroup) continue

    if (totalInGroup <= pageSize) {
      if (currentCount > 0 && currentCount + totalInGroup > pageSize) {
        pages.push(currentPage)
        currentPage = []
        currentCount = 0
      }
      currentPage.push({ group, entries: groupEntries, totalInGroup })
      currentCount += totalInGroup
      continue
    }

    if (currentCount > 0) {
      pages.push(currentPage)
      currentPage = []
      currentCount = 0
    }
    for (let offset = 0; offset < totalInGroup; offset += pageSize) {
      pages.push([{ group, entries: groupEntries.slice(offset, offset + pageSize), totalInGroup }])
    }
  }
  if (currentPage.length > 0) {
    pages.push(currentPage)
  }
  return pages
})
const visibleGroupSections = computed<VisibleGroupSection[]>(() => groupedPages.value[page.value - 1] ?? [])
const pageCount = computed(() => {
  if (isGroupedLayout.value) {
    return Math.max(1, groupedPages.value.length)
  }
  return Math.max(1, Math.ceil((viewMode.value === 'table' ? entries.value.length : cards.value.length) / pageSize))
})
const pageStart = computed(() => (page.value - 1) * pageSize)
const visibleEntries = computed(() => entries.value.slice(pageStart.value, pageStart.value + pageSize))
const visibleCards = computed(() => cards.value.slice(pageStart.value, pageStart.value + pageSize))

watch([searchQuery, selectedMode, selectedPlatform, selectedGroupId, selectedRate, sortOrder, viewMode], () => {
  page.value = 1
})
watch(pageCount, total => {
  page.value = Math.min(page.value, total)
})

function toggleGroupFilter(groupId: number) {
  selectedGroupId.value = selectedGroupId.value === groupId ? 'all' : groupId
}

function changePage(nextPage: number) {
  page.value = nextPage
  resultsTitle.value?.focus()
}
function resetFilters() {
  selectedPlatform.value = 'all'
  selectedMode.value = 'all'
  selectedGroupId.value = 'all'
  selectedRate.value = 'all'
  searchQuery.value = ''
}
function modeLabel(mode: string) {
  if (mode === 'all') return t('publicSite.market.allTypes')
  if (mode === BILLING_MODE_IMAGE) return t('publicSite.market.images')
  if (mode === BILLING_MODE_VIDEO) return t('publicSite.market.video')
  if (mode === BILLING_MODE_TOKEN) return t('publicSite.market.text')
  return t('publicSite.models.requestBilling')
}
function billingLabel(model: PlazaModel) {
  switch (model.pricing?.billing_mode) {
    case BILLING_MODE_IMAGE: return t('publicSite.models.imageBilling')
    case BILLING_MODE_VIDEO: return t('publicSite.models.videoBilling')
    case 'per_request': return t('publicSite.models.requestBilling')
    default: return t('publicSite.models.tokenBilling')
  }
}
function entryRate({ model, group }: CatalogEntry) {
  return modelRate(model, group)
}
function modelPagePath(modelName: string) {
  return localizedPublicPath(`/models/${encodeURIComponent(modelName)}`, unref(locale))
}
function onShortcut(event: KeyboardEvent) {
  if (!props.embedded && searchInput.value && (event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k' && !selectedEntry.value) {
    event.preventDefault()
    searchInput.value?.focus()
  }
}

/** Export source prices with explicit units and the applicable rate, preserving all pricing details. */
function exportCsv() {
  const cell = (value: unknown) => {
    let text = value == null ? '' : String(value)
    // eslint-disable-next-line no-control-regex -- CSV formula detection also skips leading ASCII control characters.
    if (/^[\s\u0000-\u001f]*[=+@-]/.test(text)) text = `'${text}`
    return `"${text.replace(/"/g, '""')}"`
  }
  const columns = [t('publicSite.models.csv.provider'), t('publicSite.models.csv.model'), t('publicSite.models.csv.group'), t('publicSite.models.csv.billingMode'), t('publicSite.models.csv.effectiveRate'), t('publicSite.models.csv.inputPrice'), t('publicSite.models.csv.outputPrice'), t('publicSite.models.csv.cacheWritePrice'), t('publicSite.models.csv.cacheReadPrice'), t('publicSite.models.csv.requestPrice'), t('publicSite.models.csv.pricing'), t('publicSite.models.csv.longContextBasis'), t('publicSite.models.csv.timePricing'), t('publicSite.models.csv.peakPricing'), t('publicSite.models.csv.officialPricing')]
  const rows = entries.value.map(entry => {
    const { model, group } = entry
    return [model.platform, model.name, group.name, model.pricing?.billing_mode || BILLING_MODE_TOKEN, entryRate(entry), model.pricing?.input_price, model.pricing?.output_price, model.pricing?.cache_write_price, model.pricing?.cache_read_price, model.pricing?.per_request_price, JSON.stringify(model.pricing), model.long_context_basis ?? '', JSON.stringify(model.time_pricing ?? null), JSON.stringify({ enabled: group.peak_rate_enabled, start: group.peak_start, end: group.peak_end, multiplier: group.peak_rate_multiplier }), JSON.stringify(model.official_pricing)]
  })
  const blob = new Blob(['\uFEFF', [columns, ...rows].map(row => row.map(cell).join(',')).join('\r\n')], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = 'model-pricing.csv'
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
}
onMounted(() => window.addEventListener('keydown', onShortcut))
onUnmounted(() => window.removeEventListener('keydown', onShortcut))
</script>

<style scoped>
.model-catalog {
  --surface:#ffffff;
  --ink:#1d2129;
  --muted:#4e5969;
  --line:#e5e8ef;
  --soft:#f2f5fa;
  --canvas:#f2f5fa;
  --accent:#165dff;
  --on-accent:#ffffff;
  --accent-soft:#e8f3ff;
  color:var(--ink);
  background:var(--canvas);
  font-family:var(--font-body, "Inter",-apple-system,BlinkMacSystemFont,"PingFang SC","Microsoft YaHei",sans-serif);
}
.dark .model-catalog {
  --surface:#171f2e;
  --ink:#edf2fa;
  --muted:#9aa7bd;
  --line:#253147;
  --soft:#1e283a;
  --canvas:#101520;
  --accent:#4080ff;
  --on-accent:#ffffff;
  --accent-soft:#182a4a;
}
.model-catalog.model-catalog-embedded { --canvas:transparent; }
.catalog-page { max-width:1380px; margin:auto; padding:clamp(28px,4vw,52px) 32px 56px; }
.model-catalog-embedded .catalog-page { max-width:none; padding:0; }
.catalog-hero { margin-bottom:18px; }
.catalog-intro { display:flex; justify-content:space-between; align-items:flex-end; gap:20px; }
.catalog-intro-actions { display:flex; flex-wrap:wrap; align-items:center; gap:8px; flex:none; }
.catalog-hero h1 { margin:0; font-size:clamp(30px,3.6vw,48px); font-weight:650; letter-spacing:-.035em; line-height:1.1; }
.model-catalog-embedded .catalog-hero h1 { font-size:clamp(24px,3vw,34px); }
.catalog-intro p { max-width:58ch; margin:9px 0 0; color:var(--muted); font-size:15px; line-height:1.55; }
.market-guide { flex:none; display:inline-flex; align-items:center; gap:7px; min-height:40px; padding:8px 16px; border:1px solid var(--accent); border-radius:24px; color:var(--accent); font-size:13px; font-weight:500; white-space:nowrap; }
.market-guide:hover { color:var(--on-accent); background:var(--accent); }
.catalog-discovery { display:flex; align-items:center; gap:10px; margin-top:22px; padding:12px; border:1px solid var(--line); border-radius:14px; background:var(--surface); }
.catalog-search { flex:1; width:auto; min-width:0; min-height:40px; border-radius:8px; }
.catalog-facets { display:grid; grid-template-columns:repeat(3,minmax(0,1fr)); flex:0 1 490px; gap:8px; min-width:0; }
.catalog-facets :deep(.s2a-select) { min-height:40px; }
.clear-filters { flex:none; white-space:nowrap; }
.catalog-search kbd { flex:none; border:1px solid var(--line); border-radius:6px; padding:3px 6px; font-size:11px; color:var(--muted); }
.catalog-totals { display:grid; grid-template-columns:repeat(3,minmax(0,1fr)); gap:10px; margin:0 0 18px; }
.catalog-stat { display:flex; flex-direction:column-reverse; justify-content:space-between; gap:4px; min-width:0; min-height:80px; padding:12px 16px; border:1px solid var(--line); border-radius:12px; background:var(--surface); }
.catalog-stat dt { color:var(--muted); font-size:13px; line-height:1.4; }
.catalog-stat dd { margin:0; font-size:clamp(23px,2.5vw,30px); font-weight:650; line-height:1.1; letter-spacing:-.025em; font-variant-numeric:tabular-nums; }
.catalog-description { margin-bottom:22px; }
.catalog-description .market-guide { border-color:var(--line); background:var(--surface); }
.catalog-description .market-guide:hover { color:var(--accent); background:var(--accent-soft); }
.description-markdown { margin-top:12px; padding:16px 20px; border:1px solid var(--line); border-radius:16px; background:var(--surface); font-size:14px; line-height:1.65; overflow-wrap:anywhere; overflow:auto; }
.description-markdown :deep(a) { color:var(--accent); text-decoration:underline; }
.market-results { min-width:0; min-height:560px; scroll-margin-top:88px; }
.catalog-skeleton-box { background:var(--soft); animation:catalog-shimmer 1.4s ease-in-out infinite; }
.catalog-facet-skeleton { min-height:40px; border-radius:8px; }
.provider-chip-skeleton { flex:none; width:96px; min-height:36px; border-radius:24px; }
.toolbar-sort-skeleton { width:175px; height:40px; }
.toolbar-icon-skeleton { width:40px; height:40px; }
.toolbar-btn-skeleton { width:68px; height:40px; }
.toolbar-switch-skeleton { width:88px; height:40px; }
.catalog-loading-shell { min-height:560px; }
.catalog-card-skeleton { pointer-events:none; }
.card-brand-skeleton { flex:none; width:48px; height:48px; border-radius:16px; }
.card-badge-skeleton { display:inline-block; width:64px; height:22px; border-radius:20px; }
.card-badge-skeleton-wide { width:84px; }
.card-desc-skeleton { width:100%; min-height:38px; margin-bottom:20px; }
@keyframes catalog-shimmer { 0%, 100% { opacity:.55; } 50% { opacity:1; } }
.model-count { margin:0; border-radius:4px; font-size:17px; font-weight:600; font-variant-numeric:tabular-nums; scroll-margin-top:88px; }
.provider-navigation { display:flex; align-items:center; flex-wrap:wrap; gap:8px; padding:4px; margin:12px -4px 0; }
.provider-navigation button { display:inline-flex; flex:none; align-items:center; justify-content:center; gap:7px; min-height:36px; padding:7px 13px; border:1px solid var(--line); border-radius:24px; background:var(--surface); font-size:13px; font-weight:500; transition:color 180ms,background-color 180ms,border-color 180ms; }
.provider-navigation button:hover:not(:disabled) { background:var(--soft); }
.provider-navigation button[aria-pressed="true"] { border-color:var(--accent); background:var(--accent-soft); color:var(--accent); }
.provider-navigation button:disabled { opacity:.35; cursor:not-allowed; }
.group-navigation { display:flex; align-items:center; flex-wrap:wrap; gap:6px; margin-top:8px; padding:8px 10px; border:1px solid var(--line); border-radius:12px; background:var(--surface); }
.group-navigation-label { flex:none; margin-right:2px; font-size:12px; font-weight:600; color:var(--muted); }
.group-nav-chip { display:inline-flex; flex:none; align-items:center; gap:6px; min-height:32px; padding:5px 11px; border:1px solid var(--line); border-radius:999px; background:var(--canvas); color:var(--ink); font-size:12.5px; font-weight:500; transition:color 160ms,background-color 160ms,border-color 160ms; }
.group-nav-chip:hover { border-color:color-mix(in srgb,var(--accent) 45%,var(--line)); background:var(--soft); }
.group-nav-chip[aria-pressed="true"] { border-color:var(--accent); background:var(--accent-soft); color:var(--accent); }
.group-nav-name { max-width:200px; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
.group-nav-rate { padding:1px 6px; border-radius:999px; background:var(--soft); color:var(--accent); font-family:ui-monospace,SFMono-Regular,Consolas,monospace; font-size:11px; font-weight:600; font-variant-numeric:tabular-nums; }
.group-nav-chip[aria-pressed="true"] .group-nav-rate { background:var(--accent); color:var(--on-accent); }
.group-nav-count { font-size:11px; color:var(--muted); font-variant-numeric:tabular-nums; }
.group-nav-chip[aria-pressed="true"] .group-nav-count { color:var(--accent); }
.catalog-group-stack { display:flex; flex-direction:column; gap:18px; }
.catalog-group-block { overflow:hidden; border:1px solid var(--line); border-radius:18px; background:var(--surface); }
.catalog-group-block-cards { padding-bottom:18px; }
.catalog-group-header { padding:14px 18px; border-bottom:1px solid var(--line); background:var(--soft); }
.catalog-group-heading-row { display:flex; flex-wrap:wrap; align-items:center; justify-content:space-between; gap:10px; }
.catalog-group-title-wrap { display:flex; flex-wrap:wrap; align-items:center; gap:8px; min-width:0; }
.catalog-group-icon { display:inline-flex; flex:none; align-items:center; justify-content:center; width:28px; height:28px; border:1px solid var(--line); border-radius:9px; background:var(--surface); }
.catalog-group-name { margin:0; font-size:15px; font-weight:650; line-height:1.35; letter-spacing:-.015em; color:var(--ink); overflow-wrap:anywhere; }
.catalog-group-rate { display:inline-flex; align-items:center; padding:2px 8px; border-radius:999px; background:var(--accent-soft); color:var(--accent); font-family:ui-monospace,SFMono-Regular,Consolas,monospace; font-size:12px; font-weight:650; font-variant-numeric:tabular-nums; }
.catalog-group-count { font-size:12px; color:var(--muted); font-variant-numeric:tabular-nums; }
.catalog-group-pill { display:inline-flex; align-items:center; padding:2px 8px; border-radius:999px; background:var(--surface); border:1px solid var(--line); color:var(--muted); font-size:11px; font-weight:500; }
.catalog-group-pill-sub { border-color:color-mix(in srgb,#7c3aed 35%,var(--line)); color:#7c3aed; }
.dark .catalog-group-pill-sub { color:#a78bfa; }
.catalog-group-pill-exclusive { border-color:color-mix(in srgb,#9333ea 35%,var(--line)); color:#9333ea; }
.dark .catalog-group-pill-exclusive { color:#c084fc; }
.catalog-group-focus-btn { flex:none; min-height:30px; padding:4px 11px; border:1px solid var(--line); border-radius:999px; background:var(--surface); color:var(--accent); font-size:12px; font-weight:500; white-space:nowrap; transition:border-color 150ms,background-color 150ms; }
.catalog-group-focus-btn:hover { border-color:var(--accent); background:var(--accent-soft); }
.catalog-group-desc { margin:6px 0 0; font-size:12.5px; line-height:1.5; color:var(--muted); }
.catalog-table-scroll-grouped { border:0; border-radius:0; }
.catalog-table-scroll-grouped .catalog-table thead { background:color-mix(in srgb,var(--soft) 55%,var(--surface)); }
.catalog-group-grid { padding:18px 18px 0; }
.provider-hub-strip { display:flex; flex-wrap:wrap; align-items:center; gap:6px 10px; margin-top:10px; font-size:12.5px; color:var(--muted); }
.provider-hub-strip-label { font-weight:500; }
.provider-hub-link { display:inline-flex; align-items:center; padding:2px 9px; border-radius:999px; border:1px solid var(--line); background:var(--surface); color:var(--accent); font-weight:500; text-decoration:none; transition:border-color 150ms,background-color 150ms; }
.provider-hub-link:hover { border-color:var(--accent); background:var(--accent-soft); }
.provider-hub-verified { margin-left:auto; font-size:12px; color:var(--muted); }
.catalog-toolbar { display:flex; flex-wrap:wrap; align-items:center; justify-content:space-between; gap:10px; padding:0 0 12px; }
.market-sort-arco { width: 175px; }
.market-sort-arco :deep(.arco-select-view-single) { min-height: 40px; border: 1px solid var(--line); border-radius: 22px; background: var(--surface); color: var(--ink); font-size: 13px; }
.market-sort-arco :deep(.arco-select-view-single:hover),
.market-sort-arco :deep(.arco-select-view-focus) { border-color: var(--accent); }
.summary-actions { display:flex; flex-wrap:wrap; align-items:center; gap:8px; }
.catalog-button, .catalog-icon-button { min-height:40px; height:auto; padding:8px 13px; border:1px solid var(--line); border-radius:22px; background:var(--surface); color:var(--ink); font-size:13px; box-shadow:none; }
.catalog-button:hover, .catalog-icon-button:hover { border-color:var(--accent); background:var(--surface); color:var(--accent); }
.catalog-icon-button { width:40px; padding:0; }
.catalog-button[aria-pressed="true"], .catalog-button-dark { border-color:var(--accent); background:var(--accent); color:var(--on-accent); }
.catalog-button-dark:hover { opacity:.85; background:var(--accent); color:var(--on-accent); }
.catalog-view-switch { position:relative; isolation:isolate; display:grid; grid-template-columns:repeat(2,1fr); width:88px; height:40px; padding:3px; border:1px solid var(--line); border-radius:24px; background:var(--surface); }
.catalog-view-switch::before { content:""; position:absolute; z-index:-1; inset:3px auto 3px 3px; width:calc((100% - 6px) / 2); border-radius:22px; background:var(--accent-soft); transition:transform 280ms cubic-bezier(.22,1,.36,1); }
.catalog-view-switch[data-view="cards"]::before { transform:translateX(100%); }
.catalog-view-switch button { display:grid; place-items:center; border-radius:22px; color:var(--muted); transition:color 220ms; }
.catalog-view-switch .active { color:var(--accent); }
.clear-filters { min-height:40px; padding-inline:5px; color:var(--accent); font-size:12px; }
.clear-filters:hover { text-decoration:underline; text-underline-offset:4px; }
.catalog-grid { display:grid; grid-template-columns:repeat(3,minmax(0,1fr)); gap:18px; }
.catalog-card { display:flex; flex-direction:column; min-width:0; border:1px solid var(--line); border-radius:26px; padding:23px; background:var(--surface); box-shadow:0 3px 8px rgb(0 0 0 / 2%); transition:transform 260ms cubic-bezier(.22,1,.36,1), box-shadow 260ms, border-color 260ms; }
@media (hover:hover) { .catalog-card:hover { transform:translateY(-4px); border-color:color-mix(in srgb,var(--ink) 16%,var(--line)); box-shadow:0 12px 26px rgb(0 0 0 / 6%); } }
.market-card-heading { display:flex; align-items:center; gap:8px; }
.card-main { display:flex; align-items:center; gap:13px; min-width:0; min-height:50px; text-align:left; flex:1; border-radius:12px; }
.card-brand { flex:none; display:grid; place-items:center; width:48px; height:48px; border:1px solid var(--line); border-radius:16px; background:var(--soft); }
.card-main h3 { font-size:18px; line-height:1.4; font-weight:650; letter-spacing:-.035em; overflow-wrap:anywhere; }
.market-copy { flex:none; display:grid; place-items:center; width:34px; height:34px; color:var(--muted); border-radius:50%; }
.market-copy:hover { background:var(--soft); color:var(--ink); }
.card-badges { display:flex; flex-wrap:wrap; gap:6px; margin:16px 0 10px; }
.card-badges span { font-size:10px; line-height:22px; padding:0 8px; background:var(--soft); border-radius:20px; color:var(--muted); }
.card-description { color:var(--muted); font-size:12px; min-height:38px; line-height:19px; margin-bottom:20px; display:-webkit-box; -webkit-box-orient:vertical; -webkit-line-clamp:2; overflow:hidden; overflow-wrap:anywhere; }
.market-metrics { display:grid; grid-template-columns:repeat(2,minmax(0,1fr)); gap:20px 18px; border-radius:18px; padding:18px; margin-top:auto; background:var(--soft); }
.market-metrics dt { color:var(--muted); font-size:10px; line-height:1.5; }
.market-metrics dd { margin-top:7px; font-size:24px; line-height:1.2; font-weight:550; letter-spacing:-.035em; font-variant-numeric:tabular-nums; overflow-wrap:anywhere; }
.market-metrics small { margin-left:3px; font-size:10px; font-weight:400; letter-spacing:0; color:var(--muted); }
.market-metrics .metric-meta dd { font-size:15px; line-height:1.9; letter-spacing:0; }
.card-footer { display:flex; align-items:center; justify-content:space-between; gap:9px; padding-top:18px; font-size:11px; color:var(--muted); }
.card-group { overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
.card-footer-actions { display:inline-flex; align-items:center; gap:6px; flex-shrink:0; }
.card-page-link { display:inline-flex; flex-shrink:0; gap:4px; align-items:center; min-height:36px; padding:8px 10px; border:1px solid var(--line); border-radius:22px; color:var(--muted); font-size:12px; font-weight:500; transition:background-color 180ms,color 180ms,border-color 180ms; }
.card-page-link:hover { border-color:var(--accent); background:var(--accent-soft); color:var(--accent); }
.card-footer button { display:inline-flex; flex-shrink:0; gap:5px; align-items:center; min-height:36px; padding:8px 11px; border:1px solid var(--line); border-radius:22px; color:var(--accent); font-size:12px; font-weight:500; transition:background-color 180ms,color 180ms; }
.card-footer button:hover { background:var(--accent-soft); }
.catalog-price-note { margin-top:13px; font-size:12px; line-height:1.6; color:var(--muted); }
.catalog-table-scroll {
  max-width:100%;
  overflow-x:auto;
  border:1px solid var(--line);
  border-radius:18px;
  background:var(--surface);
  scrollbar-color:var(--line) var(--surface);
}
.catalog-table {
  width:100%;
  min-width:790px;
  text-align:left;
  font-size:13px;
  line-height:1.5;
}
.catalog-table-units { min-width:580px; }
.catalog-table-mixed { min-width:890px; }
.catalog-table :is(th,td) { padding:12px 14px; vertical-align:middle; }
.catalog-table thead { color:var(--muted); background:var(--soft); }
.catalog-table thead th { padding-block:13px; font-weight:600; }
.catalog-table thead small { display:block; font-size:11px; font-weight:400; }
.catalog-table tbody tr { border-top:1px solid var(--line); }
.catalog-table tbody tr:hover, .catalog-table tbody tr:focus-within { background:var(--soft); }
.catalog-table tbody th { width:25%; font-weight:600; }
.catalog-scroll-hint { display:none; }
.offer-model { display:flex; align-items:center; gap:4px; }
.offer-detail { min-height:36px; border-radius:6px; color:var(--accent); text-align:left; overflow-wrap:anywhere; }
.offer-detail:hover { text-decoration:underline; text-underline-offset:3px; }
.offer-page-link { flex:none; display:grid; place-items:center; width:30px; height:30px; border-radius:50%; color:var(--muted); transition:background-color 150ms, color 150ms; }
.offer-page-link:hover { background:var(--accent-soft); color:var(--accent); }
.offer-model .market-copy { width:34px; height:34px; }
.offer-provider { display:inline-flex; align-items:center; gap:7px; }
.offer-provider :deep(svg) { flex:none; }
.catalog-number { text-align:right; white-space:nowrap; }
.offer-price, .offer-unit { font-family:ui-monospace,SFMono-Regular,Consolas,monospace; font-weight:500; font-variant-numeric:tabular-nums; }
.offer-unit small { margin-inline-start:3px; color:var(--muted); font-family:inherit; font-size:11px; }
.offer-terms { display:flex; flex-wrap:wrap; align-items:center; gap:5px; min-width:70px; }
.offer-mode, .offer-dynamic { border-radius:999px; padding:3px 8px; color:var(--muted); background:var(--soft); font-size:11px; font-weight:500; white-space:nowrap; }
.offer-dynamic { color:var(--accent); background:var(--accent-soft); }
.catalog-pagination { display:flex; align-items:center; justify-content:flex-end; gap:12px; margin-top:12px; color:var(--muted); font-size:13px; font-variant-numeric:tabular-nums; }
.catalog-page-button { display:grid; place-items:center; width:40px; height:40px; border:1px solid var(--line); border-radius:50%; color:var(--accent); background:var(--surface); }
.catalog-page-button:hover:not(:disabled) { border-color:var(--accent); background:var(--accent-soft); }
.catalog-page-button:disabled { opacity:.45; cursor:not-allowed; }
.catalog-state { display:grid; place-content:center; justify-items:center; gap:14px; min-height:300px; padding:28px; border:1px solid var(--line); border-radius:26px; background:var(--soft); color:var(--muted); font-size:14px; text-align:center; }
.catalog-spinner { width:28px; height:28px; border:2px solid var(--line); border-top-color:var(--accent); border-radius:50%; animation:market-spin .8s linear infinite; }
@keyframes market-spin { to { transform:rotate(360deg); } }
.model-catalog :is(button,a,select,.model-count,.catalog-table-scroll):focus-visible { outline:2px solid var(--accent); outline-offset:2px; }
@media (max-width:1024px) {
  .catalog-grid { grid-template-columns:repeat(2,minmax(0,1fr)); }
  .catalog-page { padding-inline:28px; }
}
@media (max-width:800px) {
  .catalog-page { padding:28px 18px 44px; }
  .catalog-discovery { flex-wrap:wrap; }
  .catalog-search { flex:1 1 100%; }
  .catalog-facets { flex:1; }
  .catalog-card { padding:20px; border-radius:23px; }
  .market-metrics { padding:15px; gap:18px 12px; }
}
@media (max-width:850px) {
  .catalog-scroll-hint { display:flex; align-items:center; gap:6px; margin-top:8px; color:var(--muted); font-size:12px; }
}
@media (max-width:600px) {
  .catalog-page { padding-inline:16px; }
  .catalog-hero { margin-bottom:18px; }
  .catalog-intro { flex-wrap:wrap; gap:12px; }
  .catalog-intro p { margin-top:10px; }
  .catalog-discovery { margin-top:16px; gap:8px; padding:9px; }
  .catalog-facets { flex-basis:100%; }
  .catalog-search, .catalog-facets :deep(.s2a-select), .catalog-facet-skeleton { min-height:44px; }
  .catalog-search kbd { display:none; }
  .market-guide { min-height:44px; }
  .provider-navigation { flex-wrap:nowrap; overflow-x:auto; scrollbar-width:thin; scrollbar-color:var(--line) transparent; }
  .group-navigation { flex-wrap:nowrap; overflow-x:auto; scrollbar-width:thin; scrollbar-color:var(--line) transparent; }
  .group-nav-chip { min-height:38px; }
  .catalog-group-header { padding:12px 14px; }
  .catalog-group-grid { padding:14px 14px 0; }
  .provider-chip-skeleton { min-height:44px; }
  .catalog-totals { gap:7px; margin-bottom:18px; }
  .catalog-stat { min-height:78px; padding:13px 10px; border-radius:14px; }
  .catalog-stat dt { font-size:11px; overflow-wrap:anywhere; }
  .catalog-stat dd { font-size:25px; }
  .catalog-toolbar { align-items:flex-start; flex-direction:column; }
  .toolbar-sort-skeleton { width:130px; height:44px; }
  .toolbar-icon-skeleton { width:44px; height:44px; }
  .toolbar-btn-skeleton { height:44px; }
  .toolbar-switch-skeleton { height:44px; }
  .catalog-grid { grid-template-columns:minmax(0,1fr); }
  .market-sort-arco { width:130px; }
  .rate-toggle { padding-inline:10px; }
  .catalog-button, .catalog-icon-button, .provider-navigation button, .catalog-page-button { min-height:44px; }
  .catalog-icon-button, .catalog-page-button { width:44px; }
  .summary-actions { gap:5px; }
  .catalog-view-switch { height:44px; }
  .catalog-table :is(th,td) { padding-inline:12px; }
  .catalog-card { padding:22px; }
  .market-metrics { padding:19px; gap:22px 18px; }
  .market-copy { width:40px; height:40px; }
  .card-footer button { min-height:40px; }
}
@media (prefers-reduced-motion:reduce) {
  .catalog-card, .catalog-view-switch::before, .catalog-view-switch button, .provider-navigation button, .card-footer button { transition:none; }
  .catalog-card:hover { transform:none; }
  .catalog-spinner, .catalog-skeleton-box { animation:none; }
}
</style>

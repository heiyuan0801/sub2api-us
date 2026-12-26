<template>
  <!-- UDashboardSidebar: fixed 16rem desktop rail, collapsible to 4rem icon rail, slideover on phones. -->
  <UDashboardSidebar
    id="console"
    v-model:open="mobileOpen"
    v-model:collapsed="sidebarCollapsed"
    collapsible
    class="console-sidebar bg-(--app-sidebar-bg)"
    :ui="{
      body: 'min-h-0 overflow-visible',
      footer: 'sidebar-footer lg:border-t lg:border-default',
      content: 'console-sidebar-drawer w-[80vw] max-w-[18.5rem] sm:w-80 sm:max-w-80'
    }"
  >
    <!-- Header: site name + version badge (no top-left logo box; collapsed shows home icon). -->
    <template #header="{ collapsed }">
      <div class="sidebar-brand" :class="{ 'sidebar-brand--collapsed': collapsed }">
        <div v-if="!collapsed" class="sidebar-brand-meta">
          <router-link
            :to="homePath"
            class="sidebar-brand-link sidebar-brand-title-link"
            :title="siteName"
            @pointerenter="handleMenuItemPrefetch(homePath)"
            @click="closeMobile"
          >
            <span class="sidebar-brand-title">{{ siteName }}</span>
          </router-link>
          <VersionBadge v-if="settingsLoaded" class="sidebar-version" :version="siteVersion" />
        </div>
        <router-link
          v-else
          :to="homePath"
          class="sidebar-brand-link sidebar-brand-home-link"
          :title="siteName"
          :aria-label="siteName"
          @pointerenter="handleMenuItemPrefetch(homePath)"
          @click="closeMobile"
        >
          <UIcon name="i-kubai-home" class="size-5" aria-hidden="true" />
        </router-link>
      </div>
    </template>

    <template #default="{ collapsed }">
      <!-- Fixed-height top search trigger (exact h-9 shrink-0). -->
      <div v-if="!collapsed" class="sidebar-top-slot flex h-9 shrink-0 items-center">
        <UDashboardSearchButton
          :collapsed="false"
          tooltip
          class="console-search-trigger h-9 w-full rounded-xl bg-default text-muted ring-default hover:bg-default hover:ring-accented focus-visible:ring-primary"
        />
      </div>
      <UDashboardSearchButton
        v-else
        collapsed
        tooltip
        class="console-search-trigger shrink-0 bg-transparent ring-default"
      />

      <!-- User Balance + Today Used card & 1-click Recharge + Usage CTAs.
           Keep collapsed vertical slot height consistent so main nav icons never jump vertically. -->
      <div
        v-if="showSidebarBalanceCard"
        class="sidebar-balance-slot shrink-0 border-b border-default/60 pb-2"
      >
        <div
          v-if="!collapsed"
          data-testid="sidebar-balance-card"
          class="sidebar-balance-wrap shrink-0 space-y-1.5"
        >
          <div
            class="sidebar-balance-card relative rounded-xl border bg-default transition-colors"
            :class="isActive('/orders') || isActive('/usage') ? 'border-accented' : 'border-default'"
          >
            <router-link
              :to="balanceCardLinkPath"
              data-testid="sidebar-balance-link"
              class="block overflow-hidden rounded-[inherit] px-3 py-2.5 transition-colors hover:bg-elevated/60 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
              @click="closeMobile"
            >
              <div class="flex min-w-0 items-center justify-between gap-2 text-[12.5px] leading-5">
                <span class="min-w-0 truncate text-muted">{{ t('common.balance') }}</span>
                <span
                  class="shrink-0 font-mono font-semibold tabular-nums"
                  :class="sidebarBalance <= 0 ? 'text-warning' : 'text-highlighted'"
                  data-testid="sidebar-balance-value"
                >
                  {{ sidebarFormattedBalance }}
                </span>
              </div>
              <div class="mt-1 flex min-w-0 items-center justify-between gap-2 text-[12.5px] leading-5">
                <span class="min-w-0 truncate text-muted">{{ t('common.todayUsed') }}</span>
                <span
                  class="shrink-0 font-mono font-semibold tabular-nums text-highlighted"
                  data-testid="sidebar-today-used-value"
                >
                  {{ sidebarFormattedTodayUsed }}
                </span>
              </div>
              <div v-if="sidebarFrozenBalance > 0" class="mt-1 flex min-w-0 items-center justify-between gap-2 text-[12px] leading-5">
                <span class="min-w-0 truncate text-muted">{{ t('common.frozenBalance') }}</span>
                <span class="shrink-0 font-mono font-medium tabular-nums text-warning">
                  {{ formatSidebarMoney(sidebarFrozenBalance) }}
                </span>
              </div>
            </router-link>
          </div>

          <!-- 1-click quick actions under balance: Primary Recharge CTA + Usage. -->
          <div class="grid gap-1.5" :class="sidebarRechargePath ? 'grid-cols-2' : 'grid-cols-1'">
            <router-link
              v-if="sidebarRechargePath"
              :to="sidebarRechargePath"
              data-testid="sidebar-quick-recharge"
              :data-active="String(isRechargeRouteActive)"
              class="flex min-h-9 min-w-0 items-center justify-center gap-1.5 rounded-xl px-2.5 text-[13px] font-semibold transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
              :class="isRechargeRouteActive
                ? 'bg-primary text-inverted ring-2 ring-primary/35 ring-offset-1 ring-offset-(--app-sidebar-bg)'
                : 'bg-primary text-inverted hover:bg-primary/90'"
              @click="closeMobile"
            >
              <UIcon name="i-kubai-currency-dollar" class="size-4 shrink-0" aria-hidden="true" />
              <span class="min-w-0 truncate">{{ sidebarRechargeLabel }}</span>
            </router-link>

            <router-link
              to="/usage"
              data-testid="sidebar-quick-usage"
              :data-active="String(isActive('/usage'))"
              class="flex min-h-9 min-w-0 items-center justify-center gap-1.5 rounded-xl border px-2.5 text-[13px] font-medium transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
              :class="isActive('/usage')
                ? 'border-accented bg-white font-semibold text-highlighted shadow-xs dark:bg-elevated dark:shadow-none'
                : 'border-default bg-default/70 text-toned hover:border-accented hover:bg-elevated/80 hover:text-highlighted'"
              @click="closeMobile"
            >
              <UIcon name="i-kubai-chart-line" class="size-4 shrink-0" aria-hidden="true" />
              <span class="min-w-0 truncate">{{ t('nav.usage') }}</span>
            </router-link>
          </div>
        </div>

        <!-- Collapsed mini balance stack preserving Y-axis alignment of the nav list below. -->
        <div
          v-else
          data-testid="sidebar-balance-mini"
          class="flex h-[112px] flex-col items-center justify-center gap-2"
        >
          <router-link
            :to="balanceCardLinkPath"
            :title="`${t('common.balance')} ${sidebarFormattedBalance}`"
            :aria-label="`${t('common.balance')} ${sidebarFormattedBalance}`"
            class="flex size-9 items-center justify-center rounded-xl border border-default bg-default text-toned transition-colors hover:border-accented hover:text-highlighted focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
            @click="closeMobile"
          >
            <UIcon name="i-kubai-wallet" class="size-4" aria-hidden="true" />
          </router-link>
          <router-link
            v-if="sidebarRechargePath"
            :to="sidebarRechargePath"
            :title="sidebarRechargeLabel"
            :aria-label="sidebarRechargeLabel"
            class="flex size-9 items-center justify-center rounded-xl bg-primary text-inverted transition-colors hover:bg-primary/90 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
            @click="closeMobile"
          >
            <UIcon name="i-kubai-currency-dollar" class="size-4" aria-hidden="true" />
          </router-link>
        </div>
      </div>

      <!-- Continuous navigation scroll region -->
      <nav
        id="console-navigation"
        ref="sidebarNavRef"
        class="sidebar-nav"
        :class="{ 'scrollbar-hide': collapsed }"
        :aria-label="t('common.toggleMenu')"
      >
        <UNavigationMenu
          v-if="mainNavItems.length"
          v-model="expandedGroups"
          :items="collapsed ? collapsedMenuItems : expandedMenuItems"
          :collapsed="collapsed"
          orientation="vertical"
          tooltip
          :popover="{ mode: 'click' }"
        >
          <!-- Leading icon: custom uploaded SVG, local MCP brand SVG, or offline Iconify icon. -->
          <template #item-leading="{ item, active, ui }">
            <span
              v-if="item.iconSvg"
              data-slot="linkLeadingIcon"
              class="sidebar-svg-icon"
              :class="ui.linkLeadingIcon({ active })"
              v-html="renderSanitizedSvg(item.iconSvg)"
            ></span>
            <Icon
              v-else-if="item.localIcon === 'mcp'"
              name="mcp"
              size="sm"
              data-slot="linkLeadingIcon"
              :class="ui.linkLeadingIcon({ active, disabled: !!item.disabled })"
            />
            <UIcon
              v-else-if="item.icon"
              :name="item.icon"
              data-slot="linkLeadingIcon"
              :class="ui.linkLeadingIcon({ active, disabled: !!item.disabled })"
            />
          </template>

          <!-- Collapsed rail flyout menu for collapsible groups -->
          <template #item-content="{ item, close, ui }">
            <ul data-slot="childList" :class="ui.childList({ class: 'console-flyout-list' })">
              <li data-slot="childLabel" :class="ui.childLabel()">{{ item.label }}</li>
              <template v-for="row in flyoutRows(item)" :key="row.key">
                <li v-if="row.section" data-slot="childLabel" :class="ui.childLabel({ class: 'sidebar-flyout-section' })">
                  {{ row.label }}
                </li>
                <li v-else data-slot="childItem" :class="ui.childItem()">
                  <ULink
                    :to="row.path"
                    :active="row.active"
                    raw
                    data-slot="childLink"
                    :class="ui.childLink({ active: row.active })"
                    @pointerenter="handleMenuItemPrefetch(row.path)"
                    @click="onFlyoutSelect(row.path, close)"
                  >
                    <span
                      v-if="row.iconSvg"
                      data-slot="childLinkIcon"
                      class="sidebar-svg-icon"
                      :class="ui.childLinkIcon({ active: row.active })"
                      v-html="renderSanitizedSvg(row.iconSvg)"
                    ></span>
                    <Icon
                      v-else-if="row.localIcon === 'mcp'"
                      name="mcp"
                      size="sm"
                      data-slot="childLinkIcon"
                      :class="ui.childLinkIcon({ active: row.active })"
                    />
                    <UIcon
                      v-else-if="row.icon"
                      :name="row.icon"
                      data-slot="childLinkIcon"
                      :class="ui.childLinkIcon({ active: row.active })"
                    />
                    <span data-slot="childLinkLabel" :class="ui.childLinkLabel()">{{ row.label }}</span>
                  </ULink>
                </li>
              </template>
            </ul>
          </template>
        </UNavigationMenu>

        <!-- Secondary bottom links (Model Plaza, Docs, Subscriptions) inside scroll area when expanded -->
        <div v-if="!collapsed && (showSubscriptions || secondaryNavItems.length)" class="sidebar-secondary">
          <div v-if="showSubscriptions" class="sidebar-subscriptions">
            <SubscriptionProgressMini />
            <span class="sidebar-subscriptions-label" aria-hidden="true">{{ t('nav.mySubscriptions') }}</span>
          </div>
          <UNavigationMenu
            v-if="secondaryNavItems.length"
            :items="secondaryNavItems"
            :collapsed="false"
            orientation="vertical"
            tooltip
          />
        </div>
      </nav>

      <!-- Collapsed 4rem rail keeps secondary links outside overflow-y:auto so tooltips never clip. -->
      <div v-if="collapsed && (showSubscriptions || secondaryNavItems.length)" class="sidebar-secondary">
        <div v-if="showSubscriptions" class="sidebar-subscriptions sidebar-subscriptions--collapsed">
          <SubscriptionProgressMini />
        </div>
        <UNavigationMenu
          v-if="secondaryNavItems.length"
          :items="secondaryNavItems"
          collapsed
          orientation="vertical"
          tooltip
        />
      </div>
    </template>

    <!-- Footer: UserMenu (account, theme, language, logout). -->
    <template #footer="{ collapsed }">
      <UserMenu v-if="authStore.user" variant="sidebar" :collapsed="collapsed" />
    </template>
  </UDashboardSidebar>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import type { NavigationMenuItem } from '@nuxt/ui'
import { useAdminSettingsStore, useAppStore, useAuthStore, useOnboardingStore, useSubscriptionStore } from '@/stores'
import SubscriptionProgressMini from '@/components/common/SubscriptionProgressMini.vue'
import Icon from '@/components/icons/Icon.vue'
import { sanitizeSvg } from '@/utils/sanitize'
import { sanitizeUrl } from '@/utils/url'
import { FeatureFlags, isFeatureFlagEnabled, makeSidebarFlag } from '@/utils/featureFlags'
import { resolveSiteBillingMode } from '@/utils/siteBillingMode'
import { useBatchImageAccess } from '@/composables/useBatchImageAccess'
import { prefetchPath } from '@/composables/useRoutePrefetch'
import UserMenu from './UserMenu.vue'

const VersionBadge = defineAsyncComponent(() => import('@/components/common/VersionBadge.vue'))

type UserNavGroupKey = 'workspace' | 'services' | 'billing' | 'account'

interface NavItem {
  path: string
  label: string
  icon?: string
  localIcon?: 'mcp'
  iconSvg?: string
  group?: UserNavGroupKey
  hideInSimpleMode?: boolean
  children?: NavItem[]
  active?: boolean
  section?: boolean
  expandOnly?: boolean
  featureFlag?: () => boolean | undefined
}

interface NavSection {
  key: string
  title: string
  items: NavItem[]
}

function applyFeatureFlags(items: NavItem[]): NavItem[] {
  const out: NavItem[] = []
  for (const item of items) {
    if (item.featureFlag && item.featureFlag() === false) continue
    if (item.children) {
      out.push({ ...item, children: applyFeatureFlags(item.children) })
    } else {
      out.push(item)
    }
  }
  return out
}

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const appStore = useAppStore()
const authStore = useAuthStore()
const onboardingStore = useOnboardingStore()
const adminSettingsStore = useAdminSettingsStore()
const subscriptionStore = useSubscriptionStore()
const { canUseBatchImage, refreshBatchImageAccess } = useBatchImageAccess()

const sidebarCollapsed = computed({
  get: () => appStore.sidebarCollapsed,
  set: (value: boolean) => appStore.setSidebarCollapsed(value),
})
const mobileOpen = computed({
  get: () => appStore.mobileOpen,
  set: (value: boolean) => appStore.setMobileOpen(value),
})
const isAdmin = computed(() => authStore.isAdmin)
const sidebarNavRef = ref<HTMLElement | null>(null)
const homePath = computed(() => (isAdmin.value ? '/admin/dashboard' : '/dashboard'))

// Per-group expand/collapse overrides so an active group can still be collapsed manually.
const groupExpandOverrides = ref<Map<string, boolean>>(new Map())

// Live festival campaign badge
const festivalSummary = ref<{ title: string; state: 'paused' | 'warmup' | 'limited' } | null>(null)
const festivalTitle = computed(() => {
  if (!festivalSummary.value) return ''
  const suffix =
    festivalSummary.value.state === 'paused'
      ? t('festival.nav.paused')
      : festivalSummary.value.state === 'warmup'
        ? t('festival.nav.warmup')
        : t('festival.nav.limited')
  return `${festivalSummary.value.title} · ${suffix}`
})

const siteName = computed(() => appStore.siteName)
const siteVersion = computed(() => appStore.siteVersion)
const settingsLoaded = computed(() => appStore.publicSettingsLoaded)
const docUrl = computed(() => sanitizeUrl(appStore.docUrl || ''))
const modelPlazaEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza))

// Feature flags
const flagChannelMonitor = makeSidebarFlag(FeatureFlags.channelMonitor)
const flagPayment = makeSidebarFlag(FeatureFlags.payment)
const flagAvailableChannels = makeSidebarFlag(FeatureFlags.availableChannels)
const flagSubscription = makeSidebarFlag(FeatureFlags.subscription)
const flagAffiliate = makeSidebarFlag(FeatureFlags.affiliate)
const flagRiskControl = makeSidebarFlag(FeatureFlags.riskControl)
const flagPluginManagement = makeSidebarFlag(FeatureFlags.pluginManagement)
const flagMCP = makeSidebarFlag(FeatureFlags.mcp)
const flagOpsMonitoring = () => adminSettingsStore.opsMonitoringEnabled
const flagAdminPayment = () => adminSettingsStore.paymentEnabled
const flagBatchImageAccess = () => canUseBatchImage.value

const showSubscriptions = computed(
  () => Boolean(authStore.user) && flagSubscription() !== false && subscriptionStore.hasActiveSubscriptions
)

// 购买入口文案随站点计费模式切换：仅充值 → 「充值」，仅订阅 → 「订阅」，否则「充值/订阅」。
const purchaseNavLabel = computed(() => {
  switch (resolveSiteBillingMode(appStore.cachedPublicSettings)) {
    case 'recharge_only':
      return t('nav.recharge')
    case 'subscription_only':
      return t('nav.subscribe')
    default:
      return t('nav.buySubscription')
  }
})

// User sidebar balance + today-used summary card
const todaySpend = ref<number>(0)
let todaySpendUserId: number | null = null
let todaySpendFetchedAt = 0

async function refreshTodaySpend(userId: number | null | undefined) {
  if (!userId || !Number.isFinite(userId)) {
    todaySpend.value = 0
    todaySpendUserId = null
    return
  }
  const now = Date.now()
  if (todaySpendUserId === userId && now - todaySpendFetchedAt < 5000) return
  todaySpendUserId = userId
  todaySpendFetchedAt = now
  try {
    const { usageAPI } = await import('@/api/usage')
    const stats = await usageAPI.getDashboardStats()
    if (todaySpendUserId !== userId) return
    const val = Number(stats?.today_actual_cost ?? stats?.today_cost ?? 0)
    todaySpend.value = Number.isFinite(val) && val >= 0 ? val : 0
  } catch {
    // Non-blocking: keep previous value or $0.00
  }
}

const showSidebarBalanceCard = computed(
  () => Boolean(authStore.user) && !isAdmin.value && !authStore.isSimpleMode && !appStore.backendModeEnabled
)
const sidebarBalance = computed(() => Number(authStore.user?.balance ?? 0))
const sidebarFrozenBalance = computed(() => Number(authStore.user?.frozen_balance ?? 0))
const formatSidebarMoney = (value: number) => (Number.isFinite(value) ? `$${value.toFixed(2)}` : '$0.00')
const sidebarFormattedBalance = computed(() => formatSidebarMoney(sidebarBalance.value))
const sidebarFormattedTodayUsed = computed(() => formatSidebarMoney(todaySpend.value))
const balanceCardLinkPath = computed(() => (flagPayment() !== false ? '/orders' : '/usage'))
const sidebarRechargePath = computed(() => {
  if (authStore.isSimpleMode) return ''
  if (flagPayment() !== false) return '/purchase'
  return '/redeem'
})
const sidebarRechargeLabel = computed(() =>
  sidebarRechargePath.value === '/purchase' ? purchaseNavLabel.value : t('nav.redeem')
)
const isRechargeRouteActive = computed(() => isActive('/purchase') || isActive('/redeem'))

// Custom menu items filtered by visibility
const customMenuItemsForUser = computed(() => {
  const items = appStore.cachedPublicSettings?.custom_menu_items ?? []
  return items
    .filter((item) => item.visibility === 'user')
    .sort((a, b) => a.sort_order - b.sort_order)
})

const customMenuItemsForAdmin = computed(() => {
  return adminSettingsStore.customMenuItems
    .filter((item) => item.visibility === 'admin')
    .sort((a, b) => a.sort_order - b.sort_order)
})

const SANITIZED_SVG_CACHE_LIMIT = 100
const sanitizedSvgCache = new Map<string, string>()

function renderSanitizedSvg(rawSvg: unknown): string {
  if (typeof rawSvg !== 'string') return ''
  const trimmed = rawSvg.trim()
  if (!trimmed) return ''
  const cached = sanitizedSvgCache.get(trimmed)
  if (cached !== undefined) return cached
  const clean = sanitizeSvg(trimmed)
  if (sanitizedSvgCache.size >= SANITIZED_SVG_CACHE_LIMIT) {
    const oldestKey = sanitizedSvgCache.keys().next().value
    if (oldestKey !== undefined) sanitizedSvgCache.delete(oldestKey)
  }
  sanitizedSvgCache.set(trimmed, clean)
  return clean
}

function channelNavItems(): NavItem[] {
  return [
    { path: '/available-channels', label: t('nav.availableChannels'), icon: 'i-lucide-radio', featureFlag: flagAvailableChannels, group: 'services' },
    { path: '/monitor', label: t('nav.channelStatus'), icon: 'i-lucide-signal', featureFlag: flagChannelMonitor, group: 'services' },
  ]
}

function buildSelfNavItems(withDashboard: boolean): NavItem[] {
  const items: NavItem[] = []
  if (withDashboard) {
    items.push({ path: '/dashboard', label: t('nav.dashboard'), icon: 'i-lucide-layout-dashboard', group: 'workspace' })
  }
  items.push(
    { path: '/keys', label: t('nav.apiKeys'), icon: 'i-kubai-key', group: 'workspace' },
    { path: '/playground', label: t('nav.playground'), icon: 'i-kubai-terminal', group: 'workspace' },
    { path: '/teams', label: t('nav.teams'), icon: 'i-kubai-users', group: 'workspace' },
    { path: '/usage', label: t('nav.usage'), icon: 'i-kubai-chart-column-increasing', hideInSimpleMode: true, group: 'workspace' },
    { path: '/batch-image', label: t('nav.batchImage'), icon: 'i-lucide-image', hideInSimpleMode: true, featureFlag: flagBatchImageAccess, group: 'workspace' },
    ...channelNavItems(),
    { path: '/notifications', label: t('operations.notifications'), icon: 'i-kubai-bell', group: 'services' },
    { path: '/tickets', label: t('nav.supportTickets'), icon: 'i-kubai-lifebuoy', group: 'services' },
    { path: '/subscriptions', label: t('nav.mySubscriptions'), icon: 'i-kubai-credit-card', hideInSimpleMode: true, featureFlag: flagSubscription, group: 'billing' },
    { path: '/purchase', label: purchaseNavLabel.value, icon: 'i-kubai-wallet', hideInSimpleMode: true, featureFlag: flagPayment, group: 'billing' },
    { path: '/orders', label: t('nav.myOrders'), icon: 'i-kubai-receipt', hideInSimpleMode: true, featureFlag: flagPayment, group: 'billing' },
    { path: '/festival', label: festivalTitle.value, icon: 'i-kubai-gift', featureFlag: () => !!festivalTitle.value, hideInSimpleMode: true, group: 'billing' },
    { path: '/reward-activities', label: t('rewards.title'), icon: 'i-kubai-sparkles', hideInSimpleMode: true, group: 'billing' },
    { path: '/redeem', label: t('nav.redeem'), icon: 'i-kubai-ticket', hideInSimpleMode: true, group: 'billing' },
    { path: '/affiliate', label: t('nav.affiliate'), icon: 'i-kubai-user-plus', hideInSimpleMode: true, featureFlag: flagAffiliate, group: 'billing' },
    { path: '/profile', label: t('nav.profile'), icon: 'i-kubai-user', group: 'account' },
    { path: '/settings/mcp', label: t('mcp.title'), localIcon: 'mcp', featureFlag: flagMCP, group: 'account' },
    ...customMenuItemsForUser.value.map((item): NavItem => ({
      path: `/custom/${item.id}`,
      label: item.label,
      icon: 'i-kubai-file-text',
      iconSvg: item.icon_svg?.trim() || undefined,
      group: 'account',
    })),
  )
  return items
}

function finalizeNav(items: NavItem[]): NavItem[] {
  const visible = applyFeatureFlags(items)
  return authStore.isSimpleMode ? visible.filter((item) => !item.hideInSimpleMode) : visible
}

function flattenSections(sections: NavSection[]): NavItem[] {
  return sections.flatMap((section) =>
    section.items.length > 0
      ? [{ path: `#section-${section.key}`, label: section.title, section: true }, ...section.items]
      : []
  )
}

const userNavItems = computed((): NavItem[] => {
  const items = finalizeNav(buildSelfNavItems(true))
  const sections: NavSection[] = [
    { key: 'workspace', title: t('nav.sections.workspace'), items: items.filter((item) => item.group === 'workspace') },
    { key: 'services', title: t('nav.sections.services'), items: items.filter((item) => item.group === 'services') },
    { key: 'billing', title: t('nav.sections.billing'), items: items.filter((item) => item.group === 'billing') },
    { key: 'account', title: t('nav.sections.account'), items: items.filter((item) => item.group === 'account') },
  ]
  return flattenSections(sections)
})

const personalNavItems = computed((): NavItem[] => finalizeNav(buildSelfNavItems(false)))

const adminNavItems = computed((): NavItem[] => {
  const monitor: NavItem = {
    path: '/admin/channels/monitor',
    label: t('nav.channelMonitor'),
    icon: 'i-lucide-signal',
    featureFlag: flagChannelMonitor,
  }

  const overviewItems: NavItem[] = [
    { path: '/admin/dashboard', label: t('nav.dashboard'), icon: 'i-lucide-layout-dashboard' },
    { path: '/admin/cluster', label: t('cluster.title'), icon: 'i-kubai-cpu' },
    { path: '/admin/ops', label: t('nav.ops'), icon: 'i-lucide-gauge', featureFlag: flagOpsMonitoring },
  ]

  const resourcesItems: NavItem[] = [
    { path: '/admin/users', label: t('nav.users'), icon: 'i-kubai-users', hideInSimpleMode: true },
    { path: '/admin/registration-sources', label: t('operations.registrationSources'), icon: 'i-kubai-trending-up', hideInSimpleMode: true },
    { path: '/admin/groups', label: t('nav.groups'), icon: 'i-lucide-layers' },
    {
      path: '/admin/channels',
      label: t('nav.channelManagement'),
      icon: 'i-lucide-radio',
      hideInSimpleMode: true,
      expandOnly: true,
      children: [
        { path: '/admin/channels/pricing', label: t('nav.channelPricing'), icon: 'i-lucide-tag' },
        monitor,
      ],
    },
    { path: '/admin/subscriptions', label: t('nav.subscriptions'), icon: 'i-kubai-credit-card', hideInSimpleMode: true, featureFlag: flagSubscription },
    { path: '/admin/accounts', label: t('nav.accounts'), icon: 'i-kubai-globe' },
    { path: '/admin/proxies', label: t('nav.proxies'), icon: 'i-kubai-server' },
  ]

  const operationsItems: NavItem[] = [
    {
      path: '/admin/orders',
      label: t('nav.orderManagement'),
      icon: 'i-kubai-receipt',
      hideInSimpleMode: true,
      expandOnly: true,
      featureFlag: flagAdminPayment,
      children: [
        { path: '/admin/orders/dashboard', label: t('nav.paymentDashboard'), icon: 'i-kubai-chart-bar-increasing' },
        { path: '/admin/orders', label: t('nav.orderManagement'), icon: 'i-kubai-receipt', active: route.path === '/admin/orders' },
        { path: '/admin/orders/disputes', label: t('nav.stripeDisputes'), icon: 'i-lucide-shield-alert' },
        { path: '/admin/orders/plans', label: t('nav.paymentPlans'), icon: 'i-lucide-package' },
      ],
    },
    { path: '/admin/redeem', label: t('nav.redeemCodes'), icon: 'i-kubai-ticket', hideInSimpleMode: true },
    { path: '/admin/promo-codes', label: t('nav.promoCodes'), icon: 'i-lucide-badge-percent', hideInSimpleMode: true },
    { path: '/admin/festival', label: t('festival.nav.admin'), icon: 'i-kubai-gift', hideInSimpleMode: true },
    { path: '/admin/reward-activities', label: t('rewards.adminTitle'), icon: 'i-kubai-sparkles', hideInSimpleMode: true },
    {
      path: '/admin/affiliates',
      label: t('nav.affiliateManagement'),
      icon: 'i-kubai-user-plus',
      hideInSimpleMode: true,
      expandOnly: true,
      featureFlag: flagAffiliate,
      children: [
        { path: '/admin/affiliates/invites', label: t('nav.affiliateInviteRecords'), icon: 'i-kubai-user-plus' },
        { path: '/admin/affiliates/rebates', label: t('nav.affiliateRebateRecords'), icon: 'i-lucide-coins' },
        { path: '/admin/affiliates/transfers', label: t('nav.affiliateTransferRecords'), icon: 'i-kubai-arrow-left-right' },
      ],
    },
    { path: '/admin/announcements', label: t('operations.notifications'), icon: 'i-kubai-bell' },
    { path: '/admin/email-broadcasts', label: t('nav.emailBroadcasts'), icon: 'i-kubai-mail' },
    { path: '/admin/tickets', label: t('nav.ticketManagement'), icon: 'i-kubai-lifebuoy' },
    { path: '/admin/docs', label: t('docs.adminTitle'), icon: 'i-kubai-book', hideInSimpleMode: true },
    { path: '/admin/blog', label: t('blog.adminTitle'), icon: 'i-lucide-newspaper', hideInSimpleMode: true },
  ]

  const systemBaseItems: NavItem[] = [
    { path: '/admin/usage', label: t('nav.usage'), icon: 'i-kubai-file-text' },
    {
      path: '/admin/security-audit',
      label: t('nav.securityAudit'),
      icon: 'i-lucide-shield-check',
      expandOnly: true,
      featureFlag: flagRiskControl,
      children: [
        { path: '/admin/risk-control', label: t('nav.contentModeration'), icon: 'i-lucide-shield-alert' },
        { path: '/admin/prompt-audit', label: t('nav.promptAudit'), icon: 'i-lucide-file-search' },
      ],
    },
    { path: '/admin/audit-logs', label: t('nav.auditLogs'), icon: 'i-kubai-history', hideInSimpleMode: true },
    { path: '/admin/plugins', label: t('nav.plugins'), icon: 'i-lucide-puzzle', featureFlag: flagPluginManagement },
  ]

  const visibleSystem = applyFeatureFlags(systemBaseItems)
  let systemItems: NavItem[]

  if (authStore.isSimpleMode) {
    const filtered = visibleSystem.filter((item) => !item.hideInSimpleMode)
    if (flagChannelMonitor() !== false) filtered.push(monitor)
    filtered.push({ path: '/keys', label: t('nav.apiKeys'), icon: 'i-kubai-key' })
    filtered.push(...applyFeatureFlags(channelNavItems()))
    if (flagMCP() !== false) filtered.push({ path: '/settings/mcp', label: t('mcp.title'), localIcon: 'mcp' })
    filtered.push({ path: '/admin/settings', label: t('nav.settings'), icon: 'i-kubai-settings' })
    for (const cm of customMenuItemsForAdmin.value) {
      filtered.push({ path: `/custom/${cm.id}`, label: cm.label, icon: 'i-kubai-file-text', iconSvg: cm.icon_svg?.trim() || undefined })
    }
    systemItems = filtered
  } else {
    visibleSystem.push({ path: '/admin/settings', label: t('nav.settings'), icon: 'i-kubai-settings' })
    for (const cm of customMenuItemsForAdmin.value) {
      visibleSystem.push({ path: `/custom/${cm.id}`, label: cm.label, icon: 'i-kubai-file-text', iconSvg: cm.icon_svg?.trim() || undefined })
    }
    if (personalNavItems.value.length > 0) {
      visibleSystem.push({
        path: '#admin-personal',
        label: t('nav.myAccount'),
        icon: 'i-kubai-user',
        expandOnly: true,
        children: personalNavItems.value,
      })
    }
    systemItems = visibleSystem
  }

  const sections: NavSection[] = [
    { key: 'overview', title: t('nav.sections.overview'), items: finalizeNav(overviewItems) },
    { key: 'resources', title: t('nav.sections.resources'), items: finalizeNav(resourcesItems) },
    { key: 'operations', title: t('nav.sections.operations'), items: finalizeNav(operationsItems) },
    { key: 'system', title: t('nav.sections.system'), items: systemItems },
  ]

  return flattenSections(sections)
})

const mainNavItems = computed((): NavItem[] => {
  if (isAdmin.value) return adminNavItems.value
  return appStore.backendModeEnabled ? [] : userNavItems.value
})

function isActive(path: string): boolean {
  return route.path === path || route.path.startsWith(path + '/')
}

function isGroupActive(item: NavItem): boolean {
  if (!item.children) return false
  return item.children.some((child) => !child.section && (child.active ?? isActive(child.path)))
}

function isGroupExpanded(item: NavItem): boolean {
  const override = groupExpandOverrides.value.get(item.path)
  if (override !== undefined) return override
  return isGroupActive(item)
}

const expandedGroups = computed<string[]>({
  get: () =>
    mainNavItems.value
      .filter((item) => item.children?.length && isGroupExpanded(item))
      .map((item) => item.path),
  set: (open) => {
    for (const item of mainNavItems.value) {
      if (!item.children?.length) continue
      const wasOpen = isGroupExpanded(item)
      const isOpen = open.includes(item.path)
      if (wasOpen !== isOpen) {
        groupExpandOverrides.value.set(item.path, isOpen)
      }
    }
  },
})

function tourAttrs(path: string): Record<string, string> {
  if (path === '/admin/accounts') return { id: 'sidebar-channel-manage' }
  if (path === '/admin/groups') return { id: 'sidebar-group-manage' }
  if (path === '/admin/redeem') return { id: 'sidebar-wallet' }
  if (path === '/keys') return { 'data-tour': 'sidebar-my-keys' }
  return {}
}

function toMenuItems(items: NavItem[], collapsed: boolean): NavigationMenuItem[] {
  return items
    .filter((item) => !(collapsed && item.section))
    .map((item): NavigationMenuItem => {
      if (item.section) {
        return { type: 'label', label: item.label, value: item.path, class: 'sidebar-section-label' }
      }
      if (item.children?.length) {
        const active = isGroupActive(item)
        const hidden = collapsed || !isGroupExpanded(item)
        return {
          label: item.label,
          icon: item.icon,
          type: 'trigger',
          value: item.path,
          'aria-label': item.label,
          active: active && hidden,
          children: item.children.map((child): NavigationMenuItem =>
            child.section
              ? { type: 'label', label: child.label, value: child.path, class: 'sidebar-child-section' }
              : {
                  label: child.label,
                  icon: child.iconSvg || child.localIcon ? undefined : child.icon,
                  localIcon: child.localIcon,
                  iconSvg: child.iconSvg,
                  to: child.path,
                  value: child.path,
                  active: child.active ?? isActive(child.path),
                  ...tourAttrs(child.path),
                  onSelect: () => handleMenuItemClick(child.path),
                }
          ),
        }
      }
      return {
        label: item.label,
        icon: item.iconSvg || item.localIcon ? undefined : item.icon,
        localIcon: item.localIcon,
        iconSvg: item.iconSvg,
        to: item.path,
        value: item.path,
        active: item.active ?? isActive(item.path),
        'aria-label': item.label,
        ...tourAttrs(item.path),
        onSelect: () => handleMenuItemClick(item.path),
      }
    })
}

const expandedMenuItems = computed<NavigationMenuItem[]>(() => toMenuItems(mainNavItems.value, false))
const collapsedMenuItems = computed<NavigationMenuItem[]>(() => toMenuItems(mainNavItems.value, true))

interface FlyoutRow {
  key: string
  label: string
  path: string
  icon?: string
  localIcon?: 'mcp'
  iconSvg?: string
  section: boolean
  active: boolean
}

function flyoutRows(item: NavigationMenuItem): FlyoutRow[] {
  return (item.children ?? []).map((child, index) => ({
    key: String(child.value ?? index),
    label: String(child.label ?? ''),
    path: typeof child.to === 'string' ? child.to : '',
    icon: typeof child.icon === 'string' ? child.icon : undefined,
    localIcon: child.localIcon === 'mcp' ? 'mcp' : undefined,
    iconSvg: typeof child.iconSvg === 'string' ? child.iconSvg : undefined,
    section: child.type === 'label',
    active: !!child.active,
  }))
}

function onFlyoutSelect(path: string, close?: () => void) {
  close?.()
  handleMenuItemClick(path)
}

const secondaryNavItems = computed((): NavigationMenuItem[] => {
  const items: NavigationMenuItem[] = []
  if (authStore.user && modelPlazaEnabled.value) {
    items.push({
      label: t('nav.modelPlaza'),
      icon: 'i-kubai-grid',
      to: { path: '/model-plaza', query: { embedded: '1' } },
      active: route.path === '/model-plaza',
      onSelect: closeMobile,
      'aria-label': t('nav.modelPlaza'),
    })
  }
  if (docUrl.value) {
    items.push({
      label: t('nav.docs'),
      icon: 'i-kubai-book',
      to: docUrl.value,
      target: '_blank' as const,
      rel: 'noopener noreferrer',
      'aria-label': t('nav.docs'),
    })
  } else {
    items.push({
      label: t('nav.docs'),
      icon: 'i-kubai-book',
      to: '/docs',
      active: isActive('/docs'),
      onSelect: closeMobile,
      'aria-label': t('nav.docs'),
    })
  }
  return items
})

function closeMobile() {
  appStore.setMobileOpen(false)
}

function handleMenuItemPrefetch(itemPath: string) {
  if (!itemPath || itemPath.startsWith('#')) return
  prefetchPath(itemPath, router)
}

function handleMenuItemClick(itemPath: string) {
  closeMobile()
  handleMenuItemPrefetch(itemPath)

  const pathToSelector: Record<string, string> = {
    '/admin/groups': '#sidebar-group-manage',
    '/admin/accounts': '#sidebar-channel-manage',
    '/keys': '[data-tour="sidebar-my-keys"]',
  }
  const selector = pathToSelector[itemPath]
  if (selector && onboardingStore.isCurrentStep?.(selector)) {
    onboardingStore.nextStep(500)
  }
}

watch(
  isAdmin,
  (v) => {
    if (v) {
      adminSettingsStore.fetch()
    }
  },
  { immediate: true }
)

watch(
  [() => authStore.user?.id ?? null, showSidebarBalanceCard],
  ([userId, visible]) => {
    if (visible && userId) {
      void refreshTodaySpend(userId)
    }
  },
  { immediate: true }
)

function isEditableEventTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false
  const tag = target.tagName
  return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || target.isContentEditable
}

function handleSidebarShortcut(event: KeyboardEvent) {
  if (!(event.metaKey || event.ctrlKey) || event.altKey || event.shiftKey) return
  const isBackslash = event.key === '\\' || event.code === 'Backslash'
  const isLegacyB = event.key.toLowerCase() === 'b'
  if (!isBackslash && !isLegacyB) return
  if (isEditableEventTarget(event.target)) return
  event.preventDefault()
  sidebarCollapsed.value = !sidebarCollapsed.value
}

function revealActiveLink(nav: HTMLElement | null) {
  const link = nav?.querySelector<HTMLElement>('[aria-current="page"]')
  if (!nav || !link) return
  const top = link.getBoundingClientRect().top - nav.getBoundingClientRect().top
  if (top + link.offsetHeight > nav.clientHeight) nav.scrollTop += top - nav.clientHeight / 2
}

watch(sidebarNavRef, (nav) => {
  if (nav?.closest('[role="dialog"]')) void nextTick(() => revealActiveLink(nav))
})

onMounted(() => {
  if (typeof window !== 'undefined') {
    window.addEventListener('keydown', handleSidebarShortcut)
  }
  void import('@/api/festival')
    .then(({ getFestival }) => getFestival())
    .then((data) => {
      if (data && Date.parse(data.now) < Date.parse(data.config.ends_at)) {
        festivalSummary.value = {
          title: data.config.title,
          state: data.config.paused
            ? 'paused'
            : Date.parse(data.now) < Date.parse(data.config.starts_at)
              ? 'warmup'
              : 'limited',
        }
      }
    })
    .catch(() => {
      /* optional campaign */
    })
  void refreshBatchImageAccess()
  if (isAdmin.value) {
    adminSettingsStore.fetch()
  }
  if (appStore.sidebarScrollTop > 0 && sidebarNavRef.value) {
    void nextTick(() => {
      if (sidebarNavRef.value) {
        sidebarNavRef.value.scrollTop = appStore.sidebarScrollTop
      }
    })
  } else {
    void nextTick(() => revealActiveLink(sidebarNavRef.value))
  }
})

onBeforeUnmount(() => {
  if (typeof window !== 'undefined') {
    window.removeEventListener('keydown', handleSidebarShortcut)
  }
  if (sidebarNavRef.value) {
    appStore.sidebarScrollTop = sidebarNavRef.value.scrollTop
  }
})
</script>

<style>
/* Neutralize temporary Phase 2-3 @layer arco .console-sidebar rules with kedaya's semantic rail tokens. */
.console-sidebar {
  background-color: var(--app-sidebar-bg);
  color: var(--ui-text);
  border-color: var(--ui-border);
}

.console-sidebar .sidebar-brand-title {
  color: var(--ui-text-highlighted);
  font-weight: 600;
}

.console-sidebar .sidebar-footer {
  border-top-color: var(--ui-border);
}

/* Brand lockup in the sidebar header: stacked site title + quiet version metadata,
   keeping overflow visible so the VersionBadge dropdown never clips. */
.sidebar-brand {
  display: flex;
  min-width: 0;
  flex: 1 1 auto;
  align-items: center;
}

.sidebar-brand--collapsed {
  justify-content: center;
}

.sidebar-brand-meta {
  display: flex;
  min-width: 0;
  flex: 1 1 auto;
  flex-direction: column;
  align-items: flex-start;
  gap: 3px;
}

.sidebar-brand-link {
  display: inline-flex;
  min-width: 0;
  max-width: 100%;
  align-items: center;
  border-radius: calc(var(--ui-radius) * 1.5);
  color: var(--ui-text-highlighted);
  transition: transform 140ms var(--ease-out, cubic-bezier(0.23, 1, 0.32, 1)), background-color 150ms ease, color 150ms ease;
}

.sidebar-brand-link:active {
  transform: scale(0.96);
}

.sidebar-brand-link:focus-visible {
  outline: 2px solid var(--ui-border-inverted);
  outline-offset: 2px;
}

.sidebar-brand-title-link {
  border-radius: 4px;
}

.sidebar-brand-title-link:focus-visible {
  outline-offset: 1px;
}

.sidebar-brand-home-link {
  justify-content: center;
  width: 32px;
  height: 32px;
  flex: 0 0 32px;
  color: var(--ui-text-muted);
}

@media (hover: hover) and (pointer: fine) {
  .sidebar-brand-title-link:hover {
    color: var(--ui-text);
  }

  .sidebar-brand-home-link:hover {
    background: color-mix(in oklab, var(--ui-bg-elevated) 70%, transparent);
    color: var(--ui-text-highlighted);
  }
}

.sidebar-brand-title {
  display: block;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 14px;
  line-height: 18px;
  font-weight: 600;
  letter-spacing: -0.015em;
}

.sidebar-version {
  max-width: 100%;
  min-width: 0;
}

.sidebar-version > button {
  gap: 4px;
  max-width: 100%;
  padding: 0 5px;
  border-radius: var(--ui-radius);
  font-size: 11px;
  line-height: 16px;
}

html:not(.dark) .sidebar-version > button:not([class*='bg-amber']) {
  background: var(--ui-bg-elevated);
  color: var(--ui-text-muted);
}

.sidebar-balance-wrap {
  padding-top: 2px;
}

.console-sidebar .sidebar-nav,
.console-sidebar-drawer .sidebar-nav {
  display: flex;
  flex-direction: column;
  min-height: 0;
  flex: 1 1 auto;
  margin-inline: -16px;
  padding: 0 16px 12px;
  overflow-y: auto;
  overscroll-behavior: contain;
}

/* Section headers read as quiet labels, never as links. */
.sidebar-section-label {
  padding-top: 14px;
  color: var(--ui-text-muted);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.04em;
}

.sidebar-nav [data-slot='list'] > [data-slot='item']:first-child .sidebar-section-label {
  padding-top: 6px;
}

.sidebar-child-section,
.sidebar-flyout-section {
  padding-top: 10px;
  padding-bottom: 2px;
  color: var(--ui-text-dimmed);
  font-size: 11px;
  font-weight: 500;
  letter-spacing: 0.02em;
  pointer-events: none;
}

.sidebar-nav [data-slot='childList'] > [data-slot='childItem']:first-child .sidebar-child-section {
  padding-top: 4px;
}

/* Custom SVG icon in sidebar: constrain size without overriding uploaded SVG colors */
.sidebar-svg-icon {
  color: currentColor;
  display: block;
}

.sidebar-svg-icon > svg {
  display: block;
  width: 100%;
  height: 100%;
}

.sidebar-secondary {
  display: flex;
  flex-direction: column;
  flex-shrink: 0;
  gap: 4px;
  margin-top: auto;
  border-top: 1px solid color-mix(in oklab, var(--ui-border) 75%, transparent);
  padding-top: 8px;
}

.sidebar-subscriptions {
  position: relative;
}

.sidebar-subscriptions > div > button {
  display: flex;
  width: 100%;
  min-height: 32px;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  padding: 6px 10px;
  border-radius: calc(var(--ui-radius) * 1.5);
  background: transparent;
  color: var(--ui-text-muted);
}

@media (hover: hover) and (pointer: fine) {
  .sidebar-subscriptions > div > button:hover {
    background: color-mix(in oklab, var(--ui-bg-elevated) 50%, transparent);
    color: var(--ui-text-highlighted);
  }
}

.sidebar-subscriptions > div > button > svg {
  width: 20px;
  height: 20px;
  color: var(--ui-text-dimmed);
}

.sidebar-subscriptions > div > button span {
  color: var(--ui-text-muted);
}

.sidebar-subscriptions-label {
  position: absolute;
  top: 50%;
  left: 36px;
  translate: 0 -50%;
  overflow: hidden;
  max-width: calc(100% - 96px);
  text-overflow: ellipsis;
  white-space: nowrap;
  pointer-events: none;
  color: var(--ui-text-muted);
  font-size: 14px;
  font-weight: 500;
}

.sidebar-subscriptions > div > div {
  top: auto;
  right: auto;
  bottom: 100%;
  left: 0;
  margin: 0 0 8px;
}

.sidebar-subscriptions--collapsed > div > button {
  justify-content: center;
  padding-inline: 6px;
}

.sidebar-subscriptions--collapsed > div > button > div {
  display: none;
}

.sidebar-subscriptions--collapsed > div > div {
  bottom: 0;
  left: 100%;
  margin: 0 0 0 10px;
}

.console-flyout-list {
  max-height: min(70dvh, 560px);
  overflow-y: auto;
}

/* Pin expanded desktop rail to 16rem (256px) and let collapse alone shrink to 4rem (64px). */
@media (min-width: 1024px) {
  .console-sidebar:not([data-collapsed='true']) {
    width: 16rem;
  }
}

/* Nav density & three-step depth hierarchy (mirrored onto teleported .console-sidebar-drawer). */
.console-sidebar:not([data-collapsed='true']) [data-slot='link'],
.console-sidebar-drawer [data-slot='link'] {
  min-height: 2.5rem;
  gap: 0.75rem;
  padding: 0.5rem 0.75rem;
  border-radius: 0.625rem;
  font-size: 0.875rem;
  font-weight: 500;
  transition: background-color 140ms cubic-bezier(0.23, 1, 0.32, 1), color 140ms cubic-bezier(0.23, 1, 0.32, 1), box-shadow 140ms cubic-bezier(0.23, 1, 0.32, 1), transform 120ms cubic-bezier(0.23, 1, 0.32, 1);
}

.console-sidebar [data-slot='link']:active,
.console-sidebar [data-slot='childLink']:active,
.console-sidebar-drawer [data-slot='link']:active,
.console-sidebar-drawer [data-slot='childLink']:active {
  transform: scale(0.985);
}

@media (hover: hover) and (pointer: fine) {
  html:not(.dark) .console-sidebar [data-slot='link']:not([aria-current='page']):not([data-active]):hover,
  html:not(.dark) .console-sidebar [data-slot='childLink']:not([aria-current='page']):not([data-active]):hover,
  html:not(.dark) .console-sidebar-drawer [data-slot='link']:not([aria-current='page']):not([data-active]):hover,
  html:not(.dark) .console-sidebar-drawer [data-slot='childLink']:not([aria-current='page']):not([data-active]):hover {
    background-color: var(--signal-nav-hover, color-mix(in oklab, var(--ui-color-neutral-200) 70%, transparent)) !important;
    color: var(--ui-text-highlighted);
  }

  html.dark .console-sidebar [data-slot='link']:not([aria-current='page']):not([data-active]):hover,
  html.dark .console-sidebar [data-slot='childLink']:not([aria-current='page']):not([data-active]):hover,
  html.dark .console-sidebar-drawer [data-slot='link']:not([aria-current='page']):not([data-active]):hover,
  html.dark .console-sidebar-drawer [data-slot='childLink']:not([aria-current='page']):not([data-active]):hover {
    background-color: var(--signal-nav-hover, #17171a) !important;
    color: var(--ui-text-highlighted);
  }

  .console-sidebar [data-slot='link']:not([aria-current='page']):not([data-active]):hover::before,
  .console-sidebar [data-slot='childLink']:not([aria-current='page']):not([data-active]):hover::before,
  .console-sidebar-drawer [data-slot='link']:not([aria-current='page']):not([data-active]):hover::before,
  .console-sidebar-drawer [data-slot='childLink']:not([aria-current='page']):not([data-active]):hover::before {
    background-color: transparent !important;
  }
}

/* Top depth layer (Light): lifted white capsule + hairline border + subtle shadow + 3px primary bar. */
html:not(.dark) .console-sidebar [data-slot='link'][aria-current='page'],
html:not(.dark) .console-sidebar [data-slot='link'][data-active],
html:not(.dark) .console-sidebar-drawer [data-slot='link'][aria-current='page'],
html:not(.dark) .console-sidebar-drawer [data-slot='link'][data-active] {
  position: relative;
  background-color: var(--signal-nav-active, #ffffff) !important;
  color: var(--signal-nav-active-text, var(--ui-text-highlighted)) !important;
  font-weight: 600;
  box-shadow:
    0 1px 3px rgb(15 23 42 / 0.08),
    0 1px 1px rgb(15 23 42 / 0.04),
    0 0 0 1px color-mix(in oklab, var(--ui-border-accented) 90%, transparent);
}

html:not(.dark) .console-sidebar:not([data-collapsed='true']) [data-slot='link'][aria-current='page']::after,
html:not(.dark) .console-sidebar:not([data-collapsed='true']) [data-slot='link'][data-active]::after,
html:not(.dark) .console-sidebar-drawer [data-slot='link'][aria-current='page']::after,
html:not(.dark) .console-sidebar-drawer [data-slot='link'][data-active]::after {
  content: '';
  position: absolute;
  left: 0;
  top: 50%;
  width: 3px;
  height: 18px;
  transform: translateY(-50%);
  border-radius: 0 9999px 9999px 0;
  corner-shape: round;
  background-color: var(--ui-primary);
  pointer-events: none;
}

/* Top depth layer (Dark): matte-carbon #1e1e21 raised capsule + subtle top hairline rim. */
html.dark .console-sidebar [data-slot='link'][aria-current='page'],
html.dark .console-sidebar [data-slot='link'][data-active],
html.dark .console-sidebar-drawer [data-slot='link'][aria-current='page'],
html.dark .console-sidebar-drawer [data-slot='link'][data-active] {
  background-color: var(--signal-nav-active, var(--ui-bg-elevated)) !important;
  color: var(--signal-nav-active-text, var(--ui-text-highlighted)) !important;
  font-weight: 600;
  box-shadow: inset 0 1px 0 rgb(255 255 255 / 0.055), inset 0 0 0 1px rgb(255 255 255 / 0.05);
}

.console-sidebar [data-slot='link'][aria-current='page']::before,
.console-sidebar [data-slot='link'][data-active]::before,
.console-sidebar-drawer [data-slot='link'][aria-current='page']::before,
.console-sidebar-drawer [data-slot='link'][data-active]::before {
  background-color: transparent !important;
}

html:not(.dark) .console-sidebar [data-slot='link'][aria-current='page'] [data-slot='linkLeadingIcon'],
html:not(.dark) .console-sidebar [data-slot='link'][data-active] [data-slot='linkLeadingIcon'],
html:not(.dark) .console-sidebar-drawer [data-slot='link'][aria-current='page'] [data-slot='linkLeadingIcon'],
html:not(.dark) .console-sidebar-drawer [data-slot='link'][data-active] [data-slot='linkLeadingIcon'],
html:not(.dark) .console-sidebar [data-slot='childLink'][aria-current='page'] [data-slot='childLinkIcon'],
html:not(.dark) .console-sidebar [data-slot='childLink'][data-active] [data-slot='childLinkIcon'],
html:not(.dark) .console-sidebar-drawer [data-slot='childLink'][aria-current='page'] [data-slot='childLinkIcon'],
html:not(.dark) .console-sidebar-drawer [data-slot='childLink'][data-active] [data-slot='childLinkIcon'] {
  color: var(--ui-primary) !important;
}

html.dark .console-sidebar [data-slot='link'][aria-current='page'] [data-slot='linkLeadingIcon'],
html.dark .console-sidebar [data-slot='link'][data-active] [data-slot='linkLeadingIcon'],
html.dark .console-sidebar-drawer [data-slot='link'][aria-current='page'] [data-slot='linkLeadingIcon'],
html.dark .console-sidebar-drawer [data-slot='link'][data-active] [data-slot='linkLeadingIcon'],
html.dark .console-sidebar [data-slot='childLink'][aria-current='page'] [data-slot='childLinkIcon'],
html.dark .console-sidebar [data-slot='childLink'][data-active] [data-slot='childLinkIcon'],
html.dark .console-sidebar-drawer [data-slot='childLink'][aria-current='page'] [data-slot='childLinkIcon'],
html.dark .console-sidebar-drawer [data-slot='childLink'][data-active] [data-slot='childLinkIcon'] {
  color: var(--ui-text-highlighted) !important;
}

html:not(.dark) .console-sidebar [data-slot='childLink'][aria-current='page'],
html:not(.dark) .console-sidebar [data-slot='childLink'][data-active],
html:not(.dark) .console-sidebar-drawer [data-slot='childLink'][aria-current='page'],
html:not(.dark) .console-sidebar-drawer [data-slot='childLink'][data-active] {
  background-color: var(--signal-nav-active, #ffffff) !important;
  color: var(--signal-nav-active-text, var(--ui-text-highlighted)) !important;
  font-weight: 600;
  box-shadow:
    0 1px 3px rgb(15 23 42 / 0.08),
    0 0 0 1px color-mix(in oklab, var(--ui-border-accented) 90%, transparent);
}

html.dark .console-sidebar [data-slot='childLink'][aria-current='page'],
html.dark .console-sidebar [data-slot='childLink'][data-active],
html.dark .console-sidebar-drawer [data-slot='childLink'][aria-current='page'],
html.dark .console-sidebar-drawer [data-slot='childLink'][data-active] {
  background-color: var(--signal-nav-active, var(--ui-bg-elevated)) !important;
  color: var(--signal-nav-active-text, var(--ui-text-highlighted)) !important;
  font-weight: 600;
  box-shadow: inset 0 1px 0 rgb(255 255 255 / 0.055), inset 0 0 0 1px rgb(255 255 255 / 0.05);
}

.console-sidebar:not([data-collapsed='true']) [data-slot='childLink'],
.console-sidebar-drawer [data-slot='childLink'] {
  gap: 0.5rem;
  padding: 0.45rem 0.75rem;
  border-radius: 0.5rem;
  font-size: 0.875rem;
}

.console-sidebar:not([data-collapsed='true']) [data-slot='childList'] [data-slot='link'],
.console-sidebar-drawer [data-slot='childList'] [data-slot='link'] {
  min-height: 2.25rem;
  gap: 0.625rem;
  padding: 0.375rem 0.625rem;
  font-size: 0.8125rem;
}

.console-sidebar:not([data-collapsed='true']) [data-slot='childList'] [data-slot='linkLeadingIcon'],
.console-sidebar-drawer [data-slot='childList'] [data-slot='linkLeadingIcon'] {
  width: 1rem;
  height: 1rem;
}

@media (pointer: coarse) {
  .console-sidebar [data-slot='link'],
  .console-sidebar [data-slot='childLink'],
  .console-sidebar:not([data-collapsed='true']) [data-slot='childList'] [data-slot='link'],
  .console-sidebar-drawer [data-slot='link'],
  .console-sidebar-drawer [data-slot='childLink'],
  .console-sidebar-drawer [data-slot='childList'] [data-slot='link'] {
    min-height: 2.75rem;
  }
}

.console-sidebar [data-slot='label'],
.console-sidebar-drawer [data-slot='label'] {
  padding-inline: 0.75rem;
}

.console-sidebar-drawer {
  background-color: var(--app-sidebar-bg);
  padding-top: env(safe-area-inset-top, 0px);
  padding-bottom: env(safe-area-inset-bottom, 0px);
  padding-left: env(safe-area-inset-left, 0px);
}

.console-sidebar-drawer [data-slot='body'] {
  overflow-y: auto;
  overscroll-behavior: contain;
}

.console-sidebar-drawer .sidebar-nav {
  flex: 0 0 auto;
  overflow-y: visible;
}

.console-sidebar-drawer .sidebar-secondary {
  flex-shrink: 0;
  margin-top: auto;
}

@media (pointer: coarse), (max-width: 639px) {
  .console-sidebar-drawer [data-slot='body'] :is(a, button) {
    min-height: 44px;
  }

  .console-sidebar-drawer [data-slot='header'] button {
    min-width: 44px;
    min-height: 44px;
  }
}
</style>

<template>
  <!-- UDashboardSearch: opened by the sidebar's UDashboardSearchButton or Ctrl/⌘ K. -->
  <UDashboardSearch
    v-model:open="open"
    v-model:search-term="query"
    :groups="groups"
    :color-mode="false"
    :preserve-group-order="true"
    :fuse="{ resultLimit: 100 }"
    :title="t('common.search')"
    :content="{ onCloseAutoFocus: restorePageSearch }"
    :placeholder="t('commandPalette.placeholder')"
    :ui="{
      modal: 'console-palette rounded-2xl max-sm:top-4 max-sm:translate-y-0 max-sm:max-h-[calc(100dvh-2rem)] max-sm:w-[calc(100vw-2rem)] sm:max-w-2xl sm:h-[32rem]',
      root: 'flex-1',
      input: '[&>input]:max-sm:pe-28',
      content: 'flex-1 pb-[max(0.5rem,env(safe-area-inset-bottom))]',
      group: 'p-2',
      label: 'px-2 py-2 text-muted font-medium',
      item: 'min-h-11 sm:min-h-10 items-center gap-3 px-2.5 before:rounded-lg',
      itemLabelSuffix: 'text-xs text-primary',
      itemTrailingHighlightedIcon: 'text-primary',
      empty: 'my-auto',
    }"
  >
    <template #close>
      <div ref="searchControls" class="flex items-center gap-1">
        <UButton
          v-if="query"
          color="neutral"
          variant="ghost"
          icon="i-kubai-circle-x"
          class="size-11 sm:size-9 justify-center rounded-lg"
          :aria-label="t('commandPalette.clearSearch')"
          data-test="palette-clear-input"
          @click="clearQuery"
        />
        <UButton
          color="neutral"
          variant="ghost"
          icon="i-kubai-x"
          class="size-11 sm:size-9 justify-center rounded-lg"
          :aria-label="t('common.close')"
          data-test="palette-close"
          @click="open = false"
        />
      </div>
    </template>
    <template #item-leading="{ item, ui }">
      <Icon
        v-if="item.localIcon === 'mcp'"
        name="mcp"
        size="sm"
        data-slot="itemLeadingIcon"
        :class="ui.itemLeadingIcon({ active: item.active })"
      />
      <UIcon
        v-else-if="item.icon"
        :name="item.icon"
        data-slot="itemLeadingIcon"
        :class="ui.itemLeadingIcon({ active: item.active })"
      />
    </template>
    <template #empty>
      <div class="flex flex-col items-center gap-2 px-4 py-8 text-center" data-testid="command-palette-empty">
        <UIcon name="i-lucide-search-x" class="size-6 text-dimmed" aria-hidden="true" />
        <p class="max-w-full text-sm font-medium text-default [overflow-wrap:anywhere]">
          {{ uiT('commandPalette.noMatch', { searchTerm: query }) }}
        </p>
        <p class="text-xs text-muted text-pretty">
          {{ t('commandPalette.emptyHint') }}
        </p>
        <UButton
          v-if="query"
          type="button"
          color="neutral"
          variant="outline"
          class="mt-1 h-10 rounded-xl px-4"
          data-testid="command-palette-clear"
          @click="clearQuery"
        >
          {{ t('commandPalette.clearSearch') }}
        </UButton>
      </div>
    </template>
    <template #footer>
      <div
        class="hidden flex-wrap items-center justify-between gap-x-3 gap-y-2 bg-muted/50 px-4 py-3 text-xs text-muted sm:flex"
        data-testid="command-palette-footer"
      >
        <div class="flex flex-wrap items-center gap-3">
          <span class="inline-flex items-center gap-1">
            <UKbd value="↑" size="sm" />
            <UKbd value="↓" size="sm" />
            <span>{{ t('commandPalette.shortcuts.navigate') }}</span>
          </span>
          <span class="inline-flex items-center gap-1">
            <UKbd value="enter" size="sm" />
            <span>{{ t('commandPalette.shortcuts.select') }}</span>
          </span>
          <span class="inline-flex items-center gap-1">
            <UKbd value="escape" size="sm" />
            <span>{{ t('commandPalette.shortcuts.close') }}</span>
          </span>
        </div>
        <div class="hidden flex-wrap items-center gap-3 sm:flex">
          <span class="inline-flex items-center gap-1">
            <UKbd value="meta" size="sm" />
            <UKbd value="K" size="sm" />
            <span>{{ t('commandPalette.shortcuts.palette') }}</span>
          </span>
          <span class="inline-flex items-center gap-1">
            <UKbd value="D" size="sm" />
            <span>{{ t('commandPalette.shortcuts.theme') }}</span>
          </span>
          <span v-if="hasPageSearchInput" class="inline-flex items-center gap-1">
            <UKbd value="/" size="sm" />
            <span>{{ t('commandPalette.shortcuts.pageSearch') }}</span>
          </span>
        </div>
      </div>
    </template>
  </UDashboardSearch>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import type { CommandPaletteGroup, CommandPaletteItem } from '@nuxt/ui'
import { useLocale } from '@nuxt/ui/composables/useLocale'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import { useAdminSettingsStore } from '@/stores/adminSettings'
import { useThemeStore } from '@/stores/theme'
import { useBatchImageAccess } from '@/composables/useBatchImageAccess'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { resolveSiteBillingMode } from '@/utils/siteBillingMode'
import { THEME_MODE_OPTIONS, useSiteColorMode, type ThemeMode } from '@/composables/useSiteTheme'
import Icon from '@/components/icons/Icon.vue'

const { t } = useI18n()
const { t: uiT } = useLocale()
const router = useRouter()
const auth = useAuthStore()
const app = useAppStore()
const adminSettings = useAdminSettingsStore()
const themeStore = useThemeStore()
const { canUseBatchImage } = useBatchImageAccess()
const colorMode = useSiteColorMode()

const open = ref(false)
const query = ref('')
const searchControls = ref<HTMLElement | null>(null)
const hasPageSearchInput = ref(false)

// Keep legacy themeStore.commandMenuOpen synchronized with UDashboardSearch.
watch(
  () => themeStore.commandMenuOpen,
  (val) => {
    if (open.value !== val) open.value = val
  }
)
watch(open, (val) => {
  if (themeStore.commandMenuOpen !== val) themeStore.setCommandMenuOpen(val)
  if (val) {
    query.value = ''
    hasPageSearchInput.value = findPageSearchInput() !== null
  }
})

function clearQuery() {
  query.value = ''
  searchControls.value?.closest('[data-slot="input"]')?.querySelector('input')?.focus()
}

interface Destination {
  path: string
  label: string
  icon?: string
  localIcon?: 'mcp'
  group: 'admin' | 'personal'
  keywords?: string[]
}

const purchaseLabel = computed(() => {
  switch (resolveSiteBillingMode(app.cachedPublicSettings)) {
    case 'recharge_only':
      return t('nav.recharge')
    case 'subscription_only':
      return t('nav.subscribe')
    default:
      return t('nav.buySubscription')
  }
})

const destinations = computed((): Destination[] => {
  const personal: Destination[] = [
    { path: '/dashboard', label: t('nav.dashboard'), icon: 'i-lucide-layout-dashboard', group: 'personal', keywords: ['dashboard', 'home', '仪表盘'] },
    { path: '/keys', label: t('nav.apiKeys'), icon: 'i-kubai-key', group: 'personal', keywords: ['api key', 'apikey', '密钥', '令牌'] },
    { path: '/playground', label: t('nav.playground'), icon: 'i-kubai-terminal', group: 'personal', keywords: ['playground', 'chat', 'test', '演练场', '测试'] },
    { path: '/teams', label: t('nav.teams'), icon: 'i-kubai-users', group: 'personal', keywords: ['team', 'teams', 'workspace', '团队', '协作'] },
    ...(!auth.isSimpleMode ? [{ path: '/usage', label: t('nav.usage'), icon: 'i-kubai-chart-column-increasing', group: 'personal' as const, keywords: ['usage', 'logs', 'tokens', '用量', '使用记录'] }] : []),
    ...(!auth.isSimpleMode && canUseBatchImage.value ? [{ path: '/batch-image', label: t('nav.batchImage'), icon: 'i-lucide-image', group: 'personal' as const, keywords: ['batch', 'image', '批量生图'] }] : []),
    ...(isFeatureFlagEnabled(FeatureFlags.availableChannels) ? [{ path: '/available-channels', label: t('nav.availableChannels'), icon: 'i-lucide-radio', group: 'personal' as const, keywords: ['channels', '可用渠道'] }] : []),
    ...(isFeatureFlagEnabled(FeatureFlags.channelMonitor) ? [{ path: '/monitor', label: t('nav.channelStatus'), icon: 'i-lucide-signal', group: 'personal' as const, keywords: ['monitor', 'status', '渠道状态'] }] : []),
    { path: '/notifications', label: t('operations.notifications'), icon: 'i-kubai-bell', group: 'personal', keywords: ['notifications', 'announcements', '通知', '公告'] },
    { path: '/tickets', label: t('nav.supportTickets'), icon: 'i-kubai-lifebuoy', group: 'personal', keywords: ['ticket', 'support', '工单'] },
    ...(!auth.isSimpleMode && isFeatureFlagEnabled(FeatureFlags.subscription) ? [{ path: '/subscriptions', label: t('nav.mySubscriptions'), icon: 'i-kubai-credit-card', group: 'personal' as const, keywords: ['subscriptions', '我的订阅'] }] : []),
    ...(!auth.isSimpleMode && isFeatureFlagEnabled(FeatureFlags.payment) ? [
      { path: '/purchase', label: purchaseLabel.value, icon: 'i-kubai-wallet', group: 'personal' as const, keywords: ['recharge', 'payment', 'purchase', '充值', '购买'] },
      { path: '/orders', label: t('nav.myOrders'), icon: 'i-kubai-receipt', group: 'personal' as const, keywords: ['orders', 'billing', '订单', '账单'] },
    ] : []),
    ...(!auth.isSimpleMode ? [
      { path: '/reward-activities', label: t('rewards.title'), icon: 'i-kubai-sparkles', group: 'personal' as const, keywords: ['rewards', 'activities', '福利', '活动'] },
      { path: '/redeem', label: t('nav.redeem'), icon: 'i-kubai-ticket', group: 'personal' as const, keywords: ['redeem', 'code', '兑换码'] },
    ] : []),
    ...(!auth.isSimpleMode && isFeatureFlagEnabled(FeatureFlags.affiliate) ? [{ path: '/affiliate', label: t('nav.affiliate'), icon: 'i-kubai-user-plus', group: 'personal' as const, keywords: ['affiliate', 'invite', 'rebate', '邀请返利'] }] : []),
    { path: '/profile', label: t('nav.profile'), icon: 'i-kubai-user', group: 'personal', keywords: ['profile', 'account', '个人资料'] },
    ...(isFeatureFlagEnabled(FeatureFlags.mcp) ? [{ path: '/settings/mcp', label: t('mcp.title'), localIcon: 'mcp' as const, group: 'personal' as const, keywords: ['mcp', 'model context protocol'] }] : []),
    ...(isFeatureFlagEnabled(FeatureFlags.modelPlaza) ? [{ path: '/model-plaza?embedded=1', label: t('nav.modelPlaza'), icon: 'i-kubai-grid', group: 'personal' as const, keywords: ['model', 'plaza', 'pricing', '模型广场'] }] : []),
  ]

  if (!auth.isAdmin) return app.backendModeEnabled ? [] : personal

  const admin: Destination[] = [
    { path: '/admin/dashboard', label: t('nav.dashboard'), icon: 'i-lucide-layout-dashboard', group: 'admin', keywords: ['dashboard', 'admin', '仪表盘', '控制台'] },
    { path: '/admin/cluster', label: t('cluster.title'), icon: 'i-kubai-cpu', group: 'admin', keywords: ['cluster', 'nodes', '集群'] },
    ...(adminSettings.opsMonitoringEnabled ? [{ path: '/admin/ops', label: t('nav.ops'), icon: 'i-lucide-gauge', group: 'admin' as const, keywords: ['ops', 'monitoring', '运维监控'] }] : []),
    ...(!auth.isSimpleMode ? [
      { path: '/admin/users', label: t('nav.users'), icon: 'i-kubai-users', group: 'admin' as const, keywords: ['users', '用户管理'] },
      { path: '/admin/registration-sources', label: t('operations.registrationSources'), icon: 'i-kubai-trending-up', group: 'admin' as const, keywords: ['registration', 'sources', 'attribution', '注册来源'] },
    ] : []),
    { path: '/admin/groups', label: t('nav.groups'), icon: 'i-lucide-layers', group: 'admin', keywords: ['groups', '分组管理'] },
    ...(!auth.isSimpleMode ? [
      { path: '/admin/channels/pricing', label: t('nav.channelPricing'), icon: 'i-lucide-tag', group: 'admin' as const, keywords: ['channel', 'pricing', '渠道定价'] },
    ] : []),
    ...(isFeatureFlagEnabled(FeatureFlags.channelMonitor) ? [{ path: '/admin/channels/monitor', label: t('nav.channelMonitor'), icon: 'i-lucide-signal', group: 'admin' as const, keywords: ['channel', 'monitor', '渠道监控'] }] : []),
    ...(!auth.isSimpleMode && isFeatureFlagEnabled(FeatureFlags.subscription) ? [{ path: '/admin/subscriptions', label: t('nav.subscriptions'), icon: 'i-kubai-credit-card', group: 'admin' as const, keywords: ['subscriptions', '订阅管理'] }] : []),
    { path: '/admin/accounts', label: t('nav.accounts'), icon: 'i-kubai-globe', group: 'admin', keywords: ['accounts', '账号管理'] },
    { path: '/admin/proxies', label: t('nav.proxies'), icon: 'i-kubai-server', group: 'admin', keywords: ['proxies', '代理管理'] },
    ...(!auth.isSimpleMode && adminSettings.paymentEnabled ? [
      { path: '/admin/orders/dashboard', label: t('nav.paymentDashboard'), icon: 'i-kubai-chart-bar-increasing', group: 'admin' as const, keywords: ['payment', 'dashboard', '支付概览'] },
      { path: '/admin/orders', label: t('nav.orderManagement'), icon: 'i-kubai-receipt', group: 'admin' as const, keywords: ['orders', '订单管理'] },
      { path: '/admin/orders/disputes', label: t('nav.stripeDisputes'), icon: 'i-lucide-shield-alert', group: 'admin' as const, keywords: ['disputes', 'stripe', '争议'] },
      { path: '/admin/orders/plans', label: t('nav.paymentPlans'), icon: 'i-lucide-package', group: 'admin' as const, keywords: ['plans', '套餐'] },
    ] : []),
    ...(!auth.isSimpleMode ? [
      { path: '/admin/redeem', label: t('nav.redeemCodes'), icon: 'i-kubai-ticket', group: 'admin' as const, keywords: ['redeem', '兑换码'] },
      { path: '/admin/promo-codes', label: t('nav.promoCodes'), icon: 'i-lucide-badge-percent', group: 'admin' as const, keywords: ['promo', '优惠码'] },
      { path: '/admin/festival', label: t('festival.nav.admin'), icon: 'i-kubai-gift', group: 'admin' as const, keywords: ['festival', 'campaign', '节日活动'] },
      { path: '/admin/reward-activities', label: t('rewards.adminTitle'), icon: 'i-kubai-sparkles', group: 'admin' as const, keywords: ['rewards', 'activities', '福利活动'] },
    ] : []),
    ...(!auth.isSimpleMode && isFeatureFlagEnabled(FeatureFlags.affiliate) ? [
      { path: '/admin/affiliates/invites', label: t('nav.affiliateInviteRecords'), icon: 'i-kubai-user-plus', group: 'admin' as const, keywords: ['affiliate', 'invites', '邀请记录'] },
      { path: '/admin/affiliates/rebates', label: t('nav.affiliateRebateRecords'), icon: 'i-lucide-coins', group: 'admin' as const, keywords: ['affiliate', 'rebates', '返利记录'] },
      { path: '/admin/affiliates/transfers', label: t('nav.affiliateTransferRecords'), icon: 'i-kubai-arrow-left-right', group: 'admin' as const, keywords: ['affiliate', 'transfers', '划转记录'] },
    ] : []),
    { path: '/admin/announcements', label: t('operations.notifications'), icon: 'i-kubai-bell', group: 'admin', keywords: ['announcements', '公告管理'] },
    { path: '/admin/email-broadcasts', label: t('nav.emailBroadcasts'), icon: 'i-kubai-mail', group: 'admin', keywords: ['email', 'broadcast', '邮件群发'] },
    { path: '/admin/tickets', label: t('nav.ticketManagement'), icon: 'i-kubai-lifebuoy', group: 'admin', keywords: ['tickets', '工单管理'] },
    ...(!auth.isSimpleMode ? [
      { path: '/admin/docs', label: t('docs.adminTitle'), icon: 'i-kubai-book', group: 'admin' as const, keywords: ['docs', '文档管理'] },
      { path: '/admin/blog', label: t('blog.adminTitle'), icon: 'i-lucide-newspaper', group: 'admin' as const, keywords: ['blog', '博客管理'] },
    ] : []),
    { path: '/admin/usage', label: t('nav.usage'), icon: 'i-kubai-file-text', group: 'admin', keywords: ['usage', '使用记录'] },
    ...(isFeatureFlagEnabled(FeatureFlags.riskControl) ? [
      { path: '/admin/risk-control', label: t('nav.contentModeration'), icon: 'i-lucide-shield-alert', group: 'admin' as const, keywords: ['risk', 'moderation', '风控', '内容审核'] },
      { path: '/admin/prompt-audit', label: t('nav.promptAudit'), icon: 'i-lucide-file-search', group: 'admin' as const, keywords: ['prompt', 'audit', '提示词审计'] },
    ] : []),
    ...(!auth.isSimpleMode ? [{ path: '/admin/audit-logs', label: t('nav.auditLogs'), icon: 'i-kubai-history', group: 'admin' as const, keywords: ['audit', 'logs', '审计日志'] }] : []),
    ...(isFeatureFlagEnabled(FeatureFlags.pluginManagement) ? [{ path: '/admin/plugins', label: t('nav.plugins'), icon: 'i-lucide-puzzle', group: 'admin' as const, keywords: ['plugins', '插件管理'] }] : []),
    { path: '/admin/settings', label: t('nav.settings'), icon: 'i-kubai-settings', group: 'admin', keywords: ['settings', '系统设置'] },
    ...adminSettings.customMenuItems
      .filter((item) => item.visibility === 'admin')
      .sort((a, b) => a.sort_order - b.sort_order)
      .map((item) => ({
        path: `/custom/${item.id}`,
        label: item.label,
        icon: 'i-kubai-file-text',
        group: 'admin' as const,
      })),
  ]

  return auth.isSimpleMode
    ? [...admin, { path: '/keys', label: t('nav.apiKeys'), icon: 'i-kubai-key', group: 'admin' }]
    : [...admin, ...personal]
})

const recentPaths = ref<string[]>([])
const currentPath = computed(() => router.currentRoute.value.path)
const destinationByPath = computed(
  () => new Map(destinations.value.map((item) => [item.path.split('?')[0], item] as const))
)

watch(
  currentPath,
  (path) => {
    if (!destinationByPath.value.has(path)) return
    recentPaths.value = [path, ...recentPaths.value.filter((p) => p !== path)].slice(0, 4)
  },
  { immediate: true }
)

watch(
  () => auth.user?.id ?? null,
  () => {
    recentPaths.value = []
    query.value = ''
    open.value = false
  }
)

const searchIndex = computed(() =>
  destinations.value.map((item) => ({
    item,
    text: [item.label, item.path, ...(item.keywords ?? [])].join(' ').toLocaleLowerCase(),
  }))
)

const results = computed(() => {
  const term = query.value.trim().toLocaleLowerCase()
  if (!term) return searchIndex.value.map((entry) => entry.item)
  const terms = term.split(/\s+/)
  return searchIndex.value
    .filter((entry) => terms.every((word) => entry.text.includes(word)))
    .map((entry) => entry.item)
})

const MODE_ICONS: Record<ThemeMode, string> = {
  system: 'i-kubai-monitor',
  light: 'i-kubai-sun',
  dark: 'i-kubai-moon',
}

const groups = computed((): CommandPaletteGroup<CommandPaletteItem>[] => {
  const toItem = (item: Destination): CommandPaletteItem => ({
    label: item.label,
    icon: item.localIcon ? undefined : item.icon,
    localIcon: item.localIcon,
    suffix: destinationByPath.value.get(currentPath.value) === item ? t('commandPalette.currentPage') : undefined,
    class: 'console-search-result',
    onSelect: () => navigate(item.path),
  })

  const recent = query.value.trim()
    ? []
    : recentPaths.value
        .filter((path) => path !== currentPath.value)
        .map((path) => destinationByPath.value.get(path))
        .filter((item): item is Destination => Boolean(item))
        .slice(0, 3)

  const hasAdminGroup = results.value.some((item) => item.group === 'admin')
  const navigation = (['admin', 'personal'] as const).flatMap((group) => {
    const items = results.value.filter((item) => item.group === group && !recent.includes(item)).map(toItem)
    if (!items.length) return []
    return [{
      id: `nav-${group}`,
      highlightedIcon: 'i-kubai-corner-down-left',
      label: group === 'admin'
        ? t('commandPalette.groups.admin')
        : (hasAdminGroup ? t('nav.myAccount') : t('commandPalette.groups.navigation')),
      ignoreFilter: true,
      items,
    }]
  })

  if (recent.length) {
    navigation.unshift({
      id: 'nav-recent',
      label: t('commandPalette.groups.recent'),
      highlightedIcon: 'i-kubai-corner-down-left',
      ignoreFilter: true,
      items: recent.map(toItem),
    })
  }

  const quickActionItems: CommandPaletteItem[] = [
    {
      label: t('commandPalette.actions.toggleTheme'),
      description: t('commandPalette.actions.toggleThemeDesc'),
      icon: colorMode.isDark.value ? 'i-kubai-sun' : 'i-kubai-moon',
      kbds: ['D'],
      onSelect: () => {
        open.value = false
        void nextTick(() => colorMode.toggle())
      },
    },
    ...(hasPageSearchInput.value
      ? [{
          label: t('commandPalette.actions.focusSearch'),
          description: t('commandPalette.actions.focusSearchDesc'),
          icon: 'i-kubai-search',
          kbds: ['/'],
          onSelect: () => {
            focusAfterClose = true
            open.value = false
          },
        }]
      : []),
  ]

  const quickActions: CommandPaletteGroup<CommandPaletteItem> = {
    id: 'quick-actions',
    label: t('commandPalette.groups.quickActions'),
    items: quickActionItems,
  }

  const theme: CommandPaletteGroup<CommandPaletteItem> = {
    id: 'theme',
    label: uiT('dashboardSearch.theme'),
    items: THEME_MODE_OPTIONS.map((mode) => ({
      label: t(`themeConfig.modes.${mode}`),
      icon: MODE_ICONS[mode],
      active: colorMode.preference.value === mode,
      onSelect: () => {
        open.value = false
        void nextTick(() => colorMode.setPreference(mode))
      },
    })),
  }

  return [...navigation, quickActions, theme]
})

function isEditableElement(target: EventTarget | null): boolean {
  if (!(target instanceof Element)) return false
  if (
    target instanceof HTMLInputElement ||
    target instanceof HTMLTextAreaElement ||
    target instanceof HTMLSelectElement
  ) {
    return true
  }
  if (target instanceof HTMLElement) {
    if (target.isContentEditable) return true
    const contentEditable = target.getAttribute('contenteditable')
    if (contentEditable === '' || contentEditable === 'true' || contentEditable === 'plaintext-only') {
      return true
    }
  }
  return Boolean(
    target.closest('[contenteditable="true"], [contenteditable="plaintext-only"], [role="textbox"], [role="combobox"]'),
  )
}

function hasOpenModalDialog(): boolean {
  if (typeof document === 'undefined') return false
  return Boolean(
    document.querySelector(
      '[role="dialog"][aria-modal="true"]:not([aria-hidden="true"]), [role="alertdialog"][aria-modal="true"]:not([aria-hidden="true"]), [data-slot="modal"][data-state="open"], [data-test="palette"]',
    ),
  )
}

function isEligiblePageSearchInput(el: HTMLInputElement): boolean {
  if (el.disabled || el.hidden || (el.readOnly && !el.hasAttribute('data-page-search'))) return false
  if (el.type && !['text', 'search', 'email', 'url', 'tel'].includes(el.type.toLowerCase())) return false
  if (el.closest('[hidden], [aria-hidden="true"], [inert], [role="dialog"], [role="alertdialog"], [data-test="palette"]')) {
    return false
  }
  if (typeof el.checkVisibility === 'function' && !el.checkVisibility()) return false
  const style = window.getComputedStyle(el)
  if (style.display === 'none' || style.visibility === 'hidden') return false
  return true
}

function findPageSearchInput(): HTMLInputElement | null {
  if (typeof document === 'undefined') return null
  const root: Document | Element = document.querySelector('main, [role="main"]') ?? document
  const explicitSelectors = [
    'input[data-page-search]',
    'input[data-search-input]',
    'input[type="search"]',
    'input[role="searchbox"]',
  ].join(', ')
  for (const candidate of root.querySelectorAll<HTMLInputElement>(explicitSelectors)) {
    if (isEligiblePageSearchInput(candidate)) return candidate
  }
  for (const candidate of root.querySelectorAll<HTMLInputElement>('input')) {
    if (!isEligiblePageSearchInput(candidate)) continue
    const slotRoot = candidate.closest('[data-slot="root"]')
    if (slotRoot?.querySelector('[class*="lucide:search"], [class*="i-kubai-search"]')) {
      return candidate
    }
    const hint = `${candidate.getAttribute('aria-label') || ''} ${candidate.placeholder || ''}`.toLowerCase()
    if (/\b(?:search|filter)\b|搜索|筛选|查找/.test(hint)) {
      return candidate
    }
  }
  return null
}

function focusPageSearchInput(): boolean {
  const input = findPageSearchInput()
  if (!input) return false
  input.focus()
  if (document.activeElement !== input) return false
  input.select?.()
  return true
}

let focusAfterClose = false
function restorePageSearch(event: Event) {
  if (!focusAfterClose) return
  focusAfterClose = false
  if (!open.value && focusPageSearchInput()) event.preventDefault()
}

function handleGlobalShortcut(event: KeyboardEvent) {
  if (event.defaultPrevented || event.isComposing) return
  if (event.ctrlKey || event.metaKey || event.altKey) return
  if (open.value || hasOpenModalDialog()) return
  if (isEditableElement(event.target) || isEditableElement(document.activeElement)) return

  if (event.key === '/' || (event.code === 'Slash' && !event.shiftKey)) {
    if (focusPageSearchInput()) {
      event.preventDefault()
    }
    return
  }

  if (!event.shiftKey && event.key.toLowerCase() === 'd') {
    event.preventDefault()
    colorMode.toggle()
  }
}

onMounted(() => {
  document.addEventListener('keydown', handleGlobalShortcut)
})

onBeforeUnmount(() => {
  document.removeEventListener('keydown', handleGlobalShortcut)
})

function navigate(path?: string) {
  if (!path) return
  open.value = false
  void router.push(path)
}
</script>

<style>
.console-palette [data-slot="input"] > input {
  height: 3.5rem;
  padding-inline: 2.75rem 5.75rem;
}

.console-palette [data-slot="input"] > [data-slot="leading"] {
  padding-inline-start: 1rem;
  color: var(--ui-primary);
}

.console-palette [data-slot="item"][data-highlighted]::before {
  background-color: color-mix(in oklab, var(--ui-primary) 11%, var(--ui-bg));
}

.console-palette [data-slot="item"][data-highlighted] [data-slot="itemLeadingIcon"] {
  color: var(--ui-primary);
}

@media (max-width: 639px) {
  .console-palette [data-slot="footer"] {
    display: none;
  }
}
</style>

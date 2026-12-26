<template>
  <UModal
    :open="themeStore.commandMenuOpen"
    :title="t('commandMenu.title')"
    :description="t('commandMenu.placeholder')"
    :close="false"
    :ui="{
      overlay: 'bg-elevated/75 dark:bg-black/68 backdrop-blur-none',
      content: 'sm:max-w-[540px] max-w-[calc(100vw-2rem)] p-0 overflow-hidden rounded-2xl ring-1 ring-default bg-default shadow-(--app-shadow-dialog)',
      header: 'sr-only',
      body: 'p-0 sm:p-0'
    }"
    @update:open="handleOpenChange"
  >
    <template #body>
      <div
        class="overflow-hidden bg-default text-default outline-none"
        @keydown="handleDialogKeydown"
      >
        <!-- Search Bar -->
        <div class="flex items-center gap-2.5 border-b border-default px-3.5 py-2.5">
          <UIcon name="i-kubai-search" class="size-4 shrink-0 text-dimmed" aria-hidden="true" />
          <input
            ref="inputRef"
            v-model="query"
            type="text"
            autocomplete="off"
            spellcheck="false"
            class="h-7 w-full bg-transparent text-sm text-highlighted placeholder:text-dimmed focus:outline-none"
            :placeholder="t('commandMenu.placeholder')"
            :aria-label="t('commandMenu.placeholder')"
          />
          <UKbd value="ESC" size="sm" class="hidden shrink-0 sm:inline-flex" />
        </div>

        <!-- Results List -->
        <div
          ref="listRef"
          role="listbox"
          class="max-h-[min(60vh,380px)] overflow-y-auto overscroll-contain p-1.5"
        >
          <div
            v-if="groupedItems.length === 0"
            class="px-4 py-10 text-center text-sm text-muted"
          >
            {{ t('commandMenu.empty') }}
          </div>

          <template v-else>
            <div
              v-for="group in groupedItems"
              :key="group.key"
              class="mb-1.5 last:mb-0"
            >
              <div class="px-2.5 py-1.5 text-[11px] font-semibold tracking-[0.03em] text-muted">
                {{ group.title }}
              </div>
              <div class="space-y-0.5">
                <button
                  v-for="item in group.items"
                  :key="item.id"
                  type="button"
                  role="option"
                  :data-command-index="item.flatIndex"
                  :aria-selected="activeIndex === item.flatIndex"
                  class="flex w-full items-center justify-between gap-3 rounded-lg px-2.5 py-2 text-left text-sm transition-colors"
                  :class="
                    activeIndex === item.flatIndex
                      ? 'bg-elevated text-highlighted'
                      : 'text-default hover:bg-elevated/60'
                  "
                  @mouseenter="activeIndex = item.flatIndex"
                  @click="executeItem(item)"
                >
                  <span class="flex min-w-0 items-center gap-2.5">
                    <UIcon
                      :name="item.icon"
                      class="size-4 shrink-0"
                      :class="
                        activeIndex === item.flatIndex
                          ? 'text-primary'
                          : 'text-muted'
                      "
                      aria-hidden="true"
                    />
                    <span class="truncate font-medium">{{ item.label }}</span>
                  </span>
                  <span
                    v-if="item.path"
                    class="hidden shrink-0 font-mono text-[11px] text-dimmed sm:inline"
                  >
                    {{ item.path }}
                  </span>
                  <UIcon
                    v-else-if="activeIndex === item.flatIndex"
                    name="i-kubai-corner-down-left"
                    class="size-3.5 shrink-0 text-dimmed"
                    aria-hidden="true"
                  />
                </button>
              </div>
            </div>
          </template>
        </div>

        <!-- Keyboard Hints Footer -->
        <div
          class="hidden items-center justify-between border-t border-default bg-muted px-3.5 py-2 text-[11px] text-muted sm:flex"
        >
          <div class="flex items-center gap-3">
            <span class="inline-flex items-center gap-1">
              <UKbd value="↑↓" size="sm" />
              <span>{{ t('commandMenu.hints.navigate') }}</span>
            </span>
            <span class="inline-flex items-center gap-1">
              <UKbd value="↵" size="sm" />
              <span>{{ t('commandMenu.hints.select') }}</span>
            </span>
          </div>
          <span class="inline-flex items-center gap-1">
            <UKbd value="ESC" size="sm" />
            <span>{{ t('commandMenu.hints.close') }}</span>
          </span>
        </div>
      </div>
    </template>
  </UModal>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAdminSettingsStore, useAppStore, useAuthStore } from '@/stores'
import { useThemeStore } from '@/stores/theme'
import { FeatureFlags, makeSidebarFlag } from '@/utils/featureFlags'
import { resolveSiteBillingMode } from '@/utils/siteBillingMode'
import { useBatchImageAccess } from '@/composables/useBatchImageAccess'

interface CommandEntry {
  id: string
  label: string
  groupKey: string
  groupTitle: string
  icon: string
  path?: string
  keywords?: string[]
  action: () => void
}

interface IndexedCommandEntry extends CommandEntry {
  flatIndex: number
}

interface CommandGroup {
  key: string
  title: string
  items: IndexedCommandEntry[]
}

const { t } = useI18n()
const router = useRouter()
const appStore = useAppStore()
const authStore = useAuthStore()
const adminSettingsStore = useAdminSettingsStore()
const themeStore = useThemeStore()
const { canUseBatchImage, refreshBatchImageAccess } = useBatchImageAccess()

const query = ref('')
const activeIndex = ref(0)
const inputRef = ref<HTMLInputElement | null>(null)
const listRef = ref<HTMLElement | null>(null)

const flagChannelMonitor = makeSidebarFlag(FeatureFlags.channelMonitor)
const flagPayment = makeSidebarFlag(FeatureFlags.payment)
const flagAvailableChannels = makeSidebarFlag(FeatureFlags.availableChannels)
const flagSubscription = makeSidebarFlag(FeatureFlags.subscription)
const flagAffiliate = makeSidebarFlag(FeatureFlags.affiliate)
const flagRiskControl = makeSidebarFlag(FeatureFlags.riskControl)
const flagPluginManagement = makeSidebarFlag(FeatureFlags.pluginManagement)
const flagMCP = makeSidebarFlag(FeatureFlags.mcp)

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

function isFlagVisible(flag?: () => boolean | undefined): boolean {
  return !flag || flag() !== false
}

function navigateTo(path: string): void {
  void router.push(path)
}

function buildSelfNavEntries(withDashboard: boolean, groupOverride?: { key: string; title: string }): CommandEntry[] {
  const isSimple = authStore.isSimpleMode
  const entries: Array<{
    path: string
    label: string
    icon: string
    groupKey: string
    groupTitle: string
    hideInSimpleMode?: boolean
    featureFlag?: () => boolean | undefined
  }> = []

  if (withDashboard) {
    entries.push({
      path: '/dashboard',
      label: t('nav.dashboard'),
      icon: 'i-kubai-grid',
      groupKey: 'workspace',
      groupTitle: t('nav.sections.workspace')
    })
  }

  entries.push(
    {
      path: '/keys',
      label: t('nav.apiKeys'),
      icon: 'i-kubai-key',
      groupKey: 'workspace',
      groupTitle: t('nav.sections.workspace')
    },
    {
      path: '/usage',
      label: t('nav.usage'),
      icon: 'i-kubai-chart-bar',
      groupKey: 'workspace',
      groupTitle: t('nav.sections.workspace'),
      hideInSimpleMode: true
    },
    {
      path: '/batch-image',
      label: t('nav.batchImage'),
      icon: 'i-kubai-sparkles',
      groupKey: 'workspace',
      groupTitle: t('nav.sections.workspace'),
      hideInSimpleMode: true,
      featureFlag: () => canUseBatchImage.value
    },
    {
      path: '/available-channels',
      label: t('nav.availableChannels'),
      icon: 'i-kubai-folders',
      groupKey: 'services',
      groupTitle: t('nav.sections.services'),
      hideInSimpleMode: true,
      featureFlag: flagAvailableChannels
    },
    {
      path: '/monitor',
      label: t('nav.channelStatus'),
      icon: 'i-kubai-trending-up',
      groupKey: 'services',
      groupTitle: t('nav.sections.services'),
      featureFlag: flagChannelMonitor
    },
    {
      path: '/notifications',
      label: t('operations.notifications'),
      icon: 'i-kubai-bell',
      groupKey: 'services',
      groupTitle: t('nav.sections.services')
    },
    {
      path: '/subscriptions',
      label: t('nav.mySubscriptions'),
      icon: 'i-kubai-credit-card',
      groupKey: 'billing',
      groupTitle: t('nav.sections.billing'),
      hideInSimpleMode: true,
      featureFlag: flagSubscription
    },
    {
      path: '/purchase',
      label: purchaseNavLabel.value,
      icon: 'i-kubai-wallet',
      groupKey: 'billing',
      groupTitle: t('nav.sections.billing'),
      hideInSimpleMode: true,
      featureFlag: flagPayment
    },
    {
      path: '/orders',
      label: t('nav.myOrders'),
      icon: 'i-kubai-receipt',
      groupKey: 'billing',
      groupTitle: t('nav.sections.billing'),
      hideInSimpleMode: true,
      featureFlag: flagPayment
    },
    {
      path: '/reward-activities',
      label: t('rewards.title'),
      icon: 'i-kubai-gift',
      groupKey: 'billing',
      groupTitle: t('nav.sections.billing'),
      hideInSimpleMode: true
    },
    {
      path: '/redeem',
      label: t('nav.redeem'),
      icon: 'i-kubai-ticket',
      groupKey: 'billing',
      groupTitle: t('nav.sections.billing'),
      hideInSimpleMode: true
    },
    {
      path: '/affiliate',
      label: t('nav.affiliate'),
      icon: 'i-kubai-users',
      groupKey: 'billing',
      groupTitle: t('nav.sections.billing'),
      hideInSimpleMode: true,
      featureFlag: flagAffiliate
    },
    {
      path: '/profile',
      label: t('nav.profile'),
      icon: 'i-kubai-user',
      groupKey: 'account',
      groupTitle: t('nav.sections.account')
    },
    {
      path: '/settings/mcp',
      label: t('mcp.title'),
      icon: 'i-kubai-link',
      groupKey: 'account',
      groupTitle: t('nav.sections.account'),
      featureFlag: flagMCP
    },
    ...customMenuItemsForUser.value.map((item) => ({
      path: `/custom/${item.id}`,
      label: item.label,
      icon: 'i-kubai-sparkles',
      groupKey: 'account',
      groupTitle: t('nav.sections.account')
    }))
  )

  return entries
    .filter((entry) => (!isSimple || !entry.hideInSimpleMode) && isFlagVisible(entry.featureFlag))
    .map((entry) => ({
      id: `nav:${groupOverride ? groupOverride.key : entry.groupKey}:${entry.path}`,
      label: entry.label,
      groupKey: groupOverride ? groupOverride.key : entry.groupKey,
      groupTitle: groupOverride ? groupOverride.title : entry.groupTitle,
      icon: entry.icon,
      path: entry.path,
      action: () => navigateTo(entry.path)
    }))
}

const navigationEntries = computed<CommandEntry[]>(() => {
  const isSimple = authStore.isSimpleMode

  if (authStore.isAdmin) {
    const rawAdmin: Array<{
      path: string
      label: string
      icon: string
      groupKey: string
      groupTitle: string
      hideInSimpleMode?: boolean
      featureFlag?: () => boolean | undefined
    }> = [
      {
        path: '/admin/dashboard',
        label: t('nav.dashboard'),
        icon: 'i-kubai-grid',
        groupKey: 'overview',
        groupTitle: t('nav.sections.overview')
      },
      {
        path: '/admin/cluster',
        label: t('cluster.title'),
        icon: 'i-kubai-cpu',
        groupKey: 'overview',
        groupTitle: t('nav.sections.overview')
      },
      {
        path: '/admin/ops',
        label: t('nav.ops'),
        icon: 'i-kubai-chart-bar',
        groupKey: 'overview',
        groupTitle: t('nav.sections.overview'),
        featureFlag: () => adminSettingsStore.opsMonitoringEnabled
      },
      {
        path: '/admin/users',
        label: t('nav.users'),
        icon: 'i-kubai-users',
        groupKey: 'resources',
        groupTitle: t('nav.sections.resources'),
        hideInSimpleMode: true
      },
      {
        path: '/admin/registration-sources',
        label: t('operations.registrationSources'),
        icon: 'i-kubai-chart-bar',
        groupKey: 'resources',
        groupTitle: t('nav.sections.resources'),
        hideInSimpleMode: true
      },
      {
        path: '/admin/groups',
        label: t('nav.groups'),
        icon: 'i-kubai-folder',
        groupKey: 'resources',
        groupTitle: t('nav.sections.resources')
      },
      {
        path: '/admin/channels/pricing',
        label: t('nav.channelPricing'),
        icon: 'i-kubai-folders',
        groupKey: 'resources',
        groupTitle: t('nav.sections.resources'),
        hideInSimpleMode: true
      },
      {
        path: '/admin/channels/monitor',
        label: t('nav.channelMonitor'),
        icon: 'i-kubai-trending-up',
        groupKey: 'resources',
        groupTitle: t('nav.sections.resources'),
        hideInSimpleMode: true,
        featureFlag: flagChannelMonitor
      },
      {
        path: '/admin/subscriptions',
        label: t('nav.subscriptions'),
        icon: 'i-kubai-credit-card',
        groupKey: 'resources',
        groupTitle: t('nav.sections.resources'),
        hideInSimpleMode: true,
        featureFlag: flagSubscription
      },
      {
        path: '/admin/accounts',
        label: t('nav.accounts'),
        icon: 'i-kubai-globe',
        groupKey: 'resources',
        groupTitle: t('nav.sections.resources')
      },
      {
        path: '/admin/proxies',
        label: t('nav.proxies'),
        icon: 'i-kubai-server',
        groupKey: 'resources',
        groupTitle: t('nav.sections.resources')
      },
      {
        path: '/admin/orders/dashboard',
        label: t('nav.paymentDashboard'),
        icon: 'i-kubai-chart-bar',
        groupKey: 'operations',
        groupTitle: t('nav.sections.operations'),
        hideInSimpleMode: true,
        featureFlag: () => adminSettingsStore.paymentEnabled
      },
      {
        path: '/admin/orders',
        label: t('nav.orderManagement'),
        icon: 'i-kubai-receipt',
        groupKey: 'operations',
        groupTitle: t('nav.sections.operations'),
        hideInSimpleMode: true,
        featureFlag: () => adminSettingsStore.paymentEnabled
      },
      {
        path: '/admin/orders/disputes',
        label: t('nav.stripeDisputes'),
        icon: 'i-kubai-shield',
        groupKey: 'operations',
        groupTitle: t('nav.sections.operations'),
        hideInSimpleMode: true,
        featureFlag: () => adminSettingsStore.paymentEnabled
      },
      {
        path: '/admin/orders/plans',
        label: t('nav.paymentPlans'),
        icon: 'i-kubai-credit-card',
        groupKey: 'operations',
        groupTitle: t('nav.sections.operations'),
        hideInSimpleMode: true,
        featureFlag: () => adminSettingsStore.paymentEnabled
      },
      {
        path: '/admin/redeem',
        label: t('nav.redeemCodes'),
        icon: 'i-kubai-ticket',
        groupKey: 'operations',
        groupTitle: t('nav.sections.operations'),
        hideInSimpleMode: true
      },
      {
        path: '/admin/promo-codes',
        label: t('nav.promoCodes'),
        icon: 'i-kubai-gift',
        groupKey: 'operations',
        groupTitle: t('nav.sections.operations'),
        hideInSimpleMode: true
      },
      {
        path: '/admin/reward-activities',
        label: t('rewards.adminTitle'),
        icon: 'i-kubai-gift',
        groupKey: 'operations',
        groupTitle: t('nav.sections.operations'),
        hideInSimpleMode: true
      },
      {
        path: '/admin/affiliates/invites',
        label: t('nav.affiliateInviteRecords'),
        icon: 'i-kubai-users',
        groupKey: 'operations',
        groupTitle: t('nav.sections.operations'),
        hideInSimpleMode: true,
        featureFlag: flagAffiliate
      },
      {
        path: '/admin/affiliates/rebates',
        label: t('nav.affiliateRebateRecords'),
        icon: 'i-kubai-receipt',
        groupKey: 'operations',
        groupTitle: t('nav.sections.operations'),
        hideInSimpleMode: true,
        featureFlag: flagAffiliate
      },
      {
        path: '/admin/affiliates/transfers',
        label: t('nav.affiliateTransferRecords'),
        icon: 'i-kubai-credit-card',
        groupKey: 'operations',
        groupTitle: t('nav.sections.operations'),
        hideInSimpleMode: true,
        featureFlag: flagAffiliate
      },
      {
        path: '/admin/announcements',
        label: t('operations.notifications'),
        icon: 'i-kubai-bell',
        groupKey: 'operations',
        groupTitle: t('nav.sections.operations')
      },
      {
        path: '/admin/docs',
        label: t('docs.adminTitle'),
        icon: 'i-kubai-book',
        groupKey: 'operations',
        groupTitle: t('nav.sections.operations'),
        hideInSimpleMode: true
      },
      {
        path: '/admin/blog',
        label: t('blog.adminTitle'),
        icon: 'i-kubai-file-text',
        groupKey: 'operations',
        groupTitle: t('nav.sections.operations'),
        hideInSimpleMode: true
      },
      {
        path: '/admin/usage',
        label: t('nav.usage'),
        icon: 'i-kubai-chart-bar',
        groupKey: 'system',
        groupTitle: t('nav.sections.system')
      },
      {
        path: '/admin/risk-control',
        label: t('nav.contentModeration'),
        icon: 'i-kubai-shield',
        groupKey: 'system',
        groupTitle: t('nav.sections.system'),
        featureFlag: flagRiskControl
      },
      {
        path: '/admin/prompt-audit',
        label: t('nav.promptAudit'),
        icon: 'i-kubai-shield',
        groupKey: 'system',
        groupTitle: t('nav.sections.system'),
        featureFlag: flagRiskControl
      },
      {
        path: '/admin/audit-logs',
        label: t('nav.auditLogs'),
        icon: 'i-kubai-shield',
        groupKey: 'system',
        groupTitle: t('nav.sections.system'),
        hideInSimpleMode: true
      },
      {
        path: '/admin/plugins',
        label: t('nav.plugins'),
        icon: 'i-kubai-link',
        groupKey: 'system',
        groupTitle: t('nav.sections.system'),
        featureFlag: flagPluginManagement
      }
    ]

    if (isSimple) {
      rawAdmin.push({
        path: '/keys',
        label: t('nav.apiKeys'),
        icon: 'i-kubai-key',
        groupKey: 'system',
        groupTitle: t('nav.sections.system')
      })
      if (isFlagVisible(flagMCP)) {
        rawAdmin.push({
          path: '/settings/mcp',
          label: t('mcp.title'),
          icon: 'i-kubai-link',
          groupKey: 'system',
          groupTitle: t('nav.sections.system')
        })
      }
    }

    rawAdmin.push({
      path: '/admin/settings',
      label: t('nav.settings'),
      icon: 'i-kubai-settings',
      groupKey: 'system',
      groupTitle: t('nav.sections.system')
    })

    for (const cm of customMenuItemsForAdmin.value) {
      rawAdmin.push({
        path: `/custom/${cm.id}`,
        label: cm.label,
        icon: 'i-kubai-sparkles',
        groupKey: 'system',
        groupTitle: t('nav.sections.system')
      })
    }

    const adminEntries: CommandEntry[] = rawAdmin
      .filter((entry) => (!isSimple || !entry.hideInSimpleMode) && isFlagVisible(entry.featureFlag))
      .map((entry) => ({
        id: `nav:admin:${entry.path}`,
        label: entry.label,
        groupKey: entry.groupKey,
        groupTitle: entry.groupTitle,
        icon: entry.icon,
        path: entry.path,
        action: () => navigateTo(entry.path)
      }))

    if (!isSimple) {
      adminEntries.push(
        ...buildSelfNavEntries(false, { key: 'personal', title: t('nav.myAccount') })
      )
    }

    return adminEntries
  }

  if (!appStore.backendModeEnabled) {
    return buildSelfNavEntries(true)
  }

  return []
})

const themeActionEntries = computed<CommandEntry[]>(() => [
  {
    id: 'action:theme-light',
    label: t('commandMenu.actions.switchToLight'),
    groupKey: 'theme',
    groupTitle: t('commandMenu.groups.theme'),
    icon: 'i-kubai-sun',
    keywords: ['light', 'theme', 'appearance', 'day', 'bright'],
    action: () => themeStore.setMode('light')
  },
  {
    id: 'action:theme-dark',
    label: t('commandMenu.actions.switchToDark'),
    groupKey: 'theme',
    groupTitle: t('commandMenu.groups.theme'),
    icon: 'i-kubai-moon',
    keywords: ['dark', 'theme', 'appearance', 'night'],
    action: () => themeStore.setMode('dark')
  },
  {
    id: 'action:theme-system',
    label: t('commandMenu.actions.switchToSystem'),
    groupKey: 'theme',
    groupTitle: t('commandMenu.groups.theme'),
    icon: 'i-kubai-monitor',
    keywords: ['system', 'auto', 'theme', 'appearance'],
    action: () => themeStore.setMode('system')
  },
  {
    id: 'action:theme-settings',
    label: t('commandMenu.actions.openThemeSettings'),
    groupKey: 'theme',
    groupTitle: t('commandMenu.groups.theme'),
    icon: 'i-kubai-sliders',
    keywords: ['theme', 'preset', 'color', 'radius', 'font', 'sidebar', 'appearance', 'config'],
    action: () => themeStore.setConfigDrawerOpen(true)
  }
])

const allEntries = computed<CommandEntry[]>(() => [
  ...navigationEntries.value,
  ...themeActionEntries.value
])

const filteredEntries = computed<IndexedCommandEntry[]>(() => {
  const normalized = query.value.trim().toLowerCase()
  const matched = normalized
    ? allEntries.value.filter((entry) => {
        if (entry.label.toLowerCase().includes(normalized)) return true
        if (entry.groupTitle.toLowerCase().includes(normalized)) return true
        if (entry.path && entry.path.toLowerCase().includes(normalized)) return true
        if (entry.keywords?.some((kw) => kw.includes(normalized))) return true
        return false
      })
    : allEntries.value

  return matched.map((entry, idx) => ({ ...entry, flatIndex: idx }))
})

const groupedItems = computed<CommandGroup[]>(() => {
  const groups = new Map<string, CommandGroup>()
  for (const item of filteredEntries.value) {
    const existing = groups.get(item.groupKey)
    if (existing) {
      existing.items.push(item)
    } else {
      groups.set(item.groupKey, {
        key: item.groupKey,
        title: item.groupTitle,
        items: [item]
      })
    }
  }
  return Array.from(groups.values())
})

function handleOpenChange(open: boolean): void {
  themeStore.setCommandMenuOpen(open)
}

function executeItem(item: CommandEntry): void {
  themeStore.setCommandMenuOpen(false)
  item.action()
}

function scrollActiveItemIntoView(): void {
  void nextTick(() => {
    const container = listRef.value
    if (!container) return
    const el = container.querySelector<HTMLElement>(`[data-command-index="${activeIndex.value}"]`)
    if (el && typeof el.scrollIntoView === 'function') {
      el.scrollIntoView({ block: 'nearest' })
    }
  })
}

function handleDialogKeydown(event: KeyboardEvent): void {
  if (event.isComposing || event.keyCode === 229) return

  const total = filteredEntries.value.length
  if (total === 0) return

  if (event.key === 'ArrowDown') {
    event.preventDefault()
    activeIndex.value = (activeIndex.value + 1) % total
    scrollActiveItemIntoView()
  } else if (event.key === 'ArrowUp') {
    event.preventDefault()
    activeIndex.value = (activeIndex.value - 1 + total) % total
    scrollActiveItemIntoView()
  } else if (event.key === 'Enter') {
    event.preventDefault()
    const target = filteredEntries.value[activeIndex.value]
    if (target) {
      executeItem(target)
    }
  }
}

function handleGlobalKeydown(event: KeyboardEvent): void {
  if (!(event.metaKey || event.ctrlKey) || event.key.toLowerCase() !== 'k') return
  if (event.defaultPrevented) return

  const activeEl = document.activeElement
  if (activeEl instanceof HTMLElement && activeEl.closest('.landing-search')) {
    return
  }

  event.preventDefault()
  themeStore.setCommandMenuOpen(!themeStore.commandMenuOpen)
}

watch(query, () => {
  activeIndex.value = 0
})

watch(
  () => themeStore.commandMenuOpen,
  (open) => {
    if (open) {
      activeIndex.value = 0
      void nextTick(() => {
        inputRef.value?.focus()
      })
    } else {
      query.value = ''
      activeIndex.value = 0
    }
  }
)

onMounted(() => {
  document.addEventListener('keydown', handleGlobalKeydown)
  void refreshBatchImageAccess()
  if (authStore.isAdmin) {
    adminSettingsStore.fetch()
  }
})

onBeforeUnmount(() => {
  document.removeEventListener('keydown', handleGlobalKeydown)
})
</script>

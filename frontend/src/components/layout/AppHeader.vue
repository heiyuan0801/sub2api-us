<template>
  <!-- UDashboardNavbar: collapse + page title on the left; page actions, status,
       notifications, light / dark and balance on the right. -->
  <UDashboardNavbar
    as="header"
    class="console-navbar signal-header relative z-40 bg-(--app-page-bg)/98"
    :ui="{ right: 'gap-1.5 sm:gap-2', left: 'min-w-0 flex-1' }"
  >
    <!-- Phones: opens the sidebar drawer (UDashboardSidebarToggle). -->
    <template #toggle>
      <UDashboardSidebarToggle data-test="sidebar-toggle" class="-ms-1.5" />
    </template>

    <template #leading>
      <UDashboardSidebarCollapse
        data-test="sidebar-collapse"
        class="-ms-1.5"
        :title="sidebarCollapseTitle"
        :aria-label="sidebarCollapseTitle"
      />
    </template>

    <template #title>
      <span v-if="!titleClaim?.slot" class="min-w-0 truncate" :title="pageTitle">{{ pageTitle }}</span>
      <span :id="FRAME_TARGETS.title" class="console-navbar-target"></span>
    </template>

    <template #trailing>
      <span :id="FRAME_TARGETS.titleTrailing" class="console-navbar-trailing"></span>
    </template>

    <template #right>
      <span :id="FRAME_TARGETS.actions" class="console-navbar-actions"></span>

      <!-- The sidebar search is inside a drawer below lg. -->
      <UDashboardSearchButton
        collapsed
        :kbds="[]"
        :label="t('common.search')"
        data-test="header-search"
        class="header-search size-10 shrink-0 justify-center rounded-xl lg:hidden"
      />

      <WebsiteStatusLink v-if="user" live class="hidden xl:inline-flex" />

      <AnnouncementBell v-if="user" class="header-bell" />

      <!-- Light / dark toggle: icon reflects the active mode on <html>. -->
      <UButton
        data-test="theme-toggle"
        color="neutral"
        variant="ghost"
        square
        class="hidden sm:inline-flex"
        :icon="colorMode.isDark.value ? 'i-kubai-moon' : 'i-kubai-sun'"
        :title="themeToggleLabel"
        :aria-label="themeToggleLabel"
        @click="colorMode.toggle()"
      />

      <!-- Balance chip; hidden on expanded desktop when the sidebar shows the user's balance card. -->
      <div
        v-if="showHeaderBalance"
        ref="headerBalanceRef"
        class="header-balance group relative hidden items-center gap-1.5 sm:flex"
        :class="[
          hideHeaderBalanceOnExpandedDesktop ? 'lg:hidden' : '',
          {
            'header-balance--open': balancePopoverOpen,
            'header-balance--dismissed': balancePopoverDismissed,
          },
        ]"
        tabindex="0"
        role="button"
        :aria-expanded="balancePopoverOpen"
        :aria-label="`${balanceAvailableText} ${formatHeaderMoney(availableBalance)}`"
        @mouseenter="onBalanceMouseEnter"
        @mouseleave="onBalanceMouseLeave"
        @click="onBalanceClick"
        @keydown.enter.prevent="onBalanceClick"
        @keydown.space.prevent="onBalanceClick"
        @keydown.esc.stop="closeBalancePopover"
        @focusout="onBalanceFocusOut"
      >
        <UIcon name="i-kubai-wallet" class="size-4 shrink-0 text-dimmed" />
        <span class="header-balance-value">{{ formatHeaderMoney(availableBalance) }}</span>
        <span v-if="frozenBalance > 0" class="header-balance-frozen hidden xl:inline">{{ balanceFrozenLabel }}</span>
        <div
          class="header-balance-detail"
          data-testid="header-balance-detail"
          @mouseenter="cancelBalanceCloseTimer"
          @mouseleave="onBalanceMouseLeave"
          @click.stop
        >
          <div class="flex items-center justify-between">
            <span class="text-muted">{{ balanceAvailableText }}</span>
            <span class="font-medium text-highlighted">{{ formatHeaderMoney(availableBalance) }}</span>
          </div>
          <div class="mt-2 flex items-center justify-between">
            <span class="text-muted">{{ balanceFrozenText }}</span>
            <span class="font-medium text-warning">{{ formatHeaderMoney(frozenBalance) }}</span>
          </div>
          <div class="mt-2 flex items-center justify-between border-t border-default pt-2">
            <span class="text-muted">{{ balanceTotalText }}</span>
            <span class="font-semibold text-highlighted">{{ formatHeaderMoney(totalBalance) }}</span>
          </div>
          <div
            v-if="headerRechargeLinks.length > 0"
            class="mt-2.5 border-t border-default pt-2.5"
            data-testid="header-balance-quick-recharge"
          >
            <p class="mb-1.5 text-[11px] font-medium text-dimmed">{{ quickRechargeHeading }}</p>
            <div class="grid grid-cols-2 gap-1.5">
              <router-link
                v-for="item in headerRechargeLinks"
                :key="item.to"
                :to="item.to"
                class="flex items-center gap-1.5 rounded-lg border border-default/80 bg-elevated/45 px-2 py-1.5 text-[11.5px] font-medium text-default transition-colors hover:border-primary/45 hover:bg-elevated hover:text-highlighted focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-primary"
                @click="blurHeaderBalance"
              >
                <UIcon :name="item.icon" :class="['size-3.5 shrink-0', item.iconClass]" aria-hidden="true" />
                <span class="truncate">{{ item.label }}</span>
              </router-link>
            </div>
          </div>
        </div>
      </div>

      <!-- Phones: the user menu (the sidebar footer has it on desktop). -->
      <UserMenu variant="header" />
    </template>
  </UDashboardNavbar>

  <!-- UDashboardToolbar: shown only while a page teleports something into it. -->
  <UDashboardToolbar
    class="console-toolbar relative z-30 bg-(--app-page-bg)"
    :ui="{ root: 'overflow-visible flex-wrap gap-y-2 py-2' }"
  >
    <div :id="FRAME_TARGETS.toolbarStart" class="console-toolbar-start"></div>
    <div :id="FRAME_TARGETS.toolbarEnd" class="console-toolbar-end"></div>
  </UDashboardToolbar>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useLocale } from '@nuxt/ui/composables/useLocale'
import { useAuthStore, useAppStore } from '@/stores'
import { useAdminSettingsStore } from '@/stores/adminSettings'
import AnnouncementBell from '@/components/common/AnnouncementBell.vue'
import WebsiteStatusLink from '@/components/user/monitor/WebsiteStatusLink.vue'
import { useSiteColorMode } from '@/composables/useSiteTheme'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { resolveRouteMetaKeys } from '@/router/title'
import { resolveSiteBillingMode } from '@/utils/siteBillingMode'
import UserMenu from './UserMenu.vue'
import { FRAME_TARGETS, useDashboardFrame } from './dashboardFrame'

const route = useRoute()
const { t } = useI18n()
const { t: uiT } = useLocale()
const appStore = useAppStore()
const authStore = useAuthStore()
const adminSettingsStore = useAdminSettingsStore()
const colorMode = useSiteColorMode()
const frame = useDashboardFrame()

const user = computed(() => authStore.user)
const isAdminRoute = computed(() => route.path === '/admin' || route.path.startsWith('/admin/'))
const showHeaderBalance = computed(() => Boolean(user.value) && !(authStore.isAdmin && isAdminRoute.value))
const sidebarShowsBalanceCard = computed(
  () => Boolean(user.value) && !authStore.isAdmin && !authStore.isSimpleMode && !appStore.backendModeEnabled
)
const hideHeaderBalanceOnExpandedDesktop = computed(
  () => sidebarShowsBalanceCard.value && !appStore.sidebarCollapsed
)
const isMacPlatform = typeof navigator !== 'undefined' && /mac|iphone|ipad|ipod/i.test(navigator.platform || navigator.userAgent || '')
const sidebarShortcutText = isMacPlatform ? '⌘\\' : 'Ctrl+\\'
const sidebarCollapseTitle = computed(() => `${t('common.toggleMenu')} (${sidebarShortcutText})`)

const availableBalance = computed(() => Number(user.value?.balance || 0))
const frozenBalance = computed(() => Number(user.value?.frozen_balance || 0))
const totalBalance = computed(() => availableBalance.value + frozenBalance.value)
const balanceAvailableText = computed(() => t('common.availableBalance'))
const balanceFrozenText = computed(() => t('common.frozenBalance'))
const balanceTotalText = computed(() => t('common.totalBalance'))
const balanceFrozenLabel = computed(() => `${balanceFrozenText.value} ${formatHeaderMoney(frozenBalance.value)}`)
const quickRechargeHeading = computed(() => t('common.quickRecharge.heading'))

const headerRechargeLinks = computed(() => {
  if (!user.value || authStore.isAdmin || authStore.isSimpleMode || appStore.backendModeEnabled) return []
  const links: Array<{ to: string; label: string; icon: string; iconClass: string }> = []
  if (isFeatureFlagEnabled(FeatureFlags.payment)) {
    links.push({
      to: '/purchase',
      label: t('common.quickRecharge.online'),
      icon: 'i-kubai-credit-card',
      iconClass: 'text-primary',
    })
  }
  links.push({
    to: '/redeem',
    label: t('common.quickRecharge.redeemCode'),
    icon: 'i-kubai-gift',
    iconClass: 'text-violet-600 dark:text-violet-400',
  })
  if (isFeatureFlagEnabled(FeatureFlags.payment)) {
    links.push({
      to: '/orders',
      label: t('common.quickRecharge.billing'),
      icon: 'i-kubai-receipt',
      iconClass: 'text-toned',
    })
  }
  return links
})

const BALANCE_HOVER_OPEN_DELAY_MS = 500
const BALANCE_HOVER_CLOSE_DELAY_MS = 200
const headerBalanceRef = ref<HTMLElement | null>(null)
const balancePopoverOpen = ref(false)
const balancePopoverDismissed = ref(false)
let balanceOpenTimer: ReturnType<typeof setTimeout> | null = null
let balanceCloseTimer: ReturnType<typeof setTimeout> | null = null

function clearBalanceTimers() {
  if (balanceOpenTimer) {
    clearTimeout(balanceOpenTimer)
    balanceOpenTimer = null
  }
  if (balanceCloseTimer) {
    clearTimeout(balanceCloseTimer)
    balanceCloseTimer = null
  }
}

function cancelBalanceCloseTimer() {
  if (balanceCloseTimer) {
    clearTimeout(balanceCloseTimer)
    balanceCloseTimer = null
  }
}

function isFineHoverPointer(): boolean {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') return true
  return window.matchMedia('(hover: hover) and (pointer: fine)').matches
}

function onBalanceMouseEnter() {
  balancePopoverDismissed.value = false
  if (!isFineHoverPointer()) return
  cancelBalanceCloseTimer()
  if (balancePopoverOpen.value) return
  if (balanceOpenTimer) clearTimeout(balanceOpenTimer)
  balanceOpenTimer = setTimeout(() => {
    balanceOpenTimer = null
    balancePopoverOpen.value = true
  }, BALANCE_HOVER_OPEN_DELAY_MS)
}

function onBalanceMouseLeave() {
  if (balanceOpenTimer) {
    clearTimeout(balanceOpenTimer)
    balanceOpenTimer = null
  }
  if (!balancePopoverOpen.value) return
  cancelBalanceCloseTimer()
  balanceCloseTimer = setTimeout(() => {
    balanceCloseTimer = null
    balancePopoverOpen.value = false
  }, BALANCE_HOVER_CLOSE_DELAY_MS)
}

function onBalanceClick() {
  clearBalanceTimers()
  balancePopoverDismissed.value = false
  balancePopoverOpen.value = !balancePopoverOpen.value
}

function closeBalancePopover() {
  clearBalanceTimers()
  balancePopoverOpen.value = false
  balancePopoverDismissed.value = true
}

function onBalanceFocusOut(event: FocusEvent) {
  const related = event.relatedTarget as Node | null
  if (related && headerBalanceRef.value?.contains(related)) return
  onBalanceMouseLeave()
}

function handleDocumentPointerDown(event: PointerEvent) {
  if (!balancePopoverOpen.value) return
  const target = event.target as Node | null
  if (target && headerBalanceRef.value?.contains(target)) return
  balancePopoverOpen.value = false
}

onMounted(() => {
  if (typeof document !== 'undefined') {
    document.addEventListener('pointerdown', handleDocumentPointerDown)
  }
})

onBeforeUnmount(() => {
  clearBalanceTimers()
  if (typeof document !== 'undefined') {
    document.removeEventListener('pointerdown', handleDocumentPointerDown)
  }
})

function blurHeaderBalance() {
  clearBalanceTimers()
  balancePopoverOpen.value = false
  balancePopoverDismissed.value = true
  if (typeof document !== 'undefined' && document.activeElement instanceof HTMLElement) {
    document.activeElement.blur()
  }
}

const themeToggleLabel = computed(() =>
  colorMode.isDark.value ? uiT('colorMode.switchToLight') : uiT('colorMode.switchToDark')
)

const titleClaim = computed(() => frame?.titles.at(-1) ?? null)

const routeMetaKeys = computed(() =>
  resolveRouteMetaKeys(route, {
    billingMode: resolveSiteBillingMode(appStore.cachedPublicSettings),
  })
)

const routeTitle = computed(() => {
  if (route.name === 'CustomPage') {
    const id = route.params.id as string
    const publicItems = appStore.cachedPublicSettings?.custom_menu_items ?? []
    const menuItem = publicItems.find((item) => item.id === id)
      ?? (authStore.isAdmin ? adminSettingsStore.customMenuItems.find((item) => item.id === id) : undefined)
    if (menuItem?.label) return menuItem.label
  }
  const titleKey = routeMetaKeys.value.titleKey
  if (titleKey) {
    return t(titleKey)
  }
  return (route.meta.title as string) || ''
})

const pageTitle = computed(() => titleClaim.value?.text() || routeTitle.value)

function formatHeaderMoney(value: number) {
  if (!Number.isFinite(value)) return '$0.00'
  return `$${value.toFixed(2)}`
}
</script>

<style>
/* The toolbar row exists only while a page teleports something into it. */
.console-toolbar:not(:has(> .console-toolbar-start:not(:empty), > .console-toolbar-end:not(:empty))) {
  display: none;
}

.console-navbar-target:empty,
.console-navbar-trailing:empty,
.console-navbar-actions:empty,
.console-toolbar-start:empty,
.console-toolbar-end:empty {
  display: none;
}

.console-navbar-target {
  display: flex;
  min-width: 0;
  align-items: center;
  gap: 6px;
}

.console-navbar-trailing {
  display: flex;
  min-width: 0;
  align-items: center;
  gap: 8px;
  overflow: hidden;
  color: var(--ui-text-muted);
  font-size: 14px;
  white-space: nowrap;
}

.console-navbar-trailing:not(:has(.user-page-header__status)) {
  flex-shrink: 0;
  overflow: visible;
}

.console-navbar-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-inline-end: 4px;
}

.console-toolbar-start,
.console-toolbar-end {
  display: flex;
  min-width: 0;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.console-toolbar-end {
  margin-inline-start: auto;
}

.console-toolbar:has(> .console-toolbar-start .user-page-header__status) {
  flex-wrap: nowrap;
  gap: 8px;
}

.console-toolbar:has(> .console-toolbar-start .user-page-header__status) > .console-toolbar-start {
  flex: 1 1 0%;
  min-width: 0;
  overflow: hidden;
  flex-wrap: nowrap;
}

.console-toolbar:has(> .console-toolbar-start .user-page-header__status) > .console-toolbar-end {
  flex: 0 0 auto;
  flex-wrap: nowrap;
  gap: 6px;
}

@media (min-width: 640px) {
  :is(.console-navbar.console-navbar, .console-toolbar.console-toolbar) :is(.btn, .select-trigger, .date-picker-trigger) {
    min-height: 32px;
    padding: 5px 10px;
    gap: 6px;
    border-radius: calc(var(--ui-radius) * 1.5);
    font-size: 14px;
    line-height: 20px;
  }

  :is(.console-navbar.console-navbar, .console-toolbar.console-toolbar) .select-menu-trigger {
    min-height: 32px;
    padding-block: 5px;
    border-radius: calc(var(--ui-radius) * 1.5);
  }

  :is(.console-navbar.console-navbar, .console-toolbar.console-toolbar) .btn:has(> svg:only-child) {
    padding-inline: 6px;
  }
}

@media (max-width: 639px) {
  .console-navbar-actions:not(:empty) + .header-search {
    display: none;
  }
}

.console-navbar .header-bell > button {
  width: 32px;
  height: 32px;
  border-radius: calc(var(--ui-radius) * 1.5);
  color: var(--ui-text);
}

@media (hover: hover) and (pointer: fine) {
  .console-navbar .header-bell > button:hover {
    background: color-mix(in oklab, var(--ui-bg-elevated) 100%, transparent);
    color: var(--ui-text-highlighted);
    scale: none;
  }
}

.console-navbar .header-balance {
  min-height: 32px;
  padding: 0 10px;
  border-radius: calc(var(--ui-radius) * 1.5);
  box-shadow: inset 0 0 0 1px var(--ui-border-accented);
  font-size: 14px;
  font-variant-numeric: tabular-nums;
  cursor: default;
}

.console-navbar .header-balance:focus-visible {
  outline: 2px solid var(--ui-primary);
  outline-offset: 2px;
}

.console-navbar .header-balance-value {
  color: var(--ui-text-highlighted);
  font-weight: 600;
  white-space: nowrap;
}

.console-navbar .header-balance-frozen {
  padding: 0 6px;
  border-radius: var(--ui-radius);
  background: color-mix(in oklab, var(--ui-warning) 12%, transparent);
  color: var(--ui-warning);
  font-size: 12px;
  font-weight: 500;
  white-space: nowrap;
}

.console-navbar .header-balance-detail {
  position: absolute;
  top: 100%;
  right: 0;
  z-index: 50;
  display: none;
  width: 248px;
  max-width: calc(100dvw - 32px);
  margin-top: 8px;
  padding: 12px;
  border: 1px solid var(--ui-border);
  border-radius: calc(var(--ui-radius) * 1.5);
  background: var(--ui-bg);
  box-shadow: var(--app-shadow-popover);
  font-size: 12px;
  pointer-events: auto;
}

.console-navbar .header-balance-detail::before {
  content: '';
  position: absolute;
  inset: -10px 0 auto 0;
  height: 10px;
}

.console-navbar .header-balance.header-balance--open .header-balance-detail {
  display: block;
}

.console-navbar .header-balance.header-balance--dismissed .header-balance-detail {
  display: none;
}

@media (max-width: 639px) {
  .console-navbar {
    height: auto;
    min-height: calc(var(--ui-header-height) + env(safe-area-inset-top, 0px));
    padding-top: env(safe-area-inset-top, 0px);
  }

  .console-navbar [data-slot='title'] {
    min-width: 0;
    flex: 0 1 auto;
    overflow: hidden;
  }

  .console-navbar-trailing {
    flex-shrink: 0;
    overflow: visible;
  }

  .console-navbar .header-bell > button {
    width: 40px;
    height: 40px;
  }

  .console-toolbar > .console-toolbar-start {
    flex: 1 1 auto;
    max-width: 100%;
  }

  .console-toolbar > .console-toolbar-end {
    flex: 0 1 auto;
    max-width: 100%;
    margin-inline-start: auto;
    justify-content: flex-end;
  }

  .console-toolbar:not(:has(> .console-toolbar-start:not(:empty))) > .console-toolbar-end {
    flex: 1 1 100%;
    margin-inline-start: 0;
  }

  .console-navbar-actions {
    margin-inline-end: 0;
  }
}

@media (pointer: coarse) {
  .console-navbar :is(button, [role='button']),
  .console-navbar .header-bell > button {
    min-width: 44px;
    min-height: 44px;
  }
}
</style>

<template>
  <UPopover
    v-if="account"
    :open="isOpen"
    :content="popoverContentProps"
    :ui="{
      content:
        'account-action-menu-dropdown min-w-52 max-w-[calc(100vw-16px)] rounded-xl border border-default bg-default p-1 shadow-lg ring-0',
    }"
    @update:open="handlePopupVisibleChange"
  >
    <button
      ref="triggerRef"
      type="button"
      class="flex flex-col items-center gap-0.5 rounded-md p-1.5 text-muted transition-colors hover:bg-elevated hover:text-highlighted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/50"
      :aria-expanded="isOpen"
      aria-haspopup="menu"
      :aria-controls="isOpen ? menuId : undefined"
      :aria-label="t('common.more')"
      data-test="account-action-menu-trigger"
      @click.stop
      @keydown="handleTriggerKeydown"
    >
      <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5" aria-hidden="true">
        <path stroke-linecap="round" stroke-linejoin="round" d="M6.75 12a.75.75 0 11-1.5 0 .75.75 0 011.5 0zM12.75 12a.75.75 0 11-1.5 0 .75.75 0 011.5 0zM18.75 12a.75.75 0 11-1.5 0 .75.75 0 011.5 0z" />
      </svg>
      <span class="text-xs">{{ t('common.more') }}</span>
    </button>

    <template #content>
      <div
        :id="menuId"
        ref="menuListRef"
        role="menu"
        :aria-label="t('common.more')"
        class="account-action-menu-list max-h-[min(360px,calc(100vh-24px))] overflow-y-auto overscroll-contain"
        :style="dropdownContentStyle"
        @keydown="handleMenuKeydown"
      >
        <button
          type="button"
          role="menuitem"
          tabindex="-1"
          class="account-action-menu-option"
          @click="handleSelect('test')"
        >
          <Icon name="play" size="sm" class="shrink-0 text-emerald-600 dark:text-emerald-400" :stroke-width="2" />
          <span class="whitespace-nowrap">{{ t('admin.accounts.testConnection') }}</span>
        </button>

        <button
          type="button"
          role="menuitem"
          tabindex="-1"
          class="account-action-menu-option"
          @click="handleSelect('stats')"
        >
          <Icon name="chart" size="sm" class="shrink-0 text-primary" />
          <span class="whitespace-nowrap">{{ t('admin.accounts.viewStats') }}</span>
        </button>

        <button
          type="button"
          role="menuitem"
          tabindex="-1"
          class="account-action-menu-option"
          @click="handleSelect('schedule')"
        >
          <Icon name="clock" size="sm" class="shrink-0 text-amber-600 dark:text-amber-400" />
          <span class="whitespace-nowrap">{{ t('admin.scheduledTests.schedule') }}</span>
        </button>

        <button
          v-if="canDuplicate"
          type="button"
          role="menuitem"
          tabindex="-1"
          class="account-action-menu-option"
          @click="handleSelect('duplicate')"
        >
          <Icon name="copy" size="sm" class="shrink-0 text-sky-600 dark:text-sky-400" />
          <span class="whitespace-nowrap">{{ t('admin.accounts.duplicateAccount') }}</span>
        </button>

        <!-- 影子账号不持凭据:重授权/刷新 token 对其无效(后端拒绝),故隐藏(外审 G4)。 -->
        <template v-if="(account.type === 'oauth' || account.type === 'setup-token') && !isShadow">
          <button
            type="button"
            role="menuitem"
            tabindex="-1"
            class="account-action-menu-option text-primary"
            @click="handleSelect('reauth')"
          >
            <Icon name="link" size="sm" class="shrink-0 text-primary" />
            <span class="whitespace-nowrap">{{ t('admin.accounts.reAuthorize') }}</span>
          </button>

          <button
            type="button"
            role="menuitem"
            tabindex="-1"
            class="account-action-menu-option text-violet-600 dark:text-violet-400"
            :title="t('admin.accounts.refreshTokenHint')"
            @click="handleSelect('refresh-token')"
          >
            <Icon name="refresh" size="sm" class="shrink-0 text-violet-600 dark:text-violet-400" />
            <span class="whitespace-nowrap">{{ t('admin.accounts.refreshToken') }}</span>
          </button>
        </template>

        <button
          v-if="isOpenAIOAuthParent"
          type="button"
          role="menuitem"
          tabindex="-1"
          class="account-action-menu-option text-amber-600 dark:text-amber-400"
          @click="handleSelect('create-spark-shadow')"
        >
          <Icon name="sparkles" size="sm" class="shrink-0 text-amber-600 dark:text-amber-400" />
          <span class="whitespace-nowrap">{{ t('admin.accounts.createSparkShadow') }}</span>
        </button>

        <button
          v-if="supportsPrivacy"
          type="button"
          role="menuitem"
          tabindex="-1"
          class="account-action-menu-option text-emerald-600 dark:text-emerald-400"
          @click="handleSelect('set-privacy')"
        >
          <Icon name="shield" size="sm" class="shrink-0 text-emerald-600 dark:text-emerald-400" />
          <span class="whitespace-nowrap">{{ t('admin.accounts.setPrivacy') }}</span>
        </button>

        <div
          v-if="hasRecoverableState || hasQuotaLimit"
          role="separator"
          class="my-1 border-t border-default"
        />

        <button
          v-if="hasRecoverableState"
          type="button"
          role="menuitem"
          tabindex="-1"
          class="account-action-menu-option text-emerald-600 dark:text-emerald-400"
          @click="handleSelect('recover-state')"
        >
          <Icon name="sync" size="sm" class="shrink-0 text-emerald-600 dark:text-emerald-400" />
          <span class="whitespace-nowrap">{{ t('admin.accounts.recoverState') }}</span>
        </button>

        <button
          v-if="hasQuotaLimit"
          type="button"
          role="menuitem"
          tabindex="-1"
          class="account-action-menu-option text-teal-600 dark:text-teal-400"
          @click="handleSelect('reset-quota')"
        >
          <Icon name="refresh" size="sm" class="shrink-0 text-teal-600 dark:text-teal-400" />
          <span class="whitespace-nowrap">{{ t('admin.accounts.resetQuota') }}</span>
        </button>
      </div>
    </template>
  </UPopover>
</template>

<script setup lang="ts">
import { computed, nextTick, onUnmounted, ref, watch } from 'vue'
import UPopover from '@nuxt/ui/components/Popover.vue'
import { useI18n } from 'vue-i18n'
import { Icon } from '@/components/icons'
import type { Account } from '@/types'
import { supportsAccountQuota } from '@/utils/accountQuota'

type AccountActionEvent =
  | 'test'
  | 'stats'
  | 'schedule'
  | 'duplicate'
  | 'reauth'
  | 'refresh-token'
  | 'recover-state'
  | 'reset-quota'
  | 'set-privacy'
  | 'create-spark-shadow'

const props = withDefaults(
  defineProps<{
    account: Account | null
    popupVisible?: boolean
    defaultPopupVisible?: boolean
  }>(),
  {
    popupVisible: undefined,
    defaultPopupVisible: false,
  }
)

const emit = defineEmits<{
  (e: 'update:popupVisible', visible: boolean): void
  (e: 'close'): void
  (e: 'test', account: Account): void
  (e: 'stats', account: Account): void
  (e: 'schedule', account: Account): void
  (e: 'duplicate', account: Account): void
  (e: 'reauth', account: Account): void
  (e: 'refresh-token', account: Account): void
  (e: 'recover-state', account: Account): void
  (e: 'reset-quota', account: Account): void
  (e: 'set-privacy', account: Account): void
  (e: 'create-spark-shadow', account: Account): void
}>()

const { t } = useI18n()
const triggerRef = ref<HTMLButtonElement | null>(null)
const menuListRef = ref<HTMLElement | null>(null)
const internalOpen = ref(props.defaultPopupVisible)
const pendingFocusTarget = ref<'first' | 'last' | null>(null)

const isControlled = computed(() => props.popupVisible !== undefined)
const isOpen = computed(() => (isControlled.value ? Boolean(props.popupVisible) : internalOpen.value))
const menuId = computed(() => `account-action-menu-${props.account?.id ?? 'none'}`)

const popoverContentProps = {
  side: 'bottom' as const,
  align: 'end' as const,
  sideOffset: 4,
  collisionPadding: 8,
  avoidCollisions: true,
}

const dropdownContentStyle = computed(() => ({
  maxWidth: 'calc(100vw - 16px)',
  maxHeight: 'min(360px, calc(100vh - 16px))',
}))

const getMenuItems = (): HTMLElement[] => {
  if (!menuListRef.value) return []
  return Array.from(
    menuListRef.value.querySelectorAll<HTMLElement>('[role="menuitem"]:not([aria-disabled="true"])')
  )
}

const focusMenuItemAt = (index: number) => {
  const items = getMenuItems()
  if (items.length === 0) return
  const normalized = ((index % items.length) + items.length) % items.length
  items.forEach((item, idx) => {
    item.setAttribute('tabindex', idx === normalized ? '0' : '-1')
  })
  items[normalized].focus()
}

const flushPendingFocus = () => {
  if (!isOpen.value || !menuListRef.value || !pendingFocusTarget.value) return
  const target = pendingFocusTarget.value
  pendingFocusTarget.value = null
  const items = getMenuItems()
  if (items.length === 0) return
  focusMenuItemAt(target === 'last' ? items.length - 1 : 0)
}

const setOpen = (next: boolean) => {
  if (!next) {
    pendingFocusTarget.value = null
  }
  if (!isControlled.value) {
    internalOpen.value = next
  }
  emit('update:popupVisible', next)
  if (!next) {
    emit('close')
  }
}

const handlePopupVisibleChange = (visible: boolean) => {
  if (visible === isOpen.value) return
  setOpen(visible)
}

const openAndFocus = (target: 'first' | 'last') => {
  pendingFocusTarget.value = target
  if (isOpen.value) {
    void nextTick(flushPendingFocus)
  } else {
    setOpen(true)
  }
}

const handleTriggerKeydown = (event: KeyboardEvent) => {
  if (event.key === 'ArrowDown') {
    event.preventDefault()
    event.stopPropagation()
    openAndFocus('first')
    return
  }
  if (event.key === 'ArrowUp') {
    event.preventDefault()
    event.stopPropagation()
    openAndFocus('last')
    return
  }
  if (event.key === 'Enter' || event.key === ' ') {
    event.preventDefault()
    event.stopPropagation()
    if (isOpen.value) {
      setOpen(false)
    } else {
      openAndFocus('first')
    }
  }
}

const handleMenuKeydown = (event: KeyboardEvent) => {
  const items = getMenuItems()
  if (items.length === 0) return

  const activeEl = document.activeElement as HTMLElement | null
  const currentIndex = items.findIndex((item) => item === activeEl || item.contains(activeEl))

  if (event.key === 'ArrowDown') {
    event.preventDefault()
    event.stopPropagation()
    focusMenuItemAt(currentIndex === -1 ? 0 : currentIndex + 1)
    return
  }
  if (event.key === 'ArrowUp') {
    event.preventDefault()
    event.stopPropagation()
    focusMenuItemAt(currentIndex === -1 ? items.length - 1 : currentIndex - 1)
    return
  }
  if (event.key === 'Home') {
    event.preventDefault()
    event.stopPropagation()
    focusMenuItemAt(0)
    return
  }
  if (event.key === 'End') {
    event.preventDefault()
    event.stopPropagation()
    focusMenuItemAt(items.length - 1)
    return
  }
  if (event.key === 'Enter' || event.key === ' ') {
    if (currentIndex !== -1) {
      event.preventDefault()
      event.stopPropagation()
      items[currentIndex].click()
    }
    return
  }
  if (event.key === 'Escape') {
    event.preventDefault()
    event.stopPropagation()
    setOpen(false)
    void nextTick(() => {
      triggerRef.value?.focus()
    })
    return
  }
  if (event.key === 'Tab') {
    setOpen(false)
  }
}

const handleSelect = (action: AccountActionEvent) => {
  if (!props.account) return
  switch (action) {
    case 'test':
      emit('test', props.account)
      break
    case 'stats':
      emit('stats', props.account)
      break
    case 'schedule':
      emit('schedule', props.account)
      break
    case 'duplicate':
      emit('duplicate', props.account)
      break
    case 'reauth':
      emit('reauth', props.account)
      break
    case 'refresh-token':
      emit('refresh-token', props.account)
      break
    case 'recover-state':
      emit('recover-state', props.account)
      break
    case 'reset-quota':
      emit('reset-quota', props.account)
      break
    case 'set-privacy':
      emit('set-privacy', props.account)
      break
    case 'create-spark-shadow':
      emit('create-spark-shadow', props.account)
      break
  }
  setOpen(false)
}

const canDuplicate = computed(() => {
  if (!props.account || props.account.parent_account_id != null) return false
  return ['apikey', 'upstream', 'bedrock', 'service_account'].includes(props.account.type)
})

const isRateLimited = computed(() => {
  if (props.account?.rate_limit_reset_at && new Date(props.account.rate_limit_reset_at) > new Date()) {
    return true
  }
  const modelLimits = (props.account?.extra as Record<string, unknown> | undefined)?.model_rate_limits as
    | Record<string, { rate_limit_reset_at: string }>
    | undefined
  if (modelLimits) {
    const now = new Date()
    return Object.values(modelLimits).some(info => new Date(info.rate_limit_reset_at) > now)
  }
  return false
})

const isOverloaded = computed(() => props.account?.overload_until && new Date(props.account.overload_until) > new Date())
const isTempUnschedulable = computed(
  () => props.account?.temp_unschedulable_until && new Date(props.account.temp_unschedulable_until) > new Date()
)
const hasRecoverableState = computed(() => {
  return (
    props.account?.status === 'error' ||
    Boolean(isRateLimited.value) ||
    Boolean(isOverloaded.value) ||
    Boolean(isTempUnschedulable.value)
  )
})

const isAntigravityOAuth = computed(() => props.account?.platform === 'antigravity' && props.account?.type === 'oauth')
const isOpenAIOAuth = computed(() => props.account?.platform === 'openai' && props.account?.type === 'oauth')
// 影子账号(链接型,持 parent_account_id)不持凭据、type 不可变,凭据/隐私类操作对其无效。
const isShadow = computed(() => props.account?.parent_account_id != null)
// A "parent" OpenAI OAuth account is one that is NOT itself a shadow (parent_account_id == null)
const isOpenAIOAuthParent = computed(() => isOpenAIOAuth.value && !isShadow.value)
const supportsPrivacy = computed(() => (isAntigravityOAuth.value || isOpenAIOAuth.value) && !isShadow.value)
const hasQuotaLimit = computed(() => {
  return (
    supportsAccountQuota(props.account?.type) &&
    ((props.account?.quota_limit ?? 0) > 0 ||
      (props.account?.quota_daily_limit ?? 0) > 0 ||
      (props.account?.quota_weekly_limit ?? 0) > 0)
  )
})

const handleWindowKeydown = (event: KeyboardEvent) => {
  if (event.key !== 'Escape') return
  event.preventDefault()
  event.stopPropagation()
  setOpen(false)
  void nextTick(() => {
    triggerRef.value?.focus()
  })
}

const handleDocumentMousedown = (event: MouseEvent) => {
  const target = event.target as Node | null
  if (!target) return
  if (triggerRef.value?.contains(target) || menuListRef.value?.contains(target)) {
    return
  }
  setOpen(false)
}

watch(
  [isOpen, menuListRef],
  () => {
    if (isOpen.value && menuListRef.value && pendingFocusTarget.value) {
      void nextTick(flushPendingFocus)
    }
  },
  { flush: 'post' }
)

watch(
  isOpen,
  (visible) => {
    if (typeof window === 'undefined') return
    if (visible) {
      window.addEventListener('keydown', handleWindowKeydown)
      document.addEventListener('mousedown', handleDocumentMousedown)
    } else {
      window.removeEventListener('keydown', handleWindowKeydown)
      document.removeEventListener('mousedown', handleDocumentMousedown)
    }
  },
  { immediate: true }
)

onUnmounted(() => {
  if (typeof window !== 'undefined') {
    window.removeEventListener('keydown', handleWindowKeydown)
    document.removeEventListener('mousedown', handleDocumentMousedown)
  }
})
</script>

<style>
.account-action-menu-dropdown {
  max-width: calc(100vw - 16px);
  box-shadow: var(--app-shadow-popover);
}

.account-action-menu-option {
  display: flex;
  width: 100%;
  cursor: pointer;
  align-items: center;
  gap: 8px;
  border-radius: 8px;
  padding: 6px 10px;
  font-size: 0.875rem;
  line-height: 1.4;
  text-align: left;
  color: var(--ui-text);
  transition: background-color 140ms ease, color 140ms ease;
}

.account-action-menu-option:hover,
.account-action-menu-option:focus-visible,
.account-action-menu-option:focus {
  outline: none;
  background-color: var(--ui-bg-elevated);
}

.account-action-menu-option:focus-visible {
  box-shadow: inset 0 0 0 2px color-mix(in oklab, var(--ui-primary) 40%, transparent);
}
</style>

<template>
  <UDropdownMenu
    v-if="user && variant === 'sidebar'"
    :items="items"
    :content="menuContent"
    :ui="{ content: collapsed ? 'w-60 max-w-[calc(100dvw-1rem)]' : 'w-(--reka-dropdown-menu-trigger-width) min-w-60 max-w-[calc(100dvw-1rem)]' }"
  >
    <UButton
      data-test="user-menu"
      color="neutral"
      variant="ghost"
      block
      :square="collapsed"
      :avatar="avatar"
      :label="collapsed ? undefined : displayName"
      :trailing-icon="collapsed ? undefined : 'i-lucide-chevrons-up-down'"
      :title="collapsed ? displayName : undefined"
      :aria-label="t('common.userMenu')"
      class="user-menu-trigger data-[state=open]:bg-elevated"
      :ui="{ trailingIcon: 'text-dimmed', label: 'truncate' }"
    />

    <template #account>
      <span class="flex min-w-0 flex-col">
        <span class="flex min-w-0 items-center gap-1.5">
          <span class="truncate text-sm font-medium text-highlighted">{{ displayName }}</span>
          <UBadge color="neutral" variant="subtle" size="sm" class="shrink-0">
            {{ t('admin.users.roles.' + user.role) }}
          </UBadge>
        </span>
        <span v-if="user.email" class="truncate text-xs font-normal text-muted">{{ user.email }}</span>
      </span>
    </template>

    <template #theme-trigger-leading="{ ui }">
      <UIcon
        :name="MODE_ICONS[colorMode.preference.value]"
        data-slot="itemLeadingIcon"
        :class="ui.itemLeadingIcon()"
      />
    </template>

    <template #theme-mode-trailing="{ item, ui }">
      <UIcon
        v-if="colorMode.preference.value === (item as UserMenuDropdownItem).themeMode"
        name="i-kubai-check"
        data-slot="itemTrailingIcon"
        :class="ui.itemTrailingIcon()"
      />
    </template>

    <template #contact-label>
      <span class="flex min-w-0 items-center gap-1.5 text-xs font-normal text-muted">
        <UIcon name="i-kubai-lifebuoy" class="size-3.5 shrink-0" />
        <span class="shrink-0">{{ t('common.contactSupport') }}:</span>
        <a
          v-if="contactUrl"
          :href="contactUrl"
          target="_blank"
          rel="noopener noreferrer"
          class="truncate font-medium text-primary hover:underline"
          @click.stop
        >
          {{ contactInfo }}
        </a>
        <span v-else class="truncate font-medium text-default select-all" :title="contactInfo">{{ contactInfo }}</span>
      </span>
    </template>
  </UDropdownMenu>

  <!-- Phones / tablet navbar: bottom sheet drawer with inline theme & language controls
       (no horizontal nested submenus that clip offscreen on 390px viewports). -->
  <template v-else-if="user">
    <UButton
      data-test="user-menu"
      color="neutral"
      variant="ghost"
      square
      :avatar="avatar"
      :aria-label="t('common.userMenu')"
      class="header-user-button lg:hidden"
      @click="mobileDrawerOpen = true"
    />

    <UDrawer
      v-model:open="mobileDrawerOpen"
      :title="displayName"
      :description="user.email || undefined"
      :close="true"
      :ui="{
        overlay: 'z-[70]',
        content: 'z-[70] max-h-[90dvh]',
        body: 'space-y-4 overflow-y-auto overscroll-contain px-4 pb-[max(1rem,env(safe-area-inset-bottom))] pt-2'
      }"
    >
      <template #title>
        <span class="flex min-w-0 items-center gap-2">
          <span class="truncate">{{ displayName }}</span>
          <UBadge color="neutral" variant="subtle" size="sm" class="shrink-0">
            {{ t('admin.users.roles.' + user.role) }}
          </UBadge>
        </span>
      </template>

      <template #body>
        <div class="space-y-4" data-test="user-menu-mobile-sheet">
          <!-- Account balance (mobile header hides the navbar balance chip on <sm) -->
          <div class="rounded-xl border border-default bg-elevated/40 px-3.5 py-2.5 sm:hidden">
            <p class="text-xs text-muted">{{ t('common.balance') }}</p>
            <p class="text-base font-semibold tabular-nums text-highlighted">{{ formatMoney(availableBalance) }}</p>
            <p v-if="frozenBalance > 0" class="mt-0.5 text-xs tabular-nums text-warning">
              {{ t('common.frozenBalance') }} {{ formatMoney(frozenBalance) }}
            </p>
          </div>

          <!-- Primary account navigation -->
          <div class="space-y-1">
            <UButton
              v-for="link in mobileLinks"
              :key="link.to"
              color="neutral"
              variant="ghost"
              block
              :icon="link.icon"
              :label="link.label"
              class="min-h-11 justify-start gap-2.5 px-3"
              @click="navigateMobile(link.to)"
            />
          </div>

          <!-- Inline Theme preference -->
          <div class="space-y-2 border-t border-default pt-3">
            <span class="block text-xs font-medium text-muted">{{ uiT('dashboardSearch.theme') }}</span>
            <div class="grid grid-cols-3 gap-1.5" role="group" :aria-label="uiT('dashboardSearch.theme')">
              <UButton
                v-for="mode in THEME_MODE_OPTIONS"
                :key="mode"
                :color="colorMode.preference.value === mode ? 'primary' : 'neutral'"
                :variant="colorMode.preference.value === mode ? 'soft' : 'outline'"
                :icon="MODE_ICONS[mode]"
                :label="t(`themeConfig.modes.${mode}`)"
                :aria-pressed="colorMode.preference.value === mode ? 'true' : 'false'"
                class="min-h-11 justify-center text-xs"
                @click="colorMode.setPreference(mode)"
              />
            </div>
          </div>

          <!-- Inline Language preference (all 9 sub2api-us locales) -->
          <div class="space-y-2 border-t border-default pt-3">
            <span class="block text-xs font-medium text-muted">{{ t('nav.language') }}</span>
            <div class="grid grid-cols-2 gap-1.5" role="group" :aria-label="t('nav.language')">
              <UButton
                v-for="option in availableLocales"
                :key="option.code"
                :color="locale === option.code ? 'primary' : 'neutral'"
                :variant="locale === option.code ? 'soft' : 'outline'"
                :label="option.name"
                :aria-pressed="locale === option.code ? 'true' : 'false'"
                class="min-h-11 justify-center text-xs"
                @click="selectMobileLocale(option.code)"
              />
            </div>
          </div>

          <!-- Extras -->
          <div
            v-if="authStore.isAdmin || contactInfo || showOnboardingButton"
            class="space-y-1 border-t border-default pt-3"
          >
            <UButton
              v-if="authStore.isAdmin"
              color="neutral"
              variant="ghost"
              block
              icon="i-lucide-github"
              :label="t('nav.github')"
              to="https://github.com/Wei-Shaw/sub2api"
              target="_blank"
              rel="noopener noreferrer"
              class="min-h-11 justify-start gap-2.5 px-3"
              @click="mobileDrawerOpen = false"
            />
            <div
              v-if="contactInfo"
              class="flex min-h-11 items-center gap-2 px-3 text-xs text-muted"
            >
              <UIcon name="i-kubai-lifebuoy" class="size-4 shrink-0" />
              <span class="shrink-0">{{ t('common.contactSupport') }}:</span>
              <a
                v-if="contactUrl"
                :href="contactUrl"
                target="_blank"
                rel="noopener noreferrer"
                class="truncate font-medium text-primary hover:underline"
              >
                {{ contactInfo }}
              </a>
              <span v-else class="truncate font-medium text-default select-all" :title="contactInfo">{{ contactInfo }}</span>
            </div>
            <UButton
              v-if="showOnboardingButton"
              color="neutral"
              variant="ghost"
              block
              icon="i-kubai-circle-help"
              :label="t('onboarding.restartTour')"
              class="min-h-11 justify-start gap-2.5 px-3"
              @click="replayMobileTour"
            />
          </div>

          <!-- Logout -->
          <div class="border-t border-default pt-3">
            <UButton
              color="error"
              variant="soft"
              block
              icon="i-lucide-log-out"
              :label="t('nav.logout')"
              class="min-h-11 justify-center"
              @click="handleMobileLogout"
            />
          </div>
        </div>
      </template>
    </UDrawer>
  </template>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import type { DropdownMenuItem } from '@nuxt/ui'

type UserMenuDropdownItem = DropdownMenuItem & { themeMode?: ThemeMode }
import { useLocale } from '@nuxt/ui/composables/useLocale'
import { useAppStore, useAuthStore, useOnboardingStore } from '@/stores'
import { THEME_MODE_OPTIONS, useSiteColorMode, type ThemeMode } from '@/composables/useSiteTheme'
import { availableLocales, setLocale } from '@/i18n'
import { sanitizeUrl } from '@/utils/url'

const props = withDefaults(defineProps<{ variant?: 'sidebar' | 'header'; collapsed?: boolean }>(), {
  variant: 'sidebar',
  collapsed: false,
})

const { t, locale } = useI18n()
const { t: uiT } = useLocale()
const router = useRouter()
const appStore = useAppStore()
const authStore = useAuthStore()
const onboardingStore = useOnboardingStore()
const colorMode = useSiteColorMode()

const user = computed(() => authStore.user)
const displayName = computed(() => user.value?.username || user.value?.email?.split('@')[0] || '')
const userInitials = computed(() => {
  const source = user.value?.username || user.value?.email?.split('@')[0] || ''
  return source.substring(0, 2).toUpperCase()
})
const avatar = computed(() => ({
  src: user.value?.avatar_url?.trim() || undefined,
  alt: displayName.value,
  text: userInitials.value,
  size: props.variant === 'header' ? ('sm' as const) : undefined,
  class: 'bg-elevated text-highlighted ring-1 ring-inset ring-accented/70',
  ui: { fallback: 'text-[10px] leading-none font-semibold text-highlighted' },
}))
const availableBalance = computed(() => Number(user.value?.balance || 0))
const frozenBalance = computed(() => Number(user.value?.frozen_balance || 0))
const contactInfo = computed(() => (appStore.contactInfo || '').trim())
const contactUrl = computed(() => sanitizeUrl(contactInfo.value))
const showOnboardingButton = computed(() => !authStore.isSimpleMode && user.value?.role === 'admin')
const mobileDrawerOpen = ref(false)

const MODE_ICONS: Record<ThemeMode, string> = {
  system: 'i-kubai-monitor',
  light: 'i-kubai-sun',
  dark: 'i-kubai-moon',
}

const menuContent = computed(() => {
  if (props.variant === 'header') return { side: 'bottom' as const, align: 'end' as const }
  return props.collapsed
    ? { side: 'right' as const, align: 'end' as const, sideOffset: 8 }
    : { align: 'center' as const, collisionPadding: 12 }
})

const accountGroup = computed<DropdownMenuItem[]>(() => {
  const account: DropdownMenuItem[] = [{ type: 'label', label: displayName.value, slot: 'account' }]
  return account
})

const linksGroup = computed<DropdownMenuItem[]>(() => [
  { label: t('nav.profile'), icon: 'i-kubai-user', to: '/profile' },
  { label: t('nav.apiKeys'), icon: 'i-kubai-key', to: '/keys' },
])

const preferencesGroup = computed<DropdownMenuItem[]>(() => [
  {
    label: uiT('dashboardSearch.theme'),
    slot: 'theme-trigger' as const,
    children: THEME_MODE_OPTIONS.map((mode) => ({
      label: t(`themeConfig.modes.${mode}`),
      icon: MODE_ICONS[mode],
      slot: 'theme-mode' as const,
      themeMode: mode,
      onSelect: (event: Event) => {
        event.preventDefault()
        colorMode.setPreference(mode)
      },
    })),
  },
  {
    label: t('nav.language'),
    icon: 'i-lucide-languages',
    children: availableLocales.map((option) => ({
      type: 'checkbox' as const,
      label: option.name,
      checked: locale.value === option.code,
      onSelect: () => {
        if (locale.value !== option.code) void setLocale(option.code)
      },
    })),
  },
])

const extrasGroup = computed<DropdownMenuItem[]>(() => {
  const extras: DropdownMenuItem[] = []
  if (authStore.isAdmin) {
    extras.push({
      label: t('nav.github'),
      icon: 'i-lucide-github',
      to: 'https://github.com/Wei-Shaw/sub2api',
      target: '_blank',
      rel: 'noopener noreferrer',
    })
  }
  if (contactInfo.value) extras.push({ type: 'label', slot: 'contact' })
  if (showOnboardingButton.value) {
    extras.push({
      label: t('onboarding.restartTour'),
      icon: 'i-kubai-circle-help',
      onSelect: () => onboardingStore.replay(),
    })
  }
  return extras
})

const logoutGroup = computed<DropdownMenuItem[]>(() => [
  { label: t('nav.logout'), icon: 'i-lucide-log-out', color: 'error', onSelect: handleLogout },
])

const items = computed<DropdownMenuItem[][]>(() => [
  accountGroup.value,
  linksGroup.value,
  preferencesGroup.value,
  ...(extrasGroup.value.length ? [extrasGroup.value] : []),
  logoutGroup.value,
])

const mobileLinks = computed(() => [
  { label: t('nav.profile'), icon: 'i-kubai-user', to: '/profile' },
  { label: t('nav.apiKeys'), icon: 'i-kubai-key', to: '/keys' },
])

async function navigateMobile(path: string) {
  mobileDrawerOpen.value = false
  await router.push(path)
}

function selectMobileLocale(code: string) {
  if (locale.value !== code) void setLocale(code)
}

function replayMobileTour() {
  mobileDrawerOpen.value = false
  onboardingStore.replay()
}

async function handleMobileLogout() {
  mobileDrawerOpen.value = false
  await handleLogout()
}

async function handleLogout() {
  try {
    await authStore.logout()
  } catch (error) {
    console.error('Logout error:', error)
  }
  await router.push('/login')
}

function formatMoney(value: number) {
  if (!Number.isFinite(value)) return '$0.00'
  return `$${value.toFixed(2)}`
}
</script>

<style>
@media (max-width: 639px) {
  .header-user-button {
    min-width: 44px;
    min-height: 44px;
  }
}

@media (pointer: coarse) {
  .header-user-button {
    min-width: 44px;
    min-height: 44px;
  }
}
</style>

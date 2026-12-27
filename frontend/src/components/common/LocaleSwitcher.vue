<template>
  <div class="relative" ref="dropdownRef" @keydown.esc.stop="closeOnEscape">
    <button
      ref="trigger"
      type="button"
      @click="toggleDropdown"
      :disabled="switching"
      class="inline-flex items-center gap-1.5 rounded-lg px-2 py-1.5 text-sm font-medium text-muted transition-colors hover:bg-elevated hover:text-highlighted focus-visible:outline-2 focus-visible:outline-primary disabled:opacity-50"
      :title="currentLocale?.name"
      :aria-label="t('publicSite.nav.switchLanguage', { language: currentLocale?.name || currentLocaleCode })"
      :aria-expanded="isOpen"
      aria-haspopup="menu"
    >
      <Icon v-if="compact" name="globe" size="sm" />
      <template v-else>
        <span class="text-base leading-none">{{ currentLocale?.flag }}</span>
        <span class="hidden sm:inline">{{ currentLocale?.code.toUpperCase() }}</span>
      </template>
      <Icon
        v-if="!compact"
        name="chevronDown"
        size="xs"
        class="text-dimmed transition-transform duration-200"
        :class="{ 'rotate-180': isOpen }"
      />
    </button>

    <transition name="dropdown">
      <div
        v-show="isOpen"
        role="menu"
        :aria-label="t('publicSite.nav.switchLanguage', { language: currentLocale?.name || currentLocaleCode })"
        class="absolute right-0 z-50 mt-1.5 w-44 max-w-[calc(100vw-2rem)] overflow-hidden rounded-xl border border-default bg-default p-1 shadow-(--app-shadow-popover)"
      >
        <a
          v-for="option in availableLocales"
          :key="option.code"
          role="menuitem"
          :href="getLocaleHref(option.code)"
          :hreflang="localeTag(option)"
          :lang="localeTag(option)"
          :aria-current="option.code === currentLocaleCode ? 'true' : undefined"
          :aria-disabled="switching ? 'true' : undefined"
          @click="onLocaleClick($event, option.code)"
          class="flex w-full items-center gap-2 rounded-lg px-2.5 py-1.5 text-sm text-default no-underline transition-colors hover:bg-elevated hover:text-highlighted focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-primary"
          :class="{
            'bg-primary/10 font-medium text-primary':
              option.code === currentLocaleCode,
            'pointer-events-none opacity-60': switching
          }"
        >
          <span class="text-base leading-none" aria-hidden="true">{{ option.flag }}</span>
          <span class="truncate">{{ option.name }}</span>
          <Icon v-if="option.code === currentLocaleCode" name="check" size="sm" class="ml-auto shrink-0 text-primary" />
        </a>
      </div>
    </transition>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, inject, onMounted, onBeforeUnmount } from 'vue'
import { routeLocationKey } from 'vue-router'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { setLocale, availableLocales } from '@/i18n'
import { isLocaleCode, isPublicSeoPath, localizedPublicPath, type LocaleCode } from '@/i18n/localeConfig'

const props = withDefaults(defineProps<{ compact?: boolean; localePaths?: Partial<Record<LocaleCode, string>> }>(), { compact: false })

const { locale, t } = useI18n()
const injectedRoute = inject(routeLocationKey, null)

const isOpen = ref(false)
const dropdownRef = ref<HTMLElement | null>(null)
const switching = ref(false)
const trigger = ref<HTMLButtonElement | null>(null)
const locationTick = ref(0)

const currentLocaleCode = computed(() => locale.value)
const currentLocale = computed(() => availableLocales.find((l) => l.code === locale.value))

function localeTag(option: { code: string; tag?: string }): string {
  return option.tag || option.code
}

function currentLocationPath(): string {
  void injectedRoute?.fullPath
  void locationTick.value
  if (typeof window === 'undefined') return '/'
  return window.location.pathname + window.location.search + window.location.hash
}

function getLocaleHref(code: string): string {
  const articlePath = isLocaleCode(code) ? props.localePaths?.[code] : undefined
  if (articlePath) return articlePath
  const currentPath = currentLocationPath()
  if (typeof window !== 'undefined' && isPublicSeoPath(window.location.pathname, window.location.search)) {
    return localizedPublicPath(currentPath, code)
  }
  return currentPath
}

function toggleDropdown() {
  locationTick.value++
  isOpen.value = !isOpen.value
}

function closeOnEscape() {
  if (!isOpen.value) return
  isOpen.value = false
  trigger.value?.focus()
}

function isUnmodifiedLeftClick(event: MouseEvent): boolean {
  return (
    event.button === 0 &&
    !event.metaKey &&
    !event.ctrlKey &&
    !event.shiftKey &&
    !event.altKey
  )
}

async function onLocaleClick(event: MouseEvent, code: string) {
  if (!isUnmodifiedLeftClick(event)) {
    isOpen.value = false
    return
  }
  event.preventDefault()
  await selectLocale(code)
}

async function selectLocale(code: string) {
  if (switching.value) return
  const currentPath = currentLocationPath()
  const target = getLocaleHref(code)
  if (code === currentLocaleCode.value && target === currentPath) {
    isOpen.value = false
    return
  }
  switching.value = true
  try {
    await setLocale(code)
    isOpen.value = false
    if (target !== currentPath) window.location.assign(target)
    else window.location.reload()
  } finally {
    switching.value = false
  }
}

function handleClickOutside(event: MouseEvent) {
  if (dropdownRef.value && !dropdownRef.value.contains(event.target as Node)) {
    isOpen.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<style scoped>
.dropdown-enter-active,
.dropdown-leave-active {
  transition: opacity 140ms var(--motion-ease-out, cubic-bezier(0.23, 1, 0.32, 1)),
    transform 140ms var(--motion-ease-out, cubic-bezier(0.23, 1, 0.32, 1));
}

.dropdown-enter-from,
.dropdown-leave-to {
  opacity: 0;
  transform: scale(0.96) translateY(-4px);
}
</style>

<template>
  <div class="relative" ref="dropdownRef" @keydown.esc.stop="closeOnEscape">
    <button
      ref="trigger"
      type="button"
      @click="toggleDropdown"
      :disabled="switching"
      class="flex items-center gap-1.5 rounded-lg px-2 py-1.5 text-sm font-medium text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground"
      :title="currentLocale?.name"
      :aria-label="t('publicSite.nav.switchLanguage', { language: currentLocale?.name || currentLocaleCode })"
      :aria-expanded="isOpen"
    >
      <Icon v-if="compact" name="globe" size="sm" />
      <template v-else>
        <span class="text-base">{{ currentLocale?.flag }}</span>
        <span class="hidden sm:inline">{{ currentLocale?.code.toUpperCase() }}</span>
      </template>
      <Icon
        v-if="!compact"
        name="chevronDown"
        size="xs"
        class="text-gray-400 transition-transform duration-200"
        :class="{ 'rotate-180': isOpen }"
      />
    </button>

    <transition name="dropdown">
      <div
        v-if="isOpen"
        class="absolute right-0 z-50 mt-1 w-44 max-w-[calc(100vw-2rem)] overflow-hidden rounded-lg border border-border bg-popover p-1 shadow-lg"
      >
        <button
          v-for="locale in availableLocales"
          :key="locale.code"
          type="button"
          :lang="locale.tag"
          :aria-pressed="locale.code === currentLocaleCode"
          :disabled="switching"
          @click="selectLocale(locale.code)"
          class="flex w-full items-center gap-2 rounded-md px-2.5 py-1.5 text-sm text-popover-foreground transition-colors hover:bg-accent hover:text-accent-foreground"
          :class="{
            'bg-primary/10 font-medium text-primary':
              locale.code === currentLocaleCode
          }"
        >
          <span class="text-base">{{ locale.flag }}</span>
          <span>{{ locale.name }}</span>
          <Icon v-if="locale.code === currentLocaleCode" name="check" size="sm" class="ml-auto text-primary" />
        </button>
      </div>
    </transition>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { setLocale, availableLocales } from '@/i18n'
import { isLocaleCode, isPublicSeoPath, localizedPublicPath, type LocaleCode } from '@/i18n/localeConfig'

const props = withDefaults(defineProps<{ compact?: boolean; localePaths?: Partial<Record<LocaleCode, string>> }>(), { compact: false })

const { locale, t } = useI18n()

const isOpen = ref(false)
const dropdownRef = ref<HTMLElement | null>(null)
const switching = ref(false)
const trigger = ref<HTMLButtonElement | null>(null)

const currentLocaleCode = computed(() => locale.value)
const currentLocale = computed(() => availableLocales.find((l) => l.code === locale.value))

function toggleDropdown() {
  isOpen.value = !isOpen.value
}

function closeOnEscape() {
  if (!isOpen.value) return
  isOpen.value = false
  trigger.value?.focus()
}

async function selectLocale(code: string) {
  if (switching.value) return
  const currentPath = window.location.pathname + window.location.search + window.location.hash
  const articlePath = isLocaleCode(code) ? props.localePaths?.[code] : undefined
  const target = articlePath
    ?? (isPublicSeoPath(window.location.pathname, window.location.search)
      ? localizedPublicPath(currentPath, code)
      : currentPath)
  if (code === currentLocaleCode.value && target === currentPath) {
    isOpen.value = false
    return
  }
  switching.value = true
  try {
    await setLocale(code)
    isOpen.value = false
    // Reload the data so group names use the new Accept-Language header.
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
  transition: all 0.15s ease;
}

.dropdown-enter-from,
.dropdown-leave-to {
  opacity: 0;
  transform: scale(0.95) translateY(-4px);
}
</style>

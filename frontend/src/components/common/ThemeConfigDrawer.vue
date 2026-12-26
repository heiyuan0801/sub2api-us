<template>
  <UButton
    color="neutral"
    variant="ghost"
    size="sm"
    square
    icon="i-kubai-sliders"
    :aria-label="t('themeConfig.openSettings')"
    :title="t('themeConfig.openSettings')"
    @click="isOpen = true"
  />

  <USlideover
    v-model:open="isOpen"
    side="right"
    :title="t('themeConfig.title')"
    :description="t('themeConfig.description')"
    :ui="{
      content: 'max-w-[min(24rem,100vw)]',
      body: 'space-y-6',
      footer: 'border-t border-default bg-default'
    }"
  >
    <template #body>
      <!-- Appearance / Theme Mode -->
      <section class="space-y-2.5">
        <h3 class="text-xs font-medium text-muted">
          {{ t('themeConfig.appearance') }}
        </h3>
        <div class="grid grid-cols-3 gap-2.5" role="radiogroup" :aria-label="t('themeConfig.appearance')">
          <button
            v-for="item in modeOptions"
            :key="item.value"
            type="button"
            role="radio"
            :aria-checked="themeStore.mode === item.value"
            class="group flex flex-col items-center gap-1.5 rounded-lg p-1 text-left transition-colors focus-visible:outline-2 focus-visible:outline-primary"
            @click="themeStore.setMode(item.value)"
          >
            <div
              class="relative w-full overflow-hidden rounded-lg border transition-all"
              :class="
                themeStore.mode === item.value
                  ? 'border-primary ring-2 ring-primary'
                  : 'border-default group-hover:border-accented'
              "
            >
              <!-- System Split Wireframe -->
              <svg
                v-if="item.value === 'system'"
                viewBox="0 0 96 64"
                class="block h-auto w-full"
                aria-hidden="true"
              >
                <defs>
                  <clipPath id="theme-preview-left-half">
                    <rect x="0" y="0" width="48" height="64" />
                  </clipPath>
                  <clipPath id="theme-preview-right-half">
                    <rect x="48" y="0" width="48" height="64" />
                  </clipPath>
                </defs>
                <g clip-path="url(#theme-preview-left-half)">
                  <rect x="0" y="0" width="96" height="64" fill="#f6f6f7" />
                  <rect x="0" y="0" width="24" height="64" fill="#f0f0f0" />
                  <rect x="5" y="9" width="14" height="3.5" rx="1.5" fill="#2f63cf" />
                  <rect x="5" y="17" width="14" height="3" rx="1.5" fill="#707070" />
                  <rect x="5" y="23" width="11" height="3" rx="1.5" fill="#a3a3a3" />
                  <rect x="30" y="9" width="24" height="5" rx="2" fill="#e8e8e8" />
                  <rect x="30" y="19" width="58" height="16" rx="3" fill="#fcfcfc" stroke="#e8e8e8" stroke-width="1" />
                  <rect x="30" y="40" width="58" height="16" rx="3" fill="#fcfcfc" stroke="#e8e8e8" stroke-width="1" />
                </g>
                <g clip-path="url(#theme-preview-right-half)">
                  <rect x="0" y="0" width="96" height="64" fill="#090909" />
                  <rect x="30" y="9" width="24" height="5" rx="2" fill="#2a2a2e" />
                  <rect x="30" y="19" width="58" height="16" rx="3" fill="#121213" stroke="#2a2a2e" stroke-width="1" />
                  <rect x="30" y="40" width="58" height="16" rx="3" fill="#121213" stroke="#2a2a2e" stroke-width="1" />
                  <rect x="56" y="25" width="22" height="3" rx="1.5" fill="#75757a" />
                  <rect x="56" y="46" width="16" height="3" rx="1.5" fill="#75757a" />
                </g>
                <line x1="48" y1="0" x2="48" y2="64" stroke="#8e8e93" stroke-opacity="0.5" stroke-width="1" />
              </svg>

              <!-- Light Wireframe -->
              <svg
                v-else-if="item.value === 'light'"
                viewBox="0 0 96 64"
                class="block h-auto w-full"
                aria-hidden="true"
              >
                <rect x="0" y="0" width="96" height="64" fill="#f6f6f7" />
                <rect x="0" y="0" width="24" height="64" fill="#f0f0f0" />
                <rect x="5" y="9" width="14" height="3.5" rx="1.5" fill="#2f63cf" />
                <rect x="5" y="17" width="14" height="3" rx="1.5" fill="#707070" />
                <rect x="5" y="23" width="11" height="3" rx="1.5" fill="#a3a3a3" />
                <rect x="5" y="29" width="13" height="3" rx="1.5" fill="#a3a3a3" />
                <rect x="30" y="9" width="26" height="4.5" rx="2" fill="#d9d9d9" />
                <rect x="30" y="19" width="58" height="16" rx="3" fill="#fcfcfc" stroke="#e8e8e8" stroke-width="1" />
                <rect x="35" y="24" width="20" height="3" rx="1.5" fill="#8e8e93" />
                <rect x="35" y="29" width="32" height="2.5" rx="1.25" fill="#e8e8e8" />
                <rect x="30" y="40" width="27" height="16" rx="3" fill="#fcfcfc" stroke="#e8e8e8" stroke-width="1" />
                <rect x="61" y="40" width="27" height="16" rx="3" fill="#fcfcfc" stroke="#e8e8e8" stroke-width="1" />
              </svg>

              <!-- Dark Wireframe (Matte Carbon) -->
              <svg
                v-else
                viewBox="0 0 96 64"
                class="block h-auto w-full"
                aria-hidden="true"
              >
                <rect x="0" y="0" width="96" height="64" fill="#090909" />
                <rect x="0" y="0" width="24" height="64" fill="#0c0c0c" />
                <line x1="24" y1="0" x2="24" y2="64" stroke="#2a2a2e" stroke-width="1" />
                <rect x="5" y="9" width="14" height="3.5" rx="1.5" fill="#61a3f5" />
                <rect x="5" y="17" width="14" height="3" rx="1.5" fill="#525257" />
                <rect x="5" y="23" width="11" height="3" rx="1.5" fill="#3a3a3f" />
                <rect x="5" y="29" width="13" height="3" rx="1.5" fill="#3a3a3f" />
                <rect x="30" y="9" width="26" height="4.5" rx="2" fill="#2a2a2e" />
                <rect x="30" y="19" width="58" height="16" rx="3" fill="#121213" stroke="#2a2a2e" stroke-width="1" />
                <rect x="35" y="24" width="20" height="3" rx="1.5" fill="#75757a" />
                <rect x="35" y="29" width="32" height="2.5" rx="1.25" fill="#27272b" />
                <rect x="30" y="40" width="27" height="16" rx="3" fill="#121213" stroke="#2a2a2e" stroke-width="1" />
                <rect x="61" y="40" width="27" height="16" rx="3" fill="#121213" stroke="#2a2a2e" stroke-width="1" />
              </svg>

              <span
                v-if="themeStore.mode === item.value"
                class="absolute right-1.5 top-1.5 inline-flex size-4 items-center justify-center rounded-full bg-primary text-inverted"
              >
                <UIcon name="i-kubai-check" class="size-2.5" aria-hidden="true" />
              </span>
            </div>
            <span
              class="text-xs transition-colors"
              :class="
                themeStore.mode === item.value
                  ? 'font-medium text-highlighted'
                  : 'text-muted group-hover:text-highlighted'
              "
            >
              {{ item.label }}
            </span>
          </button>
        </div>
      </section>

      <!-- Color Preset -->
      <section class="space-y-2.5">
        <h3 class="text-xs font-medium text-muted">
          {{ t('themeConfig.colorPreset') }}
        </h3>
        <div class="grid grid-cols-3 gap-2" role="radiogroup" :aria-label="t('themeConfig.colorPreset')">
          <button
            v-for="item in presetOptions"
            :key="item.value"
            type="button"
            role="radio"
            :aria-checked="themeStore.preset === item.value"
            class="flex items-center gap-2 rounded-lg border px-2.5 py-2 text-left transition-colors focus-visible:outline-2 focus-visible:outline-primary"
            :class="
              themeStore.preset === item.value
                ? 'border-primary bg-elevated text-highlighted ring-1 ring-primary/30'
                : 'border-default bg-default text-muted hover:border-accented hover:bg-elevated/60 hover:text-highlighted'
            "
            @click="themeStore.setPreset(item.value)"
          >
            <span
              class="relative inline-flex size-4 shrink-0 items-center justify-center rounded-full border border-black/10 dark:border-white/15"
              :style="{ background: item.swatch }"
              aria-hidden="true"
            >
              <UIcon
                v-if="themeStore.preset === item.value"
                name="i-kubai-check"
                class="size-2.5"
                :class="item.checkColorClass"
              />
            </span>
            <span class="min-w-0 truncate text-xs font-medium">
              {{ item.label }}
            </span>
          </button>
        </div>
      </section>

      <!-- Border Radius -->
      <section class="space-y-2.5">
        <h3 class="text-xs font-medium text-muted">
          {{ t('themeConfig.radius') }}
        </h3>
        <div class="grid grid-cols-4 gap-2" role="radiogroup" :aria-label="t('themeConfig.radius')">
          <button
            v-for="item in radiusOptions"
            :key="item.value"
            type="button"
            role="radio"
            :aria-checked="themeStore.radius === item.value"
            class="flex flex-col items-center justify-center gap-1 rounded-lg border px-2 py-2 text-xs transition-colors focus-visible:outline-2 focus-visible:outline-primary"
            :class="
              themeStore.radius === item.value
                ? 'border-primary bg-elevated font-medium text-highlighted ring-1 ring-primary/30'
                : 'border-default bg-default text-muted hover:border-accented hover:bg-elevated/60 hover:text-highlighted'
            "
            @click="themeStore.setRadius(item.value)"
          >
            <span
              class="block size-4 border-l-2 border-t-2 border-current"
              :style="{ borderTopLeftRadius: item.previewRadius }"
              aria-hidden="true"
            />
            <span>{{ item.label }}</span>
          </button>
        </div>
      </section>

      <!-- Font -->
      <section class="space-y-2.5">
        <h3 class="text-xs font-medium text-muted">
          {{ t('themeConfig.font') }}
        </h3>
        <div class="grid grid-cols-3 gap-2" role="radiogroup" :aria-label="t('themeConfig.font')">
          <button
            v-for="item in fontOptions"
            :key="item.value"
            type="button"
            role="radio"
            :aria-checked="themeStore.font === item.value"
            class="flex flex-col items-center justify-center gap-1 rounded-lg border px-2.5 py-2 transition-colors focus-visible:outline-2 focus-visible:outline-primary"
            :class="
              themeStore.font === item.value
                ? 'border-primary bg-elevated font-medium text-highlighted ring-1 ring-primary/30'
                : 'border-default bg-default text-muted hover:border-accented hover:bg-elevated/60 hover:text-highlighted'
            "
            @click="themeStore.setFont(item.value)"
          >
            <span
              class="text-base leading-none font-semibold text-highlighted"
              :style="{ fontFamily: item.fontFamily }"
              aria-hidden="true"
            >
              Aa
            </span>
            <span class="text-xs">{{ item.label }}</span>
          </button>
        </div>
      </section>

      <!-- Sidebar Style -->
      <section v-if="showLayoutOptions" class="space-y-2.5">
        <h3 class="text-xs font-medium text-muted">
          {{ t('themeConfig.sidebarStyle') }}
        </h3>
        <div class="grid grid-cols-3 gap-2.5" role="radiogroup" :aria-label="t('themeConfig.sidebarStyle')">
          <button
            v-for="item in sidebarOptions"
            :key="item.value"
            type="button"
            role="radio"
            :aria-checked="themeStore.sidebarVariant === item.value"
            class="group flex flex-col items-center gap-1.5 rounded-lg p-1 text-left transition-colors focus-visible:outline-2 focus-visible:outline-primary"
            @click="themeStore.setSidebarVariant(item.value)"
          >
            <div
              class="relative w-full overflow-hidden rounded-lg border bg-muted transition-all"
              :class="
                themeStore.sidebarVariant === item.value
                  ? 'border-primary ring-2 ring-primary'
                  : 'border-default group-hover:border-accented'
              "
            >
              <svg
                v-if="item.value === 'inset'"
                viewBox="0 0 96 64"
                class="block h-auto w-full text-muted"
                aria-hidden="true"
              >
                <rect x="0" y="0" width="96" height="64" fill="var(--app-sidebar-bg)" />
                <rect x="6" y="10" width="14" height="3.5" rx="1.5" fill="var(--ui-primary)" />
                <rect x="6" y="18" width="13" height="2.5" rx="1.25" fill="currentColor" fill-opacity="0.45" />
                <rect x="6" y="24" width="10" height="2.5" rx="1.25" fill="currentColor" fill-opacity="0.3" />
                <rect x="6" y="30" width="12" height="2.5" rx="1.25" fill="currentColor" fill-opacity="0.3" />
                <rect x="25" y="5" width="66" height="54" rx="6" fill="var(--app-page-bg)" stroke="var(--ui-border)" stroke-width="1.2" />
                <line x1="25" y1="15" x2="91" y2="15" stroke="var(--ui-border)" stroke-width="1" />
                <rect x="31" y="21" width="24" height="12" rx="2.5" fill="var(--ui-bg)" />
                <rect x="59" y="21" width="26" height="12" rx="2.5" fill="var(--ui-bg)" />
                <rect x="31" y="37" width="54" height="16" rx="2.5" fill="var(--ui-bg)" />
              </svg>

              <svg
                v-else-if="item.value === 'floating'"
                viewBox="0 0 96 64"
                class="block h-auto w-full text-muted"
                aria-hidden="true"
              >
                <rect x="0" y="0" width="96" height="64" fill="var(--app-page-bg)" />
                <rect x="5" y="5" width="20" height="54" rx="5" fill="var(--app-sidebar-bg)" stroke="var(--ui-border)" stroke-width="1.2" />
                <rect x="9" y="11" width="12" height="3.5" rx="1.5" fill="var(--ui-primary)" />
                <rect x="9" y="19" width="11" height="2.5" rx="1.25" fill="currentColor" fill-opacity="0.45" />
                <rect x="9" y="25" width="9" height="2.5" rx="1.25" fill="currentColor" fill-opacity="0.3" />
                <rect x="9" y="31" width="10" height="2.5" rx="1.25" fill="currentColor" fill-opacity="0.3" />
                <line x1="30" y1="14" x2="92" y2="14" stroke="var(--ui-border)" stroke-width="1" />
                <rect x="31" y="20" width="27" height="14" rx="2.5" fill="var(--ui-bg)" />
                <rect x="62" y="20" width="28" height="14" rx="2.5" fill="var(--ui-bg)" />
                <rect x="31" y="38" width="59" height="18" rx="2.5" fill="var(--ui-bg)" />
              </svg>

              <svg
                v-else
                viewBox="0 0 96 64"
                class="block h-auto w-full text-muted"
                aria-hidden="true"
              >
                <rect x="0" y="0" width="96" height="64" fill="var(--app-page-bg)" />
                <rect x="0" y="0" width="24" height="64" fill="var(--app-sidebar-bg)" />
                <line x1="24" y1="0" x2="24" y2="64" stroke="var(--ui-border)" stroke-width="1.2" />
                <rect x="5" y="10" width="14" height="3.5" rx="1.5" fill="var(--ui-primary)" />
                <rect x="5" y="18" width="13" height="2.5" rx="1.25" fill="currentColor" fill-opacity="0.45" />
                <rect x="5" y="24" width="10" height="2.5" rx="1.25" fill="currentColor" fill-opacity="0.3" />
                <rect x="5" y="30" width="12" height="2.5" rx="1.25" fill="currentColor" fill-opacity="0.3" />
                <line x1="24" y1="14" x2="96" y2="14" stroke="var(--ui-border)" stroke-width="1" />
                <rect x="30" y="20" width="28" height="14" rx="2.5" fill="var(--ui-bg)" />
                <rect x="62" y="20" width="28" height="14" rx="2.5" fill="var(--ui-bg)" />
                <rect x="30" y="38" width="60" height="18" rx="2.5" fill="var(--ui-bg)" />
              </svg>

              <span
                v-if="themeStore.sidebarVariant === item.value"
                class="absolute right-1.5 top-1.5 inline-flex size-4 items-center justify-center rounded-full bg-primary text-inverted"
              >
                <UIcon name="i-kubai-check" class="size-2.5" aria-hidden="true" />
              </span>
            </div>
            <span
              class="text-xs transition-colors"
              :class="
                themeStore.sidebarVariant === item.value
                  ? 'font-medium text-highlighted'
                  : 'text-muted group-hover:text-highlighted'
              "
            >
              {{ item.label }}
            </span>
          </button>
        </div>
      </section>
    </template>

    <template #footer>
      <UButton
        color="neutral"
        variant="outline"
        block
        icon="i-kubai-rotate-ccw"
        :label="t('themeConfig.reset')"
        @click="themeStore.resetAll()"
      />
    </template>
  </USlideover>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  useThemeStore,
  type SidebarVariant,
  type ThemeFont,
  type ThemeMode,
  type ThemePreset,
  type ThemeRadius,
} from '@/stores/theme'

const props = withDefaults(
  defineProps<{
    showLayoutOptions?: boolean
  }>(),
  {
    showLayoutOptions: true,
  },
)

const { t } = useI18n()
const themeStore = useThemeStore()

const localOpen = ref(false)
const isOpen = computed({
  get: () => (props.showLayoutOptions ? themeStore.configDrawerOpen : localOpen.value),
  set: (value: boolean) => {
    if (props.showLayoutOptions) {
      themeStore.setConfigDrawerOpen(value)
    } else {
      localOpen.value = value
    }
  },
})

const modeOptions = computed<Array<{ value: ThemeMode; label: string }>>(() => [
  { value: 'system', label: t('themeConfig.modes.system') },
  { value: 'light', label: t('themeConfig.modes.light') },
  { value: 'dark', label: t('themeConfig.modes.dark') },
])

const presetOptions = computed<
  Array<{ value: ThemePreset; label: string; swatch: string; checkColorClass: string }>
>(() => [
  {
    value: 'default',
    label: t('themeConfig.presets.default'),
    swatch: '#2f63cf',
    checkColorClass: 'text-white',
  },
  {
    value: 'anthropic',
    label: t('themeConfig.presets.anthropic'),
    swatch: 'hsl(15 63% 54%)',
    checkColorClass: 'text-white',
  },
  {
    value: 'rose-garden',
    label: t('themeConfig.presets.roseGarden'),
    swatch: 'hsl(346 77% 52%)',
    checkColorClass: 'text-white',
  },
  {
    value: 'lake-view',
    label: t('themeConfig.presets.lakeView'),
    swatch: 'hsl(162 72% 40%)',
    checkColorClass: 'text-white',
  },
  {
    value: 'sunset-glow',
    label: t('themeConfig.presets.sunsetGlow'),
    swatch: 'hsl(18 82% 52%)',
    checkColorClass: 'text-white',
  },
  {
    value: 'forest-whisper',
    label: t('themeConfig.presets.forestWhisper'),
    swatch: 'hsl(145 55% 38%)',
    checkColorClass: 'text-white',
  },
  {
    value: 'ocean-breeze',
    label: t('themeConfig.presets.oceanBreeze'),
    swatch: 'hsl(221 83% 53%)',
    checkColorClass: 'text-white',
  },
  {
    value: 'lavender-dream',
    label: t('themeConfig.presets.lavenderDream'),
    swatch: 'hsl(263 70% 54%)',
    checkColorClass: 'text-white',
  },
  {
    value: 'neutral',
    label: t('themeConfig.presets.neutral'),
    swatch: themeStore.isDark ? '#ededef' : '#2a2a2a',
    checkColorClass: themeStore.isDark ? 'text-neutral-900' : 'text-white',
  },
])

const radiusOptions = computed<
  Array<{ value: ThemeRadius; label: string; previewRadius: string }>
>(() => [
  { value: 'none', label: t('themeConfig.radiusOptions.none'), previewRadius: '0px' },
  { value: 'sm', label: t('themeConfig.radiusOptions.sm'), previewRadius: '4px' },
  { value: 'md', label: t('themeConfig.radiusOptions.md'), previewRadius: '7px' },
  { value: 'lg', label: t('themeConfig.radiusOptions.lg'), previewRadius: '11px' },
])

const fontOptions = computed<Array<{ value: ThemeFont; label: string; fontFamily: string }>>(() => [
  {
    value: 'system',
    label: t('themeConfig.fontOptions.system'),
    fontFamily: "system-ui, -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif",
  },
  {
    value: 'sans',
    label: t('themeConfig.fontOptions.sans'),
    fontFamily: "'Inter', -apple-system, BlinkMacSystemFont, 'PingFang SC', 'Segoe UI', sans-serif",
  },
  {
    value: 'serif',
    label: t('themeConfig.fontOptions.serif'),
    fontFamily: "Georgia, 'Songti SC', 'Noto Serif SC', 'STSong', serif",
  },
])

const sidebarOptions = computed<Array<{ value: SidebarVariant; label: string }>>(() => [
  { value: 'inset', label: t('themeConfig.sidebarVariants.inset') },
  { value: 'floating', label: t('themeConfig.sidebarVariants.floating') },
  { value: 'sidebar', label: t('themeConfig.sidebarVariants.sidebar') },
])
</script>

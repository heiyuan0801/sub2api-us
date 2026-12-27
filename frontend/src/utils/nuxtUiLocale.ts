import { computed, shallowReactive, watch, type Ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { Locale, Messages } from '@nuxt/ui'
import en from '@nuxt/ui/runtime/locale/en.js'

type NuxtUiLocale = Locale<Messages>

const localeLoaders: Record<string, () => Promise<{ default: unknown }>> = {
  zh: () => import('@nuxt/ui/runtime/locale/zh_cn.js'),
  'zh-TW': () => import('@nuxt/ui/runtime/locale/zh_tw.js'),
  ja: () => import('@nuxt/ui/runtime/locale/ja.js'),
  ko: () => import('@nuxt/ui/runtime/locale/ko.js'),
  es: () => import('@nuxt/ui/runtime/locale/es.js'),
  fr: () => import('@nuxt/ui/runtime/locale/fr.js'),
  de: () => import('@nuxt/ui/runtime/locale/de.js'),
  'pt-BR': () => import('@nuxt/ui/runtime/locale/pt_br.js'),
}

const loadedLocales = shallowReactive<Record<string, NuxtUiLocale>>({
  en: en as NuxtUiLocale,
})
const inFlight = new Map<string, Promise<void>>()

function ensureNuxtUiLocale(code: string): void {
  if (loadedLocales[code] || inFlight.has(code)) return
  const loader = localeLoaders[code]
  if (!loader) return

  const promise = loader()
    .then((mod) => {
      loadedLocales[code] = mod.default as NuxtUiLocale
    })
    .catch(() => {
      // Fallback to `en` if a locale chunk fails to load.
    })
    .finally(() => {
      inFlight.delete(code)
    })

  inFlight.set(code, promise)
}

/** Called inside setup so the computed belongs to the active application instance. */
export function useNuxtUiLocale(localeRef?: Ref<string>) {
  const activeLocale = localeRef ?? useI18n().locale

  watch(
    () => String(activeLocale.value),
    (locale) => {
      ensureNuxtUiLocale(locale)
    },
    { immediate: true },
  )

  return computed<NuxtUiLocale>(() => {
    const current = String(activeLocale.value)
    return loadedLocales[current] ?? (en as NuxtUiLocale)
  })
}

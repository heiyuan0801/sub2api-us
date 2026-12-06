import type { ArcoLang } from '@arco-design/web-vue/es/locale/interface'
import enUS from '@arco-design/web-vue/es/locale/lang/en-us'

// Base Arco design tokens + shared button/input CSS loaded before Tailwind utilities
// so lazy route chunks deduplicate base styles without clobbering preflight order.
import '@arco-design/web-vue/es/style/index.css'
import '@arco-design/web-vue/es/button/style/css.js'
import '@arco-design/web-vue/es/input/style/css.js'

const localeLoaders: Record<string, () => Promise<{ default: ArcoLang }>> = {
  zh: () => import('@arco-design/web-vue/es/locale/lang/zh-cn'),
  'zh-TW': () => import('@arco-design/web-vue/es/locale/lang/zh-tw'),
  ja: () => import('@arco-design/web-vue/es/locale/lang/ja-jp'),
  ko: () => import('@arco-design/web-vue/es/locale/lang/ko-kr'),
  es: () => import('@arco-design/web-vue/es/locale/lang/es-es'),
  fr: () => import('@arco-design/web-vue/es/locale/lang/fr-fr'),
  de: () => import('@arco-design/web-vue/es/locale/lang/de-de'),
  'pt-BR': () => import('@arco-design/web-vue/es/locale/lang/pt-pt'),
}

const loadedLocales = new Map<string, ArcoLang>([['en', enUS]])
const inFlightLocales = new Map<string, Promise<ArcoLang>>()

export const defaultArcoLocale: ArcoLang = enUS

export async function loadArcoLocale(locale: string): Promise<ArcoLang> {
  const cached = loadedLocales.get(locale)
  if (cached) return cached

  const loader = localeLoaders[locale]
  if (!loader) return enUS

  const pending = inFlightLocales.get(locale)
  if (pending) return pending

  const promise = loader()
    .then(({ default: resolved }) => {
      loadedLocales.set(locale, resolved)
      return resolved
    })
    .catch(() => enUS)
    .finally(() => {
      inFlightLocales.delete(locale)
    })

  inFlightLocales.set(locale, promise)
  return promise
}

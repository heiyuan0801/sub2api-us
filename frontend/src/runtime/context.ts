import type { AxiosAdapter, AxiosInstance } from 'axios'
import type { Router } from 'vue-router'
import type { Ref, ShallowRef } from 'vue'
import type { SiteThemeSettings, ThemeMode } from '../theme/settings'

export interface DialogLayerState {
  minimum: () => number
}

/** Standalone SPA runtime context (no SSR request context). */
export interface AppRuntimeContext {
  apiAdapter?: AxiosAdapter
  apiClient?: AxiosInstance
  cookieSession: boolean
  router?: Router
  siteTheme?: Ref<SiteThemeSettings>
  visitorMode?: Ref<ThemeMode | null>
  dialogLayers?: ShallowRef<DialogLayerState[]>
}

export function getAppRuntimeContext(): AppRuntimeContext | undefined {
  return undefined
}

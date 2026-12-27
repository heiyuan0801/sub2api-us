import type { ComputedRef, InjectionKey } from 'vue'

export interface TabsContext {
  activeValue: ComputedRef<string | number | undefined>
  activationMode: ComputedRef<'automatic' | 'manual'>
  selectTab: (value: string | number) => void
  baseId: string
}

export const TABS_CONTEXT_KEY: InjectionKey<TabsContext> = Symbol('ui-tabs')

export { default as Tabs } from './Tabs.vue'
export { default as TabsContent } from './TabsContent.vue'
export { default as TabsList } from './TabsList.vue'
export { default as TabsTrigger } from './TabsTrigger.vue'

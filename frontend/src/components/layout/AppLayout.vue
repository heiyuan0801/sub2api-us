<template>
  <slot v-if="shellHost" />
  <div
    v-else
    class="console-frame"
    :class="[isConsoleSignal ? 'console-signal' : '', { 'signal-admin': isAdminSignal, 'signal-nav-collapsed': sidebarCollapsed }]"
  >
    <UDashboardGroup unit="rem" storage="local" storage-key="app-console">
      <AppSidebar />

      <UDashboardPanel id="console" class="console-panel" :ui="{ body: 'console-panel-body' }">
        <template #header>
          <AppHeader />
        </template>

        <template #body>
          <main ref="mainRef" class="signal-main">
            <slot />
          </main>
        </template>
      </UDashboardPanel>

      <ConsoleNavigationSearch />
    </UDashboardGroup>
  </div>
</template>

<script lang="ts">
// Track active console-signal shell hosts so `body.has-console-signal` stays accurate across
// overlapping transitions/tests without resorting to root `body:has(.console-signal)` queries.
const activeConsoleSignalHosts = new Set<symbol>()

function syncConsoleSignalBodyClass() {
  if (typeof document === 'undefined' || !document.body) return
  document.body.classList.toggle('has-console-signal', activeConsoleSignalHosts.size > 0)
}
</script>

<script setup lang="ts">
import '@/styles/onboarding.css'
import '@/styles/console-signal.css'
import '@/styles/console-account.css'
import '@/styles/console-studio.css'
import '@/styles/console-workspace.css'
import { computed, inject, onBeforeUnmount, onMounted, provide, ref, watch } from 'vue'
import { useAppStore } from '@/stores'
import { useAuthStore } from '@/stores/auth'
import { useOnboardingStore } from '@/stores/onboarding'
import { useOnboardingTour } from '@/composables/useOnboardingTour'
import { useConsoleSignal } from '@/composables/useConsoleSignal'
import { CONSOLE_SHELL_KEY } from '@/utils/consoleShell'
import AppSidebar from './AppSidebar.vue'
import AppHeader from './AppHeader.vue'
import ConsoleNavigationSearch from './ConsoleNavigationSearch.vue'
import { provideDashboardFrame } from './dashboardFrame'
import { usePanelScroll } from './panelScroll'

// App.vue mounts this component once for authenticated console routes. Views still
// wrap their content in <AppLayout>; when a shell host is already present, inner
// <AppLayout> instances become a transparent slot instead of remounting chrome.
const shellHost = inject(CONSOLE_SHELL_KEY, false)
if (!shellHost) provide(CONSOLE_SHELL_KEY, true)

const appStore = useAppStore()
const authStore = useAuthStore()
const { isConsoleSignal, isAdminSignal } = useConsoleSignal()
const sidebarCollapsed = computed(() => appStore.sidebarCollapsed)
const isAdmin = computed(() => authStore.user?.role === 'admin')

const mainRef = ref<HTMLElement | null>(null)
let replayTour: (() => void) | undefined

if (!shellHost) {
  const hostToken = Symbol('console-signal-host')
  watch(
    isConsoleSignal,
    (active) => {
      if (active) activeConsoleSignalHosts.add(hostToken)
      else activeConsoleSignalHosts.delete(hostToken)
      syncConsoleSignalBodyClass()
    },
    { immediate: true },
  )
  onBeforeUnmount(() => {
    activeConsoleSignalHosts.delete(hostToken)
    syncConsoleSignalBodyClass()
  })

  provideDashboardFrame()
  usePanelScroll(computed(() => mainRef.value?.parentElement ?? null))

  const { replayTour: replay } = useOnboardingTour({
    storageKey: isAdmin.value ? 'admin_guide' : 'user_guide',
    autoStart: true,
  })
  replayTour = replay

  const onboardingStore = useOnboardingStore()

  onMounted(() => {
    onboardingStore.setReplayCallback(replay)
  })
}

defineExpose({ replayTour })
</script>

<style>
.console-frame {
  position: relative;
  isolation: isolate;
  min-height: 100dvh;
}

.console-frame .console-panel {
  background: transparent;
}

.console-frame .console-panel-body {
  gap: 0;
  padding-top: 0;
}

.console-frame .signal-main {
  width: 100%;
  min-width: 0;
  padding-top: 1rem;
}

@media (min-width: 640px) {
  .console-frame .signal-main {
    padding-top: 1.5rem;
  }
}

.console-frame .signal-main .pay-summary {
  top: 1rem;
}

@media (min-width: 640px) {
  .console-frame .signal-main .pay-summary {
    top: 1.5rem;
  }
}

/* Table pages fill the panel height; their table scrolls inside (TablePageLayout). */
.console-frame .signal-main:has(> .table-page-layout:not(.mobile-mode)) {
  display: flex;
  flex: 1 1 auto;
  min-height: 0;
  flex-direction: column;
}

/* Phones: keep the last content row clear of the home indicator. */
@media (max-width: 639px) {
  .console-frame .console-panel-body {
    padding-bottom: calc(1rem + env(safe-area-inset-bottom, 0px));
  }
}
</style>

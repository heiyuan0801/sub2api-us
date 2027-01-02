<template>
  <router-link
    v-if="live"
    :to="statusRoute"
    :aria-label="accessibleLabel"
    :title="accessibleLabel"
    class="inline-flex h-8 shrink-0 items-center gap-1.5 rounded-full border px-2.5 text-xs font-medium transition-colors focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2"
    :class="tone"
  >
    <span class="size-2 shrink-0 rounded-full bg-current" :class="{ 'animate-pulse': state === 'checking' }" aria-hidden="true" />
    <span class="whitespace-nowrap" aria-live="polite">{{ label }}</span>
  </router-link>
  <router-link
    v-else
    :to="statusRoute"
    class="inline-flex h-8 shrink-0 items-center gap-1.5 rounded-lg border border-default bg-default px-2.5 text-xs font-medium text-toned transition-colors hover:border-accented hover:text-highlighted focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2"
  >
    <Icon name="globe" size="sm" aria-hidden="true" />
    <span>{{ t('publicPortal.nav.serviceStatus') }}</span>
  </router-link>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { localizedPublicPath } from '@/i18n/localeConfig'
import { runReadinessProbe, type ReadinessProbeState } from '@/utils/readinessProbe'

const props = defineProps<{ live?: boolean }>()
const { t, locale } = useI18n()

const statusRoute = computed(() => localizedPublicPath('/status', locale?.value))

const statusStyles: Record<ReadinessProbeState, string> = {
  ready: 'border-emerald-200 bg-emerald-50 text-emerald-800 hover:bg-emerald-100 dark:border-emerald-700/60 dark:bg-emerald-950/70 dark:text-emerald-300',
  notReady: 'border-red-200 bg-red-50 text-red-800 hover:bg-red-100 dark:border-red-700/60 dark:bg-red-950/70 dark:text-red-300',
  timeout: 'border-amber-200 bg-amber-50 text-amber-800 hover:bg-amber-100 dark:border-amber-700/60 dark:bg-amber-950/70 dark:text-amber-300',
  unreachable: 'border-red-200 bg-red-50 text-red-800 hover:bg-red-100 dark:border-red-700/60 dark:bg-red-950/70 dark:text-red-300',
  unobserved: 'border-default bg-muted text-toned hover:bg-default',
  checking: 'border-default bg-muted text-toned',
}

const state = ref<ReadinessProbeState>('checking')
const tone = computed(() => statusStyles[state.value])
const label = computed(() => {
  switch (state.value) {
    case 'ready':
      return t('publicPortal.status.states.ready.badge')
    case 'notReady':
      return t('publicPortal.status.states.notReady.badge')
    case 'timeout':
      return t('publicPortal.status.states.timeout.badge')
    case 'unreachable':
      return t('publicPortal.status.states.unreachable.badge')
    case 'unobserved':
      return t('publicPortal.status.states.unobserved.badge')
    default:
      return t('publicPortal.status.states.checking.badge')
  }
})
const accessibleLabel = computed(() => `${t('publicPortal.nav.serviceStatus')} · ${label.value}`)

let poll: number | undefined
let request: AbortController | undefined

async function refresh() {
  if (request || document.visibilityState === 'hidden') return
  const controller = new AbortController()
  request = controller
  try {
    const result = await runReadinessProbe(controller.signal)
    if (request === controller && result) {
      state.value = result.state
    }
  } catch {
    if (request === controller) state.value = 'unreachable'
  } finally {
    if (request === controller) request = undefined
  }
}

function stop() {
  window.clearInterval(poll)
  document.removeEventListener('visibilitychange', refresh)
  request?.abort()
  request = undefined
}

function start() {
  void refresh()
  poll = window.setInterval(refresh, 30000)
  document.addEventListener('visibilitychange', refresh)
}

onMounted(() => watch(() => props.live, live => {
  if (live) start()
  else stop()
}, { immediate: true }))
onBeforeUnmount(stop)
</script>

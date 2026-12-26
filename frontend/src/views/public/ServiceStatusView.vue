<template>
  <div class="status-page min-h-screen flex flex-col">
    <PublicSiteHeader />

    <main class="mx-auto w-full max-w-[1248px] flex-1 px-4 py-8 sm:px-6 lg:px-9 lg:py-12">
      <!-- Primary Live Readiness Hero Band -->
      <section
        data-testid="status-summary-card"
        class="status-hero"
        :class="`status-hero-${probeState}`"
      >
        <div class="status-hero-top">
          <div class="min-w-0 space-y-2.5">
            <div class="flex flex-wrap items-center gap-2">
              <UBadge size="sm" color="primary" variant="subtle">{{ t('publicPortal.status.eyebrow') }}</UBadge>
              <span
                data-testid="status-badge"
                class="status-pill"
                :class="statePillClass"
              >
                <span
                  class="size-2 shrink-0 rounded-full bg-current"
                  :class="{ 'animate-pulse': probeState === 'checking' }"
                  aria-hidden="true"
                />
                {{ stateCopy.badge }}
              </span>
              <UBadge v-if="scopeBadgeLabel" size="sm" color="neutral" variant="outline" data-testid="status-scope-badge">
                {{ scopeBadgeLabel }}
              </UBadge>
            </div>

            <div class="space-y-1">
              <p class="text-xs font-medium uppercase tracking-wider text-muted">
                {{ t('publicPortal.status.title') }}
              </p>
              <h1 class="text-2xl font-semibold tracking-tight text-highlighted sm:text-3xl">
                {{ stateCopy.title }}
              </h1>
            </div>

            <p class="max-w-3xl text-sm leading-6 text-default">
              {{ stateCopy.description }}
            </p>

            <p
              v-if="fallbackNotice"
              class="inline-flex flex-wrap items-center gap-1.5 rounded-lg border border-default bg-muted px-3 py-1.5 text-xs text-default"
            >
              <UIcon name="i-kubai-info" class="size-3.5 shrink-0 text-primary" aria-hidden="true" />
              <span>{{ fallbackNotice }}</span>
            </p>
          </div>

          <div class="flex shrink-0 flex-wrap items-center gap-2.5">
            <a
              v-if="statusPageUrl"
              :href="statusPageUrl"
              target="_blank"
              rel="noopener noreferrer"
              data-testid="status-external-monitor-link"
              class="inline-flex h-9 items-center gap-1.5 rounded-lg border border-default bg-elevated px-3.5 text-sm font-medium text-highlighted transition-colors hover:border-primary hover:text-primary"
            >
              <span>{{ t('publicPortal.status.openExternalMonitor') }}</span>
              <UIcon name="i-kubai-arrow-up-right" class="size-4" aria-hidden="true" />
            </a>
            <UButton
              color="primary"
              variant="solid"
              size="md"
              icon="i-kubai-rotate-cw"
              data-testid="status-refresh-btn"
              :loading="probeState === 'checking'"
              :disabled="probeState === 'checking'"
              @click="checkReadiness"
            >
              {{
                probeState === 'checking'
                  ? t('publicPortal.status.checking')
                  : t('publicPortal.status.refresh')
              }}
            </UButton>
          </div>
        </div>

        <!-- Inline Telemetry Strip -->
        <dl class="status-telemetry">
          <div class="status-telemetry-item">
            <dt>{{ t('publicPortal.status.probeTarget') }}</dt>
            <dd class="font-mono" data-testid="status-probe-target">
              {{ probedEndpoint || t('publicPortal.status.notAvailable') }}
            </dd>
          </div>
          <div class="status-telemetry-item">
            <dt>{{ t('publicPortal.status.httpStatus') }}</dt>
            <dd class="font-mono" data-testid="status-http-code">
              {{ httpStatus !== null ? String(httpStatus) : t('publicPortal.status.notAvailable') }}
            </dd>
          </div>
          <div class="status-telemetry-item">
            <dt>{{ t('publicPortal.status.latency') }}</dt>
            <dd class="font-mono">
              {{ latencyMs !== null ? `${latencyMs} ms` : t('publicPortal.status.notAvailable') }}
            </dd>
          </div>
          <div class="status-telemetry-item">
            <dt>{{ t('publicPortal.status.lastChecked') }}</dt>
            <dd>
              {{ lastCheckedDisplay || t('publicPortal.status.notAvailable') }}
            </dd>
          </div>
        </dl>
      </section>

      <!-- Asymmetric 2-Column Observable Scope & Boundary Section -->
      <div class="mt-8 grid gap-6 lg:grid-cols-12">
        <!-- Left: Real Probe Breakdown Rows -->
        <section class="status-panel self-start lg:col-span-7" :aria-label="t('publicPortal.status.probeBreakdownTitle')">
          <div class="status-panel-header">
            <h2 class="text-base font-semibold text-highlighted">
              {{ t('publicPortal.status.probeBreakdownTitle') }}
            </h2>
            <p class="mt-1 text-xs leading-5 text-muted">
              {{ t('publicPortal.status.subtitle') }}
            </p>
          </div>

          <div class="divide-y divide-default">
            <!-- Row 1: HA Edge Ingress -->
            <div class="status-probe-row">
              <div class="min-w-0 flex-1 space-y-1">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="text-sm font-semibold text-highlighted">
                    {{ t('publicPortal.status.probeRows.haIngressName') }}
                  </span>
                  <code class="status-endpoint-code">GET /ingress-ready</code>
                </div>
                <p class="text-xs leading-5 text-default">
                  {{ t('publicPortal.status.observedItems.haIngress') }}
                </p>
              </div>
              <div class="flex shrink-0 flex-col items-start gap-1 sm:items-end">
                <UBadge size="sm" variant="subtle" :color="ingressRowBadge.color">
                  {{ ingressRowBadge.label }}
                </UBadge>
                <span v-if="ingressAttempt?.latencyMs !== null && ingressAttempt?.latencyMs !== undefined" class="font-mono text-[11px] tabular-nums text-muted">
                  {{ ingressAttempt.latencyMs }} ms
                </span>
              </div>
            </div>

            <!-- Row 2: Entry Node Status -->
            <div class="status-probe-row">
              <div class="min-w-0 flex-1 space-y-1">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="text-sm font-semibold text-highlighted">
                    {{ t('publicPortal.status.probeRows.nodeStatusName') }}
                  </span>
                  <code class="status-endpoint-code">GET /api/v1/status</code>
                </div>
                <p class="text-xs leading-5 text-default">
                  {{ t('publicPortal.status.observedItems.nodeStatus') }}
                </p>
              </div>
              <div class="flex shrink-0 flex-col items-start gap-1 sm:items-end">
                <UBadge size="sm" variant="subtle" :color="nodeRowBadge.color">
                  {{ nodeRowBadge.label }}
                </UBadge>
                <span v-if="nodeAttempt?.checked && nodeAttempt?.latencyMs !== null" class="font-mono text-[11px] tabular-nums text-muted">
                  {{ nodeAttempt.latencyMs }} ms
                </span>
              </div>
            </div>
          </div>
        </section>

        <!-- Right: Explicit Measurement Boundaries & Next Actions -->
        <aside class="space-y-5 lg:col-span-5">
          <section class="status-panel" data-testid="status-unobserved-card">
            <div class="status-panel-header">
              <h2 class="flex items-center gap-2 text-base font-semibold text-highlighted">
                <UIcon name="i-kubai-eye-off" class="size-4 text-muted" aria-hidden="true" />
                {{ t('publicPortal.status.unobservedTitle') }}
              </h2>
            </div>
            <ul class="divide-y divide-default px-5">
              <li
                v-for="item in unobservedItems"
                :key="item.key"
                class="flex items-start justify-between gap-3 py-3.5 text-xs leading-5 text-default"
              >
                <span>{{ item.text }}</span>
                <UBadge size="sm" color="neutral" variant="subtle" class="shrink-0">{{ t('publicPortal.status.notObservedTag') }}</UBadge>
              </li>
            </ul>
          </section>

          <section class="status-panel p-5">
            <h2 class="text-sm font-semibold text-highlighted">
              {{ t('publicPortal.status.nextStepsTitle') }}
            </h2>
            <div class="mt-3.5 flex flex-col gap-2.5">
              <RouterLink
                v-if="showMonitor"
                to="/monitor"
                class="status-action-link"
              >
                <span class="flex min-w-0 items-center gap-2.5">
                  <UIcon name="i-lucide-activity" class="size-4 shrink-0 text-primary" aria-hidden="true" />
                  <span class="min-w-0">
                    <span class="block text-sm font-medium text-highlighted">
                      {{ t('publicPortal.status.channelMonitorCta') }}
                    </span>
                    <span v-if="!authStore.isAuthenticated" class="block text-xs text-muted">
                      {{ t('publicPortal.status.monitorAuthNote') }}
                    </span>
                  </span>
                </span>
                <UIcon name="i-kubai-arrow-up-right" class="size-4 shrink-0 text-muted" aria-hidden="true" />
              </RouterLink>

              <RouterLink
                :to="localizedPublicPath('/support', locale)"
                class="status-action-link"
              >
                <span class="flex min-w-0 items-center gap-2.5">
                  <UIcon name="i-kubai-lifebuoy" class="size-4 shrink-0 text-primary" aria-hidden="true" />
                  <span class="text-sm font-medium text-highlighted">
                    {{ t('publicPortal.status.supportCta') }}
                  </span>
                </span>
                <UIcon name="i-kubai-arrow-up-right" class="size-4 shrink-0 text-muted" aria-hidden="true" />
              </RouterLink>

              <RouterLink
                :to="localizedPublicPath('/quickstart', locale)"
                class="status-action-link"
              >
                <span class="flex min-w-0 items-center gap-2.5">
                  <UIcon name="i-lucide-book-open" class="size-4 shrink-0 text-primary" aria-hidden="true" />
                  <span class="text-sm font-medium text-highlighted">
                    {{ t('publicPortal.status.quickstartCta') }}
                  </span>
                </span>
                <UIcon name="i-kubai-arrow-up-right" class="size-4 shrink-0 text-muted" aria-hidden="true" />
              </RouterLink>
            </div>
          </section>
        </aside>
      </div>
    </main>

    <PublicSiteFooter />
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import PublicSiteHeader from '@/components/public/PublicSiteHeader.vue'
import PublicSiteFooter from '@/components/public/PublicSiteFooter.vue'
import { isLocaleCode, localizedPublicPath } from '@/i18n/localeConfig'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { indexablePublicQuery, writePageHead } from '@/utils/publicSeo'
import { sanitizeUrl } from '@/utils/url'
import {
  runReadinessProbe,
  type ProbeAttempt,
  type ProbeSource,
  type ReadinessProbeState,
} from '@/utils/readinessProbe'

const { t, locale } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const authStore = useAuthStore()

const probeState = ref<ReadinessProbeState>('checking')
const probeSource = ref<ProbeSource>('none')
const probedEndpoint = ref('')
const httpStatus = ref<number | null>(null)
const latencyMs = ref<number | null>(null)
const lastCheckedAt = ref<Date | null>(null)
const ingressAttempt = ref<ProbeAttempt | null>(null)
const nodeAttempt = ref<ProbeAttempt | null>(null)

const DEFAULT_STATUS_PAGE_URL = 'https://status.weilai.chat/status/future'
const siteName = computed(() => appStore.cachedPublicSettings?.site_name || appStore.siteName || 'Sub2API')
const statusPageUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.status_page_url ?? DEFAULT_STATUS_PAGE_URL))
const showMonitor = computed(() => isFeatureFlagEnabled(FeatureFlags.channelMonitor))

const lastCheckedDisplay = computed(() => {
  if (!lastCheckedAt.value) return ''
  try {
    return lastCheckedAt.value.toLocaleString(locale.value)
  } catch {
    return lastCheckedAt.value.toISOString()
  }
})

const scopeBadgeLabel = computed(() => {
  if (probeSource.value === 'haIngress') return t('publicPortal.status.scopeBadges.haIngress')
  if (probeSource.value === 'nodeStatus') return t('publicPortal.status.scopeBadges.nodeStatus')
  return ''
})

const statePillClass = computed(() => {
  switch (probeState.value) {
    case 'ready':
      return 'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-800/70 dark:bg-emerald-950/60 dark:text-emerald-300'
    case 'notReady':
    case 'unreachable':
      return 'border-red-200 bg-red-50 text-red-700 dark:border-red-800/70 dark:bg-red-950/60 dark:text-red-300'
    case 'timeout':
      return 'border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-800/70 dark:bg-amber-950/60 dark:text-amber-300'
    default:
      return 'border-default bg-muted text-default'
  }
})

const stateCopy = computed(() => {
  if (probeState.value === 'ready') {
    const key = probeSource.value === 'haIngress' ? 'readyIngress' : 'readyNode'
    return {
      badge: t('publicPortal.status.states.ready.badge'),
      title: t(`publicPortal.status.states.${key}.title`),
      description: t(`publicPortal.status.states.${key}.description`),
    }
  }
  if (probeState.value === 'notReady') {
    const key = probeSource.value === 'haIngress' ? 'notReadyIngress' : 'notReadyNode'
    return {
      badge: t('publicPortal.status.states.notReady.badge'),
      title: t(`publicPortal.status.states.${key}.title`),
      description: t(`publicPortal.status.states.${key}.description`),
    }
  }
  if (probeState.value === 'unobserved') {
    return {
      badge: t('publicPortal.status.states.unobserved.badge'),
      title: t('publicPortal.status.states.unobserved.title'),
      description: t('publicPortal.status.states.unobserved.description', {
        status: httpStatus.value ?? t('publicPortal.status.notAvailable'),
      }),
    }
  }
  return {
    badge: t(`publicPortal.status.states.${probeState.value}.badge`),
    title: t(`publicPortal.status.states.${probeState.value}.title`),
    description: t(`publicPortal.status.states.${probeState.value}.description`),
  }
})

const fallbackNotice = computed(() => {
  if (probeSource.value !== 'nodeStatus' || !ingressAttempt.value) return ''
  if (ingressAttempt.value.status !== null) {
    return t('publicPortal.status.fallbackTrace', { ingressStatus: ingressAttempt.value.status })
  }
  return t('publicPortal.status.fallbackTraceError')
})

type BadgeTone = 'primary' | 'success' | 'warning' | 'error' | 'neutral'

const ingressRowBadge = computed<{ color: BadgeTone; label: string }>(() => {
  if (probeState.value === 'checking' || !ingressAttempt.value) {
    return { color: 'neutral', label: t('publicPortal.status.states.checking.badge') }
  }
  switch (ingressAttempt.value.outcome) {
    case 'ready':
      return { color: 'success', label: `${t('publicPortal.status.states.ready.badge')} · HTTP 200` }
    case 'unavailable':
      return { color: 'error', label: `${t('publicPortal.status.states.notReady.badge')} · HTTP 503` }
    case 'not_configured':
      return {
        color: 'neutral',
        label: t('publicPortal.status.probeRows.notConfiguredFallback', {
          status: ingressAttempt.value.status ?? 404,
        }),
      }
    case 'timeout':
      return { color: 'warning', label: t('publicPortal.status.probeRows.timeout') }
    case 'unexpected':
      return {
        color: 'warning',
        label: t('publicPortal.status.probeRows.unexpected', {
          status: ingressAttempt.value.status ?? t('publicPortal.status.notAvailable'),
        }),
      }
    default:
      return { color: 'warning', label: t('publicPortal.status.probeRows.failed') }
  }
})

const nodeRowBadge = computed<{ color: BadgeTone; label: string }>(() => {
  if (probeState.value === 'checking' || !nodeAttempt.value) {
    return { color: 'neutral', label: t('publicPortal.status.states.checking.badge') }
  }
  if (!nodeAttempt.value.checked || nodeAttempt.value.outcome === 'skipped') {
    return { color: 'primary', label: t('publicPortal.status.probeRows.skippedCovered') }
  }
  switch (nodeAttempt.value.outcome) {
    case 'ready':
      return { color: 'success', label: `${t('publicPortal.status.states.ready.badge')} · HTTP 200` }
    case 'unavailable':
      return { color: 'error', label: `${t('publicPortal.status.states.notReady.badge')} · HTTP 503` }
    case 'timeout':
      return { color: 'warning', label: t('publicPortal.status.probeRows.timeout') }
    case 'unexpected':
      return {
        color: 'warning',
        label: t('publicPortal.status.probeRows.unexpected', {
          status: nodeAttempt.value.status ?? t('publicPortal.status.notAvailable'),
        }),
      }
    default:
      return { color: 'error', label: t('publicPortal.status.probeRows.failed') }
  }
})

const unobservedItems = computed(() => [
  { key: 'history', text: t('publicPortal.status.unobservedItems.history') },
  { key: 'upstreams', text: t('publicPortal.status.unobservedItems.upstreams') },
  { key: 'regions', text: t('publicPortal.status.unobservedItems.regions') },
])

let probeController: AbortController | null = null
let probeSeq = 0

async function checkReadiness() {
  probeController?.abort()
  const controller = new AbortController()
  probeController = controller
  const seq = ++probeSeq

  probeState.value = 'checking'
  probeSource.value = 'none'
  probedEndpoint.value = 'GET /ingress-ready'
  httpStatus.value = null
  latencyMs.value = null
  ingressAttempt.value = null
  nodeAttempt.value = null

  const result = await runReadinessProbe(controller.signal)
  if (!result || seq !== probeSeq) return

  probeSource.value = result.source
  probedEndpoint.value = result.endpoint
  httpStatus.value = result.httpStatus
  latencyMs.value = result.latencyMs
  lastCheckedAt.value = result.checkedAt
  ingressAttempt.value = result.ingress
  nodeAttempt.value = result.node
  probeState.value = result.state
}

watch(
  [locale, siteName, () => appStore.siteLogo, () => appStore.backendModeEnabled, () => route.fullPath],
  () => {
    const activeLocale = isLocaleCode(locale.value) ? locale.value : undefined
    const urlLocale = isLocaleCode(route.query.lang) ? route.query.lang : undefined
    writePageHead({
      title: `${t('seo.status.title')} · ${siteName.value}`,
      description: t('seo.status.description'),
      siteName: siteName.value,
      siteLogo: appStore.siteLogo,
      supportEmail: appStore.cachedPublicSettings?.support_email,
      supportDiscordUrl: appStore.cachedPublicSettings?.support_discord_url,
      path: '/status',
      type: 'WebPage',
      locale: activeLocale,
      urlLocale,
      translated: true,
      noIndex: appStore.backendModeEnabled || !indexablePublicQuery(route.query),
    })
  },
  { immediate: true }
)

onMounted(() => {
  if (!appStore.publicSettingsLoaded) {
    void appStore.fetchPublicSettings()
  }
  void checkReadiness()
})

onBeforeUnmount(() => {
  probeSeq++
  probeController?.abort()
})
</script>

<style scoped>
.status-page {
  background: var(--app-page-bg);
  color: var(--ui-text-highlighted);
}
.status-hero {
  border: 1px solid var(--ui-border);
  border-top-width: 3px;
  border-radius: 14px;
  background: var(--ui-bg);
  box-shadow: none;
  overflow: hidden;
}
.status-hero-ready { border-top-color: var(--ui-success); }
.status-hero-notReady,
.status-hero-unreachable { border-top-color: var(--ui-error); }
.status-hero-timeout { border-top-color: var(--ui-warning); }
.status-hero-unobserved,
.status-hero-checking { border-top-color: var(--ui-primary); }

.status-hero-top {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 1.25rem;
  padding: 1.5rem 1.5rem 1.35rem;
}
@media (min-width: 640px) {
  .status-hero-top { padding: 1.75rem 2rem 1.5rem; }
}
.status-pill {
  display: inline-flex;
  align-items: center;
  gap: .4rem;
  border: 1px solid transparent;
  border-radius: 999px;
  padding: .15rem .65rem;
  font-size: .75rem;
  font-weight: 600;
}
.status-telemetry {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  border-top: 1px solid var(--ui-border);
  background: var(--ui-bg-muted);
}
@media (min-width: 768px) {
  .status-telemetry { grid-template-columns: repeat(4, minmax(0, 1fr)); }
}
.status-telemetry-item {
  min-width: 0;
  padding: .9rem 1.25rem;
  border-right: 1px solid var(--ui-border);
  border-bottom: 1px solid var(--ui-border);
}
.status-telemetry-item:nth-child(2n) { border-right-color: transparent; }
@media (min-width: 768px) {
  .status-telemetry-item {
    padding: 1rem 1.5rem;
    border-bottom: 0;
    border-right-color: var(--ui-border);
  }
  .status-telemetry-item:nth-child(2n) { border-right-color: var(--ui-border); }
  .status-telemetry-item:last-child { border-right-color: transparent; }
}
.status-telemetry-item dt {
  font-size: .72rem;
  font-weight: 500;
  color: var(--ui-text-muted);
}
.status-telemetry-item dd {
  margin-top: .3rem;
  font-size: .8125rem;
  font-weight: 600;
  color: var(--ui-text-highlighted);
  overflow-wrap: anywhere;
  font-variant-numeric: tabular-nums;
}

.status-panel {
  border: 1px solid var(--ui-border);
  border-radius: 14px;
  background: var(--ui-bg);
  box-shadow: none;
  overflow: hidden;
}
.status-panel-header {
  border-bottom: 1px solid var(--ui-border);
  padding: 1.1rem 1.25rem;
}
.status-probe-row {
  display: flex;
  flex-direction: column;
  gap: .75rem;
  padding: 1.15rem 1.25rem;
}
@media (min-width: 640px) {
  .status-probe-row {
    flex-direction: row;
    align-items: flex-start;
    justify-content: space-between;
  }
}
.status-endpoint-code {
  border: 1px solid var(--ui-border);
  border-radius: 6px;
  background: var(--ui-bg-muted);
  padding: .1rem .45rem;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: .72rem;
  color: var(--ui-text);
}
.status-action-link {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: .75rem;
  border: 1px solid var(--ui-border);
  border-radius: 10px;
  background: var(--ui-bg-muted);
  padding: .75rem .9rem;
  transition: border-color .15s ease, background-color .15s ease;
}
.status-action-link:hover {
  border-color: var(--ui-primary);
  background: var(--ui-bg-elevated);
}
</style>

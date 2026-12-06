<template>
  <div class="support-page min-h-screen flex flex-col">
    <PublicSiteHeader />

    <main class="mx-auto w-full max-w-[1248px] flex-1 px-4 py-8 sm:px-6 lg:px-9 lg:py-12">
      <!-- Compact Page Header -->
      <header class="flex flex-wrap items-end justify-between gap-4 border-b border-[var(--app-border-subtle)] pb-6">
        <div class="min-w-0 space-y-2">
          <ATag size="small" color="arcoblue">{{ t('publicPortal.support.eyebrow') }}</ATag>
          <h1 class="text-2xl font-semibold tracking-tight text-[var(--app-text-primary)] sm:text-3xl">
            {{ t('publicPortal.support.title') }}
          </h1>
          <p class="max-w-3xl text-sm leading-6 text-[var(--app-text-secondary)]">
            {{ t('publicPortal.support.subtitle') }}
          </p>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <RouterLink
            :to="ticketsTarget"
            class="support-header-link support-header-link-primary"
            data-testid="support-online-tickets-header-cta"
          >
            <LifeBuoy class="size-4" aria-hidden="true" />
            <span>{{ t('publicPortal.support.openTicketsCta') }}</span>
          </RouterLink>
          <RouterLink :to="usageTarget" class="support-header-link">
            <BarChart3 class="size-4" aria-hidden="true" />
            <span>{{ t('publicPortal.support.openUsageCta') }}</span>
          </RouterLink>
          <RouterLink :to="localizedPublicPath('/status', locale)" class="support-header-link">
            <Activity class="size-4" aria-hidden="true" />
            <span>{{ t('publicPortal.support.openStatusCta') }}</span>
          </RouterLink>
        </div>
      </header>

      <!-- Main Asymmetric 2-Column Support Workspace -->
      <div class="mt-8 grid gap-6 lg:grid-cols-12">
        <!-- Priority Column: Actionable Contact Channels & Self-Service Exits -->
        <div class="space-y-6 lg:col-span-5">
          <section class="support-panel" data-testid="support-contact-card">
            <div class="support-panel-header">
              <div class="flex items-center gap-2">
                <LifeBuoy class="size-4 text-[rgb(var(--primary-6))]" aria-hidden="true" />
                <h2 class="text-base font-semibold text-[var(--app-text-primary)]">
                  {{ t('publicPortal.support.contactTitle') }}
                </h2>
              </div>
              <p v-if="contactInfo" class="mt-1 text-xs text-[var(--app-text-muted)]">
                {{ t('publicPortal.support.contactConfiguredHint') }}
              </p>
            </div>

            <div class="p-5 space-y-4">
              <!-- Built-in Online Support Tickets Entry -->
              <div
                class="rounded-xl border border-primary/25 bg-[rgba(var(--primary-6),0.06)] p-4"
                data-testid="support-online-tickets-card"
              >
                <div class="flex flex-wrap items-start justify-between gap-3">
                  <div class="min-w-0 flex-1 space-y-1">
                    <p class="text-sm font-semibold text-[var(--app-text-primary)]">
                      {{ t('publicPortal.support.onlineTicketsTitle') }}
                    </p>
                    <p class="text-xs leading-5 text-[var(--app-text-secondary)]">
                      {{ t('publicPortal.support.onlineTicketsDescription') }}
                    </p>
                  </div>
                  <RouterLink
                    :to="ticketsTarget"
                    class="inline-flex shrink-0 items-center gap-1.5 rounded-lg bg-[rgb(var(--primary-6))] px-3 py-1.5 text-xs font-medium text-white transition-opacity hover:opacity-90"
                    data-testid="support-online-tickets-cta"
                  >
                    <span>{{ t('publicPortal.support.openTicketsCta') }}</span>
                    <ArrowUpRight class="size-3.5" aria-hidden="true" />
                  </RouterLink>
                </div>
              </div>

              <!-- Configured Contact Info -->
              <div v-if="contactInfo" class="space-y-4">
                <!-- Case 1: Direct single email or safe URL -->
                <div v-if="parsedContact.isDirectChannel && parsedContact.channels.length === 1" class="space-y-3">
                  <div
                    data-testid="support-contact-info"
                    class="support-channel-box"
                  >
                    <component
                      :is="parsedContact.channels[0].type === 'email' ? Mail : ExternalLink"
                      class="size-4 shrink-0 text-[rgb(var(--primary-6))]"
                      aria-hidden="true"
                    />
                    <a
                      :href="parsedContact.channels[0].href"
                      :target="parsedContact.channels[0].type === 'url' ? '_blank' : undefined"
                      :rel="parsedContact.channels[0].type === 'url' ? 'noopener noreferrer' : undefined"
                      class="min-w-0 flex-1 break-all text-sm font-semibold text-[rgb(var(--primary-6))] underline-offset-4 hover:underline"
                    >{{ parsedContact.channels[0].label }}</a>
                  </div>

                  <div class="flex flex-wrap items-center gap-2">
                    <AButton
                      type="primary"
                      size="small"
                      :href="parsedContact.channels[0].href"
                      :target="parsedContact.channels[0].type === 'url' ? '_blank' : undefined"
                      :rel="parsedContact.channels[0].type === 'url' ? 'noopener noreferrer' : undefined"
                    >
                      {{
                        parsedContact.channels[0].type === 'email'
                          ? t('publicPortal.support.sendEmail')
                          : t('publicPortal.support.openLink')
                      }}
                    </AButton>
                    <AButton
                      type="outline"
                      size="small"
                      data-testid="support-copy-contact"
                      @click="copyContactInfo"
                    >
                      <template #icon>
                        <Check v-if="contactCopied" class="size-3.5" aria-hidden="true" />
                        <Copy v-else class="size-3.5" aria-hidden="true" />
                      </template>
                      {{
                        contactCopied
                          ? t('publicPortal.support.copied')
                          : t('publicPortal.support.copyContact')
                      }}
                    </AButton>
                  </div>
                </div>

                <!-- Case 2: Mixed multi-line note or plain operator note -->
                <div v-else class="space-y-4">
                  <div v-if="parsedContact.channels.length > 0" class="space-y-2">
                    <p class="text-xs font-semibold text-[var(--app-text-muted)]">
                      {{ t('publicPortal.support.channelsLabel') }}
                    </p>
                    <ul class="space-y-2">
                      <li
                        v-for="channel in parsedContact.channels"
                        :key="channel.href"
                        class="support-channel-box"
                      >
                        <component
                          :is="channel.type === 'email' ? Mail : ExternalLink"
                          class="size-4 shrink-0 text-[rgb(var(--primary-6))]"
                          aria-hidden="true"
                        />
                        <a
                          :href="channel.href"
                          :target="channel.type === 'url' ? '_blank' : undefined"
                          :rel="channel.type === 'url' ? 'noopener noreferrer' : undefined"
                          class="min-w-0 flex-1 break-all text-sm font-medium text-[rgb(var(--primary-6))] underline-offset-4 hover:underline"
                        >{{ channel.label }}</a>
                        <AButton
                          type="text"
                          size="mini"
                          class="shrink-0"
                          @click="copyChannelValue(channel.copyValue)"
                        >
                          {{
                            copiedChannel === channel.copyValue
                              ? t('publicPortal.support.copied')
                              : t('publicPortal.support.copyValue')
                          }}
                        </AButton>
                      </li>
                    </ul>
                  </div>

                  <div class="space-y-2">
                    <div class="flex items-center justify-between gap-2">
                      <span class="text-xs font-semibold text-[var(--app-text-muted)]">
                        {{ t('publicPortal.support.operatorNoteLabel') }}
                      </span>
                      <AButton
                        type="outline"
                        size="mini"
                        data-testid="support-copy-contact"
                        @click="copyContactInfo"
                      >
                        <template #icon>
                          <Check v-if="contactCopied" class="size-3" aria-hidden="true" />
                          <Copy v-else class="size-3" aria-hidden="true" />
                        </template>
                        {{
                          contactCopied
                            ? t('publicPortal.support.copied')
                            : t('publicPortal.support.copyContact')
                        }}
                      </AButton>
                    </div>
                    <div
                      data-testid="support-contact-info"
                      class="whitespace-pre-line break-words rounded-xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)] px-3.5 py-3 text-sm leading-6 text-[var(--app-text-primary)]"
                    >{{ contactInfo }}</div>
                  </div>
                </div>
              </div>

              <!-- Empty Contact Info (Explicit honest empty state + actionable self-service exits) -->
              <div v-else class="space-y-4">
                <div
                  data-testid="support-contact-empty"
                  class="rounded-xl border border-dashed border-[var(--app-border-strong)] bg-[var(--app-surface-subtle)] px-4 py-4"
                >
                  <p class="text-sm font-semibold text-[var(--app-text-primary)]">
                    {{ t('publicPortal.support.contactEmptyTitle') }}
                  </p>
                  <p class="mt-1.5 text-xs leading-5 text-[var(--app-text-secondary)]">
                    {{ t('publicPortal.support.contactEmptyDescription') }}
                  </p>
                </div>

                <div class="space-y-2">
                  <p class="text-xs font-semibold text-[var(--app-text-muted)]">
                    {{ t('publicPortal.support.selfServiceTitle') }}
                  </p>
                  <div class="grid gap-2">
                    <RouterLink :to="localizedPublicPath('/docs', locale)" class="support-exit-link">
                      <span class="flex items-center gap-2 text-sm font-medium">
                        <BookOpen class="size-4 text-[rgb(var(--primary-6))]" aria-hidden="true" />
                        {{ t('publicPortal.support.openDocsCta') }}
                      </span>
                      <ArrowUpRight class="size-4 text-[var(--app-text-muted)]" aria-hidden="true" />
                    </RouterLink>
                    <a
                      v-if="docUrl"
                      :href="docUrl"
                      target="_blank"
                      rel="noopener noreferrer"
                      class="support-exit-link"
                    >
                      <span class="flex items-center gap-2 text-sm font-medium">
                        <ExternalLink class="size-4 text-[rgb(var(--primary-6))]" aria-hidden="true" />
                        {{ t('publicPortal.support.openHelpCenterCta') }}
                      </span>
                      <ArrowUpRight class="size-4 text-[var(--app-text-muted)]" aria-hidden="true" />
                    </a>
                    <RouterLink :to="localizedPublicPath('/status', locale)" class="support-exit-link">
                      <span class="flex items-center gap-2 text-sm font-medium">
                        <Activity class="size-4 text-[rgb(var(--primary-6))]" aria-hidden="true" />
                        {{ t('publicPortal.support.openStatusCta') }}
                      </span>
                      <ArrowUpRight class="size-4 text-[var(--app-text-muted)]" aria-hidden="true" />
                    </RouterLink>
                    <RouterLink :to="usageTarget" class="support-exit-link">
                      <span class="flex items-center gap-2 text-sm font-medium">
                        <BarChart3 class="size-4 text-[rgb(var(--primary-6))]" aria-hidden="true" />
                        {{ t('publicPortal.support.openUsageCta') }}
                      </span>
                      <ArrowUpRight class="size-4 text-[var(--app-text-muted)]" aria-hidden="true" />
                    </RouterLink>
                    <RouterLink to="/key-usage" class="support-exit-link">
                      <span class="flex items-center gap-2 text-sm font-medium">
                        <KeyRound class="size-4 text-[rgb(var(--primary-6))]" aria-hidden="true" />
                        {{ t('publicPortal.support.openKeyUsageCta') }}
                      </span>
                      <ArrowUpRight class="size-4 text-[var(--app-text-muted)]" aria-hidden="true" />
                    </RouterLink>
                  </div>
                </div>
              </div>
            </div>
          </section>

          <!-- Concise Request ID Lookup Reference -->
          <section class="support-panel">
            <div class="support-panel-header">
              <h2 class="text-sm font-semibold text-[var(--app-text-primary)]">
                {{ t('publicPortal.support.requestIdTitle') }}
              </h2>
            </div>
            <div class="divide-y divide-[var(--app-border-subtle)] px-5">
              <div class="py-4 space-y-1">
                <h3 class="text-xs font-semibold text-[var(--app-text-primary)]">
                  {{ t('publicPortal.support.requestIdSteps.fromUsageTitle') }}
                </h3>
                <p class="text-xs leading-5 text-[var(--app-text-secondary)]">
                  {{ t('publicPortal.support.requestIdSteps.fromUsageBody') }}
                </p>
              </div>
              <div class="py-4 space-y-1">
                <h3 class="text-xs font-semibold text-[var(--app-text-primary)]">
                  {{ t('publicPortal.support.requestIdSteps.fromHeaderTitle') }}
                </h3>
                <p class="text-xs leading-5 text-[var(--app-text-secondary)]">
                  {{ t('publicPortal.support.requestIdSteps.fromHeaderBody') }}
                </p>
              </div>
            </div>
            <div class="flex flex-wrap gap-2 border-t border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)] px-5 py-3">
              <RouterLink :to="usageTarget" class="support-inline-btn support-inline-btn-primary">
                <BarChart3 class="size-3.5" aria-hidden="true" />
                {{ t('publicPortal.support.openUsageCta') }}
              </RouterLink>
              <RouterLink to="/key-usage" class="support-inline-btn">
                {{ t('publicPortal.support.openKeyUsageCta') }}
              </RouterLink>
            </div>
          </section>
        </div>

        <!-- Secondary Column: Diagnostic Info Formatter (Copy-Only, No Fake Ticket System) -->
        <section class="support-panel h-fit lg:col-span-7">
          <div class="support-panel-header">
            <h2 class="text-base font-semibold text-[var(--app-text-primary)]">
              {{ t('publicPortal.support.helperTitle') }}
            </h2>
            <p class="mt-1 text-xs leading-5 text-[var(--app-text-secondary)]">
              {{ t('publicPortal.support.helperDescription') }}
            </p>
          </div>

          <div class="space-y-4 p-5">
            <div>
              <label class="support-label" for="support-request-id">
                {{ t('publicPortal.support.requestIdInputLabel') }}
              </label>
              <input
                id="support-request-id"
                v-model="requestIdInput"
                data-testid="support-request-id-input"
                type="text"
                autocomplete="off"
                class="support-field font-mono text-xs"
                :placeholder="t('publicPortal.support.requestIdInputPlaceholder')"
              />
            </div>

            <div class="grid gap-4 sm:grid-cols-2">
              <div>
                <label class="support-label" for="support-model">
                  {{ t('publicPortal.support.modelInputLabel') }}
                </label>
                <input
                  id="support-model"
                  v-model="modelInput"
                  type="text"
                  autocomplete="off"
                  class="support-field text-sm"
                  :placeholder="t('publicPortal.support.modelInputPlaceholder')"
                />
              </div>

              <div>
                <div class="mb-1.5 flex items-center justify-between gap-2">
                  <label class="support-label !mb-0" for="support-time">
                    {{ t('publicPortal.support.timeInputLabel') }}
                  </label>
                  <button
                    type="button"
                    class="text-xs font-medium text-[rgb(var(--primary-6))] hover:underline"
                    @click="fillCurrentTime"
                  >
                    {{ t('publicPortal.support.fillCurrentTime') }}
                  </button>
                </div>
                <input
                  id="support-time"
                  v-model="timeInput"
                  type="text"
                  autocomplete="off"
                  class="support-field text-sm"
                  :placeholder="t('publicPortal.support.timeInputPlaceholder')"
                />
              </div>
            </div>

            <div>
              <label class="support-label" for="support-issue">
                {{ t('publicPortal.support.issueInputLabel') }}
              </label>
              <textarea
                id="support-issue"
                v-model="issueInput"
                rows="3"
                class="support-field support-textarea text-sm"
                :placeholder="t('publicPortal.support.issueInputPlaceholder')"
              ></textarea>
            </div>

            <!-- Live Formatted Summary Preview & Copy Action -->
            <div class="space-y-2.5 pt-1">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <span class="text-xs font-semibold text-[var(--app-text-muted)]">
                  {{ t('publicPortal.support.summaryPreviewLabel') }}
                </span>
                <div class="flex flex-wrap items-center gap-2">
                  <AButton
                    v-if="hasAnyInput"
                    type="text"
                    size="small"
                    @click="clearForm"
                  >
                    {{ t('publicPortal.support.clearForm') }}
                  </AButton>
                  <RouterLink
                    :to="ticketsTarget"
                    class="inline-flex items-center gap-1 rounded-md border border-[var(--app-border-subtle)] bg-[var(--app-surface-card)] px-2.5 py-1 text-xs font-medium text-[var(--app-text-primary)] transition-colors hover:border-[rgb(var(--primary-6))] hover:text-[rgb(var(--primary-6))]"
                    data-testid="support-helper-open-ticket"
                  >
                    <LifeBuoy class="size-3.5" aria-hidden="true" />
                    <span>{{ t('publicPortal.support.submitWithTicketCta') }}</span>
                  </RouterLink>
                  <AButton
                    type="primary"
                    size="small"
                    data-testid="support-copy-summary"
                    :disabled="!requestIdInput.trim()"
                    @click="copySummary"
                  >
                    <template #icon>
                      <Check v-if="summaryCopied" class="size-3.5" aria-hidden="true" />
                      <Copy v-else class="size-3.5" aria-hidden="true" />
                    </template>
                    {{
                      summaryCopied
                        ? t('publicPortal.support.summaryCopied')
                        : t('publicPortal.support.copySummary')
                    }}
                  </AButton>
                </div>
              </div>

              <pre
                data-testid="support-summary-preview"
                class="max-w-full overflow-x-auto whitespace-pre-wrap break-words rounded-xl border border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)] p-3.5 font-mono text-xs leading-6 text-[var(--app-text-primary)]"
              >{{ formattedSummary }}</pre>

              <p
                v-if="copyFeedbackState !== 'idle'"
                role="status"
                aria-live="polite"
                class="text-xs font-medium"
                :class="copyFeedbackState === 'success' ? 'text-emerald-600 dark:text-emerald-400' : 'text-red-600 dark:text-red-400'"
              >
                {{
                  copyFeedbackState === 'success'
                    ? t('publicPortal.support.summaryCopied')
                    : t('publicPortal.support.copyFailed')
                }}
              </p>

              <p class="text-xs leading-5 text-[var(--app-text-muted)]">
                {{ t('publicPortal.support.copyOnlyNote') }}
              </p>
            </div>
          </div>
        </section>
      </div>
    </main>

    <PublicSiteFooter />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AButton from '@arco-design/web-vue/es/button'
import ATag from '@arco-design/web-vue/es/tag'
import '@arco-design/web-vue/es/tag/style/css.js'
import {
  Activity,
  ArrowUpRight,
  BarChart3,
  BookOpen,
  Check,
  Copy,
  ExternalLink,
  KeyRound,
  LifeBuoy,
  Mail,
} from '@lucide/vue'
import PublicSiteHeader from '@/components/public/PublicSiteHeader.vue'
import PublicSiteFooter from '@/components/public/PublicSiteFooter.vue'
import { useClipboard } from '@/composables/useClipboard'
import { isLocaleCode, localizedPublicPath } from '@/i18n/localeConfig'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { indexablePublicQuery, writePageHead } from '@/utils/publicSeo'
import { parseSupportContact } from '@/utils/supportContact'
import { sanitizeUrl } from '@/utils/url'

const { t, locale } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const authStore = useAuthStore()

const { copied: contactCopied, copyToClipboard: copyContact } = useClipboard()
const { copied: summaryCopied, copyToClipboard: copySummaryText } = useClipboard()
const { copyToClipboard: copyChannelText } = useClipboard()

const requestIdInput = ref('')
const modelInput = ref('')
const timeInput = ref('')
const issueInput = ref('')
const copiedChannel = ref('')
const copyFeedbackState = ref<'idle' | 'success' | 'error'>('idle')

const settings = computed(() => appStore.cachedPublicSettings)
const siteName = computed(() => settings.value?.site_name || appStore.siteName || 'Sub2API')
const contactInfo = computed(() => settings.value?.contact_info?.trim() || '')
const docUrl = computed(() => sanitizeUrl(settings.value?.doc_url || appStore.docUrl || ''))
const parsedContact = computed(() => parseSupportContact(contactInfo.value))
const usageTarget = computed(() =>
  authStore.isAuthenticated ? '/usage' : { path: '/login', query: { redirect: '/usage' } }
)
const ticketsTarget = computed(() => {
  const rid = requestIdInput.value.trim().slice(0, 128)
  const redirectPath = rid ? `/tickets?request_id=${encodeURIComponent(rid)}` : '/tickets'
  if (authStore.isAuthenticated) {
    return rid ? { path: '/tickets', query: { request_id: rid } } : '/tickets'
  }
  return { path: '/login', query: { redirect: redirectPath } }
})
const hasAnyInput = computed(() =>
  Boolean(requestIdInput.value.trim() || modelInput.value.trim() || timeInput.value.trim() || issueInput.value.trim())
)

const formattedSummary = computed(() => {
  const lines = [
    `Site: ${siteName.value}`,
    `Request ID: ${requestIdInput.value.trim() || '<paste Request ID from Usage or X-Client-Request-ID>'}`,
  ]
  if (modelInput.value.trim()) lines.push(`Model: ${modelInput.value.trim()}`)
  if (timeInput.value.trim()) lines.push(`Time: ${timeInput.value.trim()}`)
  if (issueInput.value.trim()) lines.push(`Details: ${issueInput.value.trim()}`)
  return lines.join('\n')
})

async function copyContactInfo() {
  if (!contactInfo.value) return
  await copyContact(contactInfo.value)
}

async function copyChannelValue(value: string) {
  if (!value) return
  const ok = await copyChannelText(value)
  if (ok) {
    copiedChannel.value = value
    window.setTimeout(() => {
      if (copiedChannel.value === value) copiedChannel.value = ''
    }, 2000)
  }
}

async function copySummary() {
  if (!requestIdInput.value.trim()) return
  const ok = await copySummaryText(formattedSummary.value)
  copyFeedbackState.value = ok ? 'success' : 'error'
  window.setTimeout(() => {
    copyFeedbackState.value = 'idle'
  }, 3000)
}

function fillCurrentTime() {
  const now = new Date()
  try {
    timeInput.value = `${now.toLocaleString(locale.value)} (${Intl.DateTimeFormat().resolvedOptions().timeZone})`
  } catch {
    timeInput.value = now.toISOString()
  }
}

function clearForm() {
  requestIdInput.value = ''
  modelInput.value = ''
  timeInput.value = ''
  issueInput.value = ''
  copyFeedbackState.value = 'idle'
}

function hydrateFromQuery() {
  if (typeof route.query.request_id === 'string' && route.query.request_id.trim()) {
    requestIdInput.value = route.query.request_id.trim()
  }
  if (typeof route.query.model === 'string' && route.query.model.trim()) {
    modelInput.value = route.query.model.trim()
  }
  if (typeof route.query.time === 'string' && route.query.time.trim()) {
    timeInput.value = route.query.time.trim()
  }
}

watch(() => [route.query.request_id, route.query.model, route.query.time], hydrateFromQuery)

watch(
  [locale, siteName, () => appStore.siteLogo, () => appStore.backendModeEnabled, () => route.fullPath],
  () => {
    const activeLocale = isLocaleCode(locale.value) ? locale.value : undefined
    const urlLocale = isLocaleCode(route.query.lang) ? route.query.lang : undefined
    writePageHead({
      title: `${t('seo.support.title')} · ${siteName.value}`,
      description: t('seo.support.description'),
      siteName: siteName.value,
      siteLogo: appStore.siteLogo,
      supportEmail: settings.value?.support_email,
      supportDiscordUrl: settings.value?.support_discord_url,
      path: '/support',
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
  hydrateFromQuery()
  if (!appStore.publicSettingsLoaded) {
    void appStore.fetchPublicSettings()
  }
})
</script>

<style scoped>
.support-page {
  background: var(--app-surface-canvas);
  color: var(--app-text-primary);
}
.support-header-link {
  display: inline-flex;
  align-items: center;
  gap: .4rem;
  border: 1px solid var(--app-border-subtle);
  border-radius: 8px;
  background: var(--app-surface-card);
  padding: .45rem .8rem;
  font-size: .8125rem;
  font-weight: 500;
  color: var(--app-text-secondary);
  transition: border-color .15s, color .15s;
}
.support-header-link:hover {
  border-color: rgb(var(--primary-6));
  color: rgb(var(--primary-6));
}
.support-header-link-primary {
  border-color: rgb(var(--primary-6));
  background: rgb(var(--primary-6));
  color: #fff;
}
.support-header-link-primary:hover {
  border-color: rgb(var(--primary-5));
  background: rgb(var(--primary-5));
  color: #fff;
}
.support-panel {
  border: 1px solid var(--app-border-subtle);
  border-radius: 16px;
  background: var(--app-surface-card);
  box-shadow: 0 1px 4px rgb(15 23 42 / 3%);
  overflow: hidden;
}
.support-panel-header {
  border-bottom: 1px solid var(--app-border-subtle);
  padding: 1.05rem 1.25rem;
}
.support-channel-box {
  display: flex;
  align-items: center;
  gap: .65rem;
  border: 1px solid var(--app-border-subtle);
  border-radius: 10px;
  background: var(--app-surface-subtle);
  padding: .7rem .85rem;
}
.support-exit-link {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: .75rem;
  border: 1px solid var(--app-border-subtle);
  border-radius: 10px;
  background: var(--app-surface-subtle);
  padding: .68rem .85rem;
  color: var(--app-text-primary);
  transition: border-color .15s, background-color .15s;
}
.support-exit-link:hover {
  border-color: rgb(var(--primary-6));
  background: var(--app-surface-card);
}
.support-inline-btn {
  display: inline-flex;
  align-items: center;
  gap: .38rem;
  border: 1px solid var(--app-border-subtle);
  border-radius: 8px;
  background: var(--app-surface-card);
  padding: .38rem .75rem;
  font-size: .75rem;
  font-weight: 500;
  color: var(--app-text-secondary);
  transition: border-color .15s, color .15s;
}
.support-inline-btn:hover {
  border-color: var(--app-border-strong);
  color: var(--app-text-primary);
}
.support-inline-btn-primary {
  border-color: rgb(var(--primary-6));
  background: rgb(var(--primary-6));
  color: #ffffff;
}
.support-inline-btn-primary:hover {
  border-color: rgb(var(--primary-7));
  background: rgb(var(--primary-7));
  color: #ffffff;
}
.support-label {
  display: block;
  margin-bottom: .4rem;
  font-size: .78rem;
  font-weight: 600;
  color: var(--app-text-secondary);
}
.support-field {
  width: 100%;
  min-width: 0;
  border: 1px solid var(--app-border-subtle);
  border-radius: 8px;
  background: var(--app-surface-subtle);
  padding: .52rem .75rem;
  color: var(--app-text-primary);
  transition: border-color .15s, background-color .15s, box-shadow .15s;
}
.support-field:focus {
  outline: none;
  border-color: rgb(var(--primary-6));
  background: var(--app-surface-card);
  box-shadow: 0 0 0 2px rgb(var(--primary-6) / 15%);
}
.support-textarea {
  resize: vertical;
  min-height: 4.5rem;
  line-height: 1.55;
}
</style>

<template>
  <div class="download-page flex min-h-screen flex-col bg-(--app-page-bg) text-highlighted">
    <PublicSiteHeader />
    <main class="min-w-0 flex-1">
      <section class="download-hero relative isolate overflow-hidden border-b border-default" aria-labelledby="download-heading">
        <div class="page-width relative flex items-center gap-10 py-9 sm:py-14 lg:py-16">
          <div class="min-w-0 flex-1" data-testid="download-hero-card" :aria-busy="loading">
            <div class="mb-4 flex items-center gap-2 text-sm font-medium text-muted">
              <img class="mr-1 size-8 md:hidden" src="@/assets/icons/openmo-app.svg" alt="" />
              <span class="hidden size-2 rounded-full bg-emerald-500 md:inline-block" aria-hidden="true" />
              {{ label('eyebrow') }}
              <span v-if="heroVersion" class="tabular-nums">· v{{ heroVersion }}</span>
            </div>
            <h1 id="download-heading" class="text-[clamp(2rem,4vw,3.25rem)] font-semibold leading-tight tracking-[-.04em]">
              {{ label('title') }}
            </h1>
            <div v-if="loading && !catalog" data-testid="download-loading" class="mt-6 flex items-center gap-2 text-muted" role="status">
              <UIcon name="i-kubai-loader-circle" class="size-5 motion-safe:animate-spin" />
              {{ label('loadingTitle') }}
            </div>
            <div v-else-if="loadError && !catalog" data-testid="download-error" class="mt-4 space-y-5">
              <p class="text-muted" role="alert">{{ label('errorSubtitle') }}</p>
              <div class="flex flex-wrap gap-3">
                <a :href="releasesPageUrl" target="_blank" rel="noopener noreferrer" data-testid="download-fallback-releases-link" class="hero-button primary">
                  {{ label('openGitHubFallback') }} <UIcon name="i-kubai-arrow-up-right" class="size-4" />
                </a>
                <button type="button" data-testid="download-retry-btn" class="hero-button secondary" @click="loadCatalog">
                  <UIcon name="i-kubai-rotate-cw" class="size-4" />{{ label('retryAction') }}
                </button>
              </div>
            </div>
            <template v-else>
              <p v-if="recommendation.kind === 'coming_soon'" data-testid="hero-ios-coming-soon" class="hero-copy">
                {{ label('iosComingSoonDesc') }}
              </p>
              <p v-else-if="recommendation.kind === 'unavailable'" data-testid="hero-platform-unavailable" class="hero-copy">
                {{ label(detected.os === 'android' ? 'androidUnavailableDesc' : 'unavailablePlatformHint') }}
              </p>
              <p v-else class="hero-copy">{{ label('subtitle') }}</p>
              <div class="mt-6 flex flex-wrap items-center gap-3">
                <a
                  v-for="(pkg, index) in heroDownloads"
                  :key="pkg.id"
                  :href="pkg.download_url"
                  rel="noopener noreferrer"
                  :data-testid="heroTestId(pkg, index)"
                  class="hero-button"
                  :class="index ? 'secondary' : 'primary'"
                >
                  <UIcon name="i-kubai-download" class="size-4 shrink-0" aria-hidden="true" />
                  <span>{{ t('publicPortal.download.downloadFor', { platform: platformLabel(pkg, 'shortName') }) }}</span>
                  <span class="text-xs font-normal opacity-85">{{ formatByteSize(pkg.size) }}</span>
                </a>
                <a v-if="!heroDownloads.length" href="#all-platforms" class="hero-button primary">
                  {{ label('browseAllPlatforms') }} <UIcon name="i-kubai-arrow-down" class="size-4" />
                </a>
              </div>
              <p v-if="recommendation.showMacChipHint" data-testid="mac-arch-hint" class="mt-4 max-w-xl text-sm leading-relaxed text-muted">
                {{ label('macArchHintBody') }}
              </p>
              <div v-else-if="recommendation.kind === 'single'" class="mt-4 flex flex-wrap gap-x-4 gap-y-2 text-sm text-muted">
                <span>{{ formatReleaseDate(recommendation.primary?.published_at, locale) }}</span>
                <a href="#all-platforms" class="sub-link">{{ label('browseAllPlatforms') }} <UIcon name="i-kubai-arrow-down" class="size-3.5"/></a>
              </div>
            </template>
          </div>
          <div class="app-mark hidden md:grid" aria-hidden="true">
            <img class="size-32 rounded-full lg:size-36" src="@/assets/icons/openmo-app.svg" alt="" />
          </div>
        </div>
      </section>

      <div v-if="catalog" id="all-platforms" class="page-width scroll-mt-16 py-9 sm:py-12">
        <div v-if="catalog.stale || loadError" role="status" data-testid="download-stale-banner"
          class="mb-6 flex flex-wrap items-center justify-between gap-2 rounded-xl border border-amber-500/40 bg-amber-500/10 px-4 py-3 text-sm text-amber-800 dark:text-amber-200">
          <span>{{ label('staleBanner') }}</span>
          <button type="button" :disabled="loading" class="inline-flex items-center gap-1 font-medium underline" @click="loadCatalog">
            {{ label(loading ? 'loadingTitle' : 'refreshAction') }}
          </button>
        </div>

        <section v-for="group in groups" :key="group.id" class="mb-10" :aria-labelledby="'heading-' + group.id">
          <div class="mb-4 flex flex-wrap items-center justify-between gap-2">
            <h2 :id="'heading-' + group.id" class="text-xl font-semibold tracking-tight">
              {{ label(group.id + 'SectionTitle') }}
            </h2>
            <a v-if="group.id === 'desktop'" :href="releasesPageUrl" rel="noopener noreferrer" target="_blank"
              data-testid="download-github-releases-header-link" class="sub-link text-sm">
              {{ label('viewAllReleases') }} <UIcon name="i-kubai-arrow-up-right" class="size-4" />
            </a>
          </div>

          <div class="grid min-w-0 gap-4 lg:grid-cols-2">
            <article v-for="pkg in group.packages" :key="pkg.id" :data-testid="'package-' + pkg.id"
              class="min-w-0 rounded-2xl border bg-default p-5 sm:p-6"
              :class="isRecommendedPackage(pkg.id) ? 'border-primary/60 ring-1 ring-primary/10' : 'border-default'">
              <div class="flex flex-wrap items-center justify-between gap-3">
                <div class="flex min-w-0 items-center gap-3">
                  <span class="grid size-10 shrink-0 place-items-center rounded-xl border border-default bg-elevated/70">
                    <UIcon :name="packageIcon(pkg.platform)" class="size-5" aria-hidden="true" />
                  </span>
                  <div class="min-w-0">
                    <h3 class="text-base font-semibold">{{ platformLabel(pkg, 'name') }}</h3>
                    <p class="mt-0.5 text-sm text-muted">{{ platformLabel(pkg, 'archLabel') }}</p>
                  </div>
                </div>
                <span v-if="isRecommendedPackage(pkg.id)" class="rounded-full bg-primary/10 px-2.5 py-1 text-xs font-medium text-primary">
                  {{ label('recommendedBadge') }}
                </span>
                <span v-else-if="pkg.status !== 'available'" class="rounded-full bg-elevated px-2.5 py-1 text-xs font-medium text-muted">
                  {{ label('status.' + pkg.status) }}
                </span>
              </div>

              <template v-if="pkg.status === 'available' && pkg.download_url">
                <div class="my-4 flex flex-wrap items-center gap-x-2 gap-y-1 text-sm tabular-nums text-muted">
                  <a v-if="pkg.release_url" :href="pkg.release_url" rel="noopener noreferrer" target="_blank" class="sub-link">v{{ pkg.version }}</a>
                  <span v-else>v{{ pkg.version }}</span>
                  <span v-if="pkg.published_at">· {{ formatReleaseDate(pkg.published_at, locale) }}</span>
                  <span>· {{ formatByteSize(pkg.size) }}</span>
                </div>
                <div class="flex flex-wrap items-center gap-3">
                  <a class="package-button" :href="pkg.download_url" rel="noopener noreferrer" :data-testid="'download-link-' + pkg.id"
                    :aria-label="platformLabel(pkg, 'name') + ' ' + label('downloadAction') + ' ' + pkg.format?.toUpperCase()">
                    <UIcon name="i-kubai-download" class="size-4" aria-hidden="true" />
                    {{ label('downloadAction') }} {{ pkg.format?.toUpperCase() }}
                  </a>
                  <a v-for="alt in pkg.alternates" :key="alt.file_name" class="sub-link text-sm" :href="alt.download_url"
                    rel="noopener noreferrer" :data-testid="'download-alt-' + pkg.id + '-' + alt.kind"
                    :aria-label="platformLabel(pkg, 'name') + ' ZIP'">
                    ZIP · {{ formatByteSize(alt.size) }}
                  </a>
                </div>
                <details v-if="pkg.sha256 || pkg.checksum_url" class="group mt-4 border-t border-default pt-3 text-sm">
                  <summary class="flex cursor-pointer list-none items-center justify-between gap-2 text-muted hover:text-highlighted">
                    <span class="inline-flex items-center gap-1.5">
                      <UIcon name="i-kubai-shield-check" class="size-4" />{{ label('fileDetails') }}
                    </span>
                    <UIcon name="i-kubai-chevron-down" class="size-4 shrink-0 group-open:rotate-180" />
                  </summary>
                  <div class="mt-3 space-y-3 text-xs text-muted">
                    <div v-for="file in [pkg, ...(pkg.alternates || [])]" :key="file.file_name" class="space-y-1">
                      <p class="break-all font-medium text-default">{{ file.file_name }}</p>
                      <code v-if="file.sha256" class="block break-all font-mono leading-relaxed">{{ file.sha256 }}</code>
                      <button v-if="file.sha256" type="button" class="sub-link min-h-8" @click="copyHash(file.file_name || pkg.id, file.sha256)"
                        :data-testid="'copy-sha256-' + (file === pkg ? pkg.id : file.file_name)">
                        <UIcon :name="copiedHashId === file.file_name ? 'i-kubai-check' : 'i-kubai-copy'" class="size-3.5" />
                        {{ label(copiedHashId === file.file_name ? 'copied' : 'copySha256') }}
                      </button>
                    </div>
                    <a v-if="pkg.checksum_url" :href="pkg.checksum_url" rel="noopener noreferrer" target="_blank" class="sub-link">
                      {{ label('checksumFile') }} <UIcon name="i-kubai-arrow-up-right" class="size-3.5" />
                    </a>
                  </div>
                </details>
              </template>
            </article>
          </div>
        </section>

        <div class="grid min-w-0 gap-6 lg:grid-cols-2">
          <section data-testid="download-release-notes" class="min-w-0">
            <h2 class="mb-3 text-lg font-semibold">{{ label('releaseNotesTitle') }}</h2>
            <article v-for="rel in releaseNotes" :key="rel.tag" class="mb-3 space-y-2 text-sm">
              <a :href="rel.release_url" target="_blank" rel="noopener noreferrer" class="sub-link font-medium">
                {{ rel.name || 'OpenMo ' + rel.version }} <UIcon name="i-kubai-arrow-up-right" class="size-4 shrink-0" />
              </a>
              <p v-for="(line, i) in rel.lines" :key="i" class="leading-relaxed text-muted [overflow-wrap:anywhere]">
                {{ line }}
              </p>
            </article>
            <a v-if="!releaseNotes.length" :href="releasesPageUrl" class="sub-link text-sm" rel="noopener noreferrer" target="_blank">
              {{ label('viewAllReleases') }} <UIcon name="i-kubai-arrow-up-right" class="size-4" />
            </a>
          </section>
          <section data-testid="download-install-guide" class="min-w-0">
            <h2 class="mb-3 text-lg font-semibold">{{ label('installGuideTitle') }}</h2>
            <details v-for="topic in ['macos', 'windows', 'linux', 'verify']" :key="topic" class="group border-b border-default py-2.5 text-sm">
              <summary class="flex cursor-pointer list-none items-center justify-between gap-2 font-medium">
                {{ label('guides.' + topic + 'Title') }} <UIcon name="i-kubai-chevron-down" class="size-4 group-open:rotate-180" />
              </summary>
              <p class="mt-2 leading-relaxed text-muted">{{ label('guides.' + topic + 'Body') }}</p>
            </details>
          </section>
        </div>
      </div>
    </main>
    <PublicSiteFooter />
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import PublicSiteHeader from '@/components/public/PublicSiteHeader.vue'
import PublicSiteFooter from '@/components/public/PublicSiteFooter.vue'
import { useAppStore } from '@/stores/app'
import { useClipboard } from '@/composables/useClipboard'
import {
  getPublicDownloads,
  OPENMO_GITHUB_RELEASES_URL,
  type DownloadPackage,
  type DownloadPackageId,
  type DownloadsCatalog,
} from '@/api/downloads'
import {
  detectClientPlatform,
  formatByteSize,
  formatReleaseDate,
  parseReleaseNoteBlocks,
  resolveRecommendation,
  type DetectedClientPlatform,
} from '@/utils/downloadPlatform'

const { t, locale } = useI18n()
const appStore = useAppStore()
const { copyToClipboard } = useClipboard()

const loading = ref(true)
const loadError = ref(false)
const catalog = ref<DownloadsCatalog | null>(null)
const detected = ref<DetectedClientPlatform>({ os: 'unknown', arch: 'unknown' })
const copiedHashId = ref<string | null>(null)
let activeController: AbortController | null = null
let copyResetTimer: ReturnType<typeof setTimeout> | null = null

const releasesPageUrl = computed(() => catalog.value?.releases_url || OPENMO_GITHUB_RELEASES_URL)

const label = (key: string) => t('publicPortal.download.' + key)
const platformLabel = (pkg: DownloadPackage, key: string) => label('platforms.' + pkg.id + '.' + key)

const groups = computed(() =>
  ['desktop', 'mobile'].map(id => ({
    id,
    packages: (catalog.value?.packages ?? []).filter(pkg => pkg.channel === id),
  })),
)

const recommendation = computed(() =>
  resolveRecommendation(detected.value, catalog.value?.packages ?? []),
)
const heroDownloads = computed(() => {
  const { primary, secondary } = recommendation.value
  return [primary, secondary].filter((pkg): pkg is DownloadPackage =>
    pkg?.status === 'available' && Boolean(pkg.download_url),
  )
})
const heroVersion = computed(() => {
  const [first, second] = heroDownloads.value
  return second && second.version !== first?.version ? undefined : first?.version
})
const releaseNotes = computed(() => (catalog.value?.releases ?? []).map(rel => ({
  ...rel,
  lines: parseReleaseNoteBlocks(rel.body)
    .filter(block => block.type !== 'heading')
    .map(block => block.text.replace(/\s*\(configure Windows certificate secrets for Authenticode signing\)/i, ''))
    .slice(0, 5),
})))

function heroTestId(pkg: DownloadPackage, index: number) {
  if (recommendation.value.kind === 'macos_dual') return 'primary-download-macos-' + pkg.arch
  return (index ? 'secondary-download-' : 'primary-download-') + pkg.id
}

function isRecommendedPackage(id: DownloadPackageId) {
  return recommendation.value.kind === 'single' && recommendation.value.primary?.id === id
}

function packageIcon(platform: DownloadPackage['platform']) {
  if (platform === 'macos') return 'i-kubai-cpu'
  if (platform === 'linux') return 'i-kubai-terminal'
  if (platform === 'android' || platform === 'ios') return 'i-kubai-smartphone'
  return 'i-kubai-monitor'
}


async function copyHash(id: string, sha256: string) {
  if (!await copyToClipboard(sha256)) return
  copiedHashId.value = id
  if (copyResetTimer) clearTimeout(copyResetTimer)
  copyResetTimer = setTimeout(() => {
    if (copiedHashId.value === id) copiedHashId.value = null
  }, 2000)
}

async function loadCatalog() {
  activeController?.abort()
  const controller = new AbortController()
  activeController = controller

  loading.value = true
  loadError.value = false

  try {
    const data = await getPublicDownloads(controller.signal)
    if (controller.signal.aborted) return
    catalog.value = data
  } catch (err: unknown) {
    if (controller.signal.aborted) return
    if (err && typeof err === 'object' && 'code' in err && (err as { code?: string }).code === 'ERR_CANCELED') {
      return
    }
    loadError.value = true
  } finally {
    if (activeController === controller) {
      loading.value = false
    }
  }
}

onMounted(() => {
  if (!appStore.publicSettingsLoaded) {
    void appStore.fetchPublicSettings()
  }
  void detectClientPlatform().then((result) => {
    detected.value = result
  })
  void loadCatalog()
})

onBeforeUnmount(() => {
  activeController?.abort()
  if (copyResetTimer) clearTimeout(copyResetTimer)
})
</script>

<style scoped>
.page-width {
  max-width: 72rem;
  margin-inline: auto;
  padding-inline: clamp(1rem, 4vw, 2rem);
}
.download-hero {
  background:
    radial-gradient(ellipse 36% 95% at 82% 15%, color-mix(in srgb, var(--ui-primary) 12%, transparent), transparent),
    radial-gradient(ellipse 26% 70% at 72% 90%, rgb(0 200 153 / 8%), transparent);
}
.download-hero::before {
  content: '';
  position: absolute;
  inset: 0;
  z-index: -1;
  pointer-events: none;
  background-image: radial-gradient(var(--ui-border-accented) 0.9px, transparent 1px);
  background-size: 17px 17px;
  mask-image: linear-gradient(100deg, transparent 40%, black 80%, transparent);
  opacity: .7;
}
.app-mark {
  position: relative;
  width: 32%;
  place-items: center;
}
.app-mark::before, .app-mark::after {
  position: absolute;
  content: '';
  width: 135%;
  aspect-ratio: 1;
  border: 1px solid color-mix(in srgb, var(--ui-primary) 18%, transparent);
  border-radius: 50%;
  box-shadow: 0 0 0 36px color-mix(in srgb, var(--ui-primary) 2%, transparent);
}
.app-mark::after { width: 84%; }
.app-mark img {
  z-index: 1;
  box-shadow: 0 14px 28px rgb(8 26 54 / 18%), 0 1px 0 8px rgb(255 255 255 / 30%);
}
.hero-copy {
  max-width: 34rem;
  margin-top: 1rem;
  line-height: 1.65;
  color: var(--ui-text-muted);
}
.hero-button, .package-button, .sub-link {
  display: inline-flex;
  max-width: 100%;
  align-items: center;
  justify-content: center;
  gap: .5rem;
  transition: color .16s, border-color .16s, background-color .16s;
}
.hero-button, .package-button {
  min-height: 2.875rem;
  padding: .625rem 1.25rem;
  border-radius: 9999px;
  font-size: .875rem;
  font-weight: 600;
}
.hero-button.primary {
  background: var(--ui-primary);
  color: var(--ui-text-inverted);
}
.hero-button.primary:hover {
  background: color-mix(in srgb, var(--ui-primary) 92%, var(--ui-text-highlighted));
}
.hero-button.secondary, .package-button {
  color: var(--ui-text-highlighted);
  background: var(--ui-bg);
  border: 1px solid var(--ui-border-accented);
}
.package-button {
  border-radius: .625rem;
  min-height: 2.5rem;
  padding: .5rem 1rem;
}
.hero-button.secondary:hover, .package-button:hover {
  color: var(--ui-primary);
  border-color: var(--ui-primary);
}
.sub-link { gap: .25rem; color: var(--ui-text-muted); }
.sub-link:hover { color: var(--ui-primary); text-decoration: underline; text-underline-offset: .2em; }
.download-page :is(a, button, summary):focus-visible {
  outline: 2px solid var(--ui-primary);
  outline-offset: 3px;
}
summary::-webkit-details-marker { display: none; }
@media (max-width: 32rem) {
  .hero-button { width: 100%; padding-inline: .7rem; }
}
</style>

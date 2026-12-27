<template>
  <div class="flex flex-1 flex-col gap-4" data-testid="playground-image-studio">
    <!-- Prompt Bar -->
    <div class="card space-y-3 p-4">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <label for="pg-image-prompt" class="input-label mb-0">{{ copy.imagePromptLabel }}</label>
        <div class="flex items-center gap-1.5 text-[11px] text-muted-foreground">
          <span class="rounded bg-muted px-2 py-0.5 font-mono">
            {{ viaChat ? 'POST /v1/chat/completions' : 'POST /v1/images/generations' }}
          </span>
          <span
            v-if="viaChat"
            class="rounded-full bg-indigo-500/15 px-2 py-0.5 font-semibold text-indigo-700 dark:text-indigo-300"
          >
            {{ copy.viaChatBadge }}
          </span>
        </div>
      </div>

      <textarea
        id="pg-image-prompt"
        :value="prompt"
        rows="3"
        data-testid="playground-image-prompt"
        class="input resize-y text-sm"
        :disabled="generating"
        :placeholder="copy.imagePromptPlaceholder"
        @input="$emit('update:prompt', ($event.target as HTMLTextAreaElement).value)"
        @keydown="handleKeydown"
      />

      <p
        v-if="errorMessage"
        role="alert"
        data-testid="playground-image-error"
        class="rounded-lg border border-red-500/25 bg-red-500/10 px-3 py-2 text-xs text-red-700 dark:text-red-300"
      >
        {{ errorMessage }}
      </p>

      <div class="flex flex-wrap items-center justify-between gap-2">
        <span class="text-[11px] text-muted-foreground">
          {{ copy.composerHint }}
        </span>
        <div class="flex items-center gap-2">
          <UButton
            v-if="!generating"
            type="button"
            color="primary"
            size="sm"
            icon="i-kubai-wand-sparkles"
            data-testid="playground-image-generate-btn"
            :disabled="disabled"
            @click="$emit('generate')"
          >
            {{ copy.generateButton }}
          </UButton>
          <UButton
            v-else
            type="button"
            color="error"
            size="sm"
            icon="i-kubai-square"
            data-testid="playground-image-stop-btn"
            @click="$emit('stop')"
          >
            {{ stopLabel }}
          </UButton>
        </div>
      </div>
    </div>

    <!-- Gallery -->
    <div class="flex min-h-[360px] flex-1 flex-col overflow-hidden rounded-xl border border-default bg-default">
      <div class="flex items-center justify-between border-b border-default px-4 py-3">
        <div class="flex items-center gap-2">
          <UIcon name="i-kubai-image" class="size-4 text-muted" aria-hidden="true" />
          <span class="text-sm font-semibold text-highlighted">{{ copy.galleryTitle }}</span>
          <UBadge
            v-if="safeImages.length > 0"
            color="neutral"
            variant="subtle"
            size="xs"
            class="tabular-nums"
          >
            {{ safeImages.length }}
          </UBadge>
        </div>

        <UButton
          v-if="safeImages.length > 0"
          type="button"
          color="neutral"
          variant="ghost"
          size="xs"
          icon="i-kubai-trash"
          data-testid="playground-clear-gallery-btn"
          @click="$emit('clear')"
        >
          {{ copy.clearGallery }}
        </UButton>
      </div>

      <div class="flex-1 p-4">
        <!-- Generating Skeleton Banner -->
        <div
          v-if="generating"
          class="mb-4 flex items-center gap-2.5 rounded-lg border border-primary/25 bg-primary/5 px-3.5 py-2.5 text-xs text-primary"
        >
          <UIcon name="i-kubai-loader-circle" class="size-4 animate-spin" aria-hidden="true" />
          <span>{{ copy.generatingButton }}</span>
        </div>

        <!-- Empty Gallery -->
        <div
          v-if="safeImages.length === 0 && !generating"
          data-testid="playground-gallery-empty"
          class="flex h-full min-h-[260px] flex-col items-center justify-center gap-2 text-center"
        >
          <div class="flex size-11 items-center justify-center rounded-xl bg-elevated text-muted ring-1 ring-inset ring-default">
            <UIcon name="i-kubai-image" class="size-5" aria-hidden="true" />
          </div>
          <p class="text-sm font-semibold text-highlighted">{{ copy.galleryEmptyTitle }}</p>
          <p class="max-w-md text-xs text-muted">{{ copy.galleryEmptySubtitle }}</p>
        </div>

        <!-- Image Grid -->
        <div
          v-else-if="safeImages.length > 0"
          data-testid="playground-image-gallery"
          class="grid grid-cols-1 gap-4 sm:grid-cols-2"
        >
          <article
            v-for="item in safeImages"
            :key="item.id"
            data-testid="playground-image-card"
            class="group flex flex-col overflow-hidden rounded-xl border border-default bg-default"
          >
            <div class="relative aspect-square overflow-hidden bg-elevated/45">
              <img
                :src="item.src"
                :alt="item.prompt"
                loading="lazy"
                decoding="async"
                referrerpolicy="no-referrer"
                class="h-full w-full cursor-zoom-in object-contain transition-transform duration-200 group-hover:scale-[1.02]"
                @click="lightboxItem = item"
              />
              <div class="absolute right-2 top-2 flex items-center gap-1 opacity-100 transition-opacity sm:opacity-0 sm:group-hover:opacity-100">
                <button
                  type="button"
                  data-testid="playground-image-preview-btn"
                  class="inline-flex h-8 w-8 items-center justify-center rounded-lg bg-black/70 text-white hover:bg-black/85"
                  :title="copy.previewImage"
                  @click="lightboxItem = item"
                >
                  <UIcon name="i-kubai-maximize" class="size-3.5" aria-hidden="true" />
                </button>
                <button
                  type="button"
                  data-testid="playground-image-download-btn"
                  class="inline-flex h-8 w-8 items-center justify-center rounded-lg bg-black/70 text-white hover:bg-black/85"
                  :title="copy.downloadPng"
                  @click="downloadImageAsset(item.src, `playground-${item.model.replace(/[^a-z0-9-_]+/gi, '-')}`)"
                >
                  <UIcon name="i-kubai-download" class="size-3.5" aria-hidden="true" />
                </button>
              </div>
            </div>

            <div class="flex flex-1 flex-col justify-between gap-2.5 p-3">
              <div class="space-y-1">
                <p class="line-clamp-2 text-xs font-medium text-highlighted" :title="item.prompt">
                  {{ item.prompt }}
                </p>
                <p
                  v-if="item.revisedPrompt && item.revisedPrompt !== item.prompt"
                  class="line-clamp-2 text-[11px] text-muted"
                  :title="item.revisedPrompt"
                >
                  <span class="font-semibold">{{ copy.revisedPromptLabel }}:</span> {{ item.revisedPrompt }}
                </p>
              </div>

              <div class="flex flex-wrap items-center justify-between gap-1.5 border-t border-default pt-2">
                <div class="flex flex-wrap items-center gap-1 text-[10px]">
                  <span class="rounded bg-elevated px-1.5 py-0.5 font-mono text-muted">
                    {{ item.model }}
                  </span>
                  <span class="rounded bg-elevated px-1.5 py-0.5 tabular-nums text-muted">
                    {{ item.size }}
                  </span>
                  <span class="rounded bg-elevated px-1.5 py-0.5 tabular-nums text-muted">
                    {{ formatElapsed(item.elapsedMs) }}
                  </span>
                </div>

                <div class="flex items-center gap-1">
                  <button
                    type="button"
                    class="inline-flex items-center gap-1 rounded px-1.5 py-0.5 text-[11px] font-medium text-muted hover:bg-elevated hover:text-highlighted"
                    @click="downloadImageAsset(item.src, `playground-${item.model.replace(/[^a-z0-9-_]+/gi, '-')}`)"
                  >
                    <UIcon name="i-kubai-download" class="size-3" aria-hidden="true" />
                    <span>PNG</span>
                  </button>
                  <button
                    type="button"
                    class="inline-flex items-center rounded p-1 text-muted hover:bg-error/10 hover:text-error"
                    :title="copy.removeImage"
                    @click="$emit('remove', item.id)"
                  >
                    <UIcon name="i-kubai-trash" class="size-3" aria-hidden="true" />
                  </button>
                </div>
              </div>
            </div>
          </article>
        </div>
      </div>
    </div>

    <!-- Lightbox Modal -->
    <div
      v-if="lightboxItem && isSafeImageSrc(lightboxItem.src)"
      data-testid="playground-image-lightbox"
      role="dialog"
      aria-modal="true"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-4"
      @click.self="lightboxItem = null"
    >
      <div class="flex max-h-[90vh] w-full max-w-4xl flex-col overflow-hidden rounded-2xl border border-default bg-default">
        <div class="flex items-center justify-between gap-3 border-b border-default px-4 py-3">
          <div class="flex min-w-0 items-center gap-2 text-xs">
            <span class="truncate font-mono font-semibold text-highlighted">{{ lightboxItem.model }}</span>
            <span class="rounded bg-elevated px-1.5 py-0.5 text-muted">{{ lightboxItem.size }}</span>
            <span class="rounded bg-elevated px-1.5 py-0.5 tabular-nums text-muted">
              {{ formatElapsed(lightboxItem.elapsedMs) }}
            </span>
          </div>
          <div class="flex items-center gap-2">
            <UButton
              type="button"
              color="primary"
              size="xs"
              icon="i-kubai-download"
              @click="downloadImageAsset(lightboxItem.src, `playground-${lightboxItem.model.replace(/[^a-z0-9-_]+/gi, '-')}`)"
            >
              {{ copy.downloadPng }}
            </UButton>
            <button
              type="button"
              data-testid="playground-lightbox-close"
              class="inline-flex h-8 w-8 items-center justify-center rounded-lg text-muted hover:bg-elevated hover:text-highlighted"
              :aria-label="copy.close"
              @click="lightboxItem = null"
            >
              <UIcon name="i-kubai-x" class="size-4" aria-hidden="true" />
            </button>
          </div>
        </div>

        <div class="flex flex-1 items-center justify-center overflow-auto bg-black/15 p-4">
          <img
            :src="lightboxItem.src"
            :alt="lightboxItem.prompt"
            referrerpolicy="no-referrer"
            class="max-h-[68vh] max-w-full rounded-lg object-contain"
          />
        </div>

        <div class="space-y-1 border-t border-border px-4 py-3 text-xs">
          <p class="font-medium text-foreground">{{ lightboxItem.prompt }}</p>
          <p v-if="lightboxItem.revisedPrompt && lightboxItem.revisedPrompt !== lightboxItem.prompt" class="text-muted-foreground">
            <span class="font-semibold">{{ copy.revisedPromptLabel }}:</span> {{ lightboxItem.revisedPrompt }}
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import type { PlaygroundAndGrowthWave2Copy } from '@/features/overseas/playgroundCopy'
import type { GeneratedImageItem } from './playgroundTypes'
import { downloadImageAsset, isSafeImageSrc } from './playgroundUtils'

const props = defineProps<{
  prompt: string
  images: GeneratedImageItem[]
  generating: boolean
  disabled: boolean
  viaChat: boolean
  errorMessage: string
  stopLabel: string
  copy: PlaygroundAndGrowthWave2Copy['playground']['studio']
}>()

const emit = defineEmits<{
  (e: 'update:prompt', value: string): void
  (e: 'generate'): void
  (e: 'stop'): void
  (e: 'clear'): void
  (e: 'remove', id: string): void
}>()

const lightboxItem = ref<GeneratedImageItem | null>(null)

const safeImages = computed(() =>
  props.images.filter(item => isSafeImageSrc(item.src)),
)

function formatElapsed(ms: number): string {
  if (!Number.isFinite(ms) || ms < 0) return '—'
  if (ms < 1000) return `${Math.round(ms)}ms`
  return `${(ms / 1000).toFixed(1)}s`
}

function handleKeydown(event: KeyboardEvent) {
  if (event.key === 'Enter' && !event.shiftKey && !event.isComposing) {
    event.preventDefault()
    if (!props.generating && !props.disabled) {
      emit('generate')
    }
  }
}

function handleGlobalKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && lightboxItem.value) {
    lightboxItem.value = null
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleGlobalKeydown)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleGlobalKeydown)
})
</script>

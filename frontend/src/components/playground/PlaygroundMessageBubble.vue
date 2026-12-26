<template>
  <article
    :data-testid="`playground-message-${message.role}`"
    class="group rounded-xl border px-4 py-3.5 transition-colors"
    :class="
      message.role === 'user'
        ? 'border-primary/20 bg-primary/[0.04] dark:border-primary/25 dark:bg-primary/[0.08]'
        : 'border-border bg-card'
    "
  >
    <!-- Header Row -->
    <div class="mb-2 flex flex-wrap items-center justify-between gap-2">
      <div class="flex items-center gap-2">
        <span
          class="inline-flex h-6 w-6 items-center justify-center rounded-md text-xs font-semibold"
          :class="
            message.role === 'user'
              ? 'bg-primary text-inverted'
              : 'bg-elevated text-toned ring-1 ring-inset ring-default'
          "
        >
          <UIcon v-if="message.role === 'user'" name="i-kubai-user" class="size-3.5" aria-hidden="true" />
          <UIcon v-else name="i-kubai-cpu" class="size-3.5" aria-hidden="true" />
        </span>
        <span class="text-xs font-semibold text-highlighted">
          {{ message.role === 'user' ? copy.roleUser : copy.roleAssistant }}
        </span>
        <span
          v-if="message.role === 'assistant' && message.model"
          class="rounded bg-elevated px-1.5 py-0.5 font-mono text-[10px] text-muted"
        >
          {{ message.model }}
        </span>
        <span
          v-if="message.status === 'streaming'"
          class="inline-flex items-center gap-1 rounded-full bg-primary/12 px-2 py-0.5 text-[10px] font-semibold text-primary"
        >
          <span class="h-1.5 w-1.5 animate-pulse rounded-full bg-primary" />
          {{ streamingLabel }}
        </span>
      </div>

      <!-- Per-message Actions -->
      <div class="flex items-center gap-1 opacity-100 sm:opacity-75 sm:group-hover:opacity-100">
        <span
          v-if="message.metrics && (message.metrics.ttftMs != null || message.metrics.outputTokens > 0)"
          class="mr-1 hidden font-mono text-[10px] tabular-nums text-muted sm:inline"
        >
          <template v-if="message.metrics.ttftMs != null">{{ Math.round(message.metrics.ttftMs) }}ms</template>
          <template v-if="message.metrics.ttftMs != null && message.metrics.outputTokens > 0"> · </template>
          <template v-if="message.metrics.outputTokens > 0">{{ message.metrics.outputTokens }} tok</template>
        </span>
        <button
          v-if="message.content"
          type="button"
          data-testid="message-copy-btn"
          class="inline-flex items-center gap-1 rounded-md px-2 py-1 text-[11px] font-medium text-muted hover:bg-elevated hover:text-highlighted"
          :title="copy.copyMessage"
          @click="handleCopy"
        >
          <UIcon v-if="copied" name="i-kubai-check" class="size-3" aria-hidden="true" />
          <UIcon v-else name="i-kubai-copy" class="size-3" aria-hidden="true" />
          <span>{{ copied ? copy.copiedMessage : copy.copyMessage }}</span>
        </button>
        <button
          v-if="canRegenerate && !disabled"
          type="button"
          data-testid="message-regenerate-btn"
          class="inline-flex items-center gap-1 rounded-md px-2 py-1 text-[11px] font-medium text-muted hover:bg-elevated hover:text-highlighted"
          :title="copy.regenerate"
          @click="$emit('regenerate', message.id)"
        >
          <UIcon name="i-kubai-rotate-ccw" class="size-3" aria-hidden="true" />
          <span>{{ copy.regenerate }}</span>
        </button>
        <button
          v-if="!disabled"
          type="button"
          data-testid="message-delete-btn"
          class="inline-flex items-center gap-1 rounded-md px-1.5 py-1 text-[11px] font-medium text-muted hover:bg-error/10 hover:text-error"
          :title="copy.deleteMessage"
          @click="$emit('delete', message.id)"
        >
          <UIcon name="i-kubai-trash" class="size-3" aria-hidden="true" />
        </button>
      </div>
    </div>

    <!-- User Vision Attachments -->
    <div
      v-if="safeAttachments.length > 0"
      class="mb-2.5 flex flex-wrap gap-2"
    >
      <button
        v-for="att in safeAttachments"
        :key="att.id"
        type="button"
        data-testid="message-attachment-preview"
        class="group/thumb relative block cursor-zoom-in overflow-hidden rounded-lg border border-border bg-muted/40"
        @click="$emit('preview-image', att.dataUrl)"
      >
        <img
          :src="att.dataUrl"
          :alt="att.name"
          class="h-20 w-20 object-cover transition-transform group-hover/thumb:scale-105"
        />
      </button>
    </div>

    <!-- Collapsible Thinking / Reasoning Block -->
    <div
      v-if="message.role === 'assistant' && message.reasoning"
      data-testid="playground-thinking-block"
      class="mb-3 overflow-hidden rounded-lg border border-amber-500/25 bg-amber-50/50 dark:border-amber-500/20 dark:bg-amber-500/10"
    >
      <button
        type="button"
        data-testid="playground-thinking-toggle"
        class="flex w-full items-center justify-between gap-2 px-3 py-2 text-left text-xs font-medium text-amber-900 hover:bg-amber-500/10 dark:text-amber-200"
        :aria-expanded="thinkingExpanded"
        @click="thinkingExpanded = !thinkingExpanded"
      >
        <span class="inline-flex items-center gap-1.5">
          <UIcon name="i-kubai-sparkles" class="size-3.5" aria-hidden="true" />
          <span>{{ message.status === 'streaming' && !message.content ? copy.thinkingStreamingLabel : copy.thinkingLabel }}</span>
        </span>
        <UIcon
          name="i-kubai-chevron-down"
          class="size-3.5 transition-transform"
          :class="{ 'rotate-180': thinkingExpanded }"
          aria-hidden="true"
        />
      </button>
      <div
        v-if="thinkingExpanded"
        data-testid="playground-thinking-content"
        class="border-t border-amber-500/20 px-3 py-2.5 text-xs leading-relaxed text-amber-950/85 whitespace-pre-wrap break-words dark:text-amber-100/85"
      >
        {{ message.reasoning }}
      </div>
    </div>

    <!-- Message Body -->
    <div
      v-if="message.role === 'user' && message.content"
      class="whitespace-pre-wrap break-words text-sm leading-relaxed text-foreground"
    >
      {{ message.content }}
    </div>

    <!-- Sanitized Assistant Markdown -->
    <div
      v-else-if="message.role === 'assistant' && renderedMarkdownHtml"
      data-testid="playground-assistant-markdown"
      class="playground-prose text-sm leading-relaxed text-foreground"
      v-html="renderedMarkdownHtml"
    />

    <!-- Assistant Streaming Placeholder when waiting for first token -->
    <div
      v-else-if="message.role === 'assistant' && message.status === 'streaming' && !message.reasoning"
      class="flex items-center gap-1.5 py-1 text-xs text-muted-foreground"
    >
      <span class="h-1.5 w-1.5 animate-bounce rounded-full bg-muted-foreground/70 [animation-delay:-0.2s]" />
      <span class="h-1.5 w-1.5 animate-bounce rounded-full bg-muted-foreground/70 [animation-delay:-0.1s]" />
      <span class="h-1.5 w-1.5 animate-bounce rounded-full bg-muted-foreground/70" />
    </div>

    <!-- Safe Inline Images Extracted from Multimodal Chat Responses -->
    <div
      v-if="safeInlineImages.length > 0"
      data-testid="playground-inline-images"
      class="mt-3 grid grid-cols-1 gap-3 sm:grid-cols-2"
    >
      <div
        v-for="(imgSrc, idx) in safeInlineImages"
        :key="`${message.id}-img-${idx}`"
        class="overflow-hidden rounded-lg border border-border bg-muted/30"
      >
        <img
          :src="imgSrc"
          :alt="`Generated image ${idx + 1}`"
          loading="lazy"
          decoding="async"
          referrerpolicy="no-referrer"
          class="max-h-80 w-full cursor-zoom-in object-contain bg-black/5"
          @click="$emit('preview-image', imgSrc)"
        />
        <div class="flex items-center justify-end gap-1.5 border-t border-border px-2.5 py-1.5">
          <button
            type="button"
            class="inline-flex items-center gap-1 rounded px-2 py-0.5 text-[11px] font-medium text-muted hover:bg-elevated hover:text-highlighted"
            @click="downloadImageAsset(imgSrc, `playground-chat-${idx + 1}`)"
          >
            <UIcon name="i-kubai-download" class="size-3" aria-hidden="true" />
            <span>{{ copy.downloadPng }}</span>
          </button>
        </div>
      </div>
    </div>

    <!-- Inline Error -->
    <p
      v-if="message.error"
      role="alert"
      data-testid="playground-message-error"
      class="mt-2 rounded-lg border border-red-500/25 bg-red-500/10 px-3 py-2 text-xs text-red-700 dark:text-red-300"
    >
      {{ message.error }}
    </p>
  </article>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { useClipboard } from '@/composables/useClipboard'
import type { PlaygroundAndGrowthWave2Copy } from '@/features/overseas/playgroundCopy'
import type { ChatMessage } from './playgroundTypes'
import { downloadImageAsset, isSafeImageSrc, renderSafeMarkdown } from './playgroundUtils'

const props = defineProps<{
  message: ChatMessage
  copy: PlaygroundAndGrowthWave2Copy['playground']['studio']
  streamingLabel: string
  canRegenerate?: boolean
  disabled?: boolean
}>()

defineEmits<{
  (e: 'regenerate', id: string): void
  (e: 'delete', id: string): void
  (e: 'preview-image', src: string): void
}>()

const { copyToClipboard } = useClipboard()
const copied = ref(false)
const thinkingExpanded = ref(false)
let copiedTimer: ReturnType<typeof setTimeout> | undefined

const safeAttachments = computed(() =>
  (props.message.attachments ?? []).filter(att => isSafeImageSrc(att.dataUrl)),
)

const safeInlineImages = computed(() =>
  (props.message.inlineImages ?? []).filter(src => isSafeImageSrc(src)),
)

const renderedMarkdownHtml = computed(() => {
  if (props.message.role !== 'assistant' || !props.message.content) return ''
  return renderSafeMarkdown(props.message.content)
})

async function handleCopy() {
  if (!props.message.content) return
  if (!(await copyToClipboard(props.message.content))) return
  if (copiedTimer) clearTimeout(copiedTimer)
  copied.value = true
  copiedTimer = setTimeout(() => { copied.value = false }, 1800)
}

onBeforeUnmount(() => {
  if (copiedTimer) clearTimeout(copiedTimer)
})
</script>

<style scoped>
.playground-prose :deep(p) {
  margin: 0.45rem 0;
}
.playground-prose :deep(p:first-child) {
  margin-top: 0;
}
.playground-prose :deep(p:last-child) {
  margin-bottom: 0;
}
.playground-prose :deep(pre) {
  margin: 0.65rem 0;
  overflow-x: auto;
  border-radius: 0.5rem;
  border: 1px solid hsl(var(--border));
  background: hsl(var(--muted) / 0.65);
  padding: 0.75rem 0.9rem;
  font-size: 0.8rem;
  line-height: 1.5;
}
.playground-prose :deep(code) {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.85em;
}
.playground-prose :deep(:not(pre) > code) {
  border-radius: 0.25rem;
  background: hsl(var(--muted));
  padding: 0.1rem 0.35rem;
}
.playground-prose :deep(ul),
.playground-prose :deep(ol) {
  margin: 0.45rem 0;
  padding-left: 1.35rem;
}
.playground-prose :deep(ul) {
  list-style-type: disc;
}
.playground-prose :deep(ol) {
  list-style-type: decimal;
}
.playground-prose :deep(table) {
  margin: 0.65rem 0;
  width: 100%;
  border-collapse: collapse;
  font-size: 0.82rem;
}
.playground-prose :deep(th),
.playground-prose :deep(td) {
  border: 1px solid hsl(var(--border));
  padding: 0.35rem 0.6rem;
  text-align: left;
}
.playground-prose :deep(th) {
  background: hsl(var(--muted) / 0.6);
  font-weight: 600;
}
.playground-prose :deep(a) {
  color: hsl(var(--primary));
  text-decoration: underline;
  text-underline-offset: 2px;
}
.playground-prose :deep(blockquote) {
  margin: 0.5rem 0;
  border-left: 3px solid hsl(var(--border));
  padding-left: 0.75rem;
  color: hsl(var(--muted-foreground));
}
</style>

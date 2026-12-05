<template>
  <div
    v-if="open"
    data-testid="playground-code-modal"
    role="dialog"
    aria-modal="true"
    class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4 backdrop-blur-sm"
    @click.self="$emit('close')"
  >
    <div class="flex max-h-[88vh] w-full max-w-3xl flex-col overflow-hidden rounded-2xl border border-border bg-card shadow-2xl">
      <!-- Header -->
      <div class="flex items-start justify-between gap-3 border-b border-border px-5 py-4">
        <div class="min-w-0">
          <h2 class="text-base font-semibold text-foreground">{{ copy.codeModalTitle }}</h2>
          <p class="mt-0.5 text-xs text-muted-foreground">{{ copy.codeModalSubtitle }}</p>
        </div>
        <button
          type="button"
          data-testid="playground-code-modal-close"
          class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-muted-foreground hover:bg-muted hover:text-foreground"
          :aria-label="copy.close"
          @click="$emit('close')"
        >
          <X :size="16" aria-hidden="true" />
        </button>
      </div>

      <!-- Tabs -->
      <div class="flex flex-wrap items-center justify-between gap-2 border-b border-border bg-muted/35 px-5 py-2.5">
        <div class="flex flex-wrap items-center gap-1" role="tablist">
          <button
            v-for="tab in tabs"
            :key="tab.id"
            type="button"
            role="tab"
            :data-testid="`code-tab-${tab.id}`"
            :aria-selected="activeTab === tab.id"
            class="rounded-md px-2.5 py-1 text-xs font-medium transition-colors"
            :class="
              activeTab === tab.id
                ? 'bg-background text-foreground shadow-sm'
                : 'text-muted-foreground hover:text-foreground'
            "
            @click="activeTab = tab.id"
          >
            {{ tab.label }}
          </button>
        </div>

        <button
          type="button"
          data-testid="code-modal-copy"
          class="btn btn-primary inline-flex items-center gap-1.5 px-3 py-1 text-xs"
          @click="handleCopy"
        >
          <Check v-if="copied" :size="13" aria-hidden="true" />
          <Copy v-else :size="13" aria-hidden="true" />
          <span>{{ copied ? copy.codeCopied : copy.codeCopy }}</span>
        </button>
      </div>

      <!-- Code Display -->
      <div class="flex-1 overflow-auto bg-muted/20 p-4">
        <pre
          data-testid="code-modal-snippet"
          class="overflow-x-auto rounded-xl border border-border bg-background p-4 font-mono text-xs leading-relaxed text-foreground"
        ><code>{{ activeSnippet }}</code></pre>
      </div>

      <!-- Security Note -->
      <div class="flex items-center gap-2 border-t border-border bg-amber-50/50 px-5 py-2.5 text-[11px] text-amber-900 dark:bg-amber-500/10 dark:text-amber-200">
        <ShieldAlert :size="14" class="shrink-0" aria-hidden="true" />
        <span>{{ copy.codeSecurityNote }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { Check, Copy, ShieldAlert, X } from '@lucide/vue'
import { useClipboard } from '@/composables/useClipboard'
import type { PlaygroundAndGrowthWave2Copy } from '@/features/overseas/playgroundCopy'
import type { PlaygroundCodeSnippets } from './playgroundTypes'

type CodeTabId = 'curl' | 'python' | 'node' | 'claude'

const props = defineProps<{
  open: boolean
  snippets: PlaygroundCodeSnippets
  copy: PlaygroundAndGrowthWave2Copy['playground']['studio']
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

const { copyToClipboard } = useClipboard()
const activeTab = ref<CodeTabId>('curl')
const copied = ref(false)
let copiedTimer: ReturnType<typeof setTimeout> | undefined

const tabs = computed<Array<{ id: CodeTabId; label: string }>>(() => [
  { id: 'curl', label: props.copy.codeTabCurl },
  { id: 'python', label: props.copy.codeTabPython },
  { id: 'node', label: props.copy.codeTabNode },
  { id: 'claude', label: props.copy.codeTabClaude },
])

const activeSnippet = computed(() => {
  switch (activeTab.value) {
    case 'python': return props.snippets.python
    case 'node': return props.snippets.node
    case 'claude': return props.snippets.claudeEnv
    default: return props.snippets.curl
  }
})

watch(() => props.open, (isOpen) => {
  if (!isOpen) copied.value = false
})

async function handleCopy() {
  if (!(await copyToClipboard(activeSnippet.value))) return
  if (copiedTimer) clearTimeout(copiedTimer)
  copied.value = true
  copiedTimer = setTimeout(() => { copied.value = false }, 1800)
}

function handleKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && props.open) {
    emit('close')
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleKeydown)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleKeydown)
  if (copiedTimer) clearTimeout(copiedTimer)
})
</script>

<template>
  <!-- Must be acknowledged with the button: flat veil (no backdrop-blur), no outside-click / Escape dismissal. -->
  <UModal
    :open="!!displayedAnnouncement"
    :dismissible="false"
    :close="false"
    :title="displayedAnnouncement?.title"
    :ui="{
      overlay: 'z-[120] bg-elevated/75 dark:bg-black/68 backdrop-blur-none',
      content: 'z-[120] sm:max-w-2xl rounded-2xl ring-1 ring-default shadow-(--app-shadow-dialog)',
      body: 'max-h-[50dvh] overflow-y-auto',
      footer: 'justify-end'
    }"
  >
    <template #description>
      <span v-if="displayedAnnouncement" class="flex flex-wrap items-center gap-2">
        <UBadge v-if="!preview" color="primary" variant="subtle" size="sm" :label="t('announcements.unread')" />
        <span class="inline-flex items-center gap-1.5 text-muted">
          <UIcon name="i-kubai-clock" class="size-4" aria-hidden="true" />
          <time class="tabular-nums">{{ formatRelativeWithDateTime(displayedAnnouncement.created_at) }}</time>
        </span>
      </span>
    </template>

    <template #body>
      <div class="relative">
        <div class="absolute bottom-0 left-0 top-0 w-0.5 rounded-full bg-border"></div>
        <div class="pl-5">
          <div
            class="markdown-body prose prose-sm max-w-none dark:prose-invert"
            v-html="renderedContent"
          ></div>
        </div>
      </div>
    </template>

    <template #footer>
      <UButton
        data-testid="announcement-popup-dismiss"
        :color="preview ? 'neutral' : 'primary'"
        :variant="preview ? 'subtle' : 'solid'"
        :icon="preview ? 'i-kubai-x' : 'i-kubai-check'"
        :label="preview ? t('common.close') : t('announcements.markRead')"
        @click="handleDismiss"
      />
    </template>
  </UModal>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import { useAnnouncementStore } from '@/stores/announcements'
import { formatRelativeWithDateTime } from '@/utils/format'
import type { Announcement, UserAnnouncement } from '@/types'
import '@/styles/announcement-markdown.css'

type PreviewAnnouncement = Pick<Announcement | UserAnnouncement, 'title' | 'content' | 'created_at'>

const props = withDefaults(defineProps<{
  announcement?: PreviewAnnouncement | null
  preview?: boolean
}>(), {
  announcement: null,
  preview: false,
})

const emit = defineEmits<{
  close: []
}>()

const { t } = useI18n()
const announcementStore = useAnnouncementStore()
const displayedAnnouncement = computed(() => (
  props.preview ? props.announcement : announcementStore.currentPopup
))

marked.setOptions({
  breaks: true,
  gfm: true,
})

const renderedContent = computed(() => {
  const content = displayedAnnouncement.value?.content
  if (!content) return ''
  const html = marked.parse(content) as string
  return DOMPurify.sanitize(html)
})

function handleDismiss() {
  if (props.preview) {
    emit('close')
    return
  }
  announcementStore.dismissPopup()
}

watch(
  displayedAnnouncement,
  (popup) => {
    if (popup) {
      document.body.style.overflow = 'hidden'
    } else if (props.preview) {
      document.body.style.overflow = ''
    }
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  if (props.preview) {
    document.body.style.overflow = ''
  }
})
</script>

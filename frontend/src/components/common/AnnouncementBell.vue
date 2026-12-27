<template>
  <div>
    <!-- 铃铛按钮 -->
    <UButton
      color="neutral"
      variant="ghost"
      square
      class="relative max-md:min-h-11 max-md:min-w-11"
      :aria-label="t('announcements.title')"
      @click="openModal"
    >
      <UChip color="error" :show="unreadCount > 0" :text="unreadCount > 99 ? '99+' : undefined" inset>
        <UIcon name="i-kubai-bell" class="size-5 shrink-0" />
      </UChip>
    </UButton>

    <!-- 公告列表抽屉 -->
    <USlideover
      v-model:open="isModalOpen"
      :title="t('operations.notifications')"
      :description="unreadCount > 0 ? `${unreadCount} ${t('announcements.unread')}` : undefined"
      :ui="{
        overlay: 'bg-elevated/75 dark:bg-black/68 backdrop-blur-none',
        content: 'max-w-[min(28rem,100vw)]',
        header: 'pe-14 sm:pe-14',
        wrapper: 'min-w-0 flex-1',
        body: 'pb-[max(1rem,env(safe-area-inset-bottom))]',
        footer: 'border-t border-default bg-default justify-center py-3'
      }"
    >
      <template #actions>
        <UButton
          v-if="unreadCount > 0"
          color="neutral"
          variant="subtle"
          size="sm"
          icon="i-kubai-check"
          :label="t('announcements.markAllRead')"
          :disabled="loading"
          @click="markAllAsRead"
        />
      </template>

      <template #body>
        <!-- Loading -->
        <div v-if="loading && announcements.length === 0" class="space-y-3 py-2" aria-busy="true">
          <div v-for="n in 3" :key="n" class="flex items-start gap-3 px-1 py-2">
            <USkeleton class="size-9 shrink-0 rounded-xl" />
            <div class="min-w-0 flex-1 space-y-2">
              <div class="flex items-center justify-between gap-3">
                <USkeleton class="h-4 w-3/5" />
                <USkeleton class="h-3 w-12" />
              </div>
              <USkeleton class="h-3.5 w-4/5" />
            </div>
          </div>
        </div>

        <!-- Announcements List -->
        <div v-else-if="announcements.length > 0" class="-mx-2 space-y-1">
          <div
            v-for="item in announcements"
            :key="item.id"
            role="button"
            tabindex="0"
            class="group relative flex cursor-pointer items-center gap-3 rounded-xl px-3 py-3 transition-colors hover:bg-elevated/60 focus-visible:outline-2 focus-visible:outline-primary"
            :class="{ 'bg-elevated/40': !item.read_at }"
            @click="openDetail(item)"
            @keydown.enter.prevent="openDetail(item)"
            @keydown.space.prevent="openDetail(item)"
          >
            <div
              class="flex size-9 shrink-0 items-center justify-center rounded-xl ring-1 ring-inset ring-default"
              :class="!item.read_at ? 'bg-primary/10 text-primary' : 'bg-elevated text-dimmed'"
            >
              <UIcon :name="!item.read_at ? 'i-kubai-bell' : 'i-kubai-circle-check'" class="size-4" aria-hidden="true" />
            </div>

            <div class="flex min-w-0 flex-1 items-center justify-between gap-3">
              <div class="min-w-0 flex-1">
                <h3 class="truncate text-sm font-medium text-highlighted">
                  {{ item.title }}
                </h3>
                <div class="mt-1 flex items-center gap-2">
                  <time class="text-xs text-muted tabular-nums">
                    {{ formatRelativeTime(item.created_at) }}
                  </time>
                  <UBadge
                    v-if="!item.read_at"
                    color="primary"
                    variant="subtle"
                    size="xs"
                    :label="t('announcements.unread')"
                  />
                </div>
              </div>

              <UIcon
                name="i-kubai-chevron-right"
                class="size-4 shrink-0 text-dimmed transition-transform group-hover:translate-x-0.5"
                aria-hidden="true"
              />
            </div>

            <div
              v-if="!item.read_at"
              class="absolute bottom-2 left-0 top-2 w-0.5 rounded-full bg-primary"
            ></div>
          </div>
        </div>

        <!-- Empty State -->
        <EmptyState
          v-else
          :title="t('announcements.empty')"
          :description="t('announcements.emptyDescription')"
        />
      </template>

      <template #footer>
        <RouterLink
          to="/notifications"
          class="text-sm font-medium text-primary hover:underline"
          @click="closeModal"
        >
          {{ t('operations.notificationHistory') }}
        </RouterLink>
      </template>
    </USlideover>

    <!-- 公告详情 Modal (flat veil, zero backdrop-blur) -->
    <UModal
      :open="detailModalOpen && !!selectedAnnouncement"
      :title="selectedAnnouncement?.title"
      :ui="{
        overlay: 'bg-elevated/75 dark:bg-black/68 backdrop-blur-none',
        content: 'max-w-[calc(100vw-2rem)] sm:max-w-3xl rounded-2xl ring-1 ring-default shadow-(--app-shadow-dialog)',
        header: 'pe-14 sm:pe-14',
        wrapper: 'min-w-0 flex-1',
        body: 'max-h-[60dvh] overflow-y-auto',
        footer: 'flex-wrap justify-between gap-3 max-sm:pb-[max(0.875rem,env(safe-area-inset-bottom))]'
      }"
      @update:open="(open: boolean) => { if (!open) closeDetail() }"
    >
      <template #description>
        <span v-if="selectedAnnouncement" class="flex flex-wrap items-center gap-x-3 gap-y-1.5 text-muted">
          <NotificationKindBadge :kind="selectedAnnouncement.kind" />
          <span class="inline-flex items-center gap-1.5">
            <UIcon name="i-kubai-clock" class="size-3.5" aria-hidden="true" />
            <time class="tabular-nums">{{ formatRelativeWithDateTime(selectedAnnouncement.created_at) }}</time>
          </span>
          <UBadge
            :color="selectedAnnouncement.read_at ? 'neutral' : 'primary'"
            variant="subtle"
            size="xs"
            :label="selectedAnnouncement.read_at ? t('announcements.read') : t('announcements.unread')"
          />
        </span>
      </template>

      <template #body>
        <div v-if="selectedAnnouncement" class="relative">
          <div class="absolute bottom-0 left-0 top-0 w-0.5 rounded-full bg-border"></div>
          <div class="pl-5">
            <div
              class="markdown-body prose prose-sm max-w-none dark:prose-invert"
              v-html="renderMarkdown(selectedAnnouncement.content)"
            ></div>
          </div>
        </div>
      </template>

      <template #footer>
        <span v-if="selectedAnnouncement" class="text-xs text-muted">
          {{ selectedAnnouncement.read_at ? t('announcements.readStatus') : t('announcements.markReadHint') }}
        </span>
        <div v-if="selectedAnnouncement" class="flex flex-wrap items-center gap-2">
          <RouterLink
            v-if="selectedAnnouncement.action_url && (!selectedGroupTarget || availableChannelsEnabled)"
            :to="{ path: '/notifications', query: { id: selectedAnnouncement.id } }"
            class="inline-flex items-center rounded-lg border border-default bg-default px-3 py-1.5 text-sm font-medium text-default transition-colors hover:bg-elevated"
            @click="closeDetail(); closeModal()"
          >
            {{ t(selectedGroupTarget ? 'operations.openGroup' : 'operations.openPlan') }}
          </RouterLink>
          <UButton
            color="neutral"
            variant="subtle"
            :label="t('common.close')"
            @click="closeDetail"
          />
          <UButton
            v-if="!selectedAnnouncement.read_at"
            color="primary"
            variant="solid"
            icon="i-kubai-check"
            :label="t('announcements.markRead')"
            @click="markAsReadAndClose(selectedAnnouncement.id)"
          />
        </div>
      </template>
    </UModal>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { storeToRefs } from 'pinia'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import { useAppStore } from '@/stores/app'
import { useAnnouncementStore } from '@/stores/announcements'
import { formatRelativeTime, formatRelativeWithDateTime } from '@/utils/format'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import type { UserAnnouncement } from '@/types'
import EmptyState from './EmptyState.vue'
import NotificationKindBadge from './NotificationKindBadge.vue'
import '@/styles/announcement-markdown.css'

const { t } = useI18n()
const appStore = useAppStore()
const announcementStore = useAnnouncementStore()

marked.setOptions({
  breaks: true,
  gfm: true,
})

const { announcements, loading } = storeToRefs(announcementStore)
const unreadCount = computed(() => announcementStore.unreadCount)

const isModalOpen = ref(false)
const detailModalOpen = ref(false)
const selectedAnnouncement = ref<UserAnnouncement | null>(null)
const selectedGroupTarget = computed(() => Boolean(selectedAnnouncement.value?.group_id && !selectedAnnouncement.value.plan_id))
const availableChannelsEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.availableChannels))

function renderMarkdown(content: string): string {
  if (!content) return ''
  const html = marked.parse(content) as string
  return DOMPurify.sanitize(html)
}

function openModal() {
  isModalOpen.value = true
  void announcementStore.fetchAnnouncements()
}

function closeModal() {
  isModalOpen.value = false
}

function openDetail(announcement: UserAnnouncement) {
  selectedAnnouncement.value = announcement
  detailModalOpen.value = true
  if (!announcement.read_at) {
    void markAsRead(announcement.id)
  }
}

function closeDetail() {
  detailModalOpen.value = false
  selectedAnnouncement.value = null
}

async function markAsRead(id: number) {
  try {
    const markedOk = await announcementStore.markAsRead(id)
    if (!markedOk) appStore.showError(t('common.unknownError'))
    return markedOk
  } catch (err: any) {
    appStore.showError(err?.message || t('common.unknownError'))
    return false
  }
}

async function markAsReadAndClose(id: number) {
  if (!await markAsRead(id)) return
  appStore.showSuccess(t('announcements.markedAsRead'))
  closeDetail()
}

async function markAllAsRead() {
  try {
    await announcementStore.markAllAsRead()
    appStore.showSuccess(t('announcements.allMarkedAsRead'))
  } catch (err: any) {
    appStore.showError(err?.message || t('common.unknownError'))
  }
}

function handleEscape(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    if (detailModalOpen.value) {
      closeDetail()
    } else if (isModalOpen.value) {
      closeModal()
    }
  }
}

let refreshTimer: ReturnType<typeof setInterval> | undefined

function refreshVisible() {
  if (document.visibilityState !== 'hidden') void announcementStore.fetchAnnouncements()
}

onMounted(() => {
  document.addEventListener('keydown', handleEscape)
  document.addEventListener('visibilitychange', refreshVisible)
  refreshTimer = setInterval(refreshVisible, 60_000)
  refreshVisible()
})

onBeforeUnmount(() => {
  document.removeEventListener('keydown', handleEscape)
  document.removeEventListener('visibilitychange', refreshVisible)
  clearInterval(refreshTimer)
  document.body.style.overflow = ''
})

watch(
  [isModalOpen, detailModalOpen, () => announcementStore.currentPopup],
  ([modal, detail, popup]) => {
    document.body.style.overflow = (modal || detail || popup) ? 'hidden' : ''
  }
)
</script>

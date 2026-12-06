<template>
  <RouterLink
    :to="to"
    :aria-label="post.title"
    class="blog-story-card group flex min-w-0 flex-col rounded-[20px] focus-visible:outline-none"
    @pointerenter="prefetchPath(to)"
    @focus="prefetchPath(to)"
  >
    <BlogCoverImage
      :cover="post.cover_image"
      :alt="post.title"
      variant="card"
    />

    <div
      v-if="formattedDate"
      class="font-mono text-[11.5px] uppercase tracking-[0.06em] text-[var(--blog-muted)]"
      :class="compact ? 'mt-4' : 'mt-5'"
    >
      <time :datetime="post.published_at">{{ formattedDate }}</time>
    </div>

    <component
      :is="headingTag"
      class="text-balance font-semibold text-[var(--blog-fg)] group-hover:underline group-hover:decoration-[var(--blog-line-strong)] group-hover:underline-offset-4"
      :class="
        compact
          ? 'mt-1.5 text-[19px] leading-[1.2] tracking-[-0.025em] sm:text-[20px]'
          : 'mt-2 text-[22px] leading-[1.14] tracking-[-0.03em] sm:text-[24px]'
      "
    >
      {{ post.title }}
    </component>

    <p
      v-if="!compact && post.description"
      class="mt-2.5 line-clamp-3 text-[15px] leading-[1.6] text-[var(--blog-muted)]"
    >
      {{ post.description }}
    </p>
  </RouterLink>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import type { BlogSummary } from '@/api/blog'
import { prefetchPath } from '@/composables/useRoutePrefetch'
import BlogCoverImage from './BlogCoverImage.vue'
import { formatBlogDate } from './blogHelpers'

const props = withDefaults(
  defineProps<{
    post: BlogSummary
    to: string
    compact?: boolean
    headingTag?: 'h2' | 'h3'
  }>(),
  {
    compact: false,
    headingTag: 'h3',
  },
)

const { locale } = useI18n()
const formattedDate = computed(() => formatBlogDate(props.post.published_at, locale.value, 'short'))
</script>

<style scoped>
.blog-story-card:focus-visible :deep(.blog-cover-frame) {
  outline: 2px solid var(--blog-focus);
  outline-offset: 3px;
}
</style>

<template>
  <div
    class="blog-cover-frame relative isolate overflow-hidden bg-[var(--blog-surface)] ring-1 ring-inset ring-black/[0.06] dark:ring-white/[0.08]"
    :class="frameClasses"
  >
    <img
      :src="resolvedSrc"
      :alt="alt"
      :width="dimensions.width"
      :height="dimensions.height"
      :loading="priority ? 'eager' : 'lazy'"
      :decoding="priority ? 'sync' : 'async'"
      :fetchpriority="priority ? 'high' : undefined"
      class="blog-cover-img h-full w-full object-cover"
      :class="{ 'transition-transform duration-[1100ms] ease-out group-hover:scale-[1.035]': variant !== 'panoramic' }"
      @error="handleError"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { DEFAULT_BLOG_COVER, blogCoverUrl } from '@/api/blog'

const props = withDefaults(
  defineProps<{
    cover?: string | null
    alt: string
    variant?: 'lead' | 'card' | 'panoramic'
    priority?: boolean
  }>(),
  {
    cover: undefined,
    variant: 'card',
    priority: false,
  },
)

const fallbackActive = ref(false)

watch(
  () => props.cover,
  () => {
    fallbackActive.value = false
  },
)

const resolvedSrc = computed(() =>
  fallbackActive.value ? DEFAULT_BLOG_COVER : blogCoverUrl(props.cover),
)

const dimensions = computed(() => {
  if (props.variant === 'lead') {
    return { width: 1200, height: 750 }
  }
  if (props.variant === 'panoramic') {
    return { width: 1440, height: 560 }
  }
  return { width: 800, height: 600 }
})

const frameClasses = computed(() => {
  if (props.variant === 'lead') {
    return 'aspect-[4/3] sm:aspect-[16/10] rounded-[22px] md:rounded-[28px]'
  }
  if (props.variant === 'panoramic') {
    return 'h-[260px] w-full rounded-[22px] sm:h-[400px] md:h-[560px] md:rounded-[28px]'
  }
  return 'aspect-[4/3] rounded-[18px]'
})

function handleError() {
  if (!fallbackActive.value && resolvedSrc.value !== DEFAULT_BLOG_COVER) {
    fallbackActive.value = true
  }
}
</script>

<template>
  <nav class="space-y-6">
    <section v-for="category in groups" :key="category.id">
      <h2 v-if="category.articles.length !== 1 || category.articles[0].title !== category.name" class="mb-2 px-2.5 text-xs font-semibold text-muted-foreground">{{ category.name }}</h2>
      <RouterLink
        v-for="article in category.articles"
        :key="article.id"
        :to="articlePath(article.slug)"
        :aria-current="article.slug === active ? 'page' : undefined"
        @pointerenter="prefetchPath(articlePath(article.slug))"
        @focus="prefetchPath(articlePath(article.slug))"
        @click="$emit('navigate')"
        :class="['flex items-center justify-between gap-2 rounded-lg px-2.5 py-2 text-sm transition-colors', article.slug === active ? 'bg-muted font-semibold text-foreground' : 'text-muted-foreground hover:bg-muted/60 hover:text-foreground']"
      >
        <span class="break-words">{{ article.title }}</span>
        <LockKeyhole v-if="article.visibility === 'authenticated'" class="size-3 shrink-0" />
      </RouterLink>
    </section>
  </nav>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { LockKeyhole } from '@lucide/vue'
import type { DocNavigation } from '@/api/docs'
import { localizedPublicPath } from '@/i18n/localeConfig'
import { prefetchPath } from '@/composables/useRoutePrefetch'

const props = defineProps<{ navigation: DocNavigation; active?: string; lang?: string }>()
defineEmits<{ navigate: [] }>()
const { locale } = useI18n()
const effectiveLocale = computed(() => props.lang || locale.value)
const articlePath = (slug: string) => localizedPublicPath(`/docs/${encodeURIComponent(slug)}`, effectiveLocale.value)
const groups = computed(() => props.navigation.categories.map(category => ({
  ...category, articles: props.navigation.articles.filter(article => article.category_id === category.id),
})))
</script>

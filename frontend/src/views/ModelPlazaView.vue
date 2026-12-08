<template>
  <!-- 后台内嵌形态:?embedded=1 且已登录,套完整后台布局 -->
  <AppLayout v-if="isEmbedded">
    <PlazaCatalog :response="data" :loading="loading" :error="loadFailed" embedded @retry="loadCatalog(true)" />
  </AppLayout>

  <!-- 独立形态使用与首页一致的公开站点导航。 -->
  <div v-else class="public-model-plaza">
    <PublicSiteHeader />
    <main>
      <PlazaCatalog :response="data" :loading="loading" :error="loadFailed" @retry="loadCatalog(true)" />
      <aside
        v-if="!authStore.isAuthenticated"
        data-testid="plaza-guest-catalog-note"
        class="guest-catalog-note-wrap"
      >
        <div class="guest-catalog-note">
          <p>{{ t('modelPlaza.anonymousHint') }}</p>
          <RouterLink
            :to="{ path: '/login', query: { redirect: route.fullPath } }"
            class="guest-catalog-signin"
          >
            {{ t('modelPlaza.nav.login') }}
          </RouterLink>
        </div>
      </aside>
    </main>
    <PublicSiteFooter />
  </div>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import PublicSiteHeader from '@/components/public/PublicSiteHeader.vue'
import PublicSiteFooter from '@/components/public/PublicSiteFooter.vue'
import PlazaCatalog from '@/components/modelPlaza/PlazaCatalog.vue'
import { getModelPlaza, type ModelPlazaResponse } from '@/api/modelPlaza'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useOptionalPublicCacheStore } from '@/stores/publicCache'

const AppLayout = defineAsyncComponent(() => import('@/components/layout/AppLayout.vue'))

const route = useRoute()
const appStore = useAppStore()
const authStore = useAuthStore()
const publicCache = useOptionalPublicCacheStore()
const { t, locale } = useI18n()

// embedded=1 但未登录(如转发的链接)自动降级为独立形态。
const isEmbedded = computed(() => route.query.embedded === '1' && authStore.isAuthenticated)

const initialCached = publicCache?.peekModelPlaza(locale.value) ?? null
const data = ref<ModelPlazaResponse | null>(initialCached)
const loading = ref(!initialCached)
const loadFailed = ref(false)
const viewer = computed(() => authStore.isAuthenticated ? authStore.user?.id ?? true : null)
let currentRequest: AbortController | undefined

async function loadCatalog(force = false) {
  currentRequest?.abort()
  const request = new AbortController()
  currentRequest = request
  const cached = !force ? (publicCache?.peekModelPlaza(locale.value) ?? null) : null
  if (cached) {
    data.value = cached
    loading.value = false
    loadFailed.value = false
  } else {
    loading.value = true
    loadFailed.value = false
  }
  try {
    const response = publicCache
      ? await publicCache.getModelPlaza({
          locale: locale.value,
          signal: request.signal,
          force,
          onUpdate: (fresh) => {
            if (!request.signal.aborted) {
              data.value = fresh
              loadFailed.value = false
            }
          },
        })
      : await getModelPlaza({ signal: request.signal })
    if (!request.signal.aborted) data.value = response
  } catch {
    if (!request.signal.aborted && !data.value) loadFailed.value = true
  } finally {
    if (!request.signal.aborted) loading.value = false
  }
}

watch([locale, viewer], ([, account], previous) => {
  if (previous && previous[1] !== account) data.value = null
  void loadCatalog()
}, { immediate: true })

onMounted(() => {
  if (!appStore.publicSettingsLoaded) {
    void appStore.fetchPublicSettings()
  }
})
onBeforeUnmount(() => currentRequest?.abort())
</script>

<style scoped>
.public-model-plaza {
  display: flex;
  flex-direction: column;
  min-height: 100vh;
  background: #f5f5f7;
  color: #1d1d1f;
}

.public-model-plaza > main { flex: 1; }

.guest-catalog-note-wrap {
  max-width: 1380px;
  margin: 0 auto;
  padding: 0 32px 40px;
}

.guest-catalog-note {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 14px 18px;
  border: 1px solid #e5e8ef;
  border-radius: 14px;
  background: #ffffff;
  color: #4e5969;
  font-size: 13px;
  line-height: 1.55;
}

.guest-catalog-note p {
  margin: 0;
  min-width: 0;
  flex: 1 1 240px;
}

.guest-catalog-signin {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 36px;
  padding: 6px 14px;
  border: 1px solid #165dff;
  border-radius: 999px;
  color: #165dff;
  font-size: 13px;
  font-weight: 500;
  white-space: nowrap;
  transition: background-color 150ms, color 150ms;
}

.guest-catalog-signin:hover {
  background: #165dff;
  color: #ffffff;
}

.dark .public-model-plaza {
  background: #101011;
  color: #f5f5f7;
}

.dark .guest-catalog-note {
  border-color: #253147;
  background: #171f2e;
  color: #9aa7bd;
}

.dark .guest-catalog-signin {
  border-color: #4080ff;
  color: #4080ff;
}

.dark .guest-catalog-signin:hover {
  background: #4080ff;
  color: #ffffff;
}

@media (max-width: 800px) {
  .guest-catalog-note-wrap {
    padding: 0 18px 32px;
  }
}

@media (max-width: 600px) {
  .guest-catalog-note-wrap {
    padding: 0 16px 28px;
  }
}
</style>

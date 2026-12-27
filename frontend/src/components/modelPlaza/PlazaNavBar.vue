<template>
  <header
    class="sticky top-0 z-30 border-b border-default bg-default text-highlighted"
  >
    <div class="mx-auto flex max-w-7xl items-center justify-between gap-4 px-4 py-3 sm:px-6">
      <!-- 左:站点 logo + 名称 -->
      <div class="flex min-w-0 items-center gap-3">
        <template v-if="settings">
          <span
            class="flex h-9 w-9 shrink-0 items-center justify-center overflow-hidden rounded-lg border border-default bg-default"
          >
            <img :src="siteLogo || '/logo.svg'" alt="Logo" class="h-full w-full object-contain" />
          </span>
          <span class="truncate text-base font-semibold text-highlighted">
            {{ siteName }}
          </span>
        </template>
        <template v-else>
          <span class="h-9 w-9 shrink-0 animate-pulse motion-reduce:animate-none rounded-lg bg-elevated" aria-hidden="true"></span>
          <span class="h-5 w-28 animate-pulse motion-reduce:animate-none rounded-sm bg-elevated" aria-hidden="true"></span>
        </template>
      </div>

      <!-- 右:登录 / 回到后台 -->
      <UButton
        v-if="isAuthenticated"
        :to="backTarget"
        color="primary"
        variant="solid"
        size="md"
        class="shrink-0"
      >
        {{ t('modelPlaza.nav.backToDashboard') }}
      </UButton>
      <UButton
        v-else
        :to="{ path: '/login', query: { redirect: '/model-plaza' } }"
        color="primary"
        variant="solid"
        size="md"
        class="shrink-0"
      >
        {{ t('modelPlaza.nav.login') }}
      </UButton>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { sanitizeUrl } from '@/utils/url'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()

const settings = computed(() => appStore.cachedPublicSettings)
const siteName = computed(() => settings.value?.site_name || 'Sub2API')
const siteLogo = computed(() =>
  sanitizeUrl(settings.value?.site_logo || '', { allowRelative: true, allowDataUrl: true })
)
const isAuthenticated = computed(() => authStore.isAuthenticated)
const backTarget = computed(() => (authStore.isAdmin ? '/admin/dashboard' : '/dashboard'))
</script>

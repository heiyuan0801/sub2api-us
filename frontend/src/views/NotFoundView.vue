<template>
  <div
    class="relative flex min-h-dvh items-center justify-center overflow-hidden bg-(--app-page-bg) px-4 text-default"
  >
    <!-- Subtle Ambient Background -->
    <div class="pointer-events-none absolute inset-0 overflow-hidden" aria-hidden="true">
      <div
        class="absolute -right-40 -top-40 h-80 w-80 rounded-full bg-primary/10 blur-3xl"
      />
      <div
        class="absolute -bottom-40 -left-40 h-80 w-80 rounded-full bg-primary/10 blur-3xl"
      />
    </div>

    <div class="relative z-10 w-full max-w-md py-12 text-center">
      <!-- Flat Hairline Icon Plate -->
      <div class="mb-4 inline-flex size-16 items-center justify-center rounded-2xl bg-primary/10 text-primary ring-1 ring-inset ring-primary/20">
        <UIcon name="i-kubai-triangle-alert" class="size-8" aria-hidden="true" />
      </div>

      <!-- 404 Code & Copy -->
      <p class="text-sm font-semibold tracking-wider tabular-nums text-primary">404</p>
      <h1 class="mt-2 text-2xl font-bold tracking-tight text-highlighted text-balance sm:text-4xl">
        {{ t('errors.pageNotFound') }}
      </h1>
      <p class="mx-auto mt-3 max-w-md text-sm text-muted text-pretty sm:text-base">
        {{ t('errors.pageNotFoundDescription') }}
      </p>

      <!-- Action Buttons -->
      <div class="mt-8 flex w-full flex-col items-stretch justify-center gap-3 sm:flex-row sm:items-center">
        <UButton
          type="button"
          color="neutral"
          variant="outline"
          size="lg"
          icon="i-kubai-arrow-left"
          data-testid="not-found-back-btn"
          class="min-h-11 justify-center sm:min-h-0"
          @click="goBack"
        >
          {{ t('errors.goBack') }}
        </UButton>
        <RouterLink
          :to="primaryTarget"
          data-testid="not-found-primary-link"
          class="inline-flex min-h-11 items-center justify-center gap-2 rounded-lg bg-primary px-4 py-2.5 text-sm font-medium text-inverted shadow-none transition-opacity hover:opacity-90 sm:min-h-0"
        >
          <UIcon name="i-kubai-home" class="size-4 shrink-0" aria-hidden="true" />
          {{ primaryLabel }}
        </RouterLink>
      </div>

      <!-- Help Link -->
      <p class="mt-8 text-sm text-muted">
        {{ t('errors.needHelp') }}
        <RouterLink
          :to="supportTarget"
          data-testid="not-found-support-link"
          class="font-medium text-primary transition-colors hover:underline underline-offset-4"
        >
          {{ t('errors.contactSupport') }}
        </RouterLink>
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { RouterLink, useRouter } from 'vue-router'
import { localizedPublicPath } from '@/i18n/localeConfig'
import { useAuthStore } from '@/stores/auth'

const { t, locale } = useI18n()
const router = useRouter()
const authStore = useAuthStore()

const primaryTarget = computed(() =>
  authStore.isAuthenticated ? '/dashboard' : localizedPublicPath('/home', locale.value)
)
const primaryLabel = computed(() =>
  authStore.isAuthenticated ? t('errors.goToDashboard') : t('errors.goToHome')
)
const supportTarget = computed(() => localizedPublicPath('/support', locale.value))

function goBack(): void {
  router.back()
}
</script>

<template>
  <AuthLayout variant="recovery">
    <div class="space-y-6">
      <!-- Title -->
      <div>
        <span class="mb-1 inline-block text-xs font-medium text-primary">{{ t('publicSite.auth.recoveryEyebrow') }}</span>
        <h2 class="auth-heading">
          {{ t('auth.resetPasswordTitle') }}
        </h2>
        <p class="auth-sub">
          {{ t('auth.resetPasswordHint') }}
        </p>
      </div>

      <!-- Invalid Link State -->
      <div v-if="isInvalidLink" class="space-y-5">
        <div class="rounded-xl border border-amber-500/25 bg-amber-500/8 p-5">
          <div class="flex flex-col items-center gap-3 text-center">
            <div class="auth-success-badge flex size-12 items-center justify-center rounded-full bg-amber-500/15 text-amber-600 ring-1 ring-inset ring-amber-500/25 dark:text-amber-400">
              <Icon name="exclamationCircle" size="lg" />
            </div>
            <div class="space-y-1.5">
              <h3 class="text-base font-semibold text-highlighted">
                {{ t('auth.invalidResetLink') }}
              </h3>
              <p class="text-xs leading-5 text-muted">
                {{ t('auth.invalidResetLinkHint') }}
              </p>
            </div>
          </div>
        </div>

        <router-link
          to="/forgot-password"
          class="btn btn-primary inline-flex w-full items-center justify-center gap-2"
        >
          {{ t('auth.requestNewResetLink') }}
        </router-link>
      </div>

      <!-- Success State -->
      <div v-else-if="isSuccess" class="space-y-5">
        <div class="rounded-xl border border-emerald-500/25 bg-emerald-500/8 p-5">
          <div class="flex flex-col items-center gap-3 text-center">
            <div class="auth-success-badge flex size-12 items-center justify-center rounded-full bg-emerald-500/15 text-emerald-600 ring-1 ring-inset ring-emerald-500/25 dark:text-emerald-400">
              <Icon name="checkCircle" size="lg" />
            </div>
            <div class="space-y-1.5">
              <h3 class="text-base font-semibold text-highlighted">
                {{ t('auth.passwordResetSuccess') }}
              </h3>
              <p class="text-xs leading-5 text-muted">
                {{ t('auth.passwordResetSuccessHint') }}
              </p>
            </div>
          </div>
        </div>

        <router-link
          to="/login"
          class="btn btn-primary inline-flex w-full items-center justify-center gap-2"
        >
          <Icon name="login" size="md" />
          {{ t('auth.signIn') }}
        </router-link>
      </div>

      <!-- Form State -->
      <form v-else @submit.prevent="handleSubmit" class="space-y-5">
        <!-- Email (readonly) -->
        <div>
          <label for="email" class="input-label">
            {{ t('auth.emailLabel') }}
          </label>
          <input
            id="email"
            :value="email"
            type="email"
            readonly
            disabled
            class="input bg-muted! text-muted opacity-75"
          />
        </div>

        <!-- New Password Input -->
        <div>
          <label for="password" class="input-label">
            {{ t('auth.newPassword') }}
          </label>
          <UiInput
            id="password"
            v-model="formData.password"
            :type="showPassword ? 'text' : 'password'"
            required
            autocomplete="new-password"
            :disabled="isLoading"
            class="h-10 rounded-[10px] text-base"
            :class="{ 'input-error': errors.password }"
            :placeholder="t('auth.newPasswordPlaceholder')"
          >
            <template #leading>
              <UIcon name="i-kubai-lock" class="size-4 text-muted" aria-hidden="true" />
            </template>
            <template #trailing>
              <button
                type="button"
                :aria-label="showPassword ? t('publicSite.auth.hidePassword') : t('publicSite.auth.showPassword')"
                :aria-pressed="showPassword"
                class="flex size-8 items-center justify-center rounded-md text-muted transition-colors hover:text-highlighted"
                @click="showPassword = !showPassword"
              >
                <Icon v-if="showPassword" name="eyeOff" size="sm" />
                <Icon v-else name="eye" size="sm" />
              </button>
            </template>
          </UiInput>
        </div>

        <!-- Confirm Password Input -->
        <div>
          <label for="confirmPassword" class="input-label">
            {{ t('auth.confirmPassword') }}
          </label>
          <UiInput
            id="confirmPassword"
            v-model="formData.confirmPassword"
            :type="showConfirmPassword ? 'text' : 'password'"
            required
            autocomplete="new-password"
            :disabled="isLoading"
            class="h-10 rounded-[10px] text-base"
            :class="{ 'input-error': errors.confirmPassword }"
            :placeholder="t('auth.confirmPasswordPlaceholder')"
          >
            <template #leading>
              <UIcon name="i-kubai-lock" class="size-4 text-muted" aria-hidden="true" />
            </template>
            <template #trailing>
              <button
                type="button"
                :aria-label="showConfirmPassword ? t('publicSite.auth.hidePassword') : t('publicSite.auth.showPassword')"
                :aria-pressed="showConfirmPassword"
                class="flex size-8 items-center justify-center rounded-md text-muted transition-colors hover:text-highlighted"
                @click="showConfirmPassword = !showConfirmPassword"
              >
                <Icon v-if="showConfirmPassword" name="eyeOff" size="sm" />
                <Icon v-else name="eye" size="sm" />
              </button>
            </template>
          </UiInput>
        </div>

        <!-- Submit Button -->
        <Button
          variant="default"
          type="submit"
          :disabled="isLoading"
          class="h-10 w-full rounded-full"
        >
          <UIcon v-if="isLoading" name="i-kubai-loader-circle" class="size-4 animate-spin" aria-hidden="true" />
          <Icon v-else name="checkCircle" size="md" />
          {{ isLoading ? t('auth.resettingPassword') : t('auth.resetPassword') }}
        </Button>
      </form>
    </div>

    <!-- Footer -->
    <template #footer>
      <p class="text-muted">
        {{ t('auth.rememberedPassword') }}
        <router-link
          to="/login"
          class="rounded-sm font-medium text-primary transition-colors hover:text-primary/80 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
        >
          {{ t('auth.signIn') }}
        </router-link>
      </p>
    </template>
  </AuthLayout>
</template>

<script setup lang="ts">
import { Button } from '@/components/ui/button'
import { Input as UiInput } from '@/components/ui/input'

import { ref, reactive, computed, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { AuthLayout } from '@/components/layout'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores'
import { resetPassword } from '@/api/auth'

const { t } = useI18n()

// ==================== Router & Stores ====================

const route = useRoute()
const appStore = useAppStore()

// ==================== State ====================

const isLoading = ref<boolean>(false)
const isSuccess = ref<boolean>(false)
const errorMessage = ref<string>('')
const showPassword = ref<boolean>(false)
const showConfirmPassword = ref<boolean>(false)

// URL parameters
const email = ref<string>('')
const token = ref<string>('')

const formData = reactive({
  password: '',
  confirmPassword: ''
})

const errors = reactive({
  password: '',
  confirmPassword: ''
})

const validationToastMessage = computed(
  () => errors.password || errors.confirmPassword || ''
)

watch(validationToastMessage, (value, previousValue) => {
  if (value && value !== previousValue) {
    appStore.showError(value)
  }
})

// Check if the reset link is valid (has email and token)
const isInvalidLink = computed(() => !email.value || !token.value)

// ==================== Lifecycle ====================

onMounted(() => {
  // Get email and token from URL query parameters
  email.value = (route.query.email as string) || ''
  token.value = (route.query.token as string) || ''

  if (!email.value || !token.value) {
    appStore.showError(t('auth.invalidResetLink'))
  }
})

// ==================== Validation ====================

function validateForm(): boolean {
  errors.password = ''
  errors.confirmPassword = ''

  let isValid = true

  // Password validation
  if (!formData.password) {
    errors.password = t('auth.passwordRequired')
    isValid = false
  } else if (formData.password.length < 6) {
    errors.password = t('auth.passwordMinLength')
    isValid = false
  }

  // Confirm password validation
  if (!formData.confirmPassword) {
    errors.confirmPassword = t('auth.confirmPasswordRequired')
    isValid = false
  } else if (formData.password !== formData.confirmPassword) {
    errors.confirmPassword = t('auth.passwordsDoNotMatch')
    isValid = false
  }

  return isValid
}

// ==================== Form Handlers ====================

async function handleSubmit(): Promise<void> {
  errorMessage.value = ''

  if (!validateForm()) {
    return
  }

  isLoading.value = true

  try {
    await resetPassword({
      email: email.value,
      token: token.value,
      new_password: formData.password
    })

    isSuccess.value = true
    appStore.showSuccess(t('auth.passwordResetSuccess'))
  } catch (error: unknown) {
    const err = error as { message?: string; response?: { data?: { detail?: string; code?: string } } }

    // Check for invalid/expired token error
    if (err.response?.data?.code === 'INVALID_RESET_TOKEN') {
      errorMessage.value = t('auth.invalidOrExpiredToken')
    } else if (err.response?.data?.detail) {
      errorMessage.value = err.response.data.detail
    } else if (err.message) {
      errorMessage.value = err.message
    } else {
      errorMessage.value = t('auth.resetPasswordFailed')
    }

    appStore.showError(errorMessage.value)
  } finally {
    isLoading.value = false
  }
}
</script>

<style scoped>
.fade-enter-active,
.fade-leave-active {
  transition: all 0.3s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
  transform: translateY(-8px);
}
</style>

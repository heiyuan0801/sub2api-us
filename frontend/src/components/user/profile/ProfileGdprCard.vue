<template>
  <div class="card" data-testid="profile-gdpr-card">
    <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
      <h2 class="text-lg font-medium text-gray-900 dark:text-white">
        {{ t('profile.gdpr.title') }}
      </h2>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
        {{ t('profile.gdpr.description') }}
      </p>
    </div>

    <div class="divide-y divide-gray-100 px-6 dark:divide-dark-700">
      <!-- Data Export -->
      <div class="flex flex-col gap-3 py-5 sm:flex-row sm:items-center sm:justify-between">
        <div class="min-w-0">
          <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
            {{ t('profile.gdpr.exportTitle') }}
          </h3>
          <p class="mt-1 text-xs leading-5 text-gray-500 dark:text-gray-400">
            {{ t('profile.gdpr.exportDescription') }}
          </p>
        </div>
        <button
          type="button"
          class="btn btn-secondary btn-sm shrink-0 inline-flex items-center gap-1.5 whitespace-nowrap"
          :disabled="exporting"
          data-testid="gdpr-export-btn"
          @click="handleExportData"
        >
          <Download class="size-4" aria-hidden="true" />
          <span>{{ exporting ? t('profile.gdpr.exporting') : t('profile.gdpr.exportButton') }}</span>
        </button>
      </div>

      <!-- Account Deletion -->
      <div class="flex flex-col gap-3 py-5 sm:flex-row sm:items-center sm:justify-between">
        <div class="min-w-0">
          <h3 class="text-sm font-semibold text-red-600 dark:text-red-400">
            {{ t('profile.gdpr.deleteTitle') }}
          </h3>
          <p class="mt-1 text-xs leading-5 text-gray-500 dark:text-gray-400">
            {{ t('profile.gdpr.deleteDescription') }}
          </p>
        </div>
        <button
          type="button"
          class="btn btn-danger btn-sm shrink-0 inline-flex items-center gap-1.5 whitespace-nowrap"
          data-testid="gdpr-open-delete-btn"
          @click="openDeleteModal"
        >
          <Trash2 class="size-4" aria-hidden="true" />
          <span>{{ t('profile.gdpr.deleteButton') }}</span>
        </button>
      </div>
    </div>

    <!-- Delete Account Confirm Modal -->
    <BaseDialog
      :show="showDeleteModal"
      :title="t('profile.gdpr.deleteModalTitle')"
      width="narrow"
      @close="closeDeleteModal"
    >
      <div class="space-y-4">
        <div
          class="rounded-xl border border-red-200 bg-red-50/80 p-3.5 text-xs leading-5 text-red-700 dark:border-red-900/60 dark:bg-red-950/30 dark:text-red-300"
        >
          {{ t('profile.gdpr.deleteWarning') }}
        </div>

        <div>
          <label for="gdpr-confirm-email" class="mb-1.5 block text-xs font-medium text-foreground">
            {{ t('profile.gdpr.confirmEmailLabel') }}
          </label>
          <p v-if="userEmail" class="mb-1.5 font-mono text-xs text-muted-foreground">
            {{ userEmail }}
          </p>
          <input
            id="gdpr-confirm-email"
            v-model="confirmEmail"
            type="email"
            autocomplete="off"
            class="input text-sm"
            :placeholder="t('profile.gdpr.confirmEmailPlaceholder')"
            data-testid="gdpr-confirm-email-input"
            @input="deleteError = ''"
          />
        </div>

        <div>
          <label for="gdpr-confirm-password" class="mb-1.5 block text-xs font-medium text-foreground">
            {{ t('profile.gdpr.passwordLabel') }}
          </label>
          <input
            id="gdpr-confirm-password"
            v-model="password"
            type="password"
            autocomplete="current-password"
            class="input text-sm"
            :placeholder="t('profile.gdpr.passwordPlaceholder')"
            data-testid="gdpr-confirm-password-input"
            @input="deleteError = ''"
          />
        </div>

        <p
          v-if="deleteError"
          class="text-xs text-red-600 dark:text-red-400"
          role="alert"
          data-testid="gdpr-delete-error"
        >
          {{ deleteError }}
        </p>
      </div>

      <template #footer>
        <div class="flex justify-end gap-2">
          <button
            type="button"
            class="btn btn-secondary h-9 px-3.5 text-sm"
            :disabled="deleting"
            @click="closeDeleteModal"
          >
            {{ t('common.cancel') }}
          </button>
          <button
            type="button"
            class="btn btn-danger h-9 px-3.5 text-sm"
            :disabled="deleting || !isEmailConfirmed"
            data-testid="gdpr-confirm-delete-btn"
            @click="handleDeleteAccount"
          >
            {{ deleting ? t('profile.gdpr.deleting') : t('profile.gdpr.confirmDeleteButton') }}
          </button>
        </div>
      </template>
    </BaseDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Download, Trash2 } from '@lucide/vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { userAPI } from '@/api/user'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { extractApiErrorCode, extractApiErrorMessage } from '@/utils/apiError'

const props = defineProps<{
  userEmail: string
}>()

const { t } = useI18n()
const router = useRouter()
const appStore = useAppStore()
const authStore = useAuthStore()

const exporting = ref(false)
const showDeleteModal = ref(false)
const confirmEmail = ref('')
const password = ref('')
const deleting = ref(false)
const deleteError = ref('')

const isEmailConfirmed = computed(() => {
  const expected = props.userEmail.trim().toLowerCase()
  const entered = confirmEmail.value.trim().toLowerCase()
  return Boolean(expected) && entered === expected
})

async function handleExportData() {
  if (exporting.value) return
  exporting.value = true
  try {
    const blob = await userAPI.exportGdprData()
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = 'account-data-export.json'
    link.style.display = 'none'
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    setTimeout(() => URL.revokeObjectURL(url), 1000)
    appStore.showSuccess(t('profile.gdpr.exportSuccess'))
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    exporting.value = false
  }
}

function openDeleteModal() {
  confirmEmail.value = ''
  password.value = ''
  deleteError.value = ''
  showDeleteModal.value = true
}

function closeDeleteModal() {
  if (deleting.value) return
  showDeleteModal.value = false
}

async function handleDeleteAccount() {
  if (deleting.value) return
  if (!isEmailConfirmed.value) {
    deleteError.value = t('profile.gdpr.emailMismatch')
    return
  }
  deleting.value = true
  deleteError.value = ''
  try {
    await userAPI.deleteGdprAccount({
      confirm_email: confirmEmail.value.trim(),
      ...(password.value ? { password: password.value } : {}),
    })
    showDeleteModal.value = false
    appStore.showSuccess(t('profile.gdpr.deleteSuccess'))
    await authStore.logout()
    await router.push('/login')
  } catch (err: unknown) {
    const code = extractApiErrorCode(err)
    if (code === 'ADMIN_ACCOUNT_DELETE_FORBIDDEN') {
      deleteError.value = t('profile.gdpr.adminForbidden')
    } else if (code === 'TEAM_OWNERSHIP_ACTIVE') {
      deleteError.value = t('profile.gdpr.teamOwnershipActive')
    } else {
      deleteError.value = extractApiErrorMessage(err, t('common.error'))
    }
    appStore.showError(deleteError.value)
  } finally {
    deleting.value = false
  }
}
</script>

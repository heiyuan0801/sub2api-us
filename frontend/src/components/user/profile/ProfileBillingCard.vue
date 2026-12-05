<template>
  <div class="card" data-testid="profile-billing-card">
    <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
      <h2 class="text-lg font-medium text-gray-900 dark:text-white">
        {{ t('profile.billing.title') }}
      </h2>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
        {{ t('profile.billing.description') }}
      </p>
    </div>

    <div class="px-6 py-6">
      <div v-if="loading" class="flex items-center justify-center py-6">
        <div class="h-6 w-6 animate-spin rounded-full border-b-2 border-primary-500" />
      </div>

      <form v-else class="space-y-4" @submit.prevent="handleSave">
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div>
            <label for="billing-name" class="input-label">
              {{ t('profile.billing.name') }}
            </label>
            <input
              id="billing-name"
              v-model="form.billing_name"
              type="text"
              maxlength="200"
              class="input"
              :placeholder="t('profile.billing.namePlaceholder')"
            />
          </div>

          <div>
            <label for="billing-country" class="input-label">
              {{ t('profile.billing.country') }}
            </label>
            <input
              id="billing-country"
              v-model="form.billing_country"
              type="text"
              maxlength="100"
              class="input"
              :placeholder="t('profile.billing.countryPlaceholder')"
            />
          </div>
        </div>

        <div>
          <label for="billing-tax-id" class="input-label">
            {{ t('profile.billing.taxId') }}
          </label>
          <input
            id="billing-tax-id"
            v-model="form.billing_tax_id"
            type="text"
            maxlength="100"
            class="input font-mono text-sm"
            :placeholder="t('profile.billing.taxIdPlaceholder')"
          />
          <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
            {{ t('profile.billing.taxIdHint') }}
          </p>
        </div>

        <div>
          <label for="billing-address" class="input-label">
            {{ t('profile.billing.address') }}
          </label>
          <textarea
            id="billing-address"
            v-model="form.billing_address"
            rows="3"
            maxlength="1000"
            class="input"
            :placeholder="t('profile.billing.addressPlaceholder')"
          />
        </div>

        <div class="flex items-center justify-between gap-3 pt-2">
          <p class="text-xs text-gray-500 dark:text-gray-400">
            {{ t('profile.billing.receiptNote') }}
          </p>
          <button
            type="submit"
            :disabled="saving"
            class="btn btn-primary btn-sm whitespace-nowrap"
            data-testid="save-billing-profile-btn"
          >
            {{ saving ? t('common.saving') : t('common.save') }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { userAPI } from '@/api/user'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t } = useI18n()
const appStore = useAppStore()

const loading = ref(true)
const saving = ref(false)
const form = reactive({
  billing_name: '',
  billing_address: '',
  billing_country: '',
  billing_tax_id: '',
})

async function loadBillingProfile() {
  loading.value = true
  try {
    const profile = await userAPI.getBillingProfile()
    form.billing_name = profile.billing_name || ''
    form.billing_address = profile.billing_address || ''
    form.billing_country = profile.billing_country || ''
    form.billing_tax_id = profile.billing_tax_id || ''
  } catch {
    // Keep empty defaults if billing profile cannot be fetched yet
  } finally {
    loading.value = false
  }
}

async function handleSave() {
  if (saving.value) return
  saving.value = true
  try {
    const updated = await userAPI.updateBillingProfile({
      billing_name: form.billing_name.trim(),
      billing_address: form.billing_address.trim(),
      billing_country: form.billing_country.trim(),
      billing_tax_id: form.billing_tax_id.trim(),
    })
    form.billing_name = updated.billing_name || ''
    form.billing_address = updated.billing_address || ''
    form.billing_country = updated.billing_country || ''
    form.billing_tax_id = updated.billing_tax_id || ''
    appStore.showSuccess(t('profile.billing.saveSuccess'))
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  void loadBillingProfile()
})
</script>

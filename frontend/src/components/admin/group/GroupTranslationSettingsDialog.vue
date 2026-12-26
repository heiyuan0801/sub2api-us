<template>
  <BaseDialog
    :show="show"
    :title="t('admin.groups.translationSettings.title')"
    width="normal"
    :z-index="zIndex"
    @close="handleClose"
  >
    <div v-if="loading" class="flex items-center justify-center py-10">
      <LoadingSpinner size="md" />
    </div>

    <form
      v-else
      id="group-translation-settings-form"
      class="space-y-4"
      @submit.prevent="handleSave"
    >
      <p class="text-sm text-muted-foreground">
        {{ t('admin.groups.translationSettings.description') }}
      </p>

      <UAlert v-if="loadError" color="error" variant="subtle" icon="i-kubai-circle-alert" :description="loadError" />

      <fieldset class="space-y-2">
        <legend class="input-label mb-1">
          {{ t('admin.groups.translationSettings.providerLabel') }}
        </legend>
        <div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
          <label
            class="flex cursor-pointer items-start gap-2.5 rounded-lg border p-3 transition-colors"
            :class="
              form.provider === 'bilibili'
                ? 'border-primary bg-primary/5'
                : 'border-border bg-card hover:bg-accent/50'
            "
          >
            <input
              v-model="form.provider"
              type="radio"
              value="bilibili"
              data-testid="provider-bilibili"
              class="mt-0.5 accent-primary"
            />
            <span class="min-w-0">
              <span class="block text-sm font-medium text-foreground">
                {{ t('admin.groups.translationSettings.providerBilibili') }}
              </span>
              <span class="mt-0.5 block text-xs text-muted-foreground">
                {{ t('admin.groups.translationSettings.providerBilibiliHint') }}
              </span>
            </span>
          </label>

          <label
            class="flex cursor-pointer items-start gap-2.5 rounded-lg border p-3 transition-colors"
            :class="
              form.provider === 'openai'
                ? 'border-primary bg-primary/5'
                : 'border-border bg-card hover:bg-accent/50'
            "
          >
            <input
              v-model="form.provider"
              type="radio"
              value="openai"
              data-testid="provider-openai"
              class="mt-0.5 accent-primary"
            />
            <span class="min-w-0">
              <span class="block text-sm font-medium text-foreground">
                {{ t('admin.groups.translationSettings.providerOpenAI') }}
              </span>
              <span class="mt-0.5 block text-xs text-muted-foreground">
                {{ t('admin.groups.translationSettings.providerOpenAIHint') }}
              </span>
            </span>
          </label>
        </div>
      </fieldset>

      <div v-if="form.provider === 'openai'" class="space-y-4 rounded-lg border border-border bg-muted/30 p-4">
        <div>
          <label class="input-label" for="group-translation-base-url">
            {{ t('admin.groups.translationSettings.baseUrlLabel') }}
          </label>
          <input
            id="group-translation-base-url"
            v-model="form.base_url"
            data-testid="translation-base-url"
            type="url"
            class="input"
            :placeholder="t('admin.groups.translationSettings.baseUrlPlaceholder')"
            required
          />
          <p class="input-hint">
            {{ t('admin.groups.translationSettings.baseUrlHint') }}
          </p>
        </div>

        <div>
          <label class="input-label" for="group-translation-model">
            {{ t('admin.groups.translationSettings.modelLabel') }}
          </label>
          <input
            id="group-translation-model"
            v-model="form.model"
            data-testid="translation-model"
            type="text"
            class="input"
            :placeholder="t('admin.groups.translationSettings.modelPlaceholder')"
            required
          />
        </div>

        <div class="space-y-2">
          <div class="flex items-center justify-between gap-2">
            <label class="input-label mb-0" for="group-translation-api-key">
              {{ t('admin.groups.translationSettings.apiKeyLabel') }}
            </label>
            <UBadge
              v-if="hasApiKey && !clearApiKey"
              data-testid="translation-key-configured"
              size="xs"
              color="success"
              variant="subtle"
            >
              {{ t('admin.groups.translationSettings.apiKeyConfigured') }}
            </UBadge>
            <UBadge
              v-else-if="clearApiKey"
              data-testid="translation-key-will-clear"
              size="xs"
              color="warning"
              variant="subtle"
            >
              {{ t('admin.groups.translationSettings.apiKeyWillClear') }}
            </UBadge>
          </div>

          <input
            id="group-translation-api-key"
            v-model="apiKeyInput"
            data-testid="translation-api-key"
            type="password"
            autocomplete="new-password"
            class="input"
            :placeholder="
              hasApiKey && !clearApiKey
                ? t('admin.groups.translationSettings.apiKeyKeepPlaceholder')
                : t('admin.groups.translationSettings.apiKeyPlaceholder')
            "
            @input="onApiKeyInput"
          />

          <div class="flex items-center justify-between gap-2">
            <p class="input-hint mt-0">
              {{ t('admin.groups.translationSettings.apiKeyNeverEchoedHint') }}
            </p>
            <button
              v-if="hasApiKey"
              type="button"
              data-testid="translation-clear-api-key"
              class="shrink-0 text-xs font-medium text-destructive hover:underline"
              @click="toggleClearApiKey"
            >
              {{
                clearApiKey
                  ? t('admin.groups.translationSettings.undoClearApiKey')
                  : t('admin.groups.translationSettings.clearApiKey')
              }}
            </button>
          </div>
        </div>
      </div>

      <div
        v-else
        class="rounded-lg border border-border bg-muted/30 px-3.5 py-3 text-xs leading-relaxed text-muted-foreground"
      >
        {{ t('admin.groups.translationSettings.bilibiliNotice') }}
      </div>
    </form>

    <template #footer>
      <div class="flex items-center justify-end gap-2">
        <button type="button" class="btn btn-secondary" :disabled="saving" @click="handleClose">
          {{ t('common.cancel') }}
        </button>
        <button
          type="submit"
          form="group-translation-settings-form"
          data-testid="translation-settings-save"
          class="btn btn-primary"
          :disabled="loading || saving"
        >
          {{ saving ? t('admin.groups.saving') : t('common.save') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { onBeforeUnmount, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import UAlert from '@nuxt/ui/components/Alert.vue'
import UBadge from '@nuxt/ui/components/Badge.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { groupsAPI } from '@/api/admin/groups'
import { useAppStore } from '@/stores/app'
import type {
  GroupTranslationProvider,
  GroupTranslationSettings,
  UpdateGroupTranslationSettingsRequest
} from '@/types'

const props = withDefaults(
  defineProps<{
    show: boolean
    zIndex?: number
  }>(),
  { zIndex: 60 }
)

const emit = defineEmits<{
  close: []
  saved: [settings: GroupTranslationSettings]
}>()

const { t } = useI18n()
const appStore = useAppStore()

const loading = ref(false)
const saving = ref(false)
const loadError = ref('')
const hasApiKey = ref(false)
const apiKeyInput = ref('')
const clearApiKey = ref(false)

const form = reactive<{
  provider: GroupTranslationProvider
  base_url: string
  model: string
}>({
  provider: 'bilibili',
  base_url: '',
  model: ''
})

let abortController: AbortController | null = null
let loadSeq = 0

function resetSensitiveState() {
  apiKeyInput.value = ''
  clearApiKey.value = false
}

function applySettings(settings: GroupTranslationSettings) {
  form.provider = settings.provider === 'openai' ? 'openai' : 'bilibili'
  form.base_url = settings.base_url || ''
  form.model = settings.model || ''
  hasApiKey.value = Boolean(settings.has_api_key)
  resetSensitiveState()
}

async function fetchSettings() {
  abortController?.abort()
  const controller = new AbortController()
  abortController = controller
  const seq = ++loadSeq

  loading.value = true
  loadError.value = ''
  try {
    const data = await groupsAPI.getTranslationSettings({ signal: controller.signal })
    if (seq !== loadSeq || controller.signal.aborted) return
    applySettings(data)
  } catch (error: any) {
    if (seq !== loadSeq || controller.signal.aborted || error?.code === 'ERR_CANCELED') return
    loadError.value = error?.message || t('admin.groups.translationSettings.loadFailed')
  } finally {
    if (seq === loadSeq) {
      loading.value = false
    }
  }
}

function onApiKeyInput() {
  if (apiKeyInput.value.trim() !== '') {
    clearApiKey.value = false
  }
}

function toggleClearApiKey() {
  clearApiKey.value = !clearApiKey.value
  if (clearApiKey.value) {
    apiKeyInput.value = ''
  }
}

function handleClose() {
  if (saving.value) return
  abortController?.abort()
  emit('close')
}

async function handleSave() {
  saving.value = true
  try {
    const payload: UpdateGroupTranslationSettingsRequest = {
      provider: form.provider,
      base_url: form.base_url.trim(),
      model: form.model.trim()
    }
    const trimmedKey = apiKeyInput.value.trim()
    if (trimmedKey !== '') {
      payload.api_key = trimmedKey
    } else if (clearApiKey.value) {
      payload.api_key = ''
    }

    const updated = await groupsAPI.updateTranslationSettings(payload)
    applySettings(updated)
    appStore.showSuccess(t('admin.groups.translationSettings.saveSuccess'))
    emit('saved', updated)
    emit('close')
  } catch (error: any) {
    appStore.showError(error?.message || t('admin.groups.translationSettings.saveFailed'))
  } finally {
    saving.value = false
  }
}

watch(
  () => props.show,
  (visible) => {
    if (visible) {
      resetSensitiveState()
      void fetchSettings()
    } else {
      abortController?.abort()
    }
  },
  { immediate: true }
)

onBeforeUnmount(() => {
  abortController?.abort()
})
</script>

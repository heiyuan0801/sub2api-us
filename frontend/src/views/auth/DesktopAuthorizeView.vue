<template>
  <AuthLayout>
    <main aria-labelledby="desktop-auth-title" :aria-busy="status === 'loading' || busy">
      <div class="flex items-center gap-3">
        <div class="flex size-10 shrink-0 items-center justify-center rounded-xl bg-primary/10 text-primary">
          <UIcon name="i-kubai-monitor" class="size-5" aria-hidden="true" />
        </div>
        <h2 id="desktop-auth-title" class="text-lg font-semibold text-highlighted">{{ t('desktopAuth.title') }}</h2>
      </div>
      <p v-if="status === 'loading'" role="status" class="my-6 text-center text-sm text-muted">
        {{ t('desktopAuth.loading') }}
      </p>
      <div v-else-if="status === 'pending'" class="mt-4 space-y-4">
        <dl class="space-y-3">
          <div>
            <dt class="text-xs font-medium text-muted">{{ t('desktopAuth.account') }}</dt>
            <dd data-testid="account" class="mt-1 break-all text-sm font-medium text-highlighted" dir="auto">
              {{ auth.user?.email || auth.user?.username || auth.user?.id }}
            </dd>
          </div>
          <div class="rounded-xl border border-default bg-muted px-4 py-3">
            <dt class="flex flex-wrap items-center justify-between gap-1 text-xs font-medium text-muted">
              <span>{{ t('desktopAuth.code') }}</span>
              <span class="inline-flex items-center gap-1 tabular-nums" role="timer">
                <UIcon name="i-kubai-clock" class="size-3.5" aria-hidden="true" />
                {{ t('desktopAuth.remaining', { time: timeLeft }) }}
              </span>
            </dt>
            <dd data-testid="confirmation-code" class="mt-2 text-center font-mono text-2xl font-semibold tracking-widest text-highlighted" dir="ltr">
              {{ code }}
            </dd>
          </div>
        </dl>
        <fieldset v-if="modelKeys?.length" :disabled="busy" class="min-w-0 space-y-1.5">
          <legend class="mb-1 text-sm font-medium text-highlighted">{{ t('desktopAuth.modelKey') }}</legend>
          <div class="max-h-44 space-y-1.5 overflow-y-auto">
            <label v-for="item in modelKeys" :key="item.id"
              class="flex min-h-11 cursor-pointer items-center gap-3 rounded-xl border px-3 py-2 focus-within:border-primary"
              :class="selection === item.id ? 'border-primary bg-primary/5' : 'border-default hover:bg-muted'">
              <input v-model="selection" type="radio" name="model-key" :value="item.id"
                :data-testid="'model-key-' + item.id" class="size-4 shrink-0 accent-primary" />
              <span class="min-w-0 text-sm">
                <bdi class="block break-all font-medium text-highlighted">{{ item.name }}</bdi>
                <span class="block break-all text-xs text-muted">
                  <bdi>{{ item.group_name }}</bdi> · {{ item.platform === 'openai' ? 'OpenAI' : 'Anthropic' }}
                </span>
              </span>
            </label>
          </div>
          <label class="flex min-h-11 cursor-pointer items-center gap-3 rounded-xl border px-3 py-2 text-sm focus-within:border-primary"
            :class="selection === 0 ? 'border-primary bg-primary/5' : 'border-default hover:bg-muted'">
            <input v-model="selection" type="radio" name="model-key" :value="0"
              data-testid="profile-only" class="size-4 shrink-0 accent-primary" />
            {{ t('desktopAuth.profileOnly') }}
          </label>
        </fieldset>
        <div v-else-if="modelKeys" class="space-y-2.5 rounded-xl border border-default p-3 text-sm">
          <p class="text-default">{{ t('desktopAuth.noKeys') }}</p>
          <p v-if="createdKey" role="status" class="text-muted">{{ t('desktopAuth.waitForKey') }}</p>
          <p v-else-if="groupStatus !== 'ready'" role="status" class="text-muted">{{ t('desktopAuth.' + groupStatus) }}</p>
          <fieldset v-else :disabled="busy" class="min-w-0 space-y-2">
            <legend class="mb-1 text-sm font-medium text-highlighted">{{ t('desktopAuth.billingGroup') }}</legend>
            <div class="max-h-36 overflow-y-auto">
              <label v-for="group in groups" :key="group.id"
                class="flex min-h-11 cursor-pointer items-center gap-2 rounded-lg px-2 py-1.5 focus-within:bg-muted"
                :class="groupID === group.id ? 'bg-primary/5' : 'hover:bg-muted'">
                <input v-model="groupID" type="radio" name="billing-group" :value="group.id"
                  :data-testid="'group-' + group.id" class="size-4 shrink-0 accent-primary" />
                <bdi class="min-w-0 grow break-all text-highlighted">{{ group.name }}</bdi>
                <span class="text-xs text-muted">{{ group.platform === 'openai' ? 'OpenAI' : 'Anthropic' }}</span>
              </label>
            </div>
            <p id="desktop-key-hint" class="text-xs leading-relaxed text-muted">{{ t('desktopAuth.createHint') }}</p>
            <Button data-testid="create-key" variant="outline" class="min-h-11 w-full rounded-full" type="button"
              aria-describedby="desktop-key-hint" :disabled="busy || !groupID" @click="createKey">
              {{ t(creating ? 'desktopAuth.creating' : 'desktopAuth.createDesktopKey') }}
            </Button>
            <p v-if="createFailed" role="alert" class="text-error">{{ t('desktopAuth.createFailed') }}</p>
          </fieldset>
          <div class="flex flex-wrap items-center gap-x-5 gap-y-1">
            <a href="/keys" target="_blank" rel="noopener noreferrer" data-testid="manage-keys"
              class="inline-flex items-center gap-1 font-medium text-primary hover:underline">
              {{ t('desktopAuth.createKey') }}
              <UIcon name="i-kubai-external-link" class="size-3.5" aria-hidden="true" />
            </a>
            <button data-testid="reload-keys" type="button" class="font-medium text-primary hover:underline"
              :disabled="busy" @click="refreshKeys">{{ t('desktopAuth.reloadKeys') }}</button>
          </div>
        </div>
        <div class="space-y-2 text-sm leading-relaxed">
          <p class="flex gap-2 text-default">
            <UIcon name="i-kubai-shield-check" class="mt-1 size-4 shrink-0 text-primary" aria-hidden="true" />
            <span id="desktop-access" aria-live="polite">
              {{ selection ? t('desktopAuth.modelAccess') : t('desktopAuth.access') }}
            </span>
          </p>
          <p id="desktop-warning" class="flex gap-2 text-warning">
            <UIcon name="i-kubai-triangle-alert" class="mt-1 size-4 shrink-0" aria-hidden="true" />
            <span>{{ t('desktopAuth.confirm') }}</span>
          </p>
        </div>
        <div class="grid grid-cols-[minmax(0,1fr)_minmax(0,1.6fr)] gap-3">
          <Button data-testid="deny" variant="outline" class="h-11 rounded-full" type="button" :disabled="busy" @click="decide(false)">
            {{ t('desktopAuth.deny') }}
          </Button>
          <Button data-testid="approve" class="h-11 rounded-full" type="button"
            aria-describedby="desktop-access desktop-warning" :disabled="busy || selection === null" @click="decide(true)">
            {{ selection ? t('desktopAuth.allowModels') : t('desktopAuth.allow') }}
          </Button>
        </div>
        <p v-if="submitting" role="status" class="text-center text-sm text-muted">{{ t('desktopAuth.submitting') }}</p>
      </div>
      <div v-else class="mt-6 space-y-3 text-center" :role="status === 'failed' ? 'alert' : 'status'">
        <div class="flex justify-center">
          <UIcon v-if="status === 'approved'" name="i-kubai-circle-check" class="size-10 text-success" aria-hidden="true" />
          <UIcon v-else-if="status === 'expired'" name="i-kubai-clock" class="size-10 text-muted" aria-hidden="true" />
          <UIcon v-else name="i-kubai-triangle-alert" class="size-10 text-warning" aria-hidden="true" />
        </div>
        <h3 class="font-semibold text-highlighted">{{ t('desktopAuth.' + status) }}</h3>
        <p class="text-sm leading-relaxed text-muted">{{ t('desktopAuth.' + hints[status]) }}</p>
        <Button v-if="status === 'failed'" type="button" variant="outline" class="rounded-full" @click="load">
          {{ t('desktopAuth.retry') }}
        </Button>
        <Button v-if="status === 'changed'" type="button" variant="outline" class="rounded-full" @click="reload">
          {{ t('desktopAuth.refresh') }}
        </Button>
      </div>
    </main>
  </AuthLayout>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { desktopAuthAPI, type DesktopDecision, type DesktopModelKey, type DesktopRequestInfo } from '@/api/desktopAuth'
import { userGroupsAPI } from '@/api/groups'
import type { Group } from '@/types'
import { getStoredUserID } from '@/api/tokenRefresh'
import AuthLayout from '@/components/layout/AuthLayout.vue'
import { useAuthStore } from '@/stores/auth'
import { Button } from '@/components/ui/button'

const { t } = useI18n()
const route = useRoute()
const auth = useAuthStore()
const hints = {
  approved: 'approvedHint', denied: 'deniedHint', expired: 'restart', invalid: 'restart',
  failed: 'failedHint', changed: 'changedHint'
} as const
type State = 'loading' | 'pending' | keyof typeof hints
const status = ref<State>('loading')
const submitting = ref(false)
const creating = ref(false)
const busy = computed(() => submitting.value || creating.value)
const groups = ref<Pick<Group, 'id' | 'name' | 'platform'>[]>([])
const groupStatus = ref<'loadingGroups' | 'groupError' | 'noGroups' | 'ready'>('loadingGroups')
const groupID = ref<number>()
const createFailed = ref(false)
const createdKey = ref<{ id: number; group: number }>()
const code = ref('')
const remaining = ref(0)
const modelKeys = ref<DesktopModelKey[]>()
const selection = ref<number | null>(0)
const timeLeft = computed(() => {
  const minutes = Math.floor(remaining.value / 60)
  const seconds = String(remaining.value % 60).padStart(2, '0')
  return `${minutes}:${seconds}`
})
let generation = 0
let requestID = ''
let accountID: number | undefined
let expiresAt = 0
let timer: number | undefined

function stopTimer() {
  window.clearInterval(timer)
  timer = undefined
}

function validAccount() {
  return accountID && auth.user?.id === accountID && getStoredUserID() === accountID
}

function checkAccount() {
  if ((status.value === 'loading' || status.value === 'pending') && !validAccount()) {
    generation++
    stopTimer()
    status.value = 'changed'
    submitting.value = false
    creating.value = false
  }
}

function tick() {
  remaining.value = Math.max(0, Math.ceil((expiresAt - Date.now()) / 1000))
  if (!remaining.value && !submitting.value) {
    stopTimer()
    status.value = 'expired'
  }
}

function finalState(value: DesktopDecision): State {
  return value === 'approved' || value === 'denied' || value === 'expired' ? value : 'failed'
}

function errorState(error: unknown): State {
  const httpStatus = (error as { status?: number } | null)?.status
  if (httpStatus === 410) return 'expired'
  if (httpStatus === 400 || httpStatus === 404) return 'invalid'
  return 'failed'
}

function validChoices(keys: DesktopModelKey[]): boolean {
  return Array.isArray(keys) && keys.every(key =>
    key && Number.isSafeInteger(key.id) && key.id > 0 && Number.isSafeInteger(key.group_id) && key.group_id > 0 &&
    typeof key.name === 'string' && key.name.trim() && typeof key.group_name === 'string' && key.group_name.trim() &&
    (key.platform === 'openai' || key.platform === 'anthropic')
  ) && new Set(keys.map(key => key.id)).size === keys.length
}

function applyTicket(info: DesktopRequestInfo): info is Extract<DesktopRequestInfo, { status: 'pending' }> {
  stopTimer()
  if (!info) {
    status.value = 'invalid'
    return false
  }
  if (info.status !== 'pending') {
    status.value = finalState(info.status)
    return false
  }
  if (!Number.isInteger(info.expires_in) || info.expires_in > 300 ||
    typeof info.user_code !== 'string' || !/^[A-Z0-9]{4}-[A-Z0-9]{4}$/.test(info.user_code) ||
    (code.value && code.value !== info.user_code) ||
    (info.model_keys !== undefined && !validChoices(info.model_keys))) {
    status.value = 'invalid'
    return false
  }
  const keys = info.model_keys
  modelKeys.value = keys
  const created = createdKey.value
  if (created) {
    selection.value = keys?.find(key => key.id === created.id && key.group_id === created.group)?.id ?? 0
  } else {
    selection.value = keys && keys.length > 1 ? null : keys?.[0]?.id ?? 0
  }
  code.value = info.user_code
  expiresAt = Math.min(expiresAt || Infinity, Date.now() + info.expires_in * 1000)
  status.value = 'pending'
  tick()
  if (!remaining.value) return false
  timer = window.setInterval(tick, 1000)
  return true
}

function refreshKeys() {
  if (!busy.value && pending(generation)) void load()
}

function pending(current: number) {
  if (generation !== current || status.value !== 'pending' || route.query.request_id !== requestID ||
    route.hash || Object.keys(route.query).length !== 1) return false
  checkAccount()
  if (generation !== current) return false
  tick()
  return status.value === 'pending'
}

async function loadGroups(current: number) {
  groupStatus.value = 'loadingGroups'
  try {
    const available = await userGroupsAPI.getAvailable()
    if (!pending(current) || submitting.value) return
    groups.value = available.filter(group => group.status === 'active' && Number.isSafeInteger(group.id) &&
      group.id > 0 && group.name?.trim() && (group.platform === 'openai' || group.platform === 'anthropic'))
    groupStatus.value = groups.value.length ? 'ready' : 'noGroups'
    groupID.value = groups.value.length === 1 ? groups.value[0].id : undefined
  } catch {
    if (pending(current)) groupStatus.value = 'groupError'
  }
}

async function createKey() {
  const current = generation
  const group = groups.value.find(option => option.id === groupID.value)
  if (!group || busy.value || createdKey.value || modelKeys.value?.length !== 0 || !pending(current)) return
  creating.value = true
  createFailed.value = false
  try {
    const before = await desktopAuthAPI.info(requestID)
    if (!pending(current) || !applyTicket(before)) return
    if (before.model_keys?.length !== 0) return
    const id = await desktopAuthAPI.createKey(requestID, group.id)
    if (!pending(current)) return
    createdKey.value = { id, group: group.id }
    const after = await desktopAuthAPI.info(requestID)
    if (pending(current)) applyTicket(after)
  } catch {
    if (pending(current)) createFailed.value = true
  } finally {
    if (generation === current) creating.value = false
  }
}

async function load() {
  const current = ++generation
  stopTimer()
  submitting.value = false
  creating.value = false
  createFailed.value = false
  groups.value = []
  groupID.value = undefined
  status.value = 'loading'
  modelKeys.value = undefined
  selection.value = 0
  const id = route.query.request_id
  if (window.self !== window.top || typeof id !== 'string' || !/^[A-Za-z0-9_-]{43}$/.test(id)
    || Object.keys(route.query).length !== 1 || route.hash) {
    status.value = 'invalid'
    return
  }
  if (requestID !== id || accountID !== auth.user?.id) {
    createdKey.value = undefined
    code.value = ''
    expiresAt = 0
  }
  requestID = id
  accountID = auth.user?.id
  checkAccount()
  if (generation !== current) return
  try {
    const info = await desktopAuthAPI.info(id)
    if (generation !== current) return
    checkAccount()
    if (generation !== current || !applyTicket(info)) return
    if (info.model_keys?.length === 0 && !createdKey.value) void loadGroups(current)
  } catch (error) {
    if (current === generation) status.value = errorState(error)
  }
}

async function decide(approve: boolean) {
  if (busy.value || !pending(generation)) return
  if (approve && selection.value === null) return
  const current = generation
  submitting.value = true
  stopTimer()
  try {
    const result = await desktopAuthAPI.decide(requestID, approve, selection.value || undefined)
    if (generation === current) status.value = finalState(result.status)
  } catch (error) {
    if (generation === current) status.value = errorState(error)
  } finally {
    if (generation === current) submitting.value = false
  }
}

function reload() {
  window.location.reload()
}

watch(() => route.fullPath, load, { immediate: true })
watch(() => auth.user?.id, checkAccount)
onMounted(() => window.addEventListener('storage', checkAccount))
onBeforeUnmount(() => {
  generation++
  stopTimer()
  window.removeEventListener('storage', checkAccount)
})
</script>

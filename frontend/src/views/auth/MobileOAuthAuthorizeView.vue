<template>
  <MobileDeletionReauth v-if="route.query.action === 'delete_reauth'" :key="route.fullPath" />
  <AuthLayout v-else>
    <main aria-labelledby="mobile-auth-title" :aria-busy="submitting">
      <div class="flex items-center gap-3">
        <div class="flex size-10 shrink-0 items-center justify-center rounded-xl bg-primary/10 text-primary">
          <UIcon name="i-kubai-smartphone" class="size-5" aria-hidden="true" />
        </div>
        <h2 id="mobile-auth-title" class="text-lg font-semibold text-highlighted">
          {{ t('mobileAuth.title') }}
        </h2>
      </div>

      <div v-if="status === 'pending' && parsed" class="mt-4 space-y-4">
        <dl class="space-y-3">
          <div>
            <dt class="text-xs font-medium text-muted">{{ t('mobileAuth.appLabel') }}</dt>
            <dd data-testid="client-label" class="mt-1 text-sm font-medium text-highlighted">
              {{ clientLabel }}
              <span class="ml-1.5 font-mono text-xs text-muted">{{ parsed.client_id }}</span>
            </dd>
          </div>
          <div>
            <dt class="text-xs font-medium text-muted">{{ t('mobileAuth.account') }}</dt>
            <dd data-testid="account" class="mt-1 break-all text-sm font-medium text-highlighted" dir="auto">
              {{ auth.user?.email || auth.user?.username || auth.user?.id }}
            </dd>
          </div>
        </dl>

        <div class="rounded-xl border border-default bg-muted px-4 py-3 text-sm">
          <p class="text-xs font-medium text-muted">{{ t('mobileAuth.scopesTitle') }}</p>
          <ul class="mt-2 space-y-1.5 text-default">
            <li v-for="item in scopeDescriptions" :key="item" class="flex items-start gap-2">
              <UIcon name="i-kubai-check" class="mt-0.5 size-4 shrink-0 text-primary" aria-hidden="true" />
              <span>{{ item }}</span>
            </li>
          </ul>
        </div>

        <div class="space-y-2 text-sm leading-relaxed">
          <p class="flex gap-2 text-default">
            <UIcon name="i-kubai-shield-check" class="mt-1 size-4 shrink-0 text-primary" aria-hidden="true" />
            <span>{{ t('mobileAuth.noModelKeys') }}</span>
          </p>
          <p class="flex gap-2 text-warning">
            <UIcon name="i-kubai-triangle-alert" class="mt-1 size-4 shrink-0" aria-hidden="true" />
            <span>{{ t('mobileAuth.confirm') }}</span>
          </p>
        </div>

        <p v-if="errorText" role="alert" class="text-sm text-error">{{ errorText }}</p>

        <div class="grid grid-cols-[minmax(0,1fr)_minmax(0,1.6fr)] gap-3">
          <Button
            data-testid="deny"
            variant="outline"
            class="h-11 rounded-full"
            type="button"
            :disabled="submitting"
            @click="decide(false)"
          >
            {{ t('mobileAuth.deny') }}
          </Button>
          <Button
            data-testid="approve"
            class="h-11 rounded-full"
            type="button"
            :disabled="submitting"
            @click="decide(true)"
          >
            {{ t('mobileAuth.allow') }}
          </Button>
        </div>
        <p v-if="submitting" role="status" class="text-center text-sm text-muted">
          {{ t('mobileAuth.submitting') }}
        </p>
      </div>

      <div v-else class="mt-6 space-y-3 text-center" :role="status === 'invalid' ? 'alert' : 'status'">
        <div class="flex justify-center">
          <UIcon
            v-if="status === 'approved'"
            name="i-kubai-circle-check"
            class="size-10 text-success"
            aria-hidden="true"
          />
          <UIcon
            v-else
            name="i-kubai-triangle-alert"
            class="size-10 text-warning"
            aria-hidden="true"
          />
        </div>
        <h3 class="font-semibold text-highlighted">
          {{ t('mobileAuth.' + status) }}
        </h3>
        <p class="text-sm leading-relaxed text-muted">
          {{ t(status === 'approved' ? 'mobileAuth.approvedHint' : status === 'denied' ? 'mobileAuth.deniedHint' : 'mobileAuth.restart') }}
        </p>
        <div v-if="redirectTarget" class="pt-2">
          <a
            data-testid="return-app"
            :href="redirectTarget"
            class="inline-flex h-11 items-center justify-center rounded-full bg-primary px-6 text-sm font-medium text-white hover:opacity-90"
          >
            {{ t('mobileAuth.openApp') }}
          </a>
        </div>
      </div>
    </main>
  </AuthLayout>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AuthLayout from '@/components/layout/AuthLayout.vue'
import MobileDeletionReauth from './MobileDeletionReauth.vue'
import { Button } from '@/components/ui/button'
import { useAuthStore } from '@/stores/auth'
import {
  mobileAuthAPI,
  type MobileOAuthClientID,
  type MobileOAuthRequest
} from '@/api/mobileAuth'

const ALLOWED_CLIENTS: readonly MobileOAuthClientID[] = ['openmo-ios', 'openmo-android']
const ALLOWED_SCOPES = new Set(['profile', 'offline_access', 'devices', 'billing:read'])
const REDIRECT_URI = 'openmo://auth'

const { t } = useI18n()
const route = useRoute()
const auth = useAuthStore()

const status = ref<'pending' | 'approved' | 'denied' | 'invalid'>('pending')
const submitting = ref(false)
const errorText = ref('')
const redirectTarget = ref('')
const parsed = ref<MobileOAuthRequest | null>(null)
let generation = 0

function singleQuery(key: string): string | null {
  const value = route.query[key]
  return typeof value === 'string' ? value : null
}

function parseQuery(): MobileOAuthRequest | null {
  const responseType = singleQuery('response_type')
  const clientID = singleQuery('client_id')
  const redirectURI = singleQuery('redirect_uri')
  const state = singleQuery('state')
  const codeChallenge = singleQuery('code_challenge')
  const codeChallengeMethod = singleQuery('code_challenge_method')
  const rawScope = singleQuery('scope') ?? 'profile'

  if (
    responseType !== 'code' ||
    !clientID ||
    !ALLOWED_CLIENTS.includes(clientID as MobileOAuthClientID) ||
    redirectURI !== REDIRECT_URI ||
    !state ||
    !/^[\x21-\x7e]{1,512}$/.test(state) ||
    codeChallengeMethod !== 'S256' ||
    !codeChallenge ||
    !/^[A-Za-z0-9_-]{43}$/.test(codeChallenge)
  ) {
    return null
  }

  const scopes = rawScope.trim() ? rawScope.trim().split(/\s+/) : ['profile']
  if (scopes.some((item) => !ALLOWED_SCOPES.has(item))) {
    return null
  }

  return {
    response_type: 'code',
    client_id: clientID as MobileOAuthClientID,
    redirect_uri: REDIRECT_URI,
    state,
    code_challenge: codeChallenge,
    code_challenge_method: 'S256',
    scope: scopes.join(' ')
  }
}

const clientLabel = computed(() =>
  parsed.value?.client_id === 'openmo-ios' ? t('mobileAuth.clientIos') : t('mobileAuth.clientAndroid')
)

const scopeDescriptions = computed(() => {
  const scopes = new Set((parsed.value?.scope || 'profile').split(/\s+/))
  const list: string[] = []
  if (scopes.has('profile')) list.push(t('mobileAuth.scopeProfile'))
  if (scopes.has('offline_access')) list.push(t('mobileAuth.scopeOffline'))
  if (scopes.has('devices')) list.push(t('mobileAuth.scopeDevices'))
  if (scopes.has('billing:read')) list.push(t('mobileAuth.scopeBilling'))
  return list
})

function resetFromRoute() {
  generation++
  submitting.value = false
  errorText.value = ''
  redirectTarget.value = ''
  const req = parseQuery()
  parsed.value = req
  status.value = req ? 'pending' : 'invalid'
}

function isSafeMobileRedirect(url: string): boolean {
  return url.startsWith(REDIRECT_URI + '?') && !url.includes('#') && url.length <= 8192
}

async function decide(approve: boolean) {
  if (!parsed.value || submitting.value || status.value !== 'pending') return
  const current = generation
  submitting.value = true
  errorText.value = ''
  try {
    const result = await mobileAuthAPI.decide(parsed.value, approve)
    if (current !== generation) return
    if (!isSafeMobileRedirect(result.redirect_url)) {
      errorText.value = t('mobileAuth.failed')
      submitting.value = false
      return
    }
    redirectTarget.value = result.redirect_url
    status.value = result.status
    window.location.assign(result.redirect_url)
  } catch {
    if (current !== generation) return
    errorText.value = t('mobileAuth.failedHint')
    submitting.value = false
  }
}

watch(() => route.fullPath, resetFromRoute, { immediate: true })
</script>

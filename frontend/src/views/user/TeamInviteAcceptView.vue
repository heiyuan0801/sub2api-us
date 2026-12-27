<template>
  <AppLayout>
    <div class="mx-auto max-w-xl py-8" data-testid="team-invite-accept-view">
      <div class="rounded-xl border border-default bg-default p-6 sm:p-8 space-y-6">
        <div class="space-y-2 text-center">
          <div class="mx-auto flex size-11 items-center justify-center rounded-xl bg-primary/10 text-primary ring-1 ring-inset ring-primary/20">
            <UIcon name="i-kubai-users" class="size-5" aria-hidden="true" />
          </div>
          <h1 class="text-2xl font-semibold tracking-tight text-highlighted">
            {{ t('teams.invitePage.title') }}
          </h1>
          <p class="text-sm text-muted">
            {{ t('teams.invitePage.subtitle') }}
          </p>
        </div>

        <!-- Loading -->
        <div v-if="loading" class="py-8 text-center text-sm text-muted-foreground" role="status">
          {{ t('common.loading') }}
        </div>

        <!-- Load Error -->
        <div
          v-else-if="loadError"
          class="rounded-xl border border-red-200 bg-red-50/80 p-4 text-sm text-red-700 dark:border-red-900/60 dark:bg-red-950/30 dark:text-red-300 space-y-3"
          role="alert"
          data-testid="invite-error-state"
        >
          <p class="font-semibold">{{ t('teams.invitePage.invalidTitle') }}</p>
          <p>{{ loadError }}</p>
          <RouterLink to="/teams" class="btn btn-secondary inline-flex h-8 px-3 text-xs">
            {{ t('teams.invitePage.goToTeams') }}
          </RouterLink>
        </div>

        <!-- Invite Preview -->
        <template v-else-if="invite">
          <div class="divide-y divide-border/70 rounded-xl border border-border/80 bg-muted/30 px-4">
            <div class="flex items-center justify-between py-3 text-sm">
              <span class="text-muted-foreground">{{ t('teams.invitePage.invitedTo') }}</span>
              <span class="font-semibold text-foreground" data-testid="invite-team-name">{{ invite.team_name }}</span>
            </div>
            <div class="flex items-center justify-between py-3 text-sm">
              <span class="text-muted-foreground">{{ t('teams.invitePage.roleLabel') }}</span>
              <span class="rounded-full bg-primary/10 px-2.5 py-0.5 text-xs font-medium text-primary">
                {{ roleLabel(invite.role) }}
              </span>
            </div>
            <div class="flex items-center justify-between py-3 text-sm">
              <span class="text-muted-foreground">{{ t('teams.invitePage.budgetLabel') }}</span>
              <span class="font-semibold tabular-nums text-foreground">
                {{ invite.budget_limit > 0 ? `$${invite.budget_limit.toFixed(2)} USD` : t('teams.unlimited') }}
              </span>
            </div>
            <div v-if="invite.inviter_username || invite.inviter_email" class="flex items-center justify-between py-3 text-sm">
              <span class="text-muted-foreground">{{ t('teams.invitePage.inviterLabel') }}</span>
              <span class="text-foreground">{{ invite.inviter_username || invite.inviter_email }}</span>
            </div>
            <div class="flex items-center justify-between py-3 text-sm">
              <span class="text-muted-foreground">{{ t('teams.invitePage.invitedEmailLabel') }}</span>
              <span class="font-mono text-xs text-foreground">{{ invite.email }}</span>
            </div>
            <div class="flex items-center justify-between py-3 text-sm">
              <span class="text-muted-foreground">{{ t('teams.invitePage.expiresLabel') }}</span>
              <span class="text-xs text-muted-foreground">{{ formatDate(invite.expires_at) }}</span>
            </div>
          </div>

          <!-- Status / Email Mismatch Warnings -->
          <div
            v-if="unavailableReason"
            class="rounded-xl border border-amber-200 bg-amber-50/80 p-3.5 text-sm text-amber-800 dark:border-amber-800/60 dark:bg-amber-950/30 dark:text-amber-300"
            role="alert"
            data-testid="invite-unavailable-banner"
          >
            {{ unavailableReason }}
          </div>

          <div
            v-else-if="!invite.email_matches"
            class="rounded-xl border border-amber-200 bg-amber-50/80 p-3.5 text-sm text-amber-800 dark:border-amber-800/60 dark:bg-amber-950/30 dark:text-amber-300"
            role="alert"
            data-testid="invite-email-mismatch-banner"
          >
            {{ t('teams.invitePage.wrongEmailHint') }}
          </div>

          <div class="flex flex-wrap items-center justify-end gap-3 pt-1">
            <RouterLink to="/teams" class="btn btn-secondary h-9 px-4 text-sm">
              {{ t('teams.invitePage.goToTeams') }}
            </RouterLink>
            <button
              type="button"
              class="btn btn-primary h-9 px-5 text-sm"
              :disabled="accepting || !!unavailableReason || !invite.email_matches"
              data-testid="accept-invite-btn"
              @click="handleAccept"
            >
              {{ accepting ? t('teams.invitePage.accepting') : t('teams.invitePage.acceptButton') }}
            </button>
          </div>
        </template>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import { teamsAPI, type TeamInvitePreview, type TeamRole } from '@/api/teams'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const appStore = useAppStore()

const loading = ref(true)
const accepting = ref(false)
const loadError = ref('')
const invite = ref<TeamInvitePreview | null>(null)

const token = computed(() => String(route.params.token || '').trim())

const unavailableReason = computed(() => {
  if (!invite.value) return ''
  if (invite.value.status === 'accepted') return t('teams.invitePage.statusAccepted')
  if (invite.value.status === 'revoked') return t('teams.invitePage.statusRevoked')
  if (invite.value.expired || invite.value.status === 'expired') return t('teams.invitePage.statusExpired')
  return ''
})

function roleLabel(role: TeamRole | string): string {
  if (role === 'owner') return t('teams.roles.owner')
  if (role === 'admin') return t('teams.roles.admin')
  return t('teams.roles.member')
}

function formatDate(value?: string | null): string {
  if (!value) return '-'
  const parsed = new Date(value)
  if (Number.isNaN(parsed.getTime())) return value
  return parsed.toISOString().replace('T', ' ').slice(0, 16) + ' UTC'
}

async function loadInvite() {
  if (!token.value) {
    loadError.value = t('teams.invitePage.invalidTitle')
    loading.value = false
    return
  }
  loading.value = true
  loadError.value = ''
  try {
    invite.value = await teamsAPI.previewInvite(token.value)
  } catch (err: unknown) {
    loadError.value = extractApiErrorMessage(err, t('teams.invitePage.invalidTitle'))
  } finally {
    loading.value = false
  }
}

async function handleAccept() {
  if (!invite.value || accepting.value || unavailableReason.value || !invite.value.email_matches) return
  accepting.value = true
  try {
    const joined = await teamsAPI.acceptInvite(token.value)
    appStore.showSuccess(t('teams.invitePage.acceptSuccess', { name: joined.name }))
    await router.push({ path: '/teams', query: { team: String(joined.id) } })
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    accepting.value = false
  }
}

onMounted(() => {
  void loadInvite()
})
</script>

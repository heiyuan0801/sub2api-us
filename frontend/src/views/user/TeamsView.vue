<template>
  <AppLayout>
    <div class="mx-auto max-w-6xl space-y-6" data-testid="teams-view">
      <PageHeader :title="t('teams.title')" :description="t('teams.subtitle')">
        <template #actions>
          <button
            type="button"
            class="btn btn-primary inline-flex h-9 items-center gap-1.5 px-3.5 text-sm"
            data-testid="create-team-btn"
            @click="openCreateTeamModal"
          >
            <Plus class="size-4" aria-hidden="true" />
            <span>{{ t('teams.createTeam') }}</span>
          </button>
        </template>
      </PageHeader>

      <!-- Initial Loading -->
      <div
        v-if="loadingTeams"
        class="rounded-2xl border border-border/80 bg-card p-10 text-center text-sm text-muted-foreground"
        role="status"
      >
        {{ t('common.loading') }}
      </div>

      <!-- Empty State -->
      <div
        v-else-if="teams.length === 0"
        class="rounded-2xl border border-border/80 bg-card p-8 shadow-sm sm:p-10"
        data-testid="teams-empty-state"
      >
        <div class="mx-auto max-w-2xl text-center space-y-4">
          <div class="mx-auto flex size-12 items-center justify-center rounded-2xl bg-primary/10 text-primary">
            <Users class="size-6" aria-hidden="true" />
          </div>
          <h2 class="text-xl font-semibold text-foreground">
            {{ t('teams.empty.title') }}
          </h2>
          <p class="text-sm leading-6 text-muted-foreground">
            {{ t('teams.empty.description') }}
          </p>
          <ul class="mx-auto max-w-lg space-y-2 pt-2 text-left text-sm text-muted-foreground">
            <li class="flex items-start gap-2.5">
              <CheckCircle2 class="mt-0.5 size-4 shrink-0 text-emerald-600 dark:text-emerald-400" aria-hidden="true" />
              <span>{{ t('teams.empty.featurePool') }}</span>
            </li>
            <li class="flex items-start gap-2.5">
              <CheckCircle2 class="mt-0.5 size-4 shrink-0 text-emerald-600 dark:text-emerald-400" aria-hidden="true" />
              <span>{{ t('teams.empty.featureCaps') }}</span>
            </li>
            <li class="flex items-start gap-2.5">
              <CheckCircle2 class="mt-0.5 size-4 shrink-0 text-emerald-600 dark:text-emerald-400" aria-hidden="true" />
              <span>{{ t('teams.empty.featureUsage') }}</span>
            </li>
          </ul>
          <div class="pt-3">
            <button
              type="button"
              class="btn btn-primary inline-flex h-10 items-center gap-2 px-5 text-sm"
              data-testid="empty-create-team-btn"
              @click="openCreateTeamModal"
            >
              <Plus class="size-4" aria-hidden="true" />
              <span>{{ t('teams.empty.cta') }}</span>
            </button>
          </div>
        </div>
      </div>

      <!-- Active Workspace -->
      <template v-else>
        <!-- Team Selector + Summary Header -->
        <div class="rounded-2xl border border-border/80 bg-card p-5 shadow-sm">
          <div class="flex flex-wrap items-center justify-between gap-4">
            <div class="flex flex-wrap items-center gap-3">
              <select
                v-model="selectedTeamId"
                class="input h-9 min-w-[220px] py-1 text-sm font-medium"
                data-testid="team-selector"
                @change="handleSelectTeam"
              >
                <option v-for="team in teams" :key="team.id" :value="team.id">
                  {{ team.name }} ({{ roleLabel(team.my_role) }})
                </option>
              </select>

              <span
                v-if="activeTeam"
                class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium"
                :class="roleBadgeClass(activeTeam.my_role)"
              >
                {{ roleLabel(activeTeam.my_role) }}
              </span>

              <span v-if="activeTeam" class="text-xs text-muted-foreground">
                {{ t('teams.membersCount', { count: activeTeam.member_count }) }}
              </span>
            </div>

            <div class="flex flex-wrap items-center gap-3">
              <div
                v-if="activeTeam && activeTeam.owner_balance !== undefined && activeTeam.owner_balance !== null"
                class="rounded-xl border border-border/70 bg-muted/40 px-3.5 py-1.5 text-right"
                data-testid="team-shared-balance"
              >
                <p class="text-[11px] text-muted-foreground">{{ t('teams.sharedBalance') }}</p>
                <p class="text-sm font-semibold tabular-nums text-foreground">
                  ${{ formatUsd(activeTeam.owner_balance) }}
                </p>
              </div>

              <div
                v-if="activeTeam"
                class="rounded-xl border border-border/70 bg-muted/40 px-3.5 py-1.5 text-right"
              >
                <p class="text-[11px] text-muted-foreground">{{ t('teams.monthlyBudget') }}</p>
                <p class="text-sm font-semibold tabular-nums text-foreground">
                  {{ activeTeam.monthly_budget > 0 ? `$${formatUsd(activeTeam.monthly_budget)}` : t('teams.unlimited') }}
                </p>
              </div>

              <button
                v-if="canManageTeam"
                type="button"
                class="btn btn-secondary inline-flex h-9 items-center gap-1.5 px-3 text-xs"
                data-testid="team-settings-btn"
                @click="openTeamSettingsModal"
              >
                <Settings class="size-3.5" aria-hidden="true" />
                <span>{{ t('teams.settings.button') }}</span>
              </button>

              <button
                v-else-if="activeTeam"
                type="button"
                class="btn btn-secondary inline-flex h-9 items-center gap-1.5 px-3 text-xs text-amber-600 dark:text-amber-400"
                data-testid="leave-team-btn"
                @click="confirmLeaveTeam = true"
              >
                <LogOut class="size-3.5" aria-hidden="true" />
                <span>{{ t('teams.members.leave') }}</span>
              </button>
            </div>
          </div>

          <!-- Workspace Tabs -->
          <div class="mt-5 flex flex-wrap gap-1 border-b border-border/80" role="tablist">
            <button
              v-for="tab in workspaceTabs"
              :key="tab.key"
              type="button"
              role="tab"
              :aria-selected="activeTab === tab.key"
              :data-testid="`team-tab-${tab.key}`"
              class="inline-flex items-center gap-2 border-b-2 px-4 py-2.5 text-sm font-medium transition-colors"
              :class="
                activeTab === tab.key
                  ? 'border-primary text-primary'
                  : 'border-transparent text-muted-foreground hover:text-foreground'
              "
              @click="selectTab(tab.key)"
            >
              <component :is="tab.icon" class="size-4" aria-hidden="true" />
              <span>{{ tab.label }}</span>
            </button>
          </div>
        </div>

        <!-- Tab 1: Members & Invites -->
        <div v-if="activeTab === 'members'" class="space-y-6" data-testid="team-members-panel">
          <div class="rounded-2xl border border-border/80 bg-card shadow-sm overflow-hidden">
            <div class="border-b border-border/70 px-5 py-4">
              <h3 class="text-base font-semibold text-foreground">{{ t('teams.members.title') }}</h3>
            </div>
            <div v-if="loadingDetail" class="p-6 text-center text-sm text-muted-foreground">
              {{ t('common.loading') }}
            </div>
            <div v-else class="overflow-x-auto">
              <table class="w-full text-left text-sm">
                <thead class="bg-muted/40 text-xs uppercase text-muted-foreground">
                  <tr>
                    <th class="px-5 py-3 font-medium">{{ t('teams.members.member') }}</th>
                    <th class="px-5 py-3 font-medium">{{ t('teams.members.role') }}</th>
                    <th class="px-5 py-3 font-medium">{{ t('teams.members.budgetLimit') }}</th>
                    <th class="px-5 py-3 font-medium">{{ t('teams.members.joinedAt') }}</th>
                    <th v-if="canManageTeam" class="px-5 py-3 text-right font-medium">{{ t('teams.members.actions') }}</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-border/70">
                  <tr v-for="member in teamDetail?.members || []" :key="member.user_id" class="hover:bg-muted/20">
                    <td class="px-5 py-3.5">
                      <div class="font-medium text-foreground">
                        {{ member.username || member.email }}
                        <span
                          v-if="member.user_id === currentUserId"
                          class="ml-1.5 rounded bg-muted px-1.5 py-0.5 text-[11px] font-normal text-muted-foreground"
                        >
                          {{ t('teams.members.you') }}
                        </span>
                      </div>
                      <div class="text-xs text-muted-foreground">{{ member.email }}</div>
                    </td>
                    <td class="px-5 py-3.5">
                      <span
                        class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium"
                        :class="roleBadgeClass(member.role)"
                      >
                        {{ roleLabel(member.role) }}
                      </span>
                    </td>
                    <td class="px-5 py-3.5 tabular-nums">
                      <span class="font-medium text-foreground">
                        ${{ formatUsd(member.budget_used) }}
                      </span>
                      <span class="text-muted-foreground">
                        / {{ member.budget_limit > 0 ? `$${formatUsd(member.budget_limit)}` : t('teams.unlimited') }}
                      </span>
                    </td>
                    <td class="px-5 py-3.5 text-xs text-muted-foreground">
                      {{ formatShortDate(member.joined_at) }}
                    </td>
                    <td v-if="canManageTeam" class="px-5 py-3.5 text-right">
                      <div v-if="canEditMember(member)" class="inline-flex items-center gap-2">
                        <button
                          type="button"
                          class="rounded-md px-2 py-1 text-xs font-medium text-primary hover:bg-primary/10"
                          :data-testid="`edit-member-btn-${member.user_id}`"
                          @click="openEditMemberModal(member)"
                        >
                          {{ t('teams.members.editBudget') }}
                        </button>
                        <button
                          type="button"
                          class="rounded-md px-2 py-1 text-xs font-medium text-red-600 hover:bg-red-500/10 dark:text-red-400"
                          :data-testid="`remove-member-btn-${member.user_id}`"
                          @click="removeMemberTarget = member"
                        >
                          {{ t('teams.members.remove') }}
                        </button>
                      </div>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <!-- Owner/Admin: Invite Member + Pending Invites -->
          <div
            v-if="canManageTeam"
            class="grid grid-cols-1 gap-6 lg:grid-cols-2"
            data-testid="team-invites-section"
          >
            <!-- Invite Form -->
            <div class="rounded-2xl border border-border/80 bg-card p-5 shadow-sm space-y-4">
              <h3 class="text-base font-semibold text-foreground">{{ t('teams.invites.title') }}</h3>
              <form class="space-y-3.5" @submit.prevent="handleCreateInvite">
                <div>
                  <label class="mb-1 block text-xs font-medium text-muted-foreground">
                    {{ t('teams.invites.email') }}
                  </label>
                  <input
                    v-model="inviteForm.email"
                    type="email"
                    required
                    class="input text-sm"
                    :placeholder="t('teams.invites.emailPlaceholder')"
                    data-testid="invite-email-input"
                  />
                </div>
                <div class="grid grid-cols-2 gap-3">
                  <div>
                    <label class="mb-1 block text-xs font-medium text-muted-foreground">
                      {{ t('teams.invites.role') }}
                    </label>
                    <select v-model="inviteForm.role" class="input text-sm" data-testid="invite-role-select">
                      <option value="member">{{ t('teams.roles.member') }}</option>
                      <option v-if="isOwner" value="admin">{{ t('teams.roles.admin') }}</option>
                    </select>
                  </div>
                  <div>
                    <label class="mb-1 block text-xs font-medium text-muted-foreground">
                      {{ t('teams.invites.budgetLimit') }}
                    </label>
                    <input
                      v-model.number="inviteForm.budget_limit"
                      type="number"
                      min="0"
                      step="1"
                      class="input text-sm"
                      data-testid="invite-budget-input"
                    />
                  </div>
                </div>
                <p class="text-xs text-muted-foreground">{{ t('teams.invites.budgetLimitHint') }}</p>
                <div class="flex justify-end">
                  <button
                    type="submit"
                    class="btn btn-primary btn-sm inline-flex items-center gap-1.5"
                    :disabled="inviteSaving || !inviteForm.email.trim()"
                    data-testid="send-invite-btn"
                  >
                    <MailPlus class="size-3.5" aria-hidden="true" />
                    <span>{{ inviteSaving ? t('common.saving') : t('teams.invites.send') }}</span>
                  </button>
                </div>
              </form>
            </div>

            <!-- Pending Invites List -->
            <div class="rounded-2xl border border-border/80 bg-card p-5 shadow-sm space-y-4">
              <h3 class="text-base font-semibold text-foreground">{{ t('teams.invites.pendingTitle') }}</h3>
              <p v-if="!pendingInvites.length" class="text-sm text-muted-foreground">
                {{ t('teams.invites.empty') }}
              </p>
              <div v-else class="space-y-2.5">
                <div
                  v-for="invite in pendingInvites"
                  :key="invite.id"
                  class="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-border/70 bg-muted/30 px-3.5 py-2.5"
                  :data-testid="`pending-invite-${invite.id}`"
                >
                  <div class="min-w-0">
                    <p class="truncate text-sm font-medium text-foreground">{{ invite.email }}</p>
                    <p class="text-xs text-muted-foreground">
                      {{ roleLabel(invite.role) }} ·
                      {{ invite.budget_limit > 0 ? `$${formatUsd(invite.budget_limit)}` : t('teams.unlimited') }} ·
                      {{ t('teams.invites.expiresAt', { date: formatShortDate(invite.expires_at) }) }}
                    </p>
                  </div>
                  <div class="flex items-center gap-1.5">
                    <button
                      type="button"
                      class="inline-flex items-center gap-1 rounded-md border border-border bg-background px-2.5 py-1 text-xs font-medium text-foreground hover:bg-muted"
                      :data-testid="`copy-invite-link-${invite.id}`"
                      @click="copyInviteLink(invite.token)"
                    >
                      <Copy class="size-3" aria-hidden="true" />
                      <span>{{ t('teams.invites.copyLink') }}</span>
                    </button>
                    <button
                      type="button"
                      class="rounded-md px-2 py-1 text-xs font-medium text-red-600 hover:bg-red-500/10 dark:text-red-400"
                      :data-testid="`revoke-invite-${invite.id}`"
                      @click="handleRevokeInvite(invite.id)"
                    >
                      {{ t('teams.invites.revoke') }}
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Tab 2: Team API Keys -->
        <div v-else-if="activeTab === 'keys'" class="space-y-4" data-testid="team-keys-panel">
          <div class="rounded-2xl border border-border/80 bg-card shadow-sm overflow-hidden">
            <div class="flex flex-wrap items-center justify-between gap-3 border-b border-border/70 px-5 py-4">
              <div>
                <h3 class="text-base font-semibold text-foreground">{{ t('teams.keys.title') }}</h3>
                <p class="mt-0.5 text-xs text-muted-foreground">{{ t('teams.keys.description') }}</p>
              </div>
              <button
                type="button"
                class="btn btn-primary btn-sm inline-flex items-center gap-1.5"
                data-testid="open-create-team-key-btn"
                @click="openCreateKeyModal"
              >
                <KeyRound class="size-3.5" aria-hidden="true" />
                <span>{{ t('teams.keys.create') }}</span>
              </button>
            </div>

            <div v-if="loadingKeys" class="p-6 text-center text-sm text-muted-foreground">
              {{ t('common.loading') }}
            </div>
            <div v-else-if="teamKeys.length === 0" class="p-8 text-center text-sm text-muted-foreground">
              {{ t('teams.keys.empty') }}
            </div>
            <div v-else class="overflow-x-auto">
              <table class="w-full text-left text-sm">
                <thead class="bg-muted/40 text-xs uppercase text-muted-foreground">
                  <tr>
                    <th class="px-5 py-3 font-medium">{{ t('teams.keys.name') }}</th>
                    <th class="px-5 py-3 font-medium">{{ t('teams.keys.keyColumn') }}</th>
                    <th class="px-5 py-3 font-medium">{{ t('teams.keys.ownerColumn') }}</th>
                    <th class="px-5 py-3 font-medium">{{ t('teams.keys.spendColumn') }}</th>
                    <th class="px-5 py-3 font-medium">{{ t('teams.keys.statusColumn') }}</th>
                    <th class="px-5 py-3 text-right font-medium">{{ t('teams.members.actions') }}</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-border/70">
                  <tr v-for="item in teamKeys" :key="item.id" class="hover:bg-muted/20">
                    <td class="px-5 py-3.5">
                      <p class="font-medium text-foreground">{{ item.name }}</p>
                      <p v-if="item.group_name" class="text-xs text-muted-foreground">{{ item.group_name }}</p>
                    </td>
                    <td class="px-5 py-3.5">
                      <div class="inline-flex items-center gap-1.5 font-mono text-xs text-foreground">
                        <span>{{ maskApiKey(item.key) }}</span>
                        <button
                          type="button"
                          class="rounded p-1 text-muted-foreground hover:bg-muted hover:text-foreground"
                          :title="t('teams.keys.copyKey')"
                          :data-testid="`copy-team-key-${item.id}`"
                          @click="copyTeamKey(item.key)"
                        >
                          <Copy class="size-3.5" aria-hidden="true" />
                        </button>
                      </div>
                    </td>
                    <td class="px-5 py-3.5 text-xs">
                      <p class="font-medium text-foreground">{{ item.member_username || item.member_email }}</p>
                      <p class="text-muted-foreground">{{ item.member_email }}</p>
                    </td>
                    <td class="px-5 py-3.5 tabular-nums text-xs">
                      <span class="font-medium text-foreground">${{ formatUsd(item.quota_used) }}</span>
                      <span class="text-muted-foreground">
                        / {{ item.quota > 0 ? `$${formatUsd(item.quota)}` : t('teams.unlimited') }}
                      </span>
                    </td>
                    <td class="px-5 py-3.5">
                      <span
                        class="inline-flex rounded-full px-2 py-0.5 text-xs font-medium"
                        :class="
                          item.status === 'active'
                            ? 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-400'
                            : 'bg-muted text-muted-foreground'
                        "
                      >
                        {{ item.status }}
                      </span>
                    </td>
                    <td class="px-5 py-3.5 text-right">
                      <button
                        v-if="item.status === 'active'"
                        type="button"
                        class="rounded-md px-2 py-1 text-xs font-medium text-red-600 hover:bg-red-500/10 dark:text-red-400"
                        :data-testid="`revoke-team-key-${item.id}`"
                        @click="revokeKeyTarget = item"
                      >
                        {{ t('teams.keys.revoke') }}
                      </button>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>

        <!-- Tab 3: Usage & Savings -->
        <div v-else-if="activeTab === 'usage'" class="space-y-4" data-testid="team-usage-panel">
          <!-- Totals Strip -->
          <div v-if="teamUsage" class="grid grid-cols-1 gap-4 sm:grid-cols-3">
            <div class="rounded-2xl border border-border/80 bg-card p-4 shadow-sm">
              <p class="text-xs text-muted-foreground">{{ t('teams.usage.totalRequests') }}</p>
              <p class="mt-1 text-2xl font-semibold tabular-nums text-foreground">
                {{ teamUsage.total_requests.toLocaleString() }}
              </p>
            </div>
            <div class="rounded-2xl border border-border/80 bg-card p-4 shadow-sm">
              <p class="text-xs text-muted-foreground">{{ t('teams.usage.totalBilled') }}</p>
              <p class="mt-1 text-2xl font-semibold tabular-nums text-foreground">
                ${{ formatUsd(teamUsage.actual_cost) }}
              </p>
            </div>
            <div class="rounded-2xl border border-emerald-500/30 bg-emerald-500/5 p-4 shadow-sm">
              <p class="text-xs text-emerald-700 dark:text-emerald-400">{{ t('teams.usage.totalSaved') }}</p>
              <p class="mt-1 text-2xl font-semibold tabular-nums text-emerald-700 dark:text-emerald-400">
                ${{ formatUsd(teamUsage.saved_cost) }}
                <span v-if="teamUsage.saved_percent > 0" class="ml-1 text-sm font-medium">
                  ({{ teamUsage.saved_percent.toFixed(1) }}%)
                </span>
              </p>
            </div>
          </div>

          <div class="rounded-2xl border border-border/80 bg-card shadow-sm overflow-hidden">
            <div class="border-b border-border/70 px-5 py-4">
              <h3 class="text-base font-semibold text-foreground">{{ t('teams.usage.title') }}</h3>
              <p class="mt-0.5 text-xs text-muted-foreground">{{ t('teams.usage.description') }}</p>
            </div>
            <div v-if="loadingUsage" class="p-6 text-center text-sm text-muted-foreground">
              {{ t('common.loading') }}
            </div>
            <div v-else-if="!teamUsage?.members?.length" class="p-8 text-center text-sm text-muted-foreground">
              {{ t('teams.usage.empty') }}
            </div>
            <div v-else class="overflow-x-auto">
              <table class="w-full text-left text-sm">
                <thead class="bg-muted/40 text-xs uppercase text-muted-foreground">
                  <tr>
                    <th class="px-5 py-3 font-medium">{{ t('teams.usage.member') }}</th>
                    <th class="px-5 py-3 text-right font-medium">{{ t('teams.usage.requests') }}</th>
                    <th class="px-5 py-3 text-right font-medium">{{ t('teams.usage.tokens') }}</th>
                    <th class="px-5 py-3 text-right font-medium">{{ t('teams.usage.billedCost') }}</th>
                    <th class="px-5 py-3 text-right font-medium">{{ t('teams.usage.savedCost') }}</th>
                    <th class="px-5 py-3 font-medium">{{ t('teams.usage.budgetUsage') }}</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-border/70">
                  <tr v-for="row in teamUsage.members" :key="row.user_id" class="hover:bg-muted/20">
                    <td class="px-5 py-3.5">
                      <p class="font-medium text-foreground">{{ row.username || row.email }}</p>
                      <p class="text-xs text-muted-foreground">{{ row.email }}</p>
                    </td>
                    <td class="px-5 py-3.5 text-right tabular-nums">{{ row.requests.toLocaleString() }}</td>
                    <td class="px-5 py-3.5 text-right tabular-nums">{{ row.total_tokens.toLocaleString() }}</td>
                    <td class="px-5 py-3.5 text-right font-medium tabular-nums">${{ formatUsd(row.actual_cost) }}</td>
                    <td class="px-5 py-3.5 text-right font-medium tabular-nums text-emerald-600 dark:text-emerald-400">
                      ${{ formatUsd(row.saved_cost) }}
                      <span v-if="row.saved_percent > 0" class="text-xs">({{ row.saved_percent.toFixed(1) }}%)</span>
                    </td>
                    <td class="px-5 py-3.5 min-w-[160px]">
                      <div v-if="row.budget_limit > 0" class="space-y-1">
                        <div class="flex justify-between text-xs tabular-nums">
                          <span>${{ formatUsd(row.budget_used) }}</span>
                          <span class="text-muted-foreground">${{ formatUsd(row.budget_limit) }}</span>
                        </div>
                        <div class="h-1.5 w-full overflow-hidden rounded-full bg-muted">
                          <div
                            class="h-full rounded-full transition-all"
                            :class="budgetPercent(row.budget_used, row.budget_limit) >= 90 ? 'bg-red-500' : 'bg-primary'"
                            :style="{ width: `${budgetPercent(row.budget_used, row.budget_limit)}%` }"
                          />
                        </div>
                      </div>
                      <span v-else class="text-xs text-muted-foreground">{{ t('teams.unlimited') }}</span>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </template>
    </div>

    <!-- Create Team Modal -->
    <BaseDialog :show="showCreateTeamModal" :title="t('teams.createModalTitle')" width="narrow" @close="showCreateTeamModal = false">
      <form class="space-y-4" @submit.prevent="handleCreateTeam">
        <div>
          <label class="mb-1.5 block text-sm font-medium text-foreground">{{ t('teams.teamName') }}</label>
          <input
            v-model="createTeamForm.name"
            type="text"
            required
            maxlength="100"
            class="input"
            :placeholder="t('teams.teamNamePlaceholder')"
            data-testid="create-team-name-input"
          />
        </div>
        <div>
          <label class="mb-1.5 block text-sm font-medium text-foreground">{{ t('teams.monthlyBudget') }}</label>
          <input
            v-model.number="createTeamForm.monthly_budget"
            type="number"
            min="0"
            step="1"
            class="input"
            data-testid="create-team-budget-input"
          />
          <p class="mt-1 text-xs text-muted-foreground">{{ t('teams.monthlyBudgetHint') }}</p>
        </div>
      </form>
      <template #footer>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary h-9 px-3.5 text-sm" @click="showCreateTeamModal = false">
            {{ t('common.cancel') }}
          </button>
          <button
            type="button"
            class="btn btn-primary h-9 px-3.5 text-sm"
            :disabled="savingAction || !createTeamForm.name.trim()"
            data-testid="confirm-create-team-btn"
            @click="handleCreateTeam"
          >
            {{ savingAction ? t('common.saving') : t('teams.createTeam') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Team Settings Modal -->
    <BaseDialog :show="showTeamSettingsModal" :title="t('teams.settings.title')" @close="showTeamSettingsModal = false">
      <div class="space-y-5">
        <div class="space-y-4">
          <div>
            <label class="mb-1.5 block text-sm font-medium text-foreground">{{ t('teams.teamName') }}</label>
            <input v-model="settingsForm.name" type="text" maxlength="100" class="input" data-testid="settings-team-name-input" />
          </div>
          <div>
            <label class="mb-1.5 block text-sm font-medium text-foreground">{{ t('teams.monthlyBudget') }}</label>
            <input v-model.number="settingsForm.monthly_budget" type="number" min="0" step="1" class="input" />
          </div>
        </div>

        <div v-if="isOwner" class="rounded-xl border border-red-200 bg-red-50/70 p-4 dark:border-red-900/60 dark:bg-red-950/20">
          <h4 class="text-sm font-semibold text-red-700 dark:text-red-400">{{ t('teams.settings.dangerTitle') }}</h4>
          <p class="mt-1 text-xs text-red-600/90 dark:text-red-300/80">{{ t('teams.settings.dangerDesc') }}</p>
          <button
            type="button"
            class="btn btn-danger mt-3 h-8 px-3 text-xs"
            data-testid="open-delete-team-confirm-btn"
            @click="confirmDeleteTeam = true"
          >
            {{ t('teams.settings.deleteButton') }}
          </button>
        </div>
      </div>
      <template #footer>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary h-9 px-3.5 text-sm" @click="showTeamSettingsModal = false">
            {{ t('common.cancel') }}
          </button>
          <button
            type="button"
            class="btn btn-primary h-9 px-3.5 text-sm"
            :disabled="savingAction || !settingsForm.name.trim()"
            data-testid="save-team-settings-btn"
            @click="handleSaveTeamSettings"
          >
            {{ savingAction ? t('common.saving') : t('common.save') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Delete Team Confirm -->
    <BaseDialog :show="confirmDeleteTeam" :title="t('teams.settings.deleteButton')" width="narrow" @close="confirmDeleteTeam = false">
      <p class="text-sm text-muted-foreground">
        {{ t('teams.settings.deleteConfirm', { name: activeTeam?.name || '' }) }}
      </p>
      <template #footer>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary h-9 px-3.5 text-sm" @click="confirmDeleteTeam = false">
            {{ t('common.cancel') }}
          </button>
          <button
            type="button"
            class="btn btn-danger h-9 px-3.5 text-sm"
            :disabled="savingAction"
            data-testid="confirm-delete-team-btn"
            @click="handleDeleteTeam"
          >
            {{ savingAction ? t('common.processing') : t('teams.settings.deleteButton') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Edit Member Modal -->
    <BaseDialog :show="!!editMemberTarget" :title="t('teams.members.editBudget')" width="narrow" @close="editMemberTarget = null">
      <div v-if="editMemberTarget" class="space-y-4">
        <p class="text-sm font-medium text-foreground">
          {{ editMemberTarget.username || editMemberTarget.email }} ({{ editMemberTarget.email }})
        </p>
        <div v-if="isOwner">
          <label class="mb-1.5 block text-sm font-medium text-foreground">{{ t('teams.members.role') }}</label>
          <select v-model="editMemberForm.role" class="input text-sm">
            <option value="member">{{ t('teams.roles.member') }}</option>
            <option value="admin">{{ t('teams.roles.admin') }}</option>
          </select>
        </div>
        <div>
          <label class="mb-1.5 block text-sm font-medium text-foreground">{{ t('teams.members.budgetLimit') }}</label>
          <input
            v-model.number="editMemberForm.budget_limit"
            type="number"
            min="0"
            step="1"
            class="input"
            data-testid="edit-member-budget-input"
          />
          <p class="mt-1 text-xs text-muted-foreground">{{ t('teams.invites.budgetLimitHint') }}</p>
        </div>
      </div>
      <template #footer>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary h-9 px-3.5 text-sm" @click="editMemberTarget = null">
            {{ t('common.cancel') }}
          </button>
          <button
            type="button"
            class="btn btn-primary h-9 px-3.5 text-sm"
            :disabled="savingAction"
            data-testid="save-member-edit-btn"
            @click="handleSaveMemberEdit"
          >
            {{ savingAction ? t('common.saving') : t('common.save') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Remove Member Confirm -->
    <BaseDialog :show="!!removeMemberTarget" :title="t('teams.members.remove')" width="narrow" @close="removeMemberTarget = null">
      <p class="text-sm text-muted-foreground">
        {{ t('teams.members.removeConfirm', { name: removeMemberTarget?.username || removeMemberTarget?.email || '' }) }}
      </p>
      <template #footer>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary h-9 px-3.5 text-sm" @click="removeMemberTarget = null">
            {{ t('common.cancel') }}
          </button>
          <button
            type="button"
            class="btn btn-danger h-9 px-3.5 text-sm"
            :disabled="savingAction"
            @click="handleRemoveMember"
          >
            {{ savingAction ? t('common.processing') : t('teams.members.remove') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Leave Team Confirm -->
    <BaseDialog :show="confirmLeaveTeam" :title="t('teams.members.leave')" width="narrow" @close="confirmLeaveTeam = false">
      <p class="text-sm text-muted-foreground">
        {{ t('teams.members.leaveConfirm', { name: activeTeam?.name || '' }) }}
      </p>
      <template #footer>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary h-9 px-3.5 text-sm" @click="confirmLeaveTeam = false">
            {{ t('common.cancel') }}
          </button>
          <button
            type="button"
            class="btn btn-danger h-9 px-3.5 text-sm"
            :disabled="savingAction"
            @click="handleLeaveTeam"
          >
            {{ savingAction ? t('common.processing') : t('teams.members.leave') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Create Team Key Modal -->
    <BaseDialog :show="showCreateKeyModal" :title="t('teams.keys.createModalTitle')" @close="showCreateKeyModal = false">
      <form class="space-y-4" @submit.prevent="handleCreateTeamKey">
        <div>
          <label class="mb-1.5 block text-sm font-medium text-foreground">{{ t('teams.keys.name') }}</label>
          <input
            v-model="createKeyForm.name"
            type="text"
            required
            maxlength="100"
            class="input"
            :placeholder="t('teams.keys.namePlaceholder')"
            data-testid="create-team-key-name-input"
          />
        </div>

        <div v-if="canManageTeam && teamDetail?.members?.length">
          <label class="mb-1.5 block text-sm font-medium text-foreground">{{ t('teams.keys.member') }}</label>
          <select v-model.number="createKeyForm.member_user_id" class="input text-sm" data-testid="create-team-key-member-select">
            <option v-for="m in teamDetail.members" :key="m.user_id" :value="m.user_id">
              {{ m.username || m.email }} ({{ m.budget_limit > 0 ? `$${formatUsd(m.budget_limit)}` : t('teams.unlimited') }})
            </option>
          </select>
        </div>

        <div v-if="availableGroups.length > 0">
          <label class="mb-1.5 block text-sm font-medium text-foreground">{{ t('teams.keys.group') }}</label>
          <select v-model="createKeyForm.group_id" class="input text-sm">
            <option :value="null">{{ t('teams.keys.groupPlaceholder') }}</option>
            <option v-for="group in availableGroups" :key="group.id" :value="group.id">
              {{ group.name }}
            </option>
          </select>
        </div>

        <div>
          <label class="mb-1.5 block text-sm font-medium text-foreground">{{ t('teams.keys.quota') }}</label>
          <input
            v-model.number="createKeyForm.quota"
            type="number"
            min="0"
            step="1"
            class="input"
            data-testid="create-team-key-quota-input"
          />
          <p class="mt-1 text-xs text-muted-foreground">{{ t('teams.keys.quotaHint') }}</p>
          <p v-if="createKeyQuotaError" class="mt-1 text-xs text-red-600 dark:text-red-400" role="alert">
            {{ createKeyQuotaError }}
          </p>
        </div>
      </form>
      <template #footer>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary h-9 px-3.5 text-sm" @click="showCreateKeyModal = false">
            {{ t('common.cancel') }}
          </button>
          <button
            type="button"
            class="btn btn-primary h-9 px-3.5 text-sm"
            :disabled="savingAction || !createKeyForm.name.trim() || !!createKeyQuotaError"
            data-testid="confirm-create-team-key-btn"
            @click="handleCreateTeamKey"
          >
            {{ savingAction ? t('common.saving') : t('teams.keys.create') }}
          </button>
        </div>
      </template>
    </BaseDialog>

    <!-- Revoke Team Key Confirm -->
    <BaseDialog :show="!!revokeKeyTarget" :title="t('teams.keys.revoke')" width="narrow" @close="revokeKeyTarget = null">
      <p class="text-sm text-muted-foreground">
        {{ t('teams.keys.revokeConfirm', { name: revokeKeyTarget?.name || '' }) }}
      </p>
      <template #footer>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary h-9 px-3.5 text-sm" @click="revokeKeyTarget = null">
            {{ t('common.cancel') }}
          </button>
          <button
            type="button"
            class="btn btn-danger h-9 px-3.5 text-sm"
            :disabled="savingAction"
            data-testid="confirm-revoke-team-key-btn"
            @click="handleRevokeTeamKey"
          >
            {{ savingAction ? t('common.processing') : t('teams.keys.revoke') }}
          </button>
        </div>
      </template>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import {
  BarChart3,
  CheckCircle2,
  Copy,
  KeyRound,
  LogOut,
  MailPlus,
  Plus,
  Settings,
  Users,
} from '@lucide/vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import {
  teamsAPI,
  type InvitableTeamRole,
  type TeamAPIKey,
  type TeamDetail,
  type TeamMember,
  type TeamRole,
  type TeamSummary,
  type TeamUsageReport,
} from '@/api/teams'
import { userGroupsAPI } from '@/api/groups'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { extractApiErrorMessage } from '@/utils/apiError'
import type { Group } from '@/types'

type WorkspaceTab = 'members' | 'keys' | 'usage'

const { t } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const authStore = useAuthStore()

const currentUserId = computed(() => authStore.user?.id ?? 0)

const loadingTeams = ref(true)
const loadingDetail = ref(false)
const loadingKeys = ref(false)
const loadingUsage = ref(false)
const savingAction = ref(false)
const inviteSaving = ref(false)

const teams = ref<TeamSummary[]>([])
const selectedTeamId = ref<number | null>(null)
const teamDetail = ref<TeamDetail | null>(null)
const teamKeys = ref<TeamAPIKey[]>([])
const teamUsage = ref<TeamUsageReport | null>(null)
const availableGroups = ref<Group[]>([])
const activeTab = ref<WorkspaceTab>('members')

const showCreateTeamModal = ref(false)
const showTeamSettingsModal = ref(false)
const showCreateKeyModal = ref(false)
const confirmDeleteTeam = ref(false)
const confirmLeaveTeam = ref(false)
const editMemberTarget = ref<TeamMember | null>(null)
const removeMemberTarget = ref<TeamMember | null>(null)
const revokeKeyTarget = ref<TeamAPIKey | null>(null)

const createTeamForm = reactive({ name: '', monthly_budget: 0 })
const settingsForm = reactive({ name: '', monthly_budget: 0 })
const inviteForm = reactive<{ email: string; role: InvitableTeamRole; budget_limit: number }>({
  email: '',
  role: 'member',
  budget_limit: 50,
})
const editMemberForm = reactive<{ role: InvitableTeamRole; budget_limit: number }>({
  role: 'member',
  budget_limit: 0,
})
const createKeyForm = reactive<{
  name: string
  group_id: number | null
  quota: number
  member_user_id: number | undefined
}>({
  name: '',
  group_id: null,
  quota: 20,
  member_user_id: undefined,
})

const activeTeam = computed<TeamSummary | null>(() => {
  if (teamDetail.value && teamDetail.value.id === selectedTeamId.value) {
    return teamDetail.value
  }
  return teams.value.find(item => item.id === selectedTeamId.value) ?? null
})

const isOwner = computed(() => activeTeam.value?.my_role === 'owner')
const canManageTeam = computed(
  () => activeTeam.value?.my_role === 'owner' || activeTeam.value?.my_role === 'admin'
)

const pendingInvites = computed(() =>
  (teamDetail.value?.invites || []).filter(item => item.status === 'pending')
)

const workspaceTabs = computed(() => [
  { key: 'members' as const, label: t('teams.tabs.members'), icon: Users },
  { key: 'keys' as const, label: t('teams.tabs.keys'), icon: KeyRound },
  { key: 'usage' as const, label: t('teams.tabs.usage'), icon: BarChart3 },
])

const selectedTargetMemberCap = computed(() => {
  const targetUserId = canManageTeam.value
    ? createKeyForm.member_user_id ?? currentUserId.value
    : currentUserId.value
  const member = teamDetail.value?.members.find(m => m.user_id === targetUserId)
  if (member) return member.budget_limit
  return activeTeam.value?.my_budget_limit ?? 0
})

const createKeyQuotaError = computed(() => {
  const cap = selectedTargetMemberCap.value
  if (cap > 0 && createKeyForm.quota > cap) {
    return t('teams.keys.quotaExceedsMemberCap', { limit: formatUsd(cap) })
  }
  return ''
})

function formatUsd(value: number | undefined | null): string {
  const num = Number(value ?? 0)
  return Number.isFinite(num) ? num.toFixed(2) : '0.00'
}

function formatShortDate(value?: string | null): string {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toISOString().slice(0, 10)
}

function maskApiKey(key: string): string {
  if (!key || key.length <= 12) return key
  return `${key.slice(0, 7)}...${key.slice(-4)}`
}

function budgetPercent(used: number, limit: number): number {
  if (limit <= 0) return 0
  return Math.min(100, Math.max(0, Math.round((used / limit) * 100)))
}

function roleLabel(role: TeamRole | string): string {
  if (role === 'owner') return t('teams.roles.owner')
  if (role === 'admin') return t('teams.roles.admin')
  return t('teams.roles.member')
}

function roleBadgeClass(role: TeamRole | string): string {
  if (role === 'owner') return 'bg-violet-500/10 text-violet-700 dark:text-violet-300'
  if (role === 'admin') return 'bg-blue-500/10 text-blue-700 dark:text-blue-300'
  return 'bg-muted text-muted-foreground'
}

function canEditMember(member: TeamMember): boolean {
  if (member.role === 'owner') return false
  if (isOwner.value) return true
  if (activeTeam.value?.my_role === 'admin' && member.role === 'member') return true
  return false
}

async function fetchTeams(preferredTeamId?: number) {
  loadingTeams.value = true
  try {
    const list = await teamsAPI.listTeams()
    teams.value = list
    if (list.length === 0) {
      selectedTeamId.value = null
      teamDetail.value = null
      teamKeys.value = []
      teamUsage.value = null
      return
    }
    const queryTeamId = Number(route.query.team)
    const targetId =
      (preferredTeamId && list.some(item => item.id === preferredTeamId) ? preferredTeamId : null) ??
      (Number.isFinite(queryTeamId) && list.some(item => item.id === queryTeamId) ? queryTeamId : null) ??
      (selectedTeamId.value && list.some(item => item.id === selectedTeamId.value) ? selectedTeamId.value : null) ??
      list[0].id
    selectedTeamId.value = targetId
    await loadActiveTeamData()
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    loadingTeams.value = false
  }
}

async function loadActiveTeamData() {
  const id = selectedTeamId.value
  if (!id) return
  loadingDetail.value = true
  try {
    teamDetail.value = await teamsAPI.getTeam(id)
    if (activeTab.value === 'keys') await fetchTeamKeys()
    if (activeTab.value === 'usage') await fetchTeamUsage()
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    loadingDetail.value = false
  }
}

async function fetchTeamKeys() {
  const id = selectedTeamId.value
  if (!id) return
  loadingKeys.value = true
  try {
    teamKeys.value = await teamsAPI.listKeys(id)
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    loadingKeys.value = false
  }
}

async function fetchTeamUsage() {
  const id = selectedTeamId.value
  if (!id) return
  loadingUsage.value = true
  try {
    teamUsage.value = await teamsAPI.getUsage(id)
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    loadingUsage.value = false
  }
}

function handleSelectTeam() {
  teamKeys.value = []
  teamUsage.value = null
  void loadActiveTeamData()
}

function selectTab(tab: WorkspaceTab) {
  activeTab.value = tab
  if (tab === 'keys') void fetchTeamKeys()
  if (tab === 'usage') void fetchTeamUsage()
}

function openCreateTeamModal() {
  createTeamForm.name = ''
  createTeamForm.monthly_budget = 0
  showCreateTeamModal.value = true
}

async function handleCreateTeam() {
  if (savingAction.value || !createTeamForm.name.trim()) return
  savingAction.value = true
  try {
    const created = await teamsAPI.createTeam({
      name: createTeamForm.name.trim(),
      monthly_budget: Math.max(0, Number(createTeamForm.monthly_budget) || 0),
    })
    showCreateTeamModal.value = false
    appStore.showSuccess(t('teams.createSuccess'))
    await fetchTeams(created.id)
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    savingAction.value = false
  }
}

function openTeamSettingsModal() {
  if (!activeTeam.value) return
  settingsForm.name = activeTeam.value.name
  settingsForm.monthly_budget = activeTeam.value.monthly_budget
  showTeamSettingsModal.value = true
}

async function handleSaveTeamSettings() {
  if (!selectedTeamId.value || savingAction.value || !settingsForm.name.trim()) return
  savingAction.value = true
  try {
    const updated = await teamsAPI.updateTeam(selectedTeamId.value, {
      name: settingsForm.name.trim(),
      monthly_budget: Math.max(0, Number(settingsForm.monthly_budget) || 0),
    })
    teamDetail.value = updated
    teams.value = teams.value.map(item => (item.id === updated.id ? { ...item, ...updated } : item))
    showTeamSettingsModal.value = false
    appStore.showSuccess(t('teams.settings.saveSuccess'))
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    savingAction.value = false
  }
}

async function handleDeleteTeam() {
  if (!selectedTeamId.value || savingAction.value) return
  savingAction.value = true
  try {
    await teamsAPI.deleteTeam(selectedTeamId.value)
    confirmDeleteTeam.value = false
    showTeamSettingsModal.value = false
    appStore.showSuccess(t('teams.settings.deleteSuccess'))
    selectedTeamId.value = null
    await fetchTeams()
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    savingAction.value = false
  }
}

async function handleCreateInvite() {
  if (!selectedTeamId.value || inviteSaving.value || !inviteForm.email.trim()) return
  inviteSaving.value = true
  try {
    const invite = await teamsAPI.createInvite(selectedTeamId.value, {
      email: inviteForm.email.trim(),
      role: inviteForm.role,
      budget_limit: Math.max(0, Number(inviteForm.budget_limit) || 0),
    })
    if (teamDetail.value) {
      teamDetail.value = {
        ...teamDetail.value,
        invites: [invite, ...(teamDetail.value.invites || [])],
      }
    }
    inviteForm.email = ''
    appStore.showSuccess(t('teams.invites.createdSuccess'))
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    inviteSaving.value = false
  }
}

async function handleRevokeInvite(inviteId: number) {
  if (!selectedTeamId.value) return
  try {
    await teamsAPI.revokeInvite(selectedTeamId.value, inviteId)
    if (teamDetail.value) {
      teamDetail.value = {
        ...teamDetail.value,
        invites: teamDetail.value.invites.filter(item => item.id !== inviteId),
      }
    }
    appStore.showSuccess(t('teams.invites.revokedSuccess'))
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  }
}

async function copyText(text: string, successMsg: string) {
  try {
    await navigator.clipboard.writeText(text)
    appStore.showSuccess(successMsg)
  } catch {
    appStore.showError(t('common.error'))
  }
}

function copyInviteLink(token: string) {
  const url = `${window.location.origin}/teams/invite/${encodeURIComponent(token)}`
  void copyText(url, t('teams.invites.linkCopied'))
}

function copyTeamKey(key: string) {
  void copyText(key, t('teams.keys.copied'))
}

function openEditMemberModal(member: TeamMember) {
  editMemberTarget.value = member
  editMemberForm.role = member.role === 'admin' ? 'admin' : 'member'
  editMemberForm.budget_limit = member.budget_limit
}

async function handleSaveMemberEdit() {
  if (!selectedTeamId.value || !editMemberTarget.value || savingAction.value) return
  savingAction.value = true
  try {
    const updated = await teamsAPI.updateMember(selectedTeamId.value, editMemberTarget.value.user_id, {
      ...(isOwner.value ? { role: editMemberForm.role } : {}),
      budget_limit: Math.max(0, Number(editMemberForm.budget_limit) || 0),
    })
    if (teamDetail.value) {
      teamDetail.value = {
        ...teamDetail.value,
        members: teamDetail.value.members.map(m => (m.user_id === updated.user_id ? updated : m)),
      }
    }
    editMemberTarget.value = null
    appStore.showSuccess(t('teams.members.updateSuccess'))
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    savingAction.value = false
  }
}

async function handleRemoveMember() {
  if (!selectedTeamId.value || !removeMemberTarget.value || savingAction.value) return
  savingAction.value = true
  try {
    await teamsAPI.removeMember(selectedTeamId.value, removeMemberTarget.value.user_id)
    removeMemberTarget.value = null
    appStore.showSuccess(t('teams.members.removeSuccess'))
    await loadActiveTeamData()
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    savingAction.value = false
  }
}

async function handleLeaveTeam() {
  if (!selectedTeamId.value || !currentUserId.value || savingAction.value) return
  savingAction.value = true
  try {
    await teamsAPI.removeMember(selectedTeamId.value, currentUserId.value)
    confirmLeaveTeam.value = false
    appStore.showSuccess(t('teams.members.leaveSuccess'))
    selectedTeamId.value = null
    await fetchTeams()
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    savingAction.value = false
  }
}

async function openCreateKeyModal() {
  createKeyForm.name = ''
  createKeyForm.group_id = null
  createKeyForm.member_user_id = currentUserId.value || teamDetail.value?.members[0]?.user_id
  const cap = selectedTargetMemberCap.value
  createKeyForm.quota = cap > 0 ? Math.min(20, cap) : 20
  showCreateKeyModal.value = true
  if (availableGroups.value.length === 0) {
    try {
      availableGroups.value = await userGroupsAPI.getAvailable()
    } catch {
      // Optional group selection; ignore if unavailable
    }
  }
}

async function handleCreateTeamKey() {
  if (!selectedTeamId.value || savingAction.value || !createKeyForm.name.trim() || createKeyQuotaError.value) {
    return
  }
  savingAction.value = true
  try {
    const created = await teamsAPI.createKey(selectedTeamId.value, {
      name: createKeyForm.name.trim(),
      group_id: createKeyForm.group_id ?? undefined,
      quota: Math.max(0, Number(createKeyForm.quota) || 0),
      ...(canManageTeam.value && createKeyForm.member_user_id
        ? { member_user_id: createKeyForm.member_user_id }
        : {}),
    })
    teamKeys.value = [created, ...teamKeys.value]
    showCreateKeyModal.value = false
    appStore.showSuccess(t('teams.keys.createdSuccess'))
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    savingAction.value = false
  }
}

async function handleRevokeTeamKey() {
  if (!selectedTeamId.value || !revokeKeyTarget.value || savingAction.value) return
  savingAction.value = true
  try {
    await teamsAPI.revokeKey(selectedTeamId.value, revokeKeyTarget.value.id)
    teamKeys.value = teamKeys.value.filter(item => item.id !== revokeKeyTarget.value?.id)
    revokeKeyTarget.value = null
    appStore.showSuccess(t('teams.keys.revokedSuccess'))
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    savingAction.value = false
  }
}

onMounted(() => {
  void fetchTeams()
})
</script>

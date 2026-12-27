<template>
  <AppLayout>
    <div class="mx-auto max-w-[1440px] space-y-4" data-testid="playground-view">
      <!-- Empty State when User has No Active API Keys -->
      <div
        v-if="!loadingInit && activeKeys.length === 0"
        data-testid="playground-no-keys"
        class="card flex flex-col items-start justify-between gap-4 border-amber-500/30 bg-amber-50/60 p-4 sm:flex-row sm:items-center dark:border-amber-500/25 dark:bg-amber-500/10"
      >
        <div class="space-y-1">
          <p class="text-sm font-semibold text-amber-950 dark:text-amber-100">
            {{ copy.noKeysTitle }}
          </p>
          <p class="text-xs leading-5 text-amber-800 dark:text-amber-200">
            {{ copy.noKeysDescription }}
          </p>
        </div>
        <RouterLink
          to="/keys"
          data-testid="playground-go-keys"
          class="btn btn-primary inline-flex shrink-0 items-center gap-1.5 text-xs"
        >
          <UIcon name="i-kubai-key" class="size-3.5" aria-hidden="true" />
          <span>{{ copy.goToKeys }}</span>
        </RouterLink>
      </div>

      <!-- Free Trial Credit Discovery Banner (when balance <= 0 and claimable trial credit remains) -->
      <div
        v-if="showTrialCreditBanner"
        data-testid="playground-trial-credit-banner"
        class="card flex flex-col items-start justify-between gap-4 border-emerald-500/30 bg-emerald-50/70 p-4 sm:flex-row sm:items-center dark:border-emerald-500/25 dark:bg-emerald-500/10"
      >
        <div class="space-y-1">
          <p class="text-sm font-semibold text-emerald-950 dark:text-emerald-100">
            {{ trialBannerHeadline }}
          </p>
          <p class="text-xs leading-5 text-emerald-800 dark:text-emerald-200">
            {{ copy.trialBannerSubtitle }}
          </p>
          <p
            v-if="trialAllowedGroupsLabel"
            class="text-xs leading-5 text-emerald-700/90 dark:text-emerald-300/85"
            data-testid="playground-trial-allowed-groups-hint"
          >
            {{ copy.trialAllowedGroupsHint.replace('{groups}', trialAllowedGroupsLabel) }}
          </p>
        </div>
        <div class="flex shrink-0 flex-wrap items-center gap-2">
          <RouterLink
            to="/profile"
            data-testid="playground-trial-profile-link"
            class="btn btn-primary px-3 py-1.5 text-xs"
          >
            {{ copy.trialLinkProfileCta }}
          </RouterLink>
          <RouterLink
            to="/purchase"
            data-testid="playground-trial-purchase-link"
            class="btn btn-secondary px-3 py-1.5 text-xs"
          >
            {{ copy.trialTopUpCta }}
          </RouterLink>
        </div>
      </div>

      <!-- Active Trial Credit Group Restriction Notice -->
      <div
        v-if="showPlaygroundTrialGroupNotice"
        data-testid="playground-trial-group-notice"
        :class="[
          'card flex flex-col items-start justify-between gap-3 px-4 py-3 text-xs sm:flex-row sm:items-center',
          selectedKeyOutsideTrialGroups
            ? 'border-amber-500/35 bg-amber-50/75 text-amber-950 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-100'
            : 'border-emerald-500/30 bg-emerald-50/70 text-emerald-950 dark:border-emerald-500/25 dark:bg-emerald-500/10 dark:text-emerald-100',
        ]"
      >
        <p class="leading-5 font-medium">
          {{ playgroundTrialGroupNoticeText }}
        </p>
        <div
          v-if="selectedKeyOutsideTrialGroups"
          class="flex shrink-0 flex-wrap items-center gap-2"
        >
          <RouterLink
            to="/keys"
            class="btn btn-secondary px-2.5 py-1 text-xs"
          >
            {{ copy.goToKeys }}
          </RouterLink>
          <RouterLink
            to="/purchase"
            class="btn btn-primary px-2.5 py-1 text-xs"
          >
            {{ copy.trialTopUpCta }}
          </RouterLink>
        </div>
      </div>

      <!-- Studio Top Toolbar -->
      <div class="card p-3.5 sm:p-4">
        <div class="flex flex-col gap-3 xl:flex-row xl:items-center xl:justify-between">
          <!-- Left: Mode Switcher + Key Picker + Model Picker + Refresh -->
          <div class="flex flex-wrap items-center gap-2.5">
            <!-- Mode Switcher -->
            <div
              class="inline-flex rounded-xl bg-elevated/95 p-1 ring-1 ring-default"
              role="tablist"
              aria-label="Playground Mode"
            >
              <button
                type="button"
                role="tab"
                data-testid="playground-mode-chat"
                :aria-selected="mode === 'chat'"
                :disabled="isBusy"
                class="inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-semibold transition-colors"
                :class="
                  mode === 'chat'
                    ? 'bg-default text-highlighted ring-1 ring-accented/70'
                    : 'text-muted hover:text-highlighted'
                "
                @click="switchMode('chat')"
              >
                <UIcon name="i-kubai-message-square" class="size-3.5" aria-hidden="true" />
                <span>{{ studioCopy.modeChat }}</span>
              </button>
              <button
                type="button"
                role="tab"
                data-testid="playground-mode-image"
                :aria-selected="mode === 'image'"
                :disabled="isBusy"
                class="inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-semibold transition-colors"
                :class="
                  mode === 'image'
                    ? 'bg-default text-highlighted ring-1 ring-accented/70'
                    : 'text-muted hover:text-highlighted'
                "
                @click="switchMode('image')"
              >
                <UIcon name="i-kubai-image" class="size-3.5" aria-hidden="true" />
                <span>{{ studioCopy.modeImage }}</span>
              </button>
            </div>

            <!-- API Key Picker -->
            <div class="min-w-[190px] flex-1 sm:max-w-[260px]">
              <label for="pg-api-key" class="sr-only">{{ copy.apiKeyLabel }}</label>
              <select
                id="pg-api-key"
                v-model="selectedKeyId"
                data-testid="playground-key-select"
                class="input h-9 py-1 text-xs"
                :disabled="activeKeys.length === 0 || isBusy"
              >
                <option value="" disabled>{{ copy.apiKeyPlaceholder }}</option>
                <option v-for="item in activeKeys" :key="item.id" :value="item.id">
                  {{ item.name }} ({{ maskApiKey(item.key) }}{{ item.group ? ` · ${item.group.name}` : '' }})
                </option>
              </select>
            </div>

            <!-- Model Picker + Refresh -->
            <div class="flex min-w-[220px] flex-1 items-center gap-1.5 sm:max-w-[340px]">
              <label for="pg-model" class="sr-only">{{ copy.modelLabel }}</label>
              <select
                v-if="filteredModels.length > 0"
                id="pg-model"
                v-model="selectedModelId"
                data-testid="playground-model-select"
                class="input h-9 flex-1 py-1 font-mono text-xs"
                :disabled="isBusy"
              >
                <option v-for="item in filteredModels" :key="item.id" :value="item.id">
                  {{ item.optionLabel }}
                </option>
              </select>
              <input
                v-else
                id="pg-model"
                v-model="customModelInput"
                type="text"
                class="input h-9 flex-1 py-1 font-mono text-xs"
                :disabled="isBusy"
                :placeholder="copy.customModelPlaceholder"
              />
              <button
                type="button"
                data-testid="playground-refresh-models"
                class="btn btn-secondary inline-flex h-9 shrink-0 items-center justify-center px-2.5 text-xs"
                :disabled="!selectedKey || loadingModels || isBusy"
                :title="studioCopy.refreshModels"
                @click="refreshSelectedKeyModels"
              >
                <UIcon
                  name="i-kubai-rotate-cw"
                  class="size-3.5"
                  :class="{ 'animate-spin': loadingModels }"
                  aria-hidden="true"
                />
              </button>
            </div>

            <!-- Active Model Badges -->
            <div class="flex items-center gap-1.5">
              <span
                v-if="selectedModelEntry?.isImageModel"
                data-testid="playground-image-model-badge"
                class="inline-flex items-center gap-1 rounded-full bg-primary/12 px-2 py-0.5 text-[11px] font-semibold text-primary"
              >
                <UIcon name="i-kubai-image" class="size-3" aria-hidden="true" />
                {{ studioCopy.imageModelBadge }}
              </span>
              <span
                v-if="selectedModelSavingsPercent != null"
                data-testid="playground-model-save-badge"
                class="inline-flex items-center rounded-full bg-success/12 px-2 py-0.5 text-[11px] font-semibold text-success"
              >
                {{ formatTemplatePercent(copy.saveBadgeTemplate, selectedModelSavingsPercent) }}
              </span>
            </div>
          </div>

          <!-- Right: View Code, Clear, Inspector Toggle -->
          <div class="flex flex-wrap items-center gap-2">
            <button
              type="button"
              data-testid="playground-view-code-btn"
              class="btn btn-secondary inline-flex h-9 items-center gap-1.5 px-3 text-xs"
              @click="codeModalOpen = true"
            >
              <UIcon name="i-kubai-code" class="size-3.5" aria-hidden="true" />
              <span>{{ studioCopy.viewCode }}</span>
            </button>
            <button
              type="button"
              data-testid="playground-clear-btn"
              class="btn btn-secondary inline-flex h-9 items-center gap-1.5 px-3 text-xs"
              :disabled="isBusy && mode === 'image'"
              @click="handleClearCurrentMode"
            >
              <UIcon name="i-kubai-trash" class="size-3.5" aria-hidden="true" />
              <span>{{ mode === 'chat' ? studioCopy.clearChat : studioCopy.clearGallery }}</span>
            </button>
            <button
              type="button"
              data-testid="playground-inspector-toggle"
              class="btn btn-secondary inline-flex h-9 items-center gap-1.5 px-3 text-xs"
              :aria-expanded="inspectorOpen"
              @click="inspectorOpen = !inspectorOpen"
            >
              <UIcon name="i-kubai-sliders" class="size-3.5" aria-hidden="true" />
              <span>{{ studioCopy.inspectorToggle }}</span>
            </button>
          </div>
        </div>
      </div>

      <!-- 2-Column Studio Body -->
      <div class="grid items-start gap-4 lg:grid-cols-12">
        <!-- Main Stage (Chat or Image) -->
        <div
          class="flex min-w-0 flex-col gap-4"
          :class="inspectorOpen ? 'lg:col-span-8' : 'lg:col-span-12'"
        >
          <!-- CHAT MODE STAGE -->
          <template v-if="mode === 'chat'">
            <!-- Live Telemetry Strip -->
            <div
              data-testid="playground-telemetry"
              class="grid grid-cols-2 gap-2.5 sm:grid-cols-3 xl:grid-cols-6"
            >
              <div class="card px-3 py-2.5">
                <p class="truncate text-[10px] font-medium text-muted-foreground">{{ copy.telemetry.ttft }}</p>
                <p data-testid="telemetry-ttft" class="mt-0.5 text-sm font-semibold tabular-nums text-foreground">
                  {{ telemetry.ttftMs != null ? `${Math.round(telemetry.ttftMs)} ms` : '—' }}
                </p>
              </div>
              <div class="card px-3 py-2.5">
                <p class="truncate text-[10px] font-medium text-muted-foreground">{{ copy.telemetry.tps }}</p>
                <p data-testid="telemetry-tps" class="mt-0.5 text-sm font-semibold tabular-nums text-foreground">
                  {{ telemetry.tps != null ? `${telemetry.tps.toFixed(1)} tok/s` : '—' }}
                </p>
              </div>
              <div class="card px-3 py-2.5">
                <p class="truncate text-[10px] font-medium text-muted-foreground">{{ copy.telemetry.tokens }}</p>
                <p data-testid="telemetry-tokens" class="mt-0.5 text-sm font-semibold tabular-nums text-foreground">
                  {{ hasTelemetryTokens ? `${telemetry.inputTokens} / ${telemetry.outputTokens}` : '—' }}
                </p>
              </div>
              <div class="card px-3 py-2.5">
                <p class="truncate text-[10px] font-medium text-muted-foreground">{{ copy.telemetry.actualCost }}</p>
                <p data-testid="telemetry-actual-cost" class="mt-0.5 text-sm font-semibold tabular-nums text-foreground">
                  {{ estimatedCosts ? `$${estimatedCosts.actual.toFixed(6)}` : '—' }}
                </p>
              </div>
              <div class="card px-3 py-2.5">
                <p class="truncate text-[10px] font-medium text-muted-foreground">{{ copy.telemetry.officialCost }}</p>
                <p
                  data-testid="telemetry-official-cost"
                  class="mt-0.5 text-sm font-semibold tabular-nums text-muted-foreground"
                  :class="{ 'line-through': estimatedCosts && estimatedCosts.saved > 0 }"
                >
                  {{ estimatedCosts ? `$${estimatedCosts.official.toFixed(6)}` : '—' }}
                </p>
              </div>
              <div class="card border-emerald-500/25 bg-emerald-50/40 px-3 py-2.5 dark:border-emerald-500/20 dark:bg-emerald-500/10">
                <p class="truncate text-[10px] font-medium text-emerald-700 dark:text-emerald-300">{{ copy.telemetry.saved }}</p>
                <div class="mt-0.5 flex flex-wrap items-baseline gap-1">
                  <span data-testid="telemetry-saved" class="text-sm font-semibold tabular-nums text-emerald-700 dark:text-emerald-300">
                    {{ estimatedCosts ? `$${estimatedCosts.saved.toFixed(6)}` : '—' }}
                  </span>
                  <span
                    v-if="estimatedCosts && estimatedCosts.savedPercent > 0"
                    data-testid="telemetry-saved-percent"
                    class="rounded-full bg-emerald-600/15 px-1.5 py-0.5 text-[10px] font-semibold text-emerald-700 dark:text-emerald-300"
                  >
                    {{ formatTemplatePercent(copy.saveBadgeTemplate, estimatedCosts.savedPercent) }}
                  </span>
                </div>
              </div>
            </div>

            <!-- Conversation Stage Card -->
            <div class="card flex min-h-[540px] flex-col overflow-hidden">
              <!-- Stage Sub-header -->
              <div class="flex flex-wrap items-center justify-between gap-2 border-b border-border px-4 py-2.5">
                <div class="flex items-center gap-2">
                  <span class="text-xs font-semibold text-foreground">{{ studioCopy.modeChat }}</span>
                  <span
                    v-if="status !== 'idle'"
                    data-testid="playground-status-badge"
                    class="rounded-full px-2 py-0.5 text-[11px] font-semibold"
                    :class="statusBadgeClass"
                  >
                    {{ statusLabel }}
                  </span>
                </div>
                <div class="flex items-center gap-2 text-[11px] text-muted-foreground">
                  <span class="rounded bg-muted px-2 py-0.5 font-mono">
                    {{ effectiveProtocol === 'anthropic' ? '/v1/messages' : '/v1/chat/completions' }}
                  </span>
                  <span v-if="effectiveModelId" class="max-w-[200px] truncate font-mono text-foreground">
                    {{ effectiveModelId }}
                  </span>
                </div>
              </div>

              <!-- Scrollable Conversation Thread -->
              <div
                ref="threadScrollEl"
                data-testid="playground-chat-thread"
                class="flex-1 space-y-3 overflow-y-auto p-4"
                style="max-height: 540px"
              >
                <div
                  v-if="chatMessages.length === 0"
                  data-testid="playground-chat-empty"
                  class="flex h-full min-h-[300px] flex-col items-center justify-center gap-4 text-center"
                >
                  <div class="flex size-11 items-center justify-center rounded-xl bg-primary/10 text-primary ring-1 ring-inset ring-primary/20">
                    <UIcon name="i-kubai-sparkles" class="size-5" aria-hidden="true" />
                  </div>
                  <div class="max-w-md space-y-1">
                    <p class="text-sm font-semibold text-foreground">{{ studioCopy.chatEmptyTitle }}</p>
                    <p class="text-xs leading-relaxed text-muted-foreground">{{ studioCopy.chatEmptySubtitle }}</p>
                  </div>
                  <div class="flex max-w-xl flex-wrap justify-center gap-2">
                    <button
                      v-for="(starter, idx) in studioCopy.starterPrompts"
                      :key="idx"
                      type="button"
                      class="rounded-lg border border-border bg-muted/40 px-3 py-1.5 text-left text-xs text-foreground transition-colors hover:border-primary/40 hover:bg-primary/5"
                      @click="userPrompt = starter"
                    >
                      {{ starter }}
                    </button>
                  </div>
                </div>

                <PlaygroundMessageBubble
                  v-for="(msg, idx) in chatMessages"
                  :key="msg.id"
                  :message="msg"
                  :copy="studioCopy"
                  :streaming-label="copy.streamingBadge"
                  :can-regenerate="msg.role === 'assistant' && idx === lastAssistantIndex"
                  :disabled="streaming"
                  @regenerate="handleRegenerate"
                  @delete="handleDeleteMessage"
                  @preview-image="chatLightboxSrc = $event"
                />
              </div>

              <!-- Bottom Composer -->
              <div class="border-t border-border bg-muted/20 p-3.5">
                <!-- Pending Vision Attachments -->
                <div
                  v-if="pendingAttachments.length > 0"
                  data-testid="playground-attachment-list"
                  class="mb-2.5 flex flex-wrap gap-2"
                >
                  <div
                    v-for="att in pendingAttachments"
                    :key="att.id"
                    data-testid="playground-attachment-item"
                    class="relative overflow-hidden rounded-lg border border-border bg-background p-1"
                  >
                    <img
                      :src="att.dataUrl"
                      :alt="att.name"
                      class="h-14 w-14 rounded object-cover"
                    />
                    <button
                      type="button"
                      data-testid="playground-attachment-remove"
                      class="absolute right-0.5 top-0.5 inline-flex h-5 w-5 items-center justify-center rounded-full bg-black/70 text-white hover:bg-black"
                      :title="studioCopy.removeAttachment"
                      @click="removePendingAttachment(att.id)"
                    >
                      <UIcon name="i-kubai-x" class="size-3" aria-hidden="true" />
                    </button>
                  </div>
                </div>

                <!-- Error Alert -->
                <p
                  v-if="errorMessage"
                  role="alert"
                  data-testid="playground-error"
                  class="mb-2 rounded-lg border border-red-500/25 bg-red-500/10 px-3 py-1.5 text-xs text-red-700 dark:text-red-300"
                >
                  {{ errorMessage }}
                </p>

                <!-- Textarea + Action Row -->
                <div class="space-y-2">
                  <textarea
                    id="pg-prompt"
                    v-model="userPrompt"
                    rows="3"
                    data-testid="playground-user-prompt"
                    class="input resize-y bg-background text-sm"
                    :disabled="streaming"
                    :placeholder="studioCopy.composerPlaceholder"
                    @keydown="handleComposerKeydown"
                  />

                  <div class="flex flex-wrap items-center justify-between gap-2">
                    <div class="flex items-center gap-2">
                      <input
                        ref="visionFileInput"
                        type="file"
                        accept="image/png,image/jpeg,image/webp"
                        multiple
                        class="hidden"
                        data-testid="playground-vision-input"
                        @change="handleVisionFileChange"
                      />
                      <button
                        type="button"
                        data-testid="playground-attach-image-btn"
                        class="btn btn-secondary inline-flex items-center gap-1.5 px-2.5 py-1.5 text-xs"
                        :disabled="streaming"
                        @click="visionFileInput?.click()"
                      >
                        <UIcon name="i-kubai-image" class="size-3.5" aria-hidden="true" />
                        <span>{{ studioCopy.attachImage }}</span>
                      </button>
                      <span class="hidden text-[11px] text-muted sm:inline">
                        {{ studioCopy.composerHint }}
                      </span>
                    </div>

                    <div class="flex items-center gap-2">
                      <button
                        v-if="!streaming"
                        type="button"
                        data-testid="playground-send-btn"
                        class="btn btn-primary inline-flex items-center gap-1.5 px-4 py-1.5 text-xs sm:text-sm"
                        :disabled="activeKeys.length === 0"
                        @click="handleSendChat"
                      >
                        <UIcon name="i-kubai-arrow-up" class="size-3.5" aria-hidden="true" />
                        <span>{{ copy.sendButton }}</span>
                      </button>
                      <button
                        v-else
                        type="button"
                        data-testid="playground-stop-btn"
                        class="btn btn-danger inline-flex items-center gap-1.5 px-4 py-1.5 text-xs sm:text-sm"
                        @click="handleStop"
                      >
                        <UIcon name="i-kubai-square" class="size-3.5" aria-hidden="true" />
                        <span>{{ copy.stopButton }}</span>
                      </button>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </template>

          <!-- IMAGE GENERATION MODE STAGE -->
          <PlaygroundImageStudio
            v-else
            v-model:prompt="imagePrompt"
            :images="generatedImages"
            :generating="imageGenerating"
            :disabled="activeKeys.length === 0"
            :via-chat="imageViaChat"
            :error-message="imageErrorMessage"
            :stop-label="copy.stopButton"
            :copy="studioCopy"
            @generate="handleGenerateImage"
            @stop="handleStop"
            @clear="clearImageGallery"
            @remove="removeGeneratedImage"
          />
        </div>

        <!-- Right Collapsible Parameters & System Inspector -->
        <aside
          v-if="inspectorOpen"
          data-testid="playground-inspector"
          class="space-y-4 lg:col-span-4"
        >
          <!-- Model Filter, Custom ID & Pricing Card -->
          <div class="card space-y-3 p-4">
            <div class="flex items-center justify-between gap-2">
              <span class="text-xs font-semibold text-foreground">{{ copy.modelLabel }}</span>
              <span
                data-testid="playground-models-status"
                class="text-[11px]"
                :class="modelsFallback ? 'text-amber-600 dark:text-amber-400' : 'text-muted-foreground'"
              >
                <template v-if="loadingModels">{{ studioCopy.refreshingModels }}</template>
                <template v-else-if="modelsFallback">{{ studioCopy.modelsFallbackNotice }}</template>
                <template v-else-if="fetchedKeyModels.length > 0">
                  {{ studioCopy.modelsFromKeyTemplate.replace('{count}', String(fetchedKeyModels.length)) }}
                </template>
              </span>
            </div>

            <!-- Model Search / Filter -->
            <div class="relative">
              <UIcon
                name="i-kubai-search"
                class="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted"
                aria-hidden="true"
              />
              <input
                v-model="modelSearchQuery"
                type="search"
                data-testid="playground-model-search"
                class="input h-8 pl-8 text-xs"
                :disabled="isBusy"
                :placeholder="studioCopy.modelSearchPlaceholder"
              />
            </div>

            <p
              v-if="modelSearchQuery.trim() && filteredModels.length === 0"
              class="text-[11px] text-muted-foreground"
            >
              {{ studioCopy.noMatchingModels }}
            </p>

            <!-- Custom Model Fallback -->
            <input
              v-model="customModelInput"
              type="text"
              data-testid="playground-custom-model"
              class="input h-8 font-mono text-xs"
              :disabled="isBusy"
              :placeholder="copy.customModelPlaceholder"
            />

            <!-- Pricing Summary -->
            <div
              v-if="selectedModelEntry && (selectedModelEntry.priceLine || selectedModelEntry.rate != null)"
              data-testid="playground-model-pricing"
              class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-border bg-muted/40 px-3 py-2 text-xs"
            >
              <span class="font-mono text-[11px] text-muted-foreground">
                {{ selectedModelEntry.priceLine || selectedModelEntry.groupName }}
              </span>
              <span v-if="selectedModelEntry.rate != null" class="font-semibold tabular-nums text-foreground">
                {{ selectedModelEntry.rate }}x
              </span>
            </div>
          </div>

          <!-- Chat Parameters Inspector -->
          <div v-if="mode === 'chat'" class="card space-y-4 p-4">
            <h2 class="text-xs font-semibold uppercase tracking-wide text-muted-foreground">
              {{ studioCopy.inspectorTitle }}
            </h2>

            <!-- System Prompt -->
            <div class="space-y-1.5">
              <label for="pg-system" class="input-label mb-0">{{ copy.systemPromptLabel }}</label>
              <textarea
                id="pg-system"
                v-model="systemPrompt"
                rows="4"
                data-testid="playground-system-prompt"
                class="input resize-y text-xs"
                :disabled="streaming"
                :placeholder="copy.systemPromptPlaceholder"
              />
            </div>

            <!-- Protocol Selector -->
            <div class="space-y-1.5">
              <span class="input-label mb-0">{{ copy.protocolLabel }}</span>
              <div class="grid grid-cols-3 gap-1 rounded-lg bg-muted p-1" role="radiogroup">
                <button
                  type="button"
                  role="radio"
                  data-testid="playground-protocol-auto"
                  :aria-checked="protocolChoice === 'auto'"
                  :disabled="streaming"
                  class="rounded-md px-2 py-1.5 text-xs font-medium transition-colors"
                  :class="protocolChoice === 'auto' ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground hover:text-foreground'"
                  @click="protocolChoice = 'auto'"
                >
                  {{ studioCopy.protocolAuto }}
                </button>
                <button
                  type="button"
                  role="radio"
                  data-testid="playground-protocol-openai"
                  :aria-checked="protocolChoice === 'openai'"
                  :disabled="streaming"
                  class="rounded-md px-2 py-1.5 text-xs font-medium transition-colors"
                  :class="protocolChoice === 'openai' ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground hover:text-foreground'"
                  @click="protocolChoice = 'openai'"
                >
                  OpenAI
                </button>
                <button
                  type="button"
                  role="radio"
                  data-testid="playground-protocol-anthropic"
                  :aria-checked="protocolChoice === 'anthropic'"
                  :disabled="streaming"
                  class="rounded-md px-2 py-1.5 text-xs font-medium transition-colors"
                  :class="protocolChoice === 'anthropic' ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground hover:text-foreground'"
                  @click="protocolChoice = 'anthropic'"
                >
                  Anthropic
                </button>
              </div>
            </div>

            <!-- Stream Toggle -->
            <div class="flex items-center justify-between gap-3 rounded-lg border border-border px-3 py-2">
              <label for="pg-stream-toggle" class="text-xs font-medium text-foreground">
                {{ studioCopy.streamLabel }}
              </label>
              <input
                id="pg-stream-toggle"
                v-model="streamEnabled"
                type="checkbox"
                data-testid="playground-stream-toggle"
                class="h-4 w-4 rounded accent-primary"
                :disabled="streaming"
              />
            </div>

            <!-- Temperature -->
            <div class="space-y-1">
              <div class="flex items-center justify-between text-xs">
                <label for="pg-temp" class="font-medium text-foreground">{{ copy.temperatureLabel }}</label>
                <span class="font-mono tabular-nums text-muted-foreground">{{ temperature.toFixed(1) }}</span>
              </div>
              <input
                id="pg-temp"
                v-model.number="temperature"
                type="range"
                min="0"
                max="2"
                step="0.1"
                data-testid="playground-temperature"
                class="w-full accent-primary"
                :disabled="streaming"
              />
            </div>

            <!-- Top P -->
            <div class="space-y-1">
              <div class="flex items-center justify-between text-xs">
                <label for="pg-top-p" class="font-medium text-foreground">{{ studioCopy.topPLabel }}</label>
                <span class="font-mono tabular-nums text-muted-foreground">{{ topP.toFixed(2) }}</span>
              </div>
              <input
                id="pg-top-p"
                v-model.number="topP"
                type="range"
                min="0"
                max="1"
                step="0.05"
                data-testid="playground-top-p"
                class="w-full accent-primary"
                :disabled="streaming"
              />
            </div>

            <!-- Max Tokens -->
            <div class="space-y-1.5">
              <label for="pg-max-tokens" class="input-label mb-0">{{ copy.maxTokensLabel }}</label>
              <input
                id="pg-max-tokens"
                v-model.number="maxTokens"
                type="number"
                min="16"
                max="32768"
                step="64"
                data-testid="playground-max-tokens"
                class="input h-8 text-xs tabular-nums"
                :disabled="streaming"
              />
            </div>
          </div>

          <!-- Image Generation Parameters Inspector -->
          <div v-else class="card space-y-4 p-4">
            <h2 class="text-xs font-semibold uppercase tracking-wide text-muted-foreground">
              {{ studioCopy.inspectorTitle }}
            </h2>

            <!-- Size -->
            <div class="space-y-1.5">
              <label for="pg-image-size" class="input-label mb-0">{{ studioCopy.imageSizeLabel }}</label>
              <select
                id="pg-image-size"
                v-model="imageSize"
                data-testid="playground-image-size"
                class="input h-9 text-xs"
                :disabled="imageGenerating || imageViaChat"
              >
                <option value="auto">{{ studioCopy.imageAutoOption }}</option>
                <option value="1024x1024">1024x1024</option>
                <option value="1024x1536">1024x1536</option>
                <option value="1536x1024">1536x1024</option>
                <option value="1792x1024">1792x1024</option>
                <option value="1024x1792">1024x1792</option>
              </select>
            </div>

            <!-- Quality -->
            <div class="space-y-1.5">
              <label for="pg-image-quality" class="input-label mb-0">{{ studioCopy.imageQualityLabel }}</label>
              <select
                id="pg-image-quality"
                v-model="imageQuality"
                data-testid="playground-image-quality"
                class="input h-9 text-xs"
                :disabled="imageGenerating || imageViaChat"
              >
                <option value="auto">{{ studioCopy.imageAutoOption }}</option>
                <option value="standard">standard</option>
                <option value="hd">hd</option>
                <option value="low">low</option>
                <option value="medium">medium</option>
                <option value="high">high</option>
              </select>
            </div>

            <!-- Count (n: 1-4) -->
            <div class="space-y-1.5">
              <span class="input-label mb-0">{{ studioCopy.imageCountLabel }}</span>
              <div class="grid grid-cols-4 gap-1 rounded-lg bg-muted p-1" role="radiogroup">
                <button
                  v-for="n in [1, 2, 3, 4]"
                  :key="n"
                  type="button"
                  role="radio"
                  :data-testid="`playground-image-count-${n}`"
                  :aria-checked="imageCount === n"
                  :disabled="imageGenerating || imageViaChat"
                  class="rounded-md py-1.5 text-xs font-semibold tabular-nums transition-colors"
                  :class="imageCount === n ? 'bg-background text-foreground shadow-sm' : 'text-muted-foreground hover:text-foreground'"
                  @click="imageCount = n"
                >
                  {{ n }}
                </button>
              </div>
            </div>

            <!-- Chat-to-Image Toggle -->
            <div class="space-y-1.5 rounded-lg border border-border p-3">
              <div class="flex items-center justify-between gap-3">
                <label for="pg-chat-to-image" class="text-xs font-semibold text-foreground">
                  {{ studioCopy.chatToImageLabel }}
                </label>
                <input
                  id="pg-chat-to-image"
                  v-model="imageViaChat"
                  type="checkbox"
                  data-testid="playground-chat-to-image-toggle"
                  class="h-4 w-4 rounded accent-primary"
                  :disabled="imageGenerating"
                />
              </div>
              <p class="text-[11px] leading-relaxed text-muted-foreground">
                {{ studioCopy.chatToImageHint }}
              </p>
            </div>
          </div>
        </aside>
      </div>

      <!-- View Code Modal -->
      <PlaygroundCodeModal
        :open="codeModalOpen"
        :snippets="codeSnippets"
        :copy="studioCopy"
        @close="codeModalOpen = false"
      />

      <!-- Chat Inline Image Lightbox -->
      <div
        v-if="chatLightboxSrc && isSafeImageSrc(chatLightboxSrc)"
        data-testid="playground-chat-lightbox"
        role="dialog"
        aria-modal="true"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/75 p-4"
        @click.self="chatLightboxSrc = null"
      >
        <div class="flex max-h-[90vh] w-full max-w-4xl flex-col overflow-hidden rounded-2xl border border-default bg-default">
          <div class="flex items-center justify-end gap-2 border-b border-default px-4 py-3">
            <UButton
              type="button"
              color="primary"
              size="xs"
              icon="i-kubai-download"
              @click="downloadImageAsset(chatLightboxSrc, 'playground-chat-image')"
            >
              {{ studioCopy.downloadPng }}
            </UButton>
            <button
              type="button"
              class="inline-flex h-8 w-8 items-center justify-center rounded-lg text-muted hover:bg-elevated hover:text-highlighted"
              :aria-label="studioCopy.close"
              @click="chatLightboxSrc = null"
            >
              <UIcon name="i-kubai-x" class="size-4" aria-hidden="true" />
            </button>
          </div>
          <div class="flex flex-1 items-center justify-center overflow-auto bg-black/15 p-4">
            <img
              :src="chatLightboxSrc"
              alt="Preview"
              referrerpolicy="no-referrer"
              class="max-h-[75vh] max-w-full rounded-lg object-contain"
            />
          </div>
        </div>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { getActivePinia } from 'pinia'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import PlaygroundMessageBubble from '@/components/playground/PlaygroundMessageBubble.vue'
import PlaygroundImageStudio from '@/components/playground/PlaygroundImageStudio.vue'
import PlaygroundCodeModal from '@/components/playground/PlaygroundCodeModal.vue'
import type {
  ChatAttachment,
  ChatMessage,
  GeneratedImageItem,
  ImageQualityOption,
  ImageSizeOption,
  PlaygroundMode,
  PlaygroundModelEntry,
  PlaygroundProtocolChoice,
  ResolvedProtocol,
  RunStatus,
} from '@/components/playground/playgroundTypes'
import {
  buildPlaygroundSnippets,
  downloadImageAsset,
  estimateTokens,
  extractSafeImagesFromText,
  extractSafeImagesFromUnknown,
  isLikelyImageModel,
  isSafeImageSrc,
  normalizeBase64ImageToDataUrl,
  readImageAttachment,
  resolveEffectiveProtocol,
} from '@/components/playground/playgroundUtils'
import { keysAPI } from '@/api'
import { apiClient } from '@/api/client'
import { getModelPlaza, type ModelPlazaGroup } from '@/api/modelPlaza'
import { buildGatewayUrl } from '@/api/url'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useOptionalPublicCacheStore } from '@/stores/publicCache'
import type { ApiKey } from '@/types'
import { BILLING_MODE_IMAGE, BILLING_MODE_TOKEN } from '@/constants/channel'
import { catalogPrices, computeSavingsPercent, modelRate } from '@/components/modelPlaza/catalogPricing'
import { maskApiKey } from '@/utils/maskApiKey'
import { sanitizeUrl } from '@/utils/url'
import { normalizeGatewayRoot } from '@/features/overseas/growthCopy'
import { formatTemplatePercent, getWave2Copy } from '@/features/overseas/playgroundCopy'

interface TrialCreditStatus {
  enabled: boolean
  signup_amount: number
  oauth_bind_amount: number
  oauth_providers: string[] | string
  max_per_user: number
  signup_claimed: boolean
  oauth_bind_claimed: boolean
  total_claimed: number
  remaining_claimable: number
  remaining_trial_balance?: number
  allowed_group_ids?: number[]
  allowed_groups?: Array<{ id: number; name: string; platform: string }>
}

interface PlazaPricingLookup {
  name: string
  platform: string
  billingMode: string
  groupId: number
  groupName: string
  rate: number
  baseInput: number | null
  baseOutput: number | null
  effectiveInput: number | null
  effectiveOutput: number | null
  savingsPercent: number | null
  priceLine: string
}

const i18n = useI18n()
const copy = computed(() => getWave2Copy(i18n.locale).playground)
const studioCopy = computed(() => copy.value.studio)
const appStore = useAppStore()
const authStore = getActivePinia() ? useAuthStore() : null
const publicCache = useOptionalPublicCacheStore()

// Core studio state
const loadingInit = ref(true)
const mode = ref<PlaygroundMode>('chat')
const inspectorOpen = ref(true)
const codeModalOpen = ref(false)
const chatLightboxSrc = ref<string | null>(null)

// Keys & Models
const apiKeys = ref<ApiKey[]>([])
const plazaGroups = ref<ModelPlazaGroup[]>(publicCache?.peekModelPlaza(i18n.locale.value)?.groups ?? [])
const trialCreditStatus = ref<TrialCreditStatus | null>(null)

const selectedKeyId = ref<number | ''>('')
const selectedModelId = ref('')
const customModelInput = ref('')
const modelSearchQuery = ref('')

const fetchedKeyModels = ref<string[]>([])
const loadingModels = ref(false)
const modelsFallback = ref(false)

// Chat state
const protocolChoice = ref<PlaygroundProtocolChoice>('auto')
const streamEnabled = ref(true)
const systemPrompt = ref('')
const userPrompt = ref('')
const temperature = ref(0.7)
const topP = ref(1.0)
const maxTokens = ref(2048)

const chatMessages = ref<ChatMessage[]>([])
const pendingAttachments = ref<ChatAttachment[]>([])
const status = ref<RunStatus>('idle')
const errorMessage = ref('')
const visionFileInput = ref<HTMLInputElement | null>(null)
const threadScrollEl = ref<HTMLElement | null>(null)

// Image generation state
const imagePrompt = ref('')
const imageSize = ref<ImageSizeOption>('1024x1024')
const imageQuality = ref<ImageQualityOption>('auto')
const imageCount = ref(1)
const imageViaChat = ref(false)
const imageGenerating = ref(false)
const imageErrorMessage = ref('')
const generatedImages = ref<GeneratedImageItem[]>([])

// Controllers & timers
let activeController: AbortController | null = null
let modelsAbortController: AbortController | null = null
let plazaAbortController: AbortController | null = null
let modelsFetchSeq = 0

const telemetry = reactive({
  ttftMs: null as number | null,
  tps: null as number | null,
  inputTokens: 0,
  outputTokens: 0,
  hasUsage: false,
})

const streaming = computed(() => status.value === 'streaming')
const isBusy = computed(() => streaming.value || imageGenerating.value)
const activeKeys = computed(() => apiKeys.value.filter(item => item.status === 'active'))
const selectedKey = computed<ApiKey | null>(() =>
  activeKeys.value.find(item => item.id === selectedKeyId.value) ?? null,
)

const lastAssistantIndex = computed(() => {
  for (let i = chatMessages.value.length - 1; i >= 0; i--) {
    if (chatMessages.value[i].role === 'assistant') return i
  }
  return -1
})

// Trial credit banner (preserved intact)
const showTrialCreditBanner = computed(() => {
  const statusData = trialCreditStatus.value
  if (!statusData?.enabled || !(statusData.remaining_claimable > 0)) return false
  const balance = authStore?.user?.balance
  if (typeof balance !== 'number') return false
  return balance <= 0
})

function formatTrialProviders(raw: string[] | string | undefined): string {
  const list = Array.isArray(raw)
    ? raw
    : typeof raw === 'string'
      ? raw.split(',')
      : []
  const names = list
    .map(item => item.trim().toLowerCase())
    .filter(Boolean)
    .map(item => (item === 'google' ? 'Google' : item === 'github' ? 'GitHub' : item))
  const unique = [...new Set(names)]
  if (unique.length === 0) return ''
  if (unique.length === 1) return unique[0]
  return unique.join(' / ')
}

const trialBannerHeadline = computed(() => {
  const statusData = trialCreditStatus.value
  if (!statusData) return ''
  const amount = statusData.remaining_claimable.toFixed(2)
  const providers = formatTrialProviders(statusData.oauth_providers)
  if (!statusData.oauth_bind_claimed && statusData.oauth_bind_amount > 0 && providers) {
    return copy.value.trialBannerTitleTemplate
      .replace('{amount}', amount)
      .replace('{providers}', providers)
  }
  return copy.value.trialBannerGenericTemplate.replace('{amount}', amount)
})

const trialAllowedGroupsLabel = computed(() => {
  const groups = trialCreditStatus.value?.allowed_groups || []
  return groups
    .map(item => item.name?.trim())
    .filter((name): name is string => Boolean(name))
    .join(', ')
})

const remainingTrialCredit = computed(() => {
  const raw = trialCreditStatus.value?.remaining_trial_balance ?? 0
  if (!Number.isFinite(raw) || raw <= 0) return 0
  const balance = authStore?.user?.balance
  if (typeof balance === 'number' && Number.isFinite(balance)) {
    if (balance <= 0) return 0
    return Math.min(raw, balance)
  }
  return raw
})

const showPlaygroundTrialGroupNotice = computed(
  () => remainingTrialCredit.value > 0 && trialAllowedGroupsLabel.value.length > 0,
)

const selectedKeyOutsideTrialGroups = computed(() => {
  if (!showPlaygroundTrialGroupNotice.value) return false
  const key = selectedKey.value
  if (!key) return false
  const allowedIds = new Set(trialCreditStatus.value?.allowed_group_ids ?? [])
  if (allowedIds.size === 0) return false
  if (key.is_aggregate && key.aggregate_group_ids?.length) {
    return !key.aggregate_group_ids.some(gid => allowedIds.has(gid))
  }
  return key.group_id == null || !allowedIds.has(key.group_id)
})

const playgroundTrialGroupNoticeText = computed(() => {
  const template = selectedKeyOutsideTrialGroups.value
    ? copy.value.trialActiveGroupMismatchTemplate
    : copy.value.trialActiveGroupInfoTemplate
  return template
    .replace('{amount}', remainingTrialCredit.value.toFixed(2))
    .replace('{groups}', trialAllowedGroupsLabel.value)
})

function formatPricePerM(perToken: number | null): string | null {
  if (perToken == null || !Number.isFinite(perToken)) return null
  return `$${(perToken * 1_000_000).toFixed(2)}`
}

// Build pricing lookup maps from Model Plaza (key-scoped first, then global fallback)
const plazaCatalog = computed(() => {
  const key = selectedKey.value
  const allowedGroupIds = new Set<number>()
  if (key?.is_aggregate && key.aggregate_group_ids?.length) {
    for (const gid of key.aggregate_group_ids) allowedGroupIds.add(gid)
  } else if (key?.group_id != null) {
    allowedGroupIds.add(key.group_id)
  }

  const buildMap = (groups: ModelPlazaGroup[]): Map<string, PlazaPricingLookup> => {
    const map = new Map<string, PlazaPricingLookup>()
    for (const group of groups) {
      for (const model of group.models) {
        const billingMode = model.pricing?.billing_mode || BILLING_MODE_TOKEN
        if (billingMode !== BILLING_MODE_TOKEN && billingMode !== BILLING_MODE_IMAGE) continue

        const rate = modelRate(model, group)
        const prices = catalogPrices(model, group)
        const savings = computeSavingsPercent(prices.base.input, prices.input)
          ?? computeSavingsPercent(prices.base.output, prices.output)

        const baseIn = formatPricePerM(prices.base.input)
        const baseOut = formatPricePerM(prices.base.output)
        const effIn = formatPricePerM(prices.input)
        const effOut = formatPricePerM(prices.output)

        let priceLine = ''
        if (baseIn && baseOut && effIn && effOut) {
          priceLine = savings != null
            ? `${baseIn}/${baseOut} → ${effIn}/${effOut} per 1M`
            : `${effIn}/${effOut} per 1M`
        } else if (billingMode === BILLING_MODE_IMAGE && model.pricing?.per_request_price != null) {
          priceLine = `$${(model.pricing.per_request_price * rate).toFixed(4)} / img`
        }

        const lookupKey = model.name.trim().toLowerCase()
        const existing = map.get(lookupKey)
        if (existing && existing.rate <= rate) continue

        map.set(lookupKey, {
          name: model.name,
          platform: model.platform,
          billingMode,
          groupId: group.id,
          groupName: group.name,
          rate: Math.round(rate * 100) / 100,
          baseInput: prices.base.input,
          baseOutput: prices.base.output,
          effectiveInput: prices.input,
          effectiveOutput: prices.output,
          savingsPercent: savings,
          priceLine,
        })
      }
    }
    return map
  }

  const scopedGroups = allowedGroupIds.size > 0
    ? plazaGroups.value.filter(group => allowedGroupIds.has(group.id))
    : plazaGroups.value

  const scopedMap = buildMap(scopedGroups.length > 0 ? scopedGroups : plazaGroups.value)
  const globalMap = buildMap(plazaGroups.value)
  return { scopedMap, globalMap }
})

function buildModelEntry(id: string, source: 'key' | 'plaza', lookup?: PlazaPricingLookup): PlaygroundModelEntry {
  const billingMode = lookup?.billingMode || BILLING_MODE_TOKEN
  const isImage = isLikelyImageModel(id, billingMode)
  const imgTag = isImage ? `[${studioCopy.value.imageModelBadge}] ` : ''
  const saveTag = lookup?.savingsPercent != null
    ? ` (${formatTemplatePercent(copy.value.saveBadgeTemplate, lookup.savingsPercent)})`
    : ''

  return {
    id,
    displayName: id,
    source,
    platform: lookup?.platform || selectedKey.value?.group?.platform || 'openai',
    isImageModel: isImage,
    billingMode,
    groupId: lookup?.groupId ?? selectedKey.value?.group_id ?? null,
    groupName: lookup?.groupName || selectedKey.value?.group?.name || '',
    rate: lookup?.rate ?? null,
    baseInput: lookup?.baseInput ?? null,
    baseOutput: lookup?.baseOutput ?? null,
    effectiveInput: lookup?.effectiveInput ?? null,
    effectiveOutput: lookup?.effectiveOutput ?? null,
    savingsPercent: lookup?.savingsPercent ?? null,
    priceLine: lookup?.priceLine || '',
    optionLabel: `${imgTag}${id}${saveTag}`,
  }
}

const availableModels = computed<PlaygroundModelEntry[]>(() => {
  const { scopedMap, globalMap } = plazaCatalog.value

  if (fetchedKeyModels.value.length > 0) {
    const entries = fetchedKeyModels.value.map((id) => {
      const lookup = scopedMap.get(id.toLowerCase()) ?? globalMap.get(id.toLowerCase())
      return buildModelEntry(id, 'key', lookup)
    })
    return entries.sort((a, b) => a.id.localeCompare(b.id))
  }

  // Fallback to Model Plaza catalog
  const entries = [...scopedMap.values()].map(item => buildModelEntry(item.name, 'plaza', item))
  return entries.sort((a, b) => a.id.localeCompare(b.id))
})

const filteredModels = computed<PlaygroundModelEntry[]>(() => {
  const query = modelSearchQuery.value.trim().toLowerCase()
  if (!query) return availableModels.value
  return availableModels.value.filter(item =>
    item.id.toLowerCase().includes(query)
    || item.groupName.toLowerCase().includes(query)
    || (item.isImageModel && studioCopy.value.imageModelBadge.toLowerCase().includes(query)),
  )
})

const selectedModelEntry = computed<PlaygroundModelEntry | null>(() => {
  const custom = customModelInput.value.trim()
  if (custom) {
    const matched = availableModels.value.find(item => item.id.toLowerCase() === custom.toLowerCase())
    if (matched) return matched
    const { scopedMap, globalMap } = plazaCatalog.value
    const lookup = scopedMap.get(custom.toLowerCase()) ?? globalMap.get(custom.toLowerCase())
    return buildModelEntry(custom, 'plaza', lookup)
  }
  return availableModels.value.find(item => item.id === selectedModelId.value) ?? null
})

const effectiveModelId = computed(() =>
  customModelInput.value.trim() || selectedModelId.value || availableModels.value[0]?.id || '',
)

const selectedModelSavingsPercent = computed(() =>
  selectedModelEntry.value?.savingsPercent ?? null,
)

const effectiveProtocol = computed<ResolvedProtocol>(() =>
  resolveEffectiveProtocol(
    protocolChoice.value,
    effectiveModelId.value,
    selectedKey.value?.group?.platform,
  ),
)

const hasTelemetryTokens = computed(() =>
  telemetry.hasUsage || telemetry.inputTokens > 0 || telemetry.outputTokens > 0,
)

const estimatedCosts = computed(() => {
  if (!hasTelemetryTokens.value) return null
  const offer = selectedModelEntry.value
  if (!offer || offer.baseInput == null || offer.baseOutput == null) return null
  const official = telemetry.inputTokens * offer.baseInput + telemetry.outputTokens * offer.baseOutput
  const actual = telemetry.inputTokens * (offer.effectiveInput ?? offer.baseInput)
    + telemetry.outputTokens * (offer.effectiveOutput ?? offer.baseOutput)
  const saved = Math.max(0, official - actual)
  const savedPercent = official > 0 ? Math.round((saved / official) * 1000) / 10 : 0
  return { official, actual, saved, savedPercent }
})

const statusLabel = computed(() => {
  switch (status.value) {
    case 'streaming': return copy.value.streamingBadge
    case 'completed': return copy.value.completedBadge
    case 'stopped': return copy.value.stoppedBadge
    case 'error': return copy.value.errorBadge
    default: return ''
  }
})

const statusBadgeClass = computed(() => {
  switch (status.value) {
    case 'streaming': return 'bg-blue-500/15 text-blue-700 dark:text-blue-300'
    case 'completed': return 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
    case 'stopped': return 'bg-amber-500/15 text-amber-700 dark:text-amber-300'
    case 'error': return 'bg-red-500/15 text-red-700 dark:text-red-300'
    default: return ''
  }
})

const publicGatewayRoot = computed(() => {
  const configured = sanitizeUrl(appStore.cachedPublicSettings?.api_base_url || appStore.apiBaseUrl || '')
  const fallback = typeof window !== 'undefined' ? window.location.origin : 'https://your-gateway.example'
  return normalizeGatewayRoot(configured || fallback)
})

const codeSnippets = computed(() =>
  buildPlaygroundSnippets({
    mode: mode.value,
    gatewayRoot: publicGatewayRoot.value,
    apiKey: selectedKey.value?.key || 'YOUR_API_KEY',
    model: effectiveModelId.value || 'MODEL_ID',
    protocol: effectiveProtocol.value,
    systemPrompt: systemPrompt.value,
    messages: chatMessages.value,
    draftPrompt: userPrompt.value,
    stream: streamEnabled.value,
    temperature: temperature.value,
    maxTokens: maxTokens.value,
    topP: topP.value,
    imagePrompt: imagePrompt.value,
    imageSize: imageSize.value,
    imageQuality: imageQuality.value,
    imageCount: imageCount.value,
    imageViaChat: imageViaChat.value,
  }),
)

function pickDefaultModelForMode(models: PlaygroundModelEntry[], targetMode: PlaygroundMode): string {
  if (!models.length) return ''
  if (targetMode === 'image') {
    const imgModel = models.find(item => item.isImageModel)
    return imgModel ? imgModel.id : models[0].id
  }
  const chatModel = models.find(item => !item.isImageModel)
  return chatModel ? chatModel.id : models[0].id
}

function switchMode(target: PlaygroundMode) {
  if (mode.value === target) return
  mode.value = target
  if (!customModelInput.value.trim() && availableModels.value.length > 0) {
    const current = availableModels.value.find(item => item.id === selectedModelId.value)
    if (target === 'image' && (!current || !current.isImageModel)) {
      const matched = availableModels.value.find(item => item.isImageModel)
      if (matched) selectedModelId.value = matched.id
    } else if (target === 'chat' && current?.isImageModel) {
      const matched = availableModels.value.find(item => !item.isImageModel)
      if (matched) selectedModelId.value = matched.id
    }
  }
}

async function fetchModelsForKey(key: ApiKey | null) {
  if (modelsAbortController) {
    modelsAbortController.abort()
    modelsAbortController = null
  }
  const seq = ++modelsFetchSeq
  if (!key) {
    fetchedKeyModels.value = []
    modelsFallback.value = false
    loadingModels.value = false
    return
  }

  const controller = new AbortController()
  modelsAbortController = controller
  loadingModels.value = true
  modelsFallback.value = false

  try {
    const response = await fetch(buildGatewayUrl('/v1/models'), {
      method: 'GET',
      headers: {
        Authorization: `Bearer ${key.key}`,
      },
      signal: controller.signal,
    })

    if (!response.ok) {
      throw new Error(`HTTP ${response.status}`)
    }

    const payload = await response.json() as { data?: Array<{ id?: string }> } | Array<{ id?: string }>
    if (seq !== modelsFetchSeq) return

    const list = Array.isArray(payload) ? payload : Array.isArray(payload?.data) ? payload.data : []
    const uniqueIds = [...new Set(
      list
        .map(item => (typeof item?.id === 'string' ? item.id.trim() : ''))
        .filter(Boolean),
    )]

    if (uniqueIds.length > 0) {
      fetchedKeyModels.value = uniqueIds
      modelsFallback.value = false
    } else {
      fetchedKeyModels.value = []
      modelsFallback.value = true
    }
  } catch {
    if (controller.signal.aborted || seq !== modelsFetchSeq) return
    fetchedKeyModels.value = []
    modelsFallback.value = true
  } finally {
    if (seq === modelsFetchSeq) {
      loadingModels.value = false
      if (modelsAbortController === controller) {
        modelsAbortController = null
      }
    }
  }
}

function refreshSelectedKeyModels() {
  void fetchModelsForKey(selectedKey.value)
}

watch(selectedKey, (key) => {
  void fetchModelsForKey(key)
})

watch(availableModels, (models) => {
  if (!models.length) {
    selectedModelId.value = ''
    return
  }
  if (!models.some(item => item.id === selectedModelId.value)) {
    selectedModelId.value = pickDefaultModelForMode(models, mode.value)
  }
}, { immediate: true })

watch(filteredModels, (models) => {
  if (!models.length) return
  if (!models.some(item => item.id === selectedModelId.value)) {
    selectedModelId.value = models[0].id
  }
})

function resetTelemetry() {
  telemetry.ttftMs = null
  telemetry.tps = null
  telemetry.inputTokens = 0
  telemetry.outputTokens = 0
  telemetry.hasUsage = false
}

function handleStop() {
  if (activeController) {
    activeController.abort()
    activeController = null
    if (status.value === 'streaming') {
      status.value = 'stopped'
      const lastMsg = chatMessages.value.at(-1)
      if (lastMsg?.role === 'assistant' && lastMsg.status === 'streaming') {
        lastMsg.status = 'stopped'
      }
    }
    imageGenerating.value = false
  }
}

function clearChat() {
  handleStop()
  chatMessages.value = []
  pendingAttachments.value = []
  errorMessage.value = ''
  status.value = 'idle'
  resetTelemetry()
}

function clearImageGallery() {
  generatedImages.value = []
  imageErrorMessage.value = ''
}

function removeGeneratedImage(id: string) {
  generatedImages.value = generatedImages.value.filter(item => item.id !== id)
}

function handleClearCurrentMode() {
  if (mode.value === 'chat') {
    clearChat()
  } else {
    clearImageGallery()
  }
}

async function scrollThreadToBottom() {
  await nextTick()
  const el = threadScrollEl.value
  if (el) {
    el.scrollTop = el.scrollHeight
  }
}

async function handleVisionFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  const files = Array.from(input.files ?? [])
  input.value = ''
  if (!files.length) return

  errorMessage.value = ''
  for (const file of files) {
    try {
      const attachment = await readImageAttachment(file)
      pendingAttachments.value.push(attachment)
    } catch (err) {
      const code = err instanceof Error ? err.message : ''
      if (code === 'UNSUPPORTED_MIME') {
        errorMessage.value = studioCopy.value.visionUnsupportedError
      } else if (code === 'FILE_TOO_LARGE') {
        errorMessage.value = studioCopy.value.visionTooLargeError
      } else {
        errorMessage.value = studioCopy.value.visionReadError
      }
    }
  }
}

function removePendingAttachment(id: string) {
  pendingAttachments.value = pendingAttachments.value.filter(item => item.id !== id)
}

function handleComposerKeydown(event: KeyboardEvent) {
  if (event.key === 'Enter' && !event.shiftKey && !event.isComposing) {
    event.preventDefault()
    if (!streaming.value && activeKeys.value.length > 0) {
      void handleSendChat()
    }
  }
}

function buildOpenAIHistoryMessages(history: ChatMessage[]): Array<{ role: string; content: unknown }> {
  const result: Array<{ role: string; content: unknown }> = []
  if (systemPrompt.value.trim()) {
    result.push({ role: 'system', content: systemPrompt.value.trim() })
  }
  for (const msg of history) {
    if (msg.role === 'user') {
      if (msg.attachments.length > 0) {
        const blocks: Array<Record<string, unknown>> = []
        if (msg.content.trim()) {
          blocks.push({ type: 'text', text: msg.content })
        }
        for (const att of msg.attachments) {
          if (isSafeImageSrc(att.dataUrl)) {
            blocks.push({ type: 'image_url', image_url: { url: att.dataUrl } })
          }
        }
        result.push({ role: 'user', content: blocks })
      } else {
        result.push({ role: 'user', content: msg.content })
      }
    } else if (msg.content) {
      result.push({ role: 'assistant', content: msg.content })
    }
  }
  return result
}

function buildAnthropicHistoryMessages(history: ChatMessage[]): Array<{ role: 'user' | 'assistant'; content: unknown }> {
  const result: Array<{ role: 'user' | 'assistant'; content: unknown }> = []
  for (const msg of history) {
    if (msg.role === 'user') {
      if (msg.attachments.length > 0) {
        const blocks: Array<Record<string, unknown>> = []
        for (const att of msg.attachments) {
          blocks.push({
            type: 'image',
            source: {
              type: 'base64',
              media_type: att.mimeType,
              data: att.base64,
            },
          })
        }
        if (msg.content.trim()) {
          blocks.push({ type: 'text', text: msg.content })
        }
        result.push({ role: 'user', content: blocks })
      } else {
        result.push({ role: 'user', content: msg.content })
      }
    } else if (msg.content) {
      result.push({ role: 'assistant', content: msg.content })
    }
  }
  return result
}

function appendInlineImagesDeduplicated(target: ChatMessage, candidates: string[]) {
  const existing = new Set(target.inlineImages)
  for (const src of candidates) {
    if (!isSafeImageSrc(src)) continue
    // Avoid duplicating images already rendered inline via markdown ![...](src)
    if (target.content.includes(`](${src})`)) continue
    if (!existing.has(src)) {
      existing.add(src)
      target.inlineImages.push(src)
    }
  }
}

function processSsePayload(
  dataStr: string,
  currentProtocol: ResolvedProtocol,
  requestStartMs: number,
  assistantMsg: ChatMessage,
  state: { firstTokenMs: number | null; gotServerUsage: boolean },
) {
  if (!dataStr || dataStr === '[DONE]') return
  let parsed: Record<string, unknown>
  try {
    parsed = JSON.parse(dataStr) as Record<string, unknown>
  } catch {
    return
  }

  let deltaText = ''
  let deltaReasoning = ''

  if (currentProtocol === 'openai') {
    const choices = parsed.choices as Array<{
      delta?: {
        content?: string | Array<Record<string, unknown>>
        reasoning_content?: string
        reasoning?: string
        images?: unknown[]
      }
    }> | undefined
    const delta = choices?.[0]?.delta

    if (typeof delta?.content === 'string') {
      deltaText = delta.content
    } else if (Array.isArray(delta?.content)) {
      for (const part of delta.content) {
        if (typeof part.text === 'string') deltaText += part.text
      }
      appendInlineImagesDeduplicated(assistantMsg, extractSafeImagesFromUnknown(delta.content))
    }

    if (typeof delta?.reasoning_content === 'string') {
      deltaReasoning = delta.reasoning_content
    } else if (typeof delta?.reasoning === 'string') {
      deltaReasoning = delta.reasoning
    }

    if (Array.isArray(delta?.images)) {
      appendInlineImagesDeduplicated(assistantMsg, extractSafeImagesFromUnknown(delta.images))
    }

    const usage = parsed.usage as { prompt_tokens?: number; completion_tokens?: number } | undefined
    if (usage) {
      if (typeof usage.prompt_tokens === 'number') {
        telemetry.inputTokens = usage.prompt_tokens
        state.gotServerUsage = true
        telemetry.hasUsage = true
      }
      if (typeof usage.completion_tokens === 'number') {
        telemetry.outputTokens = usage.completion_tokens
        state.gotServerUsage = true
        telemetry.hasUsage = true
      }
    }
  } else {
    const type = typeof parsed.type === 'string' ? parsed.type : ''
    if (type === 'message_start') {
      const msg = parsed.message as { usage?: { input_tokens?: number; output_tokens?: number } } | undefined
      if (typeof msg?.usage?.input_tokens === 'number') {
        telemetry.inputTokens = msg.usage.input_tokens
        state.gotServerUsage = true
        telemetry.hasUsage = true
      }
      if (typeof msg?.usage?.output_tokens === 'number') {
        telemetry.outputTokens = msg.usage.output_tokens
        telemetry.hasUsage = true
      }
    } else if (type === 'content_block_delta') {
      const delta = parsed.delta as { type?: string; text?: string; thinking?: string } | undefined
      if (typeof delta?.text === 'string') deltaText = delta.text
      if (typeof delta?.thinking === 'string') deltaReasoning = delta.thinking
    } else if (type === 'message_delta') {
      const usage = parsed.usage as { output_tokens?: number } | undefined
      if (typeof usage?.output_tokens === 'number') {
        telemetry.outputTokens = usage.output_tokens
        state.gotServerUsage = true
        telemetry.hasUsage = true
      }
    } else if (type === 'error') {
      const errObj = parsed.error as { message?: string } | undefined
      if (errObj?.message) {
        assistantMsg.error = errObj.message
      }
    }
  }

  if (deltaReasoning) {
    const now = performance.now()
    if (state.firstTokenMs == null) {
      state.firstTokenMs = now
      telemetry.ttftMs = Math.max(0, now - requestStartMs)
    }
    assistantMsg.reasoning += deltaReasoning
  }

  if (deltaText) {
    const now = performance.now()
    if (state.firstTokenMs == null) {
      state.firstTokenMs = now
      telemetry.ttftMs = Math.max(0, now - requestStartMs)
    }
    assistantMsg.content += deltaText
    if (!state.gotServerUsage) {
      telemetry.outputTokens = estimateTokens(`${assistantMsg.reasoning}${assistantMsg.content}`)
    }
    const elapsedSec = Math.max(0.05, (now - state.firstTokenMs) / 1000)
    telemetry.tps = telemetry.outputTokens / elapsedSec
  }
}

async function runChatTurn(historyForRequest: ChatMessage[]) {
  errorMessage.value = ''
  const key = selectedKey.value
  if (!key) {
    errorMessage.value = copy.value.missingKeyError
    return
  }
  const model = effectiveModelId.value
  if (!model) {
    errorMessage.value = copy.value.missingModelError
    return
  }

  handleStop()
  resetTelemetry()

  const promptEstimateSource = [
    systemPrompt.value,
    ...historyForRequest.map(item => item.content),
  ].join('\n')
  telemetry.inputTokens = estimateTokens(promptEstimateSource)
  status.value = 'streaming'

  const assistantMsg = reactive<ChatMessage>({
    id: `msg-assistant-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`,
    role: 'assistant',
    content: '',
    reasoning: '',
    attachments: [],
    inlineImages: [],
    model,
    status: 'streaming',
    createdAt: Date.now(),
  })
  chatMessages.value.push(assistantMsg)
  await scrollThreadToBottom()

  const controller = new AbortController()
  activeController = controller
  const currentProtocol = effectiveProtocol.value
  const useStream = streamEnabled.value
  const requestStartMs = performance.now()
  const streamState = { firstTokenMs: null as number | null, gotServerUsage: false }

  try {
    const endpoint = currentProtocol === 'anthropic'
      ? buildGatewayUrl('/v1/messages')
      : buildGatewayUrl('/v1/chat/completions')

    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
    }
    let body: Record<string, unknown>

    if (currentProtocol === 'anthropic') {
      headers['x-api-key'] = key.key
      headers['anthropic-version'] = '2023-06-01'
      body = {
        model,
        max_tokens: Math.max(16, Math.round(maxTokens.value || 2048)),
        stream: useStream,
        temperature: temperature.value,
        top_p: topP.value,
        messages: buildAnthropicHistoryMessages(historyForRequest),
      }
      if (systemPrompt.value.trim()) {
        body.system = systemPrompt.value.trim()
      }
    } else {
      headers.Authorization = `Bearer ${key.key}`
      body = {
        model,
        messages: buildOpenAIHistoryMessages(historyForRequest),
        stream: useStream,
        temperature: temperature.value,
        top_p: topP.value,
        max_tokens: Math.max(16, Math.round(maxTokens.value || 2048)),
      }
      if (useStream) {
        body.stream_options = { include_usage: true }
      }
    }

    const response = await fetch(endpoint, {
      method: 'POST',
      headers,
      body: JSON.stringify(body),
      signal: controller.signal,
    })

    if (!response.ok) {
      let detail = `HTTP ${response.status}`
      try {
        const text = await response.text()
        if (text) {
          const parsedErr = JSON.parse(text) as { error?: { message?: string }; message?: string }
          detail = parsedErr.error?.message || parsedErr.message || text.slice(0, 240)
        }
      } catch {
        // Keep HTTP status fallback
      }
      throw new Error(detail)
    }

    const contentType = (response.headers.get('content-type') || '').toLowerCase()
    const shouldReadSse = useStream && (contentType.includes('text/event-stream') || !contentType.includes('application/json'))

    if (!shouldReadSse || !response.body) {
      const rawText = await response.text()
      const now = performance.now()
      telemetry.ttftMs = Math.max(0, now - requestStartMs)
      try {
        const parsedJson = JSON.parse(rawText) as Record<string, unknown>
        if (currentProtocol === 'anthropic') {
          const blocks = Array.isArray(parsedJson.content) ? parsedJson.content as Array<Record<string, unknown>> : []
          for (const block of blocks) {
            if (block.type === 'text' && typeof block.text === 'string') {
              assistantMsg.content += block.text
            } else if (block.type === 'thinking' && typeof block.thinking === 'string') {
              assistantMsg.reasoning += block.thinking
            }
          }
          const usage = parsedJson.usage as { input_tokens?: number; output_tokens?: number } | undefined
          if (typeof usage?.input_tokens === 'number') {
            telemetry.inputTokens = usage.input_tokens
            telemetry.hasUsage = true
          }
          if (typeof usage?.output_tokens === 'number') {
            telemetry.outputTokens = usage.output_tokens
            telemetry.hasUsage = true
          }
        } else {
          const choices = parsedJson.choices as Array<{
            message?: {
              content?: string | Array<Record<string, unknown>>
              reasoning_content?: string
              reasoning?: string
              images?: unknown[]
            }
          }> | undefined
          const msg = choices?.[0]?.message
          if (typeof msg?.content === 'string') {
            assistantMsg.content = msg.content
          } else if (Array.isArray(msg?.content)) {
            assistantMsg.content = msg.content
              .map(part => (typeof part.text === 'string' ? part.text : ''))
              .join('')
          }
          if (typeof msg?.reasoning_content === 'string') {
            assistantMsg.reasoning = msg.reasoning_content
          } else if (typeof msg?.reasoning === 'string') {
            assistantMsg.reasoning = msg.reasoning
          }
          appendInlineImagesDeduplicated(assistantMsg, extractSafeImagesFromUnknown(parsedJson))
          const usage = parsedJson.usage as { prompt_tokens?: number; completion_tokens?: number } | undefined
          if (typeof usage?.prompt_tokens === 'number') {
            telemetry.inputTokens = usage.prompt_tokens
            telemetry.hasUsage = true
          }
          if (typeof usage?.completion_tokens === 'number') {
            telemetry.outputTokens = usage.completion_tokens
            telemetry.hasUsage = true
          }
        }
        if (!telemetry.hasUsage) {
          telemetry.outputTokens = estimateTokens(`${assistantMsg.reasoning}${assistantMsg.content}`)
        }
      } catch {
        assistantMsg.content = rawText
        telemetry.outputTokens = estimateTokens(rawText)
      }

      const elapsedSec = Math.max(0.05, (now - requestStartMs) / 1000)
      if (telemetry.outputTokens > 0) {
        telemetry.tps = telemetry.outputTokens / elapsedSec
      }
      assistantMsg.status = 'completed'
      assistantMsg.metrics = {
        ttftMs: telemetry.ttftMs,
        tps: telemetry.tps,
        inputTokens: telemetry.inputTokens,
        outputTokens: telemetry.outputTokens,
      }
      status.value = 'completed'
      await scrollThreadToBottom()
      return
    }

    const reader = response.body.getReader()
    const decoder = new TextDecoder()
    let buffer = ''

    while (true) {
      const { value, done } = await reader.read()
      if (done) break
      buffer += decoder.decode(value, { stream: true })

      const lines = buffer.split(/\r?\n/)
      buffer = lines.pop() ?? ''

      for (const rawLine of lines) {
        const line = rawLine.trim()
        if (!line.startsWith('data:')) continue
        processSsePayload(line.slice(5).trim(), currentProtocol, requestStartMs, assistantMsg, streamState)
      }
      await scrollThreadToBottom()
    }

    if (buffer.trim().startsWith('data:')) {
      processSsePayload(buffer.trim().slice(5).trim(), currentProtocol, requestStartMs, assistantMsg, streamState)
    }

    // Extract any standalone base64 image data URIs not already wrapped in markdown
    const bareImages = extractSafeImagesFromText(assistantMsg.content).filter(
      src => src.startsWith('data:image/') && !assistantMsg.content.includes(`](${src})`),
    )
    appendInlineImagesDeduplicated(assistantMsg, bareImages)

    if (streamState.firstTokenMs != null && telemetry.outputTokens > 0) {
      const elapsedSec = Math.max(0.05, (performance.now() - streamState.firstTokenMs) / 1000)
      telemetry.tps = telemetry.outputTokens / elapsedSec
    }

    if (status.value === 'streaming') {
      status.value = assistantMsg.error ? 'error' : 'completed'
      assistantMsg.status = assistantMsg.error ? 'error' : 'completed'
      assistantMsg.metrics = {
        ttftMs: telemetry.ttftMs,
        tps: telemetry.tps,
        inputTokens: telemetry.inputTokens,
        outputTokens: telemetry.outputTokens,
      }
    }
    await scrollThreadToBottom()
  } catch (error) {
    if (controller.signal.aborted) {
      if (status.value === 'streaming') {
        status.value = 'stopped'
      }
      assistantMsg.status = 'stopped'
      return
    }
    const msg = error instanceof Error ? error.message : 'Request failed'
    status.value = 'error'
    errorMessage.value = msg
    assistantMsg.status = 'error'
    assistantMsg.error = msg
  } finally {
    if (activeController === controller) {
      activeController = null
    }
  }
}

async function handleSendChat() {
  errorMessage.value = ''
  if (!selectedKey.value) {
    errorMessage.value = copy.value.missingKeyError
    return
  }
  if (!effectiveModelId.value) {
    errorMessage.value = copy.value.missingModelError
    return
  }
  const text = userPrompt.value.trim()
  if (!text && pendingAttachments.value.length === 0) {
    errorMessage.value = copy.value.missingPromptError
    return
  }

  const userMsg: ChatMessage = {
    id: `msg-user-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`,
    role: 'user',
    content: text,
    reasoning: '',
    attachments: [...pendingAttachments.value],
    inlineImages: [],
    createdAt: Date.now(),
  }

  chatMessages.value.push(userMsg)
  userPrompt.value = ''
  pendingAttachments.value = []

  const historySnapshot = [...chatMessages.value]
  await runChatTurn(historySnapshot)
}

async function handleRegenerate(messageId: string) {
  if (streaming.value) return
  const idx = chatMessages.value.findIndex(item => item.id === messageId)
  if (idx < 0) return
  // Remove the assistant message and anything after it, then rerun with remaining history
  const historyBefore = chatMessages.value.slice(0, idx)
  if (historyBefore.length === 0) return
  chatMessages.value = historyBefore
  await runChatTurn([...historyBefore])
}

function handleDeleteMessage(messageId: string) {
  if (streaming.value) return
  chatMessages.value = chatMessages.value.filter(item => item.id !== messageId)
}

async function handleGenerateImage() {
  imageErrorMessage.value = ''
  const key = selectedKey.value
  if (!key) {
    imageErrorMessage.value = copy.value.missingKeyError
    return
  }
  const model = effectiveModelId.value
  if (!model) {
    imageErrorMessage.value = copy.value.missingModelError
    return
  }
  const prompt = imagePrompt.value.trim()
  if (!prompt) {
    imageErrorMessage.value = copy.value.missingPromptError
    return
  }

  handleStop()
  imageGenerating.value = true
  const controller = new AbortController()
  activeController = controller
  const startMs = performance.now()

  try {
    const endpoint = imageViaChat.value
      ? buildGatewayUrl('/v1/chat/completions')
      : buildGatewayUrl('/v1/images/generations')

    const body: Record<string, unknown> = imageViaChat.value
      ? {
          model,
          stream: false,
          messages: [{ role: 'user', content: prompt }],
        }
      : {
          model,
          prompt,
          n: Math.min(4, Math.max(1, Math.round(imageCount.value || 1))),
          ...(imageSize.value !== 'auto' ? { size: imageSize.value } : {}),
          ...(imageQuality.value !== 'auto' ? { quality: imageQuality.value } : {}),
        }

    const response = await fetch(endpoint, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${key.key}`,
      },
      body: JSON.stringify(body),
      signal: controller.signal,
    })

    if (!response.ok) {
      let detail = `HTTP ${response.status}`
      try {
        const text = await response.text()
        if (text) {
          const parsedErr = JSON.parse(text) as { error?: { message?: string }; message?: string }
          detail = parsedErr.error?.message || parsedErr.message || text.slice(0, 240)
        }
      } catch {
        // Keep HTTP status fallback
      }
      throw new Error(detail)
    }

    const payload = await response.json() as Record<string, unknown>
    const elapsedMs = Math.max(1, performance.now() - startMs)
    const createdItems: GeneratedImageItem[] = []

    if (!imageViaChat.value && Array.isArray(payload.data)) {
      for (const entry of payload.data as Array<{ b64_json?: string; url?: string; revised_prompt?: string }>) {
        let src: string | null = null
        if (typeof entry?.b64_json === 'string' && entry.b64_json.trim()) {
          src = normalizeBase64ImageToDataUrl(entry.b64_json)
        } else if (typeof entry?.url === 'string' && isSafeImageSrc(entry.url)) {
          src = entry.url.trim()
        }
        if (src) {
          createdItems.push({
            id: `img-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
            src,
            prompt,
            revisedPrompt: typeof entry?.revised_prompt === 'string' ? entry.revised_prompt : undefined,
            model,
            size: imageSize.value,
            quality: imageQuality.value,
            elapsedMs,
            createdAt: Date.now(),
            viaChat: false,
          })
        }
      }
    }

    // Fallback or Chat-to-Image extraction
    if (createdItems.length === 0) {
      const extracted = extractSafeImagesFromUnknown(payload)
      for (const src of extracted) {
        createdItems.push({
          id: `img-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
          src,
          prompt,
          model,
          size: imageViaChat.value ? 'auto' : imageSize.value,
          quality: imageViaChat.value ? 'auto' : imageQuality.value,
          elapsedMs,
          createdAt: Date.now(),
          viaChat: imageViaChat.value,
        })
      }
    }

    if (createdItems.length === 0) {
      imageErrorMessage.value = studioCopy.value.noImagesReturnedError
      return
    }

    generatedImages.value = [...createdItems, ...generatedImages.value]
  } catch (error) {
    if (controller.signal.aborted) return
    imageErrorMessage.value = error instanceof Error ? error.message : 'Image generation failed'
  } finally {
    imageGenerating.value = false
    if (activeController === controller) {
      activeController = null
    }
  }
}

function handleGlobalKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && chatLightboxSrc.value) {
    chatLightboxSrc.value = null
  }
}

onMounted(async () => {
  window.addEventListener('keydown', handleGlobalKeydown)
  loadingInit.value = true
  try {
    plazaAbortController?.abort()
    const plazaController = new AbortController()
    plazaAbortController = plazaController
    const plazaPromise = publicCache
      ? publicCache.getModelPlaza({
          locale: i18n.locale.value,
          signal: plazaController.signal,
          onUpdate: (fresh) => {
            if (!plazaController.signal.aborted) {
              plazaGroups.value = fresh.groups ?? []
            }
          },
        })
      : getModelPlaza()
    const [keysResult, plazaResult, trialResult] = await Promise.allSettled([
      keysAPI.list(1, 100),
      plazaPromise,
      apiClient.get<TrialCreditStatus>('/user/trial-credit-status'),
    ])
    if (plazaController.signal.aborted) return
    if (plazaResult.status === 'fulfilled') {
      plazaGroups.value = plazaResult.value.groups ?? []
    }
    if (trialResult.status === 'fulfilled' && trialResult.value?.data) {
      trialCreditStatus.value = trialResult.value.data
    }
    if (keysResult.status === 'fulfilled') {
      apiKeys.value = keysResult.value.items ?? []
      const firstActive = apiKeys.value.find(item => item.status === 'active')
      if (firstActive) {
        selectedKeyId.value = firstActive.id
      }
    }
  } finally {
    loadingInit.value = false
  }
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleGlobalKeydown)
  handleStop()
  if (modelsAbortController) {
    modelsAbortController.abort()
    modelsAbortController = null
  }
  if (plazaAbortController) {
    plazaAbortController.abort()
    plazaAbortController = null
  }
})
</script>

<template>
  <div class="quickstart-page min-h-screen flex flex-col">
    <PublicSiteHeader />

    <main class="mx-auto w-full max-w-[1248px] flex-1 px-4 py-8 sm:px-6 lg:px-9 lg:py-12">
      <!-- Above-the-Fold Developer Launchpad: Base URL + Create Key + Runnable First Request -->
      <section class="quickstart-hero">
        <div class="grid gap-6 lg:grid-cols-12 lg:items-start">
          <!-- Left: Title, Base URL & Immediate Actions -->
          <div class="min-w-0 space-y-5 lg:col-span-5">
            <div class="space-y-3">
              <ATag size="small" color="arcoblue">{{ t('publicPortal.quickstart.eyebrow') }}</ATag>
              <h1 class="text-2xl font-semibold tracking-tight text-[var(--app-text-primary)] sm:text-3xl lg:text-[2rem] lg:leading-[1.2]">
                {{ t('publicPortal.quickstart.title') }}
              </h1>
              <p class="text-sm leading-6 text-[var(--app-text-secondary)]">
                {{ t('publicPortal.quickstart.subtitle') }}
              </p>
            </div>

            <!-- Immediate Base URL Copy Box -->
            <div class="quickstart-base-box">
              <div class="flex items-center justify-between gap-2">
                <span class="text-xs font-semibold text-[var(--app-text-muted)]">
                  {{ t('publicPortal.quickstart.steps.stream.baseUrlLabel') }}
                </span>
                <AButton
                  type="text"
                  size="mini"
                  data-testid="quickstart-copy-base-url"
                  @click="copyBaseUrl"
                >
                  <template #icon>
                    <Check v-if="baseUrlCopied" class="size-3.5" aria-hidden="true" />
                    <Copy v-else class="size-3.5" aria-hidden="true" />
                  </template>
                  {{
                    baseUrlCopied
                      ? t('publicPortal.quickstart.baseUrlCopied')
                      : t('publicPortal.quickstart.copyBaseUrl')
                  }}
                </AButton>
              </div>
              <code class="mt-1.5 block break-all font-mono text-xs font-medium text-[var(--app-text-primary)] sm:text-[13px]">
                {{ gatewayV1Url }}
              </code>
            </div>

            <!-- Immediate Primary Actions -->
            <div class="flex flex-wrap items-center gap-2.5">
              <RouterLink :to="protectedTarget('/keys')" class="qs-btn qs-btn-primary">
                <KeyRound class="size-4" aria-hidden="true" />
                <span>{{ t('publicPortal.quickstart.steps.apiKey.actionKeys') }}</span>
              </RouterLink>
              <RouterLink :to="primaryStartTarget" class="qs-btn qs-btn-outline">
                <span>{{ primaryStartLabel }}</span>
                <ArrowRight class="size-4" aria-hidden="true" />
              </RouterLink>
              <RouterLink
                v-if="showModelsPublic"
                :to="localizedPublicPath('/model-plaza', locale)"
                class="qs-btn qs-btn-ghost"
              >
                <span>{{ t('publicPortal.quickstart.secondaryCtaModels') }}</span>
              </RouterLink>
              <RouterLink
                :to="localizedPublicPath('/docs', locale)"
                class="qs-btn qs-btn-ghost"
              >
                <span>{{ t('publicPortal.quickstart.secondaryCtaDocs') }}</span>
                <ArrowUpRight class="size-3.5" aria-hidden="true" />
              </RouterLink>
            </div>
          </div>

          <!-- Right: Live Copyable First Streaming Request Console -->
          <div id="quickstart-console" class="quickstart-console min-w-0 lg:col-span-7">
            <div class="quickstart-console-bar">
              <div class="flex min-w-0 flex-wrap items-center gap-1.5" role="tablist" :aria-label="t('publicPortal.quickstart.firstRequestTitle')">
                <button
                  type="button"
                  role="tab"
                  data-testid="quickstart-tab-openai"
                  :aria-selected="streamProtocol === 'openai'"
                  class="console-tab"
                  :class="{ 'is-active': streamProtocol === 'openai' }"
                  @click="streamProtocol = 'openai'"
                >
                  {{ t('publicPortal.quickstart.steps.stream.openaiTab') }}
                </button>
                <button
                  type="button"
                  role="tab"
                  data-testid="quickstart-tab-anthropic"
                  :aria-selected="streamProtocol === 'anthropic'"
                  class="console-tab"
                  :class="{ 'is-active': streamProtocol === 'anthropic' }"
                  @click="streamProtocol = 'anthropic'"
                >
                  {{ t('publicPortal.quickstart.steps.stream.anthropicTab') }}
                </button>
              </div>

              <button
                type="button"
                class="console-copy-btn"
                data-testid="quickstart-copy-stream"
                @click="copySnippet"
              >
                <Check v-if="copied" class="size-3.5" aria-hidden="true" />
                <Copy v-else class="size-3.5" aria-hidden="true" />
                <span>
                  {{
                    copied
                      ? t('publicPortal.quickstart.steps.stream.copied')
                      : t('publicPortal.quickstart.steps.stream.copySnippet')
                  }}
                </span>
              </button>
            </div>

            <div class="quickstart-code-scroll">
              <pre class="quickstart-code"><code>{{ activeStreamSnippet }}</code></pre>
            </div>

            <div class="quickstart-console-footer">
              <Terminal class="mt-0.5 size-3.5 shrink-0 text-slate-400" aria-hidden="true" />
              <p class="min-w-0 text-xs leading-5 text-slate-300">
                {{ t('publicPortal.quickstart.placeholdersHint') }}
              </p>
            </div>
          </div>
        </div>
      </section>

      <!-- Mainstream AI Coding Tool 1-Click Setup Guides -->
      <section
        id="coding-tools"
        data-testid="quickstart-tool-guides"
        class="quickstart-tools mt-6 lg:mt-8"
      >
        <div class="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
          <div class="min-w-0 space-y-1.5">
            <ATag size="small" color="green">{{ growthCopy.codingTools.sectionEyebrow }}</ATag>
            <h2 class="text-lg font-semibold tracking-tight text-[var(--app-text-primary)] sm:text-xl">
              {{ growthCopy.codingTools.sectionTitle }}
            </h2>
            <p class="text-sm leading-6 text-[var(--app-text-secondary)]">
              {{ growthCopy.codingTools.sectionSubtitle }}
            </p>
          </div>
          <div class="w-full sm:w-72 shrink-0">
            <label
              for="quickstart-preview-key"
              class="block text-xs font-medium text-[var(--app-text-muted)]"
            >
              {{ growthCopy.codingTools.apiKeyPreviewLabel }}
            </label>
            <input
              id="quickstart-preview-key"
              v-model="previewApiKey"
              type="text"
              autocomplete="off"
              spellcheck="false"
              data-testid="quickstart-preview-key-input"
              :placeholder="growthCopy.codingTools.apiKeyPreviewPlaceholder"
              class="qs-preview-input mt-1"
            />
            <p class="mt-1 text-[11px] text-[var(--app-text-muted)]">
              {{ growthCopy.codingTools.apiKeyPreviewNote }}
            </p>
          </div>
        </div>

        <div
          class="qs-tool-tabs mt-5"
          role="tablist"
          :aria-label="growthCopy.codingTools.sectionTitle"
        >
          <button
            v-for="tab in codingToolTabs"
            :key="tab.id"
            type="button"
            role="tab"
            :data-testid="`quickstart-tool-tab-${tab.id}`"
            :aria-selected="activeCodingTool === tab.id"
            class="qs-tool-tab"
            :class="{ 'is-active': activeCodingTool === tab.id }"
            @click="activeCodingTool = tab.id"
          >
            {{ tab.label }}
          </button>
        </div>

        <div class="mt-4 flex flex-wrap items-center justify-between gap-3">
          <p class="text-xs leading-5 text-[var(--app-text-secondary)] sm:text-sm">
            {{ activeCodingToolDescription }}
          </p>
          <div
            v-if="activeCodingTool === 'sdk'"
            class="inline-flex rounded-lg border border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)] p-0.5"
            role="tablist"
            aria-label="SDK language"
          >
            <button
              type="button"
              role="tab"
              data-testid="quickstart-sdk-lang-python"
              :aria-selected="sdkLang === 'python'"
              class="qs-sdk-pill"
              :class="{ 'is-active': sdkLang === 'python' }"
              @click="sdkLang = 'python'"
            >
              {{ growthCopy.codingTools.sdkPythonTab }}
            </button>
            <button
              type="button"
              role="tab"
              data-testid="quickstart-sdk-lang-node"
              :aria-selected="sdkLang === 'node'"
              class="qs-sdk-pill"
              :class="{ 'is-active': sdkLang === 'node' }"
              @click="sdkLang = 'node'"
            >
              {{ growthCopy.codingTools.sdkNodeTab }}
            </button>
          </div>
        </div>

        <div class="mt-4 grid gap-4" :class="activeCodingToolBlocks.length > 1 ? 'lg:grid-cols-2' : 'grid-cols-1'">
          <div
            v-for="block in activeCodingToolBlocks"
            :key="block.id"
            :data-testid="`quickstart-tool-block-${block.id}`"
            class="quickstart-console min-w-0"
          >
            <div class="quickstart-console-bar">
              <span class="min-w-0 truncate font-mono text-xs text-slate-300">{{ block.label }}</span>
              <button
                type="button"
                class="console-copy-btn"
                :data-testid="`quickstart-tool-copy-${block.id}`"
                @click="copyToolBlock(block.id, block.content)"
              >
                <Check v-if="copiedToolBlockId === block.id" class="size-3.5" aria-hidden="true" />
                <Copy v-else class="size-3.5" aria-hidden="true" />
                <span>
                  {{
                    copiedToolBlockId === block.id
                      ? growthCopy.codingTools.copiedButton
                      : growthCopy.codingTools.copyButton
                  }}
                </span>
              </button>
            </div>
            <div class="quickstart-code-scroll">
              <pre class="quickstart-code"><code>{{ block.content }}</code></pre>
            </div>
            <div v-if="block.hint" class="quickstart-console-footer">
              <Terminal class="mt-0.5 size-3.5 shrink-0 text-slate-400" aria-hidden="true" />
              <p class="min-w-0 text-xs leading-5 text-slate-300">{{ block.hint }}</p>
            </div>
          </div>
        </div>

        <!-- Crawlable Summary Cards for All 6 Supported AI Coding Tools & SDKs -->
        <div
          data-testid="quickstart-tool-overview"
          class="mt-5 grid gap-3 sm:grid-cols-2 lg:grid-cols-3"
        >
          <article
            v-for="guide in codingToolGuides"
            :key="guide.id"
            :id="`guide-${guide.id}`"
            :data-testid="`quickstart-tool-card-${guide.id}`"
            class="qs-tool-card"
            :class="{ 'is-active': activeCodingTool === guide.id }"
          >
            <div class="flex items-start justify-between gap-2">
              <h3 class="text-sm font-semibold text-[var(--app-text-primary)]">
                <a
                  :href="`#guide-${guide.id}`"
                  class="hover:text-[rgb(var(--primary-6))]"
                  @click.prevent="selectCodingTool(guide.id)"
                >
                  {{ guide.label }}
                </a>
              </h3>
              <button
                type="button"
                class="qs-tool-card-trigger"
                :aria-label="guide.label"
                :aria-pressed="activeCodingTool === guide.id"
                @click="selectCodingTool(guide.id)"
              >
                <ArrowUpRight class="size-3.5" aria-hidden="true" />
              </button>
            </div>
            <p class="mt-1.5 text-xs leading-5 text-[var(--app-text-secondary)]">
              {{ guide.description }}
            </p>
            <p class="mt-2 text-[11px] leading-4 text-[var(--app-text-muted)]">
              {{ guide.hint }}
            </p>
          </article>
        </div>
      </section>

      <!-- Mobile/Tablet Step Anchor Strip -->
      <nav
        class="mt-6 flex gap-2 overflow-x-auto pb-1 lg:hidden"
        :aria-label="t('publicPortal.quickstart.stepsOutlineTitle')"
      >
        <a
          v-for="item in stepAnchors"
          :key="item.id"
          :href="`#${item.id}`"
          class="qs-mobile-pill"
          @click.prevent="jumpToStep(item.id)"
        >
          <span class="qs-step-num-sm">{{ item.step }}</span>
          <span>{{ item.shortLabel }}</span>
        </a>
      </nav>

      <!-- 6-Step Guided Workflow: Sticky Left Step Rail + Unified Timeline Panel -->
      <div class="mt-6 grid gap-8 lg:mt-10 lg:grid-cols-[230px_minmax(0,1fr)]">
        <aside class="hidden lg:block" :aria-label="t('publicPortal.quickstart.stepsOutlineTitle')">
          <div class="sticky top-20 space-y-2">
            <p class="px-2.5 text-xs font-semibold uppercase tracking-wider text-[var(--app-text-muted)]">
              {{ t('publicPortal.quickstart.stepsOutlineTitle') }}
            </p>
            <nav class="space-y-1">
              <a
                v-for="item in stepAnchors"
                :key="item.id"
                :href="`#${item.id}`"
                class="qs-rail-link"
                :class="{ 'is-active': activeStepId === item.id }"
                @click.prevent="jumpToStep(item.id)"
              >
                <span class="qs-step-num-sm">{{ item.step }}</span>
                <span class="truncate">{{ item.shortLabel }}</span>
              </a>
            </nav>
          </div>
        </aside>

        <ol class="quickstart-timeline" data-testid="quickstart-steps">
          <!-- Step 1: Pricing & Model Directory -->
          <li id="step-pricing" data-testid="quickstart-step-pricing" class="qs-step-item">
            <div class="qs-step-marker" aria-hidden="true">1</div>
            <div class="min-w-0 flex-1 space-y-3">
              <div class="flex flex-wrap items-center gap-2">
                <h2 class="text-base font-semibold text-[var(--app-text-primary)]">
                  {{ t('publicPortal.quickstart.steps.pricing.title') }}
                </h2>
              </div>
              <p class="text-sm leading-6 text-[var(--app-text-secondary)]">
                {{ t('publicPortal.quickstart.steps.pricing.description') }}
              </p>
              <p v-if="modelPlazaEnabled && !showModelsPublic" class="text-xs text-[var(--app-text-muted)]">
                {{ t('publicPortal.quickstart.steps.pricing.noteProtected') }}
              </p>
              <div class="flex flex-wrap items-center gap-2 pt-0.5">
                <RouterLink v-if="modelPlazaEnabled" :to="modelsTarget" class="qs-btn qs-btn-outline qs-btn-sm">
                  <Layers3 class="size-3.5" aria-hidden="true" />
                  <span>
                    {{
                      showModelsPublic
                        ? t('publicPortal.quickstart.steps.pricing.actionModels')
                        : t('publicPortal.quickstart.steps.pricing.actionLoginModels')
                    }}
                  </span>
                </RouterLink>
                <RouterLink :to="localizedPublicPath('/docs', locale)" class="qs-btn qs-btn-ghost qs-btn-sm">
                  <BookOpen class="size-3.5" aria-hidden="true" />
                  <span>{{ t('publicPortal.quickstart.steps.pricing.actionDocs') }}</span>
                </RouterLink>
              </div>
            </div>
          </li>

          <!-- Step 2: Register / Sign In -->
          <li id="step-account" data-testid="quickstart-step-account" class="qs-step-item">
            <div class="qs-step-marker" aria-hidden="true">2</div>
            <div class="min-w-0 flex-1 space-y-3">
              <div class="flex flex-wrap items-center gap-2">
                <h2 class="text-base font-semibold text-[var(--app-text-primary)]">
                  {{ t('publicPortal.quickstart.steps.account.title') }}
                </h2>
                <ATag v-if="!registrationEnabled && !isAuthenticated" size="small" color="gold">
                  {{ t('publicPortal.quickstart.registrationDisabledBadge') }}
                </ATag>
              </div>
              <p class="text-sm leading-6 text-[var(--app-text-secondary)]">
                {{ t('publicPortal.quickstart.steps.account.description') }}
              </p>
              <p v-if="!registrationEnabled && !isAuthenticated" class="text-xs text-[var(--app-text-muted)]">
                {{ t('publicPortal.quickstart.steps.account.registrationClosedNote') }}
              </p>
              <div class="flex flex-wrap items-center gap-2 pt-0.5">
                <RouterLink v-if="isAuthenticated" :to="dashboardPath" class="qs-btn qs-btn-outline qs-btn-sm">
                  <span>{{ t('publicPortal.quickstart.steps.account.actionConsole') }}</span>
                </RouterLink>
                <template v-else>
                  <RouterLink v-if="registrationEnabled" to="/register" class="qs-btn qs-btn-primary qs-btn-sm">
                    <UserPlus class="size-3.5" aria-hidden="true" />
                    <span>{{ t('publicPortal.quickstart.steps.account.actionRegister') }}</span>
                  </RouterLink>
                  <RouterLink
                    :to="{ path: '/login', query: { redirect: '/dashboard' } }"
                    class="qs-btn qs-btn-sm"
                    :class="registrationEnabled ? 'qs-btn-outline' : 'qs-btn-primary'"
                  >
                    <LogIn class="size-3.5" aria-hidden="true" />
                    <span>{{ t('publicPortal.quickstart.steps.account.actionLogin') }}</span>
                  </RouterLink>
                </template>
                <RouterLink :to="localizedPublicPath('/terms', locale)" class="qs-btn qs-btn-ghost qs-btn-sm">
                  <FileText class="size-3.5" aria-hidden="true" />
                  <span>{{ t('publicPortal.quickstart.steps.account.actionTerms') }}</span>
                </RouterLink>
              </div>
              <div v-if="agreementDocuments.length > 0" class="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs">
                <RouterLink
                  v-for="doc in agreementDocuments"
                  :key="doc.id"
                  :to="`/legal/${encodeURIComponent(doc.id)}`"
                  class="text-[rgb(var(--primary-6))] underline-offset-4 hover:underline"
                >
                  {{ doc.title }}
                </RouterLink>
              </div>
            </div>
          </li>

          <!-- Step 3: Payment or Redeem -->
          <li id="step-payment" data-testid="quickstart-step-payment" class="qs-step-item">
            <div class="qs-step-marker" aria-hidden="true">3</div>
            <div class="min-w-0 flex-1 space-y-3">
              <div class="flex flex-wrap items-center gap-2">
                <h2 class="text-base font-semibold text-[var(--app-text-primary)]">
                  {{ t('publicPortal.quickstart.steps.payment.title') }}
                </h2>
                <ATag v-if="!paymentEnabled" size="small" color="gold">
                  {{ t('publicPortal.quickstart.paymentDisabledBadge') }}
                </ATag>
              </div>
              <p class="text-sm leading-6 text-[var(--app-text-secondary)]">
                {{ t('publicPortal.quickstart.steps.payment.description') }}
              </p>
              <p v-if="!paymentEnabled" class="text-xs text-[var(--app-text-muted)]">
                {{ t('publicPortal.quickstart.steps.payment.noteRedeemOnly') }}
              </p>
              <div class="flex flex-wrap items-center gap-2 pt-0.5">
                <RouterLink v-if="paymentEnabled" :to="protectedTarget('/purchase')" class="qs-btn qs-btn-outline qs-btn-sm">
                  <CreditCard class="size-3.5" aria-hidden="true" />
                  <span>{{ t('publicPortal.quickstart.steps.payment.actionPayment') }}</span>
                </RouterLink>
                <RouterLink v-if="paymentEnabled" :to="protectedTarget('/orders')" class="qs-btn qs-btn-ghost qs-btn-sm">
                  <span>{{ t('publicPortal.quickstart.steps.payment.actionOrders') }}</span>
                </RouterLink>
                <RouterLink
                  :to="protectedTarget('/redeem')"
                  class="qs-btn qs-btn-sm"
                  :class="paymentEnabled ? 'qs-btn-ghost' : 'qs-btn-outline'"
                >
                  <span>{{ t('publicPortal.quickstart.steps.payment.actionRedeem') }}</span>
                </RouterLink>
              </div>
            </div>
          </li>

          <!-- Step 4: Create API Key -->
          <li id="step-key" data-testid="quickstart-step-key" class="qs-step-item">
            <div class="qs-step-marker" aria-hidden="true">4</div>
            <div class="min-w-0 flex-1 space-y-3">
              <h2 class="text-base font-semibold text-[var(--app-text-primary)]">
                {{ t('publicPortal.quickstart.steps.apiKey.title') }}
              </h2>
              <p class="text-sm leading-6 text-[var(--app-text-secondary)]">
                {{ t('publicPortal.quickstart.steps.apiKey.description') }}
              </p>
              <p class="text-xs leading-5 text-[var(--app-text-muted)]">
                {{ t('publicPortal.quickstart.steps.apiKey.tip') }}
              </p>
              <div class="flex flex-wrap items-center gap-2 pt-0.5">
                <RouterLink :to="protectedTarget('/keys')" class="qs-btn qs-btn-outline qs-btn-sm">
                  <KeyRound class="size-3.5" aria-hidden="true" />
                  <span>{{ t('publicPortal.quickstart.steps.apiKey.actionKeys') }}</span>
                </RouterLink>
              </div>
            </div>
          </li>

          <!-- Step 5: Send First Streaming Request -->
          <li id="step-stream" data-testid="quickstart-step-stream" class="qs-step-item">
            <div class="qs-step-marker" aria-hidden="true">5</div>
            <div class="min-w-0 flex-1 space-y-3">
              <h2 class="text-base font-semibold text-[var(--app-text-primary)]">
                {{ t('publicPortal.quickstart.steps.stream.title') }}
              </h2>
              <p class="text-sm leading-6 text-[var(--app-text-secondary)]">
                {{ t('publicPortal.quickstart.steps.stream.description') }}
              </p>
              <div class="rounded-lg border border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)] px-3.5 py-2.5 font-mono text-xs text-[var(--app-text-secondary)] break-all">
                {{
                  t('publicPortal.quickstart.endpointsSummary', {
                    openai: `${gatewayV1Url}/chat/completions`,
                    anthropic: `${gatewayV1Url}/messages`,
                  })
                }}
              </div>
              <div class="flex flex-wrap items-center gap-2 pt-0.5">
                <button type="button" class="qs-btn qs-btn-outline qs-btn-sm" @click="jumpToStep('quickstart-console')">
                  <Terminal class="size-3.5" aria-hidden="true" />
                  <span>{{ t('publicPortal.quickstart.jumpToSnippet') }}</span>
                </button>
                <button type="button" class="qs-btn qs-btn-ghost qs-btn-sm" @click="copySnippet">
                  <Check v-if="copied" class="size-3.5" aria-hidden="true" />
                  <Copy v-else class="size-3.5" aria-hidden="true" />
                  <span>
                    {{
                      copied
                        ? t('publicPortal.quickstart.steps.stream.copied')
                        : t('publicPortal.quickstart.steps.stream.copySnippet')
                    }}
                  </span>
                </button>
              </div>
            </div>
          </li>

          <!-- Step 6: Verify Usage & Request ID -->
          <li id="step-usage" data-testid="quickstart-step-usage" class="qs-step-item">
            <div class="qs-step-marker" aria-hidden="true">6</div>
            <div class="min-w-0 flex-1 space-y-3">
              <h2 class="text-base font-semibold text-[var(--app-text-primary)]">
                {{ t('publicPortal.quickstart.steps.usage.title') }}
              </h2>
              <p class="text-sm leading-6 text-[var(--app-text-secondary)]">
                {{ t('publicPortal.quickstart.steps.usage.description') }}
              </p>
              <p class="rounded-lg border border-[var(--app-border-subtle)] bg-[var(--app-surface-subtle)] px-3.5 py-2.5 text-xs leading-5 text-[var(--app-text-secondary)]">
                {{ t('publicPortal.quickstart.steps.usage.requestIdNote') }}
              </p>
              <div class="flex flex-wrap items-center gap-2 pt-0.5">
                <RouterLink :to="protectedTarget('/usage')" class="qs-btn qs-btn-outline qs-btn-sm">
                  <BarChart3 class="size-3.5" aria-hidden="true" />
                  <span>{{ t('publicPortal.quickstart.steps.usage.actionUsage') }}</span>
                </RouterLink>
                <RouterLink to="/key-usage" class="qs-btn qs-btn-ghost qs-btn-sm">
                  <span>{{ t('publicPortal.quickstart.steps.usage.actionKeyUsage') }}</span>
                </RouterLink>
                <RouterLink :to="localizedPublicPath('/support', locale)" class="qs-btn qs-btn-ghost qs-btn-sm">
                  <LifeBuoy class="size-3.5" aria-hidden="true" />
                  <span>{{ t('publicPortal.quickstart.steps.usage.actionSupport') }}</span>
                </RouterLink>
              </div>
            </div>
          </li>
        </ol>
      </div>

      <!-- Setup Guides & Related Resources Footer Bar -->
      <section class="mt-10 border-t border-[var(--app-border-subtle)] pt-8">
        <div class="flex flex-wrap items-baseline justify-between gap-2">
          <h2 class="text-base font-semibold text-[var(--app-text-primary)]">
            {{ t('publicPortal.quickstart.resourcesTitle') }}
          </h2>
          <p class="text-xs text-[var(--app-text-muted)]">
            {{ t('publicPortal.quickstart.resourcesSubtitle') }}
          </p>
        </div>

        <div data-testid="quickstart-guides-crosslinks" class="mt-4 grid gap-3 sm:grid-cols-3">
          <RouterLink
            to="/blog/reduce-claude-code-api-cost-guide"
            data-testid="quickstart-link-claude-code-guide"
            class="qs-resource-link"
          >
            <span class="flex min-w-0 items-center gap-2.5 text-sm font-medium">
              <FileText class="size-4 shrink-0 text-[rgb(var(--primary-6))]" aria-hidden="true" />
              <span class="break-words">{{ t('publicPortal.quickstart.guides.claudeCodeCost') }}</span>
            </span>
            <ArrowUpRight class="size-4 shrink-0 text-[var(--app-text-muted)]" aria-hidden="true" />
          </RouterLink>

          <RouterLink
            to="/blog/cursor-cline-codex-cli-unified-api-setup"
            data-testid="quickstart-link-coding-tools-guide"
            class="qs-resource-link"
          >
            <span class="flex min-w-0 items-center gap-2.5 text-sm font-medium">
              <Terminal class="size-4 shrink-0 text-[rgb(var(--primary-6))]" aria-hidden="true" />
              <span class="break-words">{{ t('publicPortal.quickstart.guides.unifiedCodingSetup') }}</span>
            </span>
            <ArrowUpRight class="size-4 shrink-0 text-[var(--app-text-muted)]" aria-hidden="true" />
          </RouterLink>

          <RouterLink
            :to="localizedPublicPath('/docs', locale)"
            data-testid="quickstart-link-docs-index"
            class="qs-resource-link"
          >
            <span class="flex min-w-0 items-center gap-2.5 text-sm font-medium">
              <BookOpen class="size-4 shrink-0 text-[rgb(var(--primary-6))]" aria-hidden="true" />
              <span class="break-words">{{ t('publicPortal.quickstart.guides.docsDirectory') }}</span>
            </span>
            <ArrowUpRight class="size-4 shrink-0 text-[var(--app-text-muted)]" aria-hidden="true" />
          </RouterLink>
        </div>

        <div class="mt-3 grid gap-3 sm:grid-cols-3">
          <RouterLink :to="localizedPublicPath('/status', locale)" class="qs-resource-link">
            <span class="flex items-center gap-2.5 text-sm font-medium">
              <Activity class="size-4 text-[rgb(var(--primary-6))]" aria-hidden="true" />
              {{ t('publicPortal.nav.serviceStatus') }}
            </span>
            <ArrowUpRight class="size-4 text-[var(--app-text-muted)]" aria-hidden="true" />
          </RouterLink>

          <RouterLink :to="localizedPublicPath('/support', locale)" class="qs-resource-link">
            <span class="flex items-center gap-2.5 text-sm font-medium">
              <LifeBuoy class="size-4 text-[rgb(var(--primary-6))]" aria-hidden="true" />
              {{ t('publicPortal.nav.support') }}
            </span>
            <ArrowUpRight class="size-4 text-[var(--app-text-muted)]" aria-hidden="true" />
          </RouterLink>

          <RouterLink :to="localizedPublicPath('/terms', locale)" class="qs-resource-link">
            <span class="flex items-center gap-2.5 text-sm font-medium">
              <FileText class="size-4 text-[rgb(var(--primary-6))]" aria-hidden="true" />
              {{ t('publicPortal.nav.terms') }}
            </span>
            <ArrowUpRight class="size-4 text-[var(--app-text-muted)]" aria-hidden="true" />
          </RouterLink>
        </div>
      </section>
    </main>

    <PublicSiteFooter />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AButton from '@arco-design/web-vue/es/button'
import ATag from '@arco-design/web-vue/es/tag'
import '@arco-design/web-vue/es/tag/style/css.js'
import {
  Activity,
  ArrowRight,
  ArrowUpRight,
  BarChart3,
  BookOpen,
  Check,
  Copy,
  CreditCard,
  FileText,
  KeyRound,
  Layers3,
  LifeBuoy,
  LogIn,
  Terminal,
  UserPlus,
} from '@lucide/vue'
import PublicSiteHeader from '@/components/public/PublicSiteHeader.vue'
import PublicSiteFooter from '@/components/public/PublicSiteFooter.vue'
import { useClipboard } from '@/composables/useClipboard'
import { isLocaleCode, localizedPublicPath } from '@/i18n/localeConfig'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { indexablePublicQuery, writePageHead } from '@/utils/publicSeo'
import {
  buildQuickstartToolBlocks,
  getGrowthCopy,
  type CodingToolTabId,
} from '@/features/overseas/growthCopy'

const { t, locale } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const authStore = useAuthStore()
const { copied, copyToClipboard } = useClipboard()
const { copied: baseUrlCopied, copyToClipboard: copyBaseUrlText } = useClipboard()

const streamProtocol = ref<'openai' | 'anthropic'>('openai')
const activeStepId = ref('step-pricing')
const activeCodingTool = ref<CodingToolTabId>('claude-code')
const sdkLang = ref<'python' | 'node'>('python')
const previewApiKey = ref('')
const copiedToolBlockId = ref<string | null>(null)
let copiedToolReset: ReturnType<typeof setTimeout> | undefined

const growthCopy = computed(() => getGrowthCopy(locale))

const codingToolGuides = computed<Array<{ id: CodingToolTabId; label: string; description: string; hint: string }>>(() => {
  const { tabs, descriptions, hints } = growthCopy.value.codingTools
  return [
    { id: 'claude-code', label: tabs.claudeCode, description: descriptions.claudeCode, hint: hints.claudeCode },
    { id: 'codex-cli', label: tabs.codexCli, description: descriptions.codexCli, hint: hints.codexCli },
    { id: 'cursor', label: tabs.cursor, description: descriptions.cursor, hint: hints.cursor },
    { id: 'cline-roo', label: tabs.clineRoo, description: descriptions.clineRoo, hint: hints.clineRoo },
    { id: 'opencode', label: tabs.opencode, description: descriptions.opencode, hint: hints.opencode },
    { id: 'sdk', label: tabs.sdk, description: descriptions.sdk, hint: hints.sdk },
  ]
})

const codingToolTabs = computed<Array<{ id: CodingToolTabId; label: string }>>(() =>
  codingToolGuides.value.map(({ id, label }) => ({ id, label }))
)

function selectCodingTool(id: CodingToolTabId) {
  activeCodingTool.value = id
  document.getElementById('coding-tools')?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

const activeCodingToolDescription = computed(() => {
  const descriptions = growthCopy.value.codingTools.descriptions
  switch (activeCodingTool.value) {
    case 'claude-code': return descriptions.claudeCode
    case 'codex-cli': return descriptions.codexCli
    case 'cursor': return descriptions.cursor
    case 'cline-roo': return descriptions.clineRoo
    case 'opencode': return descriptions.opencode
    case 'sdk':
    default:
      return descriptions.sdk
  }
})

const activeCodingToolBlocks = computed(() =>
  buildQuickstartToolBlocks(
    activeCodingTool.value,
    gatewayRoot.value,
    previewApiKey.value || 'YOUR_API_KEY',
    { sdkLang: sdkLang.value, locale: locale.value, siteName: siteName.value },
  )
)

async function copyToolBlock(id: string, content: string) {
  if (!await copyToClipboard(content)) return
  if (copiedToolReset) clearTimeout(copiedToolReset)
  copiedToolBlockId.value = id
  copiedToolReset = setTimeout(() => {
    copiedToolBlockId.value = null
  }, 2000)
}

const settings = computed(() => appStore.cachedPublicSettings)
const siteName = computed(() => settings.value?.site_name || appStore.siteName || 'Sub2API')
const isAuthenticated = computed(() => authStore.isAuthenticated)
const dashboardPath = computed(() => (authStore.isAdmin ? '/admin/dashboard' : '/dashboard'))
const registrationEnabled = computed(() => settings.value?.registration_enabled === true)
const paymentEnabled = computed(() => settings.value?.payment_enabled === true)
const modelPlazaEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza))
const showModelsPublic = computed(
  () => modelPlazaEnabled.value && (isAuthenticated.value || settings.value?.model_plaza_require_auth !== true)
)
const agreementDocuments = computed(() =>
  (settings.value?.login_agreement_documents ?? []).filter(doc => doc.content_md?.trim())
)

/** Preserve configured api_base_url while normalizing any trailing slashes or duplicate /v1 suffix. */
const gatewayRoot = computed(() => {
  const configured = settings.value?.api_base_url?.trim()
  const raw = configured || (typeof window !== 'undefined' ? window.location.origin : 'https://your-gateway.example')
  return raw.replace(/\/+$/, '').replace(/\/v1$/i, '')
})

const gatewayV1Url = computed(() => `${gatewayRoot.value}/v1`)

const primaryStartTarget = computed(() => {
  if (isAuthenticated.value) return dashboardPath.value
  return registrationEnabled.value ? '/register' : '/login'
})

const primaryStartLabel = computed(() => {
  if (isAuthenticated.value) return t('publicPortal.quickstart.primaryCtaAuthenticated')
  return registrationEnabled.value
    ? t('publicPortal.quickstart.primaryCtaRegister')
    : t('publicPortal.quickstart.primaryCtaLogin')
})

const modelsTarget = computed(() =>
  showModelsPublic.value
    ? localizedPublicPath('/model-plaza', locale.value)
    : { path: '/login', query: { redirect: '/model-plaza' } }
)

function protectedTarget(path: string) {
  return isAuthenticated.value ? path : { path: '/login', query: { redirect: path } }
}

const stepAnchors = computed(() => [
  { step: 1, id: 'step-pricing', shortLabel: t('publicPortal.quickstart.stepShort.pricing') },
  { step: 2, id: 'step-account', shortLabel: t('publicPortal.quickstart.stepShort.account') },
  { step: 3, id: 'step-payment', shortLabel: t('publicPortal.quickstart.stepShort.payment') },
  { step: 4, id: 'step-key', shortLabel: t('publicPortal.quickstart.stepShort.apiKey') },
  { step: 5, id: 'step-stream', shortLabel: t('publicPortal.quickstart.stepShort.stream') },
  { step: 6, id: 'step-usage', shortLabel: t('publicPortal.quickstart.stepShort.usage') },
])

const openaiStreamSnippet = computed(
  () => `curl -N -i "${gatewayV1Url.value}/chat/completions" \\
  -H "Authorization: Bearer YOUR_API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{
    "model": "MODEL_ID",
    "stream": true,
    "messages": [{"role": "user", "content": "Say hello in one sentence."}]
  }'`
)

const anthropicStreamSnippet = computed(
  () => `curl -N -i "${gatewayV1Url.value}/messages" \\
  -H "x-api-key: YOUR_API_KEY" \\
  -H "anthropic-version: 2023-06-01" \\
  -H "Content-Type: application/json" \\
  -d '{
    "model": "MODEL_ID",
    "max_tokens": 128,
    "stream": true,
    "messages": [{"role": "user", "content": "Say hello in one sentence."}]
  }'`
)

const activeStreamSnippet = computed(() =>
  streamProtocol.value === 'openai' ? openaiStreamSnippet.value : anthropicStreamSnippet.value
)

async function copySnippet() {
  await copyToClipboard(activeStreamSnippet.value)
}

async function copyBaseUrl() {
  await copyBaseUrlText(gatewayV1Url.value)
}

function jumpToStep(id: string) {
  activeStepId.value = id
  document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

watch(
  [locale, siteName, () => appStore.siteLogo, () => appStore.backendModeEnabled, () => route.fullPath],
  () => {
    const activeLocale = isLocaleCode(locale.value) ? locale.value : undefined
    const urlLocale = isLocaleCode(route.query.lang) ? route.query.lang : undefined
    writePageHead({
      title: `${t('seo.quickstart.title')} · ${siteName.value}`,
      description: t('seo.quickstart.description'),
      siteName: siteName.value,
      siteLogo: appStore.siteLogo,
      supportEmail: settings.value?.support_email,
      supportDiscordUrl: settings.value?.support_discord_url,
      path: '/quickstart',
      type: 'WebPage',
      locale: activeLocale,
      urlLocale,
      translated: true,
      noIndex: appStore.backendModeEnabled || !indexablePublicQuery(route.query),
    })
  },
  { immediate: true }
)

onMounted(() => {
  if (!appStore.publicSettingsLoaded) {
    void appStore.fetchPublicSettings()
  }
})
</script>

<style scoped>
.quickstart-page {
  background: var(--app-surface-canvas);
  color: var(--app-text-primary);
}
.quickstart-hero {
  border: 1px solid var(--app-border-subtle);
  border-radius: 16px;
  background: var(--app-surface-card);
  padding: 1.35rem;
  box-shadow: 0 2px 10px rgb(15 23 42 / 4%);
}
@media (min-width: 640px) {
  .quickstart-hero { padding: 1.75rem 2rem; }
}
.quickstart-base-box {
  border: 1px solid var(--app-border-subtle);
  border-radius: 10px;
  background: var(--app-surface-subtle);
  padding: .75rem .9rem;
}
.qs-btn {
  display: inline-flex;
  align-items: center;
  gap: .4rem;
  border: 1px solid transparent;
  border-radius: 8px;
  padding: .5rem .9rem;
  font-size: .8125rem;
  font-weight: 500;
  transition: border-color .15s, background-color .15s, color .15s;
}
.qs-btn-sm {
  padding: .38rem .72rem;
  font-size: .78rem;
}
.qs-btn-primary {
  border-color: rgb(var(--primary-6));
  background: rgb(var(--primary-6));
  color: #ffffff;
}
.qs-btn-primary:hover {
  border-color: rgb(var(--primary-7));
  background: rgb(var(--primary-7));
  color: #ffffff;
}
.qs-btn-outline {
  border-color: var(--app-border-subtle);
  background: var(--app-surface-card);
  color: var(--app-text-primary);
}
.qs-btn-outline:hover {
  border-color: rgb(var(--primary-6));
  color: rgb(var(--primary-6));
}
.qs-btn-ghost {
  color: var(--app-text-secondary);
}
.qs-btn-ghost:hover {
  background: var(--app-surface-subtle);
  color: var(--app-text-primary);
}

.quickstart-console {
  border: 1px solid #253147;
  border-radius: 12px;
  background: #0f1624;
  color: #e2e8f0;
  overflow: hidden;
  box-shadow: 0 8px 24px rgb(15 23 42 / 14%);
}
.quickstart-console-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: .5rem;
  border-bottom: 1px solid #1e293b;
  background: #141d2e;
  padding: .6rem .8rem;
}
.console-tab {
  border: 1px solid transparent;
  border-radius: 6px;
  padding: .3rem .65rem;
  font-size: .75rem;
  font-weight: 500;
  color: #94a3b8;
  transition: background-color .15s, color .15s;
}
.console-tab:hover { color: #f1f5f9; }
.console-tab.is-active {
  border-color: rgb(64 128 255 / 45%);
  background: rgb(22 93 255 / 22%);
  color: #ffffff;
  font-weight: 600;
}
.console-copy-btn {
  display: inline-flex;
  align-items: center;
  gap: .35rem;
  border: 1px solid #334155;
  border-radius: 6px;
  background: #1e293b;
  padding: .28rem .65rem;
  font-size: .75rem;
  font-weight: 500;
  color: #e2e8f0;
  transition: border-color .15s, background-color .15s;
}
.console-copy-btn:hover {
  border-color: #64748b;
  background: #334155;
}
.quickstart-code-scroll {
  max-width: 100%;
  overflow-x: auto;
  -webkit-overflow-scrolling: touch;
}
.quickstart-code {
  margin: 0;
  padding: 1rem 1.1rem;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: .78rem;
  line-height: 1.65;
  color: #e2e8f0;
  white-space: pre;
}
.quickstart-console-footer {
  display: flex;
  align-items: flex-start;
  gap: .5rem;
  border-top: 1px solid #1e293b;
  background: #131b2b;
  padding: .65rem .9rem;
}

.qs-mobile-pill {
  display: inline-flex;
  flex: none;
  align-items: center;
  gap: .4rem;
  border: 1px solid var(--app-border-subtle);
  border-radius: 999px;
  background: var(--app-surface-card);
  padding: .3rem .7rem;
  font-size: .75rem;
  font-weight: 500;
  color: var(--app-text-secondary);
  white-space: nowrap;
}
.qs-mobile-pill:hover {
  border-color: rgb(var(--primary-6));
  color: rgb(var(--primary-6));
}
.qs-rail-link {
  display: flex;
  align-items: center;
  gap: .6rem;
  border-radius: 8px;
  padding: .5rem .65rem;
  font-size: .8125rem;
  font-weight: 500;
  color: var(--app-text-secondary);
  transition: background-color .15s, color .15s;
}
.qs-rail-link:hover {
  background: var(--app-surface-card);
  color: var(--app-text-primary);
}
.qs-rail-link.is-active {
  background: var(--app-surface-card);
  color: rgb(var(--primary-6));
  font-weight: 600;
  box-shadow: inset 2.5px 0 0 rgb(var(--primary-6));
}
.qs-step-num-sm {
  display: inline-grid;
  place-items: center;
  width: 1.25rem;
  height: 1.25rem;
  flex: none;
  border-radius: 999px;
  background: var(--app-surface-subtle);
  border: 1px solid var(--app-border-subtle);
  font-size: .7rem;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.quickstart-timeline {
  border: 1px solid var(--app-border-subtle);
  border-radius: 16px;
  background: var(--app-surface-card);
  box-shadow: 0 1px 4px rgb(15 23 42 / 3%);
  overflow: hidden;
}
.qs-step-item {
  display: flex;
  align-items: flex-start;
  gap: 1rem;
  padding: 1.35rem 1.25rem;
  scroll-margin-top: 5rem;
}
@media (min-width: 640px) {
  .qs-step-item { padding: 1.5rem 1.75rem; }
}
.qs-step-item + .qs-step-item {
  border-top: 1px solid var(--app-border-subtle);
}
.qs-step-marker {
  display: inline-grid;
  place-items: center;
  width: 1.85rem;
  height: 1.85rem;
  flex: none;
  border-radius: 999px;
  border: 1px solid rgb(var(--primary-6) / 30%);
  background: rgb(var(--primary-6) / 10%);
  color: rgb(var(--primary-6));
  font-size: .8125rem;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

.qs-resource-link {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: .75rem;
  border: 1px solid var(--app-border-subtle);
  border-radius: 12px;
  background: var(--app-surface-card);
  padding: .9rem 1rem;
  color: var(--app-text-primary);
  transition: border-color .15s, box-shadow .15s;
}
.qs-resource-link:hover {
  border-color: rgb(var(--primary-6));
  box-shadow: 0 4px 12px rgb(15 23 42 / 5%);
}
.quickstart-tools {
  border: 1px solid var(--app-border-subtle);
  border-radius: 16px;
  background: var(--app-surface-card);
  padding: 1.35rem;
  box-shadow: 0 2px 10px rgb(15 23 42 / 4%);
}
@media (min-width: 640px) {
  .quickstart-tools { padding: 1.6rem 2rem; }
}
.qs-preview-input {
  width: 100%;
  border: 1px solid var(--app-border-subtle);
  border-radius: 8px;
  background: var(--app-surface-subtle);
  padding: .42rem .7rem;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: .78rem;
  color: var(--app-text-primary);
  outline: none;
  transition: border-color .15s;
}
.qs-preview-input:focus {
  border-color: rgb(var(--primary-6));
}
.qs-tool-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: .45rem;
  border-bottom: 1px solid var(--app-border-subtle);
  padding-bottom: .75rem;
}
.qs-tool-tab {
  border: 1px solid var(--app-border-subtle);
  border-radius: 999px;
  background: var(--app-surface-subtle);
  padding: .38rem .85rem;
  font-size: .78rem;
  font-weight: 500;
  color: var(--app-text-secondary);
  transition: border-color .15s, background-color .15s, color .15s;
}
.qs-tool-tab:hover {
  border-color: rgb(var(--primary-6) / 55%);
  color: var(--app-text-primary);
}
.qs-tool-tab.is-active {
  border-color: rgb(var(--primary-6));
  background: rgb(var(--primary-6) / 12%);
  color: rgb(var(--primary-6));
  font-weight: 600;
}
.qs-sdk-pill {
  border-radius: 6px;
  padding: .24rem .65rem;
  font-size: .72rem;
  font-weight: 500;
  color: var(--app-text-secondary);
  transition: background-color .15s, color .15s;
}
.qs-sdk-pill.is-active {
  background: var(--app-surface-card);
  color: var(--app-text-primary);
  font-weight: 600;
  box-shadow: 0 1px 2px rgb(15 23 42 / 8%);
}
.qs-tool-card {
  border: 1px solid var(--app-border-subtle);
  border-radius: 12px;
  background: var(--app-surface-subtle);
  padding: .9rem 1rem;
  transition: border-color .15s, background-color .15s, box-shadow .15s;
}
.qs-tool-card:hover {
  border-color: rgb(var(--primary-6) / 45%);
}
.qs-tool-card.is-active {
  border-color: rgb(var(--primary-6));
  background: var(--app-surface-card);
  box-shadow: 0 4px 12px rgb(15 23 42 / 5%);
}
.qs-tool-card-trigger {
  display: inline-grid;
  place-items: center;
  width: 1.6rem;
  height: 1.6rem;
  flex: none;
  border-radius: 6px;
  color: var(--app-text-muted);
  transition: background-color .15s, color .15s;
}
.qs-tool-card-trigger:hover,
.qs-tool-card.is-active .qs-tool-card-trigger {
  background: rgb(var(--primary-6) / 10%);
  color: rgb(var(--primary-6));
}
</style>

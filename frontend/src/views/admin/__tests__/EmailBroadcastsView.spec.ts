import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, h } from 'vue'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { baseCompile } from '@intlify/message-compiler'

import EmailBroadcastsView from '../EmailBroadcastsView.vue'
import {
  MERGE_TAG_FIRST_NAME,
  MERGE_TAG_UNSUBSCRIBE_URL,
  RESEND_API_KEYS_URL,
  RESEND_DASHBOARD_BROADCASTS_URL,
  buildBroadcastStarterTemplates,
} from '../emailBroadcastTemplates'

import enCommon from '@/i18n/locales/en/common'
import zhCommon from '@/i18n/locales/zh/common'
import enEmailBroadcasts from '@/i18n/locales/en/admin/emailBroadcasts'
import zhEmailBroadcasts from '@/i18n/locales/zh/admin/emailBroadcasts'
import zhTW from '@/i18n/locales/zh-TW'
import ja from '@/i18n/locales/ja'
import ko from '@/i18n/locales/ko'
import es from '@/i18n/locales/es'
import fr from '@/i18n/locales/fr'
import de from '@/i18n/locales/de'
import ptBR from '@/i18n/locales/pt-BR'

enableAutoUnmount(afterEach)

const {
  getConfig,
  listSegments,
  createSegment,
  deleteSegment,
  previewSync,
  syncContacts,
  getSyncStatus,
  getSyncJob,
  cancelSyncJob,
  listBroadcasts,
  getBroadcast,
  createBroadcast,
  sendBroadcast,
  deleteBroadcast,
  sendTestPreview,
  getGroupsAll,
  showError,
  showSuccess,
  mockAppStore,
} = vi.hoisted(() => ({
  getConfig: vi.fn(),
  listSegments: vi.fn(),
  createSegment: vi.fn(),
  deleteSegment: vi.fn(),
  previewSync: vi.fn(),
  syncContacts: vi.fn(),
  getSyncStatus: vi.fn(),
  getSyncJob: vi.fn(),
  cancelSyncJob: vi.fn(),
  listBroadcasts: vi.fn(),
  getBroadcast: vi.fn(),
  createBroadcast: vi.fn(),
  sendBroadcast: vi.fn(),
  deleteBroadcast: vi.fn(),
  sendTestPreview: vi.fn(),
  getGroupsAll: vi.fn(),
  showError: vi.fn(),
  showSuccess: vi.fn(),
  mockAppStore: {
    cachedPublicSettings: null as Record<string, string> | null,
    siteName: 'Sub2API',
    siteLogo: '',
    apiBaseUrl: '',
    publicSettingsLoaded: true,
    fetchPublicSettings: vi.fn(),
  },
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    emailBroadcasts: {
      getConfig,
      listSegments,
      createSegment,
      deleteSegment,
      previewSync,
      syncContacts,
      getSyncStatus,
      getSyncJob,
      cancelSyncJob,
      listBroadcasts,
      getBroadcast,
      createBroadcast,
      sendBroadcast,
      deleteBroadcast,
      sendTestPreview,
    },
    groups: {
      getAll: getGroupsAll,
    },
  },
}))

vi.mock('@/stores', () => ({
  useAppStore: () => ({
    ...mockAppStore,
    showError,
    showSuccess,
    showInfo: vi.fn(),
  }),
}))

vi.mock('vue-i18n', async (importOriginal) => ({
  ...(await importOriginal<typeof import('vue-i18n')>()),
  useI18n: () => ({
    t: (key: string, params?: Record<string, unknown>) =>
      params ? `${key}:${JSON.stringify(params)}` : key,
  }),
}))

const BaseDialogStub = defineComponent({
  name: 'BaseDialog',
  props: {
    show: Boolean,
    title: String,
  },
  emits: ['close'],
  setup(props, { slots }) {
    return () =>
      props.show
        ? h('div', { class: 'base-dialog-stub', 'data-title': props.title }, [
            slots.default?.(),
            slots.footer?.(),
          ])
        : null
  },
})

const ConfirmDialogStub = defineComponent({
  name: 'ConfirmDialog',
  props: {
    show: Boolean,
    title: String,
    message: String,
  },
  emits: ['confirm', 'cancel'],
  setup(props, { emit }) {
    return () =>
      props.show
        ? h('div', { class: 'confirm-dialog-stub', 'data-title': props.title }, [
            h('p', props.message),
            h(
              'button',
              { type: 'button', 'data-testid': 'confirm-dialog-ok', onClick: () => emit('confirm') },
              'Confirm'
            ),
            h(
              'button',
              { type: 'button', 'data-testid': 'confirm-dialog-cancel', onClick: () => emit('cancel') },
              'Cancel'
            ),
          ])
        : null
  },
})

const RouterLinkStub = defineComponent({
  name: 'RouterLink',
  props: {
    to: { type: String, required: true },
  },
  setup(props, { slots, attrs }) {
    return () => h('a', { ...attrs, href: props.to }, slots.default?.())
  },
})

function mountView() {
  return mount(EmailBroadcastsView, {
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        BaseDialog: BaseDialogStub,
        ConfirmDialog: ConfirmDialogStub,
        RouterLink: RouterLinkStub,
        'router-link': RouterLinkStub,
      },
    },
  })
}

const defaultConfig = {
  resend_configured: true,
  email_provider: 'resend',
  broadcast_from_email: 'news@news.example.com',
  broadcast_from_name: 'Sub2API Updates',
  broadcast_reply_to: 'hello@example.com',
  using_dedicated_broadcast_from: true,
  transactional_from_email: 'noreply@mail.example.com',
}

const sampleSegments = [
  { id: 'seg_1', name: 'Active Developers', created_at: '2026-12-01T10:00:00Z' },
  { id: 'seg_2', name: 'Paying Customers', created_at: '2026-12-02T10:00:00Z' },
]

const sampleBroadcasts = [
  {
    id: 'bc_draft_1',
    name: 'December Launch',
    segment_id: 'seg_1',
    from: 'Sub2API Updates <news@news.example.com>',
    subject: 'New models live now',
    reply_to: ['hello@example.com'],
    preview_text: 'Check out the latest release',
    status: 'draft',
    created_at: '2026-12-05T10:00:00Z',
    scheduled_at: '',
    sent_at: '',
    html: '<p>Hello {{{FIRST_NAME|there}}}</p><a href="{{{RESEND_UNSUBSCRIBE_URL}}}">Unsubscribe</a>',
    text: '',
  },
  {
    id: 'bc_sent_2',
    name: 'November Digest',
    segment_id: 'seg_2',
    from: 'Sub2API Updates <news@news.example.com>',
    subject: 'Monthly recap',
    reply_to: [],
    preview_text: '',
    status: 'sent',
    created_at: '2026-11-20T10:00:00Z',
    scheduled_at: '',
    sent_at: '2026-11-20T12:00:00Z',
    html: '<p>Recap</p>',
    text: '',
  },
]

function flattenLeafKeys(value: unknown, prefix = ''): string[] {
  if (value === null || typeof value !== 'object' || Array.isArray(value)) {
    return prefix ? [prefix] : []
  }
  return Object.entries(value as Record<string, unknown>).flatMap(([k, child]) =>
    flattenLeafKeys(child, prefix ? `${prefix}.${k}` : k)
  )
}

function getLeafValue(obj: Record<string, unknown>, path: string): unknown {
  return path.split('.').reduce<unknown>((acc, seg) => {
    if (acc && typeof acc === 'object') return (acc as Record<string, unknown>)[seg]
    return undefined
  }, obj)
}

describe('EmailBroadcastsView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mockAppStore.cachedPublicSettings = {
      site_name: 'Acme AI Gateway',
      api_base_url: 'https://gateway.acme.dev/v1',
      site_logo: '',
    }
    mockAppStore.siteName = 'Acme AI Gateway'
    mockAppStore.siteLogo = ''
    mockAppStore.apiBaseUrl = ''
    mockAppStore.publicSettingsLoaded = true
    getConfig.mockResolvedValue({ ...defaultConfig })
    listSegments.mockResolvedValue({ items: [...sampleSegments], has_more: false })
    listBroadcasts.mockResolvedValue({ items: [...sampleBroadcasts], has_more: false })
    getSyncStatus.mockResolvedValue(null)
    getGroupsAll.mockResolvedValue([
      { id: 10, name: 'Pro Tier' },
      { id: 20, name: 'Enterprise' },
    ])
  })

  it('renders readiness status strip, Resend dashboard link, and subdomain isolation tip when not dedicated', async () => {
    getConfig.mockResolvedValueOnce({
      ...defaultConfig,
      broadcast_from_email: 'noreply@mail.example.com',
      using_dedicated_broadcast_from: false,
    })

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('[data-testid="broadcast-from-display"]').text()).toContain(
      'Sub2API Updates <noreply@mail.example.com>'
    )
    expect(wrapper.find('[data-testid="subdomain-isolation-tip-badge"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="dedicated-broadcast-domain-badge"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="open-resend-dashboard-link"]').attributes('href')).toBe(
      RESEND_DASHBOARD_BROADCASTS_URL
    )
    expect(wrapper.find('[data-testid="goto-email-settings-link"]').attributes('href')).toBe(
      '/admin/settings'
    )
  })

  it('shows amber setup callout and disables composer when Resend is not configured', async () => {
    getConfig.mockResolvedValueOnce({
      ...defaultConfig,
      resend_configured: false,
      broadcast_from_email: '',
      using_dedicated_broadcast_from: false,
    })

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('[data-testid="resend-not-configured-callout"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="new-broadcast-btn"]').attributes('disabled')).toBeDefined()
    expect(listBroadcasts).not.toHaveBeenCalled()
    expect(listSegments).not.toHaveBeenCalled()
  })

  it('shows Full Access API Key callout when API returns RESEND_FULL_ACCESS_KEY_REQUIRED', async () => {
    listBroadcasts.mockRejectedValueOnce({
      status: 403,
      reason: 'RESEND_FULL_ACCESS_KEY_REQUIRED',
      message: 'Full Access key required',
    })

    const wrapper = mountView()
    await flushPromises()

    const callout = wrapper.find('[data-testid="resend-full-access-callout"]')
    expect(callout.exists()).toBe(true)
    expect(wrapper.find('[data-testid="full-access-api-keys-link"]').attributes('href')).toBe(
      RESEND_API_KEYS_URL
    )
  })

  it('supports starter templates, merge tags, sandboxed iframe preview, test send, and confirmed send now', async () => {
    sendTestPreview.mockResolvedValueOnce({
      email_id: 'email_test_99',
      from: 'Sub2API Updates <news@news.example.com>',
      to: 'admin@example.com',
      subject: '[Test] New frontier models are now live on our API',
    })
    createBroadcast.mockResolvedValueOnce({
      ...sampleBroadcasts[0],
      id: 'bc_new_1',
      status: 'queued',
    })

    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('[data-testid="new-broadcast-btn"]').trigger('click')
    await flushPromises()

    // Click New Model Launch starter template
    await wrapper.find('[data-testid="template-btn-model_launch"]').trigger('click')
    await flushPromises()

    const htmlInput = wrapper.find('[data-testid="composer-html-textarea"]')
    const htmlVal = (htmlInput.element as HTMLTextAreaElement).value
    expect(htmlVal).toContain(MERGE_TAG_FIRST_NAME)
    expect(htmlVal).toContain(MERGE_TAG_UNSUBSCRIBE_URL)
    expect(htmlVal).toContain('Acme AI Gateway')
    expect(htmlVal).toContain('https://gateway.acme.dev/model-plaza')
    expect(htmlVal).toContain('background-color:#09090b')

    // Verify preview iframe is strictly sandboxed (empty sandbox attribute, no allow-scripts / allow-same-origin)
    const previewIframe = wrapper.find('[data-testid="broadcast-preview-iframe"]')
    expect(previewIframe.exists()).toBe(true)
    expect(previewIframe.attributes('sandbox')).toBe('')
    expect(previewIframe.attributes('srcdoc')).toContain('#unsubscribe-preview')
    expect(previewIframe.attributes('srcdoc')).not.toContain(MERGE_TAG_UNSUBSCRIBE_URL)

    // Insert merge tag pill into custom HTML
    await htmlInput.setValue('<p>Hi </p>')
    await wrapper.find('[data-testid="merge-tag-first-name"]').trigger('click')
    await wrapper.find('[data-testid="merge-tag-unsubscribe"]').trigger('click')
    const updatedHtml = (htmlInput.element as HTMLTextAreaElement).value
    expect(updatedHtml).toContain(MERGE_TAG_FIRST_NAME)
    expect(updatedHtml).toContain(MERGE_TAG_UNSUBSCRIBE_URL)

    // Send test preview
    await wrapper.find('[data-testid="test-preview-email-input"]').setValue('admin@example.com')
    await wrapper.find('[data-testid="send-test-preview-btn"]').trigger('click')
    await flushPromises()

    expect(sendTestPreview).toHaveBeenCalledWith(
      expect.objectContaining({
        to_email: 'admin@example.com',
        subject: 'New frontier models are now live on our API',
      })
    )
    expect(showSuccess).toHaveBeenCalledWith(expect.stringContaining('email_test_99'))

    // Send Now opens explicit confirm modal showing segment name & subject
    await wrapper.find('[data-testid="composer-segment-select"]').setValue('seg_1')
    await wrapper.find('[data-testid="composer-send-now-btn"]').trigger('click')
    await flushPromises()

    expect(createBroadcast).not.toHaveBeenCalled()
    expect(wrapper.find('[data-testid="confirm-send-modal"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="confirm-send-segment-name"]').text()).toBe('Active Developers')
    expect(wrapper.find('[data-testid="confirm-send-subject"]').text()).toBe(
      'New frontier models are now live on our API'
    )

    // Confirm sends with send_now: true
    await wrapper.find('[data-testid="confirm-send-submit-btn"]').trigger('click')
    await flushPromises()

    expect(createBroadcast).toHaveBeenCalledWith(
      expect.objectContaining({
        segment_id: 'seg_1',
        subject: 'New frontier models are now live on our API',
        send_now: true,
      })
    )
  })

  it('supports viewing detail with sandboxed iframe, scheduling a draft, and deleting a draft', async () => {
    getBroadcast.mockResolvedValueOnce(sampleBroadcasts[0])
    sendBroadcast.mockResolvedValueOnce({
      id: 'bc_draft_1',
      status: 'scheduled',
      scheduled_at: '2026-12-20T08:30:00.000Z',
    })
    deleteBroadcast.mockResolvedValueOnce({ id: 'bc_draft_1', deleted: true })

    const wrapper = mountView()
    await flushPromises()

    // View detail
    await wrapper.find('[data-testid="view-broadcast-bc_draft_1"]').trigger('click')
    await flushPromises()

    expect(getBroadcast).toHaveBeenCalledWith('bc_draft_1')
    const detailIframe = wrapper.find('[data-testid="detail-preview-iframe"]')
    expect(detailIframe.exists()).toBe(true)
    expect(detailIframe.attributes('sandbox')).toBe('')

    // Schedule existing draft
    await wrapper.find('[data-testid="schedule-draft-bc_draft_1"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="schedule-draft-datetime-input"]').setValue('2026-12-20T08:30')
    await wrapper.find('[data-testid="schedule-draft-submit-btn"]').trigger('click')
    await flushPromises()

    expect(sendBroadcast).toHaveBeenCalledWith('bc_draft_1', {
      scheduled_at: new Date('2026-12-20T08:30').toISOString(),
    })

    // Delete draft via confirm dialog
    await wrapper.find('[data-testid="delete-broadcast-bc_draft_1"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="confirm-dialog-ok"]').trigger('click')
    await flushPromises()

    expect(deleteBroadcast).toHaveBeenCalledWith('bc_draft_1')
  })

  it('handles segment CRUD, audience filter preview with free-tier warning, and customer sync metrics', async () => {
    createSegment.mockResolvedValueOnce({
      id: 'seg_3',
      name: 'VIP Users',
      created_at: '2026-12-07T00:00:00Z',
    })
    previewSync.mockResolvedValueOnce({
      total_matched: 1420,
      sample_emails: ['a***@example.com', 'b***@example.com'],
      free_tier_limit: 1000,
      exceeds_free_tier: true,
    })
    syncContacts.mockResolvedValueOnce({
      segment_id: 'seg_new_9',
      segment_name: 'Group Pro Sync',
      total_matched: 120,
      created: 85,
      linked_existing: 25,
      preserved_unsubscribed: 7,
      skipped_invalid: 2,
      failed: 1,
      errors: ['contact failed'],
    })

    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('[data-testid="tab-segments"]').trigger('click')
    await flushPromises()

    // Create segment
    await wrapper.find('[data-testid="create-segment-input"]').setValue('VIP Users')
    await wrapper.find('[data-testid="create-segment-btn"]').trigger('submit')
    await wrapper.find('form').trigger('submit.prevent')
    await flushPromises()
    expect(createSegment).toHaveBeenCalledWith('VIP Users')

    // Switch audience filter to "group" -> loads admin groups
    await wrapper.find('[data-testid="sync-audience-filter-select"]').setValue('group')
    await flushPromises()
    expect(getGroupsAll).toHaveBeenCalledTimes(1)

    await wrapper.find('[data-testid="sync-group-select"]').setValue('10')

    // Preview matching users -> displays free-tier warning
    await wrapper.find('[data-testid="preview-sync-btn"]').trigger('click')
    await flushPromises()

    expect(previewSync).toHaveBeenCalledWith({
      audience_filter: 'group',
      group_id: 10,
      days: undefined,
    })
    expect(wrapper.find('[data-testid="free-tier-warning"]').exists()).toBe(true)

    // Toggle create new segment inline and run sync
    await wrapper.find('[data-testid="sync-create-new-toggle"]').trigger('click')
    await wrapper.find('[data-testid="sync-new-segment-name-input"]').setValue('Group Pro Sync')
    await wrapper.find('[data-testid="run-sync-btn"]').trigger('click')
    await flushPromises()

    expect(syncContacts).toHaveBeenCalledWith({
      create_segment_name: 'Group Pro Sync',
      audience_filter: 'group',
      group_id: 10,
      limit: 1000,
    })
    expect(wrapper.find('[data-testid="sync-result-summary"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="metric-total-matched"]').text()).toBe('120')
    expect(wrapper.find('[data-testid="metric-created"]').text()).toBe('85')
    expect(wrapper.find('[data-testid="metric-linked-existing"]').text()).toBe('25')
    expect(wrapper.find('[data-testid="metric-preserved-unsubscribed"]').text()).toBe('7')
    expect(wrapper.find('[data-testid="metric-skipped-invalid"]').text()).toBe('2')
    expect(wrapper.find('[data-testid="metric-failed"]').text()).toBe('1')
  })

  it('tracks async background contact sync progress via polling and supports cancellation', async () => {
    vi.useFakeTimers()
    try {
      syncContacts.mockResolvedValueOnce({
        job_id: 'sync_async_1',
        status: 'running',
        segment_id: 'seg_1',
        segment_name: 'Active Customers',
        total_matched: 100,
        processed: 0,
        created: 0,
        linked_existing: 0,
        preserved_unsubscribed: 0,
        skipped_invalid: 0,
        failed: 0,
        errors: [],
      })
      getSyncJob.mockResolvedValueOnce({
        job_id: 'sync_async_1',
        status: 'completed',
        segment_id: 'seg_1',
        segment_name: 'Active Customers',
        total_matched: 100,
        processed: 100,
        created: 92,
        linked_existing: 8,
        preserved_unsubscribed: 0,
        skipped_invalid: 0,
        failed: 0,
        errors: [],
      })

      const wrapper = mountView()
      await flushPromises()
      await wrapper.find('[data-testid="tab-segments"]').trigger('click')
      await flushPromises()
      await wrapper.find('[data-testid="sync-segment-select"]').setValue('seg_1')

      await wrapper.find('[data-testid="run-sync-btn"]').trigger('click')
      await flushPromises()

      expect(wrapper.find('[data-testid="sync-progress-box"]').exists()).toBe(true)
      expect(wrapper.find('[data-testid="cancel-sync-btn"]').exists()).toBe(true)

      await vi.advanceTimersByTimeAsync(2100)
      await flushPromises()

      expect(getSyncJob).toHaveBeenCalledWith('sync_async_1')
      expect(wrapper.find('[data-testid="sync-progress-box"]').exists()).toBe(false)
      expect(wrapper.find('[data-testid="metric-created"]').text()).toBe('92')
      expect(wrapper.find('[data-testid="metric-linked-existing"]').text()).toBe('8')

      // Start another async job and cancel it cleanly
      syncContacts.mockResolvedValueOnce({
        job_id: 'sync_async_2',
        status: 'running',
        segment_id: 'seg_1',
        segment_name: 'Active Customers',
        total_matched: 50,
        processed: 10,
        created: 10,
        linked_existing: 0,
        preserved_unsubscribed: 0,
        skipped_invalid: 0,
        failed: 0,
        errors: [],
      })
      cancelSyncJob.mockResolvedValueOnce({
        job_id: 'sync_async_2',
        status: 'cancelled',
        segment_id: 'seg_1',
        segment_name: 'Active Customers',
        total_matched: 50,
        processed: 10,
        created: 10,
        linked_existing: 0,
        preserved_unsubscribed: 0,
        skipped_invalid: 0,
        failed: 0,
        errors: [],
      })

      await wrapper.find('[data-testid="run-sync-btn"]').trigger('click')
      await flushPromises()
      expect(wrapper.find('[data-testid="cancel-sync-btn"]').exists()).toBe(true)
      await wrapper.find('[data-testid="cancel-sync-btn"]').trigger('click')
      await flushPromises()
      expect(cancelSyncJob).toHaveBeenCalledWith('sync_async_2')
      expect(wrapper.find('[data-testid="sync-progress-box"]').exists()).toBe(false)
    } finally {
      vi.useRealTimers()
    }
  })

  it('generates branded starter templates with dynamic siteName/siteUrl, strict HTML escaping, and URL scheme filtering', () => {
    const templates = buildBroadcastStarterTemplates({
      siteName: '<script>alert("xss")</script> & Co\'s',
      siteUrl: 'https://api.example.com/v1/',
      siteLogo: 'https://cdn.example.com/logo.png',
    })

    expect(templates).toHaveLength(3)
    const [launch, update, promo] = templates

    // Dynamic CTA URLs resolve cleanly without /v1 suffix
    expect(launch.html).toContain('href="https://api.example.com/model-plaza"')
    expect(update.html).toContain('href="https://api.example.com/dashboard"')
    expect(promo.html).toContain('href="https://api.example.com/purchase"')

    for (const tpl of templates) {
      // Escaped brand name, zero raw script tags
      expect(tpl.html).not.toContain('<script>')
      expect(tpl.html).toContain('&lt;script&gt;alert(&quot;xss&quot;)&lt;/script&gt; &amp; Co&#39;s')
      // Branded #09090b CTA button + safe https logo + Resend merge tags preserved
      expect(tpl.html).toContain('background-color:#09090b')
      expect(tpl.html).toContain('src="https://cdn.example.com/logo.png"')
      expect(tpl.html).toContain(MERGE_TAG_FIRST_NAME)
      expect(tpl.html).toContain(MERGE_TAG_UNSUBSCRIBE_URL)
    }

    // Reject javascript: and data: URLs for both siteUrl and siteLogo (and non-https logo)
    const unsafeTemplates = buildBroadcastStarterTemplates({
      siteName: 'Safe Brand',
      siteUrl: 'javascript:alert(1)',
      siteLogo: 'data:image/svg+xml,<svg onload=alert(1)>',
    })
    for (const tpl of unsafeTemplates) {
      expect(tpl.html).not.toContain('javascript:')
      expect(tpl.html).not.toContain('data:image')
      expect(tpl.html).not.toContain('<img')
      expect(tpl.html).toContain('https://yourdomain.com/')
      expect(tpl.html).toContain(MERGE_TAG_UNSUBSCRIBE_URL)
    }

    const httpLogoTemplates = buildBroadcastStarterTemplates({
      siteName: 'HTTP Logo Test',
      siteUrl: 'https://valid.example.com',
      siteLogo: 'http://insecure.example.com/logo.png',
    })
    expect(httpLogoTemplates[0].html).not.toContain('<img')
    expect(httpLogoTemplates[0].html).not.toContain('http://insecure.example.com')
  })

  it('falls back to window.location.origin for starter template links when api_base_url is unset', async () => {
    mockAppStore.cachedPublicSettings = {
      site_name: 'Origin Brand',
      api_base_url: '',
      site_logo: '',
    }

    const wrapper = mountView()
    await flushPromises()

    await wrapper.find('[data-testid="new-broadcast-btn"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="template-btn-promo_offer"]').trigger('click')
    await flushPromises()

    const htmlVal = (wrapper.find('[data-testid="composer-html-textarea"]').element as HTMLTextAreaElement).value
    expect(htmlVal).toContain('Origin Brand')
    expect(htmlVal).toContain(`${window.location.origin}/purchase`)
    expect(htmlVal).toContain(MERGE_TAG_UNSUBSCRIBE_URL)
  })

  it('provides complete and vue-i18n-compilable emailBroadcasts translations across all 9 locales', () => {
    const enKeys = flattenLeafKeys(enEmailBroadcasts.emailBroadcasts).sort()

    const locales: Record<string, { nav: Record<string, unknown>; emailBroadcasts: Record<string, unknown> }> = {
      en: { nav: enCommon.nav, emailBroadcasts: enEmailBroadcasts.emailBroadcasts },
      zh: { nav: zhCommon.nav, emailBroadcasts: zhEmailBroadcasts.emailBroadcasts },
      'zh-TW': { nav: zhTW.nav, emailBroadcasts: zhTW.admin.emailBroadcasts },
      ja: { nav: ja.nav, emailBroadcasts: ja.admin.emailBroadcasts },
      ko: { nav: ko.nav, emailBroadcasts: ko.admin.emailBroadcasts },
      es: { nav: es.nav, emailBroadcasts: es.admin.emailBroadcasts },
      fr: { nav: fr.nav, emailBroadcasts: fr.admin.emailBroadcasts },
      de: { nav: de.nav, emailBroadcasts: de.admin.emailBroadcasts },
      'pt-BR': { nav: ptBR.nav, emailBroadcasts: ptBR.admin.emailBroadcasts },
    }

    for (const [locale, bundle] of Object.entries(locales)) {
      expect(typeof bundle.nav.emailBroadcasts, `${locale} nav.emailBroadcasts`).toBe('string')
      expect((bundle.nav.emailBroadcasts as string).trim(), `${locale} nav.emailBroadcasts`).not.toBe('')

      const keys = flattenLeafKeys(bundle.emailBroadcasts).sort()
      expect(keys, `${locale} admin.emailBroadcasts keys mismatch`).toEqual(enKeys)

      for (const key of keys) {
        const value = getLeafValue(bundle.emailBroadcasts, key)
        expect(typeof value, `${locale} ${key}`).toBe('string')
        const str = value as string
        expect(str.trim(), `${locale} ${key} non-empty`).not.toBe('')
        expect(str, `${locale} ${key} must not contain raw triple-brace merge tags`).not.toContain('{{{')
        // Verify vue-i18n message compiler accepts every translation without error (e.g. unescaped '@')
        const errors: unknown[] = []
        baseCompile(str, {
          onError: (err) => {
            errors.push(err)
          },
        })
        expect(errors, `${locale} ${key} vue-i18n compile error for "${str}"`).toEqual([])
      }
    }
  })
})

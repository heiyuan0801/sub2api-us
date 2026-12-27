import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { defineComponent, reactive } from 'vue'
import TicketsView from '../TicketsView.vue'
import TicketChatWorkspace from '@/components/tickets/TicketChatWorkspace.vue'
import type { SupportTicket, SupportTicketDetailResponse } from '@/api/supportTickets'

const mockRoute = reactive<{ query: Record<string, string> }>({ query: {} })

const {
  listTickets,
  createTicket,
  getTicket,
  replyTicket,
  closeTicket,
  getAttachment,
  showSuccess,
  showError,
} = vi.hoisted(() => ({
  listTickets: vi.fn(),
  createTicket: vi.fn(),
  getTicket: vi.fn(),
  replyTicket: vi.fn(),
  closeTicket: vi.fn(),
  getAttachment: vi.fn(),
  showSuccess: vi.fn(),
  showError: vi.fn(),
}))

vi.mock('vue-router', () => ({
  useRoute: () => mockRoute,
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  }
})

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showSuccess, showError, showInfo: vi.fn() }),
}))

vi.mock('@/api/supportTickets', async () => {
  const actual = await vi.importActual<typeof import('@/api/supportTickets')>('@/api/supportTickets')
  return {
    ...actual,
    userTicketsAPI: {
      list: listTickets,
      create: createTicket,
      getById: getTicket,
      reply: replyTicket,
      close: closeTicket,
      getAttachment,
    },
  }
})

const SelectStub = defineComponent({
  props: { modelValue: { type: String, default: '' }, options: { type: Array, default: () => [] } },
  emits: ['update:modelValue', 'change'],
  template: `
    <select :value="modelValue" @change="$emit('update:modelValue', $event.target.value); $emit('change', $event.target.value)">
      <option v-for="opt in options" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
    </select>
  `,
})

const PNG_BYTES = new Uint8Array([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00])

const makePngFile = (name = 'screenshot.png') =>
  new File([PNG_BYTES], name, { type: 'image/png' })

const makeTicket = (overrides: Partial<SupportTicket> = {}): SupportTicket => ({
  id: 101,
  user_id: 7,
  subject: 'Streaming interrupted mid-response',
  request_id: 'client:req-101',
  status: 'answered',
  created_at: '2026-12-01T10:00:00Z',
  updated_at: '2026-12-01T10:15:00Z',
  ...overrides,
})

const mountView = () =>
  mount(TicketsView, {
    attachTo: document.body,
    global: {
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        Select: SelectStub,
        Icon: true,
      },
    },
  })

const setFileInputFiles = async (input: HTMLInputElement, files: File[]) => {
  Object.defineProperty(input, 'files', {
    value: files,
    configurable: true,
  })
  input.dispatchEvent(new Event('change'))
  await new Promise((resolve) => setTimeout(resolve, 20))
  await flushPromises()
}

enableAutoUnmount(afterEach)

describe('user TicketsView (inline chat workspace)', () => {
  let blobUrlSeq = 0
  let createObjectUrlSpy: ReturnType<typeof vi.fn>
  let revokeObjectUrlSpy: ReturnType<typeof vi.fn>
  const originalCreateObjectURL = URL.createObjectURL
  const originalRevokeObjectURL = URL.revokeObjectURL

  beforeEach(() => {
    vi.useRealTimers()
    mockRoute.query = {}
    blobUrlSeq = 0
    createObjectUrlSpy = vi.fn(() => `blob:ticket-test-${++blobUrlSeq}`)
    revokeObjectUrlSpy = vi.fn()
    URL.createObjectURL = createObjectUrlSpy as typeof URL.createObjectURL
    URL.revokeObjectURL = revokeObjectUrlSpy as typeof URL.revokeObjectURL
    Object.defineProperty(document, 'visibilityState', { value: 'visible', configurable: true })
    Object.defineProperty(document, 'hidden', { value: false, configurable: true })

    for (const fn of [
      listTickets,
      createTicket,
      getTicket,
      replyTicket,
      closeTicket,
      getAttachment,
      showSuccess,
      showError,
    ]) {
      fn.mockReset()
    }
    listTickets.mockResolvedValue({
      items: [makeTicket()],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    getAttachment.mockResolvedValue(new Blob([PNG_BYTES], { type: 'image/png' }))
  })

  afterEach(() => {
    vi.useRealTimers()
    URL.createObjectURL = originalCreateObjectURL
    URL.revokeObjectURL = originalRevokeObjectURL
  })

  it('loads tickets, filters by status, and paginates inside the inline workspace without a drawer', async () => {
    listTickets.mockResolvedValueOnce({
      items: [makeTicket()],
      total: 25,
      page: 1,
      page_size: 20,
      pages: 2,
    })

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.find('.arco-drawer').exists()).toBe(false)
    expect(listTickets).toHaveBeenCalledWith({ page: 1, page_size: 20, status: '' })
    expect(wrapper.get('[data-testid="ticket-row-subject-101"]').text()).toContain('Streaming interrupted mid-response')
    expect(wrapper.find('[data-testid="ticket-chat-empty"]').exists()).toBe(true)

    await wrapper.get('[data-testid="tickets-page-next"]').trigger('click')
    await flushPromises()
    expect(listTickets).toHaveBeenLastCalledWith({ page: 2, page_size: 20, status: '' })

    const select = wrapper.get('[data-testid="tickets-status-filter"]')
    await select.setValue('open')
    await flushPromises()
    expect(listTickets).toHaveBeenLastCalledWith({ page: 1, page_size: 20, status: 'open' })
  })

  it('prefills request_id, validates create form, supports initial image upload/removal, and opens inline chat on create', async () => {
    mockRoute.query = { request_id: 'client:prefill-999' }
    const wrapper = mountView()
    await flushPromises()

    const reqInput = document.body.querySelector<HTMLInputElement>('[data-testid="ticket-request-id-input"] input')
    expect(reqInput?.value).toBe('client:prefill-999')

    // Empty subject & body/images -> client validation errors
    const form = document.body.querySelector<HTMLFormElement>('[data-testid="ticket-create-form"]')!
    form.dispatchEvent(new Event('submit', { cancelable: true }))
    await flushPromises()
    expect(createTicket).not.toHaveBeenCalled()
    expect(document.body.querySelector('[data-testid="ticket-subject-error"]')).not.toBeNull()
    expect(document.body.querySelector('[data-testid="ticket-body-error"]')).not.toBeNull()

    // Spoofed image is rejected by byte inspection
    const createFileInput = document.body.querySelector<HTMLInputElement>('[data-testid="ticket-create-file-input"]')!
    const spoofed = new File(['not-a-png'], 'bad.png', { type: 'image/png' })
    await setFileInputFiles(createFileInput, [spoofed])
    expect(document.body.querySelector('[data-testid="ticket-create-image-error"]')).not.toBeNull()

    // Upload 2 valid PNGs, remove 1 -> allows submitting even with empty body
    const imgA = makePngFile('a.png')
    const imgB = makePngFile('b.png')
    await setFileInputFiles(createFileInput, [imgA, imgB])
    expect(document.body.querySelectorAll('[data-testid^="ticket-create-pending-image-"]')).toHaveLength(2)

    document.body.querySelector<HTMLButtonElement>('[data-testid="ticket-create-remove-image-0"]')!.click()
    await flushPromises()
    expect(document.body.querySelectorAll('[data-testid^="ticket-create-pending-image-"]')).toHaveLength(1)
    expect(revokeObjectUrlSpy).toHaveBeenCalled()

    const subjectInput = document.body.querySelector<HTMLInputElement>('[data-testid="ticket-subject-input"] input')!
    subjectInput.value = 'Billing screenshot'
    subjectInput.dispatchEvent(new Event('input'))
    await flushPromises()

    // Simulate 400 -> form fields & pending image stay preserved
    createTicket.mockRejectedValueOnce({ response: { data: { message: 'subject contains invalid characters' } } })
    form.dispatchEvent(new Event('submit', { cancelable: true }))
    await flushPromises()
    expect(document.body.querySelector('[data-testid="ticket-create-error"]')?.textContent).toContain(
      'subject contains invalid characters'
    )
    expect(document.body.querySelectorAll('[data-testid^="ticket-create-pending-image-"]')).toHaveLength(1)

    // Retry and succeed -> opens inline chat pane directly
    const createdDetail: SupportTicketDetailResponse = {
      ticket: makeTicket({ id: 202, subject: 'Billing screenshot', request_id: 'client:prefill-999', status: 'open' }),
      messages: [
        {
          id: 1,
          role: 'user',
          body: '',
          created_at: '2026-12-01T11:00:00Z',
          attachments: [{ id: 11, file_name: 'b.png', content_type: 'image/png', size: PNG_BYTES.length }],
        },
      ],
    }
    listTickets.mockResolvedValueOnce({
      items: [createdDetail.ticket, makeTicket()],
      total: 2,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    createTicket.mockResolvedValueOnce(createdDetail)
    form.dispatchEvent(new Event('submit', { cancelable: true }))
    await flushPromises()

    expect(createTicket).toHaveBeenCalledWith({
      subject: 'Billing screenshot',
      body: '',
      request_id: 'client:prefill-999',
      images: [expect.objectContaining({ name: 'b.png' })],
    })
    expect(showSuccess).toHaveBeenCalledWith('tickets.createdSuccess')
    expect(wrapper.get('[data-testid="ticket-detail-subject"]').text()).toContain('Billing screenshot')
    expect(getAttachment).toHaveBeenCalledWith(202, 11, expect.any(AbortSignal))
  })

  it('renders plain-text multiline stacks safely, handles Enter/Shift+Enter/IME, image paste/upload, preview modal, blob cleanup, and close', async () => {
    const multilineError = '<img src=x onerror="window.__xss=1">\nError: 502\n    at fetch (/app/index.ts:12:3)'
    getTicket.mockResolvedValueOnce({
      ticket: makeTicket({ id: 101, status: 'answered' }),
      messages: [
        {
          id: 1,
          role: 'user',
          body: multilineError,
          created_at: '2026-12-01T10:00:00Z',
          attachments: [
            { id: 701, file_name: 'trace.png', content_type: 'image/png', size: 1024, width: 800, height: 600 },
          ],
        },
        { id: 2, role: 'staff', body: 'Could you confirm the model?', created_at: '2026-12-01T10:15:00Z' },
      ],
    })

    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-testid="ticket-row-open-101"]').trigger('click')
    await flushPromises()

    // Self vs Other alignment markers
    expect(wrapper.get('[data-testid="ticket-message-1"]').attributes('data-sender')).toBe('self')
    expect(wrapper.get('[data-testid="ticket-message-2"]').attributes('data-sender')).toBe('other')

    // Plain-text rendering preserves newlines/indentation without HTML execution
    const msgNodes = wrapper.findAll('[data-testid="ticket-message-body"]')
    expect(msgNodes[0].text()).toBe(multilineError)
    expect(msgNodes[0].element.querySelector('img')).toBeNull()

    // Authenticated attachment fetched as blob -> objectURL -> click opens Modal lightbox
    expect(getAttachment).toHaveBeenCalledWith(101, 701, expect.any(AbortSignal))
    const attBtn = wrapper.get('[data-testid="ticket-attachment-701"]')
    const attImg = attBtn.get('img')
    expect(attImg.attributes('src')).toMatch(/^blob:ticket-test-/)
    await attBtn.trigger('click')
    await flushPromises()
    expect(document.body.querySelector('[data-testid="ticket-image-preview-modal"]')).not.toBeNull()
    expect(document.body.querySelector<HTMLImageElement>('[data-testid="ticket-image-preview-img"]')?.src).toBe(
      attImg.attributes('src')
    )

    // Paste screenshot into composer + type reply
    const textarea = wrapper.get('[data-testid="ticket-reply-input"] textarea')
    const pastedPng = makePngFile('pasted.png')
    const pasteEvent = new Event('paste', { bubbles: true, cancelable: true }) as ClipboardEvent
    Object.defineProperty(pasteEvent, 'clipboardData', {
      value: {
        items: [{ kind: 'file', type: 'image/png', getAsFile: () => pastedPng }],
        files: [pastedPng],
        getData: () => '',
      },
    })
    textarea.element.dispatchEvent(pasteEvent)
    await new Promise((resolve) => setTimeout(resolve, 20))
    await flushPromises()
    expect(wrapper.findAll('[data-testid^="ticket-reply-pending-image-"]')).toHaveLength(1)

    await textarea.setValue('Model was gpt-4o.')

    // Shift+Enter must NOT submit
    await textarea.trigger('keydown', { key: 'Enter', shiftKey: true })
    expect(replyTicket).not.toHaveBeenCalled()

    // IME composing Enter must NOT submit
    await textarea.trigger('compositionstart')
    await textarea.trigger('keydown', { key: 'Enter', isComposing: true })
    expect(replyTicket).not.toHaveBeenCalled()
    await textarea.trigger('keydown', { key: 'Enter', keyCode: 229 })
    expect(replyTicket).not.toHaveBeenCalled()
    await textarea.trigger('compositionend')

    // Simulate failed reply -> preserves both draft text and pending image, enables retry
    replyTicket.mockRejectedValueOnce({ response: { data: { message: 'temporary upload error' } } })
    await wrapper.get('[data-testid="ticket-reply-submit-btn"]').trigger('click')
    await flushPromises()

    expect(wrapper.get('[data-testid="ticket-detail-error"]').text()).toContain('temporary upload error')
    expect((textarea.element as HTMLTextAreaElement).value).toBe('Model was gpt-4o.')
    expect(wrapper.findAll('[data-testid^="ticket-reply-pending-image-"]')).toHaveLength(1)

    // Retry via Retry button -> succeeds and clears composer
    const reopenedTicket = makeTicket({ id: 101, status: 'open' })
    listTickets.mockResolvedValueOnce({
      items: [reopenedTicket],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    replyTicket.mockResolvedValueOnce({
      ticket: reopenedTicket,
      messages: [
        { id: 1, role: 'user', body: multilineError, created_at: '2026-12-01T10:00:00Z' },
        { id: 2, role: 'staff', body: 'Could you confirm the model?', created_at: '2026-12-01T10:15:00Z' },
        { id: 3, role: 'user', body: 'Model was gpt-4o.', created_at: '2026-12-01T10:20:00Z' },
      ],
    })
    await wrapper.get('[data-testid="ticket-reply-retry-btn"]').trigger('click')
    await flushPromises()

    expect(replyTicket).toHaveBeenLastCalledWith(101, {
      body: 'Model was gpt-4o.',
      images: [expect.objectContaining({ name: 'pasted.png' })],
    })
    expect((textarea.element as HTMLTextAreaElement).value).toBe('')
    expect(wrapper.findAll('[data-testid^="ticket-reply-pending-image-"]')).toHaveLength(0)
    expect(wrapper.get('[data-testid="ticket-row-status-101"]').text()).toContain('tickets.status.open')

    // Plain Enter (outside IME) sends text-only reply
    replyTicket.mockResolvedValueOnce({
      ticket: reopenedTicket,
      messages: [
        { id: 1, role: 'user', body: multilineError, created_at: '2026-12-01T10:00:00Z' },
        { id: 2, role: 'staff', body: 'Could you confirm the model?', created_at: '2026-12-01T10:15:00Z' },
        { id: 3, role: 'user', body: 'Model was gpt-4o.', created_at: '2026-12-01T10:20:00Z' },
        { id: 4, role: 'user', body: 'Thanks!', created_at: '2026-12-01T10:21:00Z' },
      ],
    })
    await textarea.setValue('Thanks!')
    // Advance past Safari 50ms post-composition guard
    await new Promise((resolve) => setTimeout(resolve, 60))
    await textarea.trigger('keydown', { key: 'Enter', shiftKey: false, isComposing: false })
    await flushPromises()
    expect(replyTicket).toHaveBeenLastCalledWith(101, 'Thanks!')

    // Close ticket with inline confirmation -> read-only
    const closedTicket = makeTicket({ id: 101, status: 'closed' })
    listTickets.mockResolvedValueOnce({
      items: [closedTicket],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    closeTicket.mockResolvedValueOnce({
      ticket: closedTicket,
      messages: [
        { id: 1, role: 'user', body: multilineError, created_at: '2026-12-01T10:00:00Z' },
      ],
    })

    await wrapper.get('[data-testid="ticket-close-btn"]').trigger('click')
    await flushPromises()
    expect(closeTicket).not.toHaveBeenCalled()

    await wrapper.get('[data-testid="ticket-confirm-close-btn"]').trigger('click')
    await flushPromises()
    expect(closeTicket).toHaveBeenCalledWith(101)
    expect(wrapper.get('[data-testid="ticket-row-status-101"]').text()).toContain('tickets.status.closed')
    expect(wrapper.find('[data-testid="ticket-closed-notice"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="ticket-reply-composer"]').exists()).toBe(false)

    // Unmount revokes any active object URLs
    wrapper.unmount()
    expect(revokeObjectUrlSpy).toHaveBeenCalled()
  })

  it('silently polls open tickets every 4s without clobbering drafts, skips in-flight polls, and stops on hidden/closed/back/unmount', async () => {
    vi.useFakeTimers()

    const deferred = <T,>() => {
      let resolve!: (value: T) => void
      const promise = new Promise<T>((res) => {
        resolve = res
      })
      return { promise, resolve }
    }

    const openTicket = makeTicket({ id: 101, status: 'open', updated_at: '2026-12-01T10:00:00Z' })
    listTickets.mockResolvedValue({
      items: [openTicket],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    getTicket.mockResolvedValueOnce({
      ticket: openTicket,
      messages: [{ id: 1, role: 'user', body: 'Initial message', created_at: '2026-12-01T10:00:00Z' }],
    })

    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-testid="ticket-row-open-101"]').trigger('click')
    await flushPromises()
    expect(getTicket).toHaveBeenCalledTimes(1)

    // User starts typing a draft before poll arrives
    const textarea = wrapper.get('[data-testid="ticket-reply-input"] textarea')
    await textarea.setValue('Draft I am still typing...')

    // 4s tick -> receives new staff reply, updates messages & status, does NOT wipe draft
    const answeredTicket = makeTicket({ id: 101, status: 'answered', updated_at: '2026-12-01T10:05:00Z' })
    getTicket.mockResolvedValueOnce({
      ticket: answeredTicket,
      messages: [
        { id: 1, role: 'user', body: 'Initial message', created_at: '2026-12-01T10:00:00Z' },
        { id: 2, role: 'staff', body: 'Support replied live!', created_at: '2026-12-01T10:05:00Z' },
      ],
    })
    await vi.advanceTimersByTimeAsync(4000)
    await flushPromises()

    expect(getTicket).toHaveBeenCalledTimes(2)
    expect(wrapper.find('[data-testid="ticket-message-2"]').exists()).toBe(true)
    expect((textarea.element as HTMLTextAreaElement).value).toBe('Draft I am still typing...')

    // Next 4s tick starts an in-flight poll -> advancing another 4s skips overlapping poll
    const slowPoll = deferred<SupportTicketDetailResponse>()
    getTicket.mockReturnValueOnce(slowPoll.promise)
    await vi.advanceTimersByTimeAsync(4000)
    expect(getTicket).toHaveBeenCalledTimes(3)
    await vi.advanceTimersByTimeAsync(4000)
    expect(getTicket).toHaveBeenCalledTimes(3)

    slowPoll.resolve({
      ticket: answeredTicket,
      messages: [
        { id: 1, role: 'user', body: 'Initial message', created_at: '2026-12-01T10:00:00Z' },
        { id: 2, role: 'staff', body: 'Support replied live!', created_at: '2026-12-01T10:05:00Z' },
      ],
    })
    await flushPromises()

    // Page becomes hidden -> polling stops
    Object.defineProperty(document, 'visibilityState', { value: 'hidden', configurable: true })
    Object.defineProperty(document, 'hidden', { value: true, configurable: true })
    document.dispatchEvent(new Event('visibilitychange'))
    await vi.advanceTimersByTimeAsync(12000)
    expect(getTicket).toHaveBeenCalledTimes(3)

    // Page becomes visible again -> resumes polling; server returns closed -> stops polling
    Object.defineProperty(document, 'visibilityState', { value: 'visible', configurable: true })
    Object.defineProperty(document, 'hidden', { value: false, configurable: true })
    document.dispatchEvent(new Event('visibilitychange'))

    getTicket.mockResolvedValueOnce({
      ticket: makeTicket({ id: 101, status: 'closed', updated_at: '2026-12-01T10:10:00Z' }),
      messages: [
        { id: 1, role: 'user', body: 'Initial message', created_at: '2026-12-01T10:00:00Z' },
        { id: 2, role: 'staff', body: 'Support replied live!', created_at: '2026-12-01T10:05:00Z' },
      ],
    })
    await vi.advanceTimersByTimeAsync(4000)
    await flushPromises()
    expect(getTicket).toHaveBeenCalledTimes(4)
    expect(wrapper.find('[data-testid="ticket-closed-notice"]').exists()).toBe(true)

    // Closed ticket no longer polls
    await vi.advanceTimersByTimeAsync(12000)
    expect(getTicket).toHaveBeenCalledTimes(4)

    // Mobile Back button clears active ticket
    await wrapper.get('[data-testid="ticket-chat-back-btn"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="ticket-chat-empty"]').exists()).toBe(true)
  })

  it('preserves scroll position when reading history and shows jump-to-latest button on new messages', async () => {
    vi.useFakeTimers()

    const openTicket = makeTicket({ id: 101, status: 'open', updated_at: '2026-12-01T10:00:00Z' })
    listTickets.mockResolvedValue({
      items: [openTicket],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    getTicket.mockResolvedValueOnce({
      ticket: openTicket,
      messages: [{ id: 1, role: 'user', body: 'Old msg', created_at: '2026-12-01T10:00:00Z' }],
    })

    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-testid="ticket-row-open-101"]').trigger('click')
    await flushPromises()

    const listEl = wrapper.get('[data-testid="ticket-message-list"]').element as HTMLElement
    Object.defineProperty(listEl, 'scrollHeight', { value: 1200, configurable: true })
    Object.defineProperty(listEl, 'clientHeight', { value: 400, configurable: true })
    listEl.scrollTop = 100 // scrolled way up from bottom (1200 - 100 - 400 = 700 > 80)
    listEl.dispatchEvent(new Event('scroll'))
    await flushPromises()

    getTicket.mockResolvedValueOnce({
      ticket: makeTicket({ id: 101, status: 'answered', updated_at: '2026-12-01T10:05:00Z' }),
      messages: [
        { id: 1, role: 'user', body: 'Old msg', created_at: '2026-12-01T10:00:00Z' },
        { id: 2, role: 'staff', body: 'New incoming msg', created_at: '2026-12-01T10:05:00Z' },
      ],
    })

    await vi.advanceTimersByTimeAsync(4000)
    await flushPromises()

    // User's reading position is preserved and jump-to-latest pill appears
    expect(listEl.scrollTop).toBe(100)
    expect(wrapper.find('[data-testid="ticket-scroll-to-bottom-btn"]').exists()).toBe(true)

    await wrapper.get('[data-testid="ticket-scroll-to-bottom-btn"]').trigger('click')
    await flushPromises()
    expect(listEl.scrollTop).toBe(1200)
    expect(wrapper.find('[data-testid="ticket-scroll-to-bottom-btn"]').exists()).toBe(false)
  })

  it('ignores stale list and detail responses, blocks reply/close until detail loads, and prevents duplicate submits', async () => {
    const deferred = <T,>() => {
      let resolve!: (value: T) => void
      let reject!: (reason?: unknown) => void
      const promise = new Promise<T>((res, rej) => {
        resolve = res
        reject = rej
      })
      return { promise, resolve, reject }
    }

    const ticketA = makeTicket({ id: 101, subject: 'Ticket A', status: 'open' })
    const ticketB = makeTicket({ id: 102, subject: 'Ticket B', status: 'open' })

    // 1. Out-of-order list requests: list1 resolves AFTER list2
    const list1 = deferred<{ items: SupportTicket[]; total: number; page: number; page_size: number; pages: number }>()
    const list2 = deferred<{ items: SupportTicket[]; total: number; page: number; page_size: number; pages: number }>()
    listTickets.mockReturnValueOnce(list1.promise).mockReturnValueOnce(list2.promise)

    const wrapper = mountView()
    await wrapper.get('[data-testid="tickets-status-filter"]').setValue('open')

    list2.resolve({ items: [ticketA, ticketB], total: 2, page: 1, page_size: 20, pages: 1 })
    await flushPromises()
    list1.resolve({ items: [makeTicket({ id: 999, subject: 'Stale List Ticket' })], total: 1, page: 1, page_size: 20, pages: 1 })
    await flushPromises()

    expect(wrapper.find('[data-testid="ticket-row-subject-999"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="ticket-row-subject-101"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="ticket-row-subject-102"]').exists()).toBe(true)

    // 2. Open A -> composer hidden while loading -> switch to B -> A resolves late -> B stays active
    const detailA = deferred<SupportTicketDetailResponse>()
    const detailB = deferred<SupportTicketDetailResponse>()
    getTicket.mockReturnValueOnce(detailA.promise).mockReturnValueOnce(detailB.promise)

    await wrapper.get('[data-testid="ticket-row-open-101"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="ticket-reply-composer"]').exists()).toBe(false)

    await wrapper.get('[data-testid="ticket-row-open-102"]').trigger('click')
    await flushPromises()

    detailB.resolve({
      ticket: ticketB,
      messages: [{ id: 2, role: 'user', body: 'Message from B', created_at: '2026-12-01T10:05:00Z' }],
    })
    await flushPromises()
    expect(wrapper.get('[data-testid="ticket-detail-subject"]').text()).toContain('Ticket B')
    expect(wrapper.get('[data-testid="ticket-message-body"]').text()).toBe('Message from B')

    // Late A response must NOT overwrite B
    detailA.resolve({
      ticket: ticketA,
      messages: [{ id: 1, role: 'user', body: 'Stale message from A', created_at: '2026-12-01T10:00:00Z' }],
    })
    await flushPromises()
    expect(wrapper.get('[data-testid="ticket-detail-subject"]').text()).toContain('Ticket B')
    expect(wrapper.get('[data-testid="ticket-message-body"]').text()).toBe('Message from B')

    // 3. Double-submit guard on reply + locked ticket ID even if user leaves conversation mid-flight
    const workspace = wrapper.findComponent(TicketChatWorkspace)
    const replyDeferred = deferred<SupportTicketDetailResponse>()
    replyTicket.mockReturnValueOnce(replyDeferred.promise)

    workspace.vm.$emit('reply', { body: 'Follow-up for B', images: [] })
    workspace.vm.$emit('reply', { body: 'Duplicate follow-up for B', images: [] })
    await flushPromises()
    expect(replyTicket).toHaveBeenCalledTimes(1)
    expect(replyTicket).toHaveBeenCalledWith(102, 'Follow-up for B')

    // Leave conversation mid-flight -> late reply must NOT reopen ticket B
    workspace.vm.$emit('back')
    await flushPromises()
    replyDeferred.resolve({
      ticket: ticketB,
      messages: [
        { id: 2, role: 'user', body: 'Message from B', created_at: '2026-12-01T10:05:00Z' },
        { id: 3, role: 'user', body: 'Follow-up for B', created_at: '2026-12-01T10:06:00Z' },
      ],
    })
    await flushPromises()
    expect(wrapper.find('[data-testid="ticket-chat-empty"]').exists()).toBe(true)

    // 4. Failed detail load blocks reply and close controls
    getTicket.mockRejectedValueOnce({ response: { data: { message: 'detail unavailable' } } })
    await wrapper.get('[data-testid="ticket-row-open-101"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="ticket-detail-error"]').text()).toContain('detail unavailable')
    expect(wrapper.find('[data-testid="ticket-reply-composer"]').exists()).toBe(false)
    workspace.vm.$emit('reply', { body: 'Should be blocked', images: [] })
    workspace.vm.$emit('close-ticket')
    await flushPromises()
    expect(replyTicket).toHaveBeenCalledTimes(1)
    expect(closeTicket).not.toHaveBeenCalled()

    // 5. Double-submit guard on create
    const createDeferred = deferred<SupportTicketDetailResponse>()
    createTicket.mockReturnValueOnce(createDeferred.promise)
    await wrapper.get('[data-testid="tickets-create-btn"]').trigger('click')
    await flushPromises()
    const subjectInput = document.body.querySelector<HTMLInputElement>('[data-testid="ticket-subject-input"] input')!
    const bodyInput = document.body.querySelector<HTMLTextAreaElement>('[data-testid="ticket-body-input"] textarea')!
    subjectInput.value = 'Double submit test'
    subjectInput.dispatchEvent(new Event('input'))
    bodyInput.value = 'Body content'
    bodyInput.dispatchEvent(new Event('input'))
    await flushPromises()

    const form = document.body.querySelector<HTMLFormElement>('[data-testid="ticket-create-form"]')!
    form.dispatchEvent(new Event('submit', { cancelable: true }))
    form.dispatchEvent(new Event('submit', { cancelable: true }))
    await flushPromises()
    expect(createTicket).toHaveBeenCalledTimes(1)
    createDeferred.resolve({
      ticket: makeTicket({ id: 303, subject: 'Double submit test', status: 'open' }),
      messages: [{ id: 1, role: 'user', body: 'Body content', created_at: '2026-12-01T12:00:00Z' }],
    })
    await flushPromises()
  })

  it('preserves raw body indentation/trailing newlines, invalidates in-flight poll GET on reply/close, and clears loading when silent list refresh supersedes visible refresh', async () => {
    vi.useFakeTimers()

    const deferred = <T,>() => {
      let resolve!: (value: T) => void
      const promise = new Promise<T>((res) => {
        resolve = res
      })
      return { promise, resolve }
    }

    const openTicket = makeTicket({ id: 101, status: 'open', updated_at: '2026-12-01T10:00:00Z' })
    listTickets.mockResolvedValueOnce({
      items: [openTicket],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    getTicket.mockResolvedValueOnce({
      ticket: openTicket,
      messages: [{ id: 1, role: 'user', body: 'Initial', created_at: '2026-12-01T10:00:00Z' }],
    })

    const wrapper = mountView()
    await flushPromises()

    await wrapper.get('[data-testid="ticket-row-open-101"]').trigger('click')
    await flushPromises()

    // Start an in-flight 4s poll GET
    const stalePollGet = deferred<SupportTicketDetailResponse>()
    getTicket.mockReturnValueOnce(stalePollGet.promise)
    await vi.advanceTimersByTimeAsync(4000)
    expect(getTicket).toHaveBeenCalledTimes(2)

    // Also start a slow visible list refresh (loading = true) that will be superseded by the silent refresh triggered by reply
    const visibleList = deferred<{ items: SupportTicket[]; total: number; page: number; page_size: number; pages: number }>()
    const silentList = deferred<{ items: SupportTicket[]; total: number; page: number; page_size: number; pages: number }>()
    listTickets.mockReturnValueOnce(visibleList.promise).mockReturnValueOnce(silentList.promise)
    await wrapper.get('[data-testid="tickets-refresh-btn"]').trigger('click')
    await flushPromises()
    expect(wrapper.findComponent(TicketChatWorkspace).props('listLoading')).toBe(true)

    // While poll GET is in-flight, user sends a reply with leading indentation & trailing newline
    const rawIndentedError = '    at fetch (/app/client.ts:12)\n    at main (/app/index.ts:4)\n'
    const updatedTicket = makeTicket({ id: 101, status: 'open', updated_at: '2026-12-01T10:02:00Z' })
    replyTicket.mockResolvedValueOnce({
      ticket: updatedTicket,
      messages: [
        { id: 1, role: 'user', body: 'Initial', created_at: '2026-12-01T10:00:00Z' },
        { id: 2, role: 'user', body: rawIndentedError, created_at: '2026-12-01T10:02:00Z' },
      ],
    })

    const textarea = wrapper.get('[data-testid="ticket-reply-input"] textarea')
    await textarea.setValue(rawIndentedError)
    await wrapper.get('[data-testid="ticket-reply-submit-btn"]').trigger('click')
    await flushPromises()

    expect(replyTicket).toHaveBeenCalledWith(101, rawIndentedError)
    expect(wrapper.find('[data-testid="ticket-message-2"]').exists()).toBe(true)

    // Late in-flight poll GET resolves AFTER reply POST -> must NOT overwrite the newly sent message!
    stalePollGet.resolve({
      ticket: openTicket,
      messages: [{ id: 1, role: 'user', body: 'Initial', created_at: '2026-12-01T10:00:00Z' }],
    })
    await flushPromises()
    expect(wrapper.find('[data-testid="ticket-message-2"]').exists()).toBe(true)

    // Silent list refresh finishes after superseding visible refresh -> loading spinner must clear!
    silentList.resolve({ items: [updatedTicket], total: 1, page: 1, page_size: 20, pages: 1 })
    await flushPromises()
    expect(wrapper.findComponent(TicketChatWorkspace).props('listLoading')).toBe(false)

    visibleList.resolve({ items: [openTicket], total: 1, page: 1, page_size: 20, pages: 1 })
    await flushPromises()
    expect(wrapper.findComponent(TicketChatWorkspace).props('listLoading')).toBe(false)

    // Same poll-invalidation protection on close: start in-flight poll GET, then close ticket
    const stalePollBeforeClose = deferred<SupportTicketDetailResponse>()
    getTicket.mockReturnValueOnce(stalePollBeforeClose.promise)
    await vi.advanceTimersByTimeAsync(4000)

    const closedTicket = makeTicket({ id: 101, status: 'closed', updated_at: '2026-12-01T10:06:00Z' })
    listTickets.mockResolvedValueOnce({ items: [closedTicket], total: 1, page: 1, page_size: 20, pages: 1 })
    closeTicket.mockResolvedValueOnce({
      ticket: closedTicket,
      messages: [
        { id: 1, role: 'user', body: 'Initial', created_at: '2026-12-01T10:00:00Z' },
        { id: 2, role: 'user', body: rawIndentedError, created_at: '2026-12-01T10:02:00Z' },
      ],
    })

    await wrapper.get('[data-testid="ticket-close-btn"]').trigger('click')
    await wrapper.get('[data-testid="ticket-confirm-close-btn"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="ticket-closed-notice"]').exists()).toBe(true)

    // Late poll GET with status 'open' must NOT revert the closed state!
    stalePollBeforeClose.resolve({
      ticket: updatedTicket,
      messages: [
        { id: 1, role: 'user', body: 'Initial', created_at: '2026-12-01T10:00:00Z' },
        { id: 2, role: 'user', body: rawIndentedError, created_at: '2026-12-01T10:02:00Z' },
      ],
    })
    await flushPromises()
    expect(wrapper.find('[data-testid="ticket-closed-notice"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="ticket-reply-composer"]').exists()).toBe(false)
  })

  it('opens create modal with prefilled subject from route query', async () => {
    mockRoute.query = { subject: '代理商合作申请' }
    mountView()
    await flushPromises()

    const subjectInput = document.body.querySelector<HTMLInputElement>('[data-testid="ticket-subject-input"] input')
    expect(subjectInput?.value).toBe('代理商合作申请')
  })
})

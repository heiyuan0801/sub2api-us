import { onBeforeUnmount, onMounted, watch, type Ref } from 'vue'
import { useRoute } from 'vue-router'

/**
 * The dashboard panel body scrolls instead of the window, so the router's scrollBehavior
 * no longer applies. This keeps what the router did: new pages start at the top,
 * back / forward returns to where the page was left.
 */
const saved = new Map<string, number>()
let popped = false

if (typeof window !== 'undefined') {
  window.addEventListener('popstate', () => {
    popped = true
  })
}

function entryKey(): string {
  const state = (typeof history !== 'undefined' ? history.state : null) as { position?: number; current?: string } | null
  return state ? `${state.position ?? ''}:${state.current ?? ''}` : ''
}

export function usePanelScroll(container: Readonly<Ref<HTMLElement | null>>) {
  const route = useRoute()
  let frame = 0

  const onScroll = () => {
    const el = container.value
    if (el) saved.set(entryKey(), el.scrollTop)
  }

  function place() {
    const el = container.value
    if (!el) return
    const top = popped ? saved.get(entryKey()) ?? 0 : 0
    popped = false
    el.scrollTop = top
    if (top <= 0 || typeof requestAnimationFrame !== 'function') return
    const until = performance.now() + 1000
    const settle = () => {
      if (!container.value || container.value.scrollTop >= top - 1 || performance.now() > until) return
      container.value.scrollTop = top
      frame = requestAnimationFrame(settle)
    }
    frame = requestAnimationFrame(settle)
  }

  onMounted(() => {
    container.value?.addEventListener('scroll', onScroll, { passive: true })
    place()
  })

  watch(() => route.path, place, { flush: 'post' })

  onBeforeUnmount(() => {
    cancelAnimationFrame(frame)
    container.value?.removeEventListener('scroll', onScroll)
  })
}

import { onBeforeUnmount, onMounted } from 'vue'
import { refreshModelPlaza } from '@/api/modelPlaza'

type Catalog = Awaited<ReturnType<typeof refreshModelPlaza>>
interface Prefetch {
  userId?: number
  locale: string
  token: string | null
  controller: AbortController
  result: Promise<{ catalog: Catalog; receivedAt: Date } | null>
  expiry?: ReturnType<typeof setTimeout>
}

// One handoff within this tab. Never persist personalized prices or poll outside the plaza.
let pending: Prefetch | undefined

function take(userId: number | undefined, locale: string) {
  const entry = pending
  if (!entry) return
  pending = undefined
  clearTimeout(entry.expiry)
  if (entry.userId === userId && entry.locale === locale && entry.token === localStorage.getItem('auth_token')) {
    return entry
  }
  entry.controller.abort()
}

export function prefetchPlaza(userId: number | undefined, locale: string) {
  if (document.hidden || !navigator.onLine) return
  if (pending && pending.userId === userId && pending.locale === locale &&
    pending.token === localStorage.getItem('auth_token')) return
  pending?.controller.abort()
  clearTimeout(pending?.expiry)
  const controller = new AbortController()
  const entry: Prefetch = {
    userId, locale, controller, token: localStorage.getItem('auth_token'),
    result: refreshModelPlaza(undefined, controller.signal).then(catalog => {
      if (pending === entry) {
        entry.expiry = setTimeout(() => {
          if (pending === entry) pending = undefined
        }, 30_000)
      }
      return { catalog, receivedAt: new Date() }
    }).catch(() => {
      if (pending === entry) pending = undefined
      return null
    })
  }
  pending = entry
}

export function takePlazaPrefetch(userId: number | undefined, locale: string, signal: AbortSignal) {
  const entry = take(userId, locale)
  if (!entry) return
  const cancel = () => entry.controller.abort()
  signal.addEventListener('abort', cancel, { once: true })
  return entry.result.finally(() => signal.removeEventListener('abort', cancel))
}

export function useModelPlazaPrefetch(enabled: () => boolean, user: () => number | undefined, language: () => string) {
  const warm = () => {
    if (enabled()) prefetchPlaza(user(), language())
  }
  let timer: ReturnType<typeof setTimeout>
  onMounted(() => { timer = setTimeout(warm, 1500) })
  onBeforeUnmount(() => clearTimeout(timer))
  return warm
}

import { buildApiUrl } from './url'

// fetch keeps the bearer credential out of the URL. This stream carries only
// live spend signals. Reconnecting must never replay old activity.
export function listenForWalletSpend(token: string, onSpend: () => void) {
  const controller = new AbortController()
  const { signal } = controller
  let retry: ReturnType<typeof setTimeout> | undefined
  let backoff = 10_000

  async function connect() {
    const started = Date.now()
    try {
      const response = await fetch(buildApiUrl('/user/wallet-activity'), {
        headers: { Authorization: 'Bearer ' + token, Accept: 'text/event-stream' },
        cache: 'no-store',
        signal
      })
      if (!response.ok || !response.body || !response.headers.get('content-type')?.startsWith('text/event-stream')) {
        await response.body?.cancel()
        return
      }
      const reader = response.body.getReader()
      const decoder = new TextDecoder()
      let buffer = ''
      while (!signal.aborted) {
        const { value, done } = await reader.read()
        if (done || signal.aborted) break
        buffer += decoder.decode(value, { stream: true })
        const frames = buffer.split(/\r?\n\r?\n/)
        buffer = frames.pop() || ''
        if (frames.includes('data: spend')) onSpend()
      }
    } catch {
      // The regular profile refresh remains independent of this optional hint.
    } finally {
      if (!signal.aborted) {
        const healthy = Date.now() - started >= 30_000
        retry = setTimeout(connect, healthy ? 1000 : backoff)
        backoff = healthy ? 10_000 : Math.min(backoff * 2, 120_000)
      }
    }
  }

  void connect()
  return () => {
    clearTimeout(retry)
    controller.abort()
  }
}

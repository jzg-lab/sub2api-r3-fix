import { buildApiUrl } from './url'

interface WalletSnapshot {
  balance: number
  frozen_balance: number
  wallet_updated_us: number
}

// Reconnect without replay. Old servers may send just the spend marker.
export function listenForWalletSpend(token: string, onSpend: (snapshot?: WalletSnapshot) => void) {
  const controller = new AbortController()
  const { signal } = controller
  let retry: ReturnType<typeof setTimeout> | undefined
  let backoff = 10_000

  async function connect() {
    const started = Date.now()
    try {
      const response = await fetch(buildApiUrl('/user/wallet-activity?balance=1'), {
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
        for (const frame of frames) {
          if (frame === 'data: spend') {
            onSpend()
          } else if (frame.startsWith('data: {')) {
            let data
            try {
              data = JSON.parse(frame.slice(6))
            } catch {
              continue
            }
            if (Number.isFinite(data.balance) && Number.isFinite(data.frozen_balance) &&
                Number.isSafeInteger(data.wallet_updated_us) && data.wallet_updated_us > 0) {
              onSpend({ balance: data.balance, frozen_balance: data.frozen_balance, wallet_updated_us: data.wallet_updated_us })
            }
          }
        }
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

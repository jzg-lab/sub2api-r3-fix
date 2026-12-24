import { afterEach, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { listenForWalletSpend } from '../walletActivity'

afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

it('ignores heartbeats, reassembles split events, and stops on cancellation', async () => {
  vi.useFakeTimers()
  let stream!: ReadableStreamDefaultController
  const body = new ReadableStream({ start(controller) { stream = controller } })
  const fetchMock = vi.fn().mockResolvedValue(new Response(body, { headers: { 'content-type': 'text/event-stream' } }))
  vi.stubGlobal('fetch', fetchMock)
  const spend = vi.fn()
  const stop = listenForWalletSpend('private', spend)
  const [url, config] = fetchMock.mock.calls[0]
  expect(url).toMatch(/\/user\/wallet-activity\?balance=1$/)
  expect(config.headers.Authorization).toBe('Bearer private')
  const encoder = new TextEncoder()
  stream.enqueue(encoder.encode(': ready\n\n: keepalive\n\ndata: spe'))
  await flushPromises()
  expect(spend).not.toHaveBeenCalled()
  stream.enqueue(encoder.encode('nd\n\n'))
  await flushPromises()
  expect(spend).toHaveBeenCalledOnce()
  stream.enqueue(encoder.encode('data: {bad}\n\ndata: {"balance":"1"}\n\ndata: {"balance":-0.'))
  stream.enqueue(encoder.encode('25,"frozen_balance":2,"wallet_updated_us":101,"id":5}\r\n\r\n'))
  await flushPromises()
  expect(spend).toHaveBeenCalledTimes(2)
  expect(spend).toHaveBeenLastCalledWith({ balance: -0.25, frozen_balance: 2, wallet_updated_us: 101 })
  stop()
  stream.enqueue(encoder.encode('data: spend\n\n'))
  stream.close()
  await vi.advanceTimersByTimeAsync(180000)
  expect(spend).toHaveBeenCalledTimes(2)
  expect(config.signal.aborted).toBe(true)
  expect(fetchMock).toHaveBeenCalledOnce()
})

it('backs off when disconnected and never interprets errors as spending', async () => {
  vi.useFakeTimers()
  const fetchMock = vi.fn().mockRejectedValue(new Error('offline'))
  vi.stubGlobal('fetch', fetchMock)
  const spend = vi.fn()
  const stop = listenForWalletSpend('private', spend)
  await vi.advanceTimersByTimeAsync(29_999)
  expect(fetchMock).toHaveBeenCalledTimes(2)
  await vi.advanceTimersByTimeAsync(1)
  expect(fetchMock).toHaveBeenCalledTimes(3)
  stop()
  await vi.advanceTimersByTimeAsync(180_000)
  expect(fetchMock).toHaveBeenCalledTimes(3)
  expect(spend).not.toHaveBeenCalled()
})

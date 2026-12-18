import { afterEach, describe, expect, it, vi } from 'vitest'
import type { ApiKey } from '@/types'
import { chat, defaults, generate, pollImage } from '../gateway'
import { parseModels } from '../models'

const key = { id: 2, key: 'fixture', user_id: 42 } as ApiKey
const signal = new AbortController().signal
const stub = () => {
  const request = vi.fn()
  vi.stubGlobal('fetch', request)
  return request
}
afterEach(() => vi.unstubAllGlobals())

describe('online gateway', () => {
  it('retains the original GPT aliases and new models returned by this key', () => {
    expect(
      parseModels(['gpt-5-6-sol', 'gpt-5.6-sol', 'claude-sonnet', 'gpt-6.1-sol', 'gpt-image-2']).map((m) => m.value)
    ).toEqual(['gpt-5.6-sol', 'claude-sonnet', 'gpt-6.1-sol'])
  })
  it('streams split UTF-8 and CRLF events with the selected key and multimodal context', async () => {
    const bytes = new TextEncoder().encode('data: {"choices":[{"delta":{"content":"好"}}]}\r\n\r\ndata: [DONE]')
    const request = stub().mockResolvedValue(
      new Response(
        new ReadableStream({
          start(c) {
            for (const b of bytes) c.enqueue(Uint8Array.of(b))
            c.close()
          }
        })
      )
    )
    const append = vi.fn()
    await chat(
      key,
      'gpt',
      [{ role: 'assistant', text: 'previous' }],
      'question',
      ['data:image/png;base64,A'],
      true,
      signal,
      append
    )
    expect(append).toHaveBeenCalledWith('好')
    const [url, req] = request.mock.calls[0]
    expect(new URL(url).pathname).toBe('/v1/chat/completions')
    expect(req.headers.Authorization).toBe('Bearer fixture')
    const data = JSON.parse(req.body)
    expect(data.messages[0].content).toEqual('previous')
    expect(data.messages[1].content[1].type).toBe('image_url')
    expect(data.tools).toBeUndefined()
  })
  it('does not silently complete an interrupted response', async () => {
    stub().mockResolvedValue(new Response('data: {"choices":[{"delta":{"content":"part"}}]}\n'))
    await expect(chat(key, 'gpt', [], 'hey', [], true, signal, vi.fn())).rejects.toThrow('interrupted')
  })
  it('parses image tool calls without submitting a second chat request', async () => {
    const delta = {
      tool_calls: [{ index: 0, function: { name: 'generate_image', arguments: '{"prompt":"landscape"}' } }]
    }
    const request = stub().mockResolvedValue(
      new Response(
        'data: ' + JSON.stringify({ choices: [{ delta, finish_reason: 'tool_calls' }] }) + '\n\ndata: [DONE]\n\n'
      )
    )
    await expect(chat(key, 'gpt', [], '画一幅图', [], true, signal, vi.fn())).resolves.toBe('landscape')
    expect(request).toHaveBeenCalledOnce()
  })
  it('submits reference files and polls only with the original key', async () => {
    const request = stub()
      .mockResolvedValueOnce(Response.json({ task_id: 'job' }))
      .mockResolvedValueOnce(
        Response.json({ status: 'completed', result: { data: [{ url: 'https://example.org/a.png' }] } })
      )
    const { task } = await generate(key, 'change', defaults, [new File(['a'], 'a.png')], signal)
    expect(request.mock.calls[0][0]).toMatch(/\/v1\/images\/edits\/async$/)
    expect(request.mock.calls[0][1].body.getAll('image[]')).toHaveLength(1)
    await expect(pollImage({ ...key, id: 3 }, task!, signal)).rejects.toThrow()
    expect(await pollImage(key, task!, signal)).toEqual(['https://example.org/a.png'])
    expect(request).toHaveBeenCalledTimes(2)
  })
  it('uses sync only when async is explicitly disabled', async () => {
    const request = stub()
      .mockResolvedValueOnce(
        Response.json({ error: { message: 'async image tasks are not enabled' } }, { status: 404 })
      )
      .mockResolvedValueOnce(Response.json({ data: [{ b64_json: 'AAA' }] }))
    expect(await generate(key, 'test', { ...defaults, output_format: 'webp' }, [], signal)).toEqual({
      images: ['data:image/webp;base64,AAA']
    })
    expect(request.mock.calls[1][0]).toMatch(/\/v1\/images\/generations$/)
  })
  it.each([404, 429, 502])('never replays a failed generation on generic HTTP %d', async (status) => {
    const request = stub().mockResolvedValue(Response.json({ error: { message: 'problem' } }, { status }))
    await expect(generate(key, 'test', defaults, [], signal)).rejects.toThrow('problem')
    expect(request).toHaveBeenCalledOnce()
  })
})

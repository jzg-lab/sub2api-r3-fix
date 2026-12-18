import { buildGatewayUrl } from '@/api/url'
import type { ApiKey } from '@/types'

export interface Turn {
  role: 'user' | 'assistant'
  text: string
  images?: string[]
  error?: string
  task?: { id: string; keyId: number }
}

export const imageModels = [
  'gpt-image-2',
  'gpt-image-1.5',
  'gpt-image-1',
  'gpt-image-1-mini',
  'dall-e-3',
  'dall-e-2'
]
export const sizes = ['1024x1024', '1024x1536', '1536x1024', '512x512', '1792x1024', '1024x1792']
export const defaults = {
  model: imageModels[0],
  size: sizes[0],
  n: 1,
  quality: 'auto',
  background: 'auto',
  output_format: 'png',
  response_format: 'b64_json'
}
export const imageTypes = ['image/png', 'image/jpeg', 'image/webp', 'image/gif']
export const textTypes =
  'txt md markdown csv tsv json jsonl xml yaml yml js jsx ts tsx py java c cc cpp h hpp cs go rs php rb swift kt kts sql html css scss less sh bash zsh ps1 bat cmd toml ini env log vue svelte'.split(
    ' '
  )

export function readImage(file: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(String(reader.result))
    reader.onerror = () => reject(reader.error)
    reader.readAsDataURL(file)
  })
}

function gateway(key: ApiKey, path: string, signal: AbortSignal, data?: object) {
  const multipart = data instanceof FormData
  return fetch(buildGatewayUrl('/v1/' + path), {
    method: data ? 'POST' : 'GET',
    signal,
    redirect: 'error',
    credentials: 'omit',
    headers: {
      Authorization: 'Bearer ' + key.key,
      ...(data && !multipart ? { 'Content-Type': 'application/json' } : {})
    },
    body: data ? (multipart ? data : JSON.stringify(data)) : undefined
  })
}

async function failure(res: Response) {
  const body = await res.json().catch(() => null)
  return new Error(body?.error?.message || body?.message || 'HTTP ' + res.status)
}

export async function modelsFor(key: ApiKey, signal: AbortSignal): Promise<string[]> {
  const res = await gateway(key, 'models', signal)
  if (!res.ok) throw await failure(res)
  const result = await res.json()
  const list = result?.data ?? result?.models ?? result
  return Array.isArray(list)
    ? list
        .map((m) => (typeof m === 'string' ? m : (m?.id ?? m?.name ?? m?.model)))
        .filter((m): m is string => typeof m === 'string' && !!m.trim())
        .map((m) => m.trim())
    : []
}

// Stream ordinary replies and allow an image tool only on an explicit image request.
function imageIntent(text: string, attached: boolean) {
  return (
    /生成.*图|画.*图|生图|出图|绘制|画一|做一张|来一张|生成(海报|封面|logo|头像|壁纸|表情包)|\b(generate|create|draw|make|render|design)\b.{0,40}\b(image|picture|photo|poster|logo|illustration|wallpaper)\b/i.test(
      text
    ) ||
    (attached && /修改|改成|换成|换背景|去掉|添加|变成|修图|重绘|编辑|make|turn|remove|replace|edit/i.test(text))
  )
}
export async function chat(
  key: ApiKey,
  model: string,
  history: Turn[],
  text: string,
  images: string[],
  allowImages: boolean,
  signal: AbortSignal,
  append: (value: string) => void
): Promise<string | undefined> {
  const content = images.length
    ? [{ type: 'text', text }, ...images.map((url) => ({ type: 'image_url', image_url: { url } }))]
    : text
  const messages = [
    ...history.filter((m) => !m.error && !m.task && m.text).map((m) => ({ role: m.role, content: m.text })),
    { role: 'user', content }
  ]
  const offerImage = allowImages && imageIntent(text, !!images.length)
  const tools = offerImage
    ? [
        {
          type: 'function',
          function: {
            name: 'generate_image',
            description: 'Generate or edit an image only when requested. Preserve visual details.',
            parameters: { type: 'object', properties: { prompt: { type: 'string' } }, required: ['prompt'] }
          }
        }
      ]
    : undefined
  const res = await gateway(key, 'chat/completions', signal, { model, messages, stream: true, tools })
  if (!res.ok) throw await failure(res)
  if (!res.body) throw new Error('Empty response')
  const reader = res.body.getReader()
  const decoder = new TextDecoder()
  let buffer = '',
    name = '',
    args = '',
    finish = ''
  let received = false
  try {
    for (;;) {
      const { done, value } = await reader.read()
      buffer += decoder.decode(value, { stream: !done })
      const lines = buffer.split(/\r?\n/)
      buffer = done ? '' : lines.pop()!
      for (const line of lines) {
        if (!line.startsWith('data:')) continue
        const data = line.slice(5).trim()
        if (!data) continue
        if (data === '[DONE]') {
          if (offerImage && finish === 'tool_calls' && name === 'generate_image') {
            const prompt = JSON.parse(args)?.prompt
            if (typeof prompt === 'string' && prompt.trim()) return prompt.trim()
          }
          if (!received || (finish && finish !== 'stop')) throw new Error('Incomplete response ' + finish)
          return
        }
        const chunk = JSON.parse(data)
        if (chunk.error) throw new Error(chunk.error.message)
        const choice = chunk.choices?.[0]
        const delta = choice?.delta
        if (delta?.content) {
          received = true
          append(delta.content)
        }
        const tool = delta?.tool_calls?.[0]
        if (tool && !tool.index) {
          name += tool.function?.name || ''
          args += tool.function?.arguments || ''
        }
        if (choice?.finish_reason) finish = choice.finish_reason
      }
      if (done) throw new Error('Stream interrupted')
    }
  } finally {
    await reader.cancel().catch(() => {})
    reader.releaseLock()
  }
}

function resultImages(result: { data?: { url?: string; b64_json?: string }[] }, format: string) {
  const urls = result?.data
    ?.map((img) =>
      img.b64_json
        ? 'data:image/' + format + ';base64,' + img.b64_json
        : img.url && /^https?:\/\//i.test(img.url)
          ? img.url
          : ''
    )
    .filter(Boolean)
  if (!urls?.length) throw new Error('Missing image data')
  return urls
}

export async function generate(
  key: ApiKey,
  prompt: string,
  params: typeof defaults,
  files: File[],
  signal: AbortSignal
) {
  const { model, size, n, quality, background, output_format, response_format } = params
  const gpt = model.startsWith('gpt-image')
  const fields = { model, prompt, size, n, quality, ...(gpt ? { background, output_format } : { response_format }) }
  const path = files.length ? 'images/edits' : 'images/generations'
  let data: object = fields
  if (files.length) {
    const form = new FormData()
    for (const [k, v] of Object.entries(fields)) form.append(k, String(v))
    for (const file of files) form.append('image[]', file)
    data = form
  }
  const res = await gateway(key, path + '/async', signal, data)
  if (!res.ok) {
    const err = await failure(res)
    // Only this explicit pre-submission failure is safe to retry synchronously.
    if (res.status !== 404 || err.message !== 'async image tasks are not enabled') throw err
    const sync = await gateway(key, path, signal, data)
    if (!sync.ok) throw await failure(sync)
    return { images: resultImages(await sync.json(), gpt ? output_format : 'png') }
  }
  const task = await res.json()
  if (!task.task_id) throw new Error('Missing image task ID')
  return { task: { id: String(task.task_id), keyId: key.id } }
}

export async function pollImage(key: ApiKey, task: NonNullable<Turn['task']>, signal: AbortSignal) {
  if (task.keyId !== key.id) throw new Error('Use the original key')
  for (;;) {
    const res = await gateway(key, 'images/tasks/' + encodeURIComponent(task.id), signal)
    if (!res.ok) throw await failure(res)
    const data = await res.json()
    if (data.status === 'completed') return resultImages(data.result, 'png')
    if (data.status !== 'processing') throw new Error(data.error?.message || 'Image task failed')
    await new Promise<void>((resolve, reject) => {
      const abort = () => {
        clearTimeout(timer)
        reject(signal.reason)
      }
      const timer = setTimeout(() => {
        signal.removeEventListener('abort', abort)
        resolve()
      }, 3000)
      signal.addEventListener('abort', abort, { once: true })
    })
  }
}

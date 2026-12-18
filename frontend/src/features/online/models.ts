// Adapted from jzg-lab/ai_chat_web. Keep newer GPT models advertised by the selected key.
export type ModelFamily = 'gpt' | 'claude' | 'other'

export type ChatModel = {
  label: string
  value: string
  family: ModelFamily
}

export const FALLBACK_MODELS: ChatModel[] = [
  { label: 'GPT-5.6 SOL', value: 'gpt-5.6-sol', family: 'gpt' },
  { label: 'GPT-5.6 Terra', value: 'gpt-5.6-terra', family: 'gpt' },
  { label: 'GPT-5.5', value: 'gpt-5.5', family: 'gpt' },
  { label: 'GPT-5.4', value: 'gpt-5.4', family: 'gpt' },
  { label: 'GPT-5.4 Mini', value: 'gpt-5.4-mini', family: 'gpt' },
  { label: 'GPT-5.3 Codex', value: 'gpt-5.3-codex', family: 'gpt' },
  { label: 'GPT-5.2', value: 'gpt-5.2', family: 'gpt' }
]

const MODEL_LABELS: Record<string, string> = Object.fromEntries(
  FALLBACK_MODELS.map((item) => [item.value, item.label])
)

function modelFamily(value: string): ModelFamily {
  const lower = value.toLowerCase()
  if (lower.includes('claude')) return 'claude'
  if (lower.includes('gpt')) return 'gpt'
  return 'other'
}

function modelLabel(value: string) {
  if (MODEL_LABELS[value]) return MODEL_LABELS[value]
  return value
    .split(/[-_]/)
    .filter(Boolean)
    .map((part) => (part.length <= 3 ? part.toUpperCase() : `${part[0].toUpperCase()}${part.slice(1)}`))
    .join(' ')
}

function normalizeModelKey(value: string) {
  return value
    .trim()
    .toLowerCase()
    .replace(/[\s_]+/g, '-')
    .replace(/^gpt-(\d+)-(\d+)(?=-|$)/, 'gpt-$1.$2')
}

function compatibleGptModelId(value: string) {
  const normalized = normalizeModelKey(value)
  return MODEL_LABELS[normalized] ? normalized : value
}

function isChatModelId(value: string) {
  const lower = value.toLowerCase()
  return !['image', 'dall-e', 'embedding', 'whisper', 'tts', 'moderation'].some((marker) => lower.includes(marker))
}

export function parseModels(ids: string[]): ChatModel[] {
  const models = new Map<string, ChatModel>()
  for (const id of ids) {
    const family = modelFamily(id)
    if (family === 'other' || !isChatModelId(id)) continue
    const value = family === 'gpt' ? compatibleGptModelId(id) : id
    models.set(value, { value, label: modelLabel(value), family })
  }
  return [...models.values()]
}

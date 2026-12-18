<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, reactive, ref, toRaw, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import Icon from '@/components/icons/Icon.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { useAppStore } from '@/stores/app'
import type { ApiKey } from '@/types'
import KeyChooser from './KeyChooser.vue'
import { openHistory, type Conversation, type History } from './history'
import { parseModels, FALLBACK_MODELS } from './models'
import {
  chat,
  generate,
  pollImage,
  modelsFor,
  readImage,
  imageTypes,
  textTypes,
  sizes,
  defaults,
  imageModels,
  type Turn
} from './gateway'

const props = defineProps<{ userId: number }>()
const app = useAppStore()
const { t } = useI18n()
const key = ref<ApiKey | null>(null)
const image = ref(false)
const models = ref(FALLBACK_MODELS)
const model = ref(models.value[0].value)
const params = reactive({ ...defaults })
const gpt = computed(() => params.model.startsWith('gpt-image'))
const qualities = computed(() =>
  gpt.value ? ['auto', 'low', 'medium', 'high'] : params.model === 'dall-e-3' ? ['standard', 'hd'] : ['standard']
)
const formats = computed(() => (params.background === 'transparent' ? ['png', 'webp'] : ['png', 'webp', 'jpeg']))
watch(qualities, (list) => {
  params.quality = list[0]
  if (params.model === 'dall-e-3') params.n = 1
})
watch(formats, (list) => {
  if (!list.includes(params.output_format)) params.output_format = 'png'
})
const canImage = computed(
  () =>
    !key.value ||
    (!!key.value.group_ids && key.value.group_ids.length > 1) ||
    (key.value.group?.allow_image_generation !== false && models.value.some((m) => m.family === 'gpt'))
)
const modelLoading = ref(false)
const fallback = ref(false)
watch(key, async (value, _, cleanup) => {
  fallback.value = false
  models.value = FALLBACK_MODELS
  model.value = models.value[0].value
  modelLoading.value = !!value
  if (!value) return
  const c = new AbortController()
  cleanup(() => c.abort())
  try {
    const items = parseModels(await modelsFor(value, c.signal))
    if (c.signal.aborted) return
    if (!items.length) fallback.value = true
    else {
      models.value = items
      model.value = items[0].value
    }
  } catch {
    if (!c.signal.aborted) fallback.value = true
  } finally {
    if (!c.signal.aborted) {
      modelLoading.value = false
      if (!canImage.value) image.value = false
    }
  }
})

const history = openHistory(props.userId)
const state = reactive<History>({ chats: [], active: '' })
const active = computed(() => state.chats.find((c) => c.id === state.active)!)
const ready = ref(false)
const storageError = ref(false)
const wide = window.matchMedia('(min-width:1080px)')
const sidebar = ref(wide.matches)
function resizePanel() {
  sidebar.value = wide.matches
}
wide.addEventListener('change', resizePanel)
const messages = ref<HTMLElement>()
const prompt = ref('')
const files = ref<File[]>([])
const input = ref<HTMLInputElement>()
const preview = ref('')
const notice = ref('')
const busy = ref(false)
let stick = true
let controller: AbortController | undefined
let closed = false

function scroll(force = false) {
  void nextTick(() => {
    if (messages.value && (force || stick)) messages.value.scrollTop = messages.value.scrollHeight
  })
}
function onScroll() {
  const el = messages.value!
  stick = el.scrollHeight - el.scrollTop - el.clientHeight < 90
}
function save() {
  if (ready.value && !closed) {
    void history.save(toRaw(state)).catch(() => {
      storageError.value = true
    })
  }
}
function activate(id: string) {
  state.active = id
  prompt.value = ''
  files.value = []
  notice.value = ''
  if (window.innerWidth < 1080) sidebar.value = false
  scroll(true)
  save()
}
function create() {
  const id = crypto.randomUUID()
  state.chats.unshift({ id, turns: [] })
  activate(id)
}
function remove(item?: Conversation) {
  if (!window.confirm(t(item ? 'online.confirmDelete' : 'online.confirmClear'))) return
  state.chats = state.chats.filter((c) => item && c.id !== item.id)
  if (!state.chats.length) create()
  else if (!active.value) activate(state.chats[0].id)
  else save()
}
void history
  .load()
  .then((saved) => {
    if (saved) Object.assign(state, saved)
  })
  .catch(() => {
    storageError.value = true
  })
  .finally(() => {
    if (!active.value) create()
    ready.value = true
    scroll(true)
  })
onBeforeUnmount(() => {
  closed = true
  wide.removeEventListener('change', resizePanel)
  controller?.abort()
  history.close()
})

const accept = computed(() =>
  image.value ? imageTypes.join(',') : [...imageTypes, ...textTypes.map((v) => '.' + v)].join(',')
)
function attach(selected: File[]) {
  if (busy.value) return
  notice.value = ''
  for (const file of selected) {
    const picture = imageTypes.includes(file.type)
    if (
      files.value.length >= 16 ||
      file.size > (picture ? 20 : 1) * 1024 * 1024 ||
      (!picture && (image.value || !textTypes.includes(file.name.split('.').pop()!.toLowerCase())))
    ) {
      notice.value = t('online.limit')
      continue
    }
    files.value.push(file)
  }
  if (input.value) input.value.value = ''
}
function paste(event: ClipboardEvent) {
  const pictures = Array.from(event.clipboardData?.files ?? []).filter((f) => imageTypes.includes(f.type))
  if (pictures.length) {
    event.preventDefault()
    attach(pictures)
  }
}
function switchMode(isImage: boolean) {
  image.value = isImage
  if (isImage) files.value = files.value.filter((f) => imageTypes.includes(f.type))
}
async function editImage(url: string) {
  try {
    const res = await fetch(url, { credentials: 'omit', referrerPolicy: 'no-referrer' })
    if (!res.ok) throw new Error()
    const blob = await res.blob()
    if (!imageTypes.includes(blob.type)) throw new Error()
    switchMode(true)
    attach([new File([blob], 'reference.' + blob.type.split('/')[1], { type: blob.type })])
    preview.value = ''
  } catch {
    preview.value = ''
    notice.value = t('online.uploadAgain')
  }
}
const rendered = new WeakMap<Turn, { text: string; html: string }>()
function render(turn: Turn) {
  const { text } = turn
  const previous = rendered.get(turn)
  if (previous?.text === text) return previous.html
  const html = DOMPurify.sanitize(marked.parse(text, { async: false, breaks: true }), {
    ALLOWED_TAGS: [
      'p',
      'b',
      'strong',
      'em',
      'i',
      'code',
      'pre',
      'blockquote',
      'hr',
      'br',
      'h1',
      'h2',
      'h3',
      'h4',
      'ul',
      'ol',
      'li',
      'del',
      'table',
      'thead',
      'tbody',
      'tr',
      'th',
      'td',
      'a'
    ],
    ALLOWED_ATTR: ['href', 'title']
  })
  rendered.set(turn, { text, html })
  return html
}
async function run(answer: Turn, work: (key: ApiKey, signal: AbortSignal) => Promise<void>) {
  const selected = key.value
  if (busy.value || !selected || selected.user_id !== props.userId) return
  controller = new AbortController()
  busy.value = true
  answer.error = undefined
  try {
    await work(selected, controller.signal)
    if (answer.task) {
      save()
      answer.images = await pollImage(selected, answer.task, controller.signal)
      answer.task = undefined
    }
  } catch (e) {
    answer.error = controller.signal.aborted
      ? t('online.stopped')
      : String((e as Error).message)
          .split(selected.key)
          .join('***')
  } finally {
    busy.value = false
    save()
    scroll()
  }
}
function submit() {
  if (busy.value || !ready.value || modelLoading.value) return
  if (active.value.turns.some((turn) => turn.task && !turn.error)) {
    notice.value = t('online.pending')
    return
  }
  const text = prompt.value.trim()
  if (!key.value) {
    notice.value = t('online.key')
    return
  }
  if (!text && (image.value || !files.value.length)) return
  const turns = active.value.turns
  const previous = turns.slice()
  const pictures = files.value.filter((f) => imageTypes.includes(f.type))
  const docs = files.value.filter((f) => !pictures.includes(f))
  const user = reactive<Turn>({ role: 'user', text: [text, ...docs.map((f) => f.name)].filter(Boolean).join('\n') })
  const reply = reactive<Turn>({ role: 'assistant', text: '' })
  turns.push(user, reply)
  files.value = []
  notice.value = prompt.value = ''
  scroll(true)
  void run(reply, async (selected, signal) => {
    user.images = await Promise.all(pictures.map(readImage))
    let imagePrompt: string | undefined = text
    if (!image.value) {
      const attachments = await Promise.all(
        docs.map(async (file) => {
          const content = await file.text()
          if (content.length > 80000) throw new Error(t('online.limit'))
          return file.name + '\n' + content
        })
      )
      const question = [text || t('online.analyze'), ...attachments].join('\n\n')
      imagePrompt = await chat(
        selected,
        model.value,
        previous,
        question,
        user.images,
        canImage.value && !docs.length,
        signal,
        (delta) => {
          reply.text += delta
          scroll()
        }
      )
    }
    if (imagePrompt) {
      reply.text = imagePrompt
      Object.assign(reply, await generate(selected, imagePrompt, params, pictures, signal))
    }
  })
}
function resume(turn: Turn) {
  if (!turn.task || key.value?.id !== turn.task.keyId) {
    notice.value = t('online.original')
    return
  }
  void run(turn, async () => {})
}
// On reload, wait for the owner to select the original key before polling.
watch([key, active], ([selected, conversation]) => {
  notice.value = ''
  const pending = conversation?.turns.find((turn) => turn.task && !turn.error)
  if (pending?.task && selected?.id === pending.task.keyId && !busy.value) resume(pending)
})
function enter(event: KeyboardEvent) {
  if (!event.shiftKey && !event.isComposing) {
    event.preventDefault()
    submit()
  }
}
</script>

<template>
  <div class="chat-shell" @keydown.esc="sidebar = false">
    <div class="workspace">
      <header>
        <div class="headline">
          <b>{{ t(image ? 'online.imageTitle' : 'online.title') }}</b
          ><small>{{ image ? params.model : model }}</small>
        </div>
        <div class="modes">
          <button :aria-pressed="!image" :disabled="busy" @click="switchMode(false)">
            <Icon name="chatBubble" size="sm" />{{ t('online.chat') }}
          </button>
          <button :aria-pressed="image" :disabled="busy || !canImage" @click="switchMode(true)">
            <Icon name="sparkles" size="sm" />{{ t('online.image') }}
          </button>
        </div>
        <KeyChooser v-model="key" class="picker" :disabled="busy" />
        <button v-if="!sidebar" :title="t('online.history')" @click="sidebar = true"><Icon name="clock" /></button>
      </header>
      <section ref="messages" class="messages" aria-live="polite" @scroll="onScroll">
        <div v-if="!ready" class="empty">{{ t('common.loading') }}</div>
        <div v-else-if="!active.turns.length" class="empty">
          <div class="bot">
            <svg viewBox="0 0 32 32" fill="none" stroke="currentColor" stroke-linecap="round" stroke-width="2">
              <rect x="5" y="10" width="22" height="17" rx="4" />
              <path d="M16 10V5h-4M12 17v3m8-3v3M2 18h3m22 0h3" />
            </svg>
          </div>
          <h1>{{ app.siteName }} Chat</h1>
          <p>{{ t('online.intro') }}</p>
        </div>
        <template v-else>
          <article v-for="(msg, i) in active.turns" :key="i" :class="msg.role">
            <Icon :name="msg.role === 'user' ? 'user' : 'sparkles'" class="mt-1 shrink-0" />
            <div class="min-w-0">
              <div v-if="msg.images?.length" class="mb-2 flex flex-wrap gap-2">
                <button v-for="(src, j) in msg.images" :key="j" @click="preview = src">
                  <img :src="src" referrerpolicy="no-referrer" :alt="t('online.preview')" loading="lazy" />
                </button>
              </div>
              <p v-if="msg.role === 'user' || (busy && i === active.turns.length - 1)" class="whitespace-pre-wrap">
                {{ msg.text }}
              </p>
              <div v-else class="answer" v-html="render(msg)" />
              <p v-if="busy && i === active.turns.length - 1" class="text-sm opacity-70">
                {{ t('online.working') }}
              </p>
              <p v-if="msg.error" role="alert" class="text-red-500">{{ msg.error }}</p>
              <div v-if="msg.task" class="text-sm">
                {{ msg.task.id }}
                <button v-if="!busy" class="underline" @click="resume(msg)">{{ t('online.resume') }}</button>
              </div>
            </div>
          </article>
        </template>
      </section>
      <div class="composer">
        <p v-if="notice || storageError || fallback" role="status" class="pb-2 text-xs">
          {{ notice || t(storageError ? 'online.storage' : 'online.fallback') }}
        </p>
        <fieldset class="flex min-w-0 flex-wrap gap-1.5" :disabled="busy || modelLoading">
          <select v-if="!image" v-model="model" :aria-label="t('online.model')">
            <option v-for="m in models" :key="m.value" :value="m.value">{{ m.label }}</option>
          </select>
          <template v-else>
            <select v-model="params.model" :aria-label="t('online.model')">
              <option v-for="m in imageModels" :key="m" :value="m">
                {{ m.replace('gpt-image-', 'GPT Image ').replace('dall-e-', 'DALL·E ') }}
              </option>
            </select>
            <select v-model="params.size" :aria-label="t('online.size')">
              <option v-for="s in sizes" :key="s">{{ s }}</option>
            </select>
            <select v-model="params.n" :aria-label="t('online.count')">
              <option v-for="n in params.model === 'dall-e-3' ? 1 : 10" :key="n" :value="n">
                {{ n }} {{ t('online.pics') }}
              </option>
            </select>
            <select v-model="params.quality" :aria-label="t('online.quality')">
              <option v-for="q in qualities" :key="q">{{ q }}</option>
            </select>
            <template v-if="gpt">
              <select v-model="params.background" :aria-label="t('online.background')">
                <option v-for="b in ['auto', 'opaque', 'transparent']" :key="b" :value="b">
                  {{ t('online.background') }} · {{ t('online.' + b) }}
                </option>
              </select>
              <select v-model="params.output_format" :aria-label="t('online.format')">
                <option v-for="f in formats" :key="f" :value="f">{{ f.toUpperCase() }}</option>
              </select>
            </template>
            <select v-else v-model="params.response_format" :aria-label="t('online.format')">
              <option>url</option>
              <option>b64_json</option>
            </select>
          </template>
        </fieldset>
        <div class="flex flex-wrap gap-2">
          <button v-for="(file, i) in files" :key="i" class="max-w-full text-xs" @click="files.splice(i, 1)">
            <span class="truncate">{{ file.name }}</span
            ><Icon name="x" size="xs" />
          </button>
        </div>
        <div class="mt-2 flex items-end gap-2">
          <input
            ref="input"
            type="file"
            hidden
            multiple
            :accept="accept"
            @change="attach(Array.from(input?.files ?? []))"
          />
          <button class="attach" :disabled="busy" :title="t('online.attach')" @click="input?.click()">
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7">
              <path
                d="M21 11 11 21A7 7 0 0 1 1 11L11 1a5 5 0 0 1 7 7L8 18a3 3 0 0 1-4-4l10-10"
                transform="translate(1 1) scale(.93)"
              />
            </svg>
          </button>
          <textarea
            v-model="prompt"
            :placeholder="t(image ? 'online.describe' : 'online.input')"
            rows="1"
            @paste="paste"
            @keydown.enter="enter"
          />
          <button v-if="busy" class="send" :title="t('online.stop')" @click="controller?.abort()">
            <span class="h-3 w-3 rounded-sm bg-current" />
          </button>
          <button v-else class="send" :title="t('online.send')" :disabled="!ready || modelLoading" @click="submit">
            <Icon name="arrowUp" />
          </button>
        </div>
      </div>
    </div>
    <button v-if="sidebar" class="scrim" :aria-label="t('online.close')" @click="sidebar = false" />
    <aside v-if="sidebar">
      <div class="flex items-center gap-2">
        <Icon name="sparkles" /><b class="grow">Chat</b
        ><button :title="t('online.close')" @click="sidebar = false"><Icon name="chevronRight" /></button>
      </div>
      <button class="new" :disabled="busy || !ready" @click="create">
        <Icon name="plus" size="sm" />{{ t('online.new') }}
      </button>
      <div class="min-h-0 grow overflow-y-auto">
        <div v-for="c in state.chats" :key="c.id" class="session" :class="{ current: state.active === c.id }">
          <button :disabled="busy" class="min-w-0 grow !justify-start" @click="activate(c.id)">
            <span class="truncate">{{ c.turns[0]?.text || t('online.new') }}</span>
          </button>
          <button :disabled="busy" :title="t('common.delete')" @click="remove(c)">
            <Icon name="trash" size="sm" />
          </button>
        </div>
      </div>
      <button :disabled="busy || !ready" class="!justify-start" @click="remove()">
        <Icon name="trash" size="sm" />{{ t('online.clear') }}
      </button>
    </aside>
    <BaseDialog :show="!!preview" :title="t('online.preview')" width="wide" @close="preview = ''">
      <img v-if="preview" :src="preview" referrerpolicy="no-referrer" class="mx-auto max-h-[60vh]" alt="" />
      <template #footer>
        <a :href="preview" target="_blank" rel="noopener noreferrer" download class="btn btn-secondary">{{
          t('online.download')
        }}</a>
        <button :disabled="busy || !canImage" class="btn btn-primary" @click="editImage(preview)">
          {{ t('online.edit') }}
        </button>
      </template>
    </BaseDialog>
  </div>
</template>

<style scoped src="./chat.css"></style>

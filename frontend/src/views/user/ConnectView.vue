<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { useAppStore } from '@/stores/app'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import KeyChooser from '@/features/online/KeyChooser.vue'
import { modelsFor } from '@/features/online/gateway'
import CodeTabs from '@/features/connect/CodeTabs.vue'
import { manual, importLink, clients, type Client } from '@/features/connect/config'
import { guides } from '@/utils/nativeTools'
import { OPENAI_CC_SWITCH_CODEX_MODEL } from '@/utils/ccswitchImport'
import type { ApiKey } from '@/types'

const app = useAppStore()
const route = useRoute()
const { t } = useI18n()
const page = computed(() => guides.find((g) => g.path === route.path) ?? guides[0])
const client = ref<Client>('claude')
const cc = 'https://ccswitch.io/zh/'
const official = computed(
  () =>
    ({
      cc,
      dsh: cc,
      claude:
        client.value === 'claude-desktop'
          ? 'https://claude.ai/download'
          : 'https://code.claude.com/docs/en/overview',
      codex: 'https://developers.openai.com/codex/'
    })[page.value.client]
)
const name = computed(() => clients[client.value])
const key = ref<ApiKey | null>(null)
const model = ref('')
const models = ref<string[]>([])
const loading = ref(false)
const needsModel = computed(() => client.value === 'codex' || client.value === 'dsh')
const base = computed(() => {
  const endpoint = (app.cachedPublicSettings?.api_base_url || window.location.origin)
    .replace(/\/+$/, '')
    .replace(/\/v1$/, '')
  return client.value.startsWith('claude') && key.value?.group?.platform === 'antigravity'
    ? endpoint + '/antigravity'
    : endpoint
})
const api = computed(
  () =>
    base.value +
    (client.value.startsWith('claude')
      ? '/v1/messages'
      : client.value === 'codex'
        ? '/v1/responses'
        : '/v1/chat/completions')
)
const install = computed(
  () =>
    ({
      claude: [
        { title: 'Homebrew', code: 'brew install --cask claude-code' },
        { title: 'WinGet', code: 'winget install Anthropic.ClaudeCode' },
        { title: 'macOS / Linux', code: 'curl -fsSL https://claude.ai/install.sh | bash' },
        { title: 'PowerShell', code: 'irm https://claude.ai/install.ps1 | iex' }
      ],
      'claude-desktop': [
        { title: 'Homebrew', code: 'brew install --cask claude' },
        { title: 'WinGet', code: 'winget install Anthropic.Claude' }
      ],
      codex: [
        { title: 'npm', code: 'npm install -g @openai/codex' },
        { title: 'Homebrew', code: 'brew install --cask codex' }
      ],
      dsh: [{ title: 'CC Switch', code: t('guide.dshInstall') }]
    })[client.value]
)
const notes = {
  claude: 'guide.cli',
  'claude-desktop': 'guide.desktop',
  codex: 'guide.codexConfig',
  dsh: 'guide.dshConfig'
}
watch(
  () => [route.path, route.query.variant],
  () => {
    const id = page.value.client
    client.value =
      id === 'cc' ? 'claude' : id === 'claude' && route.query.variant === 'claude-desktop' ? 'claude-desktop' : id
  },
  { immediate: true }
)
watch(
  [client, key],
  async ([target, selected], _, cleanup) => {
    const preferred = target === 'codex' ? OPENAI_CC_SWITCH_CODEX_MODEL : 'deepseek-v4.1-flash'
    model.value = preferred
    models.value = []
    loading.value = false
    if (!selected || !needsModel.value) return
    loading.value = true
    const c = new AbortController()
    cleanup(() => c.abort())
    try {
      const entries = await modelsFor(selected, c.signal)
      if (c.signal.aborted) return
      models.value = entries.filter((m) => !/image|dall-e|embedding|audio/i.test(m))
      model.value =
        models.value.find((m) => m === preferred) ||
        models.value.find((m) => m.startsWith(target === 'dsh' ? 'deepseek' : 'gpt-')) ||
        models.value[0] ||
        preferred
    } catch {
      // Keep a manual model field when the gateway has no catalogue.
    } finally {
      if (!c.signal.aborted) loading.value = false
    }
  },
  { immediate: true }
)

const valid = computed(() => !!key.value && !loading.value && (!needsModel.value || !!model.value.trim()))
function configure(token: string) {
  return manual(client.value, base.value, token, model.value.trim())
}
function importProvider() {
  if (!key.value || !valid.value) return
  window.location.href = importLink(client.value, base.value, app.siteName, key.value.key, model.value.trim())
}
</script>

<template>
  <AppLayout>
    <div class="guide mx-auto max-w-4xl">
      <header class="mb-8 flex flex-wrap items-center gap-4">
        <div
          class="grid h-14 w-14 place-items-center rounded-2xl bg-primary-500/10 text-primary-600 dark:text-primary-300"
        >
          <Icon :name="page.icon" size="xl" />
        </div>
        <div class="min-w-0 grow">
          <h1 class="flex flex-wrap items-center gap-3 text-2xl font-bold tracking-tight">
            {{ page.name }}
            <a :href="official" target="_blank" rel="noopener noreferrer"
              >{{ t('guide.website') }} <Icon name="externalLink" size="xs"
            /></a>
          </h1>
          <p>{{ t('guide.' + page.client) }}</p>
        </div>
      </header>
      <div v-if="page.client === 'claude'" class="mb-6 flex gap-2">
        <RouterLink
          v-for="option in ['claude', 'claude-desktop'] as const"
          :key="option"
          class="btn"
          :class="client === option ? 'btn-primary' : 'btn-secondary'"
          :to="{ path: page.path, query: option === 'claude' ? {} : { variant: option } }"
          >{{ clients[option] }}</RouterLink
        >
      </div>
      <ol>
        <li v-if="page.client !== 'cc'">
          <h2>{{ t('guide.install', { name }) }}</h2>
          <p>
            {{ t('guide.skip') }}
            <a v-if="client === 'dsh'" :href="cc" target="_blank" rel="noopener noreferrer">{{
              t('guide.download')
            }}</a>
          </p>
          <CodeTabs :key="client" :items="install" />
        </li>
        <li>
          <h2>{{ page.client === 'cc' ? t('guide.choose') : t('guide.connect', { name, site: app.siteName }) }}</h2>
          <div v-if="page.client === 'cc'" class="my-4 grid grid-cols-2 gap-2 sm:grid-cols-4">
            <button
              v-for="(label, target) in clients"
              :key="target"
              class="client"
              :aria-pressed="client === target"
              @click="client = target"
            >
              {{ label }}
            </button>
          </div>
          <div class="card mt-4 space-y-4 p-4 sm:p-5">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <KeyChooser v-model="key" class="grow sm:max-w-[65%]" />
              <RouterLink to="/keys" class="action"
                >{{ t('guide.manage') }} <Icon name="arrowRight" size="xs"
              /></RouterLink>
            </div>
            <div v-if="needsModel">
              <label class="flex flex-wrap items-center gap-3 text-sm"
                >{{ t('guide.model') }}
                <input
                  v-model.trim="model"
                  list="guide-models"
                  maxlength="160"
                  class="input min-w-0 !w-auto grow"
                  :disabled="loading"
                />
              </label>
              <datalist id="guide-models"><option v-for="m in models" :key="m" :value="m" /></datalist>
              <p v-if="key && !loading && !models.length">{{ t('guide.noModels') }}</p>
            </div>
            <p class="break-all">
              {{ t('guide.route') }} · <code>{{ api }}</code>
            </p>
            <div class="flex flex-wrap items-center gap-4">
              <button class="btn btn-primary gap-2" :disabled="!valid" @click="importProvider">
                <Icon name="swap" size="sm" />{{ t('guide.import') }}
              </button>
              <a :href="cc" target="_blank" rel="noopener noreferrer"
                >{{ t('guide.download') }} <Icon name="externalLink" size="xs"
              /></a>
            </div>
            <p>{{ t('guide.importHint') }}</p>
          </div>
          <template v-if="page.client !== 'cc'">
            <h3 class="mt-6 font-semibold">{{ t('guide.manual') }}</h3>
            <p>{{ t(notes[client]) }}</p>
            <CodeTabs
              :key="client"
              :items="configure('sk-••••••••••••')"
              :resolved="valid ? () => configure(key!.key) : undefined"
            />
            <p class="flex items-start gap-2">
              <Icon name="lock" size="sm" class="mt-1 shrink-0" />{{ t('guide.protect') }}
            </p>
          </template>
        </li>
        <li v-if="page.client !== 'cc'">
          <h2>{{ t('guide.start', { name }) }}</h2>
          <CodeTabs
            :items="[
              { title: t('guide.terminal'), code: client === 'claude-desktop' ? t('guide.restart') : client }
            ]"
          />
          <p>
            {{ t('guide.check') }}
            <RouterLink to="/usage" class="action"
              >{{ t('guide.records') }} <Icon name="arrowRight" size="xs"
            /></RouterLink>
          </p>
        </li>
        <li v-else>
          <h2>{{ t('guide.setup') }}</h2>
          <div class="mt-4 grid gap-3 sm:grid-cols-2">
            <RouterLink
              v-for="(label, target) in clients"
              :key="target"
              class="card flex items-center justify-between p-5 font-medium hover:text-primary-600"
              :to="
                target === 'claude-desktop'
                  ? '/connect/claude-code?variant=claude-desktop'
                  : guides.find((g) => g.client === target)!.path
              "
            >
              {{ label }} <Icon name="arrowRight" size="sm" />
            </RouterLink>
          </div>
        </li>
      </ol>
    </div>
  </AppLayout>
</template>

<style scoped>
.guide {
  @apply text-gray-900 dark:text-gray-100;
}
h2 {
  @apply text-lg font-semibold;
}
p {
  @apply mt-1.5 text-sm leading-6 text-gray-500 dark:text-gray-400;
}
a[target],
.action {
  @apply inline-flex items-center gap-1 text-sm font-medium text-primary-600 hover:underline dark:text-primary-400;
}
ol {
  counter-reset: step;
}
li {
  counter-increment: step;
  position: relative;
  padding: 0 0 32px 46px;
}
li::before {
  content: counter(step);
  position: absolute;
  left: 0;
  top: -2px;
  @apply grid h-8 w-8 place-items-center rounded-full bg-primary-600 text-sm font-bold text-white;
}
li:not(:last-child)::after {
  content: '';
  position: absolute;
  left: 15px;
  top: 38px;
  bottom: 8px;
  @apply border-l border-gray-200 dark:border-dark-600;
}
.client {
  @apply rounded-xl border border-gray-200 px-2 py-3 text-sm font-medium dark:border-dark-600;
}
.client[aria-pressed='true'] {
  @apply border-primary-500 bg-primary-500/10 text-primary-700 dark:text-primary-300;
}
@media (max-width: 600px) {
  li {
    padding-left: 0;
  }
  li::after {
    display: none;
  }
  h2 {
    padding-left: 41px;
    min-height: 32px;
  }
}
</style>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useClipboard } from '@/composables/useClipboard'
import Icon from '@/components/icons/Icon.vue'
import type { Snippet } from './config'

const { t } = useI18n()
const { copyToClipboard } = useClipboard()
const props = defineProps<{ items: Snippet[]; resolved?: () => Snippet[] }>()
const index = ref(0)
const item = computed(() => props.items[index.value])
function copy() {
  const snippet = item.value.secret ? props.resolved?.()[index.value] : item.value
  if (snippet) void copyToClipboard(snippet.code)
}
</script>

<template>
  <div class="mt-3 min-w-0 overflow-hidden rounded-xl border border-gray-200 dark:border-dark-600">
    <div class="flex flex-wrap items-center justify-between gap-2 bg-gray-50 px-3 py-2 text-xs dark:bg-dark-800">
      <div class="flex flex-wrap gap-1">
        <button
          v-for="(option, i) in items"
          :key="option.title"
          class="rounded-md px-2 py-1.5 font-medium"
          :class="
            i === index
              ? 'bg-white text-primary-700 shadow-sm dark:bg-dark-600 dark:text-primary-300'
              : 'text-gray-500 dark:text-gray-400'
          "
          :aria-pressed="i === index"
          @click="index = i"
        >
          {{ option.title }}
        </button>
      </div>
      <button
        class="flex items-center gap-1.5 p-1 disabled:opacity-50"
        :disabled="item.secret && !resolved"
        @click="copy"
      >
        <Icon name="copy" size="xs" />{{
          t(item.secret ? (resolved ? 'guide.copyKey' : 'guide.chooseKey') : 'guide.copy')
        }}
      </button>
    </div>
    <pre
      class="overflow-auto bg-dark-900 px-5 py-4 text-sm leading-6 text-emerald-100"
    ><code>{{ item.code }}</code></pre>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { guides } from '@/utils/nativeTools'

const props = defineProps<{ collapsed: boolean }>()
const emit = defineEmits<{ expand: []; navigate: [path: string] }>()
const route = useRoute()
const { t } = useI18n()
const open = ref(false)
watch(
  () => route.path,
  (path) => {
    if (path?.startsWith('/connect/')) open.value = true
  },
  { immediate: true }
)
function toggle() {
  if (props.collapsed) emit('expand')
  open.value = props.collapsed || !open.value
}
</script>

<template>
  <button
    class="sidebar-link mb-1 w-full"
    :aria-expanded="open && !collapsed"
    :title="t('guide.title')"
    :class="{
      'sidebar-link-collapsed': collapsed,
      'sidebar-link-active': (!open || collapsed) && route.path.startsWith('/connect/')
    }"
    @click="toggle"
  >
    <Icon name="book" class="h-5 w-5 shrink-0" />
    <span v-if="!collapsed" class="flex flex-1 items-center justify-between gap-2"
      >{{ t('guide.title') }}
      <Icon name="chevronDown" size="sm" class="transition-transform" :class="{ 'rotate-180': open }" />
    </span>
  </button>
  <div v-if="open && !collapsed" class="mb-1 ml-3 border-l border-gray-200 pl-2 dark:border-dark-600">
    <RouterLink
      v-for="guide in guides"
      :key="guide.path"
      :to="guide.path"
      class="sidebar-link mb-0.5 !gap-2 !px-2 !py-2 !text-sm"
      :class="{ 'sidebar-link-active': route.path === guide.path }"
      @click="emit('navigate', guide.path)"
    >
      <Icon :name="guide.icon" size="sm" class="shrink-0" /><span>{{ guide.name }}</span>
    </RouterLink>
  </div>
</template>

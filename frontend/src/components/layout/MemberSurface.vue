<template>
  <div class="min-h-screen" :class="[
      consoleLayout ? 'console-page' : 'member-standalone',
      theme && {
        'vip-satin': theme.rank >= 3,
        'vip-pearl': theme.rank >= 4,
        'vip-premier': theme.rank >= 5,
        'vip-violet': theme.rank >= 5 && membership.violet,
        'vip-top': theme.rank >= 5 && theme.rank + 1 === membership.summary?.config.levels.length
      }
    ]"
    :data-vip="theme?.rank" :data-effects="enabled ? membership.effects : undefined"
    :style="theme && { '--vip-tone': theme.color }">
    <MemberBackdrop v-if="theme" :key="theme.rank" :rank="theme.rank"
      :data-centered="['/vip', '/activities/checkin', '/profile', '/redeem'].includes(route.path) || undefined"
      :collapsed="!!collapsed" :standalone="!consoleLayout" />
    <div v-else-if="consoleLayout" class="pointer-events-none fixed inset-0 console-grid"></div>
    <button v-if="preview >= 0" class="member-preview" @click="membership.previewId = ''">
      {{ t('membership.exitPreview', { rank: preview }) }}
    </button>
    <slot />
  </div>
</template>

<script setup lang="ts">
import '@/styles/memberTheme.css'
import { computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'
import { useAuthStore } from '@/stores/auth'
import { useMembershipStore } from '@/stores/membership'
import MemberBackdrop from './MemberBackdrop.vue'

const props = defineProps<{ consoleLayout?: boolean; collapsed?: boolean }>()
const { t } = useI18n()
const route = useRoute()
const app = useAppStore()
const auth = useAuthStore()
const membership = useMembershipStore()
const enabled = computed(() => !!auth.user && !route.meta.requiresAdmin && !route.path.startsWith('/admin/') &&
  !app.backendModeEnabled && membership.visible('/vip') && membership.levelIndex >= 0)
const preview = computed(() => enabled.value ? membership.previewIndex : -1)
const theme = computed(() => {
  if (!enabled.value || membership.effects === 'off') return undefined
  const rank = membership.themeIndex
  const level = membership.themeLevel
  return level && rank > 0 ? { rank, color: level.color } : undefined
})

// AppSidebar loads membership on console routes. Standalone screens have no sidebar.
if (!props.consoleLayout) {
  watch(() => auth.user?.id, id => {
    if (id && !app.backendModeEnabled && !membership.summary) void membership.refresh()
  }, { immediate: true })
}
</script>

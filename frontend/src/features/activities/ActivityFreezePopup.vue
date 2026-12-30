<template>
  <BaseDialog :show="!!notice && !defer" :title="t('activities.freezeNotice.title')" :z-index="80" @close="dismiss(false)">
    <div v-if="notice" class="space-y-4 text-sm leading-6">
      <div class="flex items-center gap-3 rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-amber-900 dark:border-amber-900 dark:bg-amber-950/40 dark:text-amber-200">
        <Icon name="lock" size="lg" class="shrink-0" />
        <div class="min-w-0 break-words">
          <p class="font-medium">{{ notice.title }}</p>
          <p class="text-lg font-semibold">{{ t('activities.freezeNotice.amount', { n: tokens(notice.tokens, locale) }) }}</p>
        </div>
      </div>
      <p>{{ t('activities.freezeNotice.' + notice.kind) }} {{ t('activities.freezeNotice.intro') }}</p>
      <p class="text-gray-600 dark:text-dark-300">{{ t('activities.freezeNotice.guide') }}</p>
      <p class="text-xs text-gray-500 dark:text-dark-300">{{ displayTime(notice.created_at) }} (UTC+8)</p>
    </div>
    <template #footer>
      <button type="button" class="btn btn-secondary" @click="dismiss(false)">{{ t('activities.freezeNotice.acknowledge') }}</button>
      <button type="button" class="btn btn-primary" @click="dismiss(true)">{{ t('activities.freezeNotice.details') }}</button>
    </template>
  </BaseDialog>
  <KeyWarningPopup :defer="defer || !!notice" />
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { activityAPI, type ActivityFreezeWarning } from '@/api/activities'
import KeyWarningPopup from '@/components/common/KeyWarningPopup.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import { displayTime, tokens } from './format'

defineProps<{ defer: boolean }>()
const auth = useAuthStore()
const router = useRouter()
const { t, locale } = useI18n()
const warnings = ref<ActivityFreezeWarning[]>([])
const notice = computed(() => warnings.value[0])
let sequence = 0

async function refresh() {
  if (document.hidden || !auth.user?.id) return
  const requested = ++sequence
  try {
    const next = await activityAPI.freezeWarnings()
    if (requested === sequence) warnings.value = next
  } catch {
    // A failed read leaves the notice unread for the next profile sync.
  }
}
function dismiss(details: boolean) {
  const current = warnings.value.shift()
  if (!current) return
  sequence++
  void activityAPI.readFreezeWarning(current.campaign_id, current.id).catch(() => {
    // Retain the reminder on the server if this acknowledgement fails.
  })
  if (details) void router.push({ path: '/activities', query: { tab: 'rewards', campaign: current.campaign_id, notice: current.id } })
}

watch(() => auth.user, refresh)
onMounted(() => {
  void refresh()
  document.addEventListener('visibilitychange', refresh)
  window.addEventListener('activity-freeze-changed', refresh)
})
onBeforeUnmount(() => {
  sequence++
  document.removeEventListener('visibilitychange', refresh)
  window.removeEventListener('activity-freeze-changed', refresh)
})
</script>

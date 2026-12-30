<template>
  <BaseDialog :show="!!current && !defer" :title="t('callRisk.keyAlert')" :z-index="80" @close="ack('snooze')">
    <div v-if="current" class="space-y-3 text-sm leading-6">
      <div class="rounded-xl bg-amber-50 p-4 text-amber-950 dark:bg-amber-950/40 dark:text-amber-200">
        <strong class="break-all">Key #{{ current.key_id }} · {{ current.name }}</strong>
        <p>{{ t('callRisk.alertBody', { n: current.count }) }}</p>
      </div>
      <p>{{ t('callRisk.alertAdvice') }}</p>
      <p class="text-xs text-slate-500 dark:text-dark-300">{{ t('callRisk.newOrigin') }}</p>
      <p v-if="failed" role="alert" class="text-rose-600">{{ t('callRisk.saveError') }}</p>
    </div>
    <template #footer>
      <div class="flex flex-wrap justify-end gap-2">
        <button class="btn btn-secondary" :disabled="saving" @click="ack('normal')">{{ t('callRisk.trust') }}</button>
        <button class="btn btn-secondary" :disabled="saving" @click="ack('snooze')">{{ t('callRisk.snoozeDay') }}</button>
        <button class="btn btn-primary" :disabled="saving" @click="manage">{{ t('callRisk.manageKey') }}</button>
      </div>
    </template>
  </BaseDialog>
</template>
<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { apiClient } from '@/api/client'
import BaseDialog from './BaseDialog.vue'

defineProps<{ defer: boolean }>()
interface Warning { id: string; key_id: number; name: string; count: number }
const { t } = useI18n()
const router = useRouter()
const warnings = ref<Warning[]>([])
const current = computed(() => warnings.value[0])
const saving = ref(false)
const failed = ref(false)
const endpoint = '/user/key-warnings'
let checkedAt = 0
async function check() {
  if (document.hidden || current.value || Date.now() - checkedAt < 60000) return
  checkedAt = Date.now()
  try {
    warnings.value = (await apiClient.get<Warning[]>(endpoint)).data
  } catch {
    // A later visit can retry without interrupting the dashboard.
  }
}
async function ack(action: 'normal' | 'snooze') {
  if (saving.value || !current.value) return
  saving.value = true
  failed.value = false
  try {
    await apiClient.post(endpoint, { id: current.value.id, action })
    warnings.value.shift()
  } catch (error) {
    if ((error as { reason?: string }).reason === 'CALL_RISK_CHANGED') warnings.value.shift()
    else if (action === 'snooze') warnings.value = []
    else failed.value = true
  } finally {
    saving.value = false
  }
}
function manage() {
  warnings.value = []
  void router.push('/keys')
}
onMounted(() => {
  void check()
  document.addEventListener('visibilitychange', check)
})
onBeforeUnmount(() => document.removeEventListener('visibilitychange', check))
</script>

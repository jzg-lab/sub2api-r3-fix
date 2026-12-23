<template>
  <div class="flex flex-wrap items-center gap-2 text-xs">
    <template v-if="signal.review">
      <span class="text-slate-600 dark:text-dark-200">
        {{ t('callRisk.until', { label: t('callRisk.' + signal.review.decision), time: displayTime(signal.review.expires_at) }) }}
      </span>
      <button type="button" class="action" :disabled="busy" @click="submit('restore')">
        <Icon name="refresh" size="xs" />{{ t('callRisk.restore') }}
      </button>
    </template>
    <template v-else>
      <button type="button" class="action" :disabled="busy" :aria-label="t('callRisk.snoozeButton')"
        :title="t('callRisk.reviewRule')" @click="submit('snooze')">
        <Icon name="clock" size="xs" />{{ t('callRisk.snoozeButton') }}
      </button>
      <button type="button" class="action" :disabled="busy" :aria-label="t('callRisk.normalButton')"
        :title="t('callRisk.reviewRule')" @click="submit('normal')">
        <Icon name="checkCircle" size="xs" />{{ t('callRisk.normalButton') }}
      </button>
    </template>
    <p v-if="error" class="basis-full text-amber-800 dark:text-amber-300" role="alert">{{ error }}</p>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { reviewCallRisk, type CallRiskFilter, type CallSignal, type ReviewAction } from '@/api/admin/callRisk'
import { displayTime } from '@/features/activities/format'

const props = defineProps<{ signal: CallSignal; params: CallRiskFilter }>()
const emit = defineEmits<{ updated: [action: ReviewAction] }>()
const { t } = useI18n()
const busy = ref(false)
const error = ref('')
let mounted = true
onBeforeUnmount(() => { mounted = false })

async function submit(action: ReviewAction) {
  if (busy.value) return
  busy.value = true
  error.value = ''
  try {
    await reviewCallRisk(props.params, props.signal.id, action)
    if (mounted) emit('updated', action)
  } catch (e) {
    error.value = t((e as { reason?: string })?.reason === 'CALL_RISK_CHANGED' ? 'callRisk.changed' : 'callRisk.saveError')
  } finally {
    busy.value = false
  }
}
</script>

<style scoped>
.action { @apply inline-flex min-h-8 items-center justify-center gap-1.5 rounded-lg border border-slate-200 bg-white px-2.5 py-1 font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-50 dark:border-dark-600 dark:bg-dark-800 dark:text-dark-100 dark:hover:bg-dark-700; }
</style>

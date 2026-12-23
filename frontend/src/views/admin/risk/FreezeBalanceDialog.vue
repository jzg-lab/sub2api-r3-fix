<template>
  <BaseDialog :show="true" :title="t('callRisk.freezeTitle')" :show-close-button="!busy" @close="close">
    <form class="space-y-4 text-sm leading-6" @submit.prevent="submit">
      <div class="rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-rose-950 dark:border-rose-900/80 dark:bg-rose-950/30 dark:text-rose-100">
        <div class="flex items-center justify-between gap-2">
          <b>{{ t('callRisk.user', { id: row.user_id }) }}</b>
          <span class="min-w-0 truncate text-xs">{{ campaign }}</span>
        </div>
        <div class="mt-1 text-xl font-semibold tabular-nums">{{ row.reward?.available.toLocaleString(locale) }} Token</div>
        <p>{{ t('callRisk.freezeLots', { n: row.reward?.grant_ids.length }) }}</p>
        <p v-if="row.reward?.held">{{ t('callRisk.held', { n: row.reward.held.toLocaleString(locale) }) }}</p>
      </div>
      <p>{{ t('callRisk.scopeHint') }}</p>
      <div class="rounded-xl bg-gray-50 px-4 py-3 dark:bg-dark-800">
        <b class="inline-flex items-center gap-2"><Icon name="eye" size="sm" />{{ t('callRisk.preview') }}</b>
        <p class="mt-1 text-gray-700 dark:text-dark-200">
          {{ t('activities.freezeNotice.' + kind) }} {{ t('activities.freezeNotice.intro') }}
        </p>
        <p class="mt-2 text-xs leading-5 text-gray-500 dark:text-dark-300">{{ t('activities.freezeNotice.guide') }}</p>
      </div>
      <label class="block font-medium">{{ t('callRisk.note') }}
        <textarea v-model.trim="reason" class="input mt-1 font-normal" rows="2" required maxlength="500" :disabled="busy" />
      </label>
      <p v-if="error" class="text-rose-700 dark:text-rose-300" role="alert">{{ error }}</p>
      <div class="flex flex-wrap justify-end gap-2">
        <button type="button" class="btn btn-secondary" :disabled="busy" @click="close">{{ t('callRisk.cancel') }}</button>
        <button v-if="stale" type="button" class="btn btn-primary" @click="emit('reload')">{{ t('callRisk.refresh') }}</button>
        <button v-else class="btn bg-rose-700 text-white hover:bg-rose-800" type="submit" :disabled="busy || !reason.trim()">
          <Icon name="lock" size="sm" />{{ t('callRisk.freezeConfirm') }}
        </button>
      </div>
    </form>
  </BaseDialog>
  <TotpStepUpDialog :controller="stepUp" />
</template>

<script setup lang="ts">
import { ref, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import { isStepUpCancelled, useStepUp } from '@/composables/useStepUp'
import { activityAPI, type FreezeBalance } from '@/api/activities'
import type { CallEvidence, CallSignal } from '@/api/admin/callRisk'

const props = defineProps<{ campaign: string; id: number; kind: CallSignal['kind']; row: CallEvidence }>()
const emit = defineEmits<{ close: []; reload: []; frozen: [uid: number] }>()
const { t, locale } = useI18n()
const stepUp = useStepUp()
const reason = ref(t('callRisk.defaultReason', { kind: t('callRisk.' + props.kind) }))
const busy = ref(false)
const stale = ref(false)
const error = ref('')
function close() {
  if (!busy.value) emit('close')
}
async function submit() {
  const reward = props.row.reward
  if (busy.value || stale.value || !reason.value.trim() || !reward?.grant_ids.length) return
  const review: FreezeBalance = {
    user_id: props.row.user_id, decision: 'freeze_balance', warning_kind: props.kind,
    reason: reason.value.trim(), grant_ids: [...reward.grant_ids]
  }
  busy.value = true
  error.value = ''
  try {
    await stepUp.run(() => activityAPI.decide(props.id, review))
    emit('frozen', review.user_id)
  } catch (e) {
    if (isStepUpCancelled(e)) return
    const failure = e as { reason?: string; message?: string }
    stale.value = failure.reason === 'ACTIVITY_REVIEW'
    error.value = stale.value ? t('callRisk.stale') : failure.message || t('callRisk.freezeError')
  } finally {
    busy.value = false
  }
}
onBeforeUnmount(stepUp.onCancel)
</script>

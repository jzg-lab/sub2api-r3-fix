<template>
  <BaseDialog :show="true" :title="t('activities.endEarly')" width="narrow" @close="emit('close')">
    <div class="space-y-4 text-sm leading-6">
      <p>{{ t('activities.originalEnd', { title: item.title, time: displayTime(item.ends_at) }) }}</p>
      <div class="flex flex-wrap gap-x-5 gap-y-2">
        <label class="flex cursor-pointer items-center gap-2">
          <input v-model="immediate" type="radio" name="early-end" :value="false" />
          {{ t('activities.chooseEnd') }}
        </label>
        <label v-if="started" class="flex cursor-pointer items-center gap-2">
          <input v-model="immediate" type="radio" name="early-end" :value="true" />
          {{ t('activities.endNow') }}
        </label>
      </div>
      <label v-if="!immediate" class="block space-y-1">
        <span>{{ t('activities.end') }}</span>
        <input v-model="date" class="input" type="datetime-local" :min="minimum" :max="maximum" required />
        <span v-if="date && !valid" class="block text-red-600 dark:text-red-300" role="alert">{{ t('activities.invalidEnd') }}</span>
      </label>
      <div class="space-y-2 rounded-lg bg-amber-50 p-3 text-amber-900 dark:bg-amber-900/30 dark:text-amber-200">
        <p class="font-medium">{{ t('activities.endWarning') }}</p>
        <p>{{ t('activities.endRights') }}</p>
        <p v-if="valid && !immediate">{{ t('activities.claimUntil', { time: displayTime(new Date(target + 48 * 3_600_000).toISOString()) }) }}</p>
      </div>
    </div>
    <template #footer>
      <button type="button" class="btn btn-secondary" @click="emit('close')">{{ t('activities.back') }}</button>
      <button type="button" class="btn btn-danger" :disabled="!valid" @click="confirm">
        {{ t('activities.' + (immediate ? 'confirmNow' : 'confirmEarlier')) }}
      </button>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { Activity } from '@/api/activities'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { beijing, displayTime, fromBeijing } from './format'

const props = defineProps<{ item: Activity; now: number }>()
const emit = defineEmits<{ close: []; confirm: [end: string | null] }>()
const { t } = useI18n()
const date = ref('')
const immediate = ref(false)
const started = computed(() => props.now > Date.parse(props.item.starts_at))
const minimum = computed(() => beijing(Math.max(props.now, Date.parse(props.item.starts_at)) + 60_000))
const maximum = computed(() => beijing(Date.parse(props.item.ends_at) - 1))
const target = computed(() => Date.parse(fromBeijing(date.value)))
const valid = computed(() => immediate.value
  ? started.value && props.now < Date.parse(props.item.ends_at)
  : target.value > Math.max(props.now, Date.parse(props.item.starts_at)) && target.value < Date.parse(props.item.ends_at))
function confirm() {
  if (valid.value) emit('confirm', immediate.value ? null : fromBeijing(date.value))
}
</script>

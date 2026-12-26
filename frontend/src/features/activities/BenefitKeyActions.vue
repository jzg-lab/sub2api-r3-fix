<template>
  <div class="space-y-3">
    <p v-if="keyCount" role="status" class="text-xs font-medium text-emerald-700 dark:text-emerald-300">
      {{ addedKeys ? t('activities.keyReady') : t('activities.keysCreated', { n: keyCount }) }}
    </p>
    <div class="flex flex-wrap items-center gap-3">
      <RouterLink v-if="keyCount" to="/keys" class="btn btn-primary">{{ t('activities.viewKeys') }}</RouterLink>
      <button v-if="canCreate && !addedKeys" type="button" class="btn" :class="keyCount ? 'btn-secondary' : 'btn-primary'"
        data-testid="create-activity-key" :disabled="creating" @click="createKey">
        <Icon name="key" size="sm" />{{ t(creating ? 'activities.loading' : keyCount ? 'activities.anotherKey' : 'activities.createKey') }}
      </button>
    </div>
    <p v-if="keyError" role="alert" class="text-red-600 dark:text-red-300">{{ keyError }}</p>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { activityAPI } from '@/api/activities'

const props = defineProps<{ id: number; count: number; canCreate: boolean; visibleOnly?: boolean }>()
const emit = defineEmits<{ created: [] }>()
const { t } = useI18n()
const creating = ref(false)
const addedKeys = ref(0)
const keyCount = computed(() => props.count + addedKeys.value)
const keyError = ref('')
let operation = ''
watch(() => props.count, () => {
  if (!addedKeys.value) return
  // The refreshed server count now replaces the local creation confirmation.
  addedKeys.value = 0
  operation = ''
})
async function createKey() {
  if (creating.value || addedKeys.value || !props.canCreate) return
  creating.value = true
  keyError.value = ''
  operation ||= `activity-key-${props.id}-${globalThis.crypto?.randomUUID?.() ?? Date.now()}`
  try {
    await activityAPI.createKey(props.id, operation, props.visibleOnly ? { visible_only: true } : undefined)
    addedKeys.value++
    emit('created')
  } catch (e) {
    keyError.value = (e as { message?: string }).message || t('activities.keyError')
  } finally {
    creating.value = false
  }
}
</script>

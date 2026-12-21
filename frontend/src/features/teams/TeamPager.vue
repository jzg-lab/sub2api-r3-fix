<script setup lang="ts">
import { useI18n } from 'vue-i18n'
const { t } = useI18n()
const page = defineModel<number>({ required: true })
defineProps<{ total: number }>()
</script>
<template>
  <div v-if="total > 30 || page > 1" class="mt-4 flex items-center justify-end gap-3 text-sm">
    <button class="btn btn-secondary btn-sm" :disabled="page <= 1" @click="page--">
      {{ t('teams.prev') }}
    </button>
    <span>{{ page }} / {{ Math.ceil(total / 30) }}</span>
    <button class="btn btn-secondary btn-sm" :disabled="page * 30 >= total" @click="page++">
      {{ t('teams.next') }}
    </button>
  </div>
</template>

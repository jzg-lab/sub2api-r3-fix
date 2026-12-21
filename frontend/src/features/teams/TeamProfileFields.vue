<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { TeamProfile } from '@/api/teams'
defineProps<{ creating?: boolean }>()
const draft = defineModel<TeamProfile>({ required: true })
const { t } = useI18n()
</script>
<template>
  <div class="team-fields">
    <label class="col-span-2"
      >{{ t('teams.name') }}<input v-model.trim="draft.name" required maxlength="100" class="input"
    /></label>
    <label class="col-span-2"
      >{{ t('teams.description')
      }}<textarea v-model.trim="draft.description" maxlength="1000" class="input" rows="2" />
    </label>
    <label class="col-span-2 flex items-center gap-2"
      ><input v-model="draft.allow_member_key_creation" type="checkbox" />{{ t('teams.allow') }}</label
    >
    <details class="team-options col-span-2" :open="!creating">
      <summary>
        {{ t('teams.capacity') }}
        <span v-if="creating" class="team-muted ml-2"
          >{{ t('teams.people') }} {{ draft.max_members }} / {{ t('teams.keyCount') }}
          {{ draft.max_api_keys }}</span
        >
      </summary>
      <div class="team-fields mt-4">
        <label
          >{{ t('teams.peopleLimit')
          }}<input
            v-model.number="draft.max_members"
            class="input"
            required
            type="number"
            min="1"
            max="10000"
        /></label>
        <label
          >{{ t('teams.keysLimit')
          }}<input
            v-model.number="draft.max_api_keys"
            class="input"
            required
            type="number"
            min="1"
            max="10000"
        /></label>
        <label
          >{{ t('teams.daily')
          }}<input
            v-model.number="draft.daily_limit_usd"
            class="input"
            type="number"
            min="0.00000001"
            step="0.00000001"
            :placeholder="t('teams.noLimit')"
        /></label>
        <label
          >{{ t('teams.monthly')
          }}<input
            v-model.number="draft.monthly_limit_usd"
            class="input"
            type="number"
            min="0.00000001"
            step="0.00000001"
            :placeholder="t('teams.noLimit')"
        /></label>
      </div>
    </details>
  </div>
</template>

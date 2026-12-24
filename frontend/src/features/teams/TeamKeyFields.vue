<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { userGroupsAPI } from '@/api/groups'
import type { Group } from '@/types'
import type { TeamKey } from '@/api/teams'
import { formatDateTimeLocalInput } from '@/utils/format'
import { sortKeyOptions } from '@/utils/keyGroupProvider'
import { errorText } from './common'
import Icon from '@/components/icons/Icon.vue'

const { t } = useI18n()
const draft = defineModel<Partial<TeamKey>>({ required: true })
const groups = ref<Group[]>([])
const error = ref('')
const ids = computed(() => draft.value.group_ids || [])
const choices = computed(() => groups.value.filter((g) => !ids.value.includes(g.id)))
const limits = ['concurrency', 'rate_limit_5h', 'rate_limit_1d', 'rate_limit_7d'] as const
const expiry = computed({
  get: () =>
    draft.value.expires_at ? formatDateTimeLocalInput(Date.parse(draft.value.expires_at) / 1000) : '',
  set: (value: string) => {
    draft.value.expires_at = value ? new Date(value).toISOString() : null
  }
})
const ips = ref(draft.value.ip_whitelist?.join('\n') ?? '')
function pick(event: Event) {
  const select = event.target as HTMLSelectElement
  if (select.value && ids.value.length < 10) draft.value.group_ids = [...ids.value, Number(select.value)]
  select.value = ''
}
function move(index: number) {
  const values = [...ids.value]
  const [id] = values.splice(index, 1)
  values.splice(index - 1, 0, id)
  draft.value.group_ids = values
}
onMounted(async () => {
  try {
    const standard = (await userGroupsAPI.getAvailable()).filter((g) => g.subscription_type === 'standard')
    groups.value = sortKeyOptions(standard, g => g.platform, g => g.rate_multiplier)
  } catch (e) {
    error.value = errorText(e, t('teams.failed'))
  }
})
</script>
<template>
  <div class="team-fields">
    <p class="team-muted col-span-2">{{ t('teams.standard') }}</p>
    <label class="col-span-2"
      >{{ t('teams.keyName') }}<input v-model.trim="draft.name" maxlength="100" required class="input"
    /></label>
    <div class="col-span-2 space-y-2">
      <label
        >{{ t('teams.groups') }}
        <select class="input" :disabled="ids.length >= 10" @change="pick">
          <option value="">{{ t('teams.addGroup') }}</option>
          <option v-for="g in choices" :key="g.id" :value="g.id">
            {{ g.name }} · {{ g.platform }} · ×{{ g.rate_multiplier }}
          </option>
        </select>
      </label>
      <p v-if="error" class="team-caution">{{ error }}</p>
      <div
        v-for="(id, index) in ids"
        :key="id"
        class="team-line rounded-lg bg-gray-50 px-3 py-2 dark:bg-dark-900"
      >
        <span>{{ index + 1 }}. {{ groups.find((g) => g.id === id)?.name || '#' + id }}</span>
        <div class="team-bar">
          <button
            v-if="index"
            type="button"
            class="team-link"
            :aria-label="t('teams.moveUp')"
            @click="move(index)"
          >
            <Icon name="arrowUp" size="sm" />
          </button>
          <button type="button" class="team-danger" @click="draft.group_ids = ids.filter((v) => v !== id)">
            {{ t('teams.remove') }}
          </button>
        </div>
      </div>
    </div>
    <label
      >{{ t('teams.quota')
      }}<input
        v-model.number="draft.quota"
        class="input"
        min="0"
        step="0.00000001"
        type="number"
        :placeholder="t('teams.quotaHint')"
    /></label>
    <label>{{ t('teams.expires') }}<input v-model="expiry" class="input" type="datetime-local" /></label>
    <details class="team-options col-span-2" :open="!!draft.id">
      <summary>{{ t('teams.moreLimits') }}</summary>
      <div class="team-fields mt-4">
        <label v-for="field in limits" :key="field"
          >{{ t('teams.' + field) }}
          <input
            v-model.number="draft[field]"
            class="input"
            type="number"
            min="0"
            :step="field === 'concurrency' ? 1 : 0.00000001"
            :placeholder="t('teams.quotaHint')"
          />
        </label>
        <label class="col-span-2"
          >{{ t('teams.ips') }}
          <textarea
            v-model="ips"
            class="input"
            rows="2"
            @input="
              draft.ip_whitelist = ($event.target as HTMLTextAreaElement).value.split(/\s+/).filter(Boolean)
            "
          />
        </label>
      </div>
    </details>
    <label v-if="draft.id"
      >{{ t('teams.status') }}
      <select v-model="draft.status" class="input">
        <option value="active">{{ t('teams.active') }}</option>
        <option value="disabled">{{ t('teams.disabled') }}</option>
      </select>
    </label>
  </div>
</template>

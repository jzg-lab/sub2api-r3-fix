<template>
  <BaseDialog :show="true" :title="label('title')" width="wide" :close-on-escape="!saving" :show-close-button="!saving" @close="emit('close')">
    <div class="space-y-4 text-sm text-gray-700 dark:text-gray-200">
      <p v-if="!groups.length">{{ label('noGroups') }}</p>
      <template v-else>
        <div class="flex flex-wrap items-center gap-3">
          <Select v-model="groupID" class="min-w-0 flex-1 basis-48" :options="options" :disabled="saving"
            :aria-label="label('group')" searchable />
          <div v-if="rule" class="flex items-center gap-2 font-medium">
            {{ label('enable') }}
            <Toggle v-model="rule.enabled" :disabled="saving" :aria-label="label('enable')" />
          </div>
        </div>
        <p v-if="loading" role="status">{{ t('common.loading') }}</p>
        <p v-if="error" role="alert" class="text-red-600 dark:text-red-400">
          {{ error }}
          <button v-if="!rule" class="btn btn-secondary ml-2" @click="load">{{ label('retry') }}</button>
        </p>
        <form v-if="rule" id="account-routing" class="space-y-4" @submit.prevent="save">
          <fieldset :disabled="saving" class="space-y-4">
            <div class="flex flex-wrap items-center gap-3">
              <h4 class="mr-auto font-semibold">{{ label('thresholds') }}</h4>
              <label class="flex items-center gap-2 text-xs">
                {{ label('windowRequests') }}
                <input v-model.number="rule.window_requests" type="number" class="input !w-20 !py-1.5 text-right tabular-nums"
                  :aria-label="label('windowRequests')" min="1" max="1000" required />
              </label>
              <label class="flex items-center gap-2 text-xs">
                {{ label('ageLimit') }}
                <input v-model.number="rule.window_minutes" type="number" class="input !w-20 !py-1.5 text-right tabular-nums"
                  :aria-label="label('ageLimit')" min="1" max="1440" required />
              </label>
            </div>
            <p v-if="windowError" role="alert" class="!mt-1.5 text-xs text-red-600 dark:text-red-400">{{ windowError }}</p>
            <p v-else class="!mt-1.5 text-xs leading-5 text-gray-500 dark:text-dark-300">
              {{ label('sampleHint', { n: rule.window_requests, minutes: rule.window_minutes }) }}
            </p>
            <div class="divide-y divide-gray-100 border-y border-gray-100 dark:divide-dark-700 dark:border-dark-700">
              <div v-for="item in gates" :key="item.key" class="flex items-center gap-3 py-2">
                <label class="flex min-w-0 flex-1 items-center gap-2">
                  <input type="checkbox" class="rounded border-gray-300 text-primary-600" :checked="active[item.key]"
                    :aria-label="label('use', { name: gateName(item.key) })" @change="toggleGate(item.key)" />
                  {{ gateName(item.key) }}
                </label>
                <span class="text-gray-500">{{ item.op }}</span>
                <input v-model.number="rule[item.key]" type="number" class="input !w-24 !py-1.5 text-right tabular-nums"
                  :aria-label="gateName(item.key)" :disabled="!active[item.key]" :min="item.step" :max="item.max ?? rule.window_requests"
                  :step="item.step" required />
                <span class="w-8 text-xs text-gray-500 dark:text-dark-300">{{ label(item.unit) }}</span>
              </div>
            </div>
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex items-center gap-2">
                <Toggle v-model="rule.trial_enabled" :disabled="!active.min_attempts" :aria-label="label('trial')" />
                <span class="font-medium">{{ label('trial') }}</span>
              </div>
              <label class="flex items-center gap-3">
                <input v-model.number="rule.trial_pct" type="number" class="input !w-24 !py-1.5 text-right tabular-nums"
                  :aria-label="label('share')" :disabled="!rule.trial_enabled" min="0.01" max="100" step="0.01" required />
                <span class="w-8 text-xs text-gray-500 dark:text-dark-300">%</span>
              </label>
            </div>
            <div v-if="rule.trial_enabled" class="grid gap-3 sm:grid-cols-2">
              <label v-if="active.min_cache_pct" class="flex items-center justify-between gap-2">
                {{ label('minFollowups') }}
                <input v-model.number="rule.min_followup_samples" type="number" class="input !w-20 !py-1.5 text-right tabular-nums"
                  :aria-label="label('minFollowups')" min="1" :max="rule.window_requests" required />
              </label>
              <label class="flex items-center justify-between gap-2">
                {{ label('retryMinutes') }}
                <input v-model.number="rule.trial_cooldown_minutes" type="number" class="input !w-20 !py-1.5 text-right tabular-nums"
                  :aria-label="label('retryMinutes')" min="1" max="10" required />
              </label>
            </div>
            <p class="!mt-1.5 text-xs leading-5 text-gray-500 dark:text-dark-300">
              {{ label(!active.min_attempts ? 'needsSamples' : rule.trial_enabled ? 'trialOn' : 'trialOff', { pct: rule.trial_pct }) }}
            </p>
            <p v-if="rule.trial_enabled && active.min_cache_pct" class="!mt-1 text-xs leading-5 text-gray-500 dark:text-dark-300">
              {{ label('followupHint', { n: rule.window_requests }) }}
            </p>
            <section class="space-y-3 rounded-lg border border-gray-200 p-3 dark:border-dark-700">
              <div class="flex items-center justify-between gap-3">
                <div class="min-w-0">
                  <h4 class="font-semibold">{{ label('cacheFilterTitle') }}</h4>
                  <p class="mt-1 text-xs leading-5 text-gray-500 dark:text-dark-300">{{ label('cacheFilterSummary') }}</p>
                </div>
                <Toggle v-model="rule.cache_filter.enabled" :aria-label="label('cacheFilterEnable')" />
              </div>
              <div v-if="rule.cache_filter.enabled" class="flex flex-wrap items-center gap-2">
                <span>{{ label('cacheRecent') }}</span>
                <input v-model.number="rule.cache_filter.window_size" type="number" required step="1"
                  :min="cacheRange.min" :max="cacheRange.max" :aria-label="label('cacheSize')"
                  class="input !w-24 !py-1.5 text-right tabular-nums" />
                <select v-model="rule.cache_filter.window_mode" class="input !w-auto !py-1.5"
                  :aria-label="label('cacheUnit')" @change="resetCacheSize">
                  <option value="minutes">{{ label('cacheMinutes') }}</option>
                  <option value="requests">{{ label('cacheRequests') }}</option>
                </select>
              </div>
              <div v-if="rule.cache_filter.enabled || cacheFilters.length || cacheFilterError" class="space-y-2 border-t border-gray-100 pt-3 dark:border-dark-700">
                <div class="flex items-center justify-between gap-2">
                  <h5 class="text-xs font-semibold">{{ label('cacheFilterActiveTitle') }}</h5>
                  <button type="button" class="text-xs text-primary-600 hover:underline" @click="loadCacheFilters">
                    {{ label('refreshCacheFilters') }}
                  </button>
                </div>
                <p v-if="cacheFilterError" role="alert" class="text-xs text-red-600 dark:text-red-400">{{ cacheFilterError }}</p>
                <p v-else-if="!cacheFilters.length" class="text-xs text-gray-500 dark:text-dark-300">{{ label('noCacheFilters') }}</p>
                <div v-else class="max-h-48 space-y-2 overflow-auto">
                  <div v-for="entry in cacheFilters" :key="`${entry.account_id}:${entry.model}:${entry.user_id}`" class="flex flex-wrap items-center justify-between gap-2 rounded bg-gray-50 p-2 text-xs dark:bg-dark-800">
                    <div class="min-w-0 flex-1">
                      <div class="truncate font-medium">{{ entry.user_name || entry.user_email || label('userNumber', { id: entry.user_id }) }} · {{ entry.account_name }} · {{ entry.model }}</div>
                      <div class="mt-1 text-gray-500 dark:text-dark-300">
                        {{ label('cacheFilterComparison', { user: entry.user_cache_pct.toFixed(1), peer: entry.peer_mean_cache_pct?.toFixed(1) ?? '—', peers: entry.peer_users }) }}
                      </div>
                    </div>
                    <button type="button" class="btn btn-secondary !px-2 !py-1 text-xs" :disabled="releasing === entry.user_id" @click="releaseCacheFilter(entry)">
                      {{ releasing === entry.user_id ? label('releasing') : label('releaseCacheFilter') }}
                    </button>
                  </div>
                </div>
              </div>
            </section>
            <div class="space-y-1.5 rounded-lg bg-gray-50 p-3 text-xs leading-5 dark:bg-dark-800">
              <div class="font-semibold">{{ label(rule.enabled ? 'formula' : 'disabled') }}</div>
              <p class="tabular-nums">{{ formula }}</p>
              <p class="font-medium text-primary-700 dark:text-primary-300">{{ label('order') }}</p>
              <details>
                <summary class="cursor-pointer text-gray-600 dark:text-gray-300">{{ label('details') }}</summary>
                <p v-if="rule.trial_enabled" class="mt-1">{{ label('cooldownHint') }}</p>
                <p v-for="key in ['metrics', 'rate', 'scope', 'fallback', 'cacheFilterFormula']" :key="key" class="mt-1">{{ label(key) }}</p>
              </details>
            </div>
            <details v-if="groups.length > 1">
              <summary class="cursor-pointer font-medium">{{ label('copy', { n: targets.length }) }}</summary>
              <p class="my-2 text-xs text-gray-500 dark:text-dark-300">{{ label('copyHint') }}</p>
              <div class="grid max-h-32 gap-2 overflow-auto sm:grid-cols-2">
                <label v-for="group in groups.filter(g => g.id !== groupID)" :key="group.id" class="flex min-w-0 items-center gap-2">
                  <input v-model="targets" type="checkbox" :value="group.id" class="rounded border-gray-300 text-primary-600" />
                  <span class="truncate">{{ group.name }}</span>
                </label>
              </div>
            </details>
          </fieldset>
        </form>
      </template>
    </div>
    <template #footer>
      <div class="flex justify-end gap-2">
        <button class="btn btn-secondary" :disabled="saving" @click="emit('close')">{{ t('common.cancel') }}</button>
        <button class="btn btn-primary" type="submit" form="account-routing" :disabled="!rule || saving || !!windowError">
          {{ saving ? t('common.saving') : targets.length ? label('saveMany', { n: targets.length + 1 }) : t('common.save') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { AccountCacheFilterRule, AccountCacheFilterStatus, AccountRoutingRule } from '@/api/admin/accounts'
import type { AdminGroup } from '@/types'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import Toggle from '@/components/common/Toggle.vue'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'

const props = defineProps<{ groups: AdminGroup[]; initialGroup: number }>()
const emit = defineEmits<{ close: []; saved: [id: number] }>()
const { t } = useI18n()
const label = (key: string, values: Record<string, number | string> = {}) => t(`admin.accounts.routing.${key}`, values)
const app = useAppStore()
const options = computed(() => props.groups.map(g => ({ value: g.id, label: g.name })))
const groupID = ref(props.groups.find(g => g.id === props.initialGroup)?.id ?? props.groups[0]?.id)
const rule = ref<AccountRoutingRule & { cache_filter: AccountCacheFilterRule }>()
const loading = ref(false)
const saving = ref(false)
const error = ref('')
const targets = ref<number[]>([])
const cacheFilters = ref<AccountCacheFilterStatus[]>([])
const cacheFilterError = ref('')
const releasing = ref<number | null>(null)
const gates = [
  { key: 'max_ttft_seconds', op: '≤', unit: 'seconds', max: 600, step: 0.01, initial: 5 },
  { key: 'min_success_pct', op: '≥', unit: 'percent', max: 100, step: 0.01, initial: 90 },
  { key: 'min_cache_pct', op: '≥', unit: 'percent', max: 100, step: 0.01, initial: 80 },
  { key: 'min_attempts', op: '≥', unit: 'attempts', max: null, step: 1, initial: 20 }
] as const
type Gate = typeof gates[number]['key']
const active = reactive({ max_ttft_seconds: true, min_success_pct: true, min_cache_pct: true, min_attempts: true })
const windowError = computed(() => {
  const r = rule.value
  if (!r) return ''
  if (!Number.isInteger(r.window_requests) || r.window_requests < 1 || r.window_requests > 1000 ||
      !Number.isInteger(r.window_minutes) || r.window_minutes < 1 || r.window_minutes > 1440) return label('windowRange')
  if ((active.min_attempts && r.min_attempts > r.window_requests) ||
      (r.trial_enabled && active.min_cache_pct && r.min_followup_samples > r.window_requests)) return label('windowTooSmall')
  return ''
})
const cacheWindows = {
  minutes: { min: 1, max: 1440, initial: 30 },
  requests: { min: 80, max: 100000, initial: 1000 }
}
const cacheRange = computed(() => cacheWindows[rule.value?.cache_filter.window_mode ?? 'minutes'])
function resetCacheSize() {
  if (rule.value) rule.value.cache_filter.window_size = cacheRange.value.initial
}
function toggleGate(key: Gate) {
  active[key] = !active[key]
  if (key === 'min_attempts' && !active[key] && rule.value) rule.value.trial_enabled = false
}
const gateName = (key: Gate) => label(key === 'min_cache_pct' && rule.value?.trial_enabled ? 'followupRate' : key)
const formula = computed(() => {
  const current = rule.value
  if (!current) return ''
  const parts = gates.filter(g => active[g.key]).map(g =>
    `${gateName(g.key)} ${g.op} ${current[g.key]} ${label(g.unit)}`
  )
  if (current.trial_enabled && active.min_cache_pct) parts.push(label('followupMinimum', { n: current.min_followup_samples }))
  return parts.join(label('and')) || label('all')
})
let request = 0
async function load() {
  const seq = ++request
  rule.value = undefined
  targets.value = []
  cacheFilters.value = []
  cacheFilterError.value = ''
  error.value = ''
  if (!groupID.value) return
  loading.value = true
  try {
    const selectedGroup = groupID.value
    const { rule: saved } = await adminAPI.accounts.getAccountRoutingRule(selectedGroup)
    if (seq !== request) return
    const mode = saved.cache_filter?.window_mode ?? 'minutes'
    const cache_filter: AccountCacheFilterRule = {
      enabled: saved.cache_filter?.enabled ?? false,
      window_mode: mode,
      window_size: saved.cache_filter?.window_size ?? cacheWindows[mode].initial
    }
    const draft = {
      ...saved, cache_filter, trial_pct: saved.trial_pct || 5,
      min_followup_samples: saved.min_followup_samples ?? 10, trial_cooldown_minutes: saved.trial_cooldown_minutes ?? 10
    }
    for (const g of gates) {
      active[g.key] = saved[g.key] > 0
      if (!active[g.key]) draft[g.key] = g.initial
    }
    rule.value = draft
    void loadCacheFilters()
  } catch (err) {
    if (seq === request) error.value = extractApiErrorMessage(err, label('loadError'))
  } finally {
    if (seq === request) loading.value = false
  }
}
watch(groupID, load, { immediate: true })
watch(options, list => { if (!groupID.value && list.length) groupID.value = list[0].value })

async function save() {
  if (!rule.value || !groupID.value || saving.value || windowError.value) return
  const payload = { ...rule.value, cache_filter: { ...rule.value.cache_filter } }
  const { min, max, initial } = cacheRange.value
  const filter = payload.cache_filter
  if (!filter.enabled && (!Number.isInteger(filter.window_size) || filter.window_size < min || filter.window_size > max)) {
    filter.window_size = initial
  }
  for (const g of gates) if (!active[g.key]) payload[g.key] = 0
  // Hidden inputs may contain an unfinished edit.
  const validCount = (n: number, max: number) => Number.isInteger(n) && n >= 1 && n <= max
  if (!payload.trial_enabled) {
    if (!(payload.trial_pct >= 0.01 && payload.trial_pct <= 100)) payload.trial_pct = 5
    if (!validCount(payload.trial_cooldown_minutes, 10)) payload.trial_cooldown_minutes = 10
  }
  if ((!payload.trial_enabled || !active.min_cache_pct) && !validCount(payload.min_followup_samples, 1000000)) {
    payload.min_followup_samples = 10
  }
  saving.value = true
  error.value = ''
  const ids = [groupID.value, ...targets.value]
  const completed: number[] = []
  try {
    for (const id of ids) {
      await adminAPI.accounts.updateAccountRoutingRule(id, payload)
      completed.push(id)
      emit('saved', id)
    }
    app.showSuccess(label('saved', { n: completed.length }))
    emit('close')
  } catch (err) {
    targets.value = targets.value.filter(id => !completed.includes(id))
    error.value = label('saveError', { n: completed.length }) + ' ' + extractApiErrorMessage(err, '')
  } finally {
    saving.value = false
  }
}

async function loadCacheFilters() {
  const group = groupID.value
  if (!group || !adminAPI.accounts.getAccountCacheFilters) return
  cacheFilterError.value = ''
  try {
    const { items } = await adminAPI.accounts.getAccountCacheFilters(group)
    if (group === groupID.value) cacheFilters.value = items
  } catch (err) {
    if (group === groupID.value) cacheFilterError.value = extractApiErrorMessage(err, label('cacheFilterLoadError'))
  }
}

async function releaseCacheFilter(entry: AccountCacheFilterStatus) {
  const group = groupID.value
  if (!group || releasing.value !== null || !adminAPI.accounts.releaseAccountCacheFilter) return
  releasing.value = entry.user_id
  cacheFilterError.value = ''
  try {
    await adminAPI.accounts.releaseAccountCacheFilter(group, entry)
    await loadCacheFilters()
  } catch (err) {
    cacheFilterError.value = extractApiErrorMessage(err, label('cacheFilterReleaseError'))
  } finally {
    releasing.value = null
  }
}
</script>

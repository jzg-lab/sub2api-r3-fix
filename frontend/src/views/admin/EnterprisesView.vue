<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { enterpriseAPI, type Partner } from '@/api/enterprise'
import { getAll } from '@/api/admin/groups'
import { list as listUsers, toggleStatus } from '@/api/admin/users'
import { useAppStore } from '@/stores/app'
import type { AdminGroup, AdminUser } from '@/types'

const { t } = useI18n()
const app = useAppStore()
const rows = ref<Partner[]>([])
const query = ref('')
let appliedQuery = ''
const statusTarget = ref<Partner>()
const cursors = ref([0])
const draft = ref<Partner>()
const groups = ref<AdminGroup[]>([])
const results = ref<AdminUser[]>([])
const email = ref('')
const busy = ref(false)
const loading = ref(false)
const failed = ref(false)
const error = ref('')
const invalidGroups = computed(() => draft.value?.group_ids.some(id => !groups.value.some(g => g.id === id)))
const discount = computed(() => {
  const rate = draft.value?.bonus_rate || 0
  return (100 * rate / (100 + rate)).toFixed(2) + '%'
})
let sequence = 0
async function load(reset = false) {
  if (reset) {
    cursors.value = [0]
    appliedQuery = query.value
  }
  const request = ++sequence
  loading.value = true
  failed.value = false
  try {
    const page = await enterpriseAPI.list(appliedQuery, cursors.value[cursors.value.length - 1] || 0)
    if (request === sequence) rows.value = page
  } catch {
    if (request === sequence) failed.value = true
  } finally {
    if (request === sequence) loading.value = false
  }
}
function page(next: boolean) {
  if (next) cursors.value.push(rows.value[49].user_id)
  else cursors.value.pop()
  void load()
}
async function changeStatus() {
  const row = statusTarget.value
  if (!row || busy.value) return
  busy.value = true
  try {
    const status = row.status === 'active' ? 'disabled' : 'active'
    await toggleStatus(row.user_id, status)
    row.status = status
    statusTarget.value = undefined
    app.showSuccess(t('enterprise.saved'))
  } catch { app.showError(t('enterprise.error')) }
  finally { busy.value = false }
}
async function open(row?: Partner) {
  email.value = ''
  results.value = []
  error.value = ''
  groups.value = []
  draft.value = row ? { ...row, group_ids: [...row.group_ids] } : {
    name: '', email: '', user_id: 0, bonus_rate: 0, revision: 0, group_ids: [],
    api_enabled: false, has_token: false, balance: '0', status: 'active'
  }
  busy.value = true
  try {
    groups.value = (await getAll()).filter(g => g.status === 'active' && g.subscription_type === 'standard' &&
      g.platform !== 'subscription' && g.platform !== 'composite')
  } catch { error.value = t('enterprise.retry') }
  finally { busy.value = false }
}
async function findUser() {
  if (!draft.value || busy.value || !email.value) return
  busy.value = true
  error.value = ''
  results.value = []
  try {
    const users = await listUsers(1, 10, { role: 'user', status: 'active', search: email.value })
    results.value = users.items.filter(u => !u.enterprise)
    if (!results.value.length) error.value = t('enterprise.empty')
  } catch { error.value = t('enterprise.retry') }
  finally { busy.value = false }
}
async function save() {
  if (busy.value || !draft.value?.user_id || !draft.value.group_ids.length) return
  busy.value = true
  error.value = ''
  try {
    await enterpriseAPI.save(draft.value)
    draft.value = undefined
    app.showSuccess(t('enterprise.saved'))
    await load(true)
  } catch (e) {
    const reason = (e as { reason?: string }).reason
    error.value = t(reason === 'ENTERPRISE_HISTORY' ? 'enterprise.history' : reason === 'ENTERPRISE_CHANGED' ? 'enterprise.changed' : 'enterprise.error')
  } finally { busy.value = false }
}
onMounted(() => load())
</script>

<template>
  <AppLayout>
    <div class="mx-auto max-w-6xl space-y-5 text-gray-900 dark:text-gray-100">
      <header class="flex flex-wrap items-center justify-between gap-4">
        <h1 class="text-2xl font-semibold">{{ t('enterprise.title') }}</h1>
        <button class="btn btn-primary" @click="open()">+ {{ t('enterprise.new') }}</button>
      </header>
      <form class="flex gap-2" @submit.prevent="load(true)">
        <input v-model.trim="query" type="search" class="input min-w-0 max-w-md" :placeholder="t('enterprise.search')" :aria-label="t('enterprise.search')" maxlength="100" />
        <button class="btn btn-secondary shrink-0 whitespace-nowrap" :disabled="loading">{{ t('common.search') }}</button>
      </form>
      <p v-if="failed" role="alert">{{ t('enterprise.retry') }}</p>
      <p v-else-if="loading" role="status">{{ t('common.loading') }}</p>
      <p v-else-if="!rows.length" class="card p-10 text-center">{{ t('enterprise.empty') }}</p>
      <div v-else class="card divide-y divide-gray-200 dark:divide-dark-700">
        <article v-for="row in rows.slice(0, 50)" :key="row.user_id" class="grid grid-cols-2 items-center gap-4 p-5 text-sm lg:grid-cols-[2fr_1fr_1fr_1fr_auto]">
          <div class="col-span-2 min-w-0 break-all lg:col-span-1">
            <strong class="text-base">{{ row.name }}</strong>
            <p class="mt-1 text-gray-500 dark:text-gray-400">{{ row.email }} · #{{ row.user_id }}</p>
          </div>
          <div>{{ t('enterprise.rate') }} <strong>+{{ row.bonus_rate }}%</strong><p>{{ t('enterprise.count', { n: row.group_ids.length }) }}</p></div>
          <div>{{ t('enterprise.balance') }}<p class="break-all font-mono">${{ row.balance }}</p></div>
          <div>{{ t(row.status === 'active' ? 'enterprise.active' : 'enterprise.inactive') }}<p>API · {{ t(row.api_enabled ? 'enterprise.on' : 'enterprise.off') }}</p></div>
          <div class="flex flex-wrap justify-end gap-2">
            <button v-if="row.status === 'active'" class="btn btn-secondary" @click="open(row)">{{ t('common.edit') }}</button>
            <button class="btn btn-secondary" @click="statusTarget = row">{{ t(row.status === 'active' ? 'enterprise.pause' : 'enterprise.resume') }}</button>
          </div>
        </article>
      </div>
      <div v-if="rows.length > 50 || cursors.length > 1" class="flex justify-end gap-2">
        <button class="btn btn-secondary" :disabled="loading || cursors.length === 1" @click="page(false)">{{ t('enterprise.prev') }}</button>
        <button class="btn btn-secondary" :disabled="loading || rows.length <= 50" @click="page(true)">{{ t('enterprise.more') }}</button>
      </div>
      <BaseDialog :show="!!statusTarget" :title="t(statusTarget?.status === 'active' ? 'enterprise.pause' : 'enterprise.resume')" width="narrow" @close="!busy && (statusTarget = undefined)">
        <template v-if="statusTarget">
          <strong class="break-all">{{ statusTarget.name }} · #{{ statusTarget.user_id }}</strong>
          <p class="mt-2">{{ t(statusTarget.status === 'active' ? 'enterprise.pauseInfo' : 'enterprise.resumeInfo') }}</p>
          <div class="mt-5 flex justify-end gap-2">
            <button class="btn btn-secondary" :disabled="busy" @click="statusTarget = undefined">{{ t('common.cancel') }}</button>
            <button class="btn btn-primary" :disabled="busy" @click="changeStatus">{{ t(statusTarget.status === 'active' ? 'enterprise.pause' : 'enterprise.resume') }}</button>
          </div>
        </template>
      </BaseDialog>
      <BaseDialog :show="!!draft" :title="t(draft?.revision ? 'enterprise.edit' : 'enterprise.new')" width="wide" @close="!busy && (draft = undefined)">
        <form v-if="draft" class="space-y-4 text-sm" @submit.prevent="save">
          <fieldset :disabled="busy" class="min-w-0 space-y-4">
            <p v-if="!draft.revision" class="text-gray-500 dark:text-gray-400">{{ t('enterprise.fresh') }}</p>
            <label class="block">{{ t('enterprise.name') }}<input v-model.trim="draft.name" required maxlength="100" class="input mt-1" /></label>
            <div v-if="!draft.revision && !draft.user_id">
              <label for="partner-user">{{ t('enterprise.account') }}</label>
              <div class="mt-1 flex gap-2">
                <input id="partner-user" v-model.trim="email" :placeholder="t('enterprise.select')" class="input min-w-0" @keydown.enter.prevent="findUser" @input="results = []" />
                <button class="btn btn-secondary shrink-0 whitespace-nowrap" type="button" :disabled="!email" @click="findUser">{{ t('common.search') }}</button>
              </div>
              <button v-for="u in results" :key="u.id" type="button" class="btn btn-secondary mt-1 block w-full break-all" @click="draft.user_id = u.id; draft.email = u.email">{{ u.email }} · #{{ u.id }}</button>
            </div>
            <div v-else class="break-all">{{ t('enterprise.account') }} · {{ draft.email }} (#{{ draft.user_id }})
              <button v-if="!draft.revision" type="button" class="btn btn-secondary" @click="draft.user_id = 0">{{ t('common.edit') }}</button>
            </div>
            <div class="rounded-xl bg-gray-50 p-4 dark:bg-dark-800">
              <div class="flex flex-wrap items-center gap-3">
                <label>{{ t('enterprise.rate') }} <input v-model.number="draft.bonus_rate" class="input !inline-block !w-24" type="number" min="0" max="100" step="0.01" required /> %</label>
                <span>{{ t('enterprise.effective') }} <strong>{{ discount }}</strong></span>
              </div>
              <p class="mt-2 text-xs">{{ t('enterprise.rateInfo') }}</p>
            </div>
            <fieldset>
              <legend class="font-semibold">{{ t('enterprise.access') }}</legend>
              <p class="my-2 text-xs">{{ t('enterprise.accessHint') }}</p>
              <div class="grid max-h-60 gap-2 overflow-auto sm:grid-cols-2">
                <label v-for="group in groups" :key="group.id" class="flex items-center gap-2 rounded-lg border border-gray-200 p-3 dark:border-dark-700">
                  <input v-model="draft.group_ids" type="checkbox" :value="group.id" />
                  <span class="min-w-0 break-all">{{ group.name }}</span><span class="ml-auto">{{ group.rate_multiplier }}×</span>
                </label>
              </div>
              <p v-if="!groups.length && !busy">{{ t('enterprise.noGroup') }}</p>
              <button v-if="invalidGroups && !busy && groups.length" type="button" class="btn btn-secondary" @click="draft.group_ids = draft.group_ids.filter(id => groups.some(g => g.id === id))">{{ t('enterprise.clearInactive') }}</button>
            </fieldset>
            <label class="flex gap-2"><input v-model="draft.api_enabled" type="checkbox" />{{ t('enterprise.enable') }}</label>
            <p v-if="draft.has_token && !draft.api_enabled" class="text-amber-700 dark:text-amber-300">{{ t('enterprise.disableHint') }}</p>
          </fieldset>
          <p v-if="error" role="alert" class="text-red-600 dark:text-red-400">{{ error }}</p>
          <div class="flex justify-end gap-2">
            <button type="button" class="btn btn-secondary" :disabled="busy" @click="draft = undefined">{{ t('common.cancel') }}</button>
            <button class="btn btn-primary" :disabled="busy || !draft.user_id || !draft.name || !draft.group_ids.length || invalidGroups">{{ t('common.save') }}</button>
          </div>
        </form>
      </BaseDialog>
    </div>
  </AppLayout>
</template>

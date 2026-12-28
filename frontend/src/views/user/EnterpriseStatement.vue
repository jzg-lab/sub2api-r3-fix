<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { enterpriseAPI, type EnterpriseReceipt, type EnterpriseCredit } from '@/api/enterprise'

const { t, locale } = useI18n()
const now = new Date()
const day = ref(new Date(now.getTime() - now.getTimezoneOffset() * 60000).toISOString().slice(0, 10))
const tab = ref<'usage' | 'credits'>('usage')
const summary = ref<{ requests: number; actual_cost: string }>()
const usage = ref<EnterpriseReceipt[]>([])
const credits = ref<EnterpriseCredit[]>([])
const cursors = ref(['0'])
const next = ref('')
const failed = ref(false)
const busy = ref(false)
let sequence = 0
async function load(reset = false, paging = false) {
  const request = ++sequence
  if (reset) cursors.value = ['0']
  const cursor = cursors.value[cursors.value.length - 1] || '0'
  const start = new Date(day.value + 'T00:00:00')
  const end = new Date(start)
  end.setDate(end.getDate() + 1)
  usage.value = []
  credits.value = []
  if (!paging) summary.value = undefined
  next.value = ''
  failed.value = false
  busy.value = true
  try {
    const period = { start: start.toISOString(), end: end.toISOString() }
    if (tab.value === 'usage') {
      const [page, totals] = await Promise.all([enterpriseAPI.usage(period, cursor), summary.value ?? enterpriseAPI.summary(period)])
      if (request !== sequence) return
      summary.value = totals
      usage.value = page.items.slice(0, 50)
      if (page.items.length > 50) next.value = page.items[49].id
    } else {
      const page = await enterpriseAPI.credits(period, cursor)
      if (request !== sequence) return
      credits.value = page.items.slice(0, 50)
      if (page.items.length > 50) next.value = page.items[49].id
    }
  } catch { if (request === sequence) failed.value = true }
  finally { if (request === sequence) busy.value = false }
}
defineExpose({ reload: () => load() })
watch([day, tab], () => load(true), { immediate: true })
function page(forward: boolean) {
  if (forward) cursors.value.push(next.value)
  else cursors.value.pop()
  void load(false, true)
}
</script>

<template>
  <section class="space-y-4 text-sm">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex gap-2">
        <button v-for="kind in (['usage', 'credits'] as const)" :key="kind" class="btn" :class="tab === kind ? 'btn-primary' : 'btn-secondary'" :aria-pressed="tab === kind" @click="tab = kind">{{ t('enterprise.' + kind) }}</button>
      </div>
      <label>{{ t('enterprise.day') }} <input v-model="day" class="input !w-auto" type="date" required /></label>
    </div>
    <p v-if="busy" role="status">{{ t('common.loading') }}</p>
    <p v-else-if="failed" role="alert">{{ t('enterprise.retry') }} <button class="btn btn-secondary" @click="load()">{{ t('common.refresh') }}</button></p>
    <template v-else>
      <div v-if="summary" class="flex flex-wrap gap-x-8 gap-y-2">
        <span>{{ t('enterprise.requests') }} · {{ summary.requests }}</span>
        <span>{{ t('enterprise.cost') }} · <strong class="font-mono">${{ summary.actual_cost }}</strong></span>
      </div>
      <div class="card divide-y divide-gray-200 px-4 dark:divide-dark-700">
        <details v-for="u in usage" :key="u.id" class="py-4">
          <summary class="cursor-pointer break-all">
            <span class="float-right pl-2 font-mono">${{ u.actual_cost }}</span>
            {{ new Date(u.settled_at).toLocaleTimeString(locale) }} · <strong>{{ u.model }}</strong>
          </summary>
          <div class="mt-3 grid gap-2 break-all text-gray-600 dark:text-gray-300 sm:grid-cols-2">
            <span>{{ t('enterprise.receipt') }} #{{ u.id }} · {{ u.request_id }}</span>
            <span>{{ t('enterprise.groups') }} #{{ u.group_id }} · {{ u.rate_multiplier }}× · API Key #{{ u.api_key_id }}</span>
            <span>{{ t('enterprise.inputOutput') }} · {{ u.input_tokens }} / {{ u.output_tokens }}</span>
            <span>{{ t('enterprise.cached') }} · {{ u.cache_read_tokens }} / {{ u.cache_creation_tokens }}</span>
            <span v-if="u.external_user_id">external_user_id · {{ u.external_user_id }}</span>
            <span v-if="u.external_project_id">external_project_id · {{ u.external_project_id }}</span>
            <span v-if="u.external_order_id">external_order_id · {{ u.external_order_id }}</span>
          </div>
        </details>
        <article v-for="c in credits" :key="c.id" class="grid gap-2 py-4 sm:grid-cols-3">
          <span>{{ new Date(c.created_at).toLocaleTimeString(locale) }} · {{ t('enterprise.' + c.kind) }}</span>
          <span>{{ t('enterprise.amount') }} · ${{ c.amount }}</span>
          <span>{{ t('enterprise.rate') }} · ${{ c.bonus }}</span>
        </article>
        <p v-if="!usage.length && !credits.length" class="py-10 text-center">{{ t('enterprise.noData') }}</p>
      </div>
      <div v-if="cursors.length > 1 || next" class="flex justify-end gap-2">
        <button class="btn btn-secondary" :disabled="cursors.length === 1" @click="page(false)">{{ t('enterprise.prev') }}</button>
        <button class="btn btn-secondary" :disabled="!next" @click="page(true)">{{ t('enterprise.more') }}</button>
      </div>
    </template>
  </section>
</template>

<template>
  <div class="space-y-5">
    <header class="flex flex-wrap items-start justify-between gap-3">
      <div>
        <h1 class="text-xl font-semibold">{{ item.title }} · {{ t('activities.report') }}</h1>
        <p class="mt-1 text-sm text-gray-500 dark:text-dark-300">{{ t('activities.reportIntro') }}</p>
      </div>
      <div class="flex flex-wrap gap-2">
        <RouterLink class="btn btn-secondary" :to="{ path: '/admin/risk-control/calls', query: { campaign: item.id } }">
          <Icon name="shield" size="sm" />{{ t('callRisk.link') }}
        </RouterLink>
        <button class="btn btn-secondary" :disabled="busy" @click="emit('close')"><Icon name="arrowLeft" size="sm" />{{ t('activities.back') }}</button>
      </div>
    </header>
    <p v-if="notice" role="status" class="text-sm text-emerald-700 dark:text-emerald-300">{{ notice }}</p>
    <p v-if="problem && !review" role="alert" class="text-sm text-red-600">{{ problem }} <button class="underline" @click="load(page)">{{ t('activities.retry') }}</button></p>
    <p v-if="!report && busy" role="status">{{ t('activities.loading') }}</p>
    <template v-if="report">
      <p v-if="report.metrics.daily_budget" class="text-sm tabular-nums">{{ t('activities.dailyUsage', {
        amount: tokens(report.metrics.daily_committed ?? 0, locale), limit: tokens(report.metrics.daily_budget, locale)
      }) }}</p>
      <section class="card grid grid-cols-2 gap-5 p-5 sm:grid-cols-4 lg:grid-cols-5">
        <div v-for="key in metrics" :key="key">
          <div class="text-xs text-gray-500 dark:text-dark-300">{{ t('activities.metrics.' + key) }}</div>
          <div :title="report.metrics[key].toLocaleString(locale)" class="mt-1 break-words text-xl font-semibold tabular-nums" :class="{ 'text-amber-600 dark:text-amber-400': key === 'in_review' && report.metrics[key] > 0 }">
            {{ key === 'registrations' || key === 'converted' || key === 'in_review' || key === 'frozen' ? report.metrics[key].toLocaleString(locale) : tokens(report.metrics[key], locale) }}
          </div>
        </div>
        <div>
          <div class="text-xs text-gray-500 dark:text-dark-300">{{ t('activities.logTokens', { n: report.metrics.requests }) }}</div>
          <div class="mt-1 break-words text-xl font-semibold tabular-nums" :title="report.metrics.logged_tokens?.toLocaleString(locale)">{{ tokens(report.metrics.logged_tokens ?? 0, locale) }}</div>
        </div>
        <div>
          <div class="text-xs text-gray-500 dark:text-dark-300">{{ t('activities.costEstimate') }}</div>
          <div class="mt-1 break-words text-xl font-semibold tabular-nums">{{ report.metrics.estimated_cost_usd?.toLocaleString(locale, { maximumFractionDigits: 8 }) ?? '—' }}</div>
        </div>
        <div class="col-span-full space-y-1 text-xs leading-relaxed text-gray-500 dark:text-dark-300">
          <p>{{ t('activities.costHint', { fallback: report.metrics.price_fallbacks ?? 0 }) }}</p>
          <p v-if="report.metrics.zero_token_requests" class="text-amber-700 dark:text-amber-300">{{ t('activities.unmetered', { n: report.metrics.zero_token_requests }) }}</p>
          <p v-if="report.metrics.inconsistent_usage" class="text-amber-700 dark:text-amber-300">{{ t('activities.meter.review', { n: report.metrics.inconsistent_usage }) }}</p>
          <p v-if="excess > 0" class="text-amber-700 dark:text-amber-300">{{ t('activities.logExcess', { n: excess.toLocaleString(locale) }) }}</p>
        </div>
        <template v-if="report.metrics.settled_tokens != null">
          <p class="col-span-full text-xs text-gray-500 dark:text-dark-300">{{ t('activities.meter.history') }}</p>
          <div v-for="key in settlement" :key="key">
            <p class="text-xs text-gray-500 dark:text-dark-300">{{ t('activities.meter.' + key) }} · Token</p>
            <p class="mt-1 break-words font-semibold tabular-nums">{{ (report.metrics[key] || 0).toLocaleString(locale) }}</p>
          </div>
        </template>
      </section>
      <section v-if="report.large_invites?.length" class="card space-y-3 p-5">
        <h2 class="font-semibold">{{ t('activities.largeInvites') }}</h2>
        <p class="text-xs leading-5 text-gray-500 dark:text-dark-300">{{ t('activities.largeHint') }}</p>
        <div class="overflow-x-auto">
          <table class="w-full whitespace-nowrap text-right text-sm tabular-nums">
            <thead class="text-xs text-gray-500 dark:text-dark-300">
              <tr><th scope="col" class="text-left">{{ t('activities.inviterAccount') }}</th>
                <th v-for="field in inviteFields" :key="field" class="px-2 py-2" scope="col">{{ t('activities.volume.' + field) }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in report.large_invites" :key="row.inviter_id" class="border-t border-gray-100 dark:border-dark-700">
                <th scope="row" class="text-left"><button class="font-semibold text-primary-600 hover:underline dark:text-primary-400" :disabled="busy" @click="lookup(row.inviter_id)">#{{ row.inviter_id }}</button></th>
                <td v-for="field in inviteFields" :key="field" class="px-2 py-2" :class="{ 'font-semibold text-amber-600 dark:text-amber-400': (field === 'related' || field === 'in_review') && row[field] }">{{ row[field] }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
      <div v-if="report.metrics.risks.length" class="flex flex-wrap gap-2 text-xs">
        <div v-for="r of report.metrics.risks" :key="r.risk" class="rounded-lg bg-amber-50 px-3 py-2 text-amber-900 dark:bg-amber-900/30 dark:text-amber-200">
          {{ t('activities.risk.' + r.risk) }} · {{ t('activities.riskCounts', { ...r }) }}
        </div>
      </div>
      <section class="card space-y-4 p-4 sm:p-5">
        <form class="flex flex-wrap items-center justify-between gap-3" @submit.prevent="load(1)">
          <h2 class="font-semibold">{{ t('activities.participants') }}</h2>
          <div class="flex flex-wrap items-center gap-2">
            <select v-model="state" class="input !w-auto" :disabled="busy" :aria-label="t('activities.participants')" @change="load(1)">
              <option value="">{{ t('activities.allMembers') }}</option>
              <option v-for="name of ['review', 'pending', 'approved', 'rejected']" :key="name" :value="name">{{ t('activities.member.' + name) }}</option>
            </select>
            <input v-model.number="userID" class="input !w-32" type="number" step="1" min="1" :placeholder="t('activities.filterID')" :aria-label="t('activities.filterID')" />
            <button type="submit" class="btn btn-secondary" :disabled="busy">{{ t('activities.search') }}</button>
          </div>
        </form>
        <p v-if="!report.members.length" class="py-8 text-center text-sm text-gray-500 dark:text-dark-300">{{ t('activities.noMembers') }}</p>
        <article v-for="row of report.members" :key="row.user_id" class="space-y-3 border-t border-gray-100 pt-4 text-sm dark:border-dark-700">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div class="space-y-1">
              <div class="flex flex-wrap items-center gap-2">
                <strong>{{ t('activities.user', { id: row.user_id }) }}</strong>
                <span class="badge" :class="row.state === 'approved' ? 'badge-success' : 'badge-gray'">{{ t('activities.member.' + row.state) }}</span>
                <span v-if="row.risk" class="font-medium text-amber-700 dark:text-amber-300">{{ t('activities.risk.' + row.risk) }}</span>
                <span v-if="row.method">{{ t('activities.method.' + row.method) }}</span>
              </div>
              <p class="text-xs leading-relaxed text-gray-500 dark:text-dark-300">
                {{ displayTime(row.applied_at || row.joined_at) }} ·
                <button v-if="row.inviter_id" class="underline" @click="lookup(row.inviter_id)">{{ t('activities.invitedBy', { id: row.inviter_id }) }}</button>
                {{ t('activities.association', { network: row.same_network, device: row.same_device }) }}
              </p>
            </div>
            <div v-if="row.state === 'review'" class="flex gap-2">
              <button class="btn btn-secondary btn-sm" :disabled="busy" @click="prepare(row.user_id, 'reject')">{{ t('activities.operation.reject') }}</button>
              <button class="btn btn-primary btn-sm" :disabled="busy || item.phase === 'paused'" @click="prepare(row.user_id, 'approve', undefined, row.risk)">{{ t('activities.operation.approve') }}</button>
            </div>
          </div>
          <div v-for="lot in row.grants" :key="lot.id" class="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-gray-50 px-3 py-2 text-xs dark:bg-dark-800">
            <div class="leading-6">
              {{ t('activities.lot', { id: lot.id }) }} · {{ t('activities.kinds.' + lot.kind) }} · {{ t('activities.grant.' + lot.state) }}
              · {{ lot.used.toLocaleString(locale) }} / {{ lot.tokens.toLocaleString(locale) }} Token
              <span v-if="lot.expires_at"> · {{ t('activities.expires', { time: displayTime(lot.expires_at) }) }}</span>
            </div>
            <div v-if="lot.state === 'active' || lot.state === 'frozen'" class="flex gap-4">
              <button class="underline" :disabled="busy" @click="prepare(row.user_id, lot.state === 'active' ? 'freeze' : 'unfreeze', lot.id)">
                {{ t('activities.operation.' + (lot.state === 'active' ? 'freeze' : 'unfreeze')) }}
              </button>
              <button class="text-red-600 disabled:opacity-40 dark:text-red-300" :disabled="busy || lot.held > 0" @click="prepare(row.user_id, 'revoke', lot.id)">{{ t('activities.operation.revoke') }}</button>
            </div>
          </div>
        </article>
        <footer class="flex flex-wrap items-center justify-end gap-3 text-xs">
          <span class="mr-auto">{{ t('activities.pages', { page, count: report.total }) }}</span>
          <button class="btn btn-secondary btn-sm" :disabled="busy || page <= 1" @click="load(page - 1)">{{ t('activities.previous') }}</button>
          <button class="btn btn-secondary btn-sm" :disabled="busy || page * 20 >= report.total" @click="load(page + 1)">{{ t('activities.next') }}</button>
        </footer>
      </section>
      <section class="card space-y-4 p-5 text-sm">
        <h2 class="font-semibold">{{ t('activities.reviews') }}</h2>
        <p v-if="!report.reviews.length" class="text-gray-500 dark:text-dark-300">{{ t('activities.noReviews') }}</p>
        <div v-for="r of report.reviews" :key="r.id" class="space-y-1 border-t border-gray-100 pt-3 dark:border-dark-700">
          <div class="text-xs text-gray-500 dark:text-dark-300">
            {{ displayTime(r.created_at) }} · {{ t('activities.reviewer', { id: r.reviewer_id }) }} · {{ t('activities.record', { id: r.id }) }}
          </div>
          <p class="break-words">{{ t('activities.user', { id: r.user_id }) }} <span v-if="r.grant_id">{{ t('activities.lot', { id: r.grant_id }) }}</span>
            · <strong>{{ t('activities.operation.' + r.decision) }}</strong>
            <span v-if="r.warning_kind"> · {{ t('callRisk.warned') }} · {{ t('callRisk.' + r.warning_kind) }}</span>
            · {{ r.reason }}</p>
        </div>
      </section>
    </template>
    <BaseDialog :show="!!review" :title="review ? t('activities.decisionText', { id: review.user_id, action: t('activities.operation.' + review.decision) }) : ''" @close="cancel">
      <form v-if="review" class="space-y-4 text-sm" @submit.prevent="submit">
        <p v-if="override" class="font-medium text-amber-700 dark:text-amber-300">{{ t('activities.override') }}</p>
        <p v-if="review.decision === 'revoke'" class="font-medium text-red-600">{{ t('activities.revokeHint') }}</p>
        <p v-if="review.grant_id">{{ t('activities.lot', { id: review.grant_id }) }}</p>
        <label class="block">{{ t('activities.reason') }}
          <textarea v-model.trim="review.reason" class="input mt-2" :placeholder="t('activities.reasonHint')" rows="4" maxlength="500" required :disabled="busy" />
        </label>
        <p v-if="problem" role="alert" class="text-red-600">{{ problem }}</p>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary" :disabled="busy" @click="cancel">{{ t('activities.back') }}</button>
          <button type="submit" class="btn btn-primary" :disabled="busy || !review.reason.trim()">{{ t('activities.operation.' + review.decision) }}</button>
        </div>
      </form>
    </BaseDialog>
    <TotpStepUpDialog :controller="stepUp" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { activityAPI, type Activity, type ActivityReport, type Decision, type Review } from '@/api/activities'
import { isStepUpCancelled, useStepUp } from '@/composables/useStepUp'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import { displayTime, tokens } from './format'

const props = defineProps<{ item: Activity; initialUser?: number }>()
const emit = defineEmits<{ close: [] }>()
const { t, locale } = useI18n()
const inviteFields = ['registrations', 'recent', 'approved', 'in_review', 'related'] as const
const metrics = ['registrations', 'converted', 'in_review', 'frozen', 'issued', 'reserved', 'available', 'used'] as const
const settlement = ['settled_tokens', 'saved_tokens', 'due_tokens', 'debited_tokens', 'shortfall_tokens'] as const
const excess = computed(() => {
  const m = report.value?.metrics
  return m ? m.log_excess ?? m.logged_tokens - m.used : 0
})
const stepUp = useStepUp()
const report = ref<ActivityReport>()
const review = ref<Review>()
const state = ref('')
const page = ref(1)
const userID = ref<number | ''>(props.initialUser ?? '')
const problem = ref('')
const notice = ref('')
const busy = ref(false)
const override = ref(false)

async function load(n: number) {
  if (busy.value) return
  busy.value = true
  problem.value = ''
  try {
    const data = await activityAPI.report(props.item.id, n, state.value, userID.value || undefined)
    report.value = data
    page.value = n
  } catch (e) { problem.value = (e as { message?: string }).message || t('activities.loadError') }
  finally { busy.value = false }
}
function lookup(id: number) {
  userID.value = id
  state.value = ''
  void load(1)
}
function prepare(user_id: number, decision: Decision, grant_id?: number, risk?: string) {
  notice.value = problem.value = ''
  override.value = !!risk && risk !== 'manual' && decision === 'approve'
  review.value = { user_id, decision, grant_id, reason: '' }
}
function cancel() {
  if (busy.value) return
  review.value = undefined
  problem.value = ''
}
async function submit() {
  if (busy.value || !review.value?.reason.trim()) return
  busy.value = true
  problem.value = ''
  const data = { ...review.value }
  try {
    await stepUp.run(() => activityAPI.decide(props.item.id, data))
    review.value = undefined
    notice.value = t('activities.reviewSaved')
  } catch (e) {
    if (!isStepUpCancelled(e)) problem.value = (e as { message?: string }).message || t('activities.loadError')
    return
  } finally { busy.value = false }
  await load(page.value > 1 && report.value?.members.length === 1 ? page.value - 1 : page.value)
}
onMounted(() => load(1))
</script>

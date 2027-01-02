<template>
  <AppLayout>
    <ActivityReport v-if="reportItem" class="mx-auto max-w-7xl" :item="reportItem" :initial-user="reportUser" @close="closeReport" />
    <div v-else class="mx-auto max-w-7xl space-y-5">
      <header class="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 class="text-xl font-semibold">{{ draft ? t('activities.' + (source ? 'edit' : 'create')) : t('activities.campaigns') }}</h1>
          <p class="mt-1 max-w-3xl text-sm text-gray-500 dark:text-dark-300">{{ t('activities.' + (published ? (started ? 'liveHint' : 'upcomingHint') : 'adminHint')) }}</p>
        </div>
        <div class="flex flex-wrap gap-2">
          <button v-if="draft" class="btn btn-secondary" @click="editInvitation">{{ t('activities.letter.edit') }}</button>
          <template v-if="published">
            <button class="btn btn-secondary" @click="meterSection?.focus()">{{ t('activities.meter.title') }}</button>
            <button class="btn btn-secondary" @click="rewardSection?.focus()">{{ t('activities.rewardHours') }}</button>
          </template>
          <button v-if="draft" class="btn btn-secondary" :disabled="busy" @click="close">{{ t('activities.back') }}</button>
          <template v-else>
            <RouterLink class="btn btn-secondary" to="/admin/risk-control/calls">
              <Icon name="shield" size="sm" />{{ t('callRisk.link') }}
            </RouterLink>
            <button type="button" class="btn btn-secondary" :disabled="busy || compliance.shouldShow" @click="load">
              <Icon name="refresh" size="sm" />{{ t('activities.refresh') }}
            </button>
            <button class="btn btn-primary" :disabled="busy || !template" @click="open()">
              <Icon name="plus" size="sm" />{{ t('activities.create') }}
            </button>
          </template>
        </div>
      </header>

      <p v-if="notice" role="status" class="text-sm font-medium text-emerald-700 dark:text-emerald-300">{{ notice }}</p>
      <p v-if="problem && !draft" role="alert" class="text-sm text-red-600 dark:text-red-300">{{ problem }}</p>
      <template v-if="!draft">
        <div v-if="!items.length && !problem" class="card px-6 py-12 text-center">
          <p v-if="busy || compliance.shouldShow">{{ t('activities.loading') }}</p>
          <template v-else>
            <Icon class="mx-auto text-primary-500" name="gift" size="xl" />
            <p class="my-4 text-gray-600 dark:text-dark-300">{{ t('activities.noCampaigns') }}</p>
            <button class="btn btn-primary" @click="open()">{{ t('activities.useTemplate') }}</button>
          </template>
        </div>
        <article v-for="item of scheduledItems" :key="item.id" class="card grid items-center gap-4 p-5 xl:grid-cols-[minmax(0,1fr)_auto]">
          <div class="flex min-w-0 items-start gap-4">
            <div class="mini hidden shrink-0 rounded-lg sm:block" :data-theme="item.theme" />
            <div class="min-w-0 space-y-1.5">
              <div class="flex flex-wrap items-center gap-2">
                <h2 class="break-words text-lg font-semibold">{{ item.title }}</h2>
                <span class="badge" :class="item.phase === 'active' ? 'badge-success' : 'badge-gray'">{{ t('activities.phase.' + item.phase) }}</span>
                <span class="inline-flex items-center gap-1 text-xs font-medium" :class="item.hidden ? 'text-amber-700 dark:text-amber-300' : 'text-gray-500 dark:text-dark-300'">
                  <Icon :name="item.hidden ? 'eyeOff' : 'eye'" size="xs" />
                  {{ t('activities.' + (item.state === 'draft' ? 'onlyAdmin' : item.hidden ? 'hidden' : 'visible')) }}
                </span>
              </div>
              <p class="text-sm text-gray-500 dark:text-dark-300">{{ t('activities.window', { start: displayTime(item.starts_at), end: displayTime(item.ends_at) }) }}
                <button v-if="item.state !== 'draft' && item.phase !== 'ended'" class="ml-1 text-red-600 hover:underline dark:text-red-300" :disabled="busy" @click="prepareEarlyEnd(item)">{{ t('activities.endEarly') }}</button>
              </p>
              <p class="break-words text-sm">{{ item.group_name || t('activities.noGroup') }} · {{ t('activities.issued', { amount: tokens(item.issued, locale), budget: tokens(item.budget, locale) }) }}
                <button class="ml-2 text-primary-700 hover:underline dark:text-primary-300" :disabled="busy" @click="previewItem = item">{{ t('activities.preview') }}</button>
              </p>
            </div>
          </div>
          <div class="flex flex-wrap gap-2">
            <button v-if="item.state !== 'draft'" class="btn btn-secondary btn-sm" :disabled="busy" @click="visibilityItem = item">
              <Icon :name="item.hidden ? 'eye' : 'eyeOff'" size="sm" />{{ t('activities.' + (item.hidden ? 'show' : 'hide')) }}
            </button>
            <button v-if="item.state !== 'draft'" class="btn btn-secondary btn-sm" :disabled="busy" @click="reportItem = item">{{ t('activities.report') }}</button>
            <button class="btn btn-secondary btn-sm" :disabled="busy" @click="open(item, true)"><Icon name="copy" size="sm" />{{ t('activities.copy') }}</button>
            <template v-if="item.phase !== 'ended'">
              <button v-if="item.state !== 'draft'" class="btn btn-secondary btn-sm" :disabled="busy" @click="toggle(item)">{{ t('activities.' + (item.state === 'paused' ? 'resume' : 'pause')) }}</button>
              <button class="btn btn-primary btn-sm" :disabled="busy" @click="open(item)">{{ t('activities.' + (item.state === 'draft' ? 'editPublish' : 'adjust')) }}</button>
            </template>
          </div>
        </article>
        <EarlyEndDialog v-if="ending" :item="ending" :now="now" @close="ending = undefined" @confirm="endEarly" />
        <BaseDialog :show="!!previewItem" :title="t('activities.previewTitle')" width="wide" @close="previewItem = undefined">
          <div v-if="memberPreview" class="space-y-5">
            <ActivityCard :item="memberPreview" :mode="memberPreview.phase === 'active' ? 'discover' : 'row'" />
            <RewardRules :item="memberPreview" :show-overview="memberPreview.phase !== 'active'" />
          </div>
        </BaseDialog>
        <BaseDialog :show="!!visibilityItem" :title="t('activities.' + (visibilityItem?.hidden ? 'show' : 'hide'))" width="narrow" @close="visibilityItem = undefined">
          <p v-if="visibilityItem" class="text-sm leading-6">{{ t('activities.' + (visibilityItem.hidden ? 'showConfirm' : 'hideConfirm'), { title: visibilityItem.title }) }}</p>
          <ActivityCaptchaStatus :claim-aliyun="visibilityItem?.claim_aliyun" v-if="visibilityItem?.hidden && visibilityItem.phase !== 'ended'" />
          <template #footer>
            <button type="button" class="btn btn-secondary" @click="visibilityItem = undefined">{{ t('activities.back') }}</button>
            <button v-if="visibilityItem" type="button" class="btn btn-primary" :disabled="busy" @click="changeVisibility(visibilityItem)">{{ t('activities.' + (visibilityItem.hidden ? 'show' : 'hide')) }}</button>
          </template>
        </BaseDialog>
      </template>
      <form v-else class="grid items-start gap-5 xl:grid-cols-[minmax(0,1.3fr)_minmax(0,1fr)]" @submit.prevent="save('save')">
        <fieldset :disabled="busy" class="min-w-0 space-y-4">
          <section class="card space-y-4 p-5">
            <h2>{{ t('activities.basics') }}</h2>
            <label>{{ t('activities.name') }}<input v-model.trim="draft.title" class="input" required maxlength="60" /></label>
            <label>{{ t('activities.description') }}<textarea v-model.trim="draft.description" class="input" rows="2" maxlength="500" /></label>
            <div class="grid gap-3 sm:grid-cols-2">
              <label>{{ t('activities.theme') }}
                <select v-model="draft.theme" class="input">
                  <option v-for="name in themes" :key="name" :value="name">{{ t('activities.themes.' + name) }}</option>
                </select>
              </label>
              <label>{{ t('activities.group') }}
                <select v-model.number="draft.group_id" class="input" :disabled="committed > 0">
                  <option v-if="!published" :value="0">{{ t('activities.noGroup') }}</option>
                  <option v-for="group of groups" :key="group.id" :value="group.id">{{ group.name }}</option>
                </select>
              </label>
              <label>{{ t('activities.start') }}<input type="datetime-local" class="input" required :disabled="started" :value="beijing(draft.starts_at)" @input="draft.starts_at = fromBeijing(($event.target as HTMLInputElement).value)" /></label>
              <label>{{ t('activities.end') }}<input type="datetime-local" class="input" required :min="beijing(started && source ? source.ends_at : draft.starts_at)" :value="beijing(draft.ends_at)" @input="draft.ends_at = fromBeijing(($event.target as HTMLInputElement).value)" /></label>
            </div>
            <label class="space-x-2">
              <input v-model="draft.claim_aliyun" type="checkbox" :disabled="started" data-testid="claim-aliyun" />
              <span>{{ t('activities.claimOnly') }}</span>
            </label>
            <p v-if="draft.claim_aliyun" class="text-xs leading-5 text-gray-500 dark:text-dark-300">{{ t('activities.claimHint') }}</p>
            <label v-if="draft.claim_aliyun">{{ t('activities.previewUser') }}
              <input v-model.number="draft.preview_user_id" type="number" min="1" step="1" :max="Number.MAX_SAFE_INTEGER" class="input" />
              <span class="text-xs font-normal leading-5 text-gray-500 dark:text-dark-300">{{ t('activities.previewHint') }}</span>
            </label>
            <label>{{ t('activities.budget') }}
              <input v-model.number="draft.budget" required class="input" type="number" step="1" :min="Math.max(1, committed, started ? 0 : largestPair)" :max="Number.MAX_SAFE_INTEGER" />
              <span class="font-normal text-gray-500 dark:text-dark-300">{{ tokens(Number(draft.budget), locale) }} Token</span>
            </label>
            <p v-if="published" class="input-hint">{{ t('activities.commitments', { total: tokens(committed, locale), today: tokens(source?.daily_committed ?? 0, locale) }) }}</p>
            <label>
              <input type="checkbox" :checked="dailyEnabled" @change="toggleDaily" />
              {{ t('activities.dailyBudget') }}
            </label>
            <label v-if="dailyEnabled">{{ t('activities.dailyAmount') }}
              <input v-model.number="draft.daily_budget" class="input" type="number" required step="1"
                :min="largestPair" :max="draft.budget" />
              <span class="font-normal text-gray-500 dark:text-dark-300">{{ t('activities.dailyHint', { n: tokens(largestPair, locale) }) }}</span>
            </label>
          </section>
          <section ref="letterSection" tabindex="-1" class="card scroll-mt-24 space-y-3 p-5">
            <button type="button" class="flex w-full items-center justify-between font-semibold" :aria-expanded="showLetter" @click="showLetter = !showLetter">
              {{ t('activities.letter.edit') }}
              <Icon :name="showLetter ? 'chevronUp' : 'chevronDown'" size="sm" />
            </button>
            <template v-if="showLetter && preview && letterDefaults">
              <p class="input-hint">{{ t('activities.letter.hint') }}</p>
              <div class="grid items-start gap-4 md:grid-cols-[minmax(0,1fr)_40%]">
                <div class="min-w-0 space-y-3">
                  <label v-for="(limit, key) in invitationLimits" :key="key">
                    {{ t('activities.letter.' + key) }}
                    <input class="input" :data-letter="key" :maxlength="limit" :placeholder="letterDefaults[key]"
                      :value="draft.invitation?.[key]" @input="setLetter(key, ($event.target as HTMLInputElement).value)" />
                  </label>
                  <button type="button" class="btn btn-secondary btn-sm" @click="draft.invitation = {}">{{ t('activities.letter.reset') }}</button>
                </div>
                <InvitationShare :item="preview" class="sticky top-24" />
              </div>
            </template>
          </section>
          <p v-if="published" ref="meterSection" tabindex="-1" class="scroll-mt-24 rounded-xl bg-amber-50 p-3 text-sm text-amber-900 dark:bg-amber-950 dark:text-amber-100">
            {{ t('activities.currentMeter', { rule: meteringText(source?.metering, t) }) }}
          </p>
          <ActivityMeteringEditor v-model="draft.metering"
            :pair="Number(draft.rules.newcomer.tokens) + Number(draft.rules.inviter[0]?.tokens || 0)" />
          <fieldset ref="rewardSection" tabindex="-1" class="card min-w-0 scroll-mt-24 space-y-4 p-5">
            <p v-if="started" class="input-hint">{{ t('activities.durationHint') }}</p>
            <h2>{{ t('activities.newcomerReward') }}</h2>
            <div class="grid grid-cols-2 gap-3">
              <label>{{ t('activities.tokenCount') }}<input v-model.number="draft.rules.newcomer.tokens" :disabled="started" required class="input" type="number" min="1" step="1" /></label>
              <label>{{ t('activities.validity') }}<input v-model.number="draft.rules.newcomer.hours" required class="input" type="number" min="1" step="1" /></label>
            </div>
            <div class="flex flex-wrap items-center justify-between gap-2">
              <h2>{{ t('activities.ladder') }}</h2>
              <button v-if="!started" type="button" class="btn btn-secondary btn-sm" @click="startBatch">{{ t('activities.batch') }}</button>
            </div>
            <p class="text-sm text-gray-500 dark:text-dark-300">{{ t('activities.ladderHint') }}</p>
            <div v-if="milestones(draft.rules.inviter).length" class="flex flex-wrap gap-2">
              <span v-for="point of milestones(draft.rules.inviter)" :key="point.to" class="badge badge-gray">
                {{ t('activities.milestone', { count: point.to, amount: tokens(point.sum, locale) }) }}
              </span>
            </div>
            <div class="space-y-2" :class="{ 'max-h-[30rem] overflow-y-auto pr-1': draft.rules.inviter.length > 16 }">
              <div class="step-row sticky top-0 bg-white py-1 text-xs text-gray-500 dark:bg-dark-800 dark:text-dark-300">
                <span>#</span><span>{{ t('activities.gain') }}</span><span>{{ t('activities.validity') }}</span><span>{{ t('activities.total') }}</span>
              </div>
              <div v-for="(step, i) of draft.rules.inviter" :key="i" class="step-row text-sm">
                <span>{{ i + 1 }}</span>
                <input v-model.number="step.tokens" :disabled="started" class="input" type="number" min="1" step="1" required :aria-label="t('activities.gain') + (i + 1)" />
                <input v-model.number="step.hours" class="input" type="number" :min="i ? draft.rules.inviter[i-1].hours : 1" step="1" required :aria-label="t('activities.validity') + (i + 1)" />
                <span class="tabular-nums">{{ tokens(total(draft.rules.inviter.slice(0, i + 1)), locale) }}</span>
              </div>
            </div>
            <div v-if="!started" class="flex flex-wrap gap-2">
              <button type="button" class="btn btn-secondary btn-sm" :disabled="draft.rules.inviter.length >= 100" @click="addStep">{{ t('activities.addStep') }}</button>
              <button type="button" class="btn btn-secondary btn-sm" :disabled="draft.rules.inviter.length <= 1" @click="draft.rules.inviter.pop()">{{ t('activities.removeStep') }}</button>
            </div>
          </fieldset>
          <p class="text-sm leading-6 text-gray-500 dark:text-dark-300">{{ t('activities.groupHint') }}</p>
        </fieldset>
        <aside v-if="preview" class="min-w-0 space-y-4 xl:sticky xl:top-24">
          <h2>{{ t('activities.preview') }}</h2>
          <p v-if="!published" class="text-sm text-gray-500 dark:text-dark-300">{{ t('activities.privatePreview') }}</p>
          <ActivityCard :item="preview" />
          <button type="button" class="btn btn-secondary w-full" @click="showRules = true">{{ t('activities.view') }}</button>
        </aside>
        <div class="card sticky bottom-2 z-10 col-span-full flex flex-wrap items-center justify-end gap-3 p-3">
          <p v-if="problem" role="alert" class="mr-auto text-sm text-red-600 dark:text-red-300">{{ problem }}</p>
          <p v-else-if="!published && !draft.group_id" class="mr-auto text-sm text-gray-500 dark:text-dark-300">{{ t('activities.needGroup') }}</p>
          <button class="btn btn-secondary" :disabled="busy" type="submit">{{ t('activities.' + (published ? 'save' : 'saveDraft')) }}</button>
          <button v-if="!published && source" class="btn btn-primary" :disabled="busy || !draft.group_id" type="button" @click="confirmPublish">{{ t('activities.publish') }}</button>
        </div>
        <BaseDialog :show="showRules" :title="draft.title" width="wide" @close="showRules = false">
          <RewardRules v-if="preview" :item="preview" />
        </BaseDialog>
        <BaseDialog :show="publishing" :title="t('activities.confirm')" width="narrow" @close="publishing = false">
          <p class="text-sm leading-6">{{ t('activities.confirmText', { title: draft.title, date: displayTime(draft.starts_at), budget: tokens(draft.budget, locale) }) }}</p>
          <fieldset class="my-4 space-y-2 text-sm">
            <legend class="font-semibold">{{ t('activities.visibility') }}</legend>
            <div class="flex flex-wrap gap-4">
              <label v-for="hidden in [false, true]" :key="String(hidden)" class="cursor-pointer">
                <input v-model="publishHidden" type="radio" name="visibility" :value="hidden" />
                {{ t('activities.' + (hidden ? 'publishHidden' : 'publishVisible')) }}
              </label>
            </div>
            <p class="rounded-lg bg-gray-50 p-3 leading-6 dark:bg-dark-800">{{ t('activities.' + (publishHidden ? 'hiddenHint' : 'visibleHint')) }}</p>
          </fieldset>
          <ActivityCaptchaStatus v-if="publishing" :claim-aliyun="draft.claim_aliyun" />
          <p class="mt-2 text-sm leading-6">{{ t('activities.publishHint') }}</p>
          <template #footer>
            <button type="button" class="btn btn-secondary" @click="publishing = false">{{ t('activities.back') }}</button>
            <button type="button" class="btn btn-primary" :disabled="busy" @click="save(publishHidden ? 'publish_hidden' : 'publish')">{{ t('activities.publish') }}</button>
          </template>
        </BaseDialog>
      </form>
    </div>
    <BaseDialog v-if="batch && draft" :show="true" :title="t('activities.batch')" @close="batch = undefined">
      <form class="grid grid-cols-2 gap-4" @submit.prevent="applyBatch">
        <label>{{ t('activities.rangeFrom') }}
          <input v-model.number="batch.from" required class="input" type="number" min="1" :max="draft.rules.inviter.length + 1" />
        </label>
        <label>{{ t('activities.rangeTo') }}
          <input v-model.number="batch.to" required class="input" type="number" :min="batch.from" max="100" />
        </label>
        <label>{{ t('activities.gain') }}
          <input v-model.number="batch.tokens" required class="input" type="number" min="1" :max="Number.MAX_SAFE_INTEGER" />
        </label>
        <label>{{ t('activities.validity') }}
          <input v-model.number="batch.hours" required class="input" type="number"
            :min="draft.rules.inviter[batch.from - 2]?.hours || 1" :max="draft.rules.inviter[batch.to]?.hours" />
        </label>
        <p class="col-span-2 text-sm text-gray-500 dark:text-dark-300">{{ t('activities.batchHint') }}</p>
        <button class="btn btn-secondary" type="button" @click="batch = undefined">{{ t('activities.back') }}</button>
        <button class="btn btn-primary" type="submit">{{ t('activities.applyBatch') }}</button>
      </form>
    </BaseDialog>
    <TotpStepUpDialog :controller="stepUp" />
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import { isStepUpCancelled, useStepUp } from '@/composables/useStepUp'
import InvitationShare from '@/features/activities/InvitationShare.vue'
import ActivityCard from '@/features/activities/ActivityCard.vue'
import ActivityCaptchaStatus from '@/features/activities/ActivityCaptchaStatus.vue'
import ActivityReport from '@/features/activities/ActivityReport.vue'
import ActivityMeteringEditor from '@/features/activities/ActivityMeteringEditor.vue'
import EarlyEndDialog from '@/features/activities/EarlyEndDialog.vue'
import RewardRules from '@/features/activities/RewardRules.vue'
import { activityAPI, invitationLimits, type Action, type ActivityConfig, type Activity } from '@/api/activities'
import { getAll } from '@/api/admin/groups'
import { useAdminComplianceStore } from '@/stores/adminCompliance'
import { beijing, copySettings, currentPhase, displayTime, fromBeijing, invitationCopy, meteringText, milestones, rewardBands, tokens, total } from '@/features/activities/format'

const { t, locale } = useI18n()
const route = useRoute()
let openRequested = true
const reportUser = ref<number>()
const compliance = useAdminComplianceStore()
const items = ref<Activity[]>([])
const groups = ref<{ id: number; name: string }[]>([])
const template = ref<ActivityConfig>()
const draft = ref<ActivityConfig>()
const dailyEnabled = ref(false)
const largestPair = computed(() => draft.value ? Number(draft.value.rules.newcomer.tokens) +
  Math.max(...draft.value.rules.inviter.map(step => Number(step.tokens))) : 0)
function toggleDaily() {
  if (!draft.value) return
  dailyEnabled.value = !dailyEnabled.value
  if (dailyEnabled.value) draft.value.daily_budget = Math.max(largestPair.value, Math.floor(draft.value.budget / 10))
  else delete draft.value.daily_budget
}
const source = ref<Activity>()
const reportItem = ref<Activity>()
const previewItem = ref<Activity>()
const visibilityItem = ref<Activity>()
const ending = ref<Activity>()
const publishHidden = ref(false)
const now = ref(Date.now())
let clockOffset = 0
let timer: ReturnType<typeof setTimeout>
const scheduledItems = computed(() => items.value.map(item => ({ ...item, phase: currentPhase(item, now.value) })))
const memberPreview = computed(() => {
  if (!previewItem.value) return
  const item = { ...previewItem.value, hidden: false }
  if (item.state === 'draft') item.state = 'published'
  item.phase = currentPhase(item, now.value)
  return item
})
function syncClock() {
  clearTimeout(timer)
  now.value = Date.now() + clockOffset
  const times = items.value.flatMap(item => [Date.parse(item.starts_at), Date.parse(item.ends_at)])
  const next = Math.min(...times.filter(time => time > now.value))
  if (Number.isFinite(next)) timer = setTimeout(syncClock, Math.min(next - now.value + 50, 86_400_000))
}
onBeforeUnmount(() => clearTimeout(timer))
const themes = ['midnight', 'ruby', 'jade']
const busy = ref(false)
const showRules = ref(false)
const publishing = ref(false)
const notice = ref('')
const problem = ref('')
const stepUp = useStepUp()
const letterSection = ref<HTMLElement>()
const showLetter = ref(false)
const letterDefaults = computed(() => draft.value && invitationCopy(draft.value, locale.value, t))
function editInvitation() {
  showLetter.value = true
  letterSection.value?.focus({ preventScroll: true })
  letterSection.value?.scrollIntoView?.({ block: 'start' })
}
function setLetter(key: keyof typeof invitationLimits, value: string) {
  if (!draft.value) return
  const fields = draft.value.invitation ??= {}
  if (value.trim()) fields[key] = value
  else delete fields[key]
}
const meterSection = ref<HTMLElement>()
const rewardSection = ref<HTMLElement>()
const published = computed(() => !!source.value && source.value.state !== 'draft')
const started = computed(() => published.value && !!source.value && now.value >= Date.parse(source.value.starts_at))
const committed = computed(() => source.value ? source.value.issued + source.value.reserved : 0)
const preview = computed<Activity | undefined>(() => {
  if (!draft.value) return
  const result: Activity = {
    ...draft.value, hidden: false, reserved: source.value?.reserved ?? 0, state: source.value?.state === 'paused' ? 'paused' : 'published',
    group_name: groups.value.find(group => group.id === draft.value?.group_id)?.name ?? '',
    revision: source.value?.revision ?? 0, id: source.value?.id ?? 0, issued: source.value?.issued ?? 0, phase: 'active'
  }
  result.phase = currentPhase(result, now.value)
  return result
})

async function load() {
  if (busy.value || compliance.shouldShow) return
  busy.value = true
  problem.value = ''
  try {
    const [data, all] = await Promise.all([activityAPI.admin(), getAll()])
    items.value = data.items
    if (openRequested && route.query.campaign) {
      openRequested = false
      reportItem.value = items.value.find(item => item.id === Number(route.query.campaign) && item.state !== 'draft')
      const uid = Number(route.query.user_id)
      if (reportItem.value && Number.isSafeInteger(uid) && uid > 0) reportUser.value = uid
      if (!reportItem.value) problem.value = t('callRisk.missingCampaign')
    }
    clockOffset = Date.parse(data.now) - Date.now()
    syncClock()
    template.value = data.template
    groups.value = all.filter(g => g.platform !== 'composite' && String(g.platform) !== 'subscription' && g.subscription_type === 'standard')
  } catch {
    if (!compliance.shouldShow) problem.value = t('activities.loadError')
  } finally { busy.value = false }
}
function open(item?: Activity, copy = false) {
  const base = item ?? template.value
  if (!base) return
  source.value = copy ? undefined : item
  publishHidden.value = false
  draft.value = copySettings(base)
  dailyEnabled.value = !!base.daily_budget
  if (!source.value) {
    delete draft.value.preview_user_id
    const start = Math.ceil((Date.now() + 60_000) / 3_600_000) * 3_600_000
    draft.value.starts_at = new Date(start).toISOString()
    draft.value.ends_at = new Date(start + 7 * 86400_000).toISOString()
  }
  problem.value = notice.value = ''
  window.scrollTo({ top: 0 })
}
function close() {
  draft.value = source.value = undefined
  showLetter.value = showRules.value = publishing.value = false
  problem.value = ''
}
function closeReport() {
  reportUser.value = undefined
  reportItem.value = undefined
  void load()
}
const batch = ref<{ from: number; to: number; tokens: number; hours: number }>()
function startBatch() {
  if (!draft.value || started.value) return
  const bands = rewardBands(draft.value.rules.inviter)
  const { from, to, tokens, hours } = bands[bands.length - 1]
  batch.value = { from, to, tokens, hours }
}
function applyBatch() {
  if (!batch.value || !draft.value || started.value) return
  const { from, to, tokens, hours } = batch.value
  for (let i = from - 1; i < to; i++) draft.value.rules.inviter[i] = { tokens, hours }
  batch.value = undefined
}
function addStep() {
  const steps = draft.value?.rules.inviter
  if (steps?.length) steps.push({ ...steps[steps.length - 1] })
}
function confirmPublish(event: MouseEvent) {
  if ((event.currentTarget as HTMLButtonElement).form?.reportValidity()) publishing.value = true
}
function toggle(item: Activity) {
  void change(item, item.state === 'paused' ? 'resume' : 'pause')
}
function changeVisibility(item: Activity) {
  visibilityItem.value = undefined
  void change(item, item.hidden ? 'show' : 'hide')
}
function prepareEarlyEnd(item: Activity) {
  syncClock()
  ending.value = item
}
function endEarly(end: string | null) {
  const item = ending.value
  if (!item) return
  ending.value = undefined
  if (end === null) void change(item, 'end_now')
  else void change(item, 'shorten', { ...copySettings(item), ends_at: end })
}
function save(action: 'publish' | 'publish_hidden' | 'save') {
  publishing.value = false
  if (draft.value) void change(source.value, action, copySettings(draft.value))
}
async function change(item: Activity | undefined, action: Action, cfg?: ActivityConfig) {
  if (busy.value) return
  busy.value = true
  problem.value = notice.value = ''
  try {
    const result = await stepUp.run(() => activityAPI.change(item?.id ?? 0, item?.revision ?? 0, action, cfg))
    items.value = [result, ...items.value.filter(i => i.id !== result.id)]
    syncClock()
    close()
    const message = action === 'hide' || action === 'publish_hidden' ? 'hiddenNotice'
      : action === 'show' || action === 'publish' ? 'visibleNotice'
      : result.state === 'draft' ? 'draftSaved' : 'saved'
    notice.value = t('activities.' + message)
    window.scrollTo({ top: 0 })
  } catch (e) {
    if (isStepUpCancelled(e)) return
    const err = e as { reason?: string; code?: string; message?: string }
    const reason = err.reason || err.code
    problem.value = reason === 'ACTIVITY_STALE' ? t('activities.stale') : err.message || t('activities.invalid')
  } finally { busy.value = false }
}
// 确认后只恢复列表读取。退出登录也会关闭弹窗，此时不能再请求后台。
watch(() => compliance.shouldShow, pending => {
  if (!pending && compliance.initialized && !draft.value && !reportItem.value) void load()
})
onMounted(load)
</script>

<style scoped>
label { @apply block min-w-0 space-y-1.5 text-sm font-medium; }
label .input { @apply mt-1.5; }
h2 { @apply text-base font-semibold; }
.mini { width: 86px; height: 72px; background: #102545 url('@/features/activities/invitation.svg') center/cover no-repeat; }
.mini[data-theme="ruby"] { background-color: #691730; }
.mini[data-theme="jade"] { background-color: #124241; }
.step-row { display: grid; grid-template-columns: 1.4rem minmax(0, 1.65fr) minmax(0,.95fr) minmax(3.2rem,1fr); align-items: center; gap: .55rem; }
.step-row .input { @apply min-w-0 px-2 tabular-nums; }
@media(max-width: 480px) { .step-row { gap: .3rem; grid-template-columns: 1.1rem minmax(0,1.6fr) minmax(0,.87fr) minmax(3.3rem,1fr); } .step-row .input { padding-inline: .25rem; font-size: .79rem; } }
</style>

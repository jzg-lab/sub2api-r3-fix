<template>
  <div class="space-y-5 text-sm">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <h3 class="min-w-0 break-words font-semibold">{{ item.group_name }}</h3>
      <span class="badge" :class="progress.state === 'approved' ? 'badge-success' : 'badge-gray'">
        {{ t(verificationLabel(progress, item.phase)) }}
      </span>
    </div>
    <InviteProgress :campaign="'rules' in item ? item : undefined" :progress="progress" />
    <div v-if="frozen" class="rounded-xl bg-amber-50 p-4 leading-relaxed text-amber-900 dark:bg-amber-950 dark:text-amber-200">
      <strong>{{ t('activities.freezeNotice.summary', { n: tokens(frozen, locale) }) }}</strong>
      <p>{{ t('activities.freezeNotice.guide') }}</p>
    </div>
    <p v-if="!('rules' in item)" class="text-gray-500 dark:text-dark-300">{{ t('activities.closedInvitations') }}</p>
    <p v-if="progress.state === 'none'" class="rounded-xl bg-amber-50 p-4 leading-relaxed text-amber-900 dark:bg-amber-900/30 dark:text-amber-200">{{ t('activities.noEntry') }}</p>
    <div class="grid grid-cols-2 gap-3 rounded-xl bg-slate-50 p-4 dark:bg-dark-800 sm:grid-cols-3">
      <div v-for="(value, key) of totals" :key="key">
        <p class="text-xs text-gray-500 dark:text-dark-300">{{ t('activities.' + key) }}</p>
        <p class="mt-1 break-words text-base font-semibold tabular-nums sm:text-xl" :title="value.toLocaleString(locale)">{{ tokens(value, locale) }}</p>
      </div>
    </div>
    <div v-if="totals.usable > 0 || keyCount" class="space-y-3 rounded-xl border border-emerald-200 p-4 dark:border-emerald-900">
      <p class="text-sm leading-relaxed">{{ t('activities.keyHint', { group: item.group_name }) }}</p>
      <p v-if="keyCount" role="status" class="text-xs font-medium text-emerald-700 dark:text-emerald-300">
        {{ addedKeys ? t('activities.keyReady') : t('activities.keysCreated', { n: keyCount }) }}
      </p>
      <div class="flex flex-wrap items-center gap-3">
        <RouterLink v-if="keyCount" to="/keys" class="btn btn-primary">{{ t('activities.viewKeys') }}</RouterLink>
        <button v-if="totals.usable > 0 && !addedKeys" type="button" class="btn" :class="keyCount ? 'btn-secondary' : 'btn-primary'"
          data-testid="create-activity-key" :disabled="creating" @click="createKey">
          <Icon name="key" size="sm" />{{ t(creating ? 'activities.loading' : keyCount ? 'activities.anotherKey' : 'activities.createKey') }}
        </button>
      </div>
      <p v-if="keyError" role="alert" class="text-red-600 dark:text-red-300">{{ keyError }}</p>
    </div>
    <div v-if="progress.can_unlock" class="space-y-3">
      <p class="leading-relaxed">{{ t(canShare ? 'activities.pendingHint' : 'activities.pendingReward') }}</p>
      <p v-if="progress.newcomer" class="font-medium text-amber-800 dark:text-amber-300">
        {{ item.phase === 'ended' ? t('activities.newcomerClosed') : t('activities.newcomerUntil', { time: displayTime(item.ends_at) }) }}
      </p>
      <p v-if="settings && !hasCaptcha" class="text-gray-500 dark:text-dark-300">{{ t('activities.submitHint') }}</p>
      <CaptchaChallenge
        v-if="settings && hasCaptcha" ref="captcha" :turnstile-enabled="settings.turnstile_enabled"
        :turnstile-site-key="settings.turnstile_site_key || ''" :tencent-enabled="!!settings.tencent_captcha_enabled"
        :tencent-app-id="settings.tencent_captcha_app_id || ''" :tencent-region="settings.tencent_captcha_region"
        :aliyun-enabled="settings.aliyun_captcha_enabled" :aliyun-prefix="settings.aliyun_captcha_prefix"
        :aliyun-scene-id="settings.aliyun_captcha_scene_id" :aliyun-region="settings.aliyun_captcha_region"
        @verify="token = $event" @expire="token = ''" @error="challengeError"
      />
      <button class="btn btn-primary" :disabled="busy || !settings || (settings.turnstile_enabled && !token)" @click="unlock">
        <Icon name="gift" size="sm" />{{ t('activities.' + (hasCaptcha ? 'unlock' : 'apply')) }}
      </button>
      <p class="text-xs leading-relaxed text-gray-500 dark:text-dark-300">{{ t('activities.claimUntil', { time: displayTime(progress.deadline) }) }}</p>
      <p v-if="problem" role="alert" class="text-red-600 dark:text-red-300">{{ problem }}</p>
    </div>
    <p v-else-if="progress.state === 'review'" class="rounded-xl bg-amber-50 p-4 leading-relaxed text-amber-900 dark:bg-amber-900/30 dark:text-amber-200">{{ t(canShare ? 'activities.reviewHint' : 'activities.pendingReview') }}</p>
    <div v-if="progress.grants.length">
      <p class="mb-1 text-xs text-gray-500 dark:text-dark-300">{{ t('activities.timeZone') }}</p>
      <div v-for="lot in progress.grants" :key="lot.id" class="flex flex-wrap items-center justify-between gap-2 border-t border-gray-100 py-3 dark:border-dark-700">
        <div>
          <strong class="mr-2 font-semibold">{{ t('activities.kinds.' + lot.kind) }} · {{ tokens(lot.tokens, locale) }} Token</strong>
          <span class="badge" :class="lot.state === 'active' ? 'badge-success' : 'badge-gray'">{{ t('activities.grant.' + lot.state) }}</span>
          <p v-if="lot.expires_at" class="mt-1 text-xs text-gray-500 dark:text-dark-300">{{ t('activities.expires', { time: displayTime(lot.expires_at) }) }}</p>
        </div>
        <span v-if="lot.state === 'active' || lot.state === 'frozen'" class="font-medium tabular-nums">{{ t('activities.remaining', { amount: (lot.tokens - lot.used - lot.held).toLocaleString(locale) }) }}</span>
      </div>
    </div>
    <p v-else-if="progress.state !== 'review'" class="text-gray-500 dark:text-dark-300">{{ t(canShare ? 'activities.noGrants' : 'activities.noPayout') }}</p>
    <p class="text-xs leading-relaxed text-gray-500 dark:text-dark-300">{{ t('activities.consent') }}</p>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'
import CaptchaChallenge from '@/components/CaptchaChallenge.vue'
import Icon from '@/components/icons/Icon.vue'
import { activityAPI, type Activity, type ActivityProgress, type ActivityRewardEntry } from '@/api/activities'
import type { ActionCaptchaRequestProof, PublicSettings } from '@/types'
import InviteProgress from './InviteProgress.vue'
import { displayTime, tokens, verificationLabel } from './format'

const props = defineProps<{ item: Activity | ActivityRewardEntry; progress: ActivityProgress }>()
const emit = defineEmits<{ updated: [data: ActivityProgress] }>()
const { t, locale } = useI18n()
const app = useAppStore()
const settings = ref<PublicSettings | null>(null)
const captcha = ref<InstanceType<typeof CaptchaChallenge>>()
const token = ref('')
const busy = ref(false)
const creating = ref(false)
const addedKeys = ref(0)
const keyCount = computed(() => (props.progress.key_count ?? 0) + addedKeys.value)
const keyError = ref('')
let operation = ''
watch(() => props.progress, () => {
  if (!addedKeys.value) return
  // The refreshed server count now replaces the local creation confirmation.
  addedKeys.value = 0
  operation = ''
})
async function createKey() {
  if (creating.value || addedKeys.value || totals.value.usable <= 0) return
  creating.value = true
  keyError.value = ''
  operation ||= `activity-key-${props.item.id}-${globalThis.crypto?.randomUUID?.() ?? Date.now()}`
  try {
    await activityAPI.createKey(props.item.id, operation)
    addedKeys.value++
  } catch (e) {
    keyError.value = (e as { message?: string }).message || t('activities.keyError')
  } finally {
    creating.value = false
  }
}
const problem = ref('')
const frozen = computed(() => props.progress.grants.reduce((sum, lot) =>
  sum + (lot.state === 'frozen' ? lot.tokens - lot.used - lot.held : 0), 0))
const canShare = computed(() => 'rules' in props.item && props.item.phase === 'active' && !props.item.hidden)
const hasCaptcha = computed(() => !!(settings.value?.turnstile_enabled || settings.value?.tencent_captcha_enabled || settings.value?.aliyun_captcha_enabled))
const totals = computed(() => props.progress.grants.reduce((result, lot) => {
  if (lot.state === 'active') result.usable += lot.tokens - lot.used - lot.held
  if (lot.state === 'waiting') result.waiting += lot.tokens
  result.used += lot.used
  return result
}, { usable: 0, waiting: 0, used: 0 }))

function challengeError() {
  token.value = ''
  problem.value = t('activities.evidenceError')
}
watch(() => props.progress.can_unlock, async canUnlock => {
  if (!canUnlock || settings.value) return
  try { settings.value = await app.fetchPublicSettings() } catch { challengeError() }
  if (!settings.value) challengeError()
}, { immediate: true })
async function unlock() {
  if (busy.value || !settings.value) return
  busy.value = true
  problem.value = ''
  try {
    let proof: ActionCaptchaRequestProof = {}
    if (settings.value.tencent_captcha_enabled || settings.value.aliyun_captcha_enabled) {
      const result = await captcha.value?.verifyAction()
      if (!result) { challengeError(); return }
      proof = settings.value.tencent_captcha_enabled
        ? { tencent_captcha_ticket: result.token, tencent_captcha_randstr: result.randstr }
        : { turnstile_token: result.token }
    } else if (settings.value.turnstile_enabled) proof = { turnstile_token: token.value }
    emit('updated', await activityAPI.unlock(props.item.id, proof))
  } catch (e) {
    const err = e as { reason?: string; message?: string }
    problem.value = err.reason === 'ACTIVITY_DAILY_LIMIT' ? t('activities.dailyFull') : err.message || t('activities.evidenceError')
  } finally {
    busy.value = false
    token.value = ''
    captcha.value?.reset()
  }
}
</script>

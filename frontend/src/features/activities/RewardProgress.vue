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
    <div v-if="totals.usable > 0 || progress.key_count" class="space-y-3 rounded-xl border border-emerald-200 p-4 dark:border-emerald-900">
      <p class="text-sm leading-relaxed">{{ t('activities.keyHint', { group: item.group_name }) }}</p>
      <details v-if="!('rules' in item)" class="text-xs">
        <summary class="cursor-pointer">{{ t('activities.view') }}</summary>
        <p v-if="item.metering_changed_at">{{ t('activities.meterUpdated', { time: displayTime(item.metering_changed_at) }) }}</p>
        <p>{{ meteringText(item.metering, t) }}</p>
      </details>
      <BenefitKeyActions :id="item.id" :count="progress.key_count || 0" :can-create="totals.usable > 0" />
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
        aliyun-action-only :aliyun-enabled="settings.aliyun_captcha_enabled" :aliyun-prefix="settings.aliyun_captcha_prefix"
        :aliyun-scene-id="settings.aliyun_captcha_scene_id" :aliyun-region="settings.aliyun_captcha_region"
        @verify="token = $event" @expire="token = ''" @error="challengeError"
      />
      <button class="btn btn-primary" :disabled="busy || !settings || (settings.turnstile_enabled && !token)" @click="unlock">
        <Icon name="gift" size="sm" />{{ t('activities.' + ('early_access' in item && item.early_access ? 'verifyNow' : progress.claim_aliyun || hasCaptcha ? 'unlock' : 'apply')) }}
      </button>
      <p class="text-xs leading-relaxed text-gray-500 dark:text-dark-300">{{ t('activities.claimUntil', { time: displayTime(progress.deadline) }) }}</p>
      <p v-if="problem" role="alert" class="text-red-600 dark:text-red-300">{{ problem }}</p>
    </div>
    <p v-else-if="progress.state === 'review'" class="rounded-xl bg-amber-50 p-4 leading-relaxed text-amber-900 dark:bg-amber-900/30 dark:text-amber-200">{{ t(canShare ? 'activities.reviewHint' : 'activities.pendingReview') }}</p>
    <div v-if="progress.grants.length">
      <BenefitLots :lots="progress.grants" />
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
import BenefitLots from './BenefitLots.vue'
import BenefitKeyActions from './BenefitKeyActions.vue'
import InviteProgress from './InviteProgress.vue'
import { displayTime, meteringText, tokens, verificationLabel } from './format'

const props = defineProps<{ item: Activity | ActivityRewardEntry; progress: ActivityProgress }>()
const emit = defineEmits<{ updated: [data: ActivityProgress] }>()
const { t, locale } = useI18n()
const app = useAppStore()
const site = ref<PublicSettings | null>(null)
const settings = computed(() => {
  if (!site.value || !props.progress.claim_aliyun) return site.value
  if (!site.value.aliyun_captcha_scene_id?.trim() || !site.value.aliyun_captcha_prefix?.trim()) return null
  return { ...site.value, turnstile_enabled: false, tencent_captcha_enabled: false, aliyun_captcha_enabled: true }
})
const captcha = ref<InstanceType<typeof CaptchaChallenge>>()
const token = ref('')
const busy = ref(false)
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
  try { site.value = await app.fetchPublicSettings(!!props.progress.claim_aliyun) } catch { challengeError() }
  if (!settings.value) challengeError()
}, { immediate: true })
async function unlock() {
  if (busy.value || !settings.value) return
  busy.value = true
  problem.value = ''
  let success = false
  try {
    let proof: ActionCaptchaRequestProof = {}
    if (settings.value.tencent_captcha_enabled || settings.value.aliyun_captcha_enabled) {
      const result = await captcha.value?.verifyAction()
      if (!result) { challengeError(); return }
      proof = settings.value.tencent_captcha_enabled
        ? { tencent_captcha_ticket: result.token, tencent_captcha_randstr: result.randstr }
        : { turnstile_token: result.token }
    } else if (settings.value.turnstile_enabled) proof = { turnstile_token: token.value }
    const updated = await activityAPI.unlock(props.item.id, proof)
    success = true
    emit('updated', updated)
  } catch (e) {
    const err = e as { reason?: string; message?: string }
    if (err.reason === 'ALIYUN_CAPTCHA_VERIFICATION_FAILED') problem.value = t('activities.captchaRejected')
    else problem.value = err.reason === 'ACTIVITY_DAILY_LIMIT' ? t('activities.dailyFull') : err.message || t('activities.evidenceError')
  } finally {
    busy.value = false
    token.value = ''
    captcha.value?.reset(success)
  }
}
</script>

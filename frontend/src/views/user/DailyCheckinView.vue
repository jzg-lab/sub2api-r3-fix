<template>
  <AppLayout>
    <div class="mx-auto max-w-6xl space-y-5 py-3 md:py-8">
      <header class="checkin-letter relative isolate flex items-center justify-between gap-4 overflow-hidden rounded-3xl px-5 py-7 sm:px-9 sm:py-9">
        <div class="max-w-xl">
          <p class="mb-2 text-sm font-semibold">{{ t('dashboard.checkin.title') }}</p>
          <h1 class="text-2xl font-bold tracking-tight sm:text-4xl">{{ t('dashboard.checkin.welcome') }}</h1>
          <p v-if="state" class="mt-3 text-sm leading-relaxed">{{ t('dashboard.checkin.rules', {
            min: money(state.min_reward), max: money(state.max_reward), bonus: money(state.week_bonus)
          }) }}</p>
        </div>
        <div class="letter-envelope" aria-hidden="true"><span><Icon name="sparkles" size="md" /></span></div>
      </header>
      <div class="grid items-start gap-5 xl:grid-cols-[1.18fr_1fr]">
      <section class="card overflow-hidden" :aria-label="t('dashboard.checkin.progress')">
        <div class="checkin-banner flex items-center justify-between gap-3 px-5 py-7 text-white md:px-8 md:py-10">
          <div>
            <p class="text-sm font-medium">{{ t('dashboard.checkin.progress') }}</p>
            <p v-if="state" class="mt-2 text-2xl font-bold md:text-4xl">{{ t('dashboard.checkin.streak', { days: state.streak }) }}</p>
          </div>
          <div v-if="state" class="bonus-ticket">
            <Icon name="gift" size="md" />
            <span>{{ t('dashboard.checkin.weekly') }}</span>
            <strong>+{{ money(state.week_bonus) }}</strong>
          </div>
        </div>
        <div class="space-y-5 p-4 md:p-8">
          <template v-if="state">
            <ol class="grid grid-cols-7 gap-1 sm:gap-2" :aria-label="t('dashboard.checkin.progress')">
              <li v-for="day in 7" :key="day" class="flex flex-col items-center gap-2 rounded-xl border px-0.5 py-3 text-center text-xs font-medium"
                :class="day <= stamped ? 'border-primary-300 bg-primary-50 text-primary-700 dark:bg-primary-950 dark:text-primary-200' : 'border-gray-200 text-gray-500 dark:border-dark-600 dark:text-gray-400'">
                <Icon :name="day <= stamped ? 'check' : day === 7 ? 'gift' : 'calendar'" size="sm" />
                <span>{{ t('dashboard.checkin.day', { day }) }}</span>
              </li>
            </ol>
            <p class="text-sm font-medium">{{ t('dashboard.checkin.untilBonus', { days: stamped === 7 ? 7 : 7 - stamped }) }}</p>
            <p class="text-sm text-gray-600 dark:text-gray-300">{{ eligibility }}</p>
            <p v-if="state.checked_in" role="status" class="font-semibold">{{ t('dashboard.checkin.credited', { amount: money(state.reward) }) }}</p>
          </template>
          <p v-if="error" role="alert" class="text-sm text-red-600">{{ error }}</p>
          <button v-if="error" type="button" class="btn btn-secondary" :disabled="busy" @click="load">{{ t('common.refresh') }}</button>
          <button v-else type="button" class="btn btn-primary w-full sm:w-auto sm:min-w-44" :disabled="busy || !state?.eligible || state.checked_in" @click="claim()">
            <Icon name="gift" size="sm" />{{ t(state?.checked_in ? 'dashboard.checkin.done' : 'dashboard.checkin.claim') }}
          </button>
        </div>
      </section>
      <CheckinCalendar v-if="state" :state="state" />
      </div>
      <section v-if="state?.token_target && state.today" class="card space-y-4 p-4 sm:p-6" aria-labelledby="makeup-title">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <h2 id="makeup-title" class="flex items-center gap-2 text-lg font-semibold"><Icon name="calendar" size="md" />{{ t('dashboard.checkin.makeup') }}</h2>
          <button type="button" class="flex items-center gap-1 text-sm text-primary-700 dark:text-primary-300" :disabled="busy" @click="load">
            <Icon name="refresh" size="sm" />{{ t('common.refresh') }}
          </button>
        </div>
        <div class="grid items-center gap-4 md:grid-cols-2 md:gap-8">
          <div class="space-y-2 text-sm">
            <strong class="tabular-nums">{{ t('dashboard.checkin.tokenProgress', { count: (state.today_tokens || 0).toLocaleString(locale) }) }}</strong>
            <progress class="milestone-progress" :aria-label="t('dashboard.checkin.tokenRule')" :value="state.today_tokens || 0" :max="state.token_target" />
            <p class="leading-6 text-gray-600 dark:text-gray-300">{{ t('dashboard.checkin.tokenRule') }}</p>
          </div>
          <div class="min-w-0 space-y-3">
            <div class="grid grid-cols-7 gap-1 sm:gap-2" role="group" :aria-label="t('dashboard.checkin.makeup')">
              <button v-for="day in recentDays" :key="day" type="button" class="makeup-day" :aria-label="day" :aria-pressed="selected === day"
                :disabled="busy || !!error || !ready || !state.makeup_days?.includes(day)" @click="selected = day">
                <span>{{ day === state.today ? t('dashboard.checkin.today') : day.slice(5).replace('-', '/') }}</span>
                <Icon v-if="!state.makeup_days?.includes(day)" name="check" size="sm" />
                <span v-else>{{ t(ready ? 'dashboard.checkin.available' : 'dashboard.checkin.missed') }}</span>
              </button>
            </div>
            <p v-if="state.makeup" class="text-sm font-semibold text-emerald-700 dark:text-emerald-300" role="status">{{ t('dashboard.checkin.madeUp', { date: state.makeup.day, amount: money(state.makeup.reward) }) }}</p>
            <p v-else-if="!state.makeup_days?.length" class="text-sm">{{ t('dashboard.checkin.complete') }}</p>
            <div v-else class="flex flex-wrap items-center justify-between gap-2">
              <p class="text-sm text-gray-600 dark:text-gray-300">{{ t(!ready ? 'dashboard.checkin.locked' : selected === state.today && state.eligible ? 'dashboard.checkin.normalFirst' : 'dashboard.checkin.choose') }}</p>
              <button type="button" class="btn btn-primary" :disabled="busy || !!error || !ready || !selected" @click="claim(selected)">
                {{ t('dashboard.checkin.confirmMakeup', { date: selected.slice(5).replace('-', '/') }) }}
              </button>
            </div>
          </div>
        </div>
      </section>
      <DailyGiftBoxes id="gift-box" class="scroll-mt-24" />
      <section v-if="state?.milestones?.length" class="card p-4 sm:p-6" aria-labelledby="streak-rewards-title">
        <h2 id="streak-rewards-title" class="text-lg font-semibold">{{ t('dashboard.checkin.longRewards') }}</h2>
        <ul class="mt-4 grid gap-3 md:grid-cols-3">
          <li v-for="tier in state.milestones" :key="tier.days" class="rounded-xl border border-gray-200 p-4 dark:border-dark-600">
            <div class="flex items-center justify-between gap-2">
              <h3 class="text-sm font-semibold">{{ t('dashboard.checkin.everyDays', { days: tier.days }) }}</h3>
              <strong class="text-lg tabular-nums text-primary-700 dark:text-primary-300">+{{ money(tier.reward) }}</strong>
            </div>
            <progress class="milestone-progress my-3" :aria-label="t('dashboard.checkin.everyDays', { days: tier.days })" :value="tier.progress" :max="tier.days"></progress>
            <p class="text-sm">{{ tier.credited ? t('dashboard.checkin.tierCredited') : t('dashboard.checkin.daysLeft', { days: tier.days - tier.progress }) }}</p>
          </li>
        </ul>
      </section>
    </div>
    <BaseDialog :show="!!celebration" :title="t('dashboard.checkin.success')" width="narrow" :show-close-button="false" @close="celebration = undefined">
      <div v-if="celebration" class="checkin-reveal space-y-3 pb-3 text-center">
        <div aria-hidden="true" class="mx-auto flex h-16 w-16 items-center justify-center rounded-full bg-amber-100 text-amber-700">
          <Icon name="sparkles" size="xl" />
        </div>
        <p class="text-sm text-gray-600 dark:text-gray-300">{{ celebration.day ? t('dashboard.checkin.makeupSuccess', { date: celebration.day }) : t('dashboard.checkin.deposited') }}</p>
        <p class="text-5xl font-bold tracking-tight text-primary-600 dark:text-primary-300">+{{ money(celebration.reward) }}</p>
        <p v-if="celebration.weekStreak" class="text-sm font-medium">{{ t('dashboard.checkin.milestone', { days: celebration.weekStreak, bonus: money(celebration.weekBonus) }) }}</p>
        <p v-for="tier in celebration.milestones?.filter(item => item.credited)" :key="tier.days" class="text-sm font-semibold">
          {{ t('dashboard.checkin.longCredited', { days: tier.days, amount: money(tier.reward) }) }}
        </p>
        <button type="button" class="btn btn-primary" @click="celebration = undefined">{{ t('dashboard.checkin.dismiss') }}</button>
      </div>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import DailyGiftBoxes from '@/components/user/DailyGiftBoxes.vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import CheckinCalendar from '@/components/user/CheckinCalendar.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { useAuthStore } from '@/stores/auth'
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { claimDailyCheckin, claimMakeupCheckin, getDailyCheckin, type DailyCheckin } from '@/api/user'

const auth = useAuthStore()
const selected = ref('')
const recentDays = computed(() => {
  if (!state.value?.today) return []
  const today = Date.parse(state.value.today + 'T00:00:00Z')
  return Array.from({ length: 7 }, (_, i) => new Date(today - (6 - i) * 86400000).toISOString().slice(0, 10))
})
const ready = computed(() => !!state.value?.today && !!state.value.token_target && !state.value.makeup &&
  (state.value.today_tokens ?? 0) >= state.value.token_target)
const celebration = ref<{ day: string; reward: number; weekStreak: number; weekBonus: number; milestones: DailyCheckin['milestones'] }>()
function celebrate(result: DailyCheckin, day: string) {
  if (!mounted || (day ? result.makeup?.day !== day : !result.checked_in)) return
  const credit = day ? result.makeup : undefined
  celebration.value = {
    day, reward: credit?.reward ?? result.reward, milestones: credit?.milestones ?? result.milestones,
    weekStreak: credit?.week_streak ?? (result.streak % 7 === 0 ? result.streak : 0), weekBonus: result.week_bonus
  }
  void auth.refreshUser().catch(() => {})
}
const { t, locale } = useI18n()
const state = ref<DailyCheckin>()
const busy = ref(false)
const error = ref('')
let timer: ReturnType<typeof setTimeout>
let mounted = false
let unconfirmed: { day: string; today?: string } | undefined
const money = (value: number) => '$' + value.toFixed(2)
const eligibility = computed(() => {
  if (state.value?.permanent) return t('dashboard.checkin.permanent')
  if (state.value?.expires_at) return t('dashboard.checkin.expires', {
    date: new Date(state.value.expires_at).toLocaleString(locale.value)
  })
  return t('dashboard.checkin.requirement')
})

const stamped = computed(() => {
  const value = state.value
  if (!value || value.streak === 0) return 0
  return value.checked_in ? (value.streak - 1) % 7 + 1 : value.streak % 7
})

function update(value: DailyCheckin) {
  if (value.today !== state.value?.today || value.makeup || !value.makeup_days?.includes(selected.value)) selected.value = ''
  state.value = value
  clearTimeout(timer)
  if (!mounted) return
  const expires = value.expires_at ? Date.parse(value.expires_at) : Infinity
  const next = Math.min(expires, Date.parse(value.next_day))
  timer = setTimeout(load, Math.max(1000, next - Date.now() + 250))
}

async function load() {
  if (busy.value) return
  busy.value = true
  error.value = ''
  try {
    const result = await getDailyCheckin()
    update(result)
    if (unconfirmed && result.today === unconfirmed.today) celebrate(result, unconfirmed.day)
    unconfirmed = undefined
  } catch {
    error.value = t('dashboard.checkin.loadError')
  } finally {
    busy.value = false
  }
}

async function claim(day = '') {
  const current = state.value
  if (busy.value || error.value || !current) return
  if (day && (!ready.value || !current.makeup_days?.includes(day))) return
  if (!day && (!current.eligible || current.checked_in)) return
  busy.value = true
  try {
    const result = day ? await claimMakeupCheckin(day, current.today ?? '') : await claimDailyCheckin()
    update(result)
    celebrate(result, day)
  } catch {
    unconfirmed = { day, today: current.today }
    error.value = t('dashboard.checkin.claimError')
  } finally {
    busy.value = false
  }
}

function onVisible() {
  if (!document.hidden) void load()
}

onMounted(() => {
  mounted = true
  void load()
  if (window.location.hash === '#gift-box') {
    requestAnimationFrame(() => document.getElementById('gift-box')?.scrollIntoView({ block: 'center' }))
  }
  document.addEventListener('visibilitychange', onVisible)
})
onBeforeUnmount(() => {
  mounted = false
  clearTimeout(timer)
  document.removeEventListener('visibilitychange', onVisible)
})
</script>

<style scoped>
.makeup-day {
  @apply flex min-w-0 flex-col items-center justify-center gap-1 rounded-xl border border-gray-200 py-2 text-xs font-medium tabular-nums dark:border-dark-600;
}
.makeup-day:disabled { @apply text-gray-500 dark:text-gray-400; }
.makeup-day:enabled { @apply cursor-pointer border-primary-200 bg-primary-50 text-primary-700 dark:border-primary-800 dark:bg-primary-950 dark:text-primary-200; }
.makeup-day[aria-pressed=true] { @apply border-primary-700 bg-primary-700 text-white; }
@media (max-width: 420px) { .makeup-day { font-size: 10px; } }
.milestone-progress { display: block; width: 100%; height: .375rem; border: 0; border-radius: 1rem; overflow: hidden; background: #e4e7ea; color: #447c82; }
.milestone-progress::-webkit-progress-bar { background: #e4e7ea; }
.milestone-progress::-webkit-progress-value { background: #447c82; }
.milestone-progress::-moz-progress-bar { background: #447c82; }
.checkin-letter {
  color: #44301e;
  background: radial-gradient(ellipse at 90% 10%, #ffe3aa, transparent 60%), #fff4df;
  border: 1px solid #ead6b1;
}
.letter-envelope {
  position: relative;
  flex: none;
  width: clamp(3.5rem, 11vw, 8rem);
  aspect-ratio: 1.45;
  margin-inline: 1%;
  transform: rotate(9deg);
  border-radius: 5px;
  background: linear-gradient(32deg, #edb56a 49.5%, transparent 50%) bottom left / 53% 100% no-repeat,
              linear-gradient(-32deg, #f3c47f 49.5%, transparent 50%) bottom right / 53% 100% no-repeat, #ffe4ae;
  box-shadow: 0 5px 0 #b9782d30, 0 10px 22px #87531b20;
}
.letter-envelope::before {
  position: absolute;
  inset: 0;
  background: #ffedc8;
  clip-path: polygon(0 0, 100% 0, 50% 64%);
  content: '';
}
.letter-envelope span {
  position: absolute;
  top: 53%; left: 50%;
  display: grid;
  place-items: center;
  width: 30%; aspect-ratio: 1;
  border-radius: 50%;
  transform: translate(-50%, -50%);
  background: #9e483a;
  color: #ffdab2;
  box-shadow: 1px 2px 0 #793b32;
}
.letter-envelope span svg { width: 65%; }
.checkin-banner { background: radial-gradient(ellipse at top right, #467dbd, transparent 60%), linear-gradient(120deg,#10264b,#244d81); }
.bonus-ticket { display: grid; justify-items: center; gap: .2rem; border-radius: .65rem; background: #ffdf97; color: #57380a; padding: .75rem 1rem; transform: rotate(4deg); box-shadow: 0 5px 0 #071c393d; }
.bonus-ticket span { font-size: .75rem; }
.bonus-ticket strong { width: 100%; border-top: 1px dashed #a07533; padding-top: .18rem; text-align: center; font-size: 1.25rem; }
@media (prefers-reduced-motion: no-preference) {
  .checkin-reveal { animation: reward-reveal 360ms ease-out both; }
  .checkin-reveal > div { animation: stamp 550ms ease-out both; }
  @keyframes reward-reveal { from { opacity: 0; transform: translateY(10px); } }
  @keyframes stamp { 0% { transform: scale(.65) rotate(-18deg); } 65% { transform: scale(1.12) rotate(5deg); } }
}
</style>

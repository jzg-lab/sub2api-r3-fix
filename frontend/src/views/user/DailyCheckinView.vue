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
          <button v-else type="button" class="btn btn-primary w-full sm:w-auto sm:min-w-44" :disabled="busy || !state?.eligible || state.checked_in" @click="claim">
            <Icon name="gift" size="sm" />{{ t(state?.checked_in ? 'dashboard.checkin.done' : 'dashboard.checkin.claim') }}
          </button>
        </div>
      </section>
      <CheckinCalendar v-if="state" :state="state" />
      </div>
      <DailyGiftBoxes />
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
        <p class="text-sm text-gray-600 dark:text-gray-300">{{ t('dashboard.checkin.deposited') }}</p>
        <p class="text-5xl font-bold tracking-tight text-primary-600 dark:text-primary-300">+{{ money(celebration.reward) }}</p>
        <p v-if="celebration.streak % 7 === 0" class="text-sm font-medium">{{ t('dashboard.checkin.milestone', { days: celebration.streak, bonus: money(celebration.week_bonus) }) }}</p>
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
import { claimDailyCheckin, getDailyCheckin, type DailyCheckin } from '@/api/user'

const auth = useAuthStore()
const celebration = ref<DailyCheckin>()
function celebrate(result: DailyCheckin) {
  if (!mounted || !result.checked_in) return
  celebration.value = result
  void auth.refreshUser().catch(() => {})
}
const { t, locale } = useI18n()
const state = ref<DailyCheckin>()
const busy = ref(false)
const error = ref('')
let timer: ReturnType<typeof setTimeout>
let mounted = false
let claimUnconfirmed = false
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
    if (claimUnconfirmed) celebrate(result)
    claimUnconfirmed = false
  } catch {
    error.value = t('dashboard.checkin.loadError')
  } finally {
    busy.value = false
  }
}

async function claim() {
  if (busy.value || !state.value?.eligible || state.value.checked_in) return
  busy.value = true
  try {
    const result = await claimDailyCheckin()
    update(result)
    celebrate(result)
  } catch {
    claimUnconfirmed = true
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
  document.addEventListener('visibilitychange', onVisible)
})
onBeforeUnmount(() => {
  mounted = false
  clearTimeout(timer)
  document.removeEventListener('visibilitychange', onVisible)
})
</script>

<style scoped>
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

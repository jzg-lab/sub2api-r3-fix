<template>
  <section class="mystery-card card p-5 sm:p-6">
    <div class="flex flex-wrap items-center justify-between gap-4">
      <div class="flex items-center gap-3">
        <span aria-hidden="true" class="mystery-parcel" :class="{ unsealed: state?.reward !== undefined, unwrapping: opening }">✦</span>
        <div>
          <h2 class="text-lg font-semibold">{{ t('dashboard.boxes.title') }}</h2>
          <p v-if="state" class="text-sm text-gray-600 dark:text-gray-300">{{ t(state.reward !== undefined ? 'dashboard.boxes.done' : state.available ? 'dashboard.boxes.ready' : 'dashboard.boxes.locked') }}</p>
        </div>
      </div>
      <button v-if="error" type="button" class="btn btn-secondary" :disabled="busy" @click="load">{{ t('common.refresh') }}</button>
      <button v-else type="button" class="btn btn-primary" :disabled="busy || !state?.available" @click="open">
        {{ state ? t(state.reward !== undefined ? 'dashboard.boxes.opened' : 'dashboard.boxes.open') : t('common.loading') }}
      </button>
    </div>
    <p v-if="error" role="alert" class="mt-2 text-sm text-red-600">{{ error }}</p>
    <BaseDialog :show="reward !== undefined" :title="t('dashboard.boxes.' + (revealedTier || 'daily'))" width="narrow" @close="reward = undefined">
      <div v-if="reward !== undefined" class="surprise-reveal space-y-3 pb-3 text-center">
        <div aria-hidden="true" class="reveal-stage">
          <span class="mystery-parcel reveal-parcel">✦</span>
          <span v-for="n in particles" :key="n" class="spark" :style="{ '--angle': (n * 360 / particles - 100) + 'deg' }">{{ revealedTier === 'daily' ? '✦' : '◆' }}</span>
          <span v-if="revealedTier === 'hidden'" class="gold-card">{{ t('dashboard.boxes.goldCard') }}</span>
        </div>
        <p class="reveal-amount text-4xl font-bold text-primary-600 dark:text-primary-300">+${{ reward.toLocaleString(locale, { minimumFractionDigits: 2, maximumFractionDigits: 8 }) }}</p>
        <p>{{ t('dashboard.boxes.deposited') }}</p>
        <p v-if="reward === 5000" class="text-sm text-gray-500 dark:text-gray-400">{{ t('dashboard.boxes.cap') }}</p>
        <button type="button" class="btn btn-primary" @click="reward = undefined">{{ t('dashboard.checkin.dismiss') }}</button>
      </div>
    </BaseDialog>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { getDailyGiftBoxes, openDailyGiftBox, type DailyGiftBoxes } from '@/api/user'
import { useAuthStore } from '@/stores/auth'
import BaseDialog from '@/components/common/BaseDialog.vue'

const { t, locale } = useI18n()
const auth = useAuthStore()
const state = ref<DailyGiftBoxes>()
const busy = ref(false)
const error = ref('')
const reward = ref<number>()
const revealedTier = ref<DailyGiftBoxes['tier']>('daily')
const particles = computed(() => ({ daily: 4, double: 8, rare: 14, hidden: 18 })[revealedTier.value || 'daily'])
const opening = ref(false)
let pendingDay: string | undefined
let timer: ReturnType<typeof setTimeout>
let mounted = false

function update(value: DailyGiftBoxes) {
  if (!mounted) return
  state.value = value
  if (pendingDay === value.day && value.reward !== undefined) {
    revealedTier.value = value.tier || 'daily'
    reward.value = value.reward
    void auth.refreshUser().catch(() => {})
  }
  pendingDay = undefined
  clearTimeout(timer)
  timer = setTimeout(load, Math.max(1000, Date.parse(value.next_day) - Date.now() + 250))
}

async function load() {
  if (busy.value) return
  busy.value = true
  try {
    update(await getDailyGiftBoxes())
    error.value = ''
  } catch {
    error.value = t('dashboard.boxes.loadError')
  } finally {
    busy.value = false
  }
}

async function open() {
  if (busy.value || !state.value?.available) return
  busy.value = true
  opening.value = true
  pendingDay = state.value.day
  try {
    update(await openDailyGiftBox(pendingDay))
  } catch {
    error.value = t('dashboard.boxes.openError')
  } finally {
    opening.value = false
    busy.value = false
  }
}

function refreshWhenVisible() { if (!document.hidden) void load() }
onMounted(() => {
  mounted = true
  void load()
  document.addEventListener('visibilitychange', refreshWhenVisible)
})
onBeforeUnmount(() => {
  mounted = false
  clearTimeout(timer)
  document.removeEventListener('visibilitychange', refreshWhenVisible)
})
</script>

<style scoped>
.mystery-card { background-image: radial-gradient(ellipse at 4% 0%, #b08ce424, transparent 55%); }
.mystery-parcel {
  position: relative;
  display: grid;
  place-items: center;
  flex: none;
  width: 3.1rem;
  height: 2.8rem;
  margin: .5rem .4rem 0;
  border-radius: .2rem .2rem .55rem .55rem;
  background: linear-gradient(90deg, #8260ae 40%, #f4cf83 40% 60%, #996fc2 60%);
  color: #573b78;
  box-shadow: 0 .2rem .3rem #523e6924;
  transform: rotate(-6deg);
}
.mystery-parcel::before {
  position: absolute;
  content: '';
  inset: -.35rem -.17rem auto;
  height: .7rem;
  border-radius: .2rem;
  background: linear-gradient(90deg, #a081c6 40%, #ffdfa2 40% 60%, #aa87d0 60%);
  box-shadow: 0 .1rem .15rem #55396a55;
}
.mystery-parcel.unsealed::before { transform: translate(-.2rem,-.4rem) rotate(-17deg); }
.reveal-stage { position: relative; display: grid; place-items: center; isolation: isolate; height: 8rem; }
.reveal-parcel { width: 4.2rem; height: 3.6rem; }
.reveal-parcel::before { transform: translate(-.4rem,-1rem) rotate(-20deg); }
.spark { position: absolute; color: #ac7628; transform: rotate(var(--angle)) translateX(3.6rem); font-size: .8rem; }
.gold-card { position: absolute; padding: .45rem .9rem; border: 2px solid #ae792a; border-radius: .5rem;
  background: linear-gradient(125deg,#f6c66c,#fff1bd 48%,#edbb5c); color: #67440c; font-weight: 800;
  box-shadow: 0 4px 12px #81552230; transform: translateY(-1.3rem) rotate(-7deg); }
@media (prefers-reduced-motion: no-preference) {
  .unwrapping, .reveal-parcel { animation: parcel-shake .36s ease-in-out; }
  .reveal-parcel::before { animation: lift-lid .38s .32s both; }
  .spark { animation: scatter .62s .4s both; }
  .gold-card { animation: gold-flip .55s .4s both; }
  .reveal-amount { animation: amount-rise .4s .55s both; }
  @keyframes parcel-shake { 20%,65% { transform: rotate(-12deg); } 42%,84% { transform: rotate(7deg); } }
  @keyframes lift-lid { from { transform: none; } }
  @keyframes scatter { from { opacity: 0; transform: rotate(var(--angle)) translateX(.5rem) scale(.3); } }
  @keyframes gold-flip { from { opacity: 0; transform: translateY(.7rem) rotateY(90deg); } }
  @keyframes amount-rise { from { opacity: 0; transform: translateY(.75rem); } }
}
</style>

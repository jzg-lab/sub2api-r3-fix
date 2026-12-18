<template>
  <AppLayout>
    <div class="vip mx-auto max-w-6xl space-y-6 text-gray-900 dark:text-gray-100">
      <div v-if="error" class="flex items-center gap-4 text-sm text-red-600" role="alert">
        {{ error }} <button class="btn btn-secondary" @click="load">{{ t('common.refresh') }}</button>
      </div>
      <template v-if="state && level && shown && passSkin">
        <div class="showcase" :style="{ '--tone': passSkin.color }">
          <section class="pass" :data-finish="memberFinish(passSkin, passRank)" aria-live="polite">
            <svg class="engraving" viewBox="0 0 820 340" preserveAspectRatio="none" fill="none" aria-hidden="true">
              <g :key="passSkin.id" stroke="currentColor" stroke-width=".7">
                <path v-for="n in 26" :key="n" :d="'M-8 '+(105 + n*7)+' Q 220 '+(320+n*2)+' 465 '+(138 + n*5)+' T 850 '+(154-n*5)" />
              </g>
            </svg>
            <div class="identity">
              <div class="min-w-0">
                <div class="flex flex-wrap items-center gap-2 text-sm font-medium">
                  <span class="rank">VIP {{ selected }}</span>
                  <span class="pass-muted">{{ t(previewing ? 'membership.previewing' : state.manual ? 'membership.assigned' : 'membership.current') }}</span>
                </div>
                <h2 class="name">{{ shown.name }}</h2>
                <p class="flex flex-wrap items-center gap-2 text-sm">
                  <Icon name="sparkles" size="sm" /> {{ t('membership.bonus') }} <strong class="text-lg">{{ shown.rate }}%</strong>
                </p>
                <p v-if="shown.note" class="mt-2 whitespace-pre-wrap break-words text-sm pass-muted">{{ shown.note }}</p>
              </div>
              <MemberCrest :key="passSkin.id" :level="passSkin" :index="passRank" class="insignia" />
            </div>
            <div class="status">
              <div class="flex flex-wrap justify-between gap-x-3 gap-y-1">
                <span class="pass-muted">{{ t('membership.lifetime') }}</span>
                <strong>{{ money(state.total) }}<span v-if="target?.threshold" class="font-normal pass-muted"> / {{ money(target.threshold) }}</span></strong>
              </div>
              <progress class="track" :value="progress" max="100" :aria-label="t('membership.lifetime')" />
              <div class="flex flex-wrap items-center justify-between gap-2">
                <p class="min-w-0 break-words">{{ gap }}</p>
                <button v-if="previewing" class="whitespace-nowrap font-semibold underline underline-offset-4" @click="store.previewId = ''">{{ t('membership.back') }}</button>
                <RouterLink v-else-if="action" :to="action" class="inline-flex items-center gap-1 font-semibold">
                  {{ t(action === '/purchase' ? 'nav.recharge' : 'nav.redeem') }} <Icon name="chevronRight" size="sm" />
                </RouterLink>
              </div>
              <p v-if="state.manual" class="mt-2 text-xs pass-muted">{{ t('membership.manualHint') }}</p>
            </div>
          </section>
          <section class="wallet card" :style="{ '--own': level.color }">
            <div class="flex items-center justify-between gap-2">
              <h2 class="flex items-center gap-2 text-base font-semibold"><Icon name="gift" size="md" />{{ t('membership.available') }}</h2>
              <button class="rounded-lg p-1.5 text-gray-500 hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-dark-700" :disabled="busy"
                :aria-label="t('common.refresh')" :title="t('common.refresh')" @click="load">
                <Icon name="refresh" size="sm" :class="{ 'animate-spin': busy }" />
              </button>
            </div>
            <strong class="amount">{{ money(available) }}</strong>
            <dl class="mb-5 grid gap-3 text-sm">
              <div class="flex flex-wrap justify-between gap-1">
                <dt>{{ t('membership.reward') }}</dt><dd>{{ money(state.upgrades) }}</dd>
              </div>
              <div class="flex flex-wrap justify-between gap-1">
                <dt>{{ t('membership.bonus') }}</dt><dd>{{ money(state.pending) }}</dd>
              </div>
            </dl>
            <p v-if="notice" role="status" class="mb-3 text-sm text-emerald-700 dark:text-emerald-300">{{ notice }}</p>
            <button v-if="available > 0" class="collect" :disabled="busy" @click="claim">{{ t('membership.collect') }}</button>
            <p v-else class="settled">{{ t('membership.nothing') }}</p>
          </section>
        </div>

        <p v-if="state.config.description" class="whitespace-pre-line break-words text-sm leading-6">{{ state.config.description }}</p>
        <section>
          <div class="mb-4 flex flex-wrap items-center justify-between gap-2">
            <div class="flex flex-wrap items-center gap-x-4 gap-y-1">
              <h2 class="text-xl font-semibold">{{ t('membership.benefitsTitle') }}</h2>
              <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('membership.try') }}</p>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <div v-if="selected >= 5" class="appearance palette" role="group" :aria-label="t('membership.palette')">
                <button :aria-pressed="!store.violet" @click="store.setViolet(false)">{{ t('membership.blackGold') }}</button>
                <button :aria-pressed="!!store.violet" @click="store.setViolet(true)">{{ t('membership.violet') }}</button>
              </div>
              <div class="appearance" role="group" :aria-label="t('membership.effects')">
                <span class="flex items-center gap-1.5 pr-2"><Icon name="sparkles" size="sm" />{{ t('membership.effects') }}</span>
                <button v-for="mode in effectModes" :key="mode" :aria-pressed="store.effects === mode"
                  @click="store.setEffects(mode)">{{ t('membership.' + mode) }}</button>
              </div>
            </div>
          </div>
          <div class="gallery" :style="{ '--count': Math.min(state.config.levels.length,6) }">
            <button v-for="(l,i) in state.config.levels" :key="l.id" class="choice" :data-finish="memberFinish(l, i)"
              :style="{ '--choice': selected === i ? shown.color : l.color }" :aria-pressed="selected === i" :aria-current="index === i ? 'true' : undefined"
              :aria-label="'VIP ' + i + ' ' + l.name" @click="store.previewId = i === index ? '' : l.id">
              <span class="level-label">VIP {{ i }}</span>
              <MemberCrest class="badge-art" :level="selected === i ? shown : l" :index="i" miniature />
              <strong class="tier-name">{{ l.name }}</strong>
              <span class="tier-amount">{{ money(l.threshold) }}</span>
              <span v-if="index === i" class="here">{{ t('membership.current') }}</span>
            </button>
          </div>
          <div class="skin-bar flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-gray-200 bg-white/90 px-4 py-3 text-sm dark:border-dark-700 dark:bg-dark-800">
            <div class="flex items-center gap-3" role="status">
              <span class="h-7 w-7 shrink-0 rounded-full border-2 border-white shadow-sm" :style="{ background: skinColor }" />
              <div>
                <p class="font-semibold">{{ t('membership.activeSkin', { name: skin?.name }) }}</p>
                <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">{{ t(selected > index ? 'membership.lockedSkin' : 'membership.skinHint') }}</p>
              </div>
            </div>
            <button v-if="selected <= index && (selected !== store.skinIndex || store.effects === 'off')" type="button"
              class="btn btn-primary btn-sm" @click="store.applySkin(selected)">
              {{ selected === index ? t('membership.resetSkin') : t('membership.applySkin', { name: shown.name }) }}
            </button>
            <button v-else-if="previewing" type="button" class="btn btn-secondary btn-sm" @click="store.previewId = ''">
              {{ t('membership.back') }}
            </button>
          </div>
          <div class="benefit-detail card" :style="{ '--tone': shown.color }">
            <h3 class="font-semibold">{{ shown.name }}</h3>
            <div>{{ t('membership.threshold') }} <strong>{{ money(shown.threshold) }}</strong></div>
            <div>{{ t('membership.reward') }}
              <strong>{{ shown.reward ? money(shown.reward) : '—' }}</strong>
              <span v-if="state.claimed.includes(shown.id)" class="text-xs text-emerald-600">{{ t('membership.claimed') }}</span>
            </div>
            <div>{{ t('membership.rate') }} <strong>{{ shown.rate }}%</strong></div>
          </div>
          <details class="mt-4 text-sm">
            <summary class="cursor-pointer font-medium">{{ t('membership.compare') }}</summary>
            <div class="mt-3 overflow-x-auto">
              <table class="w-full text-left">
                <thead><tr>
                  <th>{{ t('membership.level') }}</th><th>{{ t('membership.threshold') }}</th>
                  <th>{{ t('membership.reward') }}</th><th>{{ t('membership.rate') }}</th>
                </tr></thead>
                <tbody>
                  <tr v-for="(l,i) in state.config.levels" :key="l.id" :class="{ 'font-semibold text-primary-600 dark:text-primary-300': i === index }">
                    <td>{{ l.name }}</td><td>{{ money(l.threshold) }}</td><td>{{ l.reward ? money(l.reward) : '—' }}</td><td>{{ l.rate }}%</td>
                  </tr>
                </tbody>
              </table>
            </div>
          </details>
          <details class="mt-3 text-sm leading-6 text-gray-500 dark:text-gray-400">
            <summary class="cursor-pointer font-medium">{{ t('membership.rulesTitle') }}</summary>
            <p class="mt-2">{{ t('membership.rules') }}</p>
          </details>
        </section>

        <section class="card px-5 py-5 sm:px-7">
          <h2 class="mb-2 flex items-center gap-2 text-lg font-semibold"><Icon name="clock" size="md" />{{ t('membership.history') }}</h2>
          <p v-if="!state.history.length" class="text-sm text-gray-500">{{ t('membership.empty') }}</p>
          <div v-for="e in state.history" :key="e.id" class="flex flex-wrap items-center justify-between gap-3 border-b border-gray-100 py-3 text-sm last:border-0 dark:border-dark-700">
            <div>{{ t('membership.events.' + e.kind) }}<p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ new Date(e.created_at).toLocaleString(locale) }}</p></div>
            <div class="text-right tabular-nums">
              <strong>{{ money(e.amount || e.bonus) }}</strong>
              <p v-if="e.amount && e.bonus" class="text-xs">{{ t('membership.bonus') }} {{ money(e.bonus) }}</p>
            </div>
          </div>
        </section>
      </template>
      <p v-else-if="!error">{{ t('common.loading') }}</p>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { storeToRefs } from 'pinia'
import AppLayout from '@/components/layout/AppLayout.vue'
import MemberCrest from '@/components/user/MemberCrest.vue'
import Icon from '@/components/icons/Icon.vue'
import { memberFinish } from '@/utils/memberFinish'
import { membershipAPI, type Membership } from '@/api/membership'
import { useAppStore, useAuthStore } from '@/stores'
import { effectModes, useMembershipStore } from '@/stores/membership'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { resolveSiteBillingMode } from '@/utils/siteBillingMode'

const { t, locale } = useI18n()
const auth = useAuthStore()
const app = useAppStore()
const store = useMembershipStore()
const state = ref<Membership>()
const busy = ref(false)
const error = ref('')
const notice = ref('')
const { levelIndex: index, displayIndex: selected, displayLevel: shown, skinLevel: skin } = storeToRefs(store)
const level = computed(() => state.value?.config.levels[index.value])
const next = computed(() => state.value?.config.levels.find(l => l.threshold > (state.value?.total ?? 0)))
const previewing = computed(() => selected.value !== index.value)
// Skin controls artwork, while level and benefits stay tied to the account.
const passSkin = computed(() => store.effects === 'off' ? shown.value : store.themeLevel)
const passRank = computed(() => store.effects === 'off' ? selected.value : store.themeIndex)
const skinColor = computed(() => `linear-gradient(135deg, ${skin.value?.color}, ${store.skinIndex >= 5 ? '#131318' : 'white'})`)
const target = computed(() => previewing.value ? shown.value : next.value)
const progress = computed(() => {
  if (!target.value?.threshold || !state.value) return 100
  return Math.min(100, 100 * state.value.total / target.value.threshold)
})
const gap = computed(() => {
  if (!state.value || !target.value) return t('membership.top')
  const difference = target.value.threshold - state.value.total
  if (difference <= 0) return t('membership.reached')
  return t('membership.gap', { amount: money(difference), name: target.value.name })
})
const available = computed(() => state.value ? state.value.upgrades + Math.max(0, state.value.pending) : 0)
const money = (value: number) => (value < 0 ? '−$' : '$') + Math.abs(value).toLocaleString(locale.value, { maximumFractionDigits: 8 })
const action = computed(() => {
  if (auth.isSimpleMode) return ''
  if (isFeatureFlagEnabled(FeatureFlags.payment) && resolveSiteBillingMode(app.cachedPublicSettings) !== 'subscription_only' && store.visible('/purchase')) return '/purchase'
  return store.visible('/redeem') ? '/redeem' : ''
})

async function load() {
  const uid = auth.user?.id
  if (!uid) return
  busy.value = true
  error.value = ''
  try {
    const data = await membershipAPI.get()
    if (auth.user?.id === uid) {
      state.value = data
      store.set(uid, data)
    }
  } catch { error.value = t('membership.error') }
  finally { busy.value = false }
}
async function claim() {
  if (!state.value || busy.value || !available.value) return
  busy.value = true
  notice.value = ''
  try {
    const result = await membershipAPI.claim(state.value.revision)
    notice.value = t('membership.received', { amount: money(result.credited) })
    void auth.refreshUser().catch(() => {})
    await load()
  } catch { error.value = t('membership.claimError') }
  finally { busy.value = false }
}
onMounted(load)
</script>

<style scoped>
th,td { padding:10px 6px; border-bottom:1px solid #8994a733; overflow-wrap:anywhere; }
.vip { container-type: inline-size; font-variant-numeric: tabular-nums; }
.showcase { display: grid; grid-template-columns: minmax(0, 2.08fr) minmax(280px, 1fr); gap: 20px; }
.pass {
  --foil: color-mix(in srgb, var(--tone) 36%, white);
  --base: #0b1731;
  position: relative; isolation: isolate; overflow: hidden; display: flex; flex-direction: column;
  color: white; border-radius: 24px; padding: 24px 34px 26px;
  background:
    radial-gradient(ellipse 52% 104% at 77% 24%, color-mix(in srgb, var(--tone) 93%, white), transparent 83%),
    linear-gradient(124deg, var(--base) 12%, color-mix(in srgb, var(--tone) 40%, var(--base)) 68%, var(--base));
  box-shadow: inset 0 0 0 1px #ffffff25, 0 10px 28px #12254515;
}
.pass-muted { opacity:.8; }
.pass::before { content: ''; position: absolute; inset: 9px; border-radius: 17px; border: 1px solid color-mix(in srgb, var(--foil) 28%, transparent); pointer-events:none; }
.pass[data-finish="1"] { --base: #301710; }
.pass[data-finish="2"] { --base: #101f37; }
.pass[data-finish="3"] { --base: #291c0a; --foil: #ffe2a0; }
.pass[data-finish="4"] { --base: #042427; }
.pass[data-finish="5"] {
  --base: #090a0b;
  --foil: color-mix(in srgb, var(--tone) 77%, #f3d9a9);
  background: radial-gradient(ellipse 46% 92% at 77% 35%, color-mix(in srgb, var(--tone) 15%, #101113), transparent 76%),
    linear-gradient(125deg, #090a0c 8%, #1c1d20 39%, #090a0c 81%);
  box-shadow: inset 0 0 0 1px #8d703d99, 0 10px 28px #11111122;
}
.pass[data-finish="5"] .name { background-image:linear-gradient(155deg,#ddc08b 10%,var(--foil) 53%,#a08146 95%); }
.pass[data-finish="5"] .rank { background:var(--base); color:var(--foil); box-shadow: inset 0 0 0 1px var(--foil); }
.pass[data-finish="5"] .track::-webkit-progress-value { background:linear-gradient(to right,#81622f,var(--foil)); }
.vip-violet .pass[data-finish="5"] {
  --base:#1c0b32;
  --foil:#ebe2ff;
  background: radial-gradient(ellipse 53% 110% at 78% 32%, #7752ac, transparent 76%), linear-gradient(121deg,#180f2a,#312044,#161127);
}
.vip-violet .pass[data-finish="5"] .name { background-image:linear-gradient(150deg,white 12%,var(--foil) 80%); }
.vip-violet .pass[data-finish="5"] .track::-webkit-progress-value { background:linear-gradient(to right,#8764b1,var(--foil)); }
.engraving { position: absolute; inset: 0; width: 100%; height: 100%; z-index:-1; color:var(--foil); opacity:.31; mask-image:linear-gradient(90deg,transparent 8%,#000 75%); }
[data-finish="1"] .engraving { transform:scaleY(-1); }
[data-finish="3"] .engraving { transform:rotate(-12deg) scale(1.3); }
[data-finish="4"] .engraving { transform:rotate(15deg) scale(1.4); }
[data-finish="5"] .engraving { transform:scaleY(-1.4) rotate(-9deg); }
.identity { display:grid; grid-template-columns: minmax(0,1fr) 44%; align-items:center; flex:1; min-height:190px; }
.insignia { width:100%; max-height:216px; animation:reveal .46s ease-out; }
@keyframes reveal { from { opacity:.25; transform:translateY(6px) scale(.94); } }
.rank { color:var(--base); background:linear-gradient(123deg,var(--foil),white 62%,var(--foil)); border-radius:5px; padding:2px 10px; font-size:14px; letter-spacing:.04em; font-weight:800; }
.name { margin:14px 0 10px; font-size:clamp(1.85rem,4cqw,3.1rem); font-weight:700; letter-spacing:.02em; line-height:1.22; overflow-wrap:anywhere; color:var(--foil); background:linear-gradient(150deg,white 12%,var(--foil) 80%); background-clip:text; -webkit-text-fill-color:transparent; }
.identity strong { color:var(--foil); }
.status { margin-top:14px; font-size:14px; }
.track { display:block; width:100%; margin:10px 0 12px; height:7px; border:0; border-radius:8px; overflow:hidden; background:#ffffff29; }
.track::-webkit-progress-bar { background:transparent; }
.track::-webkit-progress-value { border-radius:8px; background:linear-gradient(to right,var(--foil),white); }
.track::-moz-progress-bar { background:var(--foil); }
.wallet { display:flex; min-width:0; flex-direction:column; border-radius:22px; padding:28px; }
.wallet dt, .settled { @apply text-gray-500 dark:text-gray-400; }
.wallet dd { font-weight:600; }
.amount { font-size:clamp(2.2rem,4cqw,3.3rem); line-height:1.15; letter-spacing:-.035em; margin:14px 0 20px; padding-bottom:20px; border-bottom:1px dashed #8994a750; overflow-wrap:anywhere; }
.collect,.settled { margin-top:auto; border-radius:12px; padding:13px 8px; font-weight:600; font-size:15px; text-align:center; }
.settled { background:#8396ac13; font-weight:400; }
.collect { background:linear-gradient(110deg,#121d32,color-mix(in srgb,var(--own) 54%,#101525)); color:white; transition:filter .2s; }
.dark .collect { background:color-mix(in srgb,var(--own) 32%,white); color:#11192d; }
.collect:hover { filter:brightness(1.15); }
.appearance { @apply flex items-center rounded-xl border border-gray-200 bg-white/80 p-1 pl-3 text-xs font-medium text-gray-600 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-300; }
.appearance button { padding: 7px 10px; border-radius: 8px; }
.appearance button:hover { background: #8a98b523; }
.appearance button[aria-pressed=true] { color: white; background:var(--vip-deep,#344363); }
.appearance.palette { padding-left:4px; }
.palette button::before { content:''; display:inline-block; width:11px; height:11px; margin-right:6px; border-radius:50%; vertical-align:-1px; background:linear-gradient(120deg,#090a0c 46%,#937136 50%); border:1px solid #b59861; }
.palette button + button::before { background:linear-gradient(120deg,#5e398f 46%,#dcc4f8 50%); border-color:#b197d9; }
.gallery { display:grid; grid-template-columns:repeat(var(--count),minmax(0,1fr)); gap:12px; }
.choice {
  @apply relative flex min-w-0 flex-col items-center justify-start rounded-2xl border border-gray-200 bg-white px-2 pb-4 pt-3 dark:border-dark-700 dark:bg-dark-800;
  background-image:linear-gradient(0deg,transparent 20%,color-mix(in srgb,var(--choice) 9%,transparent));
  transition:transform .18s,border-color .18s;
}
.choice:hover { transform:translateY(-3px); border-color:var(--choice); }
.choice[aria-pressed=true] { border-color:var(--choice); box-shadow:inset 0 0 0 1px var(--choice); background-image:linear-gradient(0deg,transparent,color-mix(in srgb,var(--choice) 24%,transparent)); }
.level-label { font-weight:700; font-size:12px; letter-spacing:.06em; color:color-mix(in srgb,var(--choice) 70%,#0b1420); }
.dark .level-label { color:color-mix(in srgb,var(--choice) 52%,white); }
.badge-art { width:min(100%,104px); margin:3px auto; }
.tier-name { max-width:100%; overflow-wrap:anywhere; font-size:15px; line-height:1.4; }
.tier-amount { @apply mt-1 text-sm text-gray-500 dark:text-gray-400; overflow-wrap:anywhere; }
.dark .choice[data-finish="5"] {
  background:linear-gradient(133deg, #212225, #0a0b0d 70%, #1a1a19);
  border-color:color-mix(in srgb,var(--choice) 55%,#141414);
  color:#ebdfc6;
}
.dark .choice[data-finish="5"][aria-pressed=true] { border-color:var(--choice); }
.dark .choice[data-finish="5"] .level-label { color:color-mix(in srgb,var(--choice) 80%,white); }
.dark .choice[data-finish="5"] .tier-amount { color:#bebcb7; }
.dark .vip-violet .choice[data-finish="5"] { background:linear-gradient(135deg,#312044,#161127); color:#e4d3ff; }
.here { position:absolute; top:-9px; right:8px; color:white; background:color-mix(in srgb,var(--choice) 60%,#101d2b); border-radius:6px; font-size:11px; padding:2px 6px; }
.skin-bar { margin-top:14px; }
.benefit-detail { display:flex; margin-top:14px; align-items:center; justify-content:space-between; gap:16px; padding:18px 24px; font-size:14px; flex-wrap:wrap; }
.benefit-detail h3 { overflow-wrap:anywhere; color:color-mix(in srgb, var(--tone) 65%,#101827); }
.dark .benefit-detail h3 { color:color-mix(in srgb,var(--tone) 60%,white); }
.benefit-detail div { @apply text-gray-500 dark:text-gray-400; }
.benefit-detail strong { @apply ml-2 text-gray-900 dark:text-gray-100; }
/* Keep the pearl face on all light-mode tiers except the top one. */
:root:not(.dark) .console-page:not(.vip-top) .pass {
  --ink: color-mix(in srgb, var(--tone) 25%, var(--base));
  --foil: color-mix(in srgb, var(--tone) 60%, var(--base));
  --wash: color-mix(in srgb, var(--tone) 22%, white);
  --rim: color-mix(in srgb, var(--tone) 74%, white);
  color: var(--ink);
  border: 1px solid transparent;
  background:
    radial-gradient(ellipse 42% 76% at 78% 34%, var(--wash), transparent 94%) padding-box,
    linear-gradient(118deg, var(--wash) -40%, white 37%, #ffffffde 45%, white 60%, var(--wash) 160%) padding-box,
    linear-gradient(125deg, var(--rim), white 24%, var(--tone) 50%, white 70%, var(--rim)) border-box;
  box-shadow: inset 0 0 0 2px #ffffffc4, 0 5px 18px #191d2810;
}
:root:not(.dark) .console-page:not(.vip-top) .pass[data-finish="5"] {
  --ink: var(--vip-ink, var(--base));
  --wash: color-mix(in srgb, var(--vip-rim, var(--base)) 19%, white);
  --rim: var(--vip-rim, var(--base));
}
:root:not(.dark) .console-page:not(.vip-top) .pass::before { border-color: color-mix(in srgb, var(--tone) 48%, transparent); }
:root:not(.dark) .console-page:not(.vip-top) .pass .name { background-image:linear-gradient(125deg,var(--ink) 12%,var(--foil) 64%,var(--ink)); }
:root:not(.dark) .console-page:not(.vip-top) .pass .rank { background:var(--ink); color:white; box-shadow:none; }
:root:not(.dark) .console-page:not(.vip-top) .pass[data-finish="5"] .rank { color:var(--vip-gilt,#e5c991); }
:root:not(.dark) .console-page:not(.vip-top) .pass .engraving { opacity:.23; }
:root:not(.dark) .console-page:not(.vip-top) .pass .track { background:color-mix(in srgb,var(--ink) 11%,transparent); }
:root:not(.dark) .console-page:not(.vip-top) .pass .track::-webkit-progress-value { background:linear-gradient(to right,var(--ink),var(--tone)); }
:root:not(.dark) .choice[data-finish="5"] {
  background: linear-gradient(140deg, color-mix(in srgb, var(--vip-rim,#23252a) 13%, white), white 70%);
}
@container (max-width: 940px) {
  .showcase { gap:14px; grid-template-columns:minmax(0,1.8fr) minmax(235px,1fr); }
  .pass,.wallet { padding:22px; }
  .gallery { gap:8px; }
  .status { font-size:13px; }
}
@container (max-width: 740px) {
  .showcase { grid-template-columns:minmax(0,1fr); }
  .identity { min-height:125px; }
  .wallet { display:grid; grid-template-columns:1fr auto; gap:8px; align-items:center; }
  .wallet h2 { font-size:14px; }
  .wallet > div { grid-column:1 / -1; }
  .amount { font-size:32px; margin:0; padding:0; border:0; }
  .collect,.settled { grid-row:2; grid-column:2; padding:10px 16px; font-size:14px; }
  .wallet dl { grid-column:1/-1; display:flex; flex-wrap:wrap; gap:8px 20px; margin:6px 0 0; }
  .wallet dl > div { font-size:13px; }
  .wallet p[role=status] { grid-column:1/-1; margin:0; }
  .gallery { grid-template-columns:repeat(min(3,var(--count)),minmax(0,1fr)); row-gap:14px; }
  .badge-art { width:76px; }
  .choice { padding:10px 4px; }
  .tier-name,.tier-amount { font-size:13px; }
  .benefit-detail { display:grid; grid-template-columns:repeat(3,minmax(0,1fr)); padding:16px 12px; gap:10px; font-size:12px; }
  .benefit-detail h3 { grid-column:1/-1; font-size:15px; }
  .benefit-detail strong { display:block; font-size:14px; margin:4px 0 0; overflow-wrap:anywhere; }
}
@container (max-width: 430px) {
  .pass { padding:20px; }
  .wallet { padding:16px; }
  .rank { font-size:12px; padding:2px 6px; }
  .name { font-size:26px; }
  .identity > div > div { font-size:12px; }
  .insignia { width:115%; margin-left:-7%; }
  .status { margin-top:12px; }
  .here { right:3px; font-size:10px; }
}
@media (prefers-reduced-motion: reduce) { .insignia { animation:none; } .choice:hover { transform:none; } }
</style>

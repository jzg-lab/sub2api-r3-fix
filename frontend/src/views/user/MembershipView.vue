<template>
  <AppLayout :immersive="!!passSkin && showSky">
    <div class="vip text-gray-900 dark:text-gray-100" :class="{ 'has-sky': showSky }">
      <div v-if="error" class="error flex items-center gap-4 text-sm text-red-600" role="alert">
        {{ error }} <button class="btn btn-secondary" @click="load">{{ t('common.refresh') }}</button>
      </div>
      <template v-if="state && level && shown && passSkin">
        <div class="showcase" :style="showSky ? { '--tone': memberTone(passSkin) } : undefined">
          <section ref="pass" class="pass" :data-finish="memberFinish(passSkin, passRank)">
            <MemberSky v-if="showSky && store.artReady" :level="passSkin" :index="passRank"
              :levels="state.config.levels" :animated="store.effects === 'dynamic'" :quality="store.quality" @slow="store.reduceQuality" :close-up="store.closeUp"
              @select="select" @camera="store.setCloseUp" />
            <div class="identity" aria-live="polite">
              <div class="flex flex-wrap items-center gap-2 text-sm font-medium">
                <MemberCrest v-if="showSky && customMark(shown)" :level="shown" :index="selected" class="w-5" />
                <span class="rank">VIP {{ selected }}</span>
                <span class="pass-muted">{{ t(previewing ? 'membership.previewing' : state.manual ? 'membership.assigned' : 'membership.current') }}</span>
              </div>
              <h2 class="name">{{ memberName(shown, t) }}</h2>
              <p v-if="passRank !== selected" class="mb-2 text-xs pass-muted">{{ t('membership.skySkin', { name: memberName(passSkin, t) }) }}</p>
              <p class="flex flex-wrap items-center gap-2 text-sm">
                <Icon name="sparkles" size="sm" /> {{ t('membership.bonus') }} <strong class="text-lg">{{ shown.rate }}%</strong>
              </p>
            </div>
          </section>
          <button v-if="showSky" ref="summary" type="button" class="sky-summary"
            :aria-label="t('membership.openAccount')" @click="showAccount">
            <span><span>{{ t('membership.lifetime') }}</span><strong>{{ money(state.total) }}</strong></span>
            <span><span>{{ t('membership.available') }}</span><strong>{{ money(available) }}</strong></span>
            <Icon name="chevronDown" size="sm" />
          </button>
          <div ref="account" class="account" :tabindex="showSky ? -1 : undefined">
            <section class="status">
              <div class="flex flex-wrap justify-between gap-x-3 gap-y-1">
                <span class="credit-field pass-muted">{{ t('membership.lifetime') }}</span>
                <strong><span class="credit-field">{{ money(state.total) }}</span><span v-if="target?.threshold" class="font-normal pass-muted"> / {{ money(target.threshold) }}</span></strong>
              </div>
              <span class="relative block progress-line">
                <progress class="track" :value="progress" max="100" :aria-label="t('membership.lifetime')" />
              </span>
              <div class="flex flex-wrap items-center justify-between gap-2">
                <p class="min-w-0 break-words">{{ gap }}</p>
                <div v-if="previewing" class="preview-actions">
                  <button type="button" class="step" :aria-label="t('membership.previousSky')" @click="step(-1)">
                    <Icon name="chevronLeft" size="sm" />
                  </button>
                  <button type="button" class="back" @click="store.previewId = ''">{{ t('membership.back') }}</button>
                  <button type="button" class="step" :aria-label="t('membership.nextSky')" @click="step(1)">
                    <Icon name="chevronRight" size="sm" />
                  </button>
                </div>
                <RouterLink v-else-if="action" :to="action" class="inline-flex items-center gap-1 font-semibold">
                  {{ t(action === '/purchase' ? 'nav.recharge' : 'nav.redeem') }} <Icon name="chevronRight" size="sm" />
                </RouterLink>
              </div>
              <p v-if="state.manual" class="mt-2 text-xs pass-muted">{{ t('membership.manualHint') }}</p>
            </section>
            <section class="wallet" :style="showSky ? { '--own': memberTone(level) } : undefined">
              <div class="flex items-center justify-between gap-2">
                <h2 class="flex items-center gap-2 text-base font-semibold"><Icon name="gift" size="md" /><span class="credit-field">{{ t('membership.available') }}</span></h2>
                <button class="rounded-lg p-1.5 text-gray-500 hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-dark-700" :disabled="busy"
                  :aria-label="t('common.refresh')" :title="t('common.refresh')" @click="load">
                  <Icon name="refresh" size="sm" :class="{ 'animate-spin': busy }" />
                </button>
              </div>
              <strong class="amount credit-field">{{ money(available) }}</strong>
              <dl class="text-sm">
                <div class="flex flex-wrap justify-between gap-1">
                  <dt>{{ t('membership.reward') }}</dt><dd>{{ money(state.upgrades) }}</dd>
                </div>
                <div class="flex flex-wrap justify-between gap-1">
                  <dt>{{ t('membership.bonus') }}</dt><dd>{{ money(state.pending) }}</dd>
                </div>
              </dl>
              <p v-if="notice" role="status" class="text-sm text-emerald-700 dark:text-emerald-300">{{ notice }}</p>
              <button v-if="available > 0" class="collect" :disabled="busy" @click="claim">{{ t('membership.collect') }}</button>
              <p v-else class="settled">{{ t('membership.nothing') }}</p>
            </section>
          </div>
        </div>

        <div class="member-content space-y-6">
          <p v-if="state.config.description" class="whitespace-pre-line break-words text-sm leading-6">{{ state.config.description }}</p>
          <section>
            <div class="mb-4 flex flex-wrap items-center justify-between gap-2">
              <div class="flex flex-wrap items-center gap-x-4 gap-y-1">
                <h2 class="text-xl font-semibold">{{ t('membership.benefitsTitle') }}</h2>
                <p class="text-sm text-gray-500 dark:text-gray-400">{{ t(showSky ? 'membership.try' : 'membership.compareHint') }}</p>
              </div>
              <div class="appearance" role="group" :aria-label="t('membership.effects')">
                <button v-for="mode in effectModes" :key="mode" type="button" :aria-pressed="store.preference === mode"
                  @click="store.setEffects(mode)">{{ t('membership.' + mode) }}</button>
              </div>
            </div>
            <p v-if="store.effects === 'static' && store.preference !== 'static'" class="mb-3 text-sm text-gray-500 dark:text-gray-400" role="status">
              {{ t('membership.staticSky') }}
            </p>
            <div ref="gallery" class="gallery" :style="{ '--count': Math.min(state.config.levels.length,6) }">
              <button v-for="(l,i) in state.config.levels" :key="l.id" class="choice" :data-finish="memberFinish(l, i)"
                :style="showSky ? { '--choice': memberTone(selected === i ? shown : l) } : undefined" :aria-pressed="selected === i" :aria-current="index === i ? 'true' : undefined"
                :aria-label="'VIP ' + i + ' ' + memberName(l, t)" @click="preview(i, $event)">
                <img v-if="showSky && store.artReady && gallerySeen" class="badge-art" decoding="async" fetchpriority="low" :src="thumbnail(l, i)" alt="" />
                <span class="level-label">VIP {{ i }}</span>
                <strong class="tier-name">{{ memberName(l, t) }}</strong>
                <span class="tier-amount">{{ money(l.threshold) }}</span>
                <span v-if="index === i" class="here">{{ t('membership.current') }}</span>
              </button>
            </div>
            <div class="skin-bar flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-gray-200 bg-white/90 px-4 py-3 text-sm dark:border-dark-700 dark:bg-dark-800">
              <div class="flex items-center gap-3" role="status">
                <span v-if="showSky" class="h-7 w-7 shrink-0 rounded-full border-2 border-white shadow-sm" :style="{ background: skinColor }" />
                <div>
                  <p class="font-semibold">{{ t('membership.activeSkin', { name: showSky && skin ? memberName(skin, t) : t('membership.off') }) }}</p>
                  <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">{{ t(selected > index ? 'membership.lockedSkin' : showSky ? 'membership.skinHint' : 'membership.defaultHint') }}</p>
                </div>
              </div>
              <button v-if="selected <= index && (selected !== store.skinIndex || store.effects === 'off')" type="button"
                class="btn btn-primary btn-sm" @click="store.applySkin(selected)">
                {{ showSky && selected === index ? t('membership.resetSkin') : t('membership.applySkin', { name: memberName(shown, t) }) }}
              </button>
              <button v-else-if="previewing" type="button" class="btn btn-secondary btn-sm" @click="store.previewId = ''">
                {{ t('membership.back') }}
              </button>
            </div>
            <p v-if="shown.note" class="mt-4 whitespace-pre-wrap break-words text-sm">{{ shown.note }}</p>
            <div class="benefit-detail card" :style="showSky ? { '--tone': memberTone(shown) } : undefined">
              <h3 class="font-semibold">{{ memberName(shown, t) }}</h3>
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
                      <td>{{ memberName(l, t) }}</td><td>{{ money(l.threshold) }}</td><td>{{ l.reward ? money(l.reward) : '—' }}</td><td>{{ l.rate }}%</td>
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
        </div>
      </template>
      <p v-else-if="!error">{{ t('common.loading') }}</p>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { storeToRefs } from 'pinia'
import AppLayout from '@/components/layout/AppLayout.vue'
import MemberCrest from '@/components/user/MemberCrest.vue'
import Icon from '@/components/icons/Icon.vue'
import { customMark, memberArt, memberFinish, memberName, memberTone } from '@/utils/memberFinish'
import { membershipAPI, type Level, type Membership } from '@/api/membership'
import { useAppStore, useAuthStore } from '@/stores'
import { effectModes, useMembershipStore } from '@/stores/membership'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'
import { resolveSiteBillingMode } from '@/utils/siteBillingMode'

const MemberSky = defineAsyncComponent(() => import('@/components/user/sky/MemberSky.vue'))
const { t, locale } = useI18n()
const auth = useAuthStore()
const app = useAppStore()
const store = useMembershipStore()
const state = ref<Membership>()
const pass = ref<HTMLElement | null>(null)
const account = ref<HTMLElement | null>(null)
const summary = ref<HTMLButtonElement | null>(null)
// Only measure on layout changes. The browser handles both scroll directions.
watch([summary, () => store.effects], ([button, effects], _, cleanup) => {
  const panel = account.value
  if (!button || !panel || !window.ResizeObserver) return
  const origins = button.querySelectorAll<HTMLElement>(':scope > span > *')
  const fields = panel.querySelectorAll<HTMLElement>('.credit-field')
  const amount = panel.querySelector<HTMLElement>('.amount')
  if (!amount || origins.length !== fields.length) return
  const values = [amount, ...button.querySelectorAll('strong'), ...panel.querySelectorAll<HTMLElement>('strong .credit-field')]
  const wraps = (el: HTMLElement) => el.offsetHeight > 1.5 * parseFloat(getComputedStyle(el).lineHeight)
  const reduced = window.matchMedia?.('(prefers-reduced-motion: reduce)')
  const canTravel = effects === 'dynamic' && window.CSS?.supports?.('(animation-timeline: scroll(root block)) and (animation-range: 0px 120px)')
  // Switch in place when the browser cannot move the fields or motion is disabled.
  const swap = window.IntersectionObserver && new IntersectionObserver(([entry]) => {
    button.toggleAttribute('data-details', entry.isIntersecting || entry.boundingClientRect.top < 0)
  }, { rootMargin: '0px 0px -118px' })
  const align = () => {
    panel.removeAttribute('data-aligned')
    // A wrapped value cannot travel between rows without crossing another amount.
    panel.removeAttribute('data-wrapped')
    const wrapped = values.some(wraps)
    panel.toggleAttribute('data-wrapped', wrapped)
    if (wrapped || !canTravel || reduced?.matches) {
      button.toggleAttribute('data-instant', !!swap)
      swap?.observe(panel)
      return
    }
    swap?.disconnect()
    button.removeAttribute('data-instant')
    // The teaser and the expanded ledger share a top edge once aligned.
    const panelBox = panel.getBoundingClientRect()
    const rowTop = button.getBoundingClientRect().top
    const poses = Array.from(fields, (field, i) => {
      const from = origins[i].getBoundingClientRect()
      const to = field.getBoundingClientRect()
      const x = from.left - to.left
      const y = from.top - rowTop - (to.top - panelBox.top) + (from.height - to.height) / 2
      const scale = parseFloat(getComputedStyle(origins[i]).fontSize) / parseFloat(getComputedStyle(field).fontSize)
      return `translate(${x}px,${y}px) scale(${scale})`
    })
    const depth = amount.getBoundingClientRect().bottom - panelBox.top
    panel.style.setProperty('--amount-depth', `${depth}px`)
    fields.forEach((field, i) => field.style.setProperty('--start', poses[i]))
    panel.setAttribute('data-aligned', '')
  }
  // Stacking changes the measured height. Apply it outside the resize delivery.
  let frame = 0
  const size = new ResizeObserver(() => {
    cancelAnimationFrame(frame)
    frame = requestAnimationFrame(align)
  })
  reduced?.addEventListener?.('change', align)
  size.observe(button)
  origins.forEach(el => size.observe(el))
  size.observe(panel)
  // A tier switch can remove the threshold without resizing the whole ledger.
  panel.querySelectorAll('.status, .status strong, .wallet, .credit-field').forEach(el => size.observe(el))
  cleanup(() => {
    size.disconnect()
    swap?.disconnect()
    reduced?.removeEventListener?.('change', align)
    button.removeAttribute('data-instant')
    cancelAnimationFrame(frame)
    panel.removeAttribute('data-aligned')
    panel.removeAttribute('data-wrapped')
  })
}, { flush: 'post' })
const busy = ref(false)
const error = ref('')
const notice = ref('')
const { levelIndex: index, displayIndex: selected, displayLevel: shown, skinLevel: skin } = storeToRefs(store)
const level = computed(() => state.value?.config.levels[index.value])
const next = computed(() => state.value?.config.levels.find(l => l.threshold > (state.value?.total ?? 0)))
const previewing = computed(() => store.previewIndex >= 0)
// Native lazy loading can still fetch the entire gallery a viewport early.
const gallery = ref<HTMLElement | null>(null)
const gallerySeen = ref(typeof IntersectionObserver === 'undefined')
watch(gallery, (element, _, cleanup) => {
  if (!element || gallerySeen.value) return
  const observer = new IntersectionObserver(([entry]) => {
    if (entry.isIntersecting) {
      gallerySeen.value = true
      observer.disconnect()
    }
  })
  observer.observe(element)
  cleanup(() => observer.disconnect())
}, { flush: 'post' })
const thumbnails = import.meta.glob<string>('../../assets/member/thumb/*.webp', { eager: true, import: 'default', query: '?no-inline' })
function thumbnail(item: Level, i: number) {
  const name = memberArt(memberFinish(item, i), store.closeUp)
  return thumbnails['../../assets/member/thumb/' + name + '.webp']
}
function select(i: number) {
  const item = state.value?.config.levels[i]
  if (!item) return
  store.previewId = i === index.value && (i === store.skinIndex || store.effects === 'off') ? '' : item.id
}
function step(offset: number) {
  const count = state.value?.config.levels.length
  if (count) select((selected.value + offset + count) % count)
}
function scrollBehavior() {
  return store.effects === 'dynamic' && !window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ? 'smooth' : 'instant'
}
function showAccount() {
  account.value?.focus({ preventScroll: true })
  account.value?.scrollIntoView({ block: 'center', behavior: scrollBehavior() })
}
function preview(i: number, event: MouseEvent) {
  select(i)
  // On small screens the gallery can sit entirely below the card.
  // Leave keyboard focus in the gallery so users can continue comparing levels.
  if (showSky.value && event.detail && pass.value && pass.value.getBoundingClientRect().top < 0) {
    pass.value.scrollIntoView({ block: 'start', behavior: scrollBehavior() })
  }
}
// Skin controls artwork, while level and benefits stay tied to the account.
const showSky = computed(() => store.effects !== 'off' && !app.backendModeEnabled && store.visible('/vip'))
const passSkin = computed(() => showSky.value ? store.themeLevel : shown.value)
const passRank = computed(() => showSky.value ? store.themeIndex : selected.value)
const skinColor = computed(() => `linear-gradient(135deg, ${skin.value && memberTone(skin.value)}, ${store.skinIndex >= 5 ? '#131318' : 'white'})`)
const target = computed(() => previewing.value ? shown.value : next.value)
const progress = computed(() => {
  if (!target.value?.threshold || !state.value) return 100
  return Math.min(100, 100 * state.value.total / target.value.threshold)
})
const gap = computed(() => {
  if (!state.value || !target.value) return t('membership.top')
  const difference = target.value.threshold - state.value.total
  if (difference <= 0) return t('membership.reached')
  return t('membership.gap', { amount: money(difference), name: memberName(target.value, t) })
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
.vip {
  container: membership / inline-size;
  font-variant-numeric: tabular-nums;
  --gutter: clamp(18px, 3.2vw, 64px);
}
.error { padding: 14px var(--gutter); }
.pass {
  --title-ink: color-mix(in srgb, var(--tone) 43%, white);
  position: relative;
  isolation: isolate;
  overflow: hidden;
  display: flex;
  align-items: flex-end;
  scroll-margin-top: 65px;
}
.has-sky .pass {
  min-height: clamp(420px, min(65cqw, 69svh), 1020px);
  padding: 120px var(--gutter) clamp(30px, 5svh, 64px);
  color: #fafaff;
  background: #070911;
}
.has-sky .identity {
  max-width: 62%;
  text-shadow: 0 2px 14px #000b;
}
.identity { position: relative; pointer-events: none; overflow-wrap: anywhere; }
.identity > div { gap: 12px; }
.rank { font-weight: 650; letter-spacing: .12em; }
.has-sky :is(.rank,.identity strong) { color: var(--title-ink); }
.pass-muted { opacity: .8; }
.name {
  margin: 11px 0 12px;
  font-size: clamp(40px, 5.6cqw, 86px);
  font-weight: 550;
  line-height: 1.15;
  letter-spacing: .055em;
}
:lang(en) .name { letter-spacing: -.025em; }
.account, .member-content {
  max-width: 1440px;
  margin-inline: auto;
  padding: clamp(23px, 3cqw, 42px) var(--gutter);
}
.account {
  --rule: color-mix(in srgb, var(--tone) 16%, #a4acbd40);
  display: grid;
  grid-template-columns: minmax(0, .92fr) minmax(0,1.08fr);
  align-items: center;
  gap: var(--gutter);
  padding-block: clamp(19px, 2cqw, 32px);
  border-bottom: 1px solid var(--rule);
}
.status { font-size: 14px; overflow-wrap: anywhere; }
.status a { color: var(--vip-ink, inherit); }
.preview-actions { display: flex; align-items: center; gap: 5px; }
.preview-actions button { min-height: 34px; font-size: 13px; white-space: nowrap; font-weight: 600; }
.preview-actions .step {
  border-radius: 50%; width: 34px; display: grid; place-items: center;
  color: var(--vip-ink, inherit); border: 1px solid var(--rule);
}
.preview-actions .step:hover { background: var(--vip-mist, #8293ac20); }
.preview-actions .back { padding-inline: 5px; text-decoration: underline; text-underline-offset: 4px; }
.track {
  display: block; width: 100%; margin: 13px 0; height: 5px;
  border: 0; border-radius: 8px; overflow: hidden; background: #8994a733;
}
.track::-webkit-progress-bar { background: transparent; }
.track::-webkit-progress-value { border-radius: 8px; background: linear-gradient(90deg, var(--tone), var(--vip-ink, var(--tone))); }
.track::-moz-progress-bar { background: var(--tone); }
.wallet {
  display: grid;
  grid-template-columns: 1fr auto;
  gap: 0 12px;
  padding-left: var(--gutter);
  border-left: 1px solid var(--rule);
  align-items: center;
  overflow-wrap: anywhere;
}
.wallet > div { justify-content: flex-start; }
.wallet h2 { font-size: 14px; font-weight: 500; }
.wallet h2 svg { color: var(--vip-ink, inherit); }
.wallet dl { grid-column: 1/-1; display: flex; flex-wrap: wrap; gap: 6px 21px; font-size: 13px; }
.wallet dl > div { justify-content: flex-start; gap: 7px; }
.wallet dt, .settled { @apply text-gray-500 dark:text-gray-400; }
.wallet dd { font-weight: 600; }
.wallet p[role=status] { grid-column: 1/-1; margin-top: 5px; }
.amount { font-size: clamp(26px,3cqw,44px); font-weight: 550; line-height: 1.12; letter-spacing: -.025em; margin: 0 0 6px; }
.collect, .settled {
  grid-area: 1 / 2 / span 2;
  max-width: 13em;
  border-radius: 10px;
  padding: 12px 22px;
  font-size: 14px;
  font-weight: 600;
  text-align: center;
}
.settled { background: #8396ac13; font-weight: 400; }
.collect { background: color-mix(in srgb, var(--own) 43%, #101525); color: white; }
.dark .collect { background: color-mix(in srgb,var(--own) 32%,white); color: #11192d; }
.collect:hover { filter: brightness(1.13); }
.vip:not(.has-sky) { max-width: 1260px; margin-inline: auto; --gutter: 0px; --tone: #7891ac; --own: var(--tone); }
.vip:not(.has-sky) .name { font-size: 36px; }
.vip:not(.has-sky) .wallet { padding-left: 22px; }
.appearance { @apply flex flex-wrap items-center rounded-xl border border-gray-200 bg-white/80 p-1 text-xs font-medium text-gray-600 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-300; }
.appearance button { min-height: 36px; padding: 7px clamp(6px,1vw,12px); border-radius: 8px; }
@media (max-width: 555px) {
  .appearance { width: 100%; display: grid; grid-template-columns: repeat(5, minmax(0, 1fr)); align-items: stretch; }
  .appearance button { padding-inline: 2px; min-height: 44px; text-wrap: balance; }
}
.appearance button:focus-visible { outline: 2px solid currentColor; outline-offset: 2px; }
.appearance button:hover { background: #8a98b523; }
.appearance button[aria-pressed=true] { color: white; background: var(--vip-ink,#344363); }
.dark .appearance button[aria-pressed=true] { color: #090d16; background: var(--vip-light,#d6dfef); }
.gallery { display: grid; grid-template-columns: repeat(var(--count),minmax(0,1fr)); gap: 12px; }
.choice {
  position: relative;
  isolation: isolate;
  display: flex;
  flex-direction: column;
  justify-content: flex-end;
  align-items: flex-start;
  overflow: hidden;
  min-height: clamp(116px,12.3cqw,158px);
  padding: 44px 14px 13px;
  text-align: left;
  color: white;
  background: #090d16;
  border-radius: 13px;
  border: 1px solid #8899b540;
  overflow-wrap: anywhere;
}
.choice::after, .badge-art { position: absolute; inset: 0; width: 100%; height: 100%; z-index: -1; object-fit: cover; }
.choice::after { content: ''; background: linear-gradient(0deg, #040714eb, #04071570 44%, transparent 82%),linear-gradient(65deg,#04081779,transparent 74%); }
.choice[aria-pressed=true] {
  border-color: color-mix(in srgb, var(--choice) 75%, white);
  box-shadow: 0 0 0 2px var(--choice), 0 4px 14px color-mix(in srgb, var(--choice) 23%, transparent);
}
.level-label { font-size: 11px; letter-spacing: .08em; font-weight: 600; color: color-mix(in srgb, var(--choice) 46%, white); }
.tier-name { font-size: 17px; font-weight: 600; line-height: 1.5; }
.tier-amount { font-size: 12px; color: #ccd5e3; }
.here { position: absolute; top: 7px; right: 7px; color: #fff; background: #0d0e1ac4; border: 1px solid #fff3; border-radius: 16px; font-size: 10px; padding: 2px 6px; }
.vip:not(.has-sky) .choice {
  @apply border-gray-200 bg-white text-gray-900 dark:border-dark-700 dark:bg-dark-800 dark:text-gray-100;
  min-height: 108px;
  padding-top: 32px;
  --choice: var(--tone);
}
.vip:not(.has-sky) .choice::after { content: none; }
.vip:not(.has-sky) :is(.level-label, .tier-amount) { color: inherit; opacity: .78; }
.vip:not(.has-sky) .here { color: inherit; background: #8491ab24; border: none; }
.skin-bar { margin-top:14px; }
.benefit-detail { display:flex; margin-top:14px; align-items:center; justify-content:space-between; gap:16px; padding:18px 24px; font-size:14px; flex-wrap:wrap; }
.benefit-detail h3 { overflow-wrap:anywhere; color:color-mix(in srgb, var(--tone) 65%,#101827); }
.dark .benefit-detail h3 { color:color-mix(in srgb,var(--tone) 60%,white); }
.benefit-detail div { @apply text-gray-500 dark:text-gray-400; }
.benefit-detail strong { @apply ml-2 text-gray-900 dark:text-gray-100; }
@media (prefers-reduced-motion: no-preference) {
  [data-effects="dynamic"] .badge-art { transition: transform .4s ease-out; }
  [data-effects="dynamic"] .choice:is(:hover,:focus-visible) .badge-art { transform: scale(1.08); }
}
@container membership (max-width: 940px) {
  .gallery { gap: 9px; }
  .choice { padding-inline: 10px; }
  .status { font-size: 13px; }
  .collect,.settled { padding-inline: 14px; font-size: 13px; }
}
@container membership (max-width: 740px) {
  .has-sky .pass { min-height: clamp(395px, 64svh, 760px); padding-bottom: 26px; }
  .account { grid-template-columns: minmax(0,1fr); gap: 16px; }
  .preview-actions { margin-left: auto; }
  .preview-actions .step { width: 40px; min-height: 40px; }
  .wallet,.vip:not(.has-sky) .wallet { padding: 12px 0 0; border-left: none; border-top: 1px solid var(--rule); }
  .gallery { grid-template-columns: repeat(min(3,var(--count)),minmax(0,1fr)); gap: 10px; }
  .benefit-detail { display:grid; grid-template-columns:repeat(3,minmax(0,1fr)); padding:16px 12px; gap:10px; font-size:12px; }
  .benefit-detail h3 { grid-column:1/-1; font-size:15px; }
  .benefit-detail strong { display:block; font-size:14px; margin:4px 0 0; overflow-wrap:anywhere; }
}
@container membership (max-width: 540px) {
  .rank, .identity > div { font-size: 12px; }
  .name { font-size: 36px; margin: 8px 0; }
  :lang(en) .name { font-size: 30px; }
  .has-sky .identity { max-width: 100%; }
  .has-sky .pass[data-finish="5"] .identity { max-width: calc(100% - 156px); }
  :lang(en) .has-sky .pass[data-finish="5"] .identity { max-width: calc(100% - 172px); }
  :lang(en) .pass[data-finish="5"] .name { font-size: clamp(22px,6.3cqw,30px); }
  .choice { padding: 42px 8px 10px; min-height: 109px; }
  .tier-name { font-size: 14px; }
  .tier-amount { font-size: 11px; }
  .here { right: 4px; top: 4px; }
  .collect, .settled { padding: 11px 12px; font-size: 12px; max-width: 10em; }
}
@container membership (max-width: 382px) {
  .identity > div { gap: 6px; }
  .identity p { font-size: 12px; gap: 5px; }
  .identity p strong { font-size: 15px; }
  :lang(en) .identity p svg { display: none; }
  :lang(en) .has-sky .pass[data-finish="5"] .name { font-size: 21px; }
}
@media (max-height: 560px) and (orientation: landscape) {
  .has-sky .pass { min-height: max(280px, 100svh - 65px); padding-block: 84px 22px; }
  .name { margin-block: 6px; font-size: 32px; }
}
.vip.has-sky .showcase{--peek:clamp(54px,7svh,72px)}
.vip.has-sky .pass {
 min-height:max(200px,100vh - 65px - var(--peek));
 min-height:max(200px,100dvh - 65px - var(--peek));
 padding-bottom:clamp(26px,5.25svh,64px)
}
.vip.has-sky .pass[data-finish] .identity{max-width:86%}

@container membership (max-width:650px) {
 .vip.has-sky .pass { padding-bottom: max(26px,4.5svh); }
}
@media (max-height:540px) and (orientation:landscape) {
 .vip.has-sky .pass { padding-block:65px 14px; }
}
.has-sky .choice {
  background: #090c15;
  min-height: clamp(133px,13.8cqw,171px);
  border-radius: 10px;
  padding-top: 57px;
}
.has-sky .choice::after { display: none; }
.has-sky .choice .badge-art { mask-image: linear-gradient(185deg,black 0% 26%,#0007 48%,transparent 82%); }
.has-sky .choice :is(.level-label,.tier-name,.tier-amount) { text-shadow: 0 1px 5px #07091c; }
.has-sky .choice .here { font-size: 0; background: var(--choice); width: 7px; height: 7px; padding: 0; inset: auto 12px 15px auto; }
@media (max-width:767px) {
 .has-sky .choice { min-height: 117px; }
}
@media (max-width:364px) {
 .has-sky .choice .here { bottom: 83%; right: 5px; }
}
/* Keep only the opening line of the ledger in the first viewport. */
.sky-summary {
 position:relative;display:grid;grid-template-columns:1fr 42px 1fr;align-items:center;
 width:min(100%,1440px);margin-inline:auto;min-height:var(--peek);padding-inline:var(--gutter);
 color:inherit;font-variant-numeric:tabular-nums;
 background:radial-gradient(ellipse 65% 185% at 50% 0%,color-mix(in srgb,var(--tone) 7%,transparent),transparent);
}
.sky-summary::before {
 content:'';position:absolute;inset:0 0 auto;height:1px;
 background:linear-gradient(90deg,transparent,color-mix(in srgb,var(--tone) 28%,transparent) 26%,var(--vip-ink) 50%,color-mix(in srgb,var(--tone) 28%,transparent) 74%,transparent);opacity:.48
}
.sky-summary > span{display:flex;align-items:center;justify-content:center;gap:clamp(12px,1.4cqw,22px);min-width:0}
.sky-summary > span > span{font-size:clamp(13px,1.1cqw,15px);color:inherit;opacity:.67}
.sky-summary strong{max-width:100%;overflow-wrap:anywhere;font-weight:500;letter-spacing:-.025em;font-size:clamp(19px,1.7cqw,24px);line-height:1.14;opacity:.93}
.sky-summary > svg {grid-area:1/2;justify-self:center;width:22px;height:22px;color:var(--vip-ink);opacity:.82}
.sky-summary:hover > svg,.sky-summary:focus-visible > svg{opacity:1}
.sky-summary:focus-visible,.has-sky .account:focus-visible {outline:2px solid var(--vip-ink);outline-offset:-3px}
.has-sky .account:focus:not(:focus-visible){outline:none}
@container membership (max-width:740px){
 .vip.has-sky .showcase{--peek:clamp(62px,8.1svh,74px)}
 .sky-summary{grid-template-columns:1fr 28px 1fr;padding-inline:10px}
 .sky-summary > span{flex-direction:column;gap:3px}
 .sky-summary > span > span{font-size:12px;line-height:1.4}
 .sky-summary strong{font-size:clamp(17px,4.7cqw,20px)}
 .sky-summary > svg{width:17px;height:17px}

}
/* Keep all fractional digits even when a reward spans the normal column. */
.vip .account[data-wrapped] .amount{font-size:clamp(16px,2cqw,26px)}
@container membership (max-width:1050px){
 .showcase:has([data-wrapped]) .sky-summary > span{flex-direction:column;gap:2px}
 .showcase:has([data-wrapped]) .sky-summary strong{font-size:clamp(12px,3.7cqw,17px)}
}
@container membership (max-width:740px){
 .vip .account[data-wrapped] .amount{grid-column:1/-1;font-size:clamp(17px,5cqw,26px)}
 .vip .account[data-wrapped] :is(.collect,.settled){grid-row:1}
}
@container membership (max-width:370px){
 .sky-summary > span > span{font-size:11px}
 :lang(en) .has-sky .wallet h2{font-size:12px;gap:4px}
 :lang(en) .has-sky .wallet > div{gap:2px}
}
@media(max-height:535px) and (orientation:landscape){
 .vip.has-sky .showcase{--peek:52px}
 .sky-summary > span > span{font-size:12px}
 .sky-summary strong{font-size:17px}
 .pass :deep(.sky-stage:not(.sky-expanded))::after {
  background:radial-gradient(ellipse 52% 68% at 0% 75%,#020410db,transparent),
    linear-gradient(0deg,#02030aea,transparent 50% 84%,#02041048)
 }
}
.sky-summary[data-instant]{margin-bottom:calc(-1 * var(--peek));z-index:2}
.sky-summary[data-instant][data-details]{visibility:hidden}
.sky-summary[data-instant]:not([data-details]) + .account:not(:has(:focus-visible)){opacity:0;pointer-events:none}
.sky-summary[data-instant]:has(+ .account :focus-visible){visibility:hidden}
/* Actual values travel from their first-screen positions to the ledger.
   The compact button keeps its layout and accessible name throughout. */
.has-sky .showcase{overflow:clip}
.credit-field {display:inline-block;max-width:100%;width:fit-content;transform-origin:left center}
.account strong .credit-field {font-weight:500;letter-spacing:-.025em;line-height:1.14}
:root:not(.dark) .console-page[data-vip]:not(.vip-top) .has-sky .identity {
  --title-ink: var(--vip-ink);
  color: #101725;
  text-shadow: 0 1px 5px white;
}
:root:not(.dark) .console-page[data-vip]:not(.vip-top) .pass :deep(.sky-stage:not(.sky-expanded))::after {
  background: radial-gradient(ellipse 66% 66% at 0 100%, #fff 4%, #ffffffeb 32%, transparent 74%),
    linear-gradient(0deg, #fff, transparent 23% 94%, #040a151c);
}
@container membership (max-width: 740px) {
  :root:not(.dark) .console-page[data-vip]:not(.vip-top) .pass :deep(.sky-stage:not(.sky-expanded))::after {
    background: radial-gradient(ellipse 115% 58% at 0 100%, #fff 5%, #fffffff0 44%, transparent 87%),
      linear-gradient(0deg, #fff, transparent 24% 94%, #040a151c);
  }
}
@media (max-height: 535px) and (orientation: landscape) {
  :root:not(.dark) .console-page[data-vip]:not(.vip-top) .pass :deep(.sky-stage:not(.sky-expanded))::after {
    background: radial-gradient(ellipse 59% 88% at 0 88%, white 3%, #fffffff2 42%, transparent 82%),
      linear-gradient(0deg, #fff, transparent 37% 94%, #040a151c);
  }
}
@container membership (min-width:741px) {
 .wallet h2 .credit-field{--lift:-10px}
 .wallet .amount{--lift:20px}
}
@keyframes settleAmount{
 0%{transform:var(--start);opacity:var(--strength,.93)}
 28%{translate:0 var(--lift,0px)}
 62%{translate:0 var(--align-y,0px)}
 100%{transform:none;pointer-events:auto}
}
@keyframes summaryOut{
 0%{opacity:1;visibility:visible}
 100%{opacity:0;visibility:hidden}
}
@keyframes ledgerRule{from{border-color:transparent}}
@keyframes balanceIn{
 from{opacity:0;visibility:hidden;translate:0 var(--entry-y,7px)}
 to{opacity:1;visibility:visible;translate:none}
}
@supports (animation-timeline:scroll(root block)) and (animation-range:0px 120px){
 @media(prefers-reduced-motion:no-preference){
  [data-effects=dynamic] .has-sky {
   --travel:110px;--reveal:39px;
  }
  [data-effects=dynamic] [data-aligned] .wallet {
    animation:ledgerRule linear both;
    animation-timeline:scroll(root block);animation-range:calc(var(--travel) - 38px) calc(var(--travel) + 9px);
  }
  @container membership (max-width:740px) {
   [data-effects=dynamic] [data-aligned] {
    --travel:max(178px,calc(var(--amount-depth) - 12px));--reveal:calc(var(--travel) - 70px)
   }
   [data-effects=dynamic] [data-aligned] .status .credit-field {--lift:-6px;--align-y:-6px;animation-range:23px 128px}
   [data-effects=dynamic] [data-aligned] .status strong .credit-field {--lift:8px;--align-y:17px;animation-range:54px 129px}
   [data-effects=dynamic] [data-aligned] .status strong span.pass-muted {animation-range:124px 151px}
   [data-effects=dynamic] [data-aligned] .wallet .credit-field {animation-timing-function:cubic-bezier(.23,.26,.61,.81)}
   [data-effects=dynamic] [data-aligned] .status .progress-line{animation-range:119px 156px}
   [data-effects=dynamic] [data-aligned] .status > :is(div:not(:first-child),p) {animation-range:calc(var(--travel) - 30px) calc(var(--travel) + 8px)}
   [data-effects=dynamic] [data-aligned] .wallet :is(h2 svg,div button) {animation-range:var(--travel) calc(var(--travel) + 27px)}
  }
  [data-effects=dynamic] .showcase:has([data-aligned]) .sky-summary>span>* {opacity:0}
  [data-effects=dynamic] .showcase:has([data-aligned]) .sky-summary {
    margin-bottom:calc(-1 * var(--peek));z-index:2;
    animation:summaryOut linear both;
    animation-timeline:scroll(root block);animation-range:0px 35px;
  }
  [data-effects=dynamic] [data-aligned] .credit-field {
    position:relative;z-index:1;pointer-events:none;
    animation:settleAmount cubic-bezier(.29,.09,.34,1) both;
    animation-timeline:scroll(root block);animation-range:0px var(--travel);
  }
  [data-effects=dynamic] [data-aligned] :is(.pass-muted,h2 span) {--strength:.69}
  [data-effects=dynamic] [data-aligned] :where(
    .progress-line,.status>div:not(:first-child),.status>p,.status strong .pass-muted,.wallet h2 svg,
    .wallet button,.wallet dl,.wallet p) {
    animation:balanceIn linear both;
    animation-timeline:scroll(root block);animation-range:var(--reveal) var(--travel);
  }
  [data-effects=dynamic] [data-aligned] .status strong .pass-muted {animation-range:99px 128px}
  [data-effects=dynamic] [data-aligned] .wallet :where(h2 svg,div button) {--entry-y:0px;animation-range:110px 139px}
 }
}
</style>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { apiClient } from '@/api/client'
import { useAuthStore } from '@/stores/auth'
import AppLayout from '@/components/layout/AppLayout.vue'
import '@/styles/user-console.css'
import saturn from '@/assets/ranking/saturn.webp'
import ice from '@/assets/ranking/ice.webp'
import dusk from '@/assets/ranking/dusk.webp'
import Icon from '@/components/icons/Icon.vue'

interface Entry {
  rank: number
  name: string
  tokens: number
}
interface Ranking {
  start: string
  end: string
  updated_at: string
  top: Entry[]
  me: Entry | null
  gap: number
  ahead_percent?: number
}
const { t, locale } = useI18n()
const auth = useAuthStore()
const periods = ['day', 'week'] as const
const period = ref<(typeof periods)[number]>('day')
const board = ref<Ranking>()
const error = ref(false)
const search = ref('')
let request: AbortController | undefined
let timer: ReturnType<typeof setTimeout>
async function load() {
  clearTimeout(timer)
  request?.abort()
  request = new AbortController()
  const { signal } = request
  error.value = false
  try {
    const { data } = await apiClient.get<Ranking>('/usage/token-ranking', {
      params: { period: period.value },
      signal
    })
    if (signal.aborted) return
    board.value = data
    const next = Math.min(Date.parse(data.updated_at) + 300000, Date.parse(data.end))
    timer = setTimeout(load, Math.max(10000, Math.min(300000, next - Date.now() + 1000)))
  } catch {
    if (!signal.aborted) error.value = true
  }
}
watch(
  [period, () => auth.user?.id],
  () => {
    board.value = undefined
    search.value = ''
    if (auth.user) void load()
    else {
      clearTimeout(timer)
      request?.abort()
    }
  },
  { immediate: true }
)
onBeforeUnmount(() => {
  clearTimeout(timer)
  request?.abort()
})

function date(value: string, end = false) {
  return new Date(Date.parse(value) - Number(end)).toLocaleDateString(locale.value, {
    timeZone: 'Asia/Shanghai',
    year: end ? undefined : 'numeric',
    month: 'short',
    day: 'numeric'
  })
}
const exact = ref(false)
const formatter = computed(() => new Intl.NumberFormat(locale.value))
const units = computed(() => locale.value.startsWith('zh')
  ? [[1e12, '万亿'], [1e8, '亿'], [1e4, '万']] as const
  : [[1e9, 'B'], [1e6, 'M']] as const
)
function amount(n: number) {
  const unit = units.value.find(([scale]) => n >= scale)
  if (exact.value || !unit) return formatter.value.format(n)
  const [scale, suffix] = unit
  // Truncate before formatting so a total just below a threshold never rounds up to it.
  const value = Math.floor(n / (scale / 100)) / 100
  return formatter.value.format(value) + ' ' + suffix
}

const planets = [saturn, ice, dusk]
const titles = ['rank.champion', 'rank.second', 'rank.third']
const honor = computed(() => {
  const rank = board.value?.me?.rank
  if (!rank || rank > 50) return ''
  const key = titles[rank - 1] ?? (rank <= 10 ? 'rank.topTen' : 'rank.topFifty')
  return t(period.value === 'day' ? 'rank.today' : 'rank.thisWeek', { honor: t(key) })
})

const rows = computed(() => {
  const data = board.value
  if (!data) return []
  const q = search.value.toLowerCase().trim()
  if (!q) return data.top.slice(3)
  if (q === '我' || q === 'me' || q === auth.user?.email?.toLowerCase()) return data.me ? [data.me] : []
  if (q.includes('@')) return []
  return data.top.filter(
    (item) => item.name.toLowerCase().includes(q) || '#' + item.rank === q || String(item.rank) === q
  )
})
</script>

<template>
  <AppLayout class="user-console-page">
    <div class="user-console board">
      <div class="starfield" aria-hidden="true"></div>
      <div class="sky">
        <header>
          <div>
            <h1>{{ t('rank.title') }}</h1>
            <p v-if="board" class="dates">
              {{ date(board.start) }}<template v-if="period === 'week'"> – {{ date(board.end, true) }}</template>
            </p>
          </div>
          <div class="period">
            <button v-for="p in periods" :key="p" :aria-pressed="period === p" @click="period = p">
              {{ t('rank.' + p) }}
            </button>
          </div>
        </header>
        <div v-if="error" role="alert" class="p-6 text-center">
          {{ t('rank.error') }} <button class="underline" @click="load">{{ t('common.tryAgain') }}</button>
        </div>
        <p v-else-if="!board" role="status" class="p-10 text-center">{{ t('common.loading') }}</p>
        <section v-if="board?.top.length" class="stage" :aria-label="t('rank.podium')">
          <svg class="orbits" viewBox="0 0 1000 230" preserveAspectRatio="none" fill="none" aria-hidden="true">
            <ellipse cx="500" cy="286" rx="624" ry="198" />
            <ellipse cx="500" cy="286" rx="715" ry="230" stroke-dasharray="2 7" />
            <circle v-for="x in [247, 753]" :key="x" :cx="x" cy="105" r="2.5" fill="#c9d7ff" />
          </svg>
          <article v-for="entry in board.top.slice(0, 3)" :key="entry.rank" :data-rank="entry.rank">
            <img class="planet" :src="planets[entry.rank - 1]" alt="" />
            <div class="winner">
              <span class="index">#{{ entry.rank }}</span>
              <h2 class="truncate" :title="entry.name">{{ entry.name }}</h2>
              <small v-if="entry.rank === board.me?.rank">{{ t('rank.me') }}</small>
            </div>
            <div class="reading" :title="formatter.format(entry.tokens)">
              <strong class="total">{{ amount(entry.tokens) }}</strong><span> Token</span>
            </div>
          </article>
        </section>

        <section v-if="board" class="standing" :aria-label="t('rank.mine')">
          <div class="performance">
            <div v-if="board.me" class="position">
              <span class="sr-only">{{ t('rank.mine') }}</span><span>#</span>{{ board.me.rank }}
            </div>
            <div class="result">
              <h2>
                <span class="truncate">{{ board.me?.name || t('rank.none') }}</span>
                <b v-if="honor">{{ honor }}</b>
              </h2>
              <p v-if="board.ahead_percent">{{ t('rank.ahead', { percent: formatter.format(board.ahead_percent) }) }}</p>
              <p v-else-if="board.me">{{ t('rank.mine') }}</p>
            </div>
          </div>
          <div class="personal">
            <span>{{ t('rank.usage') }}</span>
            <strong :title="formatter.format(board.me?.tokens ?? 0)">{{ amount(board.me?.tokens ?? 0) }}</strong>
          </div>
          <div v-if="board.me" class="gap">
            <template v-if="board.gap > 0">
              {{ t('rank.gap') }} <b :title="formatter.format(board.gap)">{{ amount(board.gap) }}</b> Token
              <div class="track" aria-hidden="true">
                <i :style="{ width: (100 * board.me.tokens) / (board.me.tokens + board.gap) + '%' }" />
              </div>
            </template>
            <template v-else>{{ t(board.me.rank === 1 ? 'rank.first' : 'rank.tie') }}</template>
          </div>
        </section>
      </div>
      <template v-if="board">
        <div class="meta">
          <details class="rules">
            <summary>{{ t('rank.how') }}</summary>
            <p>{{ t('rank.rule') }} {{ t('rank.comparison') }}</p>
            <p>{{ t('rank.units') }}</p>
            <p>{{ t('rank.privacy') }}</p>
          </details>
          <div class="settings">
            <span>
              {{ t(period === 'day' ? 'rank.daily' : 'rank.weekly') }} · {{ t('rank.updated') }}
              {{ new Date(board.updated_at).toLocaleTimeString(locale, { timeZone: 'Asia/Shanghai', hour12: false }) }}
            </span>
            <label class="exact"><input v-model="exact" type="checkbox" />{{ t('rank.exact') }}</label>
          </div>
        </div>

        <section class="list">
          <div class="toolbar">
            <h2>
              <svg class="orbit-icon" viewBox="0 0 28 28" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true">
                <circle cx="14" cy="14" r="8.5" />
                <ellipse cx="14" cy="14" rx="14" ry="3.5" transform="rotate(-32 14 14)" />
                <circle cx="21" cy="5" r="1.5" fill="currentColor" stroke="none" />
              </svg>
              {{ t('rank.seats') }} <span v-if="!search.trim()" class="signal-count">Top 50</span>
            </h2>
            <label class="search">
              <Icon name="search" size="sm" />
              <input
                v-model="search"
                type="search"
                :placeholder="t('rank.search')"
                :aria-label="t('rank.search')"
              />
            </label>
          </div>
          <div v-if="rows.length" class="line labels">
            <span>{{ t('rank.place') }}</span>
            <span>{{ t('rank.user') }}</span>
            <span>{{ t('rank.total') }}</span>
          </div>
          <ol>
            <li v-for="row in rows" :key="row.rank" class="line" :class="{ mine: board.me?.rank === row.rank }">
              <span class="place" :class="{ elite: row.rank <= 10 }">#{{ row.rank }}</span>
              <div class="identity">
                <span class="avatar" aria-hidden="true" :style="{ '--hue': ((row.rank * 37) % 140 - 125) + 'deg' }" />
                <span class="truncate" :title="row.name">{{ row.name }}</span>
                <small v-if="board.me?.rank === row.rank">{{ t('rank.me') }}</small>
              </div>
              <div v-if="board.top.length" class="track" aria-hidden="true">
                <i :style="{ width: (100 * row.tokens) / board.top[0].tokens + '%' }" />
              </div>
              <b class="total" :title="formatter.format(row.tokens)">{{ amount(row.tokens) }}</b>
            </li>
          </ol>
          <p v-if="!rows.length && (search.trim() || !board.top.length)" class="p-6 text-center text-sm">
            {{ t(search.trim() ? 'rank.noMatch' : 'rank.empty') }}
          </p>
        </section>
      </template>
    </div>
  </AppLayout>
</template>

<style scoped>
.board {
  container-type: inline-size;
  font-variant-numeric: tabular-nums;
  --ink: #243254;
  --subtle: #536383;
  --accent: #5459c6;
  --edge: #8495c638;
  --surface: #ffffffc9;
  --blue: #addcff54;
  --violet: #ccbaff54;
  --gutter: clamp(14px, 4.5%, 72px);
  overflow: hidden;
  color: var(--ink);
  padding-bottom: var(--gutter);
}
.dark .board {
  --ink: #eff2ff;
  --subtle: #b1bed8;
  --accent: #b0b6ff;
  --edge: #b0bffe2b;
  --surface: #1c212ce0;
  --blue: #456db03b;
  --violet: #8150ca35;
}
/* Fade only the artwork into the current console skin, keeping text at full contrast. */
.board::before { content: none; }
.starfield {
  position: absolute;
  inset: 0;
  z-index: -1;
  pointer-events: none;
  background:
    radial-gradient(ellipse 55% 285px at 20% 135px, var(--blue), transparent),
    radial-gradient(ellipse 55% 285px at 80% 135px, var(--violet), transparent),
    linear-gradient(90deg, var(--blue) -75%, transparent 28% 72%, var(--violet) 175%);
  mask-image:
    linear-gradient(90deg, transparent, #000 6% 94%, transparent),
    linear-gradient(transparent, #000 112px, #000 calc(100% - 96px), transparent);
  mask-composite: intersect;
}
.starfield::before, .starfield::after {
  content: '';
  position: absolute;
  z-index: -1;
  inset: 0 auto 0 0;
  width: min(240px, 35%);
  background: url('@/assets/ranking/sky-lines.svg') left top / 240px 680px repeat-y;
  mask-image: linear-gradient(90deg, #000, #0009 33%, transparent);
  pointer-events: none;
  opacity: .58;
}
.starfield::after {
  inset: 0 0 0 auto;
  transform: scaleX(-1);
  background-position-y: -175px;
}
header, .period, label, .toolbar, .toolbar h2, .identity, .performance, .result h2, .winner, .settings, .meta {
  display: flex;
  align-items: center;
  gap: 8px;
}
.sky {
  position: relative;
}
.dark .sky::before {
  content: '';
  position: absolute;
  inset: 0;
  z-index: -1;
  background: url('@/assets/ranking/nebula.webp') center / cover;
  mask-image: radial-gradient(ellipse 57% 46% at 50% 43%, #000 25%, transparent);
  opacity: .14;
}
header {
  position: relative;
  z-index: 1;
  justify-content: space-between;
  padding: 20px var(--gutter) 0;
}
h1 {
  font-size: 21px;
  font-weight: 600;
  letter-spacing: -.03em;
}
.dates {
  color: var(--subtle);
  font-size: 12px;
  margin-top: 3px;
}
.period {
  padding: 4px;
  gap: 0;
  border: 1px solid var(--edge);
  background: var(--surface);
  border-radius: 24px;
}
.period button {
  padding: 6px 18px;
  border-radius: inherit;
  color: var(--subtle);
  font-weight: 500;
  font-size: 13px;
}
.period [aria-pressed='true'] { color: white; background: #5459bd; }
.period button:focus-visible, .exact input:focus-visible {
  outline: 2px solid #77c9fc;
  outline-offset: 2px;
}
.stage {
  position: relative;
  isolation: isolate;
  display: flex;
  align-items: flex-end;
  justify-content: center;
  max-width: 1140px;
  margin: -36px auto 0;
  padding: 0 8% 22px;
}
.orbits {
  position: absolute;
  z-index: -1;
  width: 100%;
  inset: 0;
  height: 83%;
  mask-image: linear-gradient(90deg, transparent, #000 14% 86%, transparent);
  stroke: #8697dc72;
  stroke-width: .8;
}
article {
  --glow: #278abc;
  display: flex;
  flex-direction: column;
  align-items: center;
  width: 33.333%;
  min-width: 0;
  text-align: center;
}
article[data-rank='2'] { order: -1; }
article[data-rank='1'] {
  --glow: #7660e2;
  padding-bottom: 18px;
}
article[data-rank='3'] { --glow: #c95791; }
.planet {
  width: min(76%, 145px);
  filter: saturate(.72) drop-shadow(0 5px 11px color-mix(in srgb, var(--glow) 26%, transparent));
  aspect-ratio: 690 / 405;
  max-width: none;
}
article:first-of-type .planet { width: min(108%, 215px); }
.winner {
  justify-content: center;
  max-width: 98%;
  font-size: clamp(15px, 1.9cqw, 18px);
  font-weight: 600;
  margin: 0 0 4px;
}
.winner small, .result b {
  background: #b0c2ff1f;
  color: var(--accent);
  font-size: 11px;
  font-weight: 500;
  padding: 2px 7px;
  border-radius: 6px;
  white-space: nowrap;
}
.index {
  font-size: .88em;
  color: color-mix(in srgb, var(--glow) 48%, var(--ink));
  font-weight: 500;
}
.reading {
  font-size: clamp(14px, 1.5cqw, 16px);
  color: color-mix(in srgb, var(--glow) 48%, var(--ink));
  font-weight: 500;
  overflow-wrap: anywhere;
  max-width: 100%;
}
.reading .total { font-weight: inherit; }
.reading span { font-size: .75em; opacity: .82; }
.standing {
  display: grid;
  grid-template-columns: minmax(0, 1.35fr) minmax(0, 1fr) minmax(0, 1fr);
  align-items: center;
  border: 1px solid var(--edge);
  border-radius: 14px;
  margin-inline: var(--gutter);
  gap: 22px;
  padding: 16px 2.7%;
  background: linear-gradient(110deg, #9ba4f922, transparent 43%), var(--surface);
}
.performance { gap: 20px; }
.position {
  display: flex;
  align-items: baseline;
  color: var(--accent);
  font-size: 32px;
  font-weight: 600;
  letter-spacing: -.045em;
  flex: none;
}
.position span:not(.sr-only) { font-size: .68em; margin-right: 3px; color: var(--accent); }
.result { min-width: 0; }
.result h2 { font-weight: 600; font-size: 16px; }
.result p, .personal span, .gap {
  font-size: 13px;
  color: var(--subtle);
}
.result p { margin-top: 4px; }
.personal {
  border-left: 1px solid var(--edge);
  padding-left: 12%;
}
.personal strong { display: block; font-size: 20px; font-weight: 600; overflow-wrap: anywhere; }
.gap b { color: var(--ink); }
.gap .track { margin-top: 10px; background: var(--edge); }
.gap .track i { background: linear-gradient(90deg, #8474ea, #60bce4); }
.meta {
  justify-content: space-between;
  flex-wrap: wrap;
  padding: 14px var(--gutter);
  font-size: 12px;
  color: var(--subtle);
}
.rules summary { cursor: pointer; width: fit-content; }
.rules p { margin-top: 6px; }
.settings { gap: 18px; flex-wrap: wrap; margin-left: auto; }
.exact { color: var(--ink); cursor: pointer; }
.exact input {
  appearance: none;
  width: 30px;
  height: 17px;
  padding: 3px;
  border-radius: 12px;
  cursor: pointer;
  background: color-mix(in srgb, var(--subtle) 42%, transparent);
}
.exact input::before {
  content: '';
  display: block;
  width: 11px;
  height: 11px;
  background: white;
  border-radius: 50%;
}
.exact input:checked { background: var(--accent); }
.exact input:checked::before { transform: translateX(13px); }
.avatar {
  flex: none;
  width: 30px;
  height: 30px;
  border-radius: 50%;
  background: #080b1d url('@/assets/ranking/dusk.webp') center / auto 159%;
  filter: hue-rotate(var(--hue)) saturate(.82);
  box-shadow: inset 0 0 0 1px #30335c38;
}
.track {
  height: 4px;
  border-radius: 3px;
  background: #95a5ce30;
}
.track i {
  display: block;
  position: relative;
  height: 100%;
  border-radius: inherit;
  background: linear-gradient(90deg, #9086df9c, #61b2dbab);
}
.track i::after {
  content: '';
  position: absolute;
  top: 50%;
  right: 0;
  transform: translate(50%, -50%);
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #80b5e8;
  box-shadow: 0 0 0 3px #84aff723;
}
.mine .track i::after { background: var(--accent); }
.list {
  margin-inline: var(--gutter);
  background: var(--surface);
  border: 1px solid var(--edge);
  border-radius: 14px;
  overflow: hidden;
  container-type: inline-size;
}
.toolbar {
  justify-content: space-between;
  flex-wrap: wrap;
  background: radial-gradient(ellipse 56% 170% at 2% 0%, #9384e622, transparent), linear-gradient(98deg, transparent, #6bb8ff12);
  padding: 14px 22px;
  gap: 12px;
}
.orbit-icon { width: 23px; color: var(--accent); }
.toolbar .signal-count { border-color: var(--edge); color: var(--accent); background: #999be913; }
.toolbar h2 { font-weight: 600; font-size: 16px; }
.search {
  border: 1px solid color-mix(in srgb, var(--subtle) 42%, transparent);
  border-radius: 6px;
  color: var(--subtle);
  padding: 8px 12px;
  font-size: 13px;
  width: min(100%, 312px);
}
.search:focus-within { outline: 2px solid var(--accent); }
.search input {
  min-width: 0;
  flex: 1;
  color: var(--ink);
  background: transparent;
  outline: none;
}
.search input::placeholder { color: var(--subtle); }
.line {
  display: grid;
  grid-template-columns: 56px minmax(0, 1fr) 30% minmax(112px, auto);
  align-items: center;
  gap: 20px;
  border-top: 1px solid var(--edge);
  padding: 13px 22px;
  font-size: 14px;
}
.labels {
  background: #8ca6e10e;
  color: var(--subtle);
  font-size: 12px;
}
.line > :first-child { justify-self: center; }
.line > :last-child { grid-column: -2; justify-self: end; }
li:hover { background: #8ca6e116; }
.identity { min-width: 0; font-weight: 500; gap: 12px; }
.place { color: var(--subtle); font-size: 13px; }
.total { font-weight: 600; }
.mine, .mine:hover {
  background: linear-gradient(105deg, #8989f229, #7bcfff13 62%, #9481ff1c);
  box-shadow: inset 3px 0 var(--accent);
  color: var(--accent);
}
.place.elite { color: var(--ink); font-weight: 600; }
.mine i { background: linear-gradient(90deg, #6f61e3, var(--accent)); }
.mine .place { color: inherit; }
.mine small { font-size: 12px; flex: none; }
@container (max-width: 620px) {
  .line { grid-template-columns: 32px minmax(0, 1fr) auto; gap: 8px; padding: 12px 10px; font-size: 13px; }
  .line .track { display: none; }
  .labels { font-size: 12px; }
  .identity { gap: 6px; }
  .toolbar { padding: 13px; }
  .search { width: 100%; }
}
@container (max-width: 400px) {
  .avatar { width: 22px; height: 22px; }
  .search { padding-inline: 8px; font-size: 12px; }
}
@container (max-width: 286px) {
  .avatar { display: none; }
}

@container (max-width: 780px) {
  .stage { padding-inline: 2%; margin-top: -8px; }
  .standing { grid-template-columns: minmax(0, 1fr) auto; gap: 12px; padding: 16px; }
  .performance { gap: 12px; }
  .personal { text-align: right; border: 0; padding: 0; }
  .gap { grid-column: 1 / -1; }
  .gap .track { margin-top: 6px; }
}
@container (max-width: 560px) {
  header { padding: 16px 14px 0; }
  h1 { font-size: 18px; }
  .dates { font-size: 10px; }
  .period button { padding: 5px 11px; font-size: 12px; }
  .stage { padding: 8px 1% 16px; }
  .planet { width: 88%; }
  article:first-of-type .planet { width: 116%; }
  article[data-rank='1'] { padding-bottom: 17px; }
  .winner { font-size: 14px; gap: 4px; }
  .winner small { padding: 0 2px; }
  .reading { font-size: clamp(11px, 3.2cqw, 14px); }
  .reading span { display: none; }
  .standing { padding: 12px; gap: 9px; }
  .result h2 { font-size: 15px; flex-wrap: wrap; }
  .position { font-size: 30px; }
  .performance { grid-column: 1 / -1; }
  .personal { display: flex; flex-wrap: wrap; gap: 6px; align-items: baseline; text-align: left; grid-column: 1 / -1; }
  .personal strong { font-size: 16px; }
  .gap, .result p, .personal span, .meta { font-size: 12px; }
  .settings { display: contents; }
  .settings > span { order: 1; width: 100%; font-size: 11px; }
}
@container (max-width: 340px) {
  .period button { padding-inline: 8px; }
}
</style>

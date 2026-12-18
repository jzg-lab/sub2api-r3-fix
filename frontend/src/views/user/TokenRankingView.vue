<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { apiClient } from '@/api/client'
import { useAuthStore } from '@/stores/auth'
import AppLayout from '@/components/layout/AppLayout.vue'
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
function amount(n: number) {
  const zh = locale.value.startsWith('zh')
  const unit = zh ? (n >= 1e8 ? 1e8 : 1e6) : n >= 1e9 ? 1e9 : 1e6
  if (n < unit) return n.toLocaleString(locale.value)
  return (
    (n / unit).toLocaleString(locale.value, { maximumSignificantDigits: 3 }) +
    (zh ? (unit === 1e8 ? ' 亿' : ' 兆') : unit === 1e9 ? ' B' : ' M')
  )
}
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
  <AppLayout>
    <div class="board">
      <header>
        <div class="flex flex-wrap items-center gap-3 text-xs">
          <div class="period">
            <button v-for="p in periods" :key="p" :aria-pressed="period === p" @click="period = p">
              {{ t('rank.' + p) }}
            </button>
          </div>
          <span v-if="board"
            >{{ date(board.start)
            }}<template v-if="period === 'week'"> — {{ date(board.end, true) }}</template></span
          >
          <span>{{ t(period === 'day' ? 'rank.daily' : 'rank.weekly') }}</span>
        </div>
        <h1>
          <em>{{ t(period === 'day' ? 'rank.today' : 'rank.thisWeek') }}</em> {{ t('rank.title') }}
        </h1>
        <details>
          <summary>{{ t('rank.how') }}</summary>
          <p>{{ t('rank.rule') }}</p>
        </details>
        <div class="cup" aria-hidden="true">
          <svg
            viewBox="0 0 64 64"
            fill="none"
            stroke="currentColor"
            stroke-width="3"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <path
              d="M16 9h32c0 19-6 32-16 32S16 28 16 9ZM16 14H6c0 11 5 18 15 19m27-19h10c0 11-5 18-15 19M32 41v10m-7 0h14m-19 6h24"
            />
          </svg>
        </div>
      </header>
      <div v-if="error" role="alert" class="p-6 text-center">
        {{ t('rank.error') }} <button class="underline" @click="load">{{ t('common.tryAgain') }}</button>
      </div>
      <p v-else-if="!board" role="status" class="p-10 text-center">{{ t('common.loading') }}</p>
      <template v-if="board">
        <section class="standing" :aria-label="t('rank.mine')">
          <div>
            <small>{{ board.me?.name || t('rank.mine') }}</small
            ><strong>{{ board.me ? '#' + board.me.rank : t('rank.none') }}</strong>
          </div>
          <div>
            <small>{{ t('rank.usage') }}</small
            ><b :title="(board.me?.tokens ?? 0).toLocaleString()">{{ amount(board.me?.tokens ?? 0) }}</b>
          </div>
          <div v-if="board.me" class="rank-gap">
            <span v-if="board.me.rank > 1"
              >{{ t('rank.gap') }} <b :title="board.gap.toLocaleString()">{{ amount(board.gap) }}</b> Token</span
            >
            <span v-else>{{ t('rank.first') }}</span>
            <div><i :style="{ width: (100 * board.me.tokens) / (board.me.tokens + board.gap) + '%' }" /></div>
          </div>
        </section>
        <div v-if="board.top.length" class="podium">
          <article
            v-for="entry in board.top.slice(0, 3)"
            :key="entry.rank"
            :class="{ mine: entry.rank === board.me?.rank }"
          >
            <span class="place">{{ entry.rank }}</span>
            <span class="avatar">{{ Array.from(entry.name)[0]?.toUpperCase() }}</span>
            <b class="block truncate"
              >{{ entry.name }} <small v-if="entry.rank === board.me?.rank">{{ t('rank.me') }}</small></b
            >
            <span :title="entry.tokens.toLocaleString()">{{ amount(entry.tokens) }} <small>Token</small></span>
          </article>
        </div>
        <section class="list">
          <div class="flex flex-wrap items-center justify-between gap-3 p-5">
            <h2><small>TOP 50</small>{{ t('rank.seats') }}</h2>
            <label class="search"
              ><Icon name="search" size="sm" /><input
                v-model="search"
                type="search"
                :placeholder="t('rank.search')"
                :aria-label="t('rank.search')"
            /></label>
          </div>
          <div class="line labels">
            <span>{{ t('rank.place') }}</span
            ><span>{{ t('rank.user') }}</span
            ><span>{{ t('rank.total') }}</span>
          </div>
          <ol>
            <li v-for="row in rows" :key="row.rank" class="line" :class="{ mine: board.me?.rank === row.rank }">
              <span>#{{ row.rank }}</span>
              <div class="flex min-w-0 items-center gap-2">
                <span class="avatar">{{ Array.from(row.name)[0]?.toUpperCase() }}</span
                ><b class="truncate">{{ row.name }}</b>
                <em v-if="board.me?.rank === row.rank">{{ t('rank.me') }}</em>
              </div>
              <b :title="row.tokens.toLocaleString()">{{ amount(row.tokens) }} <small>Token</small></b>
            </li>
          </ol>
          <p v-if="!rows.length" class="p-6 text-center text-sm">
            {{ t(search.trim() ? 'rank.noMatch' : 'rank.empty') }}
          </p>
        </section>
        <footer>
          {{ t('rank.privacy') }} · {{ t('rank.updated') }}
          {{ new Date(board.updated_at).toLocaleString(locale, { timeZone: 'Asia/Shanghai' }) }}
        </footer>
      </template>
    </div>
  </AppLayout>
</template>

<style scoped>
.board {
  --edge: #dce6e5;
  --muted: #56706f;
  --accent: #087b74;
  --gold: #935d0f;
  --glow: #ecb44e;
  --panel: #ffffffd9;
  --gutter: clamp(12px, 4%, 42px);
  max-width: 1020px;
  margin: auto;
  border-radius: 26px;
  border: 1px solid var(--edge);
  overflow: hidden;
  font-variant-numeric: tabular-nums;
  color: #172d34;
  background: radial-gradient(ellipse 75% 540px at 100% 0, #e6e9ff, transparent), #f5f9f9;
}
.dark .board {
  --edge: #ffffff1e;
  --muted: #a1b5b7;
  --accent: #6bedd6;
  --gold: #efc36e;
  --panel: #ffffff06;
  color: #eef7f8;
  background: radial-gradient(ellipse 80% 610px at 100% 0, #27274a, transparent), #101519;
}
header {
  position: relative;
  isolation: isolate;
  overflow: hidden;
  padding: 36px var(--gutter) 62px;
  background:
    linear-gradient(115deg, #32998715, #0000),
    linear-gradient(#84a9a310 1px, transparent 1px) 0 0/38px 38px,
    linear-gradient(90deg, #84a9a310 1px, transparent 1px) 0 0/38px 38px;
}
.period {
  display: flex;
  padding: 3px;
  border-radius: 10px;
  background: #848c9320;
  border: 1px solid var(--edge);
}
.period button {
  padding: 5px 11px;
  font-weight: 600;
  border-radius: 7px;
}
.period [aria-pressed='true'] {
  background: linear-gradient(110deg, #edb24f, #f9da93);
  color: #3a2606;
}
h1 {
  font-weight: 800;
  font-size: clamp(30px, 5vw, 58px);
  letter-spacing: -0.055em;
  line-height: 1.2;
  margin: 16px 0;
}
em {
  font-style: normal;
  color: var(--gold);
}
.cup {
  position: absolute;
  z-index: -1;
  right: 7%;
  top: 23%;
  width: 12%;
  padding: 3%;
  border-radius: 28%;
  border: 1px solid #d4a64770;
  color: var(--gold);
  transform: rotate(5deg);
  background: linear-gradient(145deg, #dfb54921, transparent);
  box-shadow:
    0 0 0 70px #9097920a,
    0 0 0 130px #9097920a;
}
summary {
  cursor: pointer;
  color: var(--accent);
  font-size: 13px;
  width: fit-content;
}
details p {
  max-width: 70%;
  font-size: 13px;
  padding-top: 10px;
}
.standing,
.podium,
.list,
footer {
  margin-inline: var(--gutter);
}
.standing {
  position: relative;
  margin-top: -32px;
  display: flex;
  align-items: center;
  gap: 20px;
  flex-wrap: wrap;
  padding: 16px 22px;
  border-radius: 19px;
  background: linear-gradient(110deg, #118c7826, transparent), var(--panel);
  border: 1px solid #28af9670;
}
.standing > div:first-child {
  max-width: 45%;
  padding-right: 20px;
  border-right: 1px solid var(--edge);
}
.standing small {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.standing strong {
  font-size: 26px;
  color: var(--accent);
}
.standing b {
  font-size: 20px;
}
.rank-gap {
  margin-left: auto;
  text-align: right;
  width: 36%;
  font-size: 13px;
}
.rank-gap b,
.mine em,
h2 small {
  color: var(--accent);
}
.rank-gap div {
  height: 6px;
  background: #90999a30;
  margin-top: 9px;
  border-radius: 9px;
}
.rank-gap i {
  display: block;
  height: 100%;
  background: linear-gradient(90deg, #20bfaa, #78e6c7, #f5db8c);
  border-radius: 9px;
}
.podium {
  display: flex;
  justify-content: center;
  gap: 12px;
  align-items: flex-end;
  margin-block: 44px 24px;
}
article,
.list {
  background: var(--panel);
  border: 1px solid var(--edge);
  border-radius: 20px;
}
article {
  flex: 1;
  min-width: 0;
  max-width: 45%;
  text-align: center;
  padding: 30px 10px 19px;
  position: relative;
}
article:first-child {
  background: radial-gradient(ellipse at top, #e9b24a38, transparent), var(--panel);
  border-color: #ce9a4180;
  padding-top: 48px;
}
article:nth-child(2) {
  order: -1;
}
.place {
  position: absolute;
  left: 50%;
  top: 0;
  transform: translate(-50%, -50%);
  width: 34px;
  line-height: 34px;
  border-radius: 50%;
  background: var(--glow);
  color: #372100;
  font-weight: 800;
}
article:nth-child(2) .place {
  background: #bdcbd8;
  color: #23394d;
}
article:nth-child(3) .place {
  background: #c57747;
  color: white;
}
.avatar {
  display: grid;
  place-items: center;
  background: #27a79416;
  border: 1px solid #27a79460;
  color: var(--accent);
  width: 34px;
  height: 34px;
  flex: none;
  border-radius: 30%;
  font-weight: 700;
}
article .avatar {
  width: 54px;
  height: 54px;
  margin: 0 auto 10px;
  font-size: 20px;
}
article:first-child .avatar {
  color: var(--gold);
  border-color: #dfae5877;
  background: #dfae581c;
}
article b {
  font-size: 14px;
  margin-bottom: 6px;
}
.list {
  overflow: hidden;
  margin-top: 26px;
}
h2 {
  font-weight: 700;
  font-size: 18px;
}
h2 small {
  display: block;
  letter-spacing: 0.2em;
  font-size: 10px;
}
.search {
  display: flex;
  align-items: center;
  gap: 8px;
  border: 1px solid var(--edge);
  padding: 9px 12px;
  border-radius: 12px;
  font-size: 13px;
  width: min(100%, 330px);
}
.search:focus-within {
  border-color: var(--accent);
}
input {
  background: transparent;
  min-width: 0;
  flex: 1;
  outline: none;
}
.line {
  display: grid;
  grid-template-columns: 64px minmax(0, 1fr) auto;
  align-items: center;
  gap: 8px;
  padding: 14px 20px;
  border-top: 1px solid var(--edge);
  font-size: 14px;
}
.labels,
small,
footer,
.line > span {
  font-size: 12px;
  color: var(--muted);
}
.labels {
  background: #84928c0b;
}
.mine {
  background-color: #29b79b14;
  color: var(--accent);
}
footer {
  padding: 22px 0;
  line-height: 1.8;
}
@media (max-width: 700px) {
  header {
    padding-top: 22px;
  }
  .cup {
    top: 42%;
    width: 17%;
  }
  .rank-gap {
    width: 100%;
  }
  .standing {
    gap: 9px;
    padding: 13px;
  }
  .podium {
    gap: 6px;
  }
  .line {
    grid-template-columns: 35px minmax(0, 1fr) auto;
    padding: 12px 9px;
    font-size: 12px;
  }
  article {
    padding-inline: 3px;
    border-radius: 14px;
    font-size: 13px;
  }
  article .avatar {
    width: 38px;
    height: 38px;
  }
  .line small,
  article span small {
    display: none;
  }
  .line .avatar {
    width: 26px;
    height: 26px;
  }
}
</style>

<template>
  <figure class="network" :aria-label="t('callRisk.flow')">
    <div class="flow" :class="{ single: !signal.inviter_id, fan: many }">
      <template v-if="signal.inviter_id || many">
        <div class="anchor">
          <span class="symbol"><Icon :name="many ? 'user' : 'gift'" size="md" /></span>
          <span>{{ t(many ? 'callRisk.account' : 'callRisk.inviter') }}</span>
          <RouterLink v-if="signal.inviter_id" class="anchor-name hover:underline"
            :to="{ path: '/admin/activities', query: { campaign: signal.campaign_id, user_id: signal.inviter_id } }">
            #{{ signal.inviter_id }} ↗
          </RouterLink>
          <b v-else class="anchor-name">#{{ signal.evidence[0].user_id }}</b>
          <b v-if="signal.key_id" class="text-primary-700 dark:text-primary-300">Key #{{ signal.key_id }}</b>
        </div>
        <svg viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
          <path v-for="(row, i) of lanes" :key="i" :d="curve(i)" :class="{ fade: active && active !== row }"
            :stroke="laneColor(i)" fill="none" vector-effect="non-scaling-stroke" stroke-width="2" />
        </svg>
      </template>
      <div class="lanes">
        <button v-for="(row, i) in lanes" :key="row.user_id + row.source" type="button" class="lane"
          :class="{ fade: active && active !== row }" :style="{ '--lane': laneColor(i) }"
          :aria-label="t('callRisk.inspect', { name: many ? row.source : '#' + row.user_id, percent: share(row) })"
          @mouseenter="active = row" @mouseleave="active = undefined" @focus="active = row" @blur="active = undefined"
          @click="emit('inspect', row)">
          <span class="flex items-center justify-between gap-1">
            <i v-if="(signal.overlap || 0) & row.minutes" class="absolute -right-1 -top-1 h-2.5 w-2.5 rounded-full bg-rose-500 ring-2 ring-white dark:ring-dark-800" :title="t('callRisk.duplicate')" />
            <b class="truncate font-semibold">{{ many ? row.source : t('callRisk.user', { id: row.user_id }) }}</b>
            <b class="tabular-nums">{{ share(row) }}</b>
          </span>
          <span class="rail"><i :style="{ width: share(row) }" /></span>
        </button>
      </div>
      <template v-if="!many">
        <svg viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
          <path v-for="(row,i) in lanes" :key="i" :d="curve(i, true)" :class="{ fade: active && active !== row }"
            :stroke="laneColor(i)" fill="none" vector-effect="non-scaling-stroke" stroke-width="2" />
        </svg>
        <div class="anchor">
          <span class="symbol destination"><Icon name="globe" size="md" /></span>
          <span>{{ t('callRisk.commonOrigin') }}</span>
          <b class="anchor-name tag">{{ signal.evidence[0].source }}</b>
        </div>
      </template>
    </div>
    <figcaption class="flex flex-wrap justify-between gap-1">
      <span>{{ t(signal.key_id ? 'callRisk.keyRatio' : 'callRisk.ratioHint') }}</span>
      <span v-if="signal.count > lanes.length">{{ t('callRisk.graphLimit', { shown: lanes.length, total: signal.count }) }}</span>
      <span v-else>{{ t('callRisk.inspectHint') }}</span>
    </figcaption>
  </figure>
</template>

<script lang="ts">
const laneColors = ['#0dafa2', '#548afa', '#9373ee']
export const laneColor = (index: number) => laneColors[index % laneColors.length]
</script>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type { CallEvidence, CallSignal } from '@/api/admin/callRisk'

const props = defineProps<{ signal: CallSignal }>()
const emit = defineEmits<{ inspect: [row: CallEvidence] }>()
const { t } = useI18n()
const many = computed(() => props.signal.kind === 'many_sources')
const lanes = computed(() => props.signal.evidence.slice(0, 6))
const active = ref<CallEvidence>()
watch(() => props.signal, () => { active.value = undefined })
function share(row: CallEvidence) {
  return row.total_tokens ? String(Number((100 * row.tokens / row.total_tokens).toFixed(1))) + '%' : '0%'
}
function curve(index: number, reverse = false) {
  const y = 100 * (index + 0.5) / lanes.value.length
  const root = 50 + (y - 50) * 0.12
  const [a, b] = reverse ? [y, root] : [root, y]
  return `M0 ${a} C45 ${a} 55 ${b} 100 ${b}`
}
</script>

<style scoped>
.network {
  @apply rounded-xl border border-slate-200/80 bg-slate-50 p-4 text-slate-600 dark:border-dark-700 dark:bg-dark-900/60 dark:text-dark-200;
  background-image: radial-gradient(rgb(120 140 160 / 14%) .8px, transparent .9px);
  background-size: 15px 15px;
  container-type: inline-size;
}
.flow { display: grid; align-items: center; grid-template-columns: minmax(6.5rem, 1fr) 12% minmax(9rem, 1.65fr) 12% minmax(7.5rem, 1fr); }
.flow.single { grid-template-columns: minmax(0,1.3fr) 22% minmax(0,1fr); max-width: 39rem; margin-inline: auto; }
.flow.fan { grid-template-columns: minmax(0,1fr) 22% minmax(0,1.3fr); }
.flow > svg { width: 100%; height: 100%; align-self: stretch; min-height: 0; overflow: visible; }
.anchor {
  @apply flex min-w-0 flex-col items-center gap-1 rounded-xl border border-slate-200 bg-white px-2 py-3 text-center text-xs shadow-sm dark:border-dark-600 dark:bg-dark-800;
}
.symbol { @apply mb-1 grid h-8 w-8 place-items-center rounded-full bg-indigo-50 text-indigo-600 dark:bg-indigo-500/15 dark:text-indigo-300; }
.destination { @apply bg-teal-50 text-teal-700 dark:bg-teal-500/15 dark:text-teal-300; }
.anchor-name { @apply text-sm font-semibold text-slate-900 dark:text-dark-50; overflow-wrap: anywhere; }
.tag { @apply text-xs; }
.lanes { display: grid; grid-auto-rows: 3rem; align-items: center; }
.lane {
  @apply relative grid w-full min-w-0 gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-left text-xs text-slate-800 shadow-sm dark:border-dark-600 dark:bg-dark-800 dark:text-dark-50;
  border-left: 3px solid var(--lane);
}
.lane:hover, .lane:focus-visible { outline: 2px solid var(--lane); outline-offset: 1px; }
.rail { @apply overflow-hidden rounded-full bg-slate-100 dark:bg-dark-600; height: 4px; }
.rail i { display: block; height: 100%; border-radius: inherit; background: var(--lane); }
.fade { opacity: .48; }
figcaption { @apply mt-3 text-xs leading-5 text-slate-500 dark:text-dark-300; }
@container (max-width: 470px) {
  .flow:not(.single) { grid-template-columns: minmax(0, .8fr) 6% minmax(0, 1.3fr) 6% minmax(0, .94fr); }
  .flow.single { grid-template-columns: minmax(0, 1.3fr) 10% minmax(0, 1fr); }
  .flow.fan { grid-template-columns: minmax(0, 1fr) 10% minmax(0, 1.35fr); }
  .anchor { padding: .5rem .18rem; font-size: .6875rem; }
  .tag { font-size: .625rem; }
  .lane { padding: .45rem .3rem; font-size: .6875rem; }
  .lane span:first-child { flex-wrap: wrap; }
  .lanes { grid-auto-rows: 4.25rem; }
}
</style>

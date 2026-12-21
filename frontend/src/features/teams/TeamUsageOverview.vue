<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { TeamUsage, Workspace } from '@/api/teams'
import Icon from '@/components/icons/Icon.vue'
import { formatDateTime } from '@/utils/format'
import { money } from './common'
import TeamIllustration from './TeamIllustration.vue'

const props = defineProps<{ team: Workspace; data: TeamUsage }>()
defineEmits<{ usage: [] }>()
const { t } = useI18n()
const people = computed(() => new Map(props.team.members.map((m) => [m.user_id, m.username])))
const colors = ['#4375ed', '#24b9a4', '#9173ec', '#ffa758', '#56bde9', '#94a3b8']
const highlight = ref(-1)
const slices = computed(() => {
  const rows = props.data.members.slice(0, 5).map((m) => ({
    name: people.value.get(m.user_id) || '#' + m.user_id,
    amount: m.actual_cost
  }))
  const remaining = props.data.members.slice(5)
  if (remaining.length)
    rows.push({ name: t('teams.others'), amount: remaining.reduce((v, r) => v + r.actual_cost, 0) })
  let offset = 0
  return rows.map((row, i) => {
    const ratio = props.data.actual_cost > 0 ? row.amount / props.data.actual_cost : 0
    const slice = { ...row, offset, ratio, color: colors[i] }
    offset += ratio
    return slice
  })
})
const selected = computed(() => slices.value[highlight.value])
</script>
<template>
  <section v-if="!data.total" class="team-panel welcome">
    <TeamIllustration />
    <div class="space-y-2">
      <h2 class="team-heading">{{ t('teams.noCalls') }}</h2>
      <p class="team-muted">{{ t('teams.callsHint') }}</p>
      <slot />
    </div>
  </section>
  <div v-else class="usage-summary">
    <section class="team-panel">
      <div class="team-line">
        <h2 class="team-heading">
          {{ t(team.my_role === 'member' ? 'teams.mySpend' : 'teams.distribution') }}
        </h2>
        <span class="team-muted">{{ t('teams.days30') }}</span>
      </div>
      <div v-if="team.my_role !== 'member'" class="distribution">
        <div class="spend-ring">
          <svg viewBox="0 0 120 120" aria-hidden="true" fill="none" stroke-width="12">
            <circle cx="60" cy="60" r="52" stroke="var(--signal-raised)" />
            <circle
              v-for="(s, i) in slices"
              :key="i"
              cx="60"
              cy="60"
              r="52"
              pathLength="1"
              :stroke="s.color"
              :stroke-dasharray="Math.max(0, s.ratio - (s.ratio === 1 ? 0 : 0.005)) + ' 1'"
              :stroke-dashoffset="-s.offset"
              :opacity="!selected || highlight === i ? 1 : 0.3"
              transform="rotate(-90 60 60)"
              @mouseenter="highlight = i"
              @mouseleave="highlight = -1"
            />
          </svg>
          <div>
            <span class="team-muted truncate">{{ selected?.name || t('teams.actual') }}</span>
            <strong :title="money(selected?.amount ?? data.actual_cost)">{{
              money(selected?.amount ?? data.actual_cost)
            }}</strong>
          </div>
        </div>
        <ul>
          <li v-for="(s, i) in slices" :key="i" @mouseenter="highlight = i" @mouseleave="highlight = -1">
            <i :style="{ background: s.color }" />
            <span class="truncate" :title="s.name">{{ s.name }}</span>
            <b>{{ money(s.amount) }}</b>
            <span class="team-muted">{{ (s.ratio * 100).toFixed(1) }}%</span>
          </li>
        </ul>
      </div>
      <div v-else class="my-total">{{ money(data.actual_cost) }}</div>
      <div class="activity-total">
        <span
          >{{ t('teams.requests') }} <strong>{{ data.total.toLocaleString() }}</strong></span
        >
        <span
          >{{ t('teams.tokens') }} <strong>{{ data.tokens.toLocaleString() }}</strong></span
        >
      </div>
    </section>
    <section class="team-panel">
      <div class="team-line">
        <h2 class="team-heading">{{ t('teams.recent') }}</h2>
        <button class="team-link" @click="$emit('usage')">
          {{ t('teams.viewUsage') }} <Icon name="chevronRight" size="xs" />
        </button>
      </div>
      <ul class="recent-list">
        <li v-for="row in data.items.slice(0, 4)" :key="row.id">
          <span class="call-icon"><Icon name="terminal" size="sm" /></span>
          <div class="min-w-0">
            <b class="block truncate" :title="row.model">{{ row.model }}</b>
            <p class="team-muted truncate">
              {{ people.get(row.user_id) || '#' + row.user_id }} · {{ row.key_name }}
            </p>
          </div>
          <div class="text-right">
            <b>{{ money(row.actual_cost) }}</b>
            <p class="team-muted">{{ formatDateTime(row.created_at) }}</p>
          </div>
        </li>
      </ul>
    </section>
  </div>
</template>
<style scoped>
.usage-summary {
  display: grid;
  grid-template-columns: minmax(0, 1.25fr) minmax(0, 1fr);
  gap: var(--team-gap);
}
.usage-summary section:first-child {
  display: flex;
  flex-direction: column;
}
.distribution {
  display: grid;
  grid-template-columns: minmax(130px, 40%) minmax(0, 1fr);
  align-items: center;
  gap: 6%;
  flex: 1;
  margin: 22px 0;
}
.distribution li,
.recent-list li {
  display: flex;
  align-items: center;
  gap: 10px;
}
.distribution li {
  padding: 7px 0;
  font-size: 13px;
}
.distribution i {
  width: 9px;
  height: 9px;
  flex: none;
  border-radius: 50%;
}
.distribution b {
  margin-left: auto;
  overflow-wrap: anywhere;
}
.distribution li span:last-child {
  min-width: 45px;
  text-align: right;
}
.spend-ring {
  position: relative;
  display: grid;
  place-items: center;
  max-width: 184px;
  width: 100%;
  margin: auto;
}
.spend-ring svg {
  width: 100%;
  aspect-ratio: 1;
}
.spend-ring div {
  position: absolute;
  text-align: center;
  display: grid;
  max-width: 65%;
  pointer-events: none;
}
.spend-ring strong {
  font-size: clamp(15px, 2cqw, 22px);
  letter-spacing: -0.03em;
  overflow-wrap: anywhere;
  line-height: 1.25;
  margin-top: 4px;
}
.activity-total {
  border-top: 1px solid var(--signal-line);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
  padding-top: 16px;
  color: var(--signal-muted);
  font-size: 13px;
}
.activity-total strong {
  color: var(--signal-text);
  margin-left: 6px;
  font-size: 15px;
}
.my-total {
  font-size: 36px;
  font-weight: 600;
  letter-spacing: -0.03em;
  margin: auto 0;
  padding: 24px 0;
  overflow-wrap: anywhere;
}
.recent-list {
  margin-top: 10px;
}
.recent-list li {
  padding: 11px 0;
}
.recent-list li + li {
  border-top: 1px solid var(--signal-line);
}
.recent-list li:last-child {
  padding-bottom: 0;
}
.recent-list li div:last-child {
  margin-left: auto;
  flex: none;
}
.recent-list .team-muted {
  font-size: 12px;
  margin-top: 2px;
}
.call-icon {
  display: grid;
  place-items: center;
  flex: none;
  width: 32px;
  height: 32px;
  border-radius: 10px;
  background: var(--signal-inset);
  color: var(--signal-muted);
}
.welcome {
  min-height: 235px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 5%;
  padding-block: 32px;
}
.welcome p {
  max-width: 29em;
  line-height: 1.8;
}
@container (max-width: 865px) {
  .usage-summary {
    grid-template-columns: minmax(0, 1fr);
  }
}
@container (max-width: 465px) {
  .distribution {
    display: flex;
    flex-direction: column;
    gap: 16px;
    margin-bottom: 12px;
  }
  .distribution ul {
    width: 100%;
  }
  .spend-ring {
    width: 156px;
  }
  .spend-ring strong {
    font-size: 19px;
  }
  .call-icon {
    display: none;
  }
  .welcome {
    flex-direction: column;
    gap: 12px;
    text-align: center;
  }
  .welcome .team-art {
    width: 10rem;
  }
}
</style>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { Workspace } from '@/api/teams'
import Icon from '@/components/icons/Icon.vue'
import { money } from './common'
defineProps<{ team: Workspace; manager: boolean; detail?: boolean }>()
defineEmits<{ enter: [] }>()
const { t } = useI18n()
</script>
<template>
  <section class="team-wallet">
    <svg
      class="wallet-threads"
      viewBox="0 0 480 180"
      preserveAspectRatio="none"
      fill="none"
      aria-hidden="true"
    >
      <path
        v-for="n in 34"
        :key="n"
        :d="`M ${105 + n * 5} 195 C 304 ${20 + n * 6} 383 ${243 - n * 6} 496 ${-55 + n * 4}`"
        stroke="currentColor"
        stroke-width=".85"
      />
    </svg>
    <div class="team-line">
      <div class="team-bar">
        <Icon :name="manager ? 'creditCard' : 'chart'" size="md" />
        {{ t(manager ? 'teams.available' : 'teams.mySpend') }}
      </div>
      <button
        v-if="!detail"
        class="wallet-jump"
        :aria-label="t(manager ? 'teams.billing' : 'teams.usage')"
        @click="$emit('enter')"
      >
        <Icon name="arrowRight" size="sm" />
      </button>
    </div>
    <div class="wallet-main">
      <strong>{{ money(team.balance ?? team.my_quota_used) }}</strong>
      <slot />
    </div>
    <div v-if="detail" class="wallet-foot">
      {{ t('teams.frozen') }} <b>{{ money(team.frozen_balance) }}</b>
    </div>
    <div v-else-if="manager" class="wallet-foot">
      <span
        >{{ t('teams.todaySpend') }} <b>{{ money(team.daily_usage_usd) }}</b></span
      >
      <span
        >{{ t('teams.monthSpend') }} <b>{{ money(team.monthly_usage_usd) }}</b></span
      >
    </div>
    <div v-else class="wallet-foot">
      {{ t('teams.myQuota') }}
      <b>{{ team.my_quota_limit ? money(team.my_quota_limit) : t('teams.noLimit') }}</b>
    </div>
  </section>
</template>
<style scoped>
.team-wallet {
  position: relative;
  isolation: isolate;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  padding: 20px 22px;
  min-width: 0;
  border-radius: 16px;
  color: #fff;
  background:
    radial-gradient(90% 140% at 98% 110%, #338ede 0%, transparent 73%),
    linear-gradient(115deg, #183893, #315adc 74%, #5275e3);
}
.wallet-threads {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  z-index: -1;
  color: #b5edff52;
  pointer-events: none;
  mask-image: linear-gradient(100deg, transparent 30%, black 100%);
}
.wallet-jump {
  display: grid;
  place-items: center;
  width: 28px;
  height: 28px;
  background: #ffffff1f;
  border-radius: 50%;
  transform: rotate(-45deg);
}
.wallet-jump:hover {
  background: #ffffff38;
}
.wallet-main {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 16px;
  margin: 10px 0 18px;
}
.wallet-main strong {
  font-size: clamp(26px, 3.1cqw, 36px);
  line-height: 1.2;
  letter-spacing: -0.035em;
  font-weight: 650;
  overflow-wrap: anywhere;
}
.wallet-main :deep(button) {
  border-radius: 8px;
  padding: 6px 11px;
  background: white;
  color: #244bc0;
  font-size: 13px;
  font-weight: 600;
}
.wallet-main :deep(button:hover) {
  background: #eaf2ff;
}
.wallet-foot {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 22px;
  margin-top: auto;
  font-size: 13px;
  color: #e4ebff;
}
.wallet-foot b {
  color: white;
  font-weight: 600;
  margin-left: 4px;
  overflow-wrap: anywhere;
}
@container (max-width: 550px) {
  .team-wallet {
    padding: 16px 18px;
  }
  .wallet-foot {
    font-size: 12px;
    gap: 4px 14px;
  }
}
</style>

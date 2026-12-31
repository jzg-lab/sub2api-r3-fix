<template>
  <div class="invite-progress">
    <div class="flex flex-wrap items-center justify-between gap-x-3 gap-y-1">
      <span class="font-medium">
        {{ t('activities.invited') }}
        <strong class="ml-1 tabular-nums">{{ progress.invited }}</strong>
        <span v-if="showTiers && progress.invited <= steps.length" class="muted tabular-nums"> / {{ steps.length }}</span>
      </span>
      <span v-if="progress.pending" class="inline-flex items-center gap-1.5 text-xs text-amber-800 dark:text-amber-300">
        <Icon name="clock" size="xs" />{{ t('activities.pendingFriends', { n: progress.pending }) }}
      </span>
    </div>
    <template v-if="showTiers">
      <div class="track" role="progressbar" :aria-label="t('activities.ladder')" :aria-valuenow="tier"
        :aria-valuemax="steps.length" :aria-valuetext="t('activities.tierCount', { n: tier, max: steps.length })">
        <template v-if="steps.length <= 16">
          <span v-for="(_, i) in steps" :key="i"
            :class="{ earned: i < tier, pending: i >= tier && i < tier + progress.pending }" />
        </template>
        <span v-else><i class="earned" :style="{ width: tier / steps.length * 100 + '%' }" /></span>
      </div>
      <div v-if="milestones(steps).length" class="milestones flex flex-wrap justify-between gap-x-2 gap-y-1 text-xs tabular-nums">
        <span v-for="point in milestones(steps)" :key="point.to" :class="tier >= point.to ? 'text-emerald-700 dark:text-emerald-300' : 'muted'">
          {{ t('activities.milestone', { count: point.to, amount: tokens(point.sum, locale) }) }}
        </span>
      </div>
      <p v-if="canInvite" class="muted text-xs leading-5">
        {{ next ? t('activities.upcomingTier', { amount: tokens(next.tokens, locale), hours: next.hours }) : t('activities.capped') }}
      </p>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { Activity, ActivityProgress } from '@/api/activities'
import Icon from '@/components/icons/Icon.vue'
import { milestones, tokens } from './format'

const props = defineProps<{
  campaign?: Activity
  progress: Pick<ActivityProgress, 'invited' | 'pending' | 'state'>
}>()
const { t, locale } = useI18n()
const steps = computed(() => props.campaign?.rules.inviter ?? [])
const canInvite = computed(() => props.campaign?.phase === 'active' && !props.campaign.hidden && props.progress.state !== 'rejected')
const showTiers = computed(() => steps.value.length > 0 && (canInvite.value || props.progress.invited > 0))
const tier = computed(() => Math.min(props.progress.invited, steps.value.length))
const next = computed(() => steps.value[tier.value])
</script>

<style scoped>
.invite-progress { container-type: inline-size; }
@container (max-width: 450px) {
  .milestones:has(> :nth-child(4)) { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .milestones:has(> :nth-child(4)) > :nth-child(even) { text-align: right; }
}
.muted { @apply text-gray-600 dark:text-dark-300; }
.track { display: flex; gap: .3rem; margin: .6rem 0 .45rem; }
.track span { @apply h-2 flex-1 rounded-full bg-gray-200 dark:bg-dark-600; }
.track .earned { @apply block h-2 rounded-full bg-emerald-600 dark:bg-emerald-400; }
.track .pending {
  @apply bg-amber-50 text-amber-600 dark:bg-amber-950 dark:text-amber-400;
  background-image: repeating-linear-gradient(-55deg, transparent 0 4px, currentColor 4px 6px);
}
</style>

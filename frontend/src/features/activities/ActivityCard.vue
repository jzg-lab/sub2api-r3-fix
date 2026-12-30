<template>
  <article class="invitation" :class="mode" :data-theme="item.theme" :data-phase="item.phase">
    <div class="layout">
      <div class="sky">
        <div class="copy">
          <div class="heading">
            <span class="status">{{ t(item.early_access ? 'activities.earlyAccess' : 'activities.phase.' + item.phase) }}</span>
            <h2>{{ item.title }}</h2>
          </div>
          <p v-if="full || item.phase === 'active' || item.phase === 'upcoming'" class="headline">{{ t(offer ? 'activities.meter.headline' : 'activities.upTo', { amount: tokens(total(item.rules.inviter), locale) }) }}</p>
          <p v-if="full" class="reward">{{ t('activities.inviteTarget', { count: item.rules.inviter.length }) }}</p>
          <p v-if="full" class="brief">{{ item.description }}</p>
          <p v-if="full" class="reward">{{ t('activities.newcomerLine', { amount: tokens(item.rules.newcomer.tokens, locale), hours: item.rules.newcomer.hours }) }}</p>
          <p v-if="!full && item.phase !== 'upcoming'" class="group-name">{{ item.group_name }}</p>
          <p v-if="offer && full" class="brief">{{ offer }}</p>
          <p v-if="offer && mode === 'member'" class="reward text-sm">{{ meteringText(item.metering, t) }}</p>
          <p v-if="item.metering_changed_at" class="reward text-sm">{{ t('activities.meterUpdated', { time: displayTime(item.metering_changed_at) }) }}</p>
          <p v-if="!full" class="timing"><Icon name="clock" size="sm" />{{ timeLabel }}</p>
          <p v-if="item.early_access" class="reward">{{ t('activities.previewNotice', { time: displayTime(item.starts_at) }) }}</p>
          <slot v-if="mode !== 'row'" />
        </div>
        <slot v-if="mode === 'row'" />
      </div>
      <slot name="progress" />
    </div>
    <footer v-if="full">
      <span><Icon name="clock" size="sm" />{{ timeLabel }}</span>
      <span>{{ t('activities.pool', { amount: tokens(available(item), locale), budget: tokens(item.budget, locale) }) }}</span>
    </footer>
  </article>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type { Activity } from '@/api/activities'
import { available, benefitOffer, displayTime, meteringText, tokens, total } from './format'

const props = defineProps<{ item: Activity; mode?: 'discover' | 'member' | 'row' }>()
const { t, locale } = useI18n()
const offer = computed(() => benefitOffer(props.item, locale.value, t))
const full = computed(() => !props.mode || props.mode === 'discover')
const timeLabel = computed(() => {
  const { phase, starts_at, ends_at } = props.item
  const key = phase === 'upcoming' ? 'starts' : phase === 'ended' ? 'overAt' : 'ends'
  return t('activities.' + key, { time: displayTime(phase === 'upcoming' ? starts_at : ends_at) })
})
</script>

<style scoped>
.invitation {
  --base: #0b1935;
  --light: #253e61;
  --gold: #f7d892;
  container-type: inline-size;
  overflow: hidden;
  border-radius: 1.2rem;
  background: var(--base);
  color: #fffdfa;
  isolation: isolate;
}
.invitation[data-theme="ruby"] { --base: #480f21; --light: #8e303c; }
.invitation[data-theme="jade"] { --base: #072e30; --light: #1d5954; }
.heading { display: flex; flex-wrap: wrap; align-items: center; gap: .75rem; }
.sky { position: relative; background: radial-gradient(ellipse at 74% 115%, var(--light), transparent 77%); }
.sky::after {
  content: ''; position: absolute; inset: 0; pointer-events: none;
  background: url('./invitation.svg') no-repeat 96% center / min(49%, 475px) auto;
}
.copy { position: relative; z-index: 1; padding: clamp(24px, 4.6cqw, 52px); width: 61%; overflow-wrap: anywhere; }
h2 { font-weight: 600; font-size: 1.02rem; letter-spacing: .05em; }
.status { display: inline-flex; flex-shrink: 0; border: 1px solid #f7d89270; border-radius: 20px; padding: 3px 10px; font-size: .75rem; color: var(--gold); }
.headline {
  color: var(--gold); margin: .95rem 0 .7rem; font-size: clamp(1.75rem, 4.4cqw, 3.7rem);
  font-family: Georgia, "Songti SC", "STSong", "Noto Serif CJK SC", serif;
  font-weight: 700; line-height: 1.15; text-wrap: balance;
}
.brief,.reward { font-size: .92rem; line-height: 1.75; color: #fffdfac9; }
.reward { color: #ffe5ac; }
footer {
  display: flex; flex-wrap: wrap; gap: .5rem 1rem; align-items: center; justify-content: space-between;
  padding: 15px clamp(24px,4.6cqw,52px); border-top: 1px solid #ffe3ae36; color: #fff4df;
  background: #070d202f; font-size: .8125rem; font-variant-numeric: tabular-nums;
}
footer span { display: inline-flex; align-items: center; gap: .5rem; }
@container (max-width: 650px) {
  .sky::after { background-size: 194px auto; background-position: right -24px top -2px; }
  .copy { width: 100%; padding: 22px; }
  .heading { width: calc(100% - 115px); align-items: flex-start; flex-direction: column; gap: 8px; }
  .headline { margin-top: 2.8rem; font-size: clamp(1.5rem, 7.3cqw, 2.375rem); }
  .brief,.reward { font-size: .85rem; text-wrap: balance; }
  footer { padding: 14px 22px; }
}

/* The full invitation is for the landing page. In the center, the artwork
   gives way to the member's balance and the next invitation tier. */
.discover .copy { padding: clamp(20px, 2.8cqw, 32px); }
.discover .headline { font-size: clamp(1.5rem, 3.3cqw, 2.25rem); margin-bottom: .45rem; }
.discover .sky::after { background-size: min(43%, 350px) auto; }
.discover footer { padding: .7rem clamp(20px, 2.8cqw, 32px); }
.member, .row { @apply border border-gray-200 dark:border-dark-700; border-radius: 1rem; }
.member .layout { display: grid; grid-template-columns: 39% minmax(0, 1fr); }
.member .sky { display: flex; align-items: center; }
.member .copy { width: 100%; padding: clamp(20px, 2.4cqw, 30px); }
.member .sky::after { background-size: 46% auto; background-position: right -8% top 5%; }
.member .heading { width: 66%; gap: .55rem; }
.member .headline { width: 71%; font-size: clamp(1.2rem, 2.15cqw, 1.6rem); margin: .75rem 0 .4rem; }
.member .group-name { color: #ffe5ac; margin-top: .65rem; font-size: .875rem; }
.timing { display: flex; gap: .4rem; align-items: center; margin-top: .45rem; font-size: .8rem; color: #fff4df; }
.timing :deep(svg) { flex-shrink: 0; }
.row { @apply bg-white text-gray-900 dark:bg-dark-800 dark:text-dark-50; }
.row .sky { display: flex; align-items: center; gap: 1.25rem; background: none; padding: 1.15rem 1.5rem; }
.row .sky::after { display: none; }
.row .sky::before {
  content: ''; width: 110px; aspect-ratio: 1.4; flex-shrink: 0; border-radius: .65rem;
  background: url('./invitation.svg') no-repeat center / cover, radial-gradient(ellipse at bottom, var(--light), var(--base));
}
.row .copy { padding: 0; width: auto; flex: 1; min-width: 0; }
.row .heading { width: auto; align-items: center; flex-direction: row; gap: .6rem; }
.row .status { @apply border-gray-200 text-gray-600 dark:border-dark-500 dark:text-dark-200; }
.row .headline, .row .group-name { margin: .5rem 0 0; font: inherit; font-size: .9rem; color: inherit; }
.row .timing { @apply text-gray-600 dark:text-dark-300; }
@container (max-width: 790px) {
  .member .layout { grid-template-columns: minmax(0, 1fr); }
  .member .sky::after { background-size: min(38%, 265px) auto; background-position: right 2% center; }
  .member .copy { width: 72%; }
  .member .heading, .member .headline { width: 100%; flex-direction: row; align-items: center; }
  .member .headline { margin-top: .55rem; }
  .member .group-name { margin-top: .4rem; }
}
@container (max-width: 540px) {
  .discover .sky::after { background-size: 168px auto; }
  .discover .headline { margin-top: 1.5rem; }
  .member .copy { width: 100%; padding: 16px 18px; }
  .member .heading, .member .headline { width: 76%; }
  .member .headline { font-size: 1.15rem; }
  .member .sky::after { background-size: min(36%, 165px) auto; background-position: right -7% top 4%; }
  .member:not([data-phase="active"]) .sky::after { display: none; }
  .member:not([data-phase="active"]) .heading { width: 100%; }
  .row .sky { padding: 16px 18px; flex-wrap: wrap; gap: .25rem .75rem; }
  .row .sky::before { width: 64px; }
  .row .copy { flex-basis: 60%; }
  .row .heading h2 { font-size: .95rem; }
}
@container (max-width: 350px) {
  .member .copy, .row .sky { padding-inline: 14px; }
  .member .heading h2 { font-size: .95rem; }
  .row .sky::before { display: none; }
  .row .copy { flex-basis: 100%; }
}
</style>

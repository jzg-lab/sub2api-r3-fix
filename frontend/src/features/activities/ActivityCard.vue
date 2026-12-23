<template>
  <article class="invitation" :data-theme="item.theme">
    <div class="sky">
      <div class="copy">
        <div class="flex flex-wrap items-center gap-3">
          <span class="status">{{ t('activities.phase.' + item.phase) }}</span>
          <h2>{{ item.title }}</h2>
        </div>
        <p class="headline">{{ t('activities.upTo', { amount: tokens(total(item.rules.inviter), locale) }) }}</p>
        <p class="brief">{{ item.description }}</p>
        <p class="reward">{{ t('activities.newcomerLine', { amount: tokens(item.rules.newcomer.tokens, locale), hours: item.rules.newcomer.hours }) }}</p>
        <slot />
      </div>
    </div>
    <footer>
      <span><Icon name="clock" size="sm" />{{ t('activities.' + (item.phase === 'upcoming' ? 'starts' : 'ends'), { time: displayTime(item.phase === 'upcoming' ? item.starts_at : item.ends_at) }) }}</span>
      <span>{{ t('activities.left', { amount: tokens(available(item), locale), budget: tokens(item.budget, locale) }) }}</span>
    </footer>
  </article>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type { Activity } from '@/api/activities'
import { available, displayTime, tokens, total } from './format'

defineProps<{ item: Activity }>()
const { t, locale } = useI18n()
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
.sky { position: relative; background: radial-gradient(ellipse at 74% 115%, var(--light), transparent 77%); }
.sky::after {
  content: ''; position: absolute; inset: 0; pointer-events: none;
  background: url('./invitation.svg') no-repeat 96% center / min(49%, 475px) auto;
}
.copy { position: relative; z-index: 1; padding: clamp(24px, 4.6cqw, 52px); width: 61%; overflow-wrap: anywhere; }
h2 { font-weight: 600; font-size: 1.02rem; letter-spacing: .05em; }
.status { display: inline-flex; border: 1px solid #f7d89270; border-radius: 20px; padding: 3px 10px; font-size: .75rem; color: var(--gold); }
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
  .copy > div:first-child { width: calc(100% - 115px); align-items: flex-start; flex-direction: column; gap: 8px; }
  .headline { margin-top: 2.8rem; font-size: clamp(1.5rem, 7.3cqw, 2.375rem); }
  .brief,.reward { font-size: .85rem; }
  footer { padding: 14px 22px; }
}
</style>

<template>
  <div ref="horizon" aria-hidden="true" class="member-sky" :class="{ collapsed, standalone, 'in-view': visible }">
    <div v-if="banner" class="sky-horizon">
      <div class="sky-field">
        <div class="sky-light" :class="{ 'sky-flame': finish === 3, 'sky-lens': finish === 5 }"></div>
        <div v-if="finish === 5" class="sky-specks"></div>
        <div v-else-if="finish === 3 || finish === 4" class="member-flow"></div>
      </div>
      <div class="sky-sparks">
        <i v-for="n in stars" :key="n" :style="{
          left: (8 + (n * 47) % 87) + '%', top: (8 + (n * 31) % 80) + '%',
          '--delay': (-n * .79 % 3.75) + 's', '--size': (n % 4 === 1 ? 15 : n % 3 === 1 ? 9 : 5) + 'px'
        }"></i>
      </div>
    </div>
    <div v-if="finish >= 2" class="sky-edge"></div>
  </div>
</template>

<script setup lang="ts">
import '@/styles/memberTheme.css'
import { computed, ref } from 'vue'
import { useSkyVisibility } from '@/composables/useSkyVisibility'

const props = defineProps<{ rank: number; finish: number; collapsed: boolean; standalone: boolean; banner: boolean; loop: boolean }>()
const horizon = ref<HTMLElement | null>(null)
const visible = useSkyVisibility(horizon, () => props.loop)
const stars = computed(() => [2, 3, 5, 6, 12, 8][props.finish] + Math.min(12, Math.max(props.rank - 5, 0) * 2))
</script>

<style scoped>
/* The field and highlights share coordinates. Keep them clear of the page title. */
.member-sky {
  --sky-left: 0px;
  position: absolute;
  inset: 0 0 auto;
  min-height: 202px;
  overflow: hidden;
  pointer-events: none;
  user-select: none;
}
[data-page="/activities/checkin"] .member-sky, [data-page="/profile"] .member-sky { min-height: 294px; }
.sky-horizon {
  position: relative;
  container-type: size;
  margin: 65px 0 0 var(--sky-left);
  height: 138px;
  mask-image: linear-gradient(black 42%, #000c 66%, transparent);
}
.sky-field {
  position: absolute;
  inset: 0;
  overflow: hidden;
  background: var(--vip-art) 50% 44% / cover no-repeat;
}
[data-sky="galaxy"] .sky-field { background-image: none; }
[data-sky="galaxy"] .sky-horizon {
  mask-image: linear-gradient(transparent, black 11% 65%, transparent 98%);
}
.sky-edge {
  position: absolute;
  top: 77px; right: 0;
  width: min(23%, 360px);
  height: 72%;
  background: radial-gradient(ellipse 95% 50% at 125% 50%, var(--vip-mist), transparent);
}
[data-page="/vip"] .sky-edge { display: none; }
[data-page="/dashboard"] .sky-horizon {
  height: clamp(179px, calc(12.6vw + 70px), 282px);
  mask-image: linear-gradient(black 53%, #000d 69%, transparent);
}
[data-page="/dashboard"] .sky-field {
  mask-image: linear-gradient(90deg, #0001, #0009 33%, black 55% 83%, #0006);
}
[data-sky="star"] .sky-field { background-position-y: 26%; }
[data-view="near"] .sky-field { background-position-y: 32%; }
[data-page="/dashboard"][data-view="near"] .sky-horizon {
  height: clamp(192px, calc((100vw - var(--sky-left)) * .24), 410px);
}
[data-page="/dashboard"][data-view="near"] .sky-field { background-position: 65% 32%; }
[data-page]:not([data-page="/dashboard"]) .sky-field {
  inset: 0 24% 0 15%;
  width: min(344cqh,61%);
  margin-inline: auto;
  mask-image: radial-gradient(ellipse 50% 69% at 50% 45%, #000d 18%, transparent);
}
.sky-sparks { position: absolute; inset: 2% 11% 23% 20%; }
.sky-sparks i {
  position: absolute;
  height: var(--size);
  width: var(--size);
  opacity: .78;
  background: radial-gradient(circle, white, var(--vip-light) 19%, transparent 80%);
  clip-path: polygon(0 50%,42% 43%,50% 0,57% 43%,100% 50%,57% 57%,50% 100%,42% 57%);
}
.sky-light {
  position: absolute;
  top: 54%; left: 57%;
  width: 92px; height: 16px;
  translate: -50% -50%;
  rotate: -27deg;
  background: radial-gradient(ellipse, #fbffff, #7fd8ff66 22%, transparent 70%);
  opacity: .45;
}
[data-sky="moon"] .sky-light { top: 43%; left: 65%; rotate: -40deg; height: 6px; }
[data-sky="planet"] .sky-light { left: 35%; top: 42%; width: 40px; height: 4px; rotate: -61deg; }
.sky-flame {
  top: 41%; left: 64%; width: 180px; height: 85px;
  background: radial-gradient(ellipse, #ffdc89b5, #ff740039 41%,transparent 71%);
}
.sky-lens {
  top: 50%; left: 52%; width: 180px; height: 16px; rotate: -7deg;
  background: radial-gradient(ellipse,#fff5e3e3,#ffb54d73 32%,transparent 68%);
}
[data-view="near"] .sky-lens { top: 50%; left: 46%; rotate: -4deg; }
.sky-specks {
  position: absolute;
  opacity: 0;
  left: 58%; top: 50%;
  translate: -50% -50%;
  width: 176px; height: 165px;
  background: conic-gradient(transparent 14%, #ffd6a4 32%, transparent 33% 72%, #fff0cd 84%, transparent 87%);
  mask-image: radial-gradient(closest-side,transparent 97%,black 98.5%,transparent);
  box-shadow: none;
}
[data-view="near"] .sky-specks { display: none; }
[data-page]:not([data-page="/dashboard"]) .sky-specks { display: none; }
[data-page]:not([data-page="/dashboard"]) .sky-light { width: 85px; height: 11px; }
[data-page]:not([data-page="/dashboard"]) .sky-sparks { inset: 9% 32% 20% 32%; }

/* The daylight chart and its moving highlights share the artwork's 1100 × 250 coordinates. */
:root:not(.dark) [data-page] .sky-field {
  top: 50%; bottom: auto;
  width: min(440cqh, 61%);
  margin-inline: auto;
  aspect-ratio: 4.4;
  translate: 0 -50%;
  background-position: center;
  background-size: contain;
  opacity: .84;
  mask-image: none;
}
:root:not(.dark) [data-page="/dashboard"] .sky-horizon {
  mask-image: linear-gradient(black 70%, transparent 96%);
  height: clamp(160px, calc(12.6vw + 64px), 264px);
}
:root:not(.dark) [data-page="/dashboard"] .sky-field { width: min(412cqh,100%); opacity: 1; }
:root [data-sky="galaxy"][data-page="/dashboard"] .sky-horizon {
  mask-image: linear-gradient(transparent, black 11% 63%, transparent 96%);
}
:root:not(.dark) [data-vip] .sky-sparks i {
  background: radial-gradient(circle, var(--vip-ink), var(--vip-tone) 39%, transparent 74%);
}
:root:not(.dark) [data-page] .sky-specks { display: none; }
:root:not(.dark) [data-vip] .sky-light {
  left: 61%; top: 50%; width: 15%; height: 5%; rotate: -14deg;
  background: radial-gradient(ellipse, var(--vip-trim), var(--vip-edge) 34%, transparent 72%);
}
:root:not(.dark) [data-sky="star"] .sky-light {
  left: 67%; top: 60%; width: 23%; height: 43%; rotate: 0deg;
  background: radial-gradient(ellipse, #ffd584cc, #ff761936 44%, transparent 72%);
}
:root:not(.dark) [data-sky="planet"] .sky-light { left: 47.45%; top: 37.6%; width: 3%; height: 9%; rotate: -20deg; }
:root [data-vip][data-sky="galaxy"] .sky-light {
  z-index: 1;
  top: 48%; left: 62%; width: 12%; height: 27%; rotate: -16deg;
  background: radial-gradient(ellipse, white 5%, #fff7e580 18%, #ffe5c42e 42%, transparent 71%);
}
:root:not(.dark) [data-sky="moon"] .sky-light,
:root:not(.dark) [data-view="wide"] .sky-light {
  left: 62%; top: 45%; width: 13%; height: auto; aspect-ratio: 1;
  background: conic-gradient(transparent, var(--vip-trim) 19%, transparent 20% 59%, var(--vip-tone) 77%, transparent 78%);
  mask-image: radial-gradient(closest-side, transparent 93%, black 96%, transparent);
}
:root:not(.dark) [data-view="wide"] .sky-light { left: 62.3%; top: 46.8%; width: 15%; }
:root:not(.dark) [data-view="near"] .sky-light { left: 64%; top: 71%; width: 23%; rotate: -5deg; }
@media (min-width: 1024px) {
  .member-sky:not(.standalone) { --sky-left: 256px; }
  .member-sky.collapsed { --sky-left: 72px; }
}
@media (max-width: 1023px) {
  .sky-horizon { margin-top: 91px; height: 103px; opacity: .82; }
  [data-page="/dashboard"] .sky-horizon { margin-top: 102px; opacity: 1; }
}
@media (min-width: 768px) and (max-width: 1279px) {
  [data-page="/keys"] .sky-horizon, [data-page="/usage"] .sky-horizon { margin-right: 15%; }
  :root:not(.dark) [data-page]:not([data-page="/dashboard"]) .sky-field { width: 55%; }
}
@media (max-width: 767px) {
  [data-page="/dashboard"] .sky-horizon { height: 153px; }
  .dark [data-page="/dashboard"] .sky-horizon { mask-image: linear-gradient(transparent,black 12% 56%,transparent); }
  .dark [data-page="/dashboard"][data-view="near"] .sky-horizon { margin-top: 65px; height: 202px; }
  [data-page="/dashboard"] .sky-field { background-position-x: 47%; mask-image: linear-gradient(90deg, transparent, #0003 27%, black 63%,#0009); }
  [data-page="/dashboard"][data-sky="planet"] .sky-field { background-position-x: 23%; }
  [data-page]:not([data-page="/dashboard"]) .sky-field { inset: 5px 0 0 37%; width: auto; opacity: .56; }
  [data-page] .sky-sparks { left: 41%; }
  .sky-specks { display: none; }
  :root:not(.dark) [data-page] .sky-field { width: 78%; inset-inline: 24% -2%; opacity: .86; }
  :root:not(.dark) [data-page="/dashboard"] .sky-horizon { height: 145px; }
  :root:not(.dark) [data-page="/dashboard"] .sky-field {
    inset-inline: -17%;
    width: min(134%, 565px);
    mask-image: linear-gradient(90deg, transparent 30%, #0005 40%, black 55% 66%, transparent 84%);
  }
  .dark [data-page] .sky-light { scale: .6; }
  [data-page="/dashboard"][data-sky="galaxy"] .sky-sparks { inset: 2% 2% 18% 38%; }
  :root [data-page="/dashboard"][data-sky="galaxy"] .sky-field {
    inset-inline: -11%; width: 122%;
    mask-image: linear-gradient(90deg,transparent 29%, #0005 39%, black 52% 69%, transparent 89%);
  }
  :root [data-page="/dashboard"] .sky-horizon:lang(en) {
    mask-image: linear-gradient(90deg,transparent 26%,black 66%),linear-gradient(black 55%, transparent);
    mask-composite: intersect;
  }
}
@media (prefers-reduced-motion: no-preference) {
  [data-effects="dynamic"] .in-view .sky-sparks i:nth-child(3n+1) { animation: sky-twinkle 4.8s var(--delay) ease-in-out infinite; }
  [data-effects="dynamic"] .in-view .sky-light { animation: sky-gleam 8.6s -2.1s ease-in-out infinite; }
  [data-effects="dynamic"][data-sky="planet"] .in-view .sky-light { animation: sky-twinkle 7s -4s ease-in-out infinite; }
  [data-effects="dynamic"][data-sky="galaxy"] .in-view .sky-light { animation: vip-nucleus 9s -3s ease-in-out infinite; }
  [data-effects="dynamic"] .in-view .sky-flame { animation: sky-burn 9s -3s ease-in-out infinite; }
  :root:not(.dark) [data-effects="dynamic"]:is([data-sky="moon"],[data-view="wide"]) .in-view .sky-light {
    animation: sky-bend 9.3s linear -2s infinite;
  }
  [data-effects="dynamic"] .in-view .sky-lens + .sky-specks { animation: sky-bend 8.1s linear -3.6s infinite; }
}
@keyframes sky-twinkle {
  0%, 34%, 100% { opacity: .09; transform: scale(.4); }
  67% { opacity: 1; transform: scale(1.36); }
  73% { opacity: .54; transform: scale(.85); }
  81% { opacity: .87; transform: scale(1.12); }
}
@keyframes sky-burn {
  0%, 42%, 100% { opacity: .18; transform: scale(.68); }
  57%, 73% { opacity: .96; transform: translate(5%, -9%) scale(1.2); }
  68% { opacity: .53; transform: translate(-8%, 3%) scale(.94); }
}
@keyframes sky-gleam {
  0%, 12% { opacity: 0; transform: translateX(89%) scale(.4); }
  38% { opacity: .58; transform: translateX(27%) scale(1.21); }
  63% { opacity: .89; transform: translateX(-33%) scale(.85); }
  86%, 100% { opacity: 0; transform: translateX(-101%) scale(.63); }
}
@keyframes sky-bend {
  0%, 38% { transform: rotate(-60deg); opacity: 0; }
  62% { opacity: .8; }
  95%, 100% { transform: rotate(75deg); opacity: 0; }
}
</style>

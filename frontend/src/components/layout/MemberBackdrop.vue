<template>
  <div aria-hidden="true" class="member-sky pointer-events-none fixed inset-0 overflow-hidden"
    :class="standalone ? '' : collapsed ? 'lg:left-[72px]' : 'lg:left-64'">
    <div v-if="rank >= 2" class="damask"></div>
    <div v-if="rank >= 3" class="frame">
      <div class="filigree top-l"></div>
      <div class="filigree bottom-r"></div>
      <div v-if="rank >= 4" class="filigree top-r"></div>
      <div v-if="rank >= 4" class="filigree bottom-l"></div>
    </div>
    <svg v-for="edge in ['left','right']" :key="edge" class="etching" :class="edge" viewBox="0 0 400 960" fill="none">
      <defs>
        <linearGradient :id="id + edge" x1="0" x2=".25" y1="0" y2="1">
          <stop stop-color="var(--vip-tone)" stop-opacity="0" />
          <stop offset=".32" stop-color="var(--vip-trim)" />
          <stop offset=".54" stop-color="var(--vip-tone)" stop-opacity=".48" />
          <stop offset=".72" stop-color="var(--vip-reflection)" />
          <stop offset="1" stop-color="var(--vip-tone)" stop-opacity="0" />
        </linearGradient>
      </defs>
      <g :stroke="'url(#' + id + edge + ')'" stroke-width=".7">
        <path class="threads" opacity=".35" :d="weave" />
        <g v-if="rank >= 3" opacity=".48">
          <path d="M-20 144C348 456 -80 635 359 960" />
          <path d="M-20 158C332 462 -96 645 330 960" stroke-dasharray="1 6" stroke-linecap="round" />
        </g>
        <path v-if="rank >= 4" opacity=".22" :d="crossweave" />
      </g>
      <g fill="var(--vip-trim)">
        <path v-for="(star, i) in stars.slice(0, Math.max(0, rank - 1))" :key="i"
          d="M0 -9Q.6 -.6 7 0Q.6 .6 0 9Q-.6 .6 -7 0Q-.6 -.6 0 -9"
          class="spark" :style="{ translate: star[0] + 'px ' + star[1] + 'px', scale: String(star[2]) }" />
      </g>
    </svg>
  </div>
</template>

<script setup lang="ts">
import { computed, useId } from 'vue'
const props = defineProps<{ rank: number; collapsed: boolean; standalone: boolean }>()
const id = 'weave-' + useId()
// Batch the engraved curves into a single SVG path per layer, including custom levels.
const weave = computed(() => {
  const count = props.rank > 5 ? 13 + props.rank : [0, 3, 8, 12, 15, 18][props.rank]
  return Array.from({ length: count }, (_, i) => {
    const n = (i + 1) * Math.min(1, 18 / count)
    return `M-20 ${102 + n*12} C${268 - n*5} 380 -80 ${584 + n*5} ${312 + n*9} 964`
  }).join(' ')
})
const crossweave = Array.from({ length: 10 }, (_, i) =>
  `M-40 ${773 + i*11} Q${82 + i*6} 435 388 ${268 - i*16}`
).join(' ')
const stars = [[106, 460, .68], [52, 231, .46], [146, 771, .86], [38, 619, .56]]
</script>

<style scoped>
.member-sky {
  background: radial-gradient(ellipse 47% 70% at 0 0, var(--vip-mist), transparent),
    radial-gradient(ellipse 42% 95% at 100% 54%, var(--vip-mist), transparent);
}
.vip-pearl .member-sky::after {
  content: '';
  position: absolute;
  inset: 0;
  background: radial-gradient(ellipse 25% 44% at 0 88%, color-mix(in srgb, var(--vip-reflection) 13%, transparent), transparent),
    radial-gradient(ellipse 29% 60% at 99% 0, var(--vip-haze), transparent);
}
.damask {
  position:absolute;
  inset:0;
  background: linear-gradient(90deg, var(--vip-trim), transparent min(22%,340px) calc(100% - min(22%,340px)), var(--vip-trim));
  mask: var(--vip-brocade) 0 0 / 106px 127px repeat;
  opacity:.09;
}
.vip-satin .damask { opacity:.09; }
.vip-pearl .damask { opacity:.12; }
.vip-premier .damask { opacity:.14; }
/* Fade the frame inside the gutters before it reaches unboxed headings or controls. */
.frame {
  position:absolute;
  inset:0;
  --left-gap:32px;
  --right-gap:112px;
  mask-image:linear-gradient(90deg, black, #000b calc(var(--left-gap) - 10px), #0001 var(--left-gap),
    #0001 calc(100% - var(--right-gap)), #000b calc(100% - var(--right-gap) + 10px), black),
    linear-gradient(180deg, black 78px, transparent 98px, transparent calc(100% - 32px), black);
}
.member-standalone .frame {
  --left-gap:24px;
  --right-gap:24px;
  mask-image:linear-gradient(90deg, #0007, #0001 26px, #0001 calc(100% - 26px), #0007);
}
.filigree {
  position:absolute;
  width:clamp(110px, 9vw, 155px);
  aspect-ratio:1;
  mask:var(--vip-corner) center / contain no-repeat;
  background:var(--vip-frame, var(--vip-foil));
  opacity:.63;
}
.vip-pearl .filigree { width:clamp(130px, 10vw, 185px); opacity:.68; }
.vip-premier .filigree { width:clamp(146px, 11vw, 222px); opacity:.8; }
.top-l { top:72px; left:8px; }
.top-r { top:72px; right:8px; transform:scaleX(-1); }
.bottom-l { bottom:8px; left:8px; transform:scaleY(-1); }
.bottom-r { bottom:8px; right:8px; transform:rotate(180deg); }
.member-standalone .filigree:is(.top-l,.top-r) { top:4px; }
@media (max-width: 1760px) {
  .member-sky .filigree { max-width: 195px; }
  .member-sky .damask { opacity:.09; }
}
@media (min-width: 1024px) {
  .member-sky[data-centered] .frame {
    --left-gap:max(32px, calc(50% - 616px));
    --right-gap:calc(var(--left-gap) + 80px);
  }
}
@media (min-width:769px) and (max-width:1023px) {
  .frame { --left-gap:24px; --right-gap:24px; }
}
@media (max-width: 768px) {
  .member-sky .filigree { opacity:.69; width:108px; }
  .frame { --left-gap: 17px; --right-gap: 17px; mask-image:linear-gradient(180deg, black 106px, transparent 160px),
    linear-gradient(90deg, #000a, #0002 18px, #0002 calc(100% - 18px), #000a); }
  .member-sky .damask { mask-size:72px 86px; }
}
.etching {
  position:absolute;
  height:clamp(720px, 100vh, 1400px);
  top:0;
  mask-image:linear-gradient(90deg,#000 0%,#000a 32%,transparent 78%);
}
.left { left:0; }
.right { right:0; transform:rotate(180deg); }
.spark { opacity:.58; }
@media (max-width: 1680px) { .etching { opacity:.52; } }
@media (max-width: 767px) { .etching { width:55vw; height:auto; } .right { top:auto; bottom:0; } }
@media (prefers-reduced-motion: no-preference) {
  [data-effects="dynamic"] .spark:first-child { animation: twinkle 1.4s ease-out; }
  [data-effects="dynamic"] .right .spark:first-child { animation-delay: .35s; }
}
@keyframes twinkle { 0% { opacity:0; transform:scale(.4); } 45% { opacity:1; transform:scale(1.3); } }
</style>

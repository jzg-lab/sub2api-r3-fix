<template>
  <svg class="crest" :class="{ miniature }" :data-finish="finish" viewBox="0 0 320 232" fill="none" aria-hidden="true"
    :style="{ '--enamel': level.color }">
    <defs>
      <linearGradient :id="id + 'rim'" x1=".1" y1="0" x2=".78" y2="1">
        <stop stop-color="var(--metal)" /><stop offset=".18" stop-color="var(--highlight, white)" />
        <stop offset=".34" stop-color="var(--metal)" /><stop offset=".51" stop-color="var(--shade)" />
        <stop offset=".54" stop-color="var(--metal)" /><stop offset=".77" stop-color="var(--highlight, white)" />
        <stop offset=".91" stop-color="var(--metal)" /><stop offset="1" stop-color="var(--shade)" />
      </linearGradient>
      <linearGradient :id="id + 'inlay'" x1="0" y1=".3" x2="1" y2=".67">
        <stop stop-color="var(--shade)" /><stop offset=".34" stop-color="var(--metal)" />
        <stop offset=".59" stop-color="var(--highlight, white)" /><stop offset=".85" stop-color="var(--metal)" />
        <stop offset="1" stop-color="var(--shade)" />
      </linearGradient>
      <linearGradient :id="id + 'glass'" x1="0" y1="0" x2=".55" y2="1">
        <stop stop-color="var(--metal)" /><stop offset=".32" stop-color="var(--enamel)" />
        <stop offset=".74" stop-color="var(--deep)" /><stop offset="1" stop-color="var(--enamel)" />
      </linearGradient>
      <linearGradient :id="id + 'gleam'">
        <stop stop-color="var(--highlight, white)" stop-opacity="0" /><stop offset=".5" stop-color="var(--highlight, white)" stop-opacity=".8" />
        <stop offset="1" stop-color="var(--highlight, white)" stop-opacity="0" />
      </linearGradient>
      <path :id="id + 'shape'" :d="frames[finish]" />
      <clipPath :id="id + 'clip'"><use :href="'#' + id + 'shape'" /></clipPath>
      <path :id="id + 'glint'" d="M0 -16Q1 -1 13 0Q1 1 0 16Q-1 1 -13 0Q-1 -1 0 -16" />
    </defs>

    <g v-if="index > 5" :fill="paint('rim')">
      <path v-for="n in index" :key="n" d="M160 1 165 8 160 15 155 8Z"
        :transform="'rotate(' + (n * 360 / index) + ' 160 116)'" />
    </g>
    <g v-if="!miniature" class="halo" stroke="var(--metal)" stroke-width=".65">
      <circle cx="160" cy="116" r="103" opacity=".32" />
      <circle cx="160" cy="116" r="98" :stroke-dasharray="finish % 2 ? '1 4' : '39 6 2 5'" opacity=".68" />
      <g v-if="finish === 1 || finish === 3 || finish === 5" opacity=".68">
        <path v-for="i in 48" :key="i" :transform="'rotate(' + i * 7.5 + ' 160 116)'" :d="i%2 ? 'M160 14v9' : 'M160 7v17'" />
      </g>
      <g v-if="finish === 4">
        <rect v-for="i in 3" :key="i" x="86" y="42" width="148" height="148" rx="4" :transform="'rotate('+ (i*15) +' 160 116)'" opacity=".5" />
      </g>
    </g>

    <g v-for="side in [1,-1]" :key="side" :transform="side === 1 ? '' : 'translate(320 0) scale(-1 1)'">
      <g v-if="finish === 1 || finish === 4 || finish === 5" :fill="paint('rim')">
        <path d="M139 209Q35 177 61 83Q42 174 139 209" />
        <g v-for="i in 7" :key="i" :transform="'rotate('+(-i * 12 + 21)+' 160 110)'">
          <path d="M57 122Q28 100 43 80Q58 94 57 122M59 121Q57 96 75 85Q77 104 59 121" />
          <path d="M57 122 43 80Q58 94 57 122M59 121 75 85Q77 104 59 121" fill="var(--shade)" opacity=".55" />
        </g>
      </g>
      <g v-if="finish === 2 || finish === 3" class="wing" :fill="paint('rim')">
        <g v-for="i in (finish === 2 ? 3 : 4)" :key="i" :transform="'translate('+ ((i-1)*12) +' '+ ((i-1)*27) +')'">
          <path d="M111 91 9 47Q18 75 35 85L103 123Z" stroke="var(--metal)" stroke-width=".6" />
          <path d="M9 47 105 101 111 91Z" fill="#fff" opacity=".65" />
          <path d="M9 47 36 79 103 115 102 123 35 85Q18 75 9 47" fill="var(--shade)" opacity=".8" />
          <path d="M30 68 96 103 91 109 37 78Z" :fill="paint('inlay')" />
        </g>
      </g>
      <g v-if="finish === 4" :fill="paint('inlay')">
        <path d="M116 79 79 11 113 31 139 71ZM101 66 47 28 69 74Z" />
        <path d="M116 79 79 11 126 68ZM101 66 47 28 73 61Z" fill="var(--enamel)" />
      </g>
    </g>
    <g class="jewel">
      <use :href="'#'+id+'shape'" transform="translate(0 5)" fill="var(--deep)" stroke="var(--shade)" stroke-width="4" />
      <use :href="'#'+id+'shape'" :fill="paint('rim')" stroke="var(--metal)" stroke-width="1.5" />
      <use :href="'#'+id+'shape'" class="bevel" :fill="paint('inlay')" stroke="var(--shade)" stroke-width="2" />
      <use :href="'#'+id+'shape'" class="face" :fill="paint('glass')" :stroke="paint('rim')" stroke-width="5" />
      <g :clip-path="paint('clip')">
        <g class="face" opacity=".45">
          <path d="M160 116 83 65 160 9ZM160 116 242 158 160 222Z" fill="#fff" opacity=".35" />
          <path d="M160 116 97 179 160 222ZM160 116 223 65 160 9Z" fill="#030b26" opacity=".38" />
        </g>
        <path v-if="!miniature" class="shine" d="M-104 225 -15 4H44L-45 225Z" :fill="paint('gleam')" />
      </g>
      <use :href="'#'+id+'shape'" class="line" :stroke="paint('inlay')" stroke-width="1.5" opacity=".85" />
      <g v-if="level.icon === 'diamond'" transform="translate(160 115) scale(.88)" stroke="var(--metal)" stroke-width="1.3" stroke-linejoin="round">
        <path d="M-65 -15 -37 -45H37L65 -15 0 56Z" :fill="paint('inlay')" />
        <path d="M-65 -15 0 56 -30 -15 0 -45 30 -15 0 56 65 -15Z" :fill="paint('glass')" />
        <path d="M-65 -15 -30 -15 -37 -45ZM30 -15 65 -15 37 -45Z" fill="white" />
        <path d="M-30 -15 0 56V-15ZM0 -45 30 -15H0Z" :fill="paint('rim')" />
      </g>
      <g v-else transform="translate(160 114)" :fill="paint('rim')" stroke-linejoin="round" stroke-width="1.3" stroke="var(--metal)">
        <g v-if="level.icon === 'crown'">
          <path d="M-46 -25 -21 -8 0 -41 21 -8 46 -25 34 21H-34Z" />
          <path d="M-46 -25 -12 19 -34 21ZM46 -25 12 19 34 21Z" fill="var(--shade)" opacity=".64" />
          <path d="M0 -20 10 0 0 13 -10 0Z" :fill="paint('glass')" />
          <rect x="-34" y="27" width="68" height="8" rx="4" />
          <circle v-for="i in [-1,0,1]" :key="i" :cx="i*46" :cy="i ? -28 : -43" r="4.5" />
        </g>
        <g v-else-if="level.icon === 'shield'">
          <path d="M-39 -35H-12L0 13 12 -35H39L13 32 0 43 -13 32Z" />
          <path d="M-39 -35 -23 -29 0 43 -13 32ZM39 -35 23 -29 0 43 13 32Z" :fill="paint('inlay')" />
          <path d="M0 -47 8 -33 0 -20 -8 -33Z" />
        </g>
        <g v-else>
          <g v-for="i in 5" :key="i" :transform="'rotate('+ i*72 +')'">
            <path d="M0 0 -13 -18 0 -49 13 -18Z" />
            <path d="M0 0 0 -49 13 -18Z" fill="var(--shade)" opacity=".65" stroke="none" />
          </g>
        </g>
      </g>
      <g v-if="finish > 0" :fill="paint('inlay')">
        <path d="M160 26 168 35 160 44 152 35Z" />
        <path d="M160 187 167 195 160 203 153 195Z" />
      </g>
    </g>
    <g v-if="!miniature" fill="var(--highlight, white)" class="sparkles">
      <use v-for="(star,i) in stars.slice(0, index + 1)" :key="i" :href="'#'+id+'glint'" :x="star[0]" :y="star[1]"
        :style="{ scale: String(star[2]) }" />
    </g>
  </svg>
</template>

<script setup lang="ts">
import { computed, useId } from 'vue'
import type { Level } from '@/api/membership'
import { memberFinish } from '@/utils/memberFinish'

const props = defineProps<{ level: Level; index: number; miniature?: boolean }>()
const finish = computed(() => memberFinish(props.level, props.index))
const id = 'vip-' + useId()
const paint = (key: string) => 'url(#' + id + key + ')'
const stars = [[67, 57, .72], [225, 56, 1.1], [255, 148, .58], [93, 178, .66], [284, 37, .38], [51, 135, .34]]
const frames = [
  'M160 34 230 75V157L160 198 90 157V75Z',
  'M160 32A84 84 0 1 1 159.99 32Z',
  'M160 26Q191 49 238 54L232 123Q229 168 160 204Q91 168 88 123L82 54Q129 49 160 26Z',
  'M160 25 241 80 221 168 160 204 99 168 79 80Z',
  'M160 25 231 63 239 134 206 175 160 204 114 175 81 134 89 63Z',
  'M160 18 224 42 248 99 231 162 196 193 160 211 124 193 89 162 72 99 96 42Z'
]
</script>

<style scoped>
.crest {
  --metal: color-mix(in srgb, var(--enamel) 43%, white);
  --shade: color-mix(in srgb, var(--enamel) 67%, #12172d);
  --deep: color-mix(in srgb, var(--enamel) 28%, #070d1f);
  overflow: visible;
  filter: drop-shadow(0 9px 14px #030b2047);
}
.crest[data-finish="3"] { --metal: color-mix(in srgb, var(--enamel) 28%, #ffeab7); }
.crest[data-finish="5"] {
  --metal: color-mix(in srgb, var(--enamel) 74%, #38280e);
  --shade: color-mix(in srgb, var(--enamel) 30%, #130f09);
  --highlight: color-mix(in srgb, var(--enamel) 68%, #ffde9c);
  --deep:#08090a;
}
.crest[data-finish="5"] .face { fill:#0b0d0f; }
.crest[data-finish="5"] .face path { opacity:.15; }
.vip-violet .crest[data-finish="5"] { --metal:#dfd3ff; --shade:#584182; --highlight:white; }
.vip-violet .crest[data-finish="5"] .face { fill:#211632; }
.bevel,.line,.face,.wing,.halo,.jewel { transform-origin: 160px 116px; }
.bevel { transform: scale(.94); }
.face { transform: scale(.85); }
.line { transform: scale(.77); }
.miniature { filter: drop-shadow(0 2px 3px #15294622); }
.sparkles use { transform-box: fill-box; transform-origin: center; opacity: .72; }
/* Only the large pass plays the short entrance. Thumbnails and an idle page stay still. */
@media (prefers-reduced-motion: no-preference) {
  .crest:not(.miniature) .shine { animation: polish 1.2s .16s ease-out; }
  .crest:not(.miniature)[data-finish="2"] .wing { animation: lift 1.1s ease-out; }
  .crest:not(.miniature)[data-finish="3"] .halo { animation: turn 1.4s ease-out; }
  .crest:not(.miniature)[data-finish="4"] .halo { animation: turn 1.6s ease-out; }
  .crest:not(.miniature)[data-finish="5"] .jewel { animation: float 1.6s ease-in-out; }
  .sparkles use:nth-child(2) { animation: flash 1.1s .45s ease-out; }
}
@keyframes polish { to { transform:translateX(360px); } }
@keyframes turn { from { transform:rotate(-15deg); } }
@keyframes lift { from { transform:scaleY(.92) translateY(3px); } }
@keyframes float { 50% { transform:translateY(-5px); } }
@keyframes flash { 0% { opacity:.2; transform:scale(.4); } 40% { opacity:1; transform:scale(1.2); } }
</style>

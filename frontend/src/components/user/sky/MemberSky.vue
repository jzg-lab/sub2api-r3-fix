<template>
  <dialog ref="viewer" class="sky-viewer" :aria-label="t('membership.expandSky')" @close="close"
    @keydown.left.prevent="step(-1)" @keydown.right.prevent="step(1)">
    <button type="button" class="sky-close" :aria-label="t('membership.exitSky')" :title="t('membership.exitSky')" @click="viewer?.close()">
      <svg viewBox="0 0 24 24"><path d="m6 6 12 12M18 6 6 18" /></svg>
    </button>
    <div v-if="expanded" class="sky-dock">
      <div class="sky-title" aria-live="polite">
        <small>VIP {{ index }}</small>
        <strong>{{ memberName(level, t) }}</strong>
      </div>
    </div>
  </dialog>
  <Teleport :to="viewer || 'body'" :disabled="!expanded">
    <div class="sky-stage" :class="{ 'sky-expanded': expanded }" :data-sky="sky" :data-view="tier === 5 ? (near ? 'near' : 'wide') : undefined" :data-live="ready || undefined" :data-sky-paused="paused || undefined">
      <button class="sky-art" type="button" :aria-label="ready ? t('membership.rotateSky', { effect }) : memberName(level, t)"
        :disabled="!ready" @pointerdown="press" @pointermove="move" @lostpointercapture="release"
        @pointerleave="leave" @click="activate">
        <picture v-if="!interactive">
          <source media="(max-aspect-ratio: 1/1)" :srcset="portrait" />
          <img :src="poster" alt="" fetchpriority="high" />
        </picture>
        <canvas v-if="interactive" ref="canvas" aria-hidden="true" />
      </button>
      <div v-if="tier === 5" class="sky-look">
        <div class="camera" role="group" :aria-label="t('membership.perspective')">
          <button type="button" :aria-pressed="!near" @click="emit('camera', false)">{{ t('membership.wide') }}</button>
          <button type="button" :aria-pressed="near" @click="emit('camera', true)">{{ t('membership.near') }}</button>
        </div>
      </div>
      <div class="sky-tools">
        <span v-if="interactive && !ready" class="sky-loading"><LoadingSpinner size="sm" color="white" /></span>
        <template v-if="ready">
          <button type="button" class="sky-pulse" :aria-label="effect" :title="effect" @click="pulse">
            <Icon name="sparkles" size="sm" /><span>{{ effect }}</span>
          </button>
          <button type="button" :aria-label="playLabel" :title="playLabel" @click="paused = !paused">
            <Icon v-if="paused" name="play" size="sm" />
            <svg v-else viewBox="0 0 24 24"><path stroke-width="3.6" d="M8 5v14m8-14v14" /></svg>
          </button>
        </template>
        <small v-else-if="expanded && animated && !interactive">{{ t('membership.staticSky') }}</small>
        <button v-if="!expanded && viewer?.showModal" ref="opener" type="button" class="sky-open" :aria-label="t('membership.expandSky')"
          :title="t('membership.expandSky')" @click="open">
          <svg viewBox="0 0 24 24"><path d="M3 9V3h6m6 0h6v6m0 6v6h-6M9 21H3v-6" /></svg>
        </button>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { Level } from '@/api/membership'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Icon from '@/components/icons/Icon.vue'
import { memberArt, memberFinish, memberName, skyName } from '@/utils/memberFinish'
import type { SkyQuality } from '@/stores/membership'
import { useSky } from './useSky'

const props = defineProps<{ level: Level; index: number; levels: Level[]; animated: boolean; closeUp: boolean; quality?: SkyQuality }>()
const emit = defineEmits<{ select: [index: number]; camera: [near: boolean]; slow: [] }>()
const { t } = useI18n()
const canvas = ref<HTMLCanvasElement | null>(null)
const viewer = ref<HTMLDialogElement | null>(null)
const expanded = ref(false)
const opener = ref<HTMLButtonElement | null>(null)
const tier = computed(() => memberFinish(props.level, props.index))
const sky = computed(() => skyName(tier.value))
const near = computed(() => tier.value === 5 && props.closeUp)
const scene = computed(() => near.value ? 6 : tier.value)
const art = computed(() => memberArt(tier.value, near.value))
const effect = computed(() => t('membership.pulse.' + sky.value))
const posters = import.meta.glob<string>('../../../assets/member/scene/*.webp', { eager: true, import: 'default', query: '?no-inline' })
const poster = computed(() => posters['../../../assets/member/scene/' + art.value + '.webp'])
const portrait = computed(() => posters['../../../assets/member/scene/' + art.value + '-portrait.webp'])
const { ready, failed, paused, reduced, press, move, release, leave, pulse, activate } = useSky(canvas, scene, expanded, computed(() => props.quality ?? 'high'), () => emit('slow'))
const supported = typeof ResizeObserver !== 'undefined' && typeof IntersectionObserver !== 'undefined' && typeof WebGL2RenderingContext !== 'undefined'
const interactive = computed(() => props.animated && props.quality !== 'static' && supported && !reduced.value && !failed.value)
const playLabel = computed(() => t(paused.value ? 'membership.playSky' : 'membership.pauseSky'))

function open() {
  if (!viewer.value?.showModal) return
  viewer.value.showModal()
  expanded.value = true
}
function close() {
  expanded.value = false
  nextTick(() => opener.value?.focus({ preventScroll: true }))
}
watch(scene, () => { failed.value = false })
watch(() => props.animated, active => {
  if (active) {
    failed.value = false
    paused.value = false
  }
})
function step(n: number) {
  const size = props.levels.length
  emit('select', (props.index + n + size) % size)
}
onBeforeUnmount(() => { if (viewer.value?.open) viewer.value.close() })
</script>

<style scoped>
.sky-viewer {
  position: fixed;
  inset: 0;
  width: 100%;
  height: 100%;
  max-width: none;
  max-height: none;
  overflow: hidden;
  padding: 0;
  margin: 0;
  border: none;
  background: #070911;
  color: white;
  color-scheme: dark;
}
.sky-viewer::backdrop { background: #070911; }
:global(html:has(.sky-viewer[open])) { overflow: hidden; }
.sky-stage, .sky-art, .sky-art img, .sky-art canvas, .sky-stage::after {
  position: absolute;
  inset: 0;
  display: block;
  width: 100%;
  height: 100%;
}
.sky-art { overflow: hidden; cursor: grab; touch-action: pan-y; outline-offset: -4px; }
.sky-art:active { cursor: grabbing; }
.sky-art:disabled { cursor: default; opacity: 1; }
.sky-art img, .sky-art canvas { pointer-events: none; }
.sky-art img { object-fit: cover; object-position: center; }
.sky-stage::after {
  content: '';
  pointer-events: none;
  background: linear-gradient(0deg,#030511a6,transparent 31% 83%,#02040a4d),
    radial-gradient(ellipse 38% 44% at 4% 91%, #040710db, #04081161 57%, transparent);
}
.sky-expanded .sky-art { touch-action: none; }
.sky-expanded::after { background: linear-gradient(#02041075,transparent 19% 65%,#030414ac); }
.sky-tools, .sky-close, .sky-dock { position: absolute; z-index: 1; display: flex; align-items: center; }
.sky-loading { animation: sky-appear .15s .2s backwards; }
@keyframes sky-appear { from { opacity: 0; } }
.sky-tools { top: 20px; right: clamp(16px,2.4vw,40px); gap: 7px; }
.sky-close, .sky-tools button {
  display: inline-flex; align-items: center; justify-content: center; gap: 6px;
  min-height: 36px; min-width: 36px; border-radius: 30px; border: 1px solid #ffffff3b;
  background: #090c19a8; color: white; font-size: 12px; font-weight: 500;
  backdrop-filter: blur(12px);
}
.sky-tools .sky-pulse { padding: 0 12px; }
.sky-close:focus-visible, .sky-tools button:focus-visible, .camera button:focus-visible { outline: 2px solid white; outline-offset: 2px; }
.sky-tools button:hover, .sky-close:hover { background: #171d2d; }
.sky-tools svg, .sky-close svg { height: 16px; width: 16px; stroke: currentColor; stroke-width: 1.7; fill: none; stroke-linecap: round; }
.sky-expanded .sky-tools { top: max(20px, env(safe-area-inset-top)); right: 76px; }
.sky-close { top: max(20px, env(safe-area-inset-top)); right: 24px; z-index: 3; }
.sky-dock { bottom: max(5vh, env(safe-area-inset-bottom)); left: 5%; right: 5%; justify-content: space-between; gap: 20px; }
.sky-title { text-shadow: 0 2px 14px #000a; min-width: 0; overflow-wrap: anywhere; }
.sky-title small { font-size: 14px; letter-spacing: .13em; }
.sky-title strong { display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 2; overflow: hidden; font-size: clamp(32px, 5vw, 72px); font-weight: 550; line-height: 1.25; }
.sky-look, .camera { display: flex; align-items: center; }
.sky-look {
  position: absolute; z-index: 1; bottom: clamp(30px,5svh,64px);
  right: var(--gutter); gap: 12px;
}
.sky-expanded .sky-look { top: max(20px,env(safe-area-inset-top)); left: 24px; right: auto; bottom: auto; }
.camera {
  padding: 3px; border-radius: 30px; background: #070a128c; color: white; font-size: 13px;
  border: 1px solid #ffffff3b; backdrop-filter: blur(14px);
}
.sky-look button { border-radius: 26px; min-height: 32px; min-width: 33px; display: grid; place-items: center; }
.sky-look button:hover { background: #ffffff20; }
.camera button { padding: 0 16px; }
.camera button[aria-pressed=true] { color: #0e111b; background: #f3f5fa; font-weight: 600; }
@container membership (max-width: 780px) {
  .sky-stage:not(.sky-expanded) .sky-look { bottom: 26px; right: 16px; gap: 7px; }
  .sky-stage:not(.sky-expanded) .camera button { padding-inline: 11px; }
}
@container membership (max-width: 590px) {
  .sky-stage:not(.sky-expanded) .sky-look { bottom: 23px; z-index: 2; }
  .sky-stage:not(.sky-expanded) .camera button { padding-inline: 8px; font-size: 12px; }
}
@media (max-width: 810px) {
  .sky-dock { align-items: flex-start; flex-direction: column; gap: 14px; }
  .sky-close { right: 14px; }
  .sky-expanded .sky-tools { right: 66px; }
}
@media (max-width: 540px) {
  .sky-tools { top: 14px; right: 12px; }
  .sky-close, .sky-tools button { min-width: 40px; min-height: 40px; }
  .sky-expanded .sky-look { top: max(14px,env(safe-area-inset-top)); left: 12px; gap: 5px; }
  .camera button { padding-inline: 10px; font-size: 12px; }
  .sky-expanded .sky-tools .sky-pulse span { display: none; }
  .sky-expanded .sky-tools .sky-pulse { padding: 0; }
  .sky-expanded .sky-tools { top: max(14px,env(safe-area-inset-top)); right: 60px; }
  .sky-close { top: max(14px,env(safe-area-inset-top)); right: 12px; }
}
@media (max-width: 400px) {
  .sky-expanded .camera button { padding-inline: 7px; font-size: 11px; }
  .sky-tools small { max-width: 82px; font-size: 10px; }
  .sky-expanded .camera button { padding-inline: 6px; }
  .sky-expanded .sky-tools { gap: 4px; right: 58px; }
  .sky-stage:not(.sky-expanded) .sky-pulse span { display:none; }
  .sky-stage:not(.sky-expanded) .sky-pulse { padding: 0; }
}
@media (max-width: 340px) {
  .sky-expanded .camera button { padding-inline: 4px; }
  .sky-expanded .sky-tools small { display: none; }
}
@media (pointer: coarse) {
  .sky-close, .sky-tools button { min-width: 42px; min-height: 44px; }
}

.sky-stage:not(.sky-expanded) .sky-look {
  inset: 18px auto auto 50%;
  transform: translateX(-50%);
  z-index: 2;
}
.sky-stage[data-sky="planet"] img { object-position: 67.3% 48.8%; }
/* Overscan follows the sensor, independent of the pulse. */
.sky-stage[data-sky="singularity"] :is(canvas,img) {
  inset: -2.5%;
  width: 105%;
  height: 105%;
  max-width: none;
}
.sky-stage:not(.sky-expanded)::after {
  background: linear-gradient(0deg,#02030ac7,transparent 31% 86%,#02041046),
    radial-gradient(ellipse 36% 43% at 4% 91%,#030410c9,#04081150 60%,transparent);
}
@container membership (max-width:650px) {
 .sky-stage:not(.sky-expanded) .sky-look { inset:74px 12px auto auto; transform:none; }
 .sky-stage:not(.sky-expanded)::after {
   background: linear-gradient(0deg,#02030aef,#02041089 21%,transparent 41% 80%,#0204104d);
 }
}
</style>

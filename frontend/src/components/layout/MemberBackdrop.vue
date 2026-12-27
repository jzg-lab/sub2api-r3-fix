<template>
  <div ref="horizon" aria-hidden="true" class="member-sky" :class="{ collapsed, standalone, 'in-view': visible }">
    <Teleport v-if="banner || inset" :to="inset ?? 'body'" :disabled="!inset">
      <div :class="inset ? 'sky-inset' : 'sky-horizon'" aria-hidden="true">
        <div class="sky-field">
          <div v-if="loop" v-show="visible" ref="light" class="sky-light"></div>
        </div>
      </div>
    </Teleport>
    <div v-if="finish >= 2" class="sky-edge"></div>
  </div>
</template>

<script setup lang="ts">
import '@/styles/memberTheme.css'
import { computed, ref, shallowRef, watch } from 'vue'
import { useSkyVisibility } from '@/composables/useSkyVisibility'
import type { SkyQuality } from '@/stores/membership'

const props = defineProps<{
  finish: number; collapsed: boolean; standalone: boolean
  banner: boolean; loop: boolean; near: boolean; hidden: boolean; quality: SkyQuality
}>()
const emit = defineEmits<{ slow: [] }>()
const horizon = ref<HTMLElement | null>(null)
const light = ref<HTMLElement | null>(null)
const inset = shallowRef<HTMLElement | null>(null)
// Some pages have their own header and no room for a second panorama.
watch([horizon, () => props.banner], ([el, banner]) => {
  inset.value = !banner && props.finish >= 3
    ? el?.parentElement?.querySelector('.profile-overview, .checkin-letter, .plaza-nav') ?? null
    : null
}, { flush: 'post' })
const visible = useSkyVisibility(computed(() => inset.value ?? (props.banner ? horizon.value : null)), () => props.loop)

// The rail stays in view when the dashboard title scrolls away. Both regions
// share a clock, and only mounted, visible regions get a backing store.
watch([horizon, light, () => props.quality, () => props.hidden, () => props.loop],
  async ([element, field], _, cleanup) => {
    const surface = element?.parentElement
    if (!surface || !props.loop || props.hidden || props.quality === 'static' ||
      typeof ResizeObserver === 'undefined' || typeof IntersectionObserver === 'undefined') return
    const rail = surface.querySelector<HTMLElement>('.member-rail')
    // The interactive view owns its own camera. Its sidebar still animates.
    if (!field && (!rail || props.finish === 1)) return
    let disposed = false
    let stop: (() => void) | undefined
    cleanup(() => {
      disposed = true
      stop?.()
    })
    try {
      const { illuminate } = await import('./memberLight')
      if (!disposed) stop = illuminate(surface, field, rail, props.near ? 6 : props.finish, props.quality, () => emit('slow'))
    } catch {
      // The still artwork remains usable if the optional motion chunk is unavailable.
    }
  }, { flush: 'post' })
</script>

<style scoped>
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
  height: 139px;
  overflow: hidden;
  mask-image: linear-gradient(black 50%,transparent);
}
.sky-field {
  position: absolute;
  width: min(73%, 610px);
  aspect-ratio: 4;
  top: 42%; left: 55%;
  translate: -60% -50%;
  background: var(--vip-art) center / 100% 100% no-repeat;
  mask-image: radial-gradient(ellipse 52% 64% at 54% 43%,#000c 15%,transparent);
  mix-blend-mode: multiply;
}
.sky-inset {
  position: absolute;
  inset: 0;
  overflow: hidden;
  z-index: -1;
  pointer-events: none;
}
.sky-inset .sky-field {
  left: 71%; top: 38%; width: min(83%, 795px);
  mask-image: linear-gradient(90deg,transparent 18%,#0004 38%,#000e 59% 78%,transparent 96%),
    linear-gradient(transparent,black 18% 51%,transparent 83%);
  mask-composite: intersect;
}
.checkin-letter .sky-inset .sky-field { top: 51%; left: 73%; }
.plaza-nav .sky-inset .sky-field {
  left: 60%; top: 50%; width: min(53%, 522px);
  mask-image: linear-gradient(90deg,transparent 14%,#000e 51% 73%,transparent 98%);
}
@media (max-width: 719px) {
  .plaza-nav .sky-inset { display: none; }
  .profile-overview .sky-inset .sky-field { top: 65px; width: min(133%, 530px); left: 76%; }
  .checkin-letter .sky-inset .sky-field { width: 140%; left: 79%; opacity: .6; }
}
.sky-light { position: absolute; inset: 0; }
.dark .sky-field { mix-blend-mode: screen; }
.sky-edge {
  position: absolute;
  inset: 66px 0 0 var(--sky-left);
  background: radial-gradient(ellipse 60% 92% at 69% 34%,var(--vip-mist),transparent 79%);
  z-index: -1;
}
[data-page="/vip"] .sky-edge { display: none; }
[data-page="/dashboard"] .sky-horizon {
  height: calc(clamp(125px,12.6vw,202px) + 73px);
  mask-image: linear-gradient(black 57%, #000c 73%, transparent 100%);
}
[data-page="/dashboard"] .sky-field {
  width: min(116%, 478cqh);
  top: 46%; left: 60%;
  mask-image: linear-gradient(90deg,transparent 4%,#0006 32%,black 48% 83%,transparent 100%);
}
[data-page="/dashboard"].vip-flare .sky-field {
  width: min(109%, 438cqh);
  top: 47%;
  mask-image: linear-gradient(90deg, transparent 11%, #0002 24%, black 49% 81%, transparent 97%);
}
[data-page="/dashboard"][data-sky="galaxy"] .sky-field { top: 48%; width: min(102%, 424cqh); }
@media (min-width: 768px) {
  :root:not(.dark) [data-page="/dashboard"]:is([data-sky="moon"],[data-sky="planet"],[data-sky="galaxy"]) .sky-field {
    width: min(100%, 496cqh);
    aspect-ratio: 1176 / 238;
    top: 47%;
    mask-image: linear-gradient(90deg,transparent,black 23% 82%,transparent);
  }
}
@media (min-width: 1024px) {
  .member-sky:not(.standalone) { --sky-left: 256px; }
  .member-sky.collapsed { --sky-left: 72px; }
}
@media (max-width: 1023px) {
  .sky-horizon { margin-top: 102px; height: 116px; }
  [data-page] .sky-horizon {
    mask-image: linear-gradient(transparent,black 16% 57%,transparent 100%);
  }
}
@media (min-width: 768px) and (max-width: 1279px) {
  [data-page="/keys"] .sky-horizon, [data-page="/usage"] .sky-horizon { margin-right: 13%; }
}
@media (max-width: 767px) {
  [data-page="/dashboard"] .sky-horizon { height: 163px; }
  [data-page]:not([data-page="/dashboard"]) .sky-horizon .sky-field {
    width: 114%; left: 76%; opacity: .54;
    mask-image: linear-gradient(90deg,transparent 24%,#000b 65%,transparent 96%);
  }
  :root [data-page="/dashboard"] .sky-field {
    width: min(168%, 704px);
    left: 60%;
    mask-image: linear-gradient(90deg,transparent 33%,#0002 45%,black 58% 70%,#0007 82%);
  }
  :root [data-page="/dashboard"][data-sky="comet"] .sky-field { left: 68%; }
  :root [data-page="/dashboard"] .sky-field:lang(en) {
    mask-image: linear-gradient(90deg,transparent 39%,black 64%,#0007 83%);
  }
  :root [data-page="/dashboard"][data-view="near"] .sky-field {
    left: 64%; top: 50%; width: min(129%, 704px);
    mask-image: linear-gradient(90deg,transparent 26%,#0002 35%,#000e 41%,black 55% 82%,#0008 93%),
      linear-gradient(transparent,black 24% 74%,transparent);
    mask-composite: intersect;
  }
  :root [data-page="/dashboard"].vip-flare .sky-field:lang(en) {
    mask-image: linear-gradient(90deg,transparent 46%,#0002 53%,black 64%,#0007 83%);
  }
  :root [data-page="/dashboard"][data-view="near"] .sky-field:lang(en) {
    left: max(68%, calc(183px + 26%));
    mask-image: linear-gradient(90deg,transparent 34%,#0001 37%,#000e 40%,black 49% 80%,#0008 94%),
      linear-gradient(transparent,black 26% 74%,transparent);
  }
}
</style>

<template>
  <div ref="horizon" aria-hidden="true" class="member-sky" :class="{ collapsed, standalone, 'in-view': visible }">
    <div v-if="banner" class="sky-horizon">
      <div class="sky-field">
        <div v-if="finish === 4" class="member-flow"></div>
        <div v-if="loop" v-show="visible" class="sky-light"></div>
      </div>
    </div>
    <div v-if="finish >= 2" class="sky-edge"></div>
  </div>
</template>

<script setup lang="ts">
import '@/styles/memberTheme.css'
import { ref, watch } from 'vue'
import { useSkyVisibility } from '@/composables/useSkyVisibility'
import type { SkyQuality } from '@/stores/membership'

const props = defineProps<{
  finish: number; collapsed: boolean; standalone: boolean
  banner: boolean; loop: boolean; near: boolean; hidden: boolean; quality: SkyQuality
}>()
const emit = defineEmits<{ slow: [] }>()
const horizon = ref<HTMLElement | null>(null)
const visible = useSkyVisibility(horizon, () => props.loop)

// The rail stays in view when the dashboard title scrolls away. Both regions
// share a clock, and only mounted, visible regions get a backing store.
watch([horizon, () => props.quality, () => props.hidden, () => props.loop, () => props.banner],
  async ([element], _, cleanup) => {
    const surface = element?.parentElement
    if (!surface || !props.loop || props.hidden || props.standalone || props.quality === 'static' ||
      typeof ResizeObserver === 'undefined' || typeof IntersectionObserver === 'undefined') return
    const field = element.querySelector<HTMLElement>('.sky-light')
    const rail = surface.querySelector<HTMLElement>('.member-rail')
    if (!field && !rail) return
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
.sky-light { position: absolute; inset: 0; }
.dark .sky-field { mix-blend-mode: screen; }
[data-sky="galaxy"] .sky-field { background-image: none; }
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
[data-page="/dashboard"][data-view="near"] .sky-field { top: 40%; }
[data-page="/dashboard"][data-sky="galaxy"] .sky-field { top: 48%; width: min(102%, 424cqh); }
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
  [data-page]:not([data-page="/dashboard"]) .sky-field {
    width: 114%; left: 76%; opacity: .54;
    mask-image: linear-gradient(90deg,transparent 24%,#000b 65%,transparent 96%);
  }
  :root [data-page="/dashboard"] .sky-field {
    width: min(168%, 704px);
    left: 60%;
    mask-image: linear-gradient(90deg,transparent 33%,#0002 45%,black 58% 70%,#0007 82%);
  }
  :root [data-page="/dashboard"][data-sky="comet"] .sky-field { left: 68%; }
  :root [data-page="/dashboard"][data-view="near"] .sky-field { left: 62%; top: 45%; }
  :root [data-page="/dashboard"] .sky-field:lang(en) {
    mask-image: linear-gradient(90deg,transparent 39%,black 64%,#0007 83%);
  }
}
</style>

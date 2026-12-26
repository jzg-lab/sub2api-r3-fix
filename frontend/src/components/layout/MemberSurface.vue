<template>
  <div class="min-h-screen" :class="[
      consoleLayout ? 'console-page' : 'member-standalone',
      { 'vip-layout': eligible && membership.effects !== 'off' },
      theme && {
        'vip-flare': theme.finish >= 3,
        'vip-deep': theme.finish >= 4,
        'vip-premier': theme.rank >= 5,
        'vip-top': theme.rank >= 5 && theme.rank + 1 === membership.summary?.config.levels.length
      }
    ]"
    :data-vip="theme?.rank" :data-resting="hidden || undefined" :data-effects="enabled ? membership.effects : undefined"
    :data-view="theme?.view" :data-sky="theme?.sky" :data-page="theme ? route.path : undefined" :data-quality="theme ? membership.quality : undefined" :style="theme?.variables">
    <MemberBackdrop v-if="theme" :key="theme.art" :finish="theme.finish"
      :collapsed="!!collapsed" :standalone="!consoleLayout"
      :banner="!!consoleLayout && !['/vip', '/profile', '/activities/checkin', '/model-plaza'].includes(route.path)"
      :near="theme.view === 'near'" :quality="membership.quality" :hidden="hidden" @slow="membership.reduceQuality"
      :loop="route.path !== '/vip' && membership.effects === 'dynamic'" />
    <div v-else-if="consoleLayout" class="pointer-events-none fixed inset-0 console-grid"></div>
    <button v-if="preview >= 0" class="member-preview" @click="membership.previewId = ''">
      {{ t('membership.exitPreview', { rank: preview }) }}
    </button>
    <slot />
  </div>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'
import { useAuthStore } from '@/stores/auth'
import { useMembershipStore } from '@/stores/membership'
import { memberArt, memberFinish, memberTone, skyName } from '@/utils/memberFinish'

const MemberBackdrop = defineAsyncComponent(() => import('./MemberBackdrop.vue'))

const props = defineProps<{ consoleLayout?: boolean; collapsed?: boolean }>()
const { t } = useI18n()
const route = useRoute()
const app = useAppStore()
const auth = useAuthStore()
const membership = useMembershipStore()
const eligible = computed(() => !!auth.user && !route.meta.requiresAdmin && route.path !== '/admin' && !route.path.startsWith('/admin/') &&
  !app.backendModeEnabled && membership.visible('/vip'))
const enabled = computed(() => eligible.value && membership.levelIndex >= 0)
// Keep artwork, its CSS and the viewer out of the initial page load.
watch(() => enabled.value && membership.effects !== 'off' && !membership.artReady, (pending, _, cleanup) => {
  if (!pending) return
  let cancel: (() => void) | undefined
  const ready = () => { membership.artReady = true }
  const schedule = () => {
    if (typeof window.requestIdleCallback === 'function') {
      const id = window.requestIdleCallback(ready, { timeout: 1200 })
      cancel = () => window.cancelIdleCallback(id)
    } else {
      const id = window.setTimeout(ready, 80)
      cancel = () => window.clearTimeout(id)
    }
  }
  if (document.readyState === 'complete') schedule()
  else window.addEventListener('load', schedule, { once: true })
  cleanup(() => {
    window.removeEventListener('load', schedule)
    cancel?.()
  })
}, { immediate: true })
const hidden = ref(false)
watch(() => enabled.value && membership.effects === 'dynamic', (active, _, cleanup) => {
  if (!active) return
  const update = () => { hidden.value = document.hidden }
  update()
  document.addEventListener('visibilitychange', update)
  cleanup(() => document.removeEventListener('visibilitychange', update))
}, { immediate: true })
const preview = computed(() => enabled.value ? membership.previewIndex : -1)
// Only URLs are imported. The browser requests the current skin and color scheme.
const artwork = import.meta.glob<string>('../../assets/member/{day,night}/*.webp', { eager: true, import: 'default', query: '?no-inline' })
const theme = computed(() => {
  if (!enabled.value || membership.effects === 'off' || !membership.artReady) return undefined
  const rank = membership.themeIndex
  const level = membership.themeLevel
  if (!level || rank < 0) return undefined
  const finish = memberFinish(level, rank)
  const sky = skyName(finish)
  const near = finish === 5 && membership.closeUp
  const art = memberArt(finish, near)
  // The same rotating disc is projected into both the banner and the sidebar.
  const side = sky === 'galaxy' ? '' : '-side'
  const image = (mode: string, part = '') => 'url("' + artwork['../../assets/member/' + mode + '/' + art + part + '.webp'] + '")'
  return {
    rank, finish, art, sky, view: finish === 5 ? (near ? 'near' : 'wide') : undefined,
    variables: {
      '--vip-tone': memberTone(level),
      '--vip-day': image('day'),
      '--vip-night': image('night'),
      '--vip-day-side': image('day', side),
      '--vip-night-side': image('night', side)
    }
  }
})

// AppSidebar loads membership on console routes. Standalone screens have no sidebar.
if (!props.consoleLayout) {
  watch(() => auth.user?.id, id => {
    if (id && !app.backendModeEnabled && !membership.summary) void membership.refresh()
  }, { immediate: true })
}
</script>

<style>
/* Reserve space before the optional theme arrives. */
.vip-layout .user-console .signal-overview-heading { min-height: clamp(125px, 12.6vw, 202px); }
@media (max-width: 767px) {
  .vip-layout .user-console .signal-overview-heading { min-height: 118px; }
}
@media (min-width: 720px) {
  .member-standalone.vip-layout .plaza-nav { height: clamp(70px, 6.6vw, 98px); }
}

/* Size for the room left by the page title and the actual sidebar width. */
.console-header:has(.member-link) .header-heading { max-width: 32%; }
.console-header:has(.member-link) .header-heading > div { min-width: 0; }
.console-header:has(.member-link) .header-heading :is(h1,p) { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.header-actions:has(.member-link) { flex: 1; justify-content: flex-end; container: member-actions / inline-size; }
@container member-actions (max-width: 920px) {
  .header-docs, .header-plaza { padding-inline: 5px; }
  .header-plaza span, .header-docs span { display: none; }
}
@container member-actions (max-width: 860px) {
  .header-name { display: none; }
}
@container member-actions (max-width: 715px) {
  .member-title { display: none; }
}
@media (max-width: 767px), (min-width: 1024px) and (max-width: 1279px) {
  .header-actions:has(.member-link) { gap: 4px; }
}
@media (max-width: 767px) {
  /* Anchor the details popover to the header when the badge sits next to it. */
  .header-actions:has(.member-link) .header-subscriptions { position: static; }
  .header-actions:has(.member-link) .header-subscriptions > .absolute { right: 8px; max-width: calc(100vw - 16px); }
}
@media (max-width: 639px) {
  [data-vip] .console-header .member-link { font-size: 11px; padding: 5px 7px; }
  .header-actions:has(.member-link) .header-subscriptions > button { padding-inline: 7px; }
}
@media (max-width: 439px) {
  .header-actions:has(.member-link) { gap: 2px; }
  .header-actions:has(.header-subscriptions) .member-link .crest { display: none; }
  .header-actions:has(.header-subscriptions) .member-link { flex-direction: column; gap: 0; line-height: 1.15; }
}
@media (max-width: 374px) {
  .header-actions:has(.member-link) .header-subscriptions > button > div { display: none; }
}

/* The exit action stays accessible when the theme itself is switched off. */
.member-preview {
  position: fixed;
  z-index: 28;
  bottom: 10px;
  left: 50%;
  transform: translateX(-50%);
  padding: 7px 16px;
  border-radius: 20px;
  background: var(--vip-deep, #1c2333);
  border: 1px solid var(--vip-trim, #8292ad);
  color: white;
  box-shadow: 0 3px 12px #0002;
  font-size: 12px;
  white-space: nowrap;
}
.member-preview:hover { text-decoration: underline; }
.console-page > .member-preview {
  position: absolute;
  top: 76px;
  bottom: auto;
  left: 16px;
  transform: none;
}
@media (min-width: 1024px) {
  [data-vip] .daily-link { max-width: 76px; padding-inline: 7px; text-align: center; }
  .console-page > .member-preview {
    position: fixed;
    left: auto;
    right: 10px;
    top: 220px;
    writing-mode: vertical-rl;
    padding: 12px 5px;
  }
}
@media (max-width: 359px) {
  .console-page > .member-preview { padding-inline: 8px; font-size:11px; }
}
.member-standalone > .member-preview { position: relative; display:block; top: 10px; bottom: auto; }

/* The membership panorama runs from the sidebar to the edge of the viewport. */
.immersive-member { position: relative; }
.sky-checkin { position: absolute; z-index: 3; left: clamp(16px, 2.4vw, 40px); top: 20px; }
.immersive-member .daily-link {
  display: flex; flex-direction: row; max-width: none; align-items: center;
  gap: 7px; min-height: 36px; border-radius: 24px; padding: 7px 13px;
  background: #070a1296; color: white; border: 1px solid #ffffff3d;
  backdrop-filter: blur(12px); font-size: 12px; box-shadow: none;
}
.immersive-member .daily-link:hover { background: #111524; }
.immersive-member .daily-link svg { width: 16px; height: 16px; }
.console-page[data-page="/vip"] > .member-preview { display: none; }
@media (max-width: 540px) {
  .sky-checkin { left: 12px; top: 14px; }
  .immersive-member .daily-link { min-height: 40px; padding: 7px 11px; }
  .immersive-member .daily-link span { display: none; }
}
</style>

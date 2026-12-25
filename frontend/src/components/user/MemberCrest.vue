<template>
  <MemberMark v-if="customMark(level)" :icon="level.icon" class="crest" :style="ink" />
  <svg v-else class="crest" :style="ink" :data-finish="finish" viewBox="0 0 32 32" fill="none"
    stroke="currentColor" stroke-width="1.85" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
    <g v-if="finish === 0" transform="rotate(-38 16 16)">
      <circle cx="7" cy="16" r="4" fill="currentColor" />
      <path d="M7 12Q18 11 30 14M10 16H26M7 20Q16 21 24 19" />
    </g>
    <g v-else-if="finish === 1">
      <path d="M23 23A12 12 0 0 1 11 4a12 12 0 1 0 12 19Z" fill="currentColor" fill-opacity=".26" />
      <path d="M23 5v8m-4-4h8"/>
    </g>
    <g v-else-if="finish === 2" transform="rotate(-31 16 16)">
      <circle cx="16" cy="16" r="9" fill="currentColor" fill-opacity=".18" />
      <path d="M24 13c4 .6 7 1.7 7 3 0 4.7-30 4.7-30 0q0-2 7-3" />
    </g>
    <g v-else-if="finish === 3">
      <circle cx="16" cy="16" r="7" fill="currentColor" />
      <path v-for="i in 8" :key="i" :transform="'rotate('+45*i+' 16 16)'" d="M16 2v3" />
    </g>
    <g v-else-if="finish === 4" transform="rotate(-32 16 16)">
      <path d="M17 16C14 9 2 14 3 19c1 8 19 10 25-2M15 16C18 23 30 18 29 13 28 5 10 3 4 15"/>
      <circle cx="16" cy="16" r="2.8" fill="currentColor" />
      <path d="M27 21v5m-2.5-2.5h5" />
    </g>
    <g v-else transform="rotate(-22 16 16)">
      <circle cx="16" cy="16" r="8" fill="#100f15" />
      <path d="M1 17h3C7 17 4 5 16 5S25 17 29 17h2M1 18Q16 23 31 18M5 18h22" />
    </g>
  </svg>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { Level } from '@/api/membership'
import { customMark, memberFinish, memberTone } from '@/utils/memberFinish'
import MemberMark from './MemberMark.vue'

const props = defineProps<{ level: Level; index: number }>()
const finish = computed(() => memberFinish(props.level, props.index))
const ink = computed(() => ({ '--crest-tone': memberTone(props.level) }))
</script>

<style scoped>
.crest { flex: none; aspect-ratio: 1; color: color-mix(in srgb, var(--crest-tone) 80%, #071029); }
.dark .crest { color: color-mix(in srgb, var(--crest-tone) 65%, white); }
</style>

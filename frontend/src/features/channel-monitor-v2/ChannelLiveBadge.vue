<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { liveBadgeClass, type ChannelLiveState } from './channelLiveStatus'

defineProps<{ state: ChannelLiveState; platformLabel?: string }>()
const { t } = useI18n()
</script>

<template>
  <span
    class="badge whitespace-nowrap rounded-md px-1.5 py-0.5 text-[11px] leading-4"
    :class="liveBadgeClass[state]"
    :title="t(`channelMonitorV2.cards.live.${state}`)"
  >
    <span aria-hidden="true" class="h-1.5 w-1.5 shrink-0 rounded-full bg-current" />
    <span><template v-if="platformLabel">{{ platformLabel }} · </template>{{ t(`channelMonitorV2.cards.compactLive.${state}`) }}</span>
  </span>
</template>

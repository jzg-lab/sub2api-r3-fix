<script setup lang="ts">
import ChannelLiveBadge from '@/features/channel-monitor-v2/ChannelLiveBadge.vue'
import { useChannelMonitorFormat } from '@/composables/useChannelMonitorFormat'
import type { PlatformChannelStatus } from '@/features/channel-monitor-v2/channelLiveStatus'

defineProps<{ statuses?: PlatformChannelStatus[]; groupPlatform?: string }>()
const { providerLabel } = useChannelMonitorFormat()
</script>

<template>
  <span v-if="statuses?.length" class="inline-flex max-w-full flex-wrap items-center gap-1 align-middle">
    <ChannelLiveBadge
      v-for="status in statuses" :key="status.platform" :state="status.state"
      :platform-label="status.platform !== groupPlatform || statuses.length > 1 ? providerLabel(status.platform) : undefined"
    />
  </span>
</template>

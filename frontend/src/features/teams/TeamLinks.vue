<script setup lang="ts">
import Icon from '@/components/icons/Icon.vue'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { teamsAPI, type TeamShortcuts } from '@/api/teams'
import { useAuthStore } from '@/stores/auth'
import { money } from './common'
const props = defineProps<{ tab: 'keys' | 'usage' | 'billing' | 'overview' | 'members'; userId?: number }>()
const { t } = useI18n()
const auth = useAuthStore()
const links = ref<TeamShortcuts>()
const admin = computed(() => props.tab === 'members')
const failed = ref(false)
const api = computed(() => teamsAPI(admin.value))
const items = computed(
  () => links.value?.items.filter((i) => props.tab !== 'billing' || i.role === 'owner') || []
)
const label = computed(
  () =>
    ({
      keys: t('teams.keyCount'),
      usage: t('teams.teamUsage'),
      billing: t('teams.fund'),
      overview: t('teams.myTeams'),
      members: t('teams.userTeams')
    })[props.tab]
)
watch(
  () => props.userId,
  async (uid, _, onCleanup) => {
    let cancelled = false
    onCleanup(() => {
      cancelled = true
    })
    links.value = undefined
    failed.value = false
    if (auth.user?.enterprise || auth.isSimpleMode || (admin.value && !uid)) return
    try {
      const result = await api.value.shortcuts(uid)
      if (!cancelled) links.value = result
    } catch {
      // Optional entry points should never block payment or personal key management.
      if (!cancelled) failed.value = true
    }
  },
  { immediate: true }
)
</script>
<template>
  <div
    v-if="(tab === 'overview' && links?.pending) || items.length || (admin && (links || failed))"
    :class="{ 'rounded-xl border border-gray-200 bg-white px-3 py-1.5 dark:border-dark-700 dark:bg-dark-900': tab === 'billing' }"
    class="flex flex-wrap items-center gap-2 text-sm"
  >
    <RouterLink
      v-if="tab === 'overview' && links?.pending"
      to="/teams"
      class="rounded-lg bg-amber-50 px-3 py-2 text-amber-800 dark:bg-amber-500/10 dark:text-amber-300"
    >
      {{ t('teams.pending', { count: links.pending }) }}
    </RouterLink>
    <span v-if="items.length || admin" class="flex items-center gap-2 text-gray-500 dark:text-gray-400" :class="{ 'mr-auto': tab === 'billing' }">
      <Icon v-if="tab === 'billing'" name="users" size="sm" aria-hidden="true" />
      {{ label }}
    </span>
    <span v-if="admin && !items.length">{{ t(failed ? 'teams.failed' : 'teams.none') }}</span>
    <RouterLink
      v-for="item in admin ? items : items.slice(0, 3)"
      :key="item.id"
      :to="{ path: api.path(item.id), query: { tab } }"
      class="max-w-full truncate rounded-md px-2.5 py-1.5 hover:underline"
      :class="tab === 'billing' ? 'font-medium text-gray-800 dark:text-gray-100' : 'bg-primary-50 text-primary-700 dark:bg-primary-500/10 dark:text-primary-300'"
    >
      {{ item.name }}
      <Icon v-if="tab === 'billing'" name="arrowRight" size="sm" class="ml-1 inline-block" aria-hidden="true" />
      <span v-if="admin">
        · {{ t('teams.' + item.role) }} · {{ t('teams.' + item.status) }} · {{ money(item.quota_used) }} /
        {{ item.quota_limit ? money(item.quota_limit) : t('teams.noLimit') }}</span
      >
    </RouterLink>
    <RouterLink
      v-if="!admin && items.length > 3"
      to="/teams"
      class="text-primary-600 dark:text-primary-400"
      >{{ t('teams.all') }}</RouterLink
    >
  </div>
</template>

<template>
  <nav v-if="!auth.isSimpleMode" :aria-label="t('nav.groupsAndSubscriptions')" class="flex flex-wrap gap-1 border-b border-gray-200 dark:border-dark-700">
    <RouterLink
      v-for="link in links"
      :key="link.path"
      :to="link.path"
      class="border-b-2 border-transparent px-3 py-2 text-sm font-medium text-gray-600 hover:text-primary-600 dark:text-gray-300"
      exact-active-class="!border-primary-500 !text-primary-600 dark:!text-primary-400"
    >{{ link.label }}</RouterLink>
  </nav>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAdminSettingsStore, useAuthStore } from '@/stores'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'

const { t } = useI18n()
const auth = useAuthStore()
const settings = useAdminSettingsStore()
const links = computed(() => [
  { path: '/admin/groups', label: t('nav.groupsAndAllowances'), visible: true },
  { path: '/admin/groups/plans', label: t('nav.paymentPlans'), visible: settings.paymentEnabled },
  { path: '/admin/groups/subscriptions', label: t('nav.userSubscriptions'), visible: isFeatureFlagEnabled(FeatureFlags.subscription) }
].filter(link => link.visible))
</script>

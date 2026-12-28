<template>
  <MemberSurface :console-layout="true" :collapsed="sidebarCollapsed">
    <!-- Sidebar -->
    <AppSidebar />

    <!-- Main Content Area -->
    <div
      class="relative min-h-screen transition-all duration-300"
      :class="[sidebarCollapsed ? 'lg:ml-[72px]' : 'lg:ml-64']"
    >
      <!-- Header -->
      <AppHeader />

      <!-- Main Content -->
      <div :class="{ 'lg:pr-20': showActivities && !immersive, 'immersive-member': immersive }">
        <aside v-if="showActivities" :class="immersive ? 'sky-checkin' : 'flex justify-end px-4 pt-2 lg:fixed lg:right-0 lg:top-24 lg:z-20 lg:p-0'">
          <RouterLink to="/activities/checkin" :aria-label="t('dashboard.checkin.title')" active-class="!text-primary-700 dark:!text-primary-300"
            class="daily-link flex items-center gap-2 rounded-xl border border-gray-200 bg-white px-3 py-2 text-sm font-medium shadow-sm hover:text-primary-600 dark:border-dark-700 dark:bg-dark-800 lg:flex-col lg:rounded-r-none lg:py-4">
            <Icon name="gift" size="md" />
            <span>{{ t('dashboard.checkin.title') }}</span>
          </RouterLink>
        </aside>
        <main :class="!immersive && 'p-4 md:p-6 lg:p-8'">
          <slot />
        </main>
      </div>
    </div>
  </MemberSurface>
</template>

<script setup lang="ts">
import '@/styles/onboarding.css'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { computed, onMounted } from 'vue'
import { useAppStore } from '@/stores'
import { useAuthStore } from '@/stores/auth'
import { useOnboardingTour } from '@/composables/useOnboardingTour'
import { useOnboardingStore } from '@/stores/onboarding'
import AppSidebar from './AppSidebar.vue'
import AppHeader from './AppHeader.vue'
import MemberSurface from './MemberSurface.vue'

defineProps<{ immersive?: boolean }>()
const { t } = useI18n()
const route = useRoute()
const showActivities = computed(() => !!authStore.user && !authStore.user.enterprise && !route.meta.requiresAdmin && !route.path.startsWith('/admin/'))
const appStore = useAppStore()
const authStore = useAuthStore()
const sidebarCollapsed = computed(() => appStore.sidebarCollapsed)
const isAdmin = computed(() => authStore.user?.role === 'admin')

const { replayTour } = useOnboardingTour({
  storageKey: isAdmin.value ? 'admin_guide' : 'user_guide',
  autoStart: true
})

const onboardingStore = useOnboardingStore()

onMounted(() => {
  onboardingStore.setReplayCallback(replayTour)
})

defineExpose({ replayTour })
</script>

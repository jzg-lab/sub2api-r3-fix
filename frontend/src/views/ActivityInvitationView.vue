<template>
  <main class="min-h-screen bg-[#f7f6f1] px-4 pb-14 pt-6 text-slate-900 dark:bg-dark-950 dark:text-white sm:px-8">
    <div class="mx-auto max-w-4xl space-y-5">
      <header class="flex items-center justify-between gap-4 px-1 text-sm">
        <RouterLink to="/home" class="flex items-center gap-2 font-semibold">
          <img v-if="app.siteLogo" class="h-7 w-7 rounded-lg" :src="app.siteLogo" alt="" />
          {{ app.siteName }}
        </RouterLink>
        <span class="tracking-wider">{{ t('activities.invitation') }}</span>
      </header>
      <p v-if="failed" role="alert" class="card p-6">{{ t('activities.loadError') }} <button class="underline" @click="load">{{ t('activities.retry') }}</button></p>
      <p v-else-if="loading" class="py-24 text-center" role="status">{{ t('activities.loading') }}</p>
      <p v-else-if="!item || !valid" class="card p-6">{{ t('activities.badInvite') }}</p>
      <template v-else>
        <ActivityCard :item="item">
          <RouterLink v-if="auth.isAuthenticated" class="accept" :to="'/activities?campaign=' + item.id">{{ t('activities.seeCenter') }}</RouterLink>
          <RouterLink v-else-if="ready && item.phase === 'active' && invite" class="accept" :to="{ path: '/register', query: { ...invite } }">{{ t('activities.join') }} <Icon name="arrowRight" size="sm" /></RouterLink>
        </ActivityCard>
        <section class="card space-y-4 p-5 sm:p-8">
          <h1 class="text-xl font-semibold">{{ t('activities.view') }}</h1>
          <p v-if="auth.isAuthenticated" class="text-sm">{{ t('activities.newOnly') }}</p>
          <p v-else-if="!ready" class="text-sm text-amber-700 dark:text-amber-300">{{ t('activities.notReady') }}</p>
          <RewardRules :item="item" />
          <p class="text-xs leading-relaxed text-gray-500 dark:text-dark-300">{{ t('activities.consent') }}</p>
        </section>
      </template>
    </div>
  </main>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore, useAuthStore } from '@/stores'
import { activityAPI, type Activity } from '@/api/activities'
import { activityInvite } from '@/features/activities/format'
import ActivityCard from '@/features/activities/ActivityCard.vue'
import RewardRules from '@/features/activities/RewardRules.vue'
import Icon from '@/components/icons/Icon.vue'

const { t } = useI18n()
const app = useAppStore()
const auth = useAuthStore()
const route = useRoute()
const invite = computed(() => activityInvite(route.params.id, route.params.code))
const item = ref<Activity>()
const valid = ref(false)
const ready = ref(false)
const failed = ref(false)
const loading = ref(false)
let version = 0

async function load() {
  const request = ++version
  const details = invite.value
  item.value = undefined
  failed.value = valid.value = loading.value = false
  if (!details) return
  loading.value = true
  try {
    const [data, settings] = await Promise.all([
      activityAPI.landing(details.activity_id, details.activity_code), app.fetchPublicSettings()
    ])
    if (request !== version) return
    item.value = data.item
    valid.value = data.valid
    ready.value = !!(settings?.registration_enabled && settings?.email_verify_enabled)
  } catch (error) {
    if (request !== version) return
    failed.value = (error as { reason?: string }).reason !== 'ACTIVITY_MISSING'
  } finally { if (request === version) loading.value = false }
}
watch(invite, load, { immediate: true })
</script>

<style scoped>
.accept { display: inline-flex; align-items: center; gap: .75rem; background: linear-gradient(110deg, #ffe9b7, #edc27a); color: #281e14; padding: 11px 20px; font-size: .9rem; font-weight: 600; border-radius: .75rem; margin-top: 1.4rem; }
</style>

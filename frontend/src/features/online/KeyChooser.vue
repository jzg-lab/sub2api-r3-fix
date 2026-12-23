<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { keysAPI } from '@/api/keys'
import { useAuthStore } from '@/stores/auth'
import type { ApiKey } from '@/types'

defineProps<{ disabled?: boolean }>()
const selected = defineModel<ApiKey | null>({ required: true })
const auth = useAuthStore()
const { t } = useI18n()
const keys = ref<ApiKey[]>([])
const loading = ref(false)
const failed = ref(false)
const more = ref(false)
let next = 1
let controller: AbortController
async function load() {
  const { signal } = controller
  loading.value = true
  failed.value = false
  try {
    const page = await keysAPI.list(next, 100, { status: 'active' }, { signal })
    if (signal.aborted) return
    keys.value.push(
      ...page.items.filter(
        (k) =>
          k.user_id === auth.user?.id &&
          k.status === 'active' &&
          k.key &&
          (!k.expires_at || Date.parse(k.expires_at) > Date.now()) &&
          (!k.quota || k.quota_used < k.quota)
      )
    )
    more.value = next < page.pages
    next++
  } catch {
    if (!signal.aborted) failed.value = true
  } finally {
    if (!signal.aborted) loading.value = false
  }
}
watch(
  () => auth.user?.id,
  (id, _, cleanup) => {
    keys.value = []
    selected.value = null
    next = 1
    more.value = false
    controller = new AbortController()
    cleanup(() => controller.abort())
    if (id) void load()
  },
  { immediate: true }
)
function keyLabel(k: ApiKey) {
  const subscription = k.billing_source
    ? k.billing_source === 'subscription'
    : ['subscription', 'legacy_route'].includes(k.group?.subscription_type ?? '')
  const funding = k.billing_source === 'activity' ? t('activities.keySource') : subscription
    ? t('keys.billingSubscription') + (k.billing_subscription_id ? ' #' + k.billing_subscription_id : '')
    : t('keys.billingBalance')
  return [k.name, k.group?.name, (k.group_ids?.length || 0) > 1 ? t('keys.smartRouting') : '', funding]
    .filter(Boolean)
    .join(' · ')
}
function choose(event: Event) {
  selected.value = keys.value.find((k) => k.id === Number((event.target as HTMLSelectElement).value)) ?? null
}
</script>

<template>
  <div class="flex min-w-0 flex-wrap items-center gap-1">
    <select
      v-if="loading || keys.length"
      class="input min-w-0 flex-1 truncate !py-2 text-sm"
      :value="selected?.id ?? ''"
      :aria-label="t('online.key')"
      :title="selected ? keyLabel(selected) : t('online.key')"
      :disabled="disabled || loading"
      @change="choose"
    >
      <option value="">{{ loading ? t('common.loading') : t('online.key') }}</option>
      <option v-for="key in keys" :key="key.id" :value="key.id">{{ keyLabel(key) }}</option>
    </select>
    <button v-if="failed || more" class="text-sm underline" :disabled="loading || disabled" @click="load">
      {{ t(failed ? 'common.tryAgain' : 'qualityTest.moreKeys') }}
    </button>
    <RouterLink v-else-if="!loading && !keys.length" to="/keys" class="text-sm underline">{{
      t('qualityTest.createKey')
    }}</RouterLink>
  </div>
</template>

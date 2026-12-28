<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import EnterpriseStatement from './EnterpriseStatement.vue'
import { enterpriseAPI, type EnterpriseAccount } from '@/api/enterprise'
import { buildApiUrl } from '@/api/client'
import { useClipboard } from '@/composables/useClipboard'
import { useAuthStore } from '@/stores/auth'

const { t, locale } = useI18n()
const route = useRoute()
const auth = useAuthStore()
const { copyToClipboard } = useClipboard()
const section = computed(() => String(route.params.section || 'overview'))
const account = ref<EnterpriseAccount>()
const statement = ref<InstanceType<typeof EnterpriseStatement>>()
const secret = ref('')
const confirm = ref<'rotate' | 'revoke'>()
const error = ref('')
const busy = ref(false)
const base = new URL(buildApiUrl('/partner'), window.location.origin).href
const example = 'curl -H "Authorization: Bearer $DATA_KEY" "' + base + '/usage?cursor=0&limit=100"'
const endpoints = [
  ['/account', 'accountDoc'], ['/pricing', 'priceDoc'], ['/keys', 'keyDoc'],
  ['/usage', 'usageDoc'], ['/usage/summary', 'summaryDoc'], ['/credits', 'creditDoc']
]
let revision = 0
async function load() {
  const request = ++revision
  busy.value = true
  error.value = ''
  try {
    const data = await enterpriseAPI.account()
    if (request === revision && data.user_id === auth.user?.id) account.value = data
  } catch { if (request === revision) error.value = t('enterprise.retry') }
  finally { if (request === revision) busy.value = false }
}
watch([section, () => auth.user?.id], () => {
  secret.value = ''
  confirm.value = undefined
  account.value = undefined
  if (section.value === 'billing') {
    ++revision
    error.value = ''
    busy.value = false
  } else void load()
}, { immediate: true })
async function changeToken(issue: boolean) {
  if (busy.value || !account.value) return
  busy.value = true
  error.value = secret.value = ''
  confirm.value = undefined
  const request = revision
  try {
    const token = issue ? await enterpriseAPI.issue() : await enterpriseAPI.revoke()
    if (request !== revision) return
    secret.value = token || ''
    account.value.has_token = issue
  } catch { if (request === revision) error.value = t('enterprise.error') }
  finally { if (request === revision) busy.value = false }
}
</script>

<template>
  <AppLayout>
    <div class="mx-auto max-w-5xl space-y-6 text-gray-900 dark:text-gray-100">
      <header class="flex items-center justify-between gap-2">
        <h1 class="text-2xl font-semibold">{{ t('enterprise.' + section) }}</h1>
        <button class="btn btn-secondary" :disabled="busy" @click="statement ? statement.reload() : load()"><Icon name="refresh" size="sm" /> {{ t('common.refresh') }}</button>
      </header>
      <p v-if="error" class="text-red-600 dark:text-red-400" role="alert">{{ error }}</p>
      <p v-if="busy && !account" role="status">{{ t('common.loading') }}</p>
      <EnterpriseStatement v-if="section === 'billing'" :key="auth.user?.id" ref="statement" />
      <template v-else-if="account">
        <template v-if="section === 'overview'">
          <section class="plaque">
            <svg class="engraving" aria-hidden="true" viewBox="-220 -220 440 440" fill="none" stroke="currentColor">
              <ellipse v-for="i in 48" :key="i" :transform="'rotate(' + i * 7.5 + ')'" cx="50" rx="156" ry="83" stroke-width=".65" />
              <circle r="95" /><circle r="90" /><circle r="205" />
              <path d="M0 -64 L15 -15 L64 0 L15 15 L0 64 L-15 15 L-64 0 L-15 -15 Z" />
              <path d="M0 -64 L0 0 L15 -15 M64 0 H0 L15 15 M0 64 V0 L-15 15 M-64 0 H0 L-15 -15" />
            </svg>
            <div class="relative">
              <div class="flex items-center gap-2 text-sm text-[#e6cc92]"><Icon name="shield" size="md" />{{ t('enterprise.badge') }} · ENT {{ String(account.user_id).padStart(6, '0') }}</div>
              <h2 class="mb-2 mt-5 break-words font-serif text-2xl tracking-wide sm:text-4xl">{{ account.name }}</h2>
              <p class="text-sm text-slate-300">{{ t('enterprise.since') }} {{ new Date(account.created_at).toLocaleDateString(locale) }}</p>
              <dl class="mt-9 flex flex-wrap gap-x-12 gap-y-4 text-sm sm:mt-14">
                <div><dt>{{ t('enterprise.balance') }}</dt><dd class="mt-1 break-all text-2xl tabular-nums">${{ Number(account.balance).toLocaleString(locale, { maximumFractionDigits: 8 }) }}</dd></div>
                <div><dt>{{ t('enterprise.rate') }}</dt><dd class="mt-1 text-2xl text-[#efcf8c]">+{{ account.bonus_rate }}%</dd></div>
              </dl>
            </div>
          </section>
          <section class="space-y-3">
            <h2 class="text-lg font-semibold">{{ t('enterprise.terms') }}</h2>
            <p class="text-sm leading-6 text-gray-600 dark:text-gray-300">{{ t('enterprise.termsInfo') }}</p>
            <div class="card divide-y divide-gray-200 px-5 dark:divide-dark-700">
              <div v-for="g in account.groups" :key="g.id" class="flex items-center justify-between gap-3 py-4">
                <span class="break-all">{{ g.name }}</span>
                <span class="font-mono">{{ g.rate_multiplier }}×</span>
              </div>
              <p v-if="!account.groups.length" class="py-4">{{ t('enterprise.noGroup') }}</p>
            </div>
          </section>
        </template>
        <template v-else>
          <section class="card space-y-4 p-5 sm:p-7">
            <p class="text-sm leading-6">{{ t(account.api_enabled ? 'enterprise.apiIntro' : 'enterprise.disabled') }}</p>
            <div v-if="account.api_enabled" class="flex flex-wrap gap-3">
              <button v-if="!account.has_token" class="btn btn-primary" :disabled="busy" @click="changeToken(true)">{{ t('enterprise.issue') }}</button>
              <template v-else>
                <button class="btn btn-secondary" :disabled="busy" @click="confirm = 'rotate'">{{ t('enterprise.rotate') }}</button>
                <button class="btn btn-secondary text-red-600 dark:text-red-400" :disabled="busy" @click="confirm = 'revoke'">{{ t('enterprise.revoke') }}</button>
              </template>
            </div>
          </section>
          <section class="space-y-4 text-sm">
            <h2 class="text-lg font-semibold">{{ t('enterprise.docs') }}</h2>
            <code class="block break-all">{{ base }}</code>
            <dl class="divide-y divide-gray-200 dark:divide-dark-700">
              <div v-for="[path, label] in endpoints" :key="path" class="grid gap-1 py-3 sm:grid-cols-[14rem_1fr]"><dt class="font-mono">GET {{ path }}</dt><dd>{{ t('enterprise.' + label) }}</dd></div>
            </dl>
            <h3 class="font-semibold">{{ t('enterprise.example') }}</h3>
            <pre class="whitespace-pre-wrap break-all rounded-xl bg-slate-950 p-4 text-slate-100">{{ example }}</pre>
            <p class="leading-6">{{ t('enterprise.syncInfo') }}</p>
            <p class="leading-6">{{ t('enterprise.timeInfo') }}</p>
            <p class="leading-6">{{ t('enterprise.refs') }}</p>
          </section>
        </template>
      </template>
      <BaseDialog :show="!!secret" :title="t('enterprise.api')" width="narrow" @close="secret = ''">
        <p>{{ t('enterprise.once') }}</p>
        <code class="my-4 block select-all break-all">{{ secret }}</code>
        <div class="flex justify-end gap-2"><button class="btn btn-secondary" @click="secret = ''">{{ t('common.close') }}</button><button class="btn btn-primary" @click="copyToClipboard(secret)">{{ t('common.copy') }}</button></div>
      </BaseDialog>
      <BaseDialog :show="!!confirm" :title="t('enterprise.' + (confirm || 'api'))" width="narrow" @close="confirm = undefined">
        <p>{{ t('enterprise.warning') }}</p>
        <div class="mt-5 flex justify-end gap-2"><button class="btn btn-secondary" @click="confirm = undefined">{{ t('common.cancel') }}</button><button v-if="confirm" class="btn btn-primary" @click="changeToken(confirm === 'rotate')">{{ t('enterprise.' + confirm) }}</button></div>
      </BaseDialog>
    </div>
  </AppLayout>
</template>

<style scoped>
.plaque {
  position: relative;
  isolation: isolate;
  overflow: hidden;
  padding: clamp(1.5rem, 4vw, 3rem);
  color: #faf6ea;
  background: linear-gradient(117deg, #101c2f 15%, #21344a 67%, #0d192c);
  border-radius: 1.25rem;
  box-shadow: inset 0 0 0 1px #e9c88452;
}
.plaque::before {
  content: '';
  position: absolute;
  inset: 8px;
  border: 1px solid #e9c88438;
  border-radius: .85rem;
}
.engraving { position: absolute; top: 50%; right: -4%; width: 45%; transform: translateY(-50%); color: #daba7a; opacity: .6 }
.plaque > div { max-width: 65% }
@media (max-width: 640px) {
  .engraving { width: 92%; right: -34%; opacity: .16 }
  .plaque > div { max-width: 100% }
}
</style>

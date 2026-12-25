<template>
  <AppLayout>
    <div class="mx-auto max-w-6xl space-y-5 text-gray-900 dark:text-gray-100">
      <div class="flex flex-wrap items-center gap-2 border-b border-gray-200 dark:border-dark-700">
        <button v-for="key in tabs" :key="key" class="border-b-2 px-3 py-3 text-sm font-semibold"
          :class="tab === key ? 'border-primary-500 text-primary-600 dark:text-primary-300' : 'border-transparent'"
          :aria-pressed="tab === key" @click="tab = key">{{ t('membership.' + key) }}</button>
      </div>
      <p v-if="error" role="alert" class="text-sm text-red-600">{{ error }} <button class="btn btn-secondary" :disabled="busy" @click="load(1, true)">{{ t('common.refresh') }}</button></p>
      <p v-if="message" role="status" class="text-sm text-emerald-600">{{ message }}</p>
      <form v-if="draft && tab !== 'members'" class="space-y-5" @submit.prevent="preview">
        <fieldset :disabled="busy" class="min-w-0 space-y-4">
          <template v-if="tab === 'levels'">
            <div class="flex flex-wrap items-center justify-between gap-3">
              <h2 class="text-lg font-semibold">{{ t('membership.benefitsTitle') }}</h2>
              <button type="button" class="btn btn-secondary" :disabled="draft.config.levels.length >= 50" @click="addLevel">+ {{ t('membership.add') }}</button>
            </div>
            <p class="text-sm leading-6 text-gray-500 dark:text-gray-400">{{ t('membership.adminRules') }}</p>
            <div class="card divide-y divide-gray-200 dark:divide-dark-700">
              <div v-for="(level,i) in draft.config.levels" :key="level.id" class="space-y-3 p-4 sm:p-5">
                <div class="flex flex-wrap items-center gap-3">
                  <MemberCrest :level="level" :index="i" class="w-10" />
                  <strong class="break-all">VIP {{ i }} · {{ memberName(level, t) }}</strong>
                  <span class="text-sm text-gray-500 dark:text-gray-400">{{ t('membership.count', { count: data?.counts?.[level.id] ?? 0 }) }}</span>
                  <button v-if="i > 0" class="ml-auto text-sm text-red-600 dark:text-red-400" type="button" @click="draft.config.levels.splice(i,1)">{{ t('membership.remove') }}</button>
                </div>
                <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
                  <label>{{ t('membership.level') }}<input v-model.trim="level.name" class="input" maxlength="40" required /></label>
                  <label>{{ t('membership.threshold') }} ($)<input v-model.number="level.threshold" class="input" type="number" :disabled="!i" :min="i ? Math.round(Number(draft.config.levels[i-1].threshold) * 100 + 1) / 100 : 0" step="0.01" max="100000000000" required /></label>
                  <label>{{ t('membership.reward') }} ($)<input v-model.number="level.reward" class="input" type="number" :disabled="!i" step="0.01" min="0" max="1000000000" required /></label>
                  <label>{{ t('membership.rate') }} (%)<input v-model.number="level.rate" class="input" type="number" step="0.01" min="0" max="100" required /></label>
                </div>
                <div class="flex flex-wrap items-center gap-3">
                  <input v-model="level.color" type="color" :aria-label="t('membership.color')" class="h-9 w-12 cursor-pointer rounded" />
                  <select v-model="level.icon" class="input !w-auto" :aria-label="t('membership.icon')">
                    <option v-for="icon in ['star','crown','diamond','shield']" :key="icon" :value="icon">{{ t('membership.'+icon) }}</option>
                  </select>
                  <input v-model="level.note" class="input min-w-32 flex-1" :placeholder="t('membership.note')" :aria-label="t('membership.note')" maxlength="200" />
                </div>
              </div>
            </div>
            <label class="block">{{ t('membership.description') }}<textarea v-model="draft.config.description" class="input" rows="3" maxlength="1000" /></label>
          </template>
          <template v-else>
            <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('membership.menuHint') }}</p>
            <section v-for="group in menuGroups.filter(g => inGroup(g).length)" :key="group" class="card p-4">
              <h2 class="mb-2 font-semibold">{{ t('membership.'+group) }}</h2>
              <div v-for="(m,i) in inGroup(group)" :key="m.path" class="flex flex-wrap items-center gap-2 border-t border-gray-100 py-2 dark:border-dark-700">
                <label class="flex flex-1 items-center gap-3">
                  <input type="checkbox" :checked="!m.hidden" @change="m.hidden = !m.hidden" />
                  {{ labels.get(m.path) }}
                </label>
                <select v-model="m.group" class="input !w-auto" :aria-label="t('membership.menu')">
                  <option v-for="g in menuGroups" :key="g" :value="g">{{ t('membership.'+g) }}</option>
                </select>
                <button type="button" :aria-label="t('membership.up')" class="btn btn-secondary" :disabled="!i" @click="move(m, -1)">↑</button>
                <button type="button" :aria-label="t('membership.down')" class="btn btn-secondary" :disabled="i === inGroup(group).length - 1" @click="move(m, 1)">↓</button>
              </div>
            </section>
          </template>
        </fieldset>
        <div class="card sticky bottom-2 z-10 flex flex-wrap items-center justify-end gap-3 p-3">
          <button class="btn btn-secondary" type="button" :disabled="busy" @click="reset">{{ t('membership.reset') }}</button>
          <button class="btn btn-primary" :disabled="busy">{{ t('membership.preview') }}</button>
        </div>
      </form>
      <template v-if="data && tab === 'members'">
        <form class="flex gap-2" @submit.prevent="load(1)">
          <input v-model="search" class="input max-w-sm" :placeholder="t('membership.search')" maxlength="255" />
          <button class="btn btn-primary" :disabled="busy">{{ t('common.search') }}</button>
        </form>
        <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('membership.assignHint') }}</p>
        <div class="card divide-y divide-gray-200 dark:divide-dark-700">
          <div v-for="user in data.items" :key="user.id" class="grid items-center gap-3 p-4 sm:grid-cols-[1.2fr_1fr_1fr]">
            <div class="min-w-0 break-words text-sm"><strong>{{ user.email }}</strong><p>#{{ user.id }} · {{ displayName(user.level) }}</p></div>
            <div class="text-sm tabular-nums">{{ t('membership.lifetime') }} ${{ user.total.toLocaleString(locale,{maximumFractionDigits:8}) }}
              <p class="text-xs text-gray-500 dark:text-gray-400">{{ gap(user.total) }}</p>
            </div>
            <select :value="user.manual_level || ''" :aria-label="t('membership.assigned')" class="input" :disabled="busy" @change="assign(user, $event)">
              <option value="">{{ t('membership.auto') }}</option>
              <option v-for="l in data.config.levels" :key="l.id" :value="l.id">{{ memberName(l, t) }}</option>
            </select>
          </div>
          <div class="flex items-center justify-end gap-3 p-4 text-sm">
            {{ t('membership.count', {count: data.total}) }}
            <button class="btn btn-secondary" :disabled="busy || page <= 1" @click="load(page - 1)">{{ t('membership.prev') }}</button>
            {{ page }}
            <button class="btn btn-secondary" :disabled="busy || page * 20 >= data.total" @click="load(page + 1)">{{ t('membership.more') }}</button>
          </div>
        </div>
      </template>
      <BaseDialog :show="affected !== undefined" :title="t('membership.preview')" width="narrow" @close="affected = undefined">
        <p>{{ t('membership.impact', { count: affected }) }}</p>
        <p class="my-4 text-sm text-gray-500 dark:text-gray-400">{{ t('membership.warning') }}</p>
        <button class="btn btn-primary" :disabled="busy" @click="save">{{ t('membership.confirm') }}</button>
      </BaseDialog>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import MemberCrest from '@/components/user/MemberCrest.vue'
import { membershipAPI, menuGroups, type MemberList, type Rules, type MenuRule, type MenuGroup } from '@/api/membership'
import { codeShop } from '@/utils/recharge'
import { memberName } from '@/utils/memberFinish'
import { menuRules, userMenu } from '@/utils/memberMenu'
import { useAppStore, useAuthStore } from '@/stores'
import { useMembershipStore } from '@/stores/membership'

const { t, locale } = useI18n()
const app = useAppStore()
const auth = useAuthStore()
const store = useMembershipStore()
const tabs = ['levels', 'members', 'menu'] as const
const tab = ref<typeof tabs[number]>('levels')
const data = ref<MemberList>()
const draft = ref<Rules>()
const affected = ref<number>()
const page = ref(1)
const search = ref('')
const busy = ref(false)
const message = ref('')
const error = ref('')
const entries = computed(() => userMenu(app.cachedPublicSettings, auth.isSimpleMode, t))
const labels = computed(() => new Map(entries.value.map(i => [i.path, i.label])))
function reset() {
  if (!data.value) return
  const {config, revision} = data.value
  const menu = menuRules(entries.value, config.menu)
  // Do not erase an existing preference when a site feature is temporarily disabled.
  const shop = codeShop(app.cachedPublicSettings)
  const inactive = config.menu.filter(m => !labels.value.has(m.path) && m.path !== '/batch-image'
    && (!m.path.startsWith('/custom/') || (shop && m.path === '/custom/' + shop.id)))
  draft.value = JSON.parse(JSON.stringify({config: {...config, menu: [...menu, ...inactive]}, revision}))
}
async function load(target = 1, discard = false) {
  busy.value = true
  error.value = ''
  try {
    const [result] = await Promise.all([membershipAPI.list(target, search.value), app.fetchPublicSettings()])
    data.value = result
    page.value = target
    if (!draft.value || discard) reset()
  } catch { error.value = t('membership.error') }
  finally { busy.value = false }
}
function inGroup(g: MenuGroup) { return draft.value?.config.menu.filter(m => m.group === g && labels.value.has(m.path)) ?? [] }
function move(item: MenuRule, by: number) {
  const menu = draft.value!.config.menu
  const visible = inGroup(item.group)
  const other = visible[visible.indexOf(item) + by]
  if (!other) return
  const a = menu.indexOf(item), b = menu.indexOf(other)
  menu[a] = other
  menu[b] = item
}
function addLevel() {
  const levels = draft.value!.config.levels
  levels.push({ id: Array.from(crypto.getRandomValues(new Uint32Array(4)), v => v.toString(16)).join('-'), name: 'VIP ' + levels.length, threshold: levels[levels.length - 1].threshold + 1000,
    rate: 0, reward: 0, note: '', color: '#5271bd', icon: 'star' })
}
function displayName(id: string) {
  const level = data.value?.config.levels.find(item => item.id === id)
  return level ? memberName(level, t) : ''
}
function gap(total: number) {
  const next = data.value?.config.levels.find(l => l.threshold > total)
  return next ? t('membership.gap', { amount: '$' + (next.threshold - total).toLocaleString(locale.value,{maximumFractionDigits:8}), name: memberName(next, t) }) : t('membership.top')
}
async function preview() {
  if (!draft.value || busy.value) return
  message.value = error.value = ''
  busy.value = true
  try { affected.value = (await membershipAPI.preview(draft.value)).affected }
  catch { error.value = t('membership.invalid') }
  finally { busy.value = false }
}
async function save() {
  if (!draft.value || busy.value) return
  busy.value = true
  try {
    await membershipAPI.save(draft.value)
    message.value = t('membership.saved')
    void store.refresh()
    await load(page.value, true)
  } catch { error.value = t('membership.invalid') }
  finally { affected.value = undefined; busy.value = false }
}
async function assign(user: MemberList['items'][number], event: Event) {
  if (!data.value) return
  const select = event.target as HTMLSelectElement
  busy.value = true
  message.value = error.value = ''
  try {
    await membershipAPI.assign(user.id, select.value, data.value.revision)
    message.value = t('membership.saved')
    void store.refresh()
    await load(page.value)
  } catch {
    select.value = user.manual_level || ''
    error.value = t('membership.error')
  } finally { busy.value = false }
}
onMounted(() => load())
</script>
<style scoped>
label { @apply text-sm font-medium; }
label .input { @apply mt-1; }
</style>

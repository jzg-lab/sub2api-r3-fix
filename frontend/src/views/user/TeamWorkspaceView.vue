<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import { teamsAPI, type Ledger, type Page, type TeamMember, type Workspace, type TeamKey } from '@/api/teams'
import TeamProfileFields from '@/features/teams/TeamProfileFields.vue'
import TeamActions from '@/features/teams/TeamActions.vue'
import TeamPager from '@/features/teams/TeamPager.vue'
import '@/styles/user-console.css'
import TeamMark from '@/features/teams/TeamMark.vue'
import TeamWallet from '@/features/teams/TeamWallet.vue'
import TeamActivity from '@/features/teams/TeamActivity.vue'
import { errorText, money, profile } from '@/features/teams/common'
import { formatDateTime } from '@/utils/format'
import '@/features/teams/teams.css'

const route = useRoute()
const { t } = useI18n()
const auth = useAuthStore()
const app = useAppStore()
const admin = computed(() => !!route.meta.requiresAdmin)
const api = computed(() => teamsAPI(admin.value))
const team = ref<Workspace>()
const dialog = ref<InstanceType<typeof TeamActions>>()
const tabs = [
  ['overview', 'grid', 'overview'],
  ['members', 'users', 'compactMembers'],
  ['keys', 'key', 'compactKeys'],
  ['usage', 'chart', 'compactUsage'],
  ['billing', 'creditCard', 'compactBilling'],
  ['settings', 'cog', 'compactSettings']
] as const
const tab = ref<string>('overview')
const manager = computed(() => !!team.value && team.value.my_role !== 'member')
const owner = computed(() => team.value?.my_role === 'owner')
const visibleTabs = computed(() => tabs.filter(([name]) => name !== 'billing' || manager.value))
const writable = computed(
  () => !!team.value && !team.value.deleted_at && (admin.value || team.value.status === 'active')
)
const canCreate = computed(
  () => writable.value && !admin.value && (manager.value || team.value?.allow_member_key_creation)
)
const canInvite = computed(() => writable.value && manager.value && !admin.value)
const draft = ref(profile())
const error = ref('')
const saving = ref(false)
const ledger = ref<Page<Ledger>>()
const periods = computed(() => [
  { label: 'today', used: team.value?.daily_usage_usd, limit: team.value?.daily_limit_usd },
  { label: 'month', used: team.value?.monthly_usage_usd, limit: team.value?.monthly_limit_usd }
])
const ledgerError = ref('')
const page = ref(1)
const refreshing = ref(false)
const memberSearch = ref('')
const filteredMembers = computed(() => {
  const q = memberSearch.value.toLowerCase()
  return team.value?.members.filter((m) =>
    [m.username, m.email, String(m.user_id)].some((v) => v?.toLowerCase().includes(q))
  )
})
const percent = (value: number, limit: number) => Math.min(100, (100 * value) / limit) + '%'
const search = ref('')
const status = ref('')
const group = ref('')
const keys = computed(() =>
  team.value?.keys.filter(
    (k) =>
      k.name.toLowerCase().includes(search.value.toLowerCase()) &&
      (!status.value || k.status === status.value) &&
      (!group.value || k.group_name === group.value)
  )
)
const member = (id: number) => team.value?.members.find((m) => m.user_id === id)
const label = (id: number) => member(id)?.username || '#' + id
function canManage(m?: TeamMember) {
  return (
    writable.value &&
    m &&
    m.role !== 'owner' &&
    (admin.value || owner.value || (team.value?.my_role === 'admin' && m.role === 'member'))
  )
}
function canEdit(k: TeamKey) {
  return !admin.value && (k.user_id === auth.user?.id ? canCreate.value : canManage(member(k.user_id)))
}
let sequence = 0
async function load() {
  const current = ++sequence
  refreshing.value = true
  error.value = ''
  try {
    const value = await api.value.get(Number(route.params.id))
    if (current !== sequence) return
    team.value = value
    draft.value = profile(value)
    if (!visibleTabs.value.some(([name]) => name === tab.value)) tab.value = 'overview'
  } catch (e) {
    if (current === sequence) error.value = errorText(e, t('teams.failed'))
  } finally {
    if (current === sequence) refreshing.value = false
  }
}
watch(
  () => [route.path, route.query?.tab],
  () => {
    team.value = undefined
    tab.value = String(route.query?.tab || 'overview')
    memberSearch.value = search.value = status.value = group.value = ''
    page.value = 1
    void load()
  },
  { immediate: true }
)
let ledgerSeq = 0
watch([team, page, tab], async () => {
  const seq = ++ledgerSeq
  if (!team.value || tab.value !== 'billing' || !manager.value) return
  ledger.value = undefined
  ledgerError.value = ''
  try {
    const value = await api.value.ledger(team.value.id, page.value)
    if (seq === ledgerSeq) ledger.value = value
  } catch (e) {
    if (seq === ledgerSeq) ledgerError.value = errorText(e, t('teams.failed'))
  }
})
async function save() {
  if (saving.value || !team.value) return
  saving.value = true
  try {
    await api.value.save(team.value.id, profile(draft.value))
    app.showSuccess(t('teams.done'))
    await load()
  } catch (e) {
    app.showError(errorText(e, t('teams.failed')))
  } finally {
    saving.value = false
  }
}
</script>
<template>
  <AppLayout class="user-console-page">
    <div class="team-page user-console">
      <p v-if="error" role="alert" class="team-caution">
        {{ error }} <button class="team-link" @click="load">{{ t('teams.retry') }}</button>
      </p>
      <div
        v-if="!team && !error"
        class="team-panel h-36 animate-pulse motion-reduce:animate-none"
        aria-busy="true"
      ></div>
      <template v-if="team">
        <header class="team-line workspace-top">
          <div class="team-identity">
            <RouterLink :to="api.root" class="team-back" :aria-label="t('teams.all')" :title="t('teams.all')">
              <Icon name="chevronLeft" size="md" />
            </RouterLink>
            <TeamMark :id="team.id" />
            <div class="min-w-0">
              <div class="team-bar">
                <h1 :title="team.name">{{ team.name }}</h1>
                <span class="team-pill">{{ t('teams.' + team.my_role) }}</span>
                <span :class="team.status === 'active' ? 'team-live' : 'team-caution'">{{
                  t('teams.' + (team.deleted_at ? 'deleted' : team.status))
                }}</span>
              </div>
              <p class="team-muted mt-1">
                <span class="mr-2">#{{ team.id }}</span
                >{{ admin ? team.owner : team.description }}
              </p>
            </div>
          </div>
          <div class="team-bar workspace-actions">
            <button
              class="team-refresh"
              :title="t('teams.refresh')"
              :aria-label="t('teams.refresh')"
              :disabled="refreshing"
              @click="load"
            >
              <Icon
                name="refresh"
                size="sm"
                :class="{ 'animate-spin motion-reduce:animate-none': refreshing }"
              />
            </button>
            <button
              v-if="admin && writable"
              class="btn btn-secondary"
              @click="dialog?.open(team.status === 'active' ? 'disable' : 'enable')"
            >
              {{ t(team.status === 'active' ? 'teams.disable' : 'teams.enable') }}
            </button>
            <button
              v-if="canInvite && (tab === 'overview' || tab === 'members')"
              class="btn btn-secondary"
              @click="dialog?.open('invite')"
            >
              <Icon name="userPlus" size="sm" />{{ t('teams.invite') }}
            </button>
            <button
              v-if="canCreate && (tab === 'overview' || tab === 'keys')"
              class="btn btn-primary"
              @click="dialog?.open('newKey')"
            >
              <Icon name="plus" size="sm" />{{ t('teams.newKey') }}
            </button>
          </div>
        </header>
        <nav class="team-tabs" :aria-label="t('teams.workspace')">
          <button
            v-for="[name, icon, short] in visibleTabs"
            :key="name"
            :aria-label="t('teams.' + name)"
            :aria-pressed="tab === name"
            @click="tab = name"
          >
            <Icon :name="icon" size="sm" />
            <span class="long-tab">{{ t('teams.' + name) }}</span>
            <span class="short-tab">{{ t('teams.' + short) }}</span>
          </button>
        </nav>
        <p v-if="team.status === 'disabled' && !admin" class="team-caution">{{ t('teams.disabledHint') }}</p>
        <template v-if="tab === 'overview'">
          <div class="team-snapshot">
            <TeamWallet :team="team" :manager="manager" @enter="tab = manager ? 'billing' : 'usage'">
              <button v-if="owner && writable" @click="dialog?.open('deposit')">
                {{ t('teams.addFunds') }}
              </button>
              <button v-if="admin && writable" @click="dialog?.open('admin_adjust')">
                {{ t('teams.admin_adjust') }}
              </button>
            </TeamWallet>
            <button class="team-panel resource" :aria-label="t('teams.showMembers')" @click="tab = 'members'">
              <span class="resource-caption">
                <span class="resource-icon"><Icon name="users" size="md" /></span>
                {{ t('teams.people') }} <Icon name="chevronRight" size="sm" />
              </span>
              <span class="resource-number"
                >{{ team.member_count }} <small>/ {{ team.max_members }}</small></span
              >
              <span class="avatar-stack">
                <span
                  v-for="m in team.members.slice(0, 4)"
                  :key="m.user_id"
                  class="member-avatar"
                  :title="m.username"
                  :data-color="m.user_id % 5"
                  >{{ Array.from(m.username)[0] }}</span
                >
                <span v-if="team.member_count > 4" class="member-avatar">+{{ team.member_count - 4 }}</span>
              </span>
            </button>
            <button class="team-panel resource" :aria-label="t('teams.showKeys')" @click="tab = 'keys'">
              <span class="resource-caption">
                <span class="resource-icon key-tone"><Icon name="key" size="md" /></span>
                {{ t('teams.keyCount') }} <Icon name="chevronRight" size="sm" />
              </span>
              <span class="resource-number"
                >{{ team.api_key_count }} <small>/ {{ team.max_api_keys }}</small></span
              >
              <span class="resource-policy"
                ><span class="team-meter"
                  ><i :style="{ width: percent(team.api_key_count, team.max_api_keys) }"
                /></span>
                {{ t(team.allow_member_key_creation ? 'teams.allowed' : 'teams.restricted') }}
              </span>
            </button>
          </div>
          <TeamActivity :team="team" overview @usage="tab = 'usage'">
            <button class="team-link pt-2" @click="tab = 'keys'">
              {{ t('teams.showKeys') }}<Icon name="arrowRight" size="sm" />
            </button>
          </TeamActivity>
        </template>
        <template v-if="tab === 'members'">
          <section class="team-panel">
            <div class="team-line">
              <h2 class="team-heading">
                {{ t('teams.people') }}
                <span class="team-muted">{{ team.member_count }} / {{ team.max_members }}</span>
              </h2>
              <label class="team-search">
                <Icon name="search" size="sm" />
                <input
                  v-model.trim="memberSearch"
                  type="search"
                  class="input"
                  :aria-label="t('teams.member')"
                  :placeholder="t(manager ? 'teams.findPeople' : 'teams.findName')"
                />
              </label>
            </div>
            <p v-if="!filteredMembers?.length" class="team-empty">{{ t('teams.noResults') }}</p>
            <div v-else class="team-scroll team-records">
              <table>
                <thead>
                  <tr>
                    <th v-for="col in ['member', 'role', 'spent', 'status', 'joined', 'actions']" :key="col">
                      {{ t('teams.' + col) }}
                    </th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="m in filteredMembers" :key="m.user_id">
                    <td :data-label="t('teams.member')">
                      <div class="member-name">
                        <span class="member-avatar" :data-color="m.user_id % 5">{{
                          Array.from(m.username)[0]
                        }}</span>
                        <div>
                          <strong>{{ m.username }}</strong>
                          <span class="team-muted text-xs">#{{ m.user_id }}</span>
                          <div v-if="m.email" class="team-muted text-xs">{{ m.email }}</div>
                        </div>
                      </div>
                    </td>
                    <td :data-label="t('teams.role')">
                      <span class="team-pill" :data-role="m.role">{{ t('teams.' + m.role) }}</span>
                    </td>
                    <td :data-label="t('teams.spent')">
                      {{ money(m.quota_used) }}
                      <span v-if="m.quota_used != null" class="team-muted"
                        >/ {{ m.quota_limit ? money(m.quota_limit) : t('teams.noLimit') }}</span
                      >
                    </td>
                    <td :data-label="t('teams.status')">
                      <span :class="m.status === 'active' ? 'team-live' : 'team-caution'">{{
                        t('teams.' + m.status)
                      }}</span>
                    </td>
                    <td :data-label="t('teams.joined')">{{ formatDateTime(m.joined_at) }}</td>
                    <td class="team-buttons">
                      <div v-if="canManage(m)" class="team-bar">
                        <button class="team-link" @click="dialog?.open('edit', m)">
                          {{ t('teams.edit') }}
                        </button>
                        <button class="team-link" @click="dialog?.open('reset', m)">
                          {{ t('teams.reset') }}
                        </button>
                        <button class="team-danger" @click="dialog?.open('remove', m)">
                          {{ t('teams.remove') }}
                        </button>
                      </div>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </section>
          <section v-if="manager" class="team-panel">
            <h2 class="team-heading">{{ t('teams.invites') }}</h2>
            <p v-if="!team.invitations.length" class="team-empty">{{ t('teams.none') }}</p>
            <div
              v-for="i in team.invitations"
              :key="i.id"
              class="team-line border-b border-gray-100 py-4 dark:border-dark-700"
            >
              <div>
                <strong>{{ i.email || t('teams.link') + ' #' + i.id }}</strong> · {{ t('teams.' + i.role) }}
                <p class="team-muted mt-1">
                  {{ i.used_count }}/{{ i.max_uses }} · {{ t('teams.expires') }}
                  {{ formatDateTime(i.expires_at) }}
                </p>
              </div>
              <button
                v-if="canInvite && (owner || i.role === 'member')"
                class="team-danger"
                @click="dialog?.open('revoke', undefined, undefined, i.id)"
              >
                {{ t('teams.revoke') }}
              </button>
            </div>
          </section>
        </template>
        <section v-if="tab === 'keys'" class="team-panel">
          <div class="team-line">
            <div class="team-filters key-filters">
              <label class="team-search"
                ><Icon name="search" size="sm" />
                <input
                  v-model.trim="search"
                  type="search"
                  class="input team-input"
                  :placeholder="t('teams.keySearch')"
                  :aria-label="t('teams.keySearch')"
              /></label>
              <select v-model="status" class="input team-input" :aria-label="t('teams.status')">
                <option value="">{{ t('teams.allStatus') }}</option>
                <option v-for="s in ['active', 'disabled', 'expired', 'quota_exhausted']" :key="s" :value="s">
                  {{ t('teams.' + s) }}
                </option>
              </select>
              <select v-model="group" class="input team-input" :aria-label="t('teams.group')">
                <option value="">{{ t('teams.group') }}</option>
                <option v-for="g in new Set(team.keys.map((k) => k.group_name))" :key="g" :value="g">
                  {{ g }}
                </option>
              </select>
            </div>
          </div>
          <div v-if="!keys?.length" class="team-empty">
            <span class="resource-icon key-tone"><Icon name="key" size="lg" /></span>
            <template v-if="search || group || status">
              <strong>{{ t('teams.noResults') }}</strong>
              <button class="team-link" @click="search = group = status = ''">
                {{ t('teams.clearFilters') }}
              </button>
            </template>
            <template v-else>
              <strong>{{ t('teams.none') }}</strong>
              <p class="max-w-md">{{ t('teams.standard') }}</p>
            </template>
          </div>
          <div v-else class="team-scroll team-records">
            <table>
              <thead>
                <tr>
                  <th
                    v-for="col in ['keyName', 'group', 'keyOwner', 'spent', 'status', 'actions']"
                    :key="col"
                  >
                    {{ t('teams.' + col) }}
                  </th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="k in keys" :key="k.id">
                  <td :data-label="t('teams.keyName')">
                    <strong>{{ k.name }}</strong>
                    <p class="team-muted text-xs">••••{{ k.suffix }}</p>
                  </td>
                  <td :data-label="t('teams.group')">
                    {{ k.group_name }}
                    <span v-if="k.group_ids.length > 1" class="team-pill">+{{ k.group_ids.length - 1 }}</span>
                  </td>
                  <td :data-label="t('teams.keyOwner')">{{ label(k.user_id) }}</td>
                  <td :data-label="t('teams.spent')">
                    {{ money(k.quota_used) }} / {{ k.quota ? money(k.quota) : t('teams.noLimit') }}
                  </td>
                  <td :data-label="t('teams.status')">
                    <span :class="k.status === 'active' ? 'team-live' : 'team-caution'">{{
                      t('teams.' + k.status)
                    }}</span>
                    <p v-if="k.expires_at" class="team-muted text-xs">{{ formatDateTime(k.expires_at) }}</p>
                  </td>
                  <td class="team-buttons">
                    <div v-if="!admin && writable" class="team-bar">
                      <button
                        v-if="canEdit(k) && member(k.user_id)?.status === 'active'"
                        class="team-link"
                        @click="dialog?.open('editKey', undefined, k)"
                      >
                        {{ t('teams.edit') }}
                      </button>
                      <button
                        v-if="canCreate && k.user_id === auth.user?.id"
                        class="team-link"
                        @click="dialog?.open('rotate', undefined, k)"
                      >
                        {{ t('teams.rotate') }}
                      </button>
                      <button
                        v-if="canEdit(k) || k.user_id === auth.user?.id"
                        class="team-danger"
                        @click="dialog?.open('delete', undefined, k)"
                      >
                        {{ t('teams.delete') }}
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>

        <TeamActivity v-if="tab === 'usage'" :team="team" :overview="false" />

        <template v-if="tab === 'billing' && manager">
          <div class="wallet-details">
            <TeamWallet :team="team" manager detail>
              <button v-if="owner && writable" @click="dialog?.open('deposit')">
                {{ t('teams.deposit') }}
              </button>
              <button v-if="owner && writable" @click="dialog?.open('withdraw')">
                {{ t('teams.withdraw') }}
              </button>
              <button v-if="admin && writable" @click="dialog?.open('admin_adjust')">
                {{ t('teams.admin_adjust') }}
              </button>
            </TeamWallet>
            <section class="team-panel space-y-4">
              <h2 class="team-heading">{{ t('teams.budgets') }}</h2>
              <div v-for="period in periods" :key="period.label" class="space-y-2">
                <div class="team-line">
                  <span>{{ t('teams.' + period.label) }}</span>
                  <div>
                    <strong>{{ money(period.used) }}</strong>
                    <span class="team-muted">
                      / {{ period.limit == null ? t('teams.noLimit') : money(period.limit) }}</span
                    >
                  </div>
                </div>
                <div class="team-meter">
                  <i :style="{ width: period.limit ? percent(period.used || 0, period.limit) : '0%' }" />
                </div>
              </div>
            </section>
          </div>
          <p class="team-muted">{{ t('teams.walletHint') }}</p>
          <section class="team-panel">
            <h2 class="team-heading">{{ t('teams.ledger') }}</h2>
            <p v-if="ledgerError" class="team-caution">{{ ledgerError }}</p>
            <template v-if="ledger">
              <p v-if="!ledger.items.length" class="team-empty">{{ t('teams.none') }}</p>
              <div v-else class="team-scroll team-records">
                <table>
                  <thead>
                    <tr>
                      <th v-for="col in ['time', 'actions', 'actor', 'amount', 'after', 'note']" :key="col">
                        {{ t('teams.' + col) }}
                      </th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="row in ledger.items" :key="row.id">
                      <td :data-label="t('teams.time')">{{ formatDateTime(row.created_at) }}</td>
                      <td :data-label="t('teams.actions')">{{ t('teams.' + row.action) }}</td>
                      <td :data-label="t('teams.actor')">{{ label(row.actor_user_id) }}</td>
                      <td
                        :data-label="t('teams.amount')"
                        :class="row.amount > 0 ? 'text-emerald-600' : 'text-rose-500'"
                      >
                        {{ money(row.amount) }}
                      </td>
                      <td :data-label="t('teams.after')">{{ money(row.team_balance_after) }}</td>
                      <td :data-label="t('teams.note')">{{ row.note }}</td>
                    </tr>
                  </tbody>
                </table>
              </div>
              <TeamPager v-model="page" :total="ledger.total" />
            </template>
          </section>
        </template>
        <div v-if="tab === 'settings'" class="team-settings">
          <form v-if="owner || admin" class="team-panel space-y-5" @submit.prevent="save">
            <h2 class="team-heading">{{ t('teams.profile') }}</h2>
            <fieldset :disabled="!writable"><TeamProfileFields v-model="draft" /></fieldset>
            <button v-if="writable" :disabled="saving || !draft.name" class="btn btn-primary">
              {{ t('teams.save') }}
            </button>
          </form>
          <section v-if="writable" class="team-panel team-ownership space-y-5">
            <h2 class="team-heading">{{ t('teams.danger') }}</h2>
            <div v-if="!admin && !owner" class="team-line">
              <p class="team-muted">{{ t('teams.leaveHint') }}</p>
              <button class="team-danger" @click="dialog?.open('leave')">{{ t('teams.leave') }}</button>
            </div>
            <div v-if="owner" class="team-line">
              <p class="team-muted">{{ t('teams.transferHint') }}</p>
              <button class="team-link" @click="dialog?.open('transfer')">{{ t('teams.transfer') }}</button>
            </div>
            <div v-if="admin || owner" class="team-line">
              <p class="team-muted">{{ t('teams.dissolveHint') }}</p>
              <button class="team-danger" @click="dialog?.open('dissolve')">{{ t('teams.dissolve') }}</button>
            </div>
          </section>
        </div>
        <TeamActions ref="dialog" :key="route.path" :team="team" @refresh="load" />
      </template>
    </div>
  </AppLayout>
</template>

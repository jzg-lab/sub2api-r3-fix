<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { useRoute, useRouter } from "vue-router";
import AppLayout from "@/components/layout/AppLayout.vue";
import BaseDialog from "@/components/common/BaseDialog.vue";
import Icon from "@/components/icons/Icon.vue";
import { teamsAPI, type Team, type Invitation } from "@/api/teams";
import "@/styles/user-console.css";
import TeamMark from "@/features/teams/TeamMark.vue";
import TeamIllustration from "@/features/teams/TeamIllustration.vue";
import TeamProfileFields from "@/features/teams/TeamProfileFields.vue";
import TeamPager from "@/features/teams/TeamPager.vue";
import { money, errorText, profile } from "@/features/teams/common";
import { formatDateTime } from "@/utils/format";
import "@/features/teams/teams.css";

const { t } = useI18n();
const route = useRoute();
const router = useRouter();
const admin = computed(() => !!route.meta.requiresAdmin);
const api = computed(() => teamsAPI(admin.value));
const token = computed(() => String(route.params.token || ""));
const entries = ref<Team[]>([]);
const invites = ref<Invitation[]>([]);
const q = ref("");
const status = ref("");
const deleted = ref(false);
const page = ref(1);
const total = ref(0);
const draft = ref(profile());
const creating = ref(false);
const busy = ref(false);
const loading = ref(true);
const error = ref("");
const createError = ref("");
const searched = ref(false);
const firstTeam = computed(
  () =>
    !loading.value &&
    !admin.value &&
    !token.value &&
    !entries.value.length &&
    !searched.value &&
    !invites.value.length &&
    page.value === 1,
);
function clearName() {
  q.value = "";
  search();
}
function clearFilters() {
  q.value = status.value = "";
  deleted.value = false;
  search();
}
let revision = 0;

async function load() {
  const current = ++revision;
  loading.value = true;
  error.value = "";
  searched.value = !token.value && !!(q.value || status.value || deleted.value);
  try {
    const [teams, pending] = await Promise.all([
      token.value
        ? { items: [], total: 0 }
        : api.value.list({
            page: page.value,
            q: q.value,
            status: status.value,
            deleted: Number(deleted.value),
          }),
      admin.value ? [] : api.value.inbox(token.value),
    ]);
    if (current !== revision) return;
    entries.value = teams.items;
    total.value = teams.total;
    invites.value = pending;
  } catch (e) {
    if (current === revision) error.value = errorText(e, t("teams.failed"));
  } finally {
    if (current === revision) loading.value = false;
  }
}
function openCreate() {
  draft.value = profile();
  createError.value = "";
  creating.value = true;
}
function search() {
  if (page.value === 1) void load();
  else page.value = 1;
}
watch(
  [token, admin],
  () => {
    entries.value = [];
    invites.value = [];
    total.value = 0;
    clearFilters();
  },
  { immediate: true },
);
watch(page, load);
async function submit(invitation?: Invitation, accept = false) {
  if (busy.value) return;
  busy.value = true;
  const submitError = invitation ? error : createError;
  submitError.value = "";
  try {
    const { id } = invitation
      ? await api.value.respond(invitation.id, accept, token.value)
      : await api.value.create(profile(draft.value));
    creating.value = false;
    if (invitation && !accept) await load();
    else await router.push(api.value.path(id));
  } catch (e) {
    submitError.value = errorText(e, t("teams.failed"));
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <AppLayout class="user-console-page">
    <div class="team-page user-console">
      <header class="team-line team-directory">
        <h1>
          {{
            t(
              token
                ? "teams.inviteTitle"
                : admin
                  ? "teams.all"
                  : "teams.myTeams",
            )
          }}
          <span v-if="total" class="team-pill">{{ total }}</span>
        </h1>
        <RouterLink v-if="token" to="/teams" class="team-link"
          ><Icon name="arrowLeft" size="sm" />{{ t("teams.all") }}</RouterLink
        >
        <div v-else class="team-bar">
          <button
            class="team-refresh"
            :disabled="loading"
            :aria-label="t('teams.refresh')"
            :title="t('teams.refresh')"
            @click="load"
          >
            <Icon
              name="refresh"
              size="sm"
              :class="{ 'animate-spin motion-reduce:animate-none': loading }"
            />
          </button>
          <button
            v-if="!admin && !firstTeam"
            class="btn btn-primary"
            @click="openCreate"
          >
            <Icon name="plus" size="sm" />{{ t("teams.create") }}
          </button>
        </div>
      </header>
      <section v-if="invites.length" class="team-panel invitations">
        <h2 class="team-heading">{{ t("teams.inbox") }}</h2>
        <div v-for="item in invites" :key="item.id" class="team-line">
          <div class="team-identity">
            <TeamMark :id="item.team_id" />
            <div class="min-w-0">
              <strong>{{ item.team_name }}</strong>
              <span class="team-pill">{{ t("teams." + item.role) }}</span>
              <p class="team-muted mt-1">
                {{ t("teams.expires") }} {{ formatDateTime(item.expires_at) }}
              </p>
            </div>
          </div>
          <div class="team-bar">
            <button
              v-if="!token"
              :disabled="busy"
              class="btn btn-secondary"
              @click="submit(item, false)"
            >
              {{ t("teams.decline") }}
            </button>
            <button
              class="btn btn-primary"
              :disabled="busy"
              @click="submit(item, true)"
            >
              {{ t("teams.accept") }}
            </button>
          </div>
        </div>
      </section>
      <form
        v-if="!token && (admin || entries.length || q || status || searched)"
        class="team-filters directory-filters"
        @submit.prevent="search"
      >
        <label class="team-search">
          <Icon name="search" size="sm" />
          <input
            v-model.trim="q"
            type="search"
            :aria-label="t('teams.findTeam')"
            :placeholder="t(admin ? 'teams.searchHint' : 'teams.findTeam')"
            class="input"
            @input="
              !($event.target as HTMLInputElement).value &&
              searched &&
              clearName()
            "
          />
        </label>
        <select
          v-model="status"
          class="input"
          :aria-label="t('teams.status')"
          @change="search"
        >
          <option value="">{{ t("teams.allStatus") }}</option>
          <option v-for="s in ['active', 'disabled']" :key="s" :value="s">
            {{ t("teams." + s) }}
          </option>
        </select>
        <button class="btn btn-secondary">{{ t("teams.search") }}</button>
        <label v-if="admin" class="team-bar"
          ><input v-model="deleted" type="checkbox" @change="search" />{{
            t("teams.includeDeleted")
          }}</label
        >
      </form>
      <p v-if="error && !creating" role="alert" class="team-caution">
        {{ error }}
        <button class="team-link" @click="load">{{ t("teams.retry") }}</button>
      </p>
      <div
        v-if="loading"
        class="team-panel h-36 animate-pulse motion-reduce:animate-none"
        aria-busy="true"
      ></div>
      <template
        v-else-if="!error || creating || entries.length || invites.length"
      >
        <section v-if="firstTeam" class="team-panel team-empty team-first">
          <TeamIllustration />
          <h2 class="team-heading">{{ t("teams.startTitle") }}</h2>
          <p class="team-muted max-w-sm">{{ t("teams.emptyHint") }}</p>
          <button class="btn btn-primary mt-3" @click="openCreate">
            <Icon name="plus" size="sm" />{{ t("teams.create") }}
          </button>
        </section>
        <div
          v-else-if="!entries.length && !invites.length"
          class="team-panel team-empty"
        >
          <Icon :name="token ? 'mail' : 'search'" size="xl" />
          <h2 class="team-heading">
            {{
              t(
                token
                  ? "teams.invalidInvite"
                  : searched
                    ? "teams.noResults"
                    : "teams.none",
              )
            }}
          </h2>
          <button v-if="searched" class="team-link" @click="clearFilters">
            {{ t("teams.clearFilters") }}
          </button>
        </div>
        <section
          v-if="admin && entries.length"
          class="team-panel team-admin-directory"
        >
          <div class="team-scroll team-records">
            <table>
              <thead>
                <tr>
                  <th
                    v-for="col in [
                      'name',
                      'status',
                      'people',
                      'keyCount',
                      'balance',
                      'todaySpend',
                      'actions',
                    ]"
                    :key="col"
                  >
                    {{ t("teams." + col) }}
                  </th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="item in entries" :key="item.id">
                  <td>
                    <RouterLink class="member-name" :to="api.path(item.id)">
                      <TeamMark :id="item.id" />
                      <div>
                        <strong>{{ item.name }}</strong>
                        <span class="team-muted">#{{ item.id }}</span>
                        <p class="team-muted">{{ item.owner }}</p>
                      </div>
                    </RouterLink>
                  </td>
                  <td :data-label="t('teams.status')">
                    <span
                      :class="
                        item.status === 'active' ? 'team-live' : 'team-caution'
                      "
                      >{{
                        t(
                          "teams." +
                            (item.deleted_at ? "deleted" : item.status),
                        )
                      }}</span
                    >
                  </td>
                  <td :data-label="t('teams.people')">
                    {{ item.member_count }}
                    <span class="team-muted">/ {{ item.max_members }}</span>
                  </td>
                  <td :data-label="t('teams.keyCount')">
                    {{ item.api_key_count }}
                    <span class="team-muted">/ {{ item.max_api_keys }}</span>
                  </td>
                  <td :data-label="t('teams.balance')">
                    <strong>{{ money(item.balance) }}</strong>
                  </td>
                  <td :data-label="t('teams.todaySpend')">
                    {{ money(item.daily_usage_usd) }}
                  </td>
                  <td>
                    <RouterLink :to="api.path(item.id)" class="team-link"
                      >{{ t(item.deleted_at ? "teams.enter" : "teams.manage") }}
                      <Icon name="chevronRight" size="xs"
                    /></RouterLink>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>
        <div v-else-if="entries.length" class="team-grid">
          <RouterLink
            v-for="item in entries"
            :key="item.id"
            :to="api.path(item.id)"
            class="team-panel team-entry"
          >
            <div class="team-identity">
              <TeamMark :id="item.id" />
              <div class="min-w-0 flex-1">
                <h2 class="team-heading truncate" :title="item.name">
                  {{ item.name }}
                </h2>
                <div class="team-bar mt-1">
                  <span class="team-muted">{{
                    t("teams." + item.my_role)
                  }}</span>
                  <span
                    :class="
                      item.status === 'active' ? 'team-live' : 'team-caution'
                    "
                    >{{ t("teams." + item.status) }}</span
                  >
                </div>
              </div>
              <Icon name="chevronRight" class="text-gray-400" size="sm" />
            </div>
            <p class="team-muted truncate" :title="item.description">
              {{
                item.description ||
                t(
                  item.allow_member_key_creation
                    ? "teams.allowed"
                    : "teams.restricted",
                )
              }}
            </p>
            <dl>
              <div>
                <dt>
                  {{
                    t(item.balance == null ? "teams.mySpend" : "teams.balance")
                  }}
                </dt>
                <dd>{{ money(item.balance ?? item.my_quota_used) }}</dd>
              </div>
              <div>
                <dt>{{ t("teams.compactMembers") }}</dt>
                <dd>
                  {{ item.member_count }}
                  <small>/ {{ item.max_members }}</small>
                </dd>
              </div>
              <div>
                <dt>{{ t("teams.compactKeys") }}</dt>
                <dd>
                  {{ item.api_key_count }}
                  <small>/ {{ item.max_api_keys }}</small>
                </dd>
              </div>
            </dl>
            <div class="team-line">
              <span class="team-muted">{{
                item.balance == null
                  ? t(
                      item.allow_member_key_creation
                        ? "teams.allowed"
                        : "teams.restricted",
                    )
                  : t("teams.mySpend") + "  " + money(item.my_quota_used)
              }}</span>
              <span class="team-link"
                >{{ t("teams.enter") }}<Icon name="arrowRight" size="sm"
              /></span>
            </div>
          </RouterLink>
        </div>
        <TeamPager v-if="!token" v-model="page" :total="total" />
      </template>
      <BaseDialog
        :show="creating"
        :title="t('teams.create')"
        @close="creating = false"
      >
        <form class="space-y-5" @submit.prevent="submit()">
          <TeamProfileFields v-model="draft" creating />
          <p v-if="createError" role="alert" class="team-caution">
            {{ createError }}
          </p>
          <div class="team-bar justify-end">
            <button
              type="button"
              class="btn btn-secondary"
              @click="creating = false"
            >
              {{ t("teams.cancel") }}
            </button>
            <button :disabled="busy || !draft.name" class="btn btn-primary">
              {{ t("teams.create") }}
            </button>
          </div>
        </form>
      </BaseDialog>
    </div>
  </AppLayout>
</template>

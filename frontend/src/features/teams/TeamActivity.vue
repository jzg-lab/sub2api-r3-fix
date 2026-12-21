<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { teamsAPI, type TeamUsage, type Workspace } from '@/api/teams'
import { formatDateTime } from '@/utils/format'
import { money, errorText } from './common'
import TeamUsageOverview from './TeamUsageOverview.vue'
import TeamPager from './TeamPager.vue'
const props = defineProps<{ team: Workspace; overview: boolean }>()
defineEmits<{ usage: [] }>()
const { t } = useI18n()
const data = ref<TeamUsage>()
const page = ref(1)
const error = ref('')
const draft = reactive({ user_id: 0, model: '', start_date: '', end_date: '' })
const query = ref({ ...draft })
const manager = computed(() => props.team.my_role !== 'member')
const member = (id: number) => props.team.members.find((m) => m.user_id === id)?.username || '#' + id
let sequence = 0
function search() {
  page.value = 1
  query.value = { ...draft }
}
watch(
  [() => props.team, query, page],
  async () => {
    const seq = ++sequence
    data.value = undefined
    error.value = ''
    try {
      const response = await teamsAPI(props.team.my_role === 'platform').usage(props.team.id, {
        ...query.value,
        page: page.value
      })
      if (sequence === seq) data.value = response
    } catch (e) {
      if (sequence === seq) error.value = errorText(e, t('teams.failed'))
    }
  },
  { immediate: true }
)
</script>
<template>
  <div class="min-w-0 space-y-5">
    <form v-if="!overview" class="team-filters usage-filters" @submit.prevent="search">
      <input v-model="draft.start_date" type="date" class="input team-input" :aria-label="t('teams.start')" />
      <input v-model="draft.end_date" type="date" class="input team-input" :aria-label="t('teams.end')" />
      <select v-if="manager" v-model="draft.user_id" class="input team-input" :aria-label="t('teams.member')">
        <option :value="0">{{ t('teams.allMembers') }}</option>
        <option v-for="m in team.members" :key="m.user_id" :value="m.user_id">{{ m.username }}</option>
      </select>
      <input
        v-model.trim="draft.model"
        class="input team-input"
        type="search"
        :placeholder="t('teams.model')"
      />
      <button class="btn btn-primary">{{ t('teams.filter') }}</button>
    </form>
    <p v-if="error" class="team-caution">
      {{ error }} <button class="team-link" @click="search">{{ t('teams.retry') }}</button>
    </p>
    <div
      v-else-if="!data"
      class="team-panel h-40 animate-pulse motion-reduce:animate-none"
      aria-busy="true"
    ></div>
    <TeamUsageOverview v-else-if="overview" :team="team" :data="data" @usage="$emit('usage')"
      ><slot
    /></TeamUsageOverview>
    <template v-else>
      <section class="team-panel">
        <dl class="team-stats">
          <div>
            <dt>{{ t('teams.requests') }}</dt>
            <dd>{{ data.total.toLocaleString() }}</dd>
          </div>
          <div>
            <dt>{{ t('teams.tokens') }}</dt>
            <dd>{{ data.tokens.toLocaleString() }}</dd>
          </div>
          <div>
            <dt>{{ t('teams.cost') }}</dt>
            <dd>{{ money(data.total_cost) }}</dd>
          </div>
          <div>
            <dt>{{ t('teams.actual') }}</dt>
            <dd>{{ money(data.actual_cost) }}</dd>
          </div>
        </dl>
        <h3 class="team-muted mt-5 border-t border-gray-100 pt-4 dark:border-dark-700">
          {{ t('teams.byMember') }}
        </h3>
        <div v-if="!data.members.length" class="team-empty">
          {{ t('teams.none') }}
        </div>
        <div v-else class="team-scroll team-records">
          <table>
            <thead>
              <tr>
                <th v-for="col in ['member', 'requests', 'tokens', 'actual']" :key="col">
                  {{ t('teams.' + col) }}
                </th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in data.members" :key="row.user_id">
                <td :data-label="t('teams.member')">{{ member(row.user_id) }}</td>
                <td :data-label="t('teams.requests')">{{ row.requests }}</td>
                <td :data-label="t('teams.tokens')">{{ row.tokens.toLocaleString() }}</td>
                <td :data-label="t('teams.actual')">{{ money(row.actual_cost) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
      <section class="team-panel">
        <h2 class="team-heading">{{ t('teams.logs') }}</h2>
        <div v-if="!data.items.length" class="team-empty">{{ t('teams.none') }}</div>
        <div v-else class="team-scroll team-records">
          <table>
            <thead>
              <tr>
                <th v-for="col in ['time', 'member', 'model', 'keyName', 'tokens', 'actual']" :key="col">
                  {{ t('teams.' + col) }}
                </th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in data.items" :key="row.id">
                <td :data-label="t('teams.time')">{{ formatDateTime(row.created_at) }}</td>
                <td :data-label="t('teams.member')">{{ member(row.user_id) }}</td>
                <td :data-label="t('teams.model')">{{ row.model }}</td>
                <td :data-label="t('teams.keyName')">{{ row.key_name }}</td>
                <td :data-label="t('teams.tokens')">{{ row.tokens.toLocaleString() }}</td>
                <td :data-label="t('teams.actual')">{{ money(row.actual_cost) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <TeamPager v-model="page" :total="data.total" />
      </section>
    </template>
  </div>
</template>

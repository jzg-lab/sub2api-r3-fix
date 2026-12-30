import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { nextTick } from 'vue'

import type { ApiKey } from '@/types'
import KeysView from '../KeysView.vue'

const {
  getLiveGroups,
  listKeys,
  createKey,
  updateKey,
  getPublicSettings,
  getDashboardApiKeysUsage,
  getAvailableGroups,
  getUserGroupRates,
  showError,
  showSuccess,
  copyToClipboard,
  isCurrentStep,
  nextStep,
} = vi.hoisted(() => ({
  getLiveGroups: vi.fn(),
  listKeys: vi.fn(),
  createKey: vi.fn(),
  updateKey: vi.fn(),
  getPublicSettings: vi.fn(),
  getDashboardApiKeysUsage: vi.fn(),
  getAvailableGroups: vi.fn(),
  getUserGroupRates: vi.fn(),
  showError: vi.fn(),
  showSuccess: vi.fn(),
  copyToClipboard: vi.fn(),
  isCurrentStep: vi.fn(),
  nextStep: vi.fn(),
}))

const messages: Record<string, string> = {
  'common.actions': 'Actions',
  'common.name': 'Name',
  'common.refresh': 'Refresh',
  'common.status': 'Status',
  'keys.apiKey': 'API Key',
  'keys.allGroups': 'All Groups',
  'keys.allStatus': 'All Status',
  'keys.columnSettings': 'Column Settings',
  'keys.createKey': 'Create API Key',
  'keys.created': 'Created',
  'keys.expiresAt': 'Expires',
  'keys.group': 'Group',
  'keys.id': 'ID',
  'keys.currentConcurrency': 'Current Concurrency',
  'keys.lastUsedAt': 'Last Used',
  'keys.lastUsedIP': 'Last Used IP',
  'keys.rateLimitColumn': 'Rate Limit',
  'keys.searchPlaceholder': 'Search name or key...',
  'keys.status.active': 'Active',
  'keys.status.expired': 'Expired',
  'keys.status.inactive': 'Inactive',
  'keys.status.quota_exhausted': 'Quota exhausted',
  'keys.usage': 'Usage',
  'keys.providerCN': 'Chinese models',
  'keys.providerOther': 'Other',
}

const { getMySubscriptions } = vi.hoisted(() => ({ getMySubscriptions: vi.fn() }))
vi.mock('@/features/teams/TeamLinks.vue', () => ({ default: { template: '<div />' } }))

vi.mock('@/api/subscriptions', () => ({ getMySubscriptions }))
const { benefits, createBenefitKey } = vi.hoisted(() => ({ benefits: vi.fn(), createBenefitKey: vi.fn() }))
vi.mock('@/api/activities', () => ({ activityAPI: { benefits, createKey: createBenefitKey } }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ user: { balance: 20 } }) }))

vi.mock('@/api/channelMonitorV2', () => ({ getLiveGroups }))

vi.mock('@/api', () => ({
  keysAPI: {
    list: listKeys,
    create: createKey,
    update: updateKey,
    delete: vi.fn(),
    toggleStatus: vi.fn(),
  },
  authAPI: {
    getPublicSettings,
  },
  usageAPI: {
    getDashboardApiKeysUsage,
  },
  userGroupsAPI: {
    getAvailable: getAvailableGroups,
    getUserGroupRates,
  },
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showError,
    showSuccess,
  }),
}))

vi.mock('@/stores/onboarding', () => ({
  useOnboardingStore: () => ({
    isCurrentStep,
    nextStep,
  }),
}))

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({
    copyToClipboard,
  }),
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      locale: { value: "en" },
      t: (key: string) => messages[key] ?? key,
    }),
  }
})

const createApiKey = (): ApiKey => ({
  id: 1,
  user_id: 1,
  key: 'sk-test-key',
  name: 'test-key',
  group_id: null,
  status: 'active',
  ip_whitelist: [],
  ip_blacklist: [],
  last_used_at: null,
  last_used_ip: null,
  quota: 0,
  quota_used: 0,
  expires_at: null,
  created_at: '2026-06-27T00:00:00Z',
  updated_at: '2026-06-27T00:00:00Z',
  current_concurrency: 3,
  rate_limit_5h: 0,
  rate_limit_1d: 0,
  rate_limit_7d: 0,
  usage_5h: 0,
  usage_1d: 0,
  usage_7d: 0,
  window_5h_start: null,
  window_1d_start: null,
  window_7d_start: null,
  reset_5h_at: null,
  reset_1d_at: null,
  reset_7d_at: null,
})

const AppLayoutStub = {
  template: '<div><slot /></div>',
}

const TablePageLayoutStub = {
  template: `
    <div>
      <slot name="filters" />
      <slot name="actions" />
      <slot name="table" />
      <slot name="pagination" />
    </div>
  `,
}

const DataTableStub = {
  name: 'DataTable',
  props: { columns: Array, data: Array, selectedKeys: Array, selectable: Boolean, loading: Boolean },
  emits: ['sort', 'update:selectedKeys'],
  template: `
    <div>
      <div data-test="columns">{{ columns.map((col) => col.key).join(',') }}</div>
      <div data-test="columns-meta">{{ JSON.stringify(columns.map((col) => ({ key: col.key, sortable: !!col.sortable }))) }}</div>
      <button data-test="sort-current-concurrency" @click="$emit('sort', 'current_concurrency', 'asc')">
        Sort Current Concurrency
      </button>
      <div v-for="row in data" :key="row.id">
        <div
          v-if="columns.some((col) => col.key === 'id')"
          data-test="key-id"
        >
          <slot name="cell-id" :value="row.id" :row="row" />
        </div>
        <slot name="cell-name" :value="row.name" :row="row" />
        <slot name="cell-group" :row="row" />
        <div data-test="status"><slot name="cell-status" :row="row" :value="row.status" /></div>
        <slot name="cell-actions" :row="row" />
        <div data-test="current-concurrency">
          <slot name="cell-current_concurrency" :value="row.current_concurrency" :row="row" />
        </div>
        <div data-test="usage">
          <slot name="cell-usage" :row="row" />
        </div>
        <div
          v-if="columns.some((col) => col.key === 'last_used_ip')"
          data-test="last-used-ip"
        >
          <slot name="cell-last_used_ip" :value="row.last_used_ip" :row="row" />
        </div>
      </div>
      <slot name="empty" />
    </div>
  `,
}

const SelectStub = {
  name: 'Select',
  props: ['modelValue', 'options'],
  emits: ['update:modelValue'],
  template: '<select :value="modelValue" @change="$emit(\'update:modelValue\', $event.target.value)"></select>',
}

const SearchInputStub = {
  name: 'SearchInput',
  props: ['modelValue'],
  emits: ['update:modelValue', 'search'],
  template: '<input :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
}

const PaginationStub = {
  name: 'Pagination',
  props: ['page', 'total', 'pageSize'],
  emits: ['update:page', 'update:pageSize'],
  template: `
    <div>
      <button data-test="page-size-50" @click="$emit('update:pageSize', 50)">50</button>
      <button data-test="page-2" @click="$emit('update:page', 2)">Page 2</button>
    </div>
  `,
}

const IconStub = {
  props: ['name'],
  template: '<span data-test="icon">{{ name }}</span>',
}

const mountView = async (realGroupControls = false) => {
  const wrapper = mount(KeysView, {
    global: {
      stubs: {
        RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' },
        AppLayout: AppLayoutStub,
        TablePageLayout: TablePageLayoutStub,
        DataTable: DataTableStub,
        Pagination: PaginationStub,
        BaseDialog: {
          props: ['show', 'title'],
          emits: ['close'],
          template: '<div v-if="show" role="dialog"><button data-test="close-dialog" @click="$emit(\'close\')">Close</button><slot /><slot name="footer" /></div>',
        },
        ConfirmDialog: true,
        EmptyState: true,
        Select: realGroupControls ? false : SelectStub,
        SearchInput: SearchInputStub,
        Icon: IconStub,
        UseKeyModal: true,
        BulkEditKeysModal: true,
        EndpointPopover: true,
        GroupBadge: realGroupControls ? false : { name: 'GroupBadge', props: ['name'], template: '<span>{{ name }}</span>' },
        GroupOptionItem: realGroupControls ? false : { name: 'GroupOptionItem', props: ['name'], template: '<span>{{ name }}</span>' },
        Teleport: true,
      },
    },
  })
  await flushPromises()
  await nextTick()
  return wrapper
}

const visibleColumnKeys = (wrapper: VueWrapper) =>
  wrapper.get('[data-test="columns"]').text().split(',').filter(Boolean)

const visibleColumnMeta = (wrapper: VueWrapper): Array<{ key: string; sortable: boolean }> =>
  JSON.parse(wrapper.get('[data-test="columns-meta"]').text())

const getButtonByText = (wrapper: VueWrapper, text: string) => {
  const button = wrapper.findAll('button').find((item) => item.text().includes(text))
  if (!button) {
    throw new Error(`Button not found: ${text}`)
  }
  return button
}

describe('user KeysView column settings', () => {
  beforeEach(() => {
    localStorage.clear()
    getMySubscriptions.mockResolvedValue([])
    benefits.mockResolvedValue([])
    createBenefitKey.mockReset().mockResolvedValue({id: 501})
    createKey.mockClear()

    getLiveGroups.mockReset()
    listKeys.mockReset()
    updateKey.mockReset().mockResolvedValue({})
    getPublicSettings.mockReset()
    getDashboardApiKeysUsage.mockReset()
    getAvailableGroups.mockReset()
    getUserGroupRates.mockReset()
    showError.mockReset()
    showSuccess.mockReset()
    copyToClipboard.mockReset()
    isCurrentStep.mockReset()
    nextStep.mockReset()

    listKeys.mockResolvedValue({
      items: [createApiKey()],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    getPublicSettings.mockResolvedValue({})
    getDashboardApiKeysUsage.mockResolvedValue({ stats: {} })
    getAvailableGroups.mockResolvedValue([])
    getUserGroupRates.mockResolvedValue({})
    isCurrentStep.mockReturnValue(false)
  })

  it.each([
    { platform: 'openai', choice: 'codexHttp', app: 'codex', webSocket: false },
    { platform: 'openai', choice: 'codexWebSocket', app: 'codex', webSocket: true },
    { platform: 'antigravity', choice: 'geminiCli', app: 'gemini', webSocket: undefined },
  ])('imports a $platform key to CC Switch after choosing $choice', async ({ platform, choice, app, webSocket }) => {
    listKeys.mockResolvedValueOnce({
      items: [{ ...createApiKey(), group_id: 1, group: { id: 1, name: 'Test group', platform } }],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    const wrapper = await mountView()
    const open = vi.spyOn(window, 'open').mockReturnValue(null)

    try {
      const importButton = getButtonByText(wrapper, 'keys.importToCcSwitch')
      await importButton.trigger('click')
      expect(wrapper.find('[role="dialog"]').exists()).toBe(true)
      await wrapper.get('[data-test="close-dialog"]').trigger('click')
      expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
      expect(open).not.toHaveBeenCalled()

      await importButton.trigger('click')
      await getButtonByText(wrapper, `keys.ccsClientSelect.${choice}`).trigger('click')
      expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
      expect(open).toHaveBeenCalledTimes(1)
      expect(open).toHaveBeenCalledWith(expect.stringMatching(/^ccswitch:\/\/v1\/import\?/), '_self')
      const params = new URL(open.mock.calls[0][0] as string).searchParams
      expect(params.get('app')).toBe(app)

      if (webSocket === undefined) {
        expect(params.get('endpoint')).toBe(`${window.location.origin}/antigravity`)
        expect(params.has('config')).toBe(false)
      } else {
        const { config } = JSON.parse(atob(params.get('config') || '')) as { config: string }
        const [, provider] = config.split('[model_providers.sub2api]\n')
        expect(provider).toContain(`\nsupports_websockets = ${webSocket}\n`)
        expect(provider).toContain(`base_url = "${window.location.origin}"`)
        expect(provider).toContain('experimental_bearer_token = "sk-test-key"')
      }
    } finally {
      open.mockRestore()
      wrapper.unmount()
    }
  })

  it.each([
    { choice: 'claudeCode', app: 'claude' },
    { choice: 'codexHttp', app: 'codex' },
    { choice: 'geminiCli', app: 'gemini' },
  ])('imports a composite key to CC Switch as $app after choosing $choice', async ({ choice, app }) => {
    listKeys.mockResolvedValueOnce({
      items: [{ ...createApiKey(), group_id: 1, group: { id: 1, name: 'Composite group', platform: 'composite' } }],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    const wrapper = await mountView()
    const open = vi.spyOn(window, 'open').mockReturnValue(null)

    try {
      await getButtonByText(wrapper, 'keys.importToCcSwitch').trigger('click')
      expect(wrapper.find('[role="dialog"]').exists()).toBe(true)
      expect(open).not.toHaveBeenCalled()
      const dialogText = wrapper.get('[role="dialog"]').text()
      expect(dialogText).toContain('keys.ccsClientSelect.claudeCode')
      expect(dialogText).toContain('keys.ccsClientSelect.codexHttp')
      expect(dialogText).toContain('keys.ccsClientSelect.geminiCli')
      expect(dialogText).not.toContain('keys.ccsClientSelect.codexWebSocket')

      await getButtonByText(wrapper, `keys.ccsClientSelect.${choice}`).trigger('click')
      expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
      expect(open).toHaveBeenCalledTimes(1)
      const params = new URL(open.mock.calls[0][0] as string).searchParams
      expect(params.get('app')).toBe(app)

      if (app === 'claude' || app === 'gemini') {
        expect(params.get('endpoint')).toBe(window.location.origin)
        expect(params.has('config')).toBe(false)
      } else {
        const { config } = JSON.parse(atob(params.get('config') || '')) as { config: string }
        const [, provider] = config.split('[model_providers.sub2api]\n')
        expect(provider).toContain('\nsupports_websockets = false\n')
        expect(provider).toContain(`base_url = "${window.location.origin}"`)
      }
    } finally {
      open.mockRestore()
      wrapper.unmount()
    }
  })

  it.each([
    { initialStatus: 'quota_exhausted', status: 'active', formStatus: 'active' },
    { initialStatus: 'inactive', status: 'inactive', formStatus: 'inactive' },
    { initialStatus: 'active', status: 'active', formStatus: 'inactive' },
  ] as const)('syncs quota reset from $initialStatus to $status with form status $formStatus', async ({ initialStatus, status, formStatus }) => {
    const key: ApiKey = {
      ...createApiKey(), group_id: 1, quota: 10, quota_used: 10,
      status: initialStatus,
    }
    listKeys.mockResolvedValueOnce({ items: [key], total: 1, page: 1, page_size: 20, pages: 1 })
    updateKey.mockResolvedValue({ ...key, status, quota_used: 0 })
    const wrapper = await mountView()
    await getButtonByText(wrapper, 'common.edit').trigger('click')
    await wrapper.get('[data-tour="key-form-name"]').setValue('Unsaved name')
    const statusSelect = wrapper.findAllComponents({ name: 'Select' })
      .find((select) => select.props('options').length === 2 &&
        select.props('options')[0].value === 'active')!
    statusSelect.vm.$emit('update:modelValue', 'inactive')
    await wrapper.get('button[title="keys.resetQuotaUsed"]').trigger('click')
    const confirmation = wrapper.findAllComponents({ name: 'ConfirmDialog' })
      .find((dialog) => dialog.props('title') === 'keys.resetQuotaTitle')!
    confirmation.vm.$emit('confirm')
    await flushPromises()

    expect(updateKey).toHaveBeenNthCalledWith(1, key.id, { reset_quota: true })
    expect(wrapper.findComponent({ name: 'DataTable' }).props('data')[0])
      .toMatchObject({ status, quota_used: 0 })
    expect(statusSelect.props('modelValue')).toBe(formStatus)
    expect((wrapper.get('[data-tour="key-form-name"]').element as HTMLInputElement).value)
      .toBe('Unsaved name')

    await wrapper.get('#key-form').trigger('submit')
    await flushPromises()
    expect(updateKey).toHaveBeenNthCalledWith(2, key.id, expect.objectContaining({ name: 'Unsaved name', status: formStatus }))
    wrapper.unmount()
  })

  it('uses the default API key columns with low-frequency columns hidden', async () => {
    const wrapper = await mountView()

    expect(visibleColumnKeys(wrapper)).toEqual([
      'name',
      'key',
      'group',
      'current_concurrency',
      'usage',
      'expires_at',
      'status',
      'created_at',
      'actions',
    ])
    expect(visibleColumnKeys(wrapper)).not.toContain('rate_limit')
    expect(visibleColumnKeys(wrapper)).not.toContain('last_used_at')
    expect(visibleColumnKeys(wrapper)).not.toContain('last_used_ip')
    expect(visibleColumnKeys(wrapper)).not.toContain('id')
  })

  const providerGroups = [
    { id: 11, name: 'Claude', platform: 'anthropic' },
    { id: 12, name: 'GPT', platform: 'openai' },
    { id: 13, name: 'Kimi', platform: 'kimi' },
    { id: 14, name: 'DeepSeek', platform: 'deepseek' },
    { id: 15, name: 'GLM', platform: 'zhipu' },
    { id: 16, name: 'Gemini', platform: 'gemini' },
    { id: 17, name: 'Antigravity', platform: 'antigravity' },
    { id: 18, name: 'Grok', platform: 'grok' },
    { id: 19, name: 'Mixed', platform: 'composite' },
    { id: 20, name: '国产模型', platform: 'openai', description: 'Qwen / GLM' },
  ]

  it.each(['create', 'switch'])('shows existing V2 results in the %s picker, scoped to each group and platform', async entry => {
    getPublicSettings.mockResolvedValue({ channel_monitor_enabled: true, channel_monitor_mode: 'v2' })
    getAvailableGroups.mockResolvedValue(providerGroups)
    const fresh = new Date(Date.now() + 60_000).toISOString()
    getLiveGroups.mockResolvedValue([
      { group_id: 12, platform: 'openai', state: 'normal', expires_at: fresh },
      { group_id: 11, platform: 'anthropic', state: 'normal', expires_at: '2020-01-01' },
      { group_id: 19, platform: 'openai', state: 'abnormal', expires_at: fresh },
      { group_id: 19, platform: 'gemini', state: 'rechecking', expires_at: fresh },
    ])
    const wrapper = await mountView(true)
    try {
      expect(getLiveGroups).not.toHaveBeenCalled()
      if (entry === 'create') {
        await wrapper.get('[data-tour="keys-create-btn"]').trigger('click')
        await wrapper.get('[data-testid="smart-routing-toggle"]').setValue(false)
        await wrapper.get('[data-tour="key-form-group"] button').trigger('click')
      } else {
        await wrapper.get('button[title="keys.clickToChangeGroup"]').trigger('click')
      }
      await flushPromises()
      expect(getLiveGroups).toHaveBeenCalledTimes(1)
      expect(getLiveGroups).toHaveBeenCalledWith(expect.any(AbortSignal))
      const options = wrapper.findAllComponents({ name: 'GroupOptionItem' })
      const badges = (name: string) => options.find(o => o.props('name') === name)!.findAll('.badge').map(b => b.text())
      expect(badges('GPT')).toEqual(['channelMonitorV2.cards.compactLive.normal'])
      expect(badges('Claude')).toEqual(['channelMonitorV2.cards.compactLive.pending'])
      expect(badges('Mixed')).toEqual([expect.stringMatching(/openai.*abnormal/i), expect.stringMatching(/gemini.*rechecking/i)])
      expect(badges('Kimi')).toEqual([])
      if (entry === 'switch') {
        const button = wrapper.get('button[title="keys.clickToChangeGroup"]')
        await button.trigger('click')
        await button.trigger('click')
        await flushPromises()
        expect(getLiveGroups).toHaveBeenCalledTimes(1)
        expect(badges('GPT')).toHaveLength(1)
      }
      expect(updateKey).not.toHaveBeenCalled()
    } finally {
      wrapper.unmount()
    }
  })

  it.each(['single', 'smart', 'switch'])('groups %s options by platform and sorts by the displayed rate', async entry => {
    getAvailableGroups.mockResolvedValue([
      { id: 1, name: 'DeepSeek API', platform: 'deepseek', rate_multiplier: 3.2 },
      { id: 2, name: 'GPT Plus', platform: 'openai', rate_multiplier: 10 },
      { id: 3, name: 'MiniMax', platform: 'minimax', rate_multiplier: 3.5 },
      { id: 4, name: 'DeepSeek Sub', platform: 'deepseek', rate_multiplier: 1.2 },
      { id: 5, name: 'GPT', platform: 'openai', rate_multiplier: 2 },
      { id: 6, name: 'DeepSeek VIP', platform: 'deepseek', rate_multiplier: 4 },
      { id: 7, name: 'GPT Pro', platform: 'openai', rate_multiplier: 2 },
    ])
    getUserGroupRates.mockResolvedValue({ 6: 0 })
    const wrapper = await mountView(true)
    if (entry === 'switch') {
      await wrapper.get('button[title="keys.clickToChangeGroup"]').trigger('click')
    } else {
      await wrapper.get('[data-tour="keys-create-btn"]').trigger('click')
      if (entry === 'single') await wrapper.get('[data-testid="smart-routing-toggle"]').setValue(false)
      const picker = entry === 'single' ? '[data-tour="key-form-group"]' : '[data-testid="smart-routing-groups"]'
      await wrapper.get(picker).get('button').trigger('click')
    }
    const names = wrapper.findAllComponents({ name: 'GroupOptionItem' }).map(option => option.props('name'))
    expect(names).toEqual(['DeepSeek VIP', 'DeepSeek Sub', 'DeepSeek API', 'GPT', 'GPT Pro', 'GPT Plus', 'MiniMax'])
    wrapper.unmount()
  })

  it('filters create/edit groups by provider and clears a hidden draft selection without saving', async () => {
    getAvailableGroups.mockResolvedValue(providerGroups)
    listKeys.mockResolvedValue({ items: [{ ...createApiKey(), group_id: 12 }], total: 1 })
    const wrapper = await mountView()
    await wrapper.get('[data-tour="keys-create-btn"]').trigger('click')
    expect(wrapper.get<HTMLInputElement>('[data-testid="smart-routing-toggle"]').element.checked).toBe(true)
    await wrapper.get('[data-testid="smart-routing-toggle"]').setValue(false)
    const filter = () => wrapper.findComponent({ name: 'GroupProviderFilter' })
    const select = () => wrapper.findComponent('[data-tour="key-form-group"]')
    for (const [label, ids] of [
      ['Anthropic', [11]], ['OpenAI', [12]], ['Chinese models', [20, 13, 14, 15]], ['Other', [16, 17, 18, 19]],
    ] as const) {
      await getButtonByText(filter(), label).trigger('click')
      expect(select().props('options').map((option: { value: number }) => option.value)).toEqual(ids)
    }
    await getButtonByText(filter(), 'All Groups').trigger('click')
    expect(select().props('options')).toHaveLength(providerGroups.length)
    await getButtonByText(wrapper, 'common.cancel').trigger('click')
    await getButtonByText(wrapper, 'common.edit').trigger('click')
    expect(wrapper.get<HTMLInputElement>('[data-testid="smart-routing-toggle"]').element.checked).toBe(false)
    expect(select().props('modelValue')).toBe(12)
    await getButtonByText(filter(), 'Chinese models').trigger('click')
    expect(select().props('modelValue')).toBeNull()
    await wrapper.get('#key-form').trigger('submit')
    expect(showError).toHaveBeenCalledWith('keys.groupRequired')
    expect(updateKey).not.toHaveBeenCalled()
    await getButtonByText(wrapper, 'common.cancel').trigger('click')
    await wrapper.get('[data-tour="keys-create-btn"]').trigger('click')
    expect(wrapper.get<HTMLInputElement>('[data-testid="smart-routing-toggle"]').element.checked).toBe(true)
    wrapper.unmount()
  })

  it('preserves mixed provider routes, reorders them, and saves the actual first group', async () => {
    getAvailableGroups.mockResolvedValue(providerGroups)
    listKeys.mockResolvedValue({ items: [{ ...createApiKey(), group_id: 12, group_ids: [12, 11, 18] }], total: 1 })
    const wrapper = await mountView()
    await wrapper.get('button[title="keys.clickToChangeGroup"]').trigger('click')
    expect(wrapper.get<HTMLInputElement>('[data-testid="smart-routing-toggle"]').element.checked).toBe(true)
    await getButtonByText(wrapper.findComponent({ name: 'GroupProviderFilter' }), 'Chinese models').trigger('click')
    const rows = () => wrapper.findAll('[data-testid="smart-routing-groups"] li')
    expect(rows().map(row => row.text())).toEqual(expect.arrayContaining([expect.stringContaining('GPT'), expect.stringContaining('Claude'), expect.stringContaining('Grok')]))
    await rows()[1].get('button[aria-label="keys.routeMoveUp"]').trigger('click')
    await rows()[2].get('button[aria-label="keys.routeRemove"]').trigger('click')
    await wrapper.get('#key-form').trigger('submit')
    await flushPromises()
    expect(updateKey).toHaveBeenCalledWith(1, expect.objectContaining({ group_id: 11, group_ids: [11, 12] }))
    wrapper.unmount()
  })

  it('marks a revoked backup and saves the draft order after the user removes it', async () => {
    const revoked = 18
    getAvailableGroups.mockResolvedValueOnce(providerGroups)
      .mockResolvedValue(providerGroups.filter(group => group.id !== revoked))
    listKeys.mockResolvedValue({ items: [{ ...createApiKey(), group_id: 12, group_ids: [12, 11, revoked] }], total: 1 })
    updateKey.mockRejectedValueOnce({ status: 403, reason: 'GROUP_NOT_ALLOWED', message: 'user is not allowed to bind this group' })
    const wrapper = await mountView()
    await getButtonByText(wrapper, 'common.edit').trigger('click')
    const rows = () => wrapper.findAll('[data-testid="smart-routing-groups"] li')
    await rows()[1].get('button[aria-label="keys.routeMoveUp"]').trigger('click')
    await wrapper.get('#key-form').trigger('submit')
    await flushPromises()
    expect(showError).toHaveBeenCalledWith('keys.groupNotAllowed')
    expect(rows().map(row => row.text())).toEqual([
      expect.stringContaining('Claude'), expect.stringContaining('GPT'), expect.stringContaining('#18 keys.routeUnavailable'),
    ])
    await rows()[2].get('button[aria-label="keys.routeRemove"]').trigger('click')
    await wrapper.get('#key-form').trigger('submit')
    await flushPromises()
    expect(updateKey).toHaveBeenLastCalledWith(1, expect.objectContaining({ group_id: 11, group_ids: [11, 12] }))
    expect(showSuccess).toHaveBeenCalledWith('keys.keyUpdatedSuccess')
    wrapper.unmount()
  })

  it('does not mark saved groups as unavailable when the group list fails to load', async () => {
    getAvailableGroups.mockRejectedValueOnce(new Error('offline'))
    listKeys.mockResolvedValue({ items: [{ ...createApiKey(), group_id: 12, group_ids: [12, 11] }], total: 1 })
    const log = vi.spyOn(console, 'error').mockImplementation(() => {})
    try {
      const wrapper = await mountView()
      await getButtonByText(wrapper, 'common.edit').trigger('click')
      const routes = wrapper.get('[data-testid="smart-routing-groups"]')
      expect(routes.text()).toContain('#12')
      expect(routes.text()).not.toContain('keys.routeUnavailable')
      wrapper.unmount()
    } finally {
      log.mockRestore()
    }
  })

  it('requires a selected route and allows adding across provider filters', async () => {
    getMySubscriptions.mockResolvedValue([41, 42].map(id => ({
      id, status: 'active', starts_at: '2000-01-01T00:00:00Z', expires_at: '2099-12-01T00:00:00Z',
      group: { name: 'Monthly', weekly_limit_usd: 10 }, weekly_usage_usd: 3
    })))
    getAvailableGroups.mockResolvedValue(providerGroups)
    const wrapper = await mountView()
    await wrapper.get('[data-tour="keys-create-btn"]').trigger('click')
    expect(wrapper.get<HTMLInputElement>('[data-testid="smart-routing-toggle"]').element.checked).toBe(true)
    await wrapper.get('#key-form').trigger('submit')
    expect(showError).toHaveBeenCalledWith('keys.groupRequired')
    const routeSelect = () => wrapper.get('[data-testid="smart-routing-groups"]').findComponent({ name: 'Select' })
    routeSelect().vm.$emit('update:modelValue', 12)
    await nextTick()
    await getButtonByText(wrapper.findComponent({ name: 'GroupProviderFilter' }), 'Anthropic').trigger('click')
    routeSelect().vm.$emit('update:modelValue', 11)
    await nextTick()
    expect(wrapper.findAll('[data-testid="smart-routing-groups"] li')).toHaveLength(2)
    expect(routeSelect().props('options')).toHaveLength(0)
    await wrapper.get('[data-tour="key-form-name"]').setValue('Mixed route')
    const source = wrapper.get('#api-key-billing-source')
    expect(source.find('input:checked').exists()).toBe(false)
    expect(source.findAll('input').map(o => o.attributes('value'))).toEqual(['balance', 'subscription'])
    await source.get('input[value="subscription"]').setValue()
    await wrapper.get('#key-form').trigger('submit')
    expect(createKey).not.toHaveBeenCalled()
    await wrapper.get('input[name="entitlement"][value="42"]').setValue()
    await nextTick()
    await wrapper.get('#key-form').trigger('submit')
    await flushPromises()
    expect(createKey).toHaveBeenCalledTimes(1)
    expect(createKey.mock.calls[0][1]).toBe(12)
    expect(createKey.mock.calls[0][8]).toEqual([12, 11])
    expect(createKey.mock.calls[0].slice(9)).toEqual(['subscription', 42])
    await wrapper.get('[data-tour="keys-create-btn"]').trigger('click')
    expect(wrapper.get<HTMLInputElement>('[data-testid="smart-routing-toggle"]').element.checked).toBe(true)
    expect(wrapper.findAll('[data-testid="smart-routing-groups"] li')).toHaveLength(0)
    wrapper.unmount()
  })

  const benefit = (id: number) => ({
    campaign_id: id, title: 'Festival', group_name: 'Holiday', group_id: 8, usable: 123456,
    next_expiry: '2099-12-02T13:00:00Z', state: 'active'
  })
  const openForm = async () => {
    const wrapper = await mountView()
    await wrapper.get('[data-tour="keys-create-btn"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-tour="key-form-name"]').setValue('Gift')
    return wrapper
  }

  it('keeps normal routes while choosing one campaign among duplicate titles and groups', async () => {
    benefits.mockResolvedValue([41, 42, 43, 44, 45].map(benefit))
    getAvailableGroups.mockResolvedValue(providerGroups)
    const wrapper = await openForm()
    expect(benefits).toHaveBeenCalledWith('active')
    expect(wrapper.find('input[name="funding"]:checked').exists()).toBe(false)
    wrapper.get('[data-testid="smart-routing-groups"]').findComponent({ name: 'Select' }).vm.$emit('update:modelValue', 12)
    await nextTick()
    await wrapper.get('input[value="activity"]').setValue()
    expect(wrapper.find('input[name="entitlement"]:checked').exists()).toBe(false)
    expect(wrapper.find('[data-testid="smart-routing-toggle"]').exists()).toBe(false)
    expect(wrapper.get('#key-form').text()).not.toContain('keys.customKeyLabel')
    await wrapper.get('#key-form').trigger('submit')
    expect(createBenefitKey).not.toHaveBeenCalled()
    await wrapper.get('input[value="balance"]').setValue()
    expect(wrapper.findAll('[data-testid="smart-routing-groups"] li')).toHaveLength(1)
    await wrapper.get('input[value="activity"]').setValue()
    await wrapper.get('#key-form input[type="search"]').setValue('#42')
    expect(wrapper.findAll('input[name="entitlement"]')).toHaveLength(1)
    await wrapper.get('input[name="entitlement"][value="42"]').setValue()
    expect(wrapper.get('#key-form').text()).toContain('Festival · #42')
    expect(wrapper.get('#key-form').text()).toContain('keys.groupFixed')
    await wrapper.get('#key-form').trigger('submit')
    await flushPromises()
    expect(createBenefitKey).toHaveBeenCalledWith(42, expect.any(String), {name:'Gift', ip_whitelist:[], ip_blacklist:[]})
    expect(createKey).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('requires an explicit source even for a single campaign and retries the same operation', async () => {
    benefits.mockResolvedValue([benefit(31)])
    createBenefitKey.mockRejectedValueOnce(new Error('timeout'))
    const wrapper = await openForm()
    expect(wrapper.find('input[name="funding"]:checked').exists()).toBe(false)
    await wrapper.get('input[value="activity"]').setValue()
    expect(wrapper.find('input[name="entitlement"]').exists()).toBe(false)
    await wrapper.get('#key-form').trigger('submit')
    await flushPromises()
    await wrapper.get('#key-form').trigger('submit')
    await flushPromises()
    expect(createBenefitKey.mock.calls[0][0]).toBe(31)
    expect(createBenefitKey.mock.calls[1]).toEqual(createBenefitKey.mock.calls[0])
    expect(createKey).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('does not replace a stale campaign with the last remaining one or wallet', async () => {
    benefits.mockResolvedValueOnce([benefit(41), benefit(42)]).mockResolvedValue([benefit(41)])
    createBenefitKey.mockRejectedValueOnce({reason:'ACTIVITY_ALLOWANCE_UNAVAILABLE'})
    const wrapper = await openForm()
    await wrapper.get('input[value="activity"]').setValue()
    await wrapper.get('input[name="entitlement"][value="42"]').setValue()
    await wrapper.get('#key-form').trigger('submit')
    await flushPromises()
    expect(showError).toHaveBeenCalledWith('keys.benefitStale')
    expect(wrapper.text()).toContain('keys.benefitStale')
    await wrapper.get('#key-form').trigger('submit')
    await flushPromises()
    expect(createBenefitKey).toHaveBeenCalledTimes(1)
    expect(createKey).not.toHaveBeenCalled()
    await wrapper.get('input[name="entitlement"][value="41"]').setValue()
    await wrapper.get('#key-form').trigger('submit')
    await flushPromises()
    expect(createBenefitKey.mock.calls[1][0]).toBe(41)
    wrapper.unmount()
  })

  it('does not default to wallet when benefits fail to load', async () => {
    benefits.mockRejectedValueOnce(new Error('offline'))
    const wrapper = await openForm()
    expect(wrapper.get('#key-form').text()).toContain('keys.benefitLoadError')
    expect(wrapper.find('input[name="funding"]:checked').exists()).toBe(false)
    expect(wrapper.find('input[value="activity"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it.each([
    ['active', 25, 'Active', 'bg-emerald-500'],
    ['active', 80, 'Active', 'bg-yellow-500'],
    ['spent', 100, 'Quota exhausted', 'bg-red-500'],
    ['expired', 25, 'Expired', 'bg-emerald-500'],
    ['frozen', 25, 'activities.benefit.state.frozen', 'bg-emerald-500'],
    ['held', 25, 'activities.benefit.state.held', 'bg-emerald-500']
  ] as const)('shows shared reward usage for %s at %i percent without changing the switch', async (state, used, label, color) => {
    const activity = { campaign_id: 31, title: 'New Year', granted: 100, used, remaining: state === 'active' ? 100 - used : 0, next_expiry: null, state }
    const item = { ...createApiKey(), billing_source: 'activity', activity }
    listKeys.mockResolvedValue({ items: [item, { ...item, id: 2, status: 'inactive' }], total: 2 })
    const wrapper = await mountView()
    expect(wrapper.findAll('[data-test="status"]').map(el => el.text())).toEqual([label, 'Inactive'])
    for (const usage of wrapper.findAll('[data-test="usage"]')) {
      expect(usage.text()).toContain('New Year')
      expect(usage.text()).toContain(used + ' / 100 Token')
      const bar = usage.get('[role="progressbar"]')
      expect(bar.attributes('aria-valuenow')).toBe(String(used))
      expect(bar.get('div').classes()).toContain(color)
    }
  })

  it('keeps the existing USD quota display for regular keys', async () => {
    listKeys.mockResolvedValue({ items: [{ ...createApiKey(), quota: 10, quota_used: 4 }], total: 1 })
    const usage = (await mountView()).get('[data-test="usage"]')
    expect(usage.text()).toContain('$4.00 / $10.00')
    expect(usage.get('[role="progressbar"]').attributes('aria-valuenow')).toBe('40')
  })

  it('keeps the assigned group and funding on an activity key while editing its name', async () => {
    listKeys.mockResolvedValue({ items: [{ ...createApiKey(), billing_source: 'activity', activity: { campaign_id: 31, remaining: 7000, next_expiry: null }, group_id: 12, group: providerGroups[1] }], total: 1 })
    const wrapper = await mountView()
    expect(wrapper.text()).toContain('activities.keySource')
    expect(wrapper.get('[data-test="usage"] a').attributes('href')).toBe('/activities?campaign=31')
    expect(wrapper.get('[data-test="usage"]').text()).not.toContain('$')
    await getButtonByText(wrapper, 'common.edit').trigger('click')
    expect(wrapper.find('#api-key-billing-source').exists()).toBe(false)
    expect(wrapper.find('[data-testid="smart-routing-toggle"]').exists()).toBe(false)
    await wrapper.get('[data-tour="key-form-name"]').setValue('Benefit')
    await wrapper.get('#key-form').trigger('submit')
    await flushPromises()
    expect(updateKey).toHaveBeenCalledWith(1, expect.objectContaining({ name: 'Benefit' }))
    for (const field of ['billing_source', 'billing_subscription_id', 'group_id', 'group_ids', 'quota', 'rate_limit_5h']) {
      expect(updateKey.mock.calls[0][1]).not.toHaveProperty(field)
    }
    wrapper.unmount()
  })

  it('defaults a legacy subscription key to subscription and saves an explicit switch to wallet balance', async () => {
    getAvailableGroups.mockResolvedValue(providerGroups)
    listKeys.mockResolvedValue({ items: [{ ...createApiKey(), group_id: 12, group: { ...providerGroups[1], subscription_type: 'subscription' } }], total: 1 })
    const wrapper = await mountView()
    await getButtonByText(wrapper, 'common.edit').trigger('click')
    const source = wrapper.getComponent('#api-key-billing-source')
    expect(source.props('modelValue')).toBe('subscription')
    source.vm.$emit('update:modelValue', 'balance')
    await nextTick()
    await wrapper.get('#key-form').trigger('submit')
    await flushPromises()
    expect(updateKey).toHaveBeenCalledWith(1, expect.objectContaining({ billing_source: 'balance', group_id: 12 }))
    wrapper.unmount()
  })

  it.each([false, true])('keeps full group presentation in single and smart selection (editing=%s)', async (editing) => {
    const groups = [
      { id: 11, name: 'Claude', platform: 'anthropic', rate_multiplier: 0.8, description: 'Claude package' },
      { id: 12, name: 'GPT', platform: 'openai', rate_multiplier: 0.2, description: 'Astra only',
        peak_rate_enabled: true, peak_start: '18:00', peak_end: '23:00', peak_rate_multiplier: 0.4 },
    ]
    getAvailableGroups.mockResolvedValue(groups)
    getUserGroupRates.mockResolvedValue({ 12: 0.16 })
    listKeys.mockResolvedValue({ items: [{ ...createApiKey(), group_id: 11 }], total: 1 })
    const wrapper = await mountView(true)
    if (editing) await getButtonByText(wrapper, 'common.edit').trigger('click')
    else await wrapper.get('[data-tour="keys-create-btn"]').trigger('click')

    const toggle = wrapper.get('[data-testid="smart-routing-toggle"]')
    await toggle.setValue(false)
    expect(toggle.element.parentElement?.parentElement?.textContent).toContain('keys.groupLabel')
    const provider = wrapper.findComponent({ name: 'GroupProviderFilter' })
    expect(provider.element.compareDocumentPosition(toggle.element) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    const single = wrapper.findComponent('[data-tour="key-form-group"]')
    await single.get('button').trigger('click')
    const normalOptions = single.findAllComponents({ name: 'GroupOptionItem' })
    const normalGPT = normalOptions.find(option => option.props('name') === 'GPT')!
    const normalProps = normalGPT.props()
    expect(normalGPT.text()).toContain('Astra only')
    expect(normalGPT.text()).toContain('0.16x')
    expect(normalGPT.text()).toContain('×0.4')
    await single.findAll('[role="option"]')[0].trigger('click')

    await toggle.setValue(true)
    const routes = wrapper.get('[data-testid="smart-routing-groups"]')
    expect(routes.findComponent({ name: 'GroupBadge' }).props()).toMatchObject({ name: 'Claude', platform: 'anthropic', rateMultiplier: 0.8 })
    const add = routes.findComponent({ name: 'Select' })
    await add.get('button').trigger('click')
    expect(add.get('input').attributes('placeholder')).toBe('keys.searchGroup')
    expect(add.findComponent({ name: 'GroupOptionItem' }).props()).toEqual(normalProps)
    await add.get('input').setValue('GPT')
    await add.get('[role="option"]').trigger('click')
    const selected = routes.findAllComponents({ name: 'GroupBadge' })
    expect(selected.map(badge => badge.props('name'))).toEqual(['Claude', 'GPT'])
    expect(selected[1].props()).toMatchObject({ platform: 'openai', rateMultiplier: 0.2, userRateMultiplier: 0.16, peakRateEnabled: true, peakRateMultiplier: 0.4 })
    expect(selected[1].text()).toContain('0.16x')
    expect(selected[0].classes()).not.toEqual(selected[1].classes())
    wrapper.unmount()
  })

  it('combines inline provider and text filters; only selecting a group saves the change', async () => {
    getAvailableGroups.mockResolvedValue(providerGroups)
    const wrapper = await mountView()
    const open = () => wrapper.get('button[title="keys.clickToChangeGroup"]').trigger('click')
    await open()
    const filter = () => wrapper.findComponent({ name: 'GroupProviderFilter' })
    const optionNames = () => wrapper.findAllComponents({ name: 'GroupOptionItem' }).map(option => option.props('name'))
    await getButtonByText(filter(), 'Chinese models').trigger('click')
    expect(optionNames()).toEqual(['国产模型', 'Kimi', 'DeepSeek', 'GLM'])
    await wrapper.get('input[placeholder="keys.searchGroup"]').setValue('qWeN')
    expect(optionNames()).toEqual(['国产模型'])
    expect(updateKey).not.toHaveBeenCalled()
    await getButtonByText(wrapper, '国产模型').trigger('click')
    await flushPromises()
    expect(updateKey).toHaveBeenCalledWith(1, { group_id: 20 })
    await open()
    expect(filter().props('modelValue')).toBeNull()
    expect(optionNames()).toHaveLength(providerGroups.length)
    wrapper.unmount()
  })

  it('opens bulk editing with only selected visible keys', async () => {
    const wrapper = await mountView()
    const table = wrapper.findComponent({ name: 'DataTable' })
    expect(table.props('selectable')).toBe(true)
    table.vm.$emit('update:selectedKeys', [1, 99])
    await nextTick()
    await wrapper.get('[data-test="bulk-edit-keys"]').trigger('click')
    const modal = wrapper.findComponent({ name: 'BulkEditKeysModal' })
    expect(modal.props('show')).toBe(true)
    expect(modal.props('selectedKeys').map((key: ApiKey) => key.id)).toEqual([1])
    wrapper.unmount()
  })

  it.each(['filter', 'page size', 'sort'])('clears selection on %s changes', async (change) => {
    const wrapper = await mountView()
    const table = wrapper.findComponent({ name: 'DataTable' })
    table.vm.$emit('update:selectedKeys', [1])
    await nextTick()
    if (change === 'filter') {
      wrapper.findComponent({ name: 'SearchInput' }).vm.$emit('search')
    } else if (change === 'page size') {
      await wrapper.get('[data-test="page-size-50"]').trigger('click')
    } else {
      table.vm.$emit('sort', 'created_at', 'asc')
    }
    await flushPromises()
    expect(table.props('selectedKeys')).toEqual([])
    expect(wrapper.find('[data-test="bulk-edit-keys"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('removes successful keys from the selection and refreshes the table', async () => {
    listKeys.mockResolvedValue({
      items: [createApiKey(), { ...createApiKey(), id: 2, name: 'Second' }],
      total: 2, pages: 1
    })
    const wrapper = await mountView()
    const table = wrapper.findComponent({ name: 'DataTable' })
    table.vm.$emit('update:selectedKeys', [1, 2])
    await nextTick()
    await wrapper.get('[data-test="bulk-edit-keys"]').trigger('click')
    wrapper.findComponent({ name: 'BulkEditKeysModal' }).vm.$emit('updated', [1])
    await flushPromises()
    expect(listKeys).toHaveBeenCalledTimes(2)
    expect(table.props('selectedKeys')).toEqual([2])
    wrapper.unmount()
  })

  it('drops keys that are no longer visible after a refresh', async () => {
    const wrapper = await mountView()
    const table = wrapper.findComponent({ name: 'DataTable' })
    table.vm.$emit('update:selectedKeys', [1])
    await nextTick()
    listKeys.mockResolvedValue({ items: [], total: 0, pages: 0 })
    await wrapper.get('button[title="Refresh"]').trigger('click')
    await flushPromises()
    expect(table.props('selectedKeys')).toEqual([])
    wrapper.unmount()
  })

  it('shows a hidden column when toggled and persists the preference', async () => {
    const wrapper = await mountView()

    await wrapper.get('button[title="Column Settings"]').trigger('click')
    await getButtonByText(wrapper, 'Rate Limit').trigger('click')
    await nextTick()

    expect(visibleColumnKeys(wrapper)).toContain('rate_limit')
    expect(localStorage.getItem('api-key-hidden-columns')).toBe(
      JSON.stringify(['id', 'last_used_at', 'last_used_ip'])
    )
    expect(localStorage.getItem('api-key-column-settings-version')).toBe('3')
  })

  it('shows the API key ID column when toggled', async () => {
    const wrapper = await mountView()

    await wrapper.get('button[title="Column Settings"]').trigger('click')
    await getButtonByText(wrapper, 'ID').trigger('click')
    await nextTick()

    expect(visibleColumnKeys(wrapper)).toContain('id')
    expect(wrapper.get('[data-test="key-id"]').text()).toBe('#1')
    expect(visibleColumnMeta(wrapper).find((column) => column.key === 'id')?.sortable).toBe(true)
  })

  it('shows the last used IP column when toggled', async () => {
    listKeys.mockResolvedValueOnce({
      items: [{ ...createApiKey(), last_used_ip: '203.0.113.10' }],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    const wrapper = await mountView()

    await wrapper.get('button[title="Column Settings"]').trigger('click')
    await getButtonByText(wrapper, 'Last Used IP').trigger('click')
    await nextTick()

    expect(visibleColumnKeys(wrapper)).toContain('last_used_ip')
    expect(wrapper.get('[data-test="last-used-ip"]').text()).toBe('203.0.113.10')
  })

  it('restores column preferences from localStorage on mount', async () => {
    localStorage.setItem('api-key-hidden-columns', JSON.stringify(['group', 'created_at']))
    localStorage.setItem('api-key-column-settings-version', '1')

    const wrapper = await mountView()

    expect(visibleColumnKeys(wrapper)).toEqual([
      'name',
      'key',
      'current_concurrency',
      'usage',
      'rate_limit',
      'expires_at',
      'status',
      'last_used_at',
      'actions',
    ])
    expect(localStorage.getItem('api-key-hidden-columns')).toBe(
      JSON.stringify(['group', 'created_at', 'last_used_ip', 'id'])
    )
    expect(localStorage.getItem('api-key-column-settings-version')).toBe('3')
  })

  it('does not include always-visible columns in the toggleable menu', async () => {
    const wrapper = await mountView()

    await wrapper.get('button[title="Column Settings"]').trigger('click')
    await nextTick()

    const columnMenuText = wrapper.text()
    expect(columnMenuText).toContain('API Key')
    expect(columnMenuText).toContain('ID')
    expect(columnMenuText).toContain('Current Concurrency')
    expect(columnMenuText).toContain('Rate Limit')
    expect(columnMenuText).toContain('Last Used IP')
    expect(columnMenuText).not.toContain('Name')
    expect(columnMenuText).not.toContain('Actions')
  })

  it('renders the current concurrency value', async () => {
    const wrapper = await mountView()

    expect(wrapper.get('[data-test="current-concurrency"]').text()).toBe('3')
  })

  it('marks current concurrency as sortable', async () => {
    const wrapper = await mountView()

    const currentConcurrencyColumn = visibleColumnMeta(wrapper).find(
      (column) => column.key === 'current_concurrency'
    )
    expect(currentConcurrencyColumn?.sortable).toBe(true)
  })

  it.each([
    { key: 'current_concurrency', order: 'asc' },
    { key: 'group', order: 'asc' },
    { key: 'group', order: 'desc' },
  ] as const)('keeps filters and resets pagination when sorting $key $order', async ({ key, order }) => {
    getAvailableGroups.mockResolvedValue([{ id: 42, name: 'OpenAI' }])
    const wrapper = await mountView()

    await wrapper.get('[data-test="page-size-50"]').trigger('click')
    await flushPromises()

    await wrapper.findComponent({ name: 'SearchInput' }).vm.$emit('update:modelValue', 'target')
    await wrapper.findComponent({ name: 'SearchInput' }).vm.$emit('search')
    await flushPromises()

    const selects = wrapper.findAllComponents({ name: 'Select' })
    await selects[0].vm.$emit('update:modelValue', 42)
    await flushPromises()
    await selects[1].vm.$emit('update:modelValue', 'active')
    await flushPromises()

    await wrapper.get('[data-test="page-2"]').trigger('click')
    await flushPromises()
    const table = wrapper.findComponent({ name: 'DataTable' })
    expect(visibleColumnMeta(wrapper).find((column) => column.key === key)?.sortable).toBe(true)
    listKeys.mockClear()

    table.vm.$emit('sort', key, order)
    await flushPromises()

    expect(listKeys).toHaveBeenLastCalledWith(
      1,
      50,
      {
        search: 'target',
        status: 'active',
        group_id: 42,
        sort_by: key,
        sort_order: order,
      },
      expect.objectContaining({ signal: expect.any(AbortSignal) })
    )
  })
  describe('usage stats loading', () => {
    it('renders the key list without waiting for slow usage stats', async () => {
      let resolveUsage!: (value: { stats: Record<string, unknown> }) => void
      getDashboardApiKeysUsage.mockReturnValue(new Promise((resolve) => { resolveUsage = resolve }))
      const wrapper = await mountView()

      const table = wrapper.findComponent({ name: 'DataTable' })
      expect(table.props('loading')).toBe(false)
      expect(table.props('data')).toHaveLength(1)
      expect(wrapper.find('[data-test="usage-pending"]').exists()).toBe(true)

      resolveUsage({
        stats: { 1: { api_key_id: 1, today_actual_cost: 0.5, total_actual_cost: 12.25 } },
      })
      await flushPromises()
      expect(wrapper.find('[data-test="usage-pending"]').exists()).toBe(false)
      expect(wrapper.get('[data-test="usage"]').text()).toContain('$12.2500')
    })

    it('stops showing usage placeholders when the usage request fails', async () => {
      const consoleError = vi.spyOn(console, 'error').mockImplementation(() => {})
      getDashboardApiKeysUsage.mockRejectedValue(new Error('timeout'))
      const wrapper = await mountView()

      expect(wrapper.find('[data-test="usage-pending"]').exists()).toBe(false)
      expect(wrapper.get('[data-test="usage"]').text()).toContain('$0.0000')
      consoleError.mockRestore()
    })
  })
})

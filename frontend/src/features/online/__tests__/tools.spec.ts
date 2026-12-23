import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { reactive } from 'vue'
import { importLink, manual } from '@/features/connect/config'
import { userMenu, menuRules } from '@/utils/memberMenu'
import { guides, nativeTools } from '@/utils/nativeTools'
import GuideMenu from '@/components/layout/GuideMenu.vue'
import KeyChooser from '../KeyChooser.vue'
import TokenRankingView from '@/views/user/TokenRankingView.vue'
import tools from '@/i18n/locales/zh/tools'

const { list, get } = vi.hoisted(() => ({ list: vi.fn(), get: vi.fn() }))
const auth = reactive({ user: { id: 42, email: 'me@example.test' } })
const route = reactive({ path: '/online' })
vi.mock('@/api/keys', () => ({ keysAPI: { list } }))
vi.mock('@/api/client', () => ({ apiClient: { get } }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => auth }))
vi.mock('vue-router', () => ({ useRoute: () => route }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot/></main>' } }))
const global = {
  plugins: [
    createI18n({
      legacy: false,
      locale: 'zh',
      messages: { zh: { ...tools, keys: { billingBalance: '普通余额' }, common: { loading: '加载' } } }
    })
  ],
  stubs: { RouterLink: { template: '<a><slot/></a>' } }
}

describe('application links', () => {
  beforeEach(() => {
    get.mockReset()
  })

  it('keeps old visibility and positions, retaining the store link and no duplicate embeds', () => {
    const entries = userMenu(
      {
        custom_menu_items: [...nativeTools.map((i) => i.previous), '/custom/shop'].map((path, i) => ({
          id: path.split('/')[2],
          label: i === 2 ? '兑换码购买' : 'old',
          visibility: 'user',
          url: '',
          sort_order: i,
          icon_svg: ''
        }))
      },
      false,
      (k) => k
    )
    const rules = menuRules(entries, [{ path: nativeTools[1].previous, group: 'benefits', hidden: true }])
    expect(rules[0]).toEqual({ path: '/token-ranking', group: 'benefits', hidden: true })
    expect(rules.filter((i) => i.path.startsWith('/custom/')).map((i) => i.path)).toEqual(['/custom/shop'])
    expect(rules.filter((i) => i.path === '/online')).toHaveLength(1)
  })
  it('expands and collapses all four guides and follows route activation', async () => {
    const view = mount(GuideMenu, { global, props: { collapsed: false } })
    expect(view.findAll('a')).toHaveLength(0)
    await view.get('button').trigger('click')
    expect(view.findAll('a').map((a) => a.attributes('to'))).toEqual(guides.map((g) => g.path))
    await view.get('button').trigger('click')
    expect(view.get('button').attributes('aria-expanded')).toBe('false')
    route.path = '/connect/codex'
    await flushPromises()
    expect(view.get('a.sidebar-link-active').text()).toBe('Codex')
    view.unmount()
  })
  it.each(['claude', 'claude-desktop', 'codex', 'dsh'] as const)(
    'builds %s provider links with a single endpoint and model',
    (client) => {
      const link = new URL(importLink(client, 'https://example.org', 'Site', 'dummy', 'my-model'))
      expect(link.protocol).toBe('ccswitch:')
      expect(link.searchParams.get('app')).toBe(client)
      expect(link.searchParams.get('endpoint')).toBe('https://example.org' + (client === 'dsh' ? '/v1' : ''))
      if (client === 'dsh' || client === 'codex') expect(link.searchParams.get('model')).toBe('my-model')
      const snippets = manual(client, 'https://example.org', 'my-secret', 'my-model')
      expect(snippets.filter((s) => s.secret).every((s) => s.code.includes('my-secret'))).toBe(true)
      expect(snippets.filter((s) => !s.secret).every((s) => !s.code.includes('my-secret'))).toBe(true)
    }
  )
  it('only offers active owned keys, requires an explicit choice and clears it on owner change', async () => {
    const key = { id: 1, name: 'Visible', user_id: 42, status: 'active', key: 'synthetic' }
    list.mockResolvedValue({
      pages: 1,
      items: [key, { ...key, user_id: 21 }, { ...key, status: 'expired' }, { ...key, quota: 1, quota_used: 1 }]
    })
    const view = mount(KeyChooser, { global, props: { modelValue: null } })
    await flushPromises()
    expect(view.findAll('option')).toHaveLength(2)
    expect(view.html()).not.toContain('synthetic')
    expect(view.get('select').element.value).toBe('')
    await view.get('select').setValue('1')
    expect(view.emitted('update:modelValue')?.at(-1)).toEqual([key])
    await view.setProps({ modelValue: key })
    auth.user.id = 21
    await flushPromises()
    expect(view.emitted('update:modelValue')?.at(-1)).toEqual([null])
    view.unmount()
    auth.user.id = 42
  })
  it('uses Chinese units without rounding across thresholds and can show every exact count', async () => {
    const counts = [1e12, 1e8, 99999999, 9e7, 1e6, 1e4, 9999]
    const top = counts.map((tokens, i) => ({ name: 'User' + i, tokens, rank: i + 1 }))
    get.mockResolvedValue({
      data: { top, me: top[3], ahead_percent: 42.8, gap: 9999999, updated_at: new Date().toISOString(), start: '2026-12-19', end: '2026-12-20' }
    })
    const view = mount(TokenRankingView, { global })
    await flushPromises()
    const totals = () => view.findAll('.total').map((el) => el.text())
    expect(view.get('.result').text()).toContain('今日十强')
    expect(view.get('.result').text()).toContain('42.8%')
    expect(view.findAll('li')).toHaveLength(4)
    expect(totals()).toEqual(['1 万亿', '1 亿', '9,999.99 万', '9,000 万', '100 万', '1 万', '9,999'])
    expect(view.findAll('.stage article').map((entry) => entry.get('.index').text())).toEqual(['#1', '#2', '#3'])
    expect(new Set(view.findAll('.planet').map((planet) => planet.attributes('src'))).size).toBe(3)
    expect(view.get('.personal').text()).toContain('9,000 万')
    expect(view.get('.gap').text()).toContain('999.99 万')
    expect(view.text()).not.toContain('兆')
    await view.get('input[type="checkbox"]').setValue(true)
    expect(totals()).toEqual(counts.map((n) => n.toLocaleString('zh')))
    expect(view.get('.personal').text()).toContain('90,000,000')
    expect(view.get('.gap').text()).toContain('9,999,999')
    await view.get('input[type="search"]').setValue('#1')
    expect(view.findAll('li')).toHaveLength(1)
    expect(view.get('li .total').text()).toBe('1,000,000,000,000')
    view.unmount()
  })

  it('distinguishes a tie from an unranked user and a first place finish', async () => {
    const top = [1, 2].map((rank) => ({ name: 'User' + rank, rank, tokens: 100000000 }))
    const data = { top, gap: 0, updated_at: new Date().toISOString(), start: '2026-12-19', end: '2026-12-20' }
    get.mockResolvedValueOnce({ data: { ...data, me: top[1] } })
      .mockResolvedValueOnce({ data: { ...data, me: top[0] } })
      .mockResolvedValueOnce({ data: { ...data, me: null, top: [] } })
    const view = mount(TokenRankingView, { global })
    await flushPromises()
    expect(view.get('.gap').text()).toBe(tools.rank.tie)
    expect(view.get('.result').text()).toContain('今日亚军')
    expect(view.get('.result').text()).not.toContain('%')
    expect(view.findAll('.planet')).toHaveLength(2)
    await view.get('.period button:nth-child(2)').trigger('click')
    await flushPromises()
    expect(view.get('.gap').text()).toBe(tools.rank.first)
    expect(view.get('.result').text()).toContain('本周冠军')
    await view.get('.period button:first-child').trigger('click')
    await flushPromises()
    expect(view.find('.stage').exists()).toBe(false)
    expect(view.text()).toContain(tools.rank.none)
    expect(view.text()).toContain(tools.rank.empty)
    view.unmount()
  })

  it.each([[10, '今日十强'], [11, '今日前 50 名'], [50, '今日前 50 名'], [51, '']] as const)(
    'awards the correct distinction for rank %i',
    async (rank, honor) => {
      const top = Array.from({ length: 51 }, (_, i) => ({ rank: i + 1, name: 'User' + i, tokens: 100 - i }))
      get.mockResolvedValue({
        data: { top: top.slice(0, 50), me: top[rank - 1], gap: 1, updated_at: new Date().toISOString(), start: '2026-12-19', end: '2026-12-20' }
      })
      const view = mount(TokenRankingView, { global })
      await flushPromises()
      expect(view.find('.result b').exists()).toBe(Boolean(honor))
      if (honor) expect(view.get('.result b').text()).toBe(honor)
      expect(view.findAll('li')).toHaveLength(47)
      expect(view.findAll('.place.elite')).toHaveLength(7)
      view.unmount()
    }
  )

  it('matches only the current email locally, even when ranked outside the top 50', async () => {
    const me = { rank: 51, tokens: 99, name: 'Tester' }
    get.mockResolvedValue({
      data: { me, top: [], gap: 33, updated_at: new Date().toISOString(), start: '2026-12-19', end: '2026-12-20' }
    })
    const view = mount(TokenRankingView, { global })
    await flushPromises()
    await view.get('input[type="search"]').setValue('me@example.test')
    expect(view.get('li').text()).toContain('#51')
    await view.get('input[type="search"]').setValue('other@example.test')
    expect(view.findAll('li')).toHaveLength(0)
    expect(get).toHaveBeenCalledOnce()
    await view.get('button:nth-child(2)').trigger('click')
    expect(get.mock.calls[1][1].params).toEqual({ period: 'week' })
    view.unmount()
  })
})

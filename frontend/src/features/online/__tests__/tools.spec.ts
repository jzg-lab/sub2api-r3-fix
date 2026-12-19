import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { describe, expect, it, vi } from 'vitest'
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
  it('matches only the current email locally, even when ranked outside the top 50', async () => {
    const me = { rank: 51, tokens: 99, name: 'Tester' }
    get.mockResolvedValue({
      data: { me, top: [], gap: 33, updated_at: new Date().toISOString(), start: '2026-12-19', end: '2026-12-20' }
    })
    const view = mount(TokenRankingView, { global })
    await flushPromises()
    await view.get('input').setValue('me@example.test')
    expect(view.get('li').text()).toContain('#51')
    await view.get('input').setValue('other@example.test')
    expect(view.findAll('li')).toHaveLength(0)
    expect(get).toHaveBeenCalledOnce()
    await view.get('button:nth-child(2)').trigger('click')
    expect(get.mock.calls[1][1].params).toEqual({ period: 'week' })
    view.unmount()
  })
})

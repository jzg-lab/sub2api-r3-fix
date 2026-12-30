import { afterEach, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { viewGlobals } from '@/__tests__/view'
import { apiClient } from '@/api/client'
import AvailableChannelsTable from '@/components/channels/AvailableChannelsTable.vue'
import AvailableChannelsView from '../AvailableChannelsView.vue'

enableAutoUnmount(afterEach)
afterEach(() => { vi.restoreAllMocks() })

it('filters individual sections, preserves whole channel hits and tolerates missing user rates', async () => {
  const platforms = [
    { platform: 'anthropic', groups: [{ name: 'Gold' }], supported_models: [{ name: 'sonnet' }] },
    { platform: 'openai', groups: [{ name: 'Silver' }], supported_models: [{ name: 'gpt-5' }] }
  ]
  const channels = [{ name: 'Public', description: 'Standard', platforms }]
  const get = vi.spyOn(apiClient, 'get').mockImplementation(async path => {
    if (path === '/channels/available') return { data: channels }
    if (path === '/groups/rates') return { data: { 5: 0.85 } }
    throw new Error(path)
  })
  const global = viewGlobals()
  const page = mount(AvailableChannelsView, { global: { ...global, stubs: { ...global.stubs, AvailableChannelsTable: true } } })
  await flushPromises()
  const table = page.getComponent(AvailableChannelsTable)
  expect(table.props('userGroupRates')).toEqual({ 5: 0.85 })
  for (const [query, expected] of [
    ['  GOLD ', ['anthropic']], ['gpt', ['openai']], ['ANTHROPIC', ['anthropic']],
    ['Standard', ['anthropic', 'openai']], ['Public', ['anthropic', 'openai']], ['unknown', []], ['', ['anthropic', 'openai']]
  ] as const) {
    await page.get('input').setValue(query)
    expect(table.props('rows').flatMap(row => row.platforms.map(p => p.platform))).toEqual(expected)
  }
  const warn = vi.spyOn(console, 'error').mockImplementation(() => {})
  get.mockResolvedValueOnce({ data: channels }).mockRejectedValueOnce(new Error('offline'))
  await page.get('button').trigger('click')
  await flushPromises()
  expect(warn).toHaveBeenCalledOnce()
  expect(table.props('userGroupRates')).toEqual({})
  expect(table.props('rows')).toEqual(channels)
  expect(table.props('loading')).toBe(false)
})

import { reactive } from 'vue'
import { afterEach, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { viewGlobals } from '@/__tests__/view'
import KeyChooser from '@/features/online/KeyChooser.vue'
import zh from '@/i18n/locales/zh'
import ConnectView from '../ConnectView.vue'

const route = reactive({ path: '', query: { variant: '' } })
const modelsFor = vi.fn()
const copy = vi.fn()
vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ siteName: 'Fixture', cachedPublicSettings: { api_base_url: 'https://gateway.invalid/base/v1/' } })
}))
vi.mock('vue-router', () => ({ useRoute: () => route }))
vi.mock('@/features/online/gateway', () => ({ modelsFor: (...args: unknown[]) => modelsFor(...args) }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard: copy }) }))
enableAutoUnmount(afterEach)
afterEach(() => { vi.resetAllMocks() })

function open(path: string) {
  route.path = '/connect/' + path
  route.query.variant = ''
  const global = viewGlobals()
  const page = mount(ConnectView, { global: { ...global, stubs: { ...global.stubs, RouterLink: RouterLinkStub, KeyChooser: true } } })
  const choose = async (id: number) => {
    page.getComponent(KeyChooser).vm.$emit('update:modelValue', { id, key: 'fixture-' + id, group: { platform: 'antigravity' } })
    await flushPromises()
  }
  return { page, choose }
}

it('uses the Antigravity endpoint only for Claude and keeps the selected credential out of the DOM', async () => {
  const { page, choose } = open('claude-code')
  await choose(7)
  expect(page.text()).toContain('https://gateway.invalid/base/antigravity/v1/messages')
  expect(page.html()).not.toContain('fixture-7')
  await page.findAll('button').find(b => b.text().includes(zh.guide.copyKey))!.trigger('click')
  expect(copy).toHaveBeenCalledWith(expect.stringContaining('fixture-7'))
  route.query.variant = 'claude-desktop'
  await flushPromises()
  expect(page.get('header a').attributes('href')).toBe('https://claude.ai/download')
  expect(modelsFor).not.toHaveBeenCalled()
})

it('cancels a previous key lookup and offers only text models from the current key', async () => {
  const { page, choose } = open('codex')
  let resolve!: (data: string[]) => void
  modelsFor.mockReturnValueOnce(new Promise(done => { resolve = done }))
    .mockResolvedValueOnce(['dall-e', 'other', 'gpt-test', 'embedding', 'audio', 'image'])
  await choose(1)
  expect(page.get('input').attributes('disabled')).toBeDefined()
  await choose(2)
  expect(modelsFor.mock.calls[0][1].aborted).toBe(true)
  resolve(['gpt-old'])
  await flushPromises()
  expect(page.findAll('option').map(o => o.attributes('value'))).toEqual(['other', 'gpt-test'])
  expect(page.get('input').element.value).toBe('gpt-test')
  expect(page.text()).toContain('https://gateway.invalid/base/v1/responses')
  expect(page.text()).toContain('model = "gpt-test"')
  await page.get('input').setValue('   ')
  expect(page.findAll('button').find(b => b.text() === zh.guide.import)!.attributes('disabled')).toBeDefined()
})

it('retains a manual model field when discovery fails', async () => {
  modelsFor.mockRejectedValue(new Error('offline'))
  const { page, choose } = open('deepseek-harness')
  await choose(8)
  expect(page.text()).toContain(zh.guide.noModels)
  await page.get('input').setValue(' custom-model ')
  expect(page.text()).toContain("MODEL='custom-model'")
  expect(page.text()).toContain('https://gateway.invalid/base/v1/chat/completions')
})

import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { nextTick, reactive } from 'vue'
import { enableAutoUnmount, flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { apiClient } from '@/api/client'
import { useAdminComplianceStore } from '@/stores/adminCompliance'
import { i18n, loadLocaleMessages } from '@/i18n'
import zh from '@/i18n/locales/zh'
import en from '@/i18n/locales/en'
import { viewGlobals } from '@/__tests__/view'
import AdminComplianceDialog from '@/components/admin/AdminComplianceDialog.vue'
import LegalDocumentView from '@/views/public/LegalDocumentView.vue'

const auth = reactive({ isAuthenticated: true, isAdmin: true })
const app = { showError: vi.fn(), showSuccess: vi.fn(), fetchPublicSettings: vi.fn(), cachedPublicSettings: null as unknown }
const route = reactive({ params: { documentId: 'admin-compliance' } })
vi.mock('vue-router', () => ({ useRoute: () => route }))
vi.mock('@/stores/app', () => ({ useAppStore: () => app }))
vi.mock('@/stores', async () => ({
  ...(await import('@/stores/adminCompliance')),
  useAppStore: () => app, useAuthStore: () => auth
}))

const originalLanguage = i18n.global.locale.value
enableAutoUnmount(afterEach)
beforeEach(async () => {
  await Promise.all([loadLocaleMessages('zh'), loadLocaleMessages('en')])
  auth.isAdmin = true
  route.params.documentId = 'admin-compliance'
  i18n.global.locale.value = 'zh'
  app.cachedPublicSettings = null
})
afterEach(() => {
  i18n.global.locale.value = originalLanguage
  vi.clearAllMocks()
  vi.restoreAllMocks()
})

async function open() {
  const post = vi.spyOn(apiClient, 'post').mockResolvedValue({ data: { required: false } })
  const global = viewGlobals()
  const dialog = mount(AdminComplianceDialog, { global: { ...global, plugins: [global.plugins[0], i18n] } })
  const store = useAdminComplianceStore()
  store.requireAcknowledgement({ version: 'test-1', ack_phrase_zh: '同意', ack_phrase_en: 'Accept' })
  await nextTick()
  return { post, dialog, store }
}

it('limits acknowledgements to admins and clears stale input when the language changes', async () => {
  auth.isAdmin = false
  const { dialog, post } = await open()
  expect(dialog.find('[role=dialog]').exists()).toBe(false)
  auth.isAdmin = true
  await nextTick()
  expect(dialog.get('.legal-document-content h1').text()).toContain('部署与运营合规承诺')
  expect(dialog.get('a').attributes('href')).toMatch(/zh\.md$/)
  const input = dialog.get('input')
  await input.setValue('同意')
  i18n.global.locale.value = 'en'
  await nextTick()
  expect(input.element.value).toBe('')
  expect(dialog.get('a').attributes('href')).toMatch(/en\.md$/)
  expect(dialog.get('.legal-document-content h1').text()).toContain('Compliance Commitment')
  await input.trigger('keyup.enter')
  expect(dialog.text()).toContain(en.adminCompliance.inputMismatch)
  expect(post).not.toHaveBeenCalled()
  await input.setValue('  Accept ')
  await Promise.all([input.trigger('keyup.enter'), input.trigger('keyup.enter')])
  await flushPromises()
  expect(post).toHaveBeenCalledExactlyOnceWith('/admin/compliance/accept', { phrase: 'Accept', language: 'en' })
  expect(dialog.find('[role=dialog]').exists()).toBe(false)
})

it('keeps the notice open through a failure or incomplete acknowledgement and allows retry', async () => {
  const { dialog, post, store } = await open()
  const accept = dialog.get('button.btn-primary')
  post.mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce({ data: {} })
  await dialog.get('input').setValue('同意')
  await accept.trigger('click')
  await flushPromises()
  expect(app.showError).toHaveBeenCalledWith('offline')
  expect(store.submitting).toBe(false)
  await accept.trigger('click')
  await flushPromises()
  expect(store.shouldShow).toBe(true)
  expect(app.showError).toHaveBeenLastCalledWith(zh.adminCompliance.invalidStatus)
  expect(app.showSuccess).not.toHaveBeenCalled()
  await accept.trigger('click')
  await flushPromises()
  expect(store.shouldShow).toBe(false)
  expect(app.showSuccess).toHaveBeenCalledExactlyOnceWith(zh.adminCompliance.accepted)
})

it('ignores a late acceptance after the required document changes', async () => {
  const { dialog, post, store } = await open()
  let finish!: (value: unknown) => void
  post.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
  await dialog.get('input').setValue('同意')
  await dialog.get('button.btn-primary').trigger('click')
  store.requireAcknowledgement({ version: 'new', ack_phrase_zh: '同意新版' })
  await nextTick()
  await dialog.get('input').setValue('同意新版')
  finish({ data: { required: false } })
  await flushPromises()
  expect(dialog.get('input').element.value).toBe('同意新版')
  expect(store.status).toMatchObject({ version: 'new', required: true })
  expect(app.showSuccess).not.toHaveBeenCalled()
  await dialog.get('button.btn-primary').trigger('click')
  await flushPromises()
  expect(store.required).toBe(false)
  expect(app.showSuccess).toHaveBeenCalledOnce()
})

it('requires new input when a document changes while retaining the same phrase', async () => {
  const { dialog, post, store } = await open()
  const input = dialog.get('input')
  await input.setValue('同意')
  store.requireAcknowledgement({ version: 'test-2' })
  await nextTick()
  expect(input.element.value).toBe('')
  await input.trigger('keyup.enter')
  expect(post).not.toHaveBeenCalled()
})

it('uses the packaged compliance document and distinguishes missing and empty agreements', async () => {
  const settings = {
    site_name: 'Fixture', login_agreement_updated_at: '2026-04-05',
    login_agreement_documents: [
      { id: 'privacy', title: '隐私政策', content_md: '## 数据说明\n\n**保留期限**' },
      { id: 'empty', title: '服务条款', content_md: ' ' }
    ]
  }
  app.cachedPublicSettings = settings
  app.fetchPublicSettings.mockResolvedValue(settings)
  const page = mount(LegalDocumentView, { global: { ...viewGlobals(), stubs: { RouterLink: RouterLinkStub, Icon: true } } })
  await flushPromises()
  expect(page.get('.legal-document-content h1').text()).toContain('部署与运营合规承诺')
  route.params.documentId = 'privacy'
  await nextTick()
  expect(page.get('article h1').text()).toBe('隐私政策')
  expect(page.get('article strong').text()).toBe('保留期限')
  expect(page.text()).toContain('2026-04-05')
  route.params.documentId = 'empty'
  await nextTick()
  expect(page.text()).toContain(zh.legal.empty)
  route.params.documentId = 'missing'
  await nextTick()
  expect(page.text()).toContain(zh.legal.notFound)
  expect(page.find('article').exists()).toBe(false)
})

it('explains a failed settings request without reporting a missing agreement', async () => {
  route.params.documentId = 'privacy'
  app.fetchPublicSettings.mockResolvedValue(null)
  const page = mount(LegalDocumentView, { global: { ...viewGlobals(), stubs: { RouterLink: RouterLinkStub, Icon: true } } })
  await flushPromises()
  expect(page.text()).toContain(zh.legal.loadFailed)
  expect(page.text()).not.toContain(zh.legal.notFound)
})

import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import zh from '@/i18n/locales/zh'

export function viewGlobals() {
  return {
    plugins: [createPinia(), createI18n({ legacy: false, locale: 'zh', messages: { zh } })],
    stubs: {
      AppLayout: { template: '<main><slot /></main>' },
      Icon: true,
      TablePageLayout: { template: '<div><slot name="filters"/><slot name="table"/><slot name="pagination"/></div>' },
      BaseDialog: {
        props: ['show'],
        template: '<section v-if="show" role="dialog"><slot /><slot name="footer"/></section>'
      }
    }
  }
}

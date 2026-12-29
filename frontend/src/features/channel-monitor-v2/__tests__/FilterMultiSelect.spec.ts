import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'
import FilterMultiSelect from '../FilterMultiSelect.vue'

vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key, locale: { value: 'zh' } }),
}))

describe('FilterMultiSelect', () => {
  it('keeps the menu open to extend or clear a selection and closes on Escape', async () => {
    const wrapper = mount(FilterMultiSelect, {
      props: {
        label: '平台',
        allLabel: '全部',
        modelValue: ['a'],
        options: [{ value: 'a', label: 'A' }, { value: 'b', label: 'B' }],
      },
      global: { stubs: { teleport: true } },
    })
    try {
      const trigger = wrapper.get('[aria-haspopup="listbox"]')
      await trigger.trigger('click')
      const menu = wrapper.get('[role="listbox"]')
      expect(menu.attributes('aria-multiselectable')).toBe('true')
      const options = menu.findAll('[role="option"]')
      expect(options[0].attributes('aria-selected')).toBe('true')
      await options[1].trigger('click')
      expect(wrapper.emitted('update:modelValue')).toEqual([[['a', 'b']]])
      await wrapper.setProps({ modelValue: ['a', 'b'] })
      expect(wrapper.findAll('[role="option"][aria-selected="true"]')).toHaveLength(2)
      await wrapper.findAll('button').find((button) => button.text() === '全部')!.trigger('click')
      expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([[]])
      expect(trigger.attributes('aria-expanded')).toBe('true')
      document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
      await nextTick()
      expect(trigger.attributes('aria-expanded')).toBe('false')
      expect(wrapper.find('[role="listbox"]').exists()).toBe(false)
    } finally {
      wrapper.unmount()
    }
  })
})

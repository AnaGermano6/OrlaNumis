import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it } from 'vitest'
import HealthCompleteData, { type CompleteDataTab } from '@/components/stats/HealthCompleteData.vue'
import { setLocale } from '@/i18n'

describe('HealthCompleteData', () => {
  beforeEach(() => setLocale('pt-PT'))

  it('shows the themes, the monetary systems or the mints to complete, one tab each', async () => {
    const wrapper = mount(HealthCompleteData, {
      props: { modelValue: 'themes', 'onUpdate:modelValue': (tab: CompleteDataTab) => wrapper.setProps({ modelValue: tab }) },
      global: {
        stubs: {
          ThemeSuggestionsPanel: { data: () => ({ loading: false }), template: '<div class="stub-themes" />' },
          MonetarySystemSuggestionsPanel: { data: () => ({ loading: true }), template: '<div class="stub-systems" />' },
          MintSuggestionsPanel: { data: () => ({ loading: false }), template: '<div class="stub-mints" />' },
        },
      },
    })
    expect(wrapper.get('h2').text()).toBe('Completar dados')
    expect(wrapper.attributes('id')).toBe('completar-dados')
    expect(wrapper.findAll('[role="tab"]').map((tab) => tab.text())).toEqual(['Temas', 'Sistemas monetários', 'Casas da moeda'])
    expect(wrapper.find('.stub-themes').exists()).toBe(true)
    expect(wrapper.find('.stub-systems').exists()).toBe(false)
    // The themes have come; the systems, shown next, are still on their way.
    expect((wrapper.vm as unknown as { loaded: boolean }).loaded).toBe(true)

    await wrapper.get('[data-testid="complete-tab-monetarySystems"]').trigger('click')
    expect(wrapper.find('.stub-systems').exists()).toBe(true)
    expect(wrapper.find('.stub-themes').exists()).toBe(false)
    expect((wrapper.vm as unknown as { loaded: boolean }).loaded).toBe(false)
    expect(wrapper.get('[role="tabpanel"]').attributes('aria-labelledby')).toBe('complete-tab-monetarySystems')

    await wrapper.get('[data-testid="complete-tab-mints"]').trigger('click')
    expect(wrapper.find('.stub-mints').exists()).toBe(true)
    expect(wrapper.find('.stub-systems').exists()).toBe(false)
    expect((wrapper.vm as unknown as { loaded: boolean }).loaded).toBe(true)
    setLocale('en')
  })
})

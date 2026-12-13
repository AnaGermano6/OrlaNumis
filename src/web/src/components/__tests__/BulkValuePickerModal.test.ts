import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import BulkActionBar from '../BulkActionBar.vue'
import BulkValuePickerModal from '../BulkValuePickerModal.vue'
import { setLocale } from '@/i18n'

describe('BulkActionBar and BulkValuePickerModal', () => {
  beforeEach(() => setLocale('pt-PT'))
  afterEach(() => {
    document.body.innerHTML = ''
    setLocale('en')
  })

  it('offers a grade and a theme for every coin selected', async () => {
    const wrapper = mount(BulkActionBar, { props: { visible: true, selectedCount: 3 } })

    expect(wrapper.get('[data-testid="bulk-grade"]').text()).toBe('Definir grau')
    expect(wrapper.get('[data-testid="bulk-theme"]').text()).toBe('Definir tema')
    await wrapper.get('[data-testid="bulk-grade"]').trigger('click')
    await wrapper.get('[data-testid="bulk-theme"]').trigger('click')

    expect(wrapper.emitted('grade')).toHaveLength(1)
    expect(wrapper.emitted('theme')).toHaveLength(1)
  })

  it('picks one value, or none, and closes on cancel', async () => {
    const wrapper = mount(BulkValuePickerModal, {
      attachTo: document.body,
      props: {
        open: true,
        title: 'Grau de 3 moedas',
        options: [{ value: 'UNC', label: 'Não circulada (UNC)' }, { value: 'VF', label: 'Muito bem conservada (VF)' }],
        unsetLabel: 'Sem grau',
      },
    })

    expect(document.body.textContent).toContain('Grau de 3 moedas')
    ;(document.querySelector('[data-testid="bulk-value-VF"]') as HTMLButtonElement).click()
    ;(document.querySelector('[data-testid="bulk-value-none"]') as HTMLButtonElement).click()
    const cancel = [...document.querySelectorAll('button')].find((button) => button.textContent?.trim() === 'Cancelar')!
    cancel.click()
    await wrapper.vm.$nextTick()

    expect(document.querySelector('[data-testid="bulk-value-none"]')?.textContent?.trim()).toBe('Sem grau')
    expect(wrapper.emitted('select')).toEqual([['VF'], ['']])
    expect(wrapper.emitted('close')).toHaveLength(1)
    wrapper.unmount()
  })
})

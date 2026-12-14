import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import BulkActionBar from '../BulkActionBar.vue'
import BulkValuePickerModal from '../BulkValuePickerModal.vue'
import { bulkTradeToast, useBulkValuePicker } from '@/composables/useBulkValuePicker'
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

  it('offers a rarity, a presentation (coins only) and the trade list', async () => {
    const coins = mount(BulkActionBar, { props: { visible: true, selectedCount: 3 } })
    expect(coins.get('[data-testid="bulk-rarity"]').text()).toBe('Definir raridade')
    expect(coins.get('[data-testid="bulk-presentation"]').text()).toBe('Definir apresentação')
    expect(coins.get('[data-testid="bulk-trade"]').text()).toBe('Lista de trocas')
    await coins.get('[data-testid="bulk-rarity"]').trigger('click')
    await coins.get('[data-testid="bulk-presentation"]').trigger('click')
    await coins.get('[data-testid="bulk-trade"]').trigger('click')
    expect(coins.emitted('rarity')).toHaveLength(1)
    expect(coins.emitted('presentation')).toHaveLength(1)
    expect(coins.emitted('trade')).toHaveLength(1)

    const banknotes = mount(BulkActionBar, { props: { visible: true, selectedCount: 2, kind: 'banknote' } })
    expect(banknotes.find('[data-testid="bulk-presentation"]').exists()).toBe(false)
    expect(banknotes.find('[data-testid="bulk-rarity"]').exists()).toBe(true)
  })

  it('names the options, titles and the choice that takes each away', () => {
    const coins = useBulkValuePicker('coin', () => 3)
    coins.picking.value = 'rarity'
    expect(coins.title.value).toBe('Raridade de 3 moedas')
    expect(coins.options.value.map((option) => option.label)).toEqual(['Comum', 'Pouco comum', 'Escassa', 'Rara', 'Muito rara', 'Extremamente rara'])
    expect(coins.unsetLabel.value).toBe('Sem raridade')
    coins.picking.value = 'presentation'
    expect(coins.title.value).toBe('Apresentação de 3 moedas')
    expect(coins.options.value[1]).toEqual({ value: 'coincard', label: 'Coincard' })
    expect(coins.unsetLabel.value).toBe('Sem apresentação')
    coins.picking.value = 'trade'
    expect(coins.title.value).toBe('Lista de trocas: 3 moedas')
    expect(coins.options.value).toEqual([{ value: 'true', label: 'Adicionar à lista de trocas' }, { value: 'false', label: 'Retirar da lista de trocas' }])
    expect(coins.unsetLabel.value).toBe('')
    expect(coins.hint.value).toContain('mesmo as que tem uma só vez')

    const banknotes = useBulkValuePicker('banknote', () => 1)
    banknotes.picking.value = 'rarity'
    expect(banknotes.title.value).toBe('Raridade de 1 nota')
    expect(bulkTradeToast('banknote', true, 2)).toBe('2 notas adicionadas à lista de trocas')
    expect(bulkTradeToast('coin', false, 1)).toBe('1 moeda retirada da lista de trocas')
  })

  it('shows a line under the title, and no "none" choice when there is none', () => {
    const wrapper = mount(BulkValuePickerModal, {
      attachTo: document.body,
      props: {
        open: true,
        title: 'Lista de trocas: 3 moedas',
        hint: 'Ficam na lista de trocas com todos os exemplares.',
        options: [{ value: 'true', label: 'Adicionar à lista de trocas' }, { value: 'false', label: 'Retirar da lista de trocas' }],
        unsetLabel: '',
      },
    })
    expect(document.querySelector('[data-testid="bulk-value-hint"]')?.textContent).toBe('Ficam na lista de trocas com todos os exemplares.')
    expect(document.querySelector('[data-testid="bulk-value-none"]')).toBeNull()
    wrapper.unmount()
  })
})

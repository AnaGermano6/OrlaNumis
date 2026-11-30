import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it } from 'vitest'
import DesktopCollectionHeader from '../DesktopCollectionHeader.vue'
import { setLocale } from '@/i18n'

function mountHeader(props: Record<string, unknown> = {}) {
  return mount(DesktopCollectionHeader, {
    props: {
      search: '', selectedDenomination: '', selectedSet: '', userSets: [{ id: 1, name: 'Euros' }], denominationOptions: [],
      sortKey: 'created_at_desc', gridSide: null, layout: 'grid', ...props,
    },
    slots: { main: '<label data-testid="main-slot">Ver por</label>', more: '<label data-testid="more-slot">Raridade</label>' },
    global: { stubs: { DenominationFilter: true, SortSelect: true } },
  })
}

describe('DesktopCollectionHeader layout', () => {
  beforeEach(() => setLocale('pt-PT'))

  it('puts the search beside grid or list and the side shown', async () => {
    const wrapper = mountHeader()

    expect(wrapper.get('input[type="text"]').attributes('placeholder')).toBe('Pesquisar moedas por nome, governante, inscrição...')
    await wrapper.get('[data-testid="gallery-layout-list"]').trigger('click')
    expect(wrapper.emitted('update:layout')).toEqual([['list']])
    // A side, then none again on a second press.
    await wrapper.get('[data-testid="gallery-side-obverse"]').trigger('click')
    expect(wrapper.emitted('update:gridSide')).toEqual([['obverse']])
    await wrapper.setProps({ gridSide: 'obverse' })
    await wrapper.get('[data-testid="gallery-side-obverse"]').trigger('click')
    expect(wrapper.emitted('update:gridSide')?.[1]).toEqual([null])
  })

  it('shows every filter, one under another, in a column', () => {
    const wrapper = mountHeader()
    expect(wrapper.get('aside').attributes('aria-label')).toBe('Pesquisa, filtros e vista')
    const filters = wrapper.get('[data-testid="collection-filters"]')
    expect(filters.classes()).toContain('flex-col')
    expect(filters.get('[data-testid="main-slot"]').isVisible()).toBe(true)
    expect(filters.get('[data-testid="more-slot"]').isVisible()).toBe(true)
    expect(filters.find('select').exists()).toBe(true)
    expect(wrapper.find('[data-testid="collection-more-toggle"]').exists()).toBe(false)
  })

  it('turns every filter off at once, the button shown while one is on', async () => {
    const wrapper = mountHeader()
    expect(wrapper.find('[data-testid="clear-filters"]').exists()).toBe(false)

    await wrapper.setProps({ activeFilters: 2 })
    const clear = wrapper.get('[data-testid="clear-filters"]')
    expect(clear.text()).toBe('Limpar filtros')
    await clear.trigger('click')
    expect(wrapper.emitted('clear')).toHaveLength(1)
  })
})

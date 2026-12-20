import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import FieldSuggestionsPanel from '@/components/stats/FieldSuggestionsPanel.vue'
import type { DataSuggestion } from '@/api/client'
import { setLocale } from '@/i18n'

const mocks = vi.hoisted(() => ({
  getDataSuggestions: vi.fn(),
  bulkAction: vi.fn(),
  undoBulkAction: vi.fn(),
  showToast: vi.fn(),
}))
vi.mock('@/api/client', () => ({
  getDataSuggestions: mocks.getDataSuggestions,
  bulkAction: mocks.bulkAction,
  undoBulkAction: mocks.undoBulkAction,
  newBulkUndoKey: () => 'change-1',
}))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast: mocks.showToast }) }))

const MATERIALS: DataSuggestion[] = [
  { coinId: 1, kind: 'coin', name: '2.50 Escudos 1968', country: 'Angola', year: 1968, value: 'Copper-nickel' },
  { coinId: 2, kind: 'coin', name: '1 cent 2002', country: 'Irlanda', year: 2002, denomination: '1 Cent', value: 'Plated steel' },
  { coinId: 3, kind: 'coin', name: '1 escudo 1969', country: 'Angola', year: 1969, value: 'Copper-nickel' },
]

const rows = (wrapper: ReturnType<typeof mount>) => wrapper.findAll('[data-testid="field-suggestion"]')

describe('FieldSuggestionsPanel', () => {
  beforeEach(() => {
    setLocale('pt-PT')
    mocks.getDataSuggestions.mockReset().mockResolvedValue({ data: { suggestions: MATERIALS.map((item) => ({ ...item })), unresolved: 2 } })
    mocks.bulkAction.mockReset().mockResolvedValue({ affected: 1, undoable: true })
    mocks.showToast.mockReset()
  })
  afterEach(() => setLocale('en'))

  it('proposes each one ticked, the material named in the app, with those left without one counted', async () => {
    const wrapper = mount(FieldSuggestionsPanel, { props: { field: 'material' } })
    await flushPromises()

    expect(mocks.getDataSuggestions).toHaveBeenCalledWith('material')
    expect(rows(wrapper)).toHaveLength(3)
    expect(rows(wrapper).every((row) => (row.get('input').element as HTMLInputElement).checked)).toBe(true)
    expect(rows(wrapper)[0]!.get('[data-testid="field-suggestion-value"]').text()).toBe('Cuproníquel')
    expect(wrapper.get('[data-testid="field-suggestions-unresolved"]').text()).toContain('Mais 2 sem proposta')
    const values = wrapper.get('[data-testid="field-suggestions-filter"]')
    expect(values.findAll('option').map((option) => option.text())).toEqual(['Todos os valores (3)', 'Cuproníquel (2)', 'Aço revestido (1)'])
    await values.setValue('Plated steel')
    expect(rows(wrapper).map((row) => row.get('label span').text())).toEqual(['1 cent 2002'])
  })

  it('applies the ticked ones, one bulk action per value, to undo at once', async () => {
    const wrapper = mount(FieldSuggestionsPanel, { props: { field: 'material' } })
    await flushPromises()
    await rows(wrapper)[1]!.get('input').setValue(false)
    await wrapper.get('[data-testid="field-suggestions-apply"]').trigger('click')
    await flushPromises()

    expect(mocks.bulkAction).toHaveBeenCalledTimes(1)
    expect(mocks.bulkAction).toHaveBeenCalledWith([1, 3], 'material', { value: 'Copper-nickel', undoKey: 'change-1' })
    expect(rows(wrapper).map((row) => row.get('label span').text())).toEqual(['1 cent 2002'])
    expect(mocks.showToast).toHaveBeenCalledWith('2 completadas', 'success', expect.any(Number), expect.objectContaining({ label: 'Anular' }))
  })

  it('puts a mint on the map through the mint it names, showing what the coin has written', async () => {
    mocks.getDataSuggestions.mockResolvedValue({ data: { suggestions: [
      { coinId: 9, kind: 'coin', name: '20 qapik 1993', country: 'Azerbaijão', year: 1993, value: 'Casa da Moeda de Paris', written: 'i' },
    ], unresolved: 0 } })
    const wrapper = mount(FieldSuggestionsPanel, { props: { field: 'mintLocation' } })
    await flushPromises()
    expect(wrapper.get('[data-testid="field-suggestion-written"]').text()).toBe('Escrito: i')
    expect(wrapper.find('[data-testid="field-suggestions-unresolved"]').exists()).toBe(false)
    await wrapper.get('[data-testid="field-suggestions-apply"]').trigger('click')
    await flushPromises()
    expect(mocks.bulkAction).toHaveBeenCalledWith([9], 'mint', { value: 'Casa da Moeda de Paris', undoKey: 'change-1' })
  })

  it('says when there is nothing to propose, or when it cannot', async () => {
    mocks.getDataSuggestions.mockResolvedValueOnce({ data: { suggestions: [], unresolved: 0 } }).mockRejectedValueOnce(new Error('down'))
    const empty = mount(FieldSuggestionsPanel, { props: { field: 'country' } })
    await flushPromises()
    expect(empty.get('[data-testid="field-suggestions-empty"]').text()).toContain('Nada a propor')
    const failed = mount(FieldSuggestionsPanel, { props: { field: 'denomination' } })
    await flushPromises()
    expect(failed.find('[data-testid="field-suggestions-failed"]').exists()).toBe(true)
  })
})

import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import MintSuggestionsPanel from '@/components/stats/MintSuggestionsPanel.vue'
import type { MintSuggestion } from '@/api/client'
import { setLocale } from '@/i18n'

const mocks = vi.hoisted(() => ({
  getMintSuggestions: vi.fn(),
  bulkAction: vi.fn(),
  undoBulkAction: vi.fn(),
  showToast: vi.fn(),
}))
vi.mock('@/api/client', () => ({
  getMintSuggestions: mocks.getMintSuggestions,
  bulkAction: mocks.bulkAction,
  undoBulkAction: mocks.undoBulkAction,
  newBulkUndoKey: () => 'change-1',
}))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast: mocks.showToast }) }))

const SUGGESTIONS: MintSuggestion[] = [
  { coinId: 1, name: '2 euro 2011', country: 'Portugal', year: 2011, denomination: '2 Euro', mint: 'Imprensa Nacional - Casa da Moeda', mark: 'INCM', onMap: true, source: 'issues' },
  { coinId: 2, name: '1 franco 2013', country: 'Suíça', year: 2013, mint: 'Berna', mark: 'B', onMap: true, source: 'issues' },
  { coinId: 3, name: '2 euro 2013', country: 'Portugal', year: 2013, mint: 'Imprensa Nacional - Casa da Moeda', mark: 'INCM', onMap: true, source: 'issues' },
  { coinId: 4, name: '1 penny 2000', country: 'Ilha de Man', year: 2000, mint: 'Pobjoy Mint', onMap: false, source: 'type' },
]

const rows = (wrapper: ReturnType<typeof mount>) => wrapper.findAll('[data-testid="mint-suggestion"]')
const checked = (wrapper: ReturnType<typeof mount>) => rows(wrapper).map((row) => (row.get('input[type="checkbox"]').element as HTMLInputElement).checked)

describe('MintSuggestionsPanel', () => {
  beforeEach(() => {
    setLocale('pt-PT')
    mocks.getMintSuggestions.mockReset().mockResolvedValue({ data: { suggestions: SUGGESTIONS.map((item) => ({ ...item })) } })
    mocks.bulkAction.mockReset().mockResolvedValue({ affected: 1 })
    mocks.undoBulkAction.mockReset()
    mocks.showToast.mockReset()
  })
  afterEach(() => setLocale('en'))

  it("ticks every one, by the year's mark or the Numista type, with the mark and whether the map has the mint", async () => {
    const wrapper = mount(MintSuggestionsPanel)
    await flushPromises()

    expect(wrapper.get('[data-testid="mint-suggestions-issues"] h3').text()).toBe('Pela marca do ano (3)')
    expect(wrapper.get('[data-testid="mint-suggestions-type"] h3').text()).toBe('Pelo tipo do Numista (1)')
    expect(checked(wrapper)).toEqual([true, true, true, true])
    const facts = rows(wrapper)[0]!.get('label').text()
    for (const fact of ['Portugal', '· 2011', '· 2 Euro']) expect(facts).toContain(fact)
    expect(rows(wrapper)[0]!.get('[data-testid="mint-suggestion-mint"]').text()).toBe('Imprensa Nacional - Casa da Moeda')
    expect(rows(wrapper)[0]!.get('[data-testid="mint-suggestion-detail"]').text()).toBe('Marca INCM')
    expect(rows(wrapper)[3]!.get('[data-testid="mint-suggestion-detail"]').text()).toBe('Fora do mapa')
    expect(wrapper.get('[data-testid="mint-suggestions-apply"]').text()).toBe('Aplicar 4 casas da moeda')

    // One mint at a time.
    const mints = wrapper.get('[data-testid="mint-suggestions-filter"]')
    expect(mints.findAll('option').map((option) => option.text())).toEqual(['Todas as casas da moeda (4)', 'Imprensa Nacional - Casa da Moeda (2)', 'Berna (1)', 'Pobjoy Mint (1)'])
    await mints.setValue('Berna')
    expect(rows(wrapper).map((row) => row.get('label span').text())).toEqual(['1 franco 2013'])
  })

  it('applies the ticked ones, one bulk action per mint, and takes them off the list', async () => {
    const wrapper = mount(MintSuggestionsPanel)
    await flushPromises()
    await wrapper.get('[data-testid="mint-uncheck-all-type"]').trigger('click')
    await wrapper.get('[data-testid="mint-suggestions-apply"]').trigger('click')
    await flushPromises()

    // One change, to undo at once.
    expect(mocks.bulkAction).toHaveBeenCalledTimes(2)
    expect(mocks.bulkAction).toHaveBeenCalledWith([1, 3], 'mint', { value: 'Imprensa Nacional - Casa da Moeda', undoKey: 'change-1' })
    expect(mocks.bulkAction).toHaveBeenCalledWith([2], 'mint', { value: 'Berna', undoKey: 'change-1' })
    expect(mocks.showToast).toHaveBeenCalledWith('3 casas da moeda aplicadas', 'success')
    expect(rows(wrapper).map((row) => row.get('label span').text())).toEqual(['1 penny 2000'])
    // A single mint left: nothing to choose among.
    expect(wrapper.find('[data-testid="mint-suggestions-filter"]').exists()).toBe(false)
  })

  it('says when there is nothing to suggest, or when it cannot, with a way to try again', async () => {
    mocks.getMintSuggestions.mockResolvedValueOnce({ data: { suggestions: [] } }).mockRejectedValueOnce(new Error('down'))
    const empty = mount(MintSuggestionsPanel)
    await flushPromises()
    expect(empty.get('[data-testid="mint-suggestions-empty"]').text()).toContain('Nada a sugerir')

    const wrapper = mount(MintSuggestionsPanel)
    await flushPromises()
    expect(wrapper.get('[data-testid="mint-suggestions-failed"]').text()).toContain('Não foi possível sugerir casas da moeda.')
    await wrapper.get('[data-testid="mint-suggestions-failed"] button').trigger('click')
    await flushPromises()
    expect(rows(wrapper)).toHaveLength(4)
  })

  it('offers to undo what it applied, and lists the suggestions again once undone', async () => {
    mocks.bulkAction.mockResolvedValue({ affected: 1, undoable: true })
    mocks.undoBulkAction.mockResolvedValue({ data: { affected: 4 } })
    const wrapper = mount(MintSuggestionsPanel)
    await flushPromises()
    await wrapper.get('[data-testid="mint-suggestions-apply"]').trigger('click')
    await flushPromises()

    const [message, kind, timeout, action] = mocks.showToast.mock.calls.at(-1)!
    expect([message, kind, timeout, action.label]).toEqual(['4 casas da moeda aplicadas', 'success', 10_000, 'Anular'])
    expect(wrapper.get('[data-testid="mint-suggestions-empty"]').exists()).toBe(true)
    await action.run()
    await flushPromises()
    expect(mocks.undoBulkAction).toHaveBeenCalledWith('change-1')
    expect(mocks.getMintSuggestions).toHaveBeenCalledTimes(2)
    expect(rows(wrapper)).toHaveLength(4)
  })
})

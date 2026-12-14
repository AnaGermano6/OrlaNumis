import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import MonetarySystemSuggestionsPanel from '@/components/stats/MonetarySystemSuggestionsPanel.vue'
import type { MonetarySystemSuggestion } from '@/api/client'
import { setLocale } from '@/i18n'

const mocks = vi.hoisted(() => ({
  getMonetarySystemSuggestions: vi.fn(),
  bulkAction: vi.fn(),
  undoBulkAction: vi.fn(),
  showToast: vi.fn(),
}))
vi.mock('@/api/client', () => ({
  getMonetarySystemSuggestions: mocks.getMonetarySystemSuggestions,
  bulkAction: mocks.bulkAction,
  undoBulkAction: mocks.undoBulkAction,
  newBulkUndoKey: () => 'change-1',
}))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast: mocks.showToast }) }))

const SUGGESTIONS: MonetarySystemSuggestion[] = [
  { coinId: 1, kind: 'coin', name: '1 escudo 1986', country: 'Portugal', year: 1986, denomination: '1 Escudo', monetarySystem: 'Escudo (1911-2001)', source: 'numista' },
  { coinId: 2, kind: 'coin', name: '2 euro 2009', country: 'Portugal', year: 2009, monetarySystem: 'Euro', source: 'numista' },
  { coinId: 3, kind: 'banknote', name: '1000 escudos 1996', country: 'Portugal', year: 1996, monetarySystem: 'Escudo (1911-2001)', source: 'country' },
]

function mountPage() {
  return mount(MonetarySystemSuggestionsPanel)
}

const rows = (wrapper: ReturnType<typeof mountPage>) => wrapper.findAll('[data-testid="monetary-suggestion"]')
const checked = (wrapper: ReturnType<typeof mountPage>) => rows(wrapper).map((row) => (row.get('input[type="checkbox"]').element as HTMLInputElement).checked)

describe('MonetarySystemSuggestionsPanel', () => {
  beforeEach(() => {
    setLocale('pt-PT')
    mocks.getMonetarySystemSuggestions.mockReset().mockResolvedValue({ data: { suggestions: SUGGESTIONS.map((item) => ({ ...item })) } })
    mocks.bulkAction.mockReset().mockResolvedValue({ affected: 1 })
    mocks.undoBulkAction.mockReset()
    mocks.showToast.mockReset()
  })
  afterEach(() => setLocale('en'))

  it("ticks those of their Numista type, and leaves the country and year's guesses to check", async () => {
    const wrapper = mountPage()
    await flushPromises()

    expect(wrapper.get('[data-testid="monetary-suggestions-numista"] h3').text()).toBe('Pelo Numista (2)')
    expect(wrapper.get('[data-testid="monetary-suggestions-country"] h3').text()).toBe('Pelo país e pelo ano (1)')
    expect(checked(wrapper)).toEqual([true, true, false])
    const facts = rows(wrapper)[0]!.get('label').text()
    for (const fact of ['Portugal', 'Moeda', '· 1986', '· 1 Escudo']) expect(facts).toContain(fact)
    expect(rows(wrapper)[0]!.get('[data-testid="monetary-suggestion-system"]').text()).toBe('Escudo (1911-2001)')
    expect(rows(wrapper)[2]!.text()).toContain('Nota')
    expect(wrapper.get('[data-testid="monetary-suggestions-apply"]').text()).toBe('Aplicar 2 sistemas')

    // One system at a time.
    const systems = wrapper.get('[data-testid="monetary-suggestions-filter"]')
    expect(systems.findAll('option').map((option) => option.text())).toEqual(['Todos os sistemas (3)', 'Escudo (1911-2001) (2)', 'Euro (1)'])
    await systems.setValue('Euro')
    expect(rows(wrapper).map((row) => row.get('label span').text())).toEqual(['2 euro 2009'])
  })

  it('applies the ticked ones, one bulk action per system, and takes them off the list', async () => {
    const wrapper = mountPage()
    await flushPromises()
    await wrapper.get('[data-testid="monetary-check-all-country"]').trigger('click')
    await wrapper.get('[data-testid="monetary-suggestions-apply"]').trigger('click')
    await flushPromises()

    // One change, to undo at once.
    expect(mocks.bulkAction).toHaveBeenCalledWith([1, 3], 'monetarySystem', { value: 'Escudo (1911-2001)', undoKey: 'change-1' })
    expect(mocks.bulkAction).toHaveBeenCalledWith([2], 'monetarySystem', { value: 'Euro', undoKey: 'change-1' })
    expect(mocks.showToast).toHaveBeenCalledWith('3 sistemas aplicados', 'success')
    expect(wrapper.find('[data-testid="monetary-suggestions-apply-bar"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="monetary-suggestions-empty"]').text()).toContain('Nada a sugerir')
  })

  it('says when it cannot suggest, with a way to try again', async () => {
    mocks.getMonetarySystemSuggestions.mockRejectedValueOnce(new Error('down'))
    const wrapper = mountPage()
    await flushPromises()
    expect(wrapper.get('[data-testid="monetary-suggestions-failed"]').text()).toContain('Não foi possível sugerir sistemas monetários.')
    await wrapper.get('[data-testid="monetary-suggestions-failed"] button').trigger('click')
    await flushPromises()
    expect(rows(wrapper)).toHaveLength(3)
  })

  it('offers to undo what it applied, and lists the suggestions again once undone', async () => {
    mocks.bulkAction.mockResolvedValue({ affected: 1, undoable: true })
    mocks.undoBulkAction.mockResolvedValue({ data: { affected: 2 } })
    const wrapper = mountPage()
    await flushPromises()
    await wrapper.get('[data-testid="monetary-suggestions-apply"]').trigger('click')
    await flushPromises()

    const [message, kind, timeout, action] = mocks.showToast.mock.calls.at(-1)!
    expect([message, kind, timeout, action.label]).toEqual(['2 sistemas aplicados', 'success', 10_000, 'Anular'])
    expect(rows(wrapper)).toHaveLength(1)
    await action.run()
    await flushPromises()
    expect(mocks.undoBulkAction).toHaveBeenCalledWith('change-1')
    expect(mocks.showToast).toHaveBeenLastCalledWith('Alteração anulada', 'success')
    expect(mocks.getMonetarySystemSuggestions).toHaveBeenCalledTimes(2)
    expect(rows(wrapper)).toHaveLength(3)
  })

  it('says when it can no longer undo', async () => {
    mocks.bulkAction.mockResolvedValue({ affected: 1, undoable: true })
    mocks.undoBulkAction.mockRejectedValue(new Error('gone'))
    const wrapper = mountPage()
    await flushPromises()
    await wrapper.get('[data-testid="monetary-suggestions-apply"]').trigger('click')
    await flushPromises()
    await mocks.showToast.mock.calls.at(-1)![3].run()
    expect(mocks.showToast).toHaveBeenLastCalledWith('Não foi possível anular: já passou demasiado tempo, ou houve outra alteração em lote depois.', 'error', 6_000)
    expect(mocks.getMonetarySystemSuggestions).toHaveBeenCalledTimes(1)
  })
})

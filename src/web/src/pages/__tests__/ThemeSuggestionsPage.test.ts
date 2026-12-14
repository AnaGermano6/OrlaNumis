import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import ThemeSuggestionsPage from '@/pages/ThemeSuggestionsPage.vue'
import type { ThemeSuggestion } from '@/api/client'
import { coinVocabulary, resetCoinVocabulary } from '@/i18n/coinVocabulary'

const mocks = vi.hoisted(() => ({
  getThemeSuggestions: vi.fn(),
  bulkAction: vi.fn(),
  showToast: vi.fn(),
}))
vi.mock('@/api/client', () => ({
  getThemeSuggestions: mocks.getThemeSuggestions,
  bulkAction: mocks.bulkAction,
  getCoinOptions: vi.fn().mockResolvedValue({ data: {} }),
}))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast: mocks.showToast }) }))
vi.mock('@/composables/useBackNavigation', () => ({ useBackFallback: vi.fn() }))

const SUGGESTIONS: ThemeSuggestion[] = [
  { coinId: 1, kind: 'coin', name: '200 escudos 1996 – XXVI Jogos Olímpicos', country: 'Portugal', year: 1996, theme: 'Sport', source: 'name', match: 'Jogos Olímpicos' },
  { coinId: 2, kind: 'coin', name: '2 euro 2016 – Campeonato Europeu de Futebol', country: 'Portugal', year: 2016, theme: 'Sport', source: 'name', match: 'Futebol' },
  { coinId: 3, kind: 'coin', name: '2 euro 2020 A – Palácio Sanssouci', country: 'Alemanha', year: 2020, theme: 'Architecture', source: 'name', match: 'Palácio' },
  { coinId: 4, kind: 'banknote', name: '100 escudos 1985 – Portugal', country: 'Portugal', theme: 'Art', source: 'description', match: 'poeta' },
]

function mountPage() {
  return mount(ThemeSuggestionsPage, {
    global: { stubs: { DesktopPageContext: { template: '<div><slot /></div>' } } },
  })
}

const rows = (wrapper: ReturnType<typeof mountPage>) => wrapper.findAll('[data-testid="theme-suggestion"]')

describe('ThemeSuggestionsPage', () => {
  beforeEach(() => {
    coinVocabulary.loaded = true
    coinVocabulary.themes = ['Sport', 'Architecture', 'Art', 'Fauna']
    mocks.getThemeSuggestions.mockReset().mockResolvedValue({ data: { suggestions: SUGGESTIONS } })
    mocks.bulkAction.mockReset().mockResolvedValue({ data: { affected: 1 } })
    mocks.showToast.mockReset()
  })

  afterEach(() => resetCoinVocabulary())

  it('lists the suggestions from the names ticked, and folds away the weaker ones from the descriptions, unticked', async () => {
    const wrapper = mountPage()
    await flushPromises()

    expect(rows(wrapper)).toHaveLength(3)
    expect(rows(wrapper).every((row) => (row.get('input[type="checkbox"]').element as HTMLInputElement).checked)).toBe(true)
    expect(rows(wrapper)[0]!.text()).toContain('found: "Jogos Olímpicos"')
    expect(wrapper.get('[data-testid="theme-suggestions-apply"]').text()).toBe('Apply 3 themes')

    await wrapper.get('[data-testid="theme-suggestions-description-toggle"]').trigger('click')
    expect(rows(wrapper)).toHaveLength(4)
    const clue = rows(wrapper)[3]!
    expect(clue.text()).toContain('Banknote')
    expect((clue.get('input[type="checkbox"]').element as HTMLInputElement).checked).toBe(false)
  })

  it('shows one suggested theme at a time, and ticks or unticks them all', async () => {
    const wrapper = mountPage()
    await flushPromises()

    await wrapper.get('[data-testid="theme-filter-Architecture"]').trigger('click')
    expect(rows(wrapper).map((row) => row.text())).toEqual([expect.stringContaining('Palácio Sanssouci')])
    await wrapper.get('[data-testid="uncheck-all-name"]').trigger('click')
    expect(wrapper.get('[data-testid="theme-suggestions-apply"]').text()).toBe('Apply 2 themes')
  })

  it('applies the ticked ones, one bulk action per theme, with a theme changed by hand, and takes them off the list', async () => {
    const wrapper = mountPage()
    await flushPromises()

    // The second one is not about sport for its owner, but about Europe… say Architecture.
    await rows(wrapper)[1]!.get('select').setValue('Architecture')
    await rows(wrapper)[0]!.get('input[type="checkbox"]').setValue(false)
    await wrapper.get('[data-testid="theme-suggestions-apply"]').trigger('click')
    await flushPromises()

    expect(mocks.bulkAction).toHaveBeenCalledTimes(1)
    expect(mocks.bulkAction).toHaveBeenCalledWith([2, 3], 'theme', { value: 'Architecture' })
    expect(mocks.showToast).toHaveBeenCalledWith('2 themes applied', 'success')
    expect(rows(wrapper).map((row) => row.text())).toEqual([expect.stringContaining('Jogos Olímpicos')])
  })

  it('keeps the list when the themes could not be applied', async () => {
    mocks.bulkAction.mockRejectedValue(new Error('down'))
    const wrapper = mountPage()
    await flushPromises()

    await wrapper.get('[data-testid="theme-suggestions-apply"]').trigger('click')
    await flushPromises()

    expect(mocks.showToast).toHaveBeenCalledWith('The themes could not be applied. Try again.', 'error')
    expect(rows(wrapper)).toHaveLength(3)
  })

  it('says when there is nothing to suggest, or when the suggestions could not be had', async () => {
    mocks.getThemeSuggestions.mockResolvedValue({ data: { suggestions: [] } })
    const empty = mountPage()
    await flushPromises()
    expect(empty.get('[data-testid="theme-suggestions-empty"]').text()).toContain('Nothing to suggest')

    mocks.getThemeSuggestions.mockRejectedValue(new Error('down'))
    const failed = mountPage()
    await flushPromises()
    expect(failed.get('[data-testid="theme-suggestions-failed"]').text()).toContain('Themes could not be suggested.')
  })
})

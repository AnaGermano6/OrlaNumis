import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import GradeBulkPanel from '@/components/stats/GradeBulkPanel.vue'
import type { DataSuggestion } from '@/api/client'
import { setLocale } from '@/i18n'

const mocks = vi.hoisted(() => ({
  getDataSuggestions: vi.fn(),
  bulkAction: vi.fn(),
  undoBulkAction: vi.fn(),
  fetchValueSuggestions: vi.fn(),
  showToast: vi.fn(),
}))
vi.mock('@/api/client', () => ({
  VALUE_FETCH_BATCH: 2,
  getDataSuggestions: mocks.getDataSuggestions,
  bulkAction: mocks.bulkAction,
  undoBulkAction: mocks.undoBulkAction,
  fetchValueSuggestions: mocks.fetchValueSuggestions,
  newBulkUndoKey: () => 'change-1',
}))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast: mocks.showToast }) }))

const ITEMS: DataSuggestion[] = [
  { coinId: 1, kind: 'coin', name: '2.50 Escudos 1968', country: 'Angola', year: 1968, imagePath: 'uploads/1.jpg', denomination: '2.5 Escudos', needsValue: 'missing' },
  { coinId: 2, kind: 'coin', name: '1 escudo 1969', country: 'Angola', year: 1969, denomination: '1 Escudo', needsValue: 'stale' },
  { coinId: 3, kind: 'banknote', name: '20 escudos 1971', country: 'Portugal', year: 1971, needsValue: 'missing' },
  { coinId: 4, kind: 'coin', name: '10 réis', country: 'Portugal' },
]

const stubs = { AuthenticatedImage: { template: '<img class="stub-image" />' }, CountrySelect: { props: ['options'], template: '<div class="stub-country" />' } }
const groups = (wrapper: ReturnType<typeof mount>) => wrapper.findAll('[data-testid="grade-bulk-group"]')
const optionValues = (wrapper: ReturnType<typeof mount>) => wrapper.get('[data-testid="grade-bulk-grade"]').findAll('option').map((option) => option.attributes('value'))

describe('GradeBulkPanel', () => {
  beforeEach(() => {
    setLocale('pt-PT')
    mocks.getDataSuggestions.mockReset().mockResolvedValue({ data: { suggestions: ITEMS.map((item) => ({ ...item })), unresolved: 0 } })
    mocks.bulkAction.mockReset().mockResolvedValue({ affected: 2, undoable: true })
    mocks.fetchValueSuggestions.mockReset().mockResolvedValue({ data: { fetched: 2, status: 'ok' } })
    mocks.showToast.mockReset()
  })
  afterEach(() => setLocale('en'))

  it('lists those without a grade by country, with their photos, none ticked', async () => {
    const wrapper = mount(GradeBulkPanel, { global: { stubs } })
    await flushPromises()
    expect(mocks.getDataSuggestions).toHaveBeenCalledWith('grade')
    expect(groups(wrapper).map((group) => group.get('h3').text())).toEqual(['🇦🇴Angola(2)', '🇵🇹Portugal(2)'])
    expect(wrapper.findAll('.stub-image')).toHaveLength(1)
    expect(wrapper.findAll('[data-testid="grade-bulk-row"] input').every((input) => !(input.element as HTMLInputElement).checked)).toBe(true)
    expect(wrapper.get('[data-testid="grade-bulk-apply"]').attributes('disabled')).toBeDefined()
    expect(groups(wrapper)[1]!.text()).toContain('Nota')
  })

  it("gives the chosen grade to the ticked ones, a banknote's grades when one is ticked", async () => {
    const wrapper = mount(GradeBulkPanel, { global: { stubs } })
    await flushPromises()
    await groups(wrapper)[0]!.get('[data-testid="grade-check-all"]').trigger('click')
    expect(optionValues(wrapper)).toEqual(['', 'UNC', 'AU', 'XF', 'VF', 'F', 'VG', 'G', 'BNC', 'PRF'])
    await wrapper.findAll('[data-testid="grade-bulk-row"] input')[2]!.setValue(true)
    expect(optionValues(wrapper)).toContain('P')

    await wrapper.get('[data-testid="grade-bulk-grade"]').setValue('VF')
    await wrapper.get('[data-testid="grade-bulk-apply"]').trigger('click')
    await flushPromises()
    expect(mocks.bulkAction).toHaveBeenCalledWith([1, 2, 3], 'grade', { value: 'VF', undoKey: 'change-1' })
    expect(wrapper.findAll('[data-testid="grade-bulk-row"]').map((row) => row.text())).toEqual([expect.stringContaining('10 réis')])
    expect(mocks.showToast).toHaveBeenCalledWith('3 classificadas', 'success', expect.any(Number), expect.objectContaining({ label: 'Anular' }))
    expect(wrapper.emitted('changed')).toHaveLength(1)

    // Graded, Numista can price them: asked for at once, then to the valuations.
    expect(wrapper.get('[data-testid="grade-bulk-prices"]').text()).toContain('3 podem agora ter o preço')
    await wrapper.get('[data-testid="grade-bulk-prices-ask"]').trigger('click')
    await flushPromises()
    expect(mocks.fetchValueSuggestions.mock.calls).toEqual([[[1, 2]], [[3]]])
    await wrapper.get('[data-testid="grade-bulk-open-stale"]').trigger('click')
    await wrapper.get('[data-testid="grade-bulk-open-values"]').trigger('click')
    expect(wrapper.emitted('open-tab')).toEqual([['staleValues'], ['values']])
  })

  it("splits each country's by face value, as the gallery's filter orders them", async () => {
    mocks.getDataSuggestions.mockResolvedValue({ data: { suggestions: [
      { coinId: 1, kind: 'coin', name: '10 Escudos 1970', country: 'Angola', denomination: '10 Escudos' },
      { coinId: 2, kind: 'coin', name: '1 escudo 1969', country: 'Angola', denomination: '1 Escudo' },
      { coinId: 3, kind: 'coin', name: 'Token', country: 'Angola' },
      { coinId: 4, kind: 'coin', name: '2.50 Escudos 1968', country: 'Angola', denomination: '2.5 Escudos' },
      { coinId: 5, kind: 'coin', name: '5 Pence', country: 'Reino Unido', denomination: '5 Pence' },
    ], unresolved: 0 } })
    const wrapper = mount(GradeBulkPanel, { global: { stubs } })
    await flushPromises()
    await wrapper.get('[data-testid="grade-bulk-by-face-value"]').setValue(true)
    expect(groups(wrapper).map((group) => group.get('h3').text())).toEqual([
      '🇦🇴Angola · 1 Escudo(1)', '🇦🇴Angola · 2.5 Escudos(1)', '🇦🇴Angola · 10 Escudos(1)', '🇦🇴Angola · Sem valor facial(1)', '🇬🇧Reino Unido · 5 Pence(1)',
    ])
  })

  it('says when every one is graded', async () => {
    mocks.getDataSuggestions.mockResolvedValue({ data: { suggestions: [], unresolved: 0 } })
    const wrapper = mount(GradeBulkPanel, { global: { stubs } })
    await flushPromises()
    expect(wrapper.get('[data-testid="grade-bulk-empty"]').text()).toContain('Todas classificadas')
  })
})

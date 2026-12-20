import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import HealthCompleteData, { type CompleteDataTab } from '@/components/stats/HealthCompleteData.vue'
import { setLocale } from '@/i18n'

const { getCoinHealthList, getCoherenceChecks } = vi.hoisted(() => ({ getCoinHealthList: vi.fn(), getCoherenceChecks: vi.fn() }))
vi.mock('@/api/client', async (importOriginal) => ({ ...(await importOriginal<typeof import('@/api/client')>()), getCoinHealthList, getCoherenceChecks }))

const stubs = {
  ThemeSuggestionsPanel: { emits: ['changed'], data: () => ({ loading: false }), template: `<button class="stub-themes" @click="$emit('changed')" />` },
  MonetarySystemSuggestionsPanel: { data: () => ({ loading: true }), template: '<div class="stub-systems" />' },
  MintSuggestionsPanel: { data: () => ({ loading: false }), template: '<div class="stub-mints" />' },
  FieldSuggestionsPanel: { props: ['field'], data: () => ({ loading: false }), template: '<div class="stub-field">{{ field }}</div>' },
  GradeBulkPanel: { emits: ['open-tab'], data: () => ({ loading: false }), template: `<button class="stub-grades" @click="$emit('open-tab', 'values')" />` },
  CoherencePanel: { data: () => ({ loading: false }), template: '<div class="stub-coherence" />' },
  PhotoSuggestionsPanel: { props: ['kind'], data: () => ({ loading: false }), template: '<div class="stub-photos">{{ kind }}</div>' },
  ValueSuggestionsPanel: { props: ['kind'], emits: ['open-tab'], data: () => ({ loading: false }), template: `<button class="stub-values" @click="$emit('open-tab', 'grades')">{{ kind }}</button>` },
}

function mountSection(modelValue: CompleteDataTab = 'themes') {
  const wrapper = mount(HealthCompleteData, {
    props: { modelValue, 'onUpdate:modelValue': (tab: CompleteDataTab) => wrapper.setProps({ modelValue: tab }) },
    global: { stubs },
  })
  return wrapper
}

/** Every tab, as the narrow screen's menu lists them. */
const tabLabels = (wrapper: ReturnType<typeof mountSection>) => wrapper.findAll('[data-testid="complete-menu"] option').map((option) => option.text())
/** The tabs of the part shown, as the row of a wider screen has them. */
const rowLabels = (wrapper: ReturnType<typeof mountSection>) => wrapper.findAll('[role="tab"]').map((tab) => tab.text())

describe('HealthCompleteData', () => {
  beforeEach(() => {
    setLocale('pt-PT')
    getCoinHealthList.mockReset()
    getCoinHealthList.mockResolvedValue({ data: { coins: [], pagination: { total: 0 }, facets: { countries: [], missing: [] } } })
    getCoherenceChecks.mockReset()
    getCoherenceChecks.mockResolvedValue({ data: { items: [], checked: 472 } })
  })

  it('shows the themes, the monetary systems or the mints to complete, one tab each', async () => {
    const wrapper = mountSection()
    await flushPromises()
    expect(wrapper.get('h2').text()).toBe('Completar dados')
    expect(wrapper.attributes('id')).toBe('completar-dados')
    expect(tabLabels(wrapper)).toEqual(['Temas', 'Sistemas monetários', 'Casas da moeda'])
    expect(rowLabels(wrapper)).toEqual(['Temas', 'Sistemas monetários', 'Casas da moeda'])
    // One part only: no choice of parts.
    expect(wrapper.find('[data-testid^="complete-part-"]').exists()).toBe(false)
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

  it('adds a tab for each other thing the collection lacks, the AI aside', async () => {
    getCoinHealthList.mockResolvedValue({
      data: {
        coins: [],
        pagination: { total: 1 },
        facets: {
          countries: [],
          missing: [
            { value: 'images.any', count: 344 },
            { value: 'metadata.grade', count: 263 },
            { value: 'valuation.freshness', count: 60 },
            { value: 'images.coverage', count: 18 },
            { value: 'valuation.value', count: 9 },
            { value: 'metadata.mintLocation', count: 1 },
            { value: 'metadata.country', count: 0 },
            { value: 'ai.analysis', count: 472 },
          ],
        },
      },
    })
    const wrapper = mountSection()
    await flushPromises()
    // The whole collection's health, not a filtered list.
    expect(getCoinHealthList).toHaveBeenCalledWith({ scope: 'priority', page: 1, limit: 1 })
    // Each with how many lack it.
    expect(tabLabels(wrapper)).toEqual([
      'Temas', 'Sistemas monetários', 'Casas da moeda', 'Casas da moeda no mapa (1)', 'Estados de conservação (263)',
      'Fotografias (344)', 'Anverso e reverso (18)', 'Avaliações (9)', 'Avaliações desatualizadas (60)',
    ])

    // A narrow screen's menu: every tab, by part of the score.
    expect(wrapper.findAll('optgroup').map((group) => [group.attributes('label'), group.findAll('option').length])).toEqual([
      ['Metadados', 5], ['Imagens', 2], ['Avaliação', 2],
    ])
    await wrapper.get('[data-testid="complete-menu"]').setValue('mintLocations')
    expect(wrapper.get('.stub-field').text()).toBe('mintLocation')

    // A wider screen's: the parts, and the tabs of the one shown.
    expect(wrapper.findAll('[data-testid^="complete-part-"]').map((part) => [part.text(), part.attributes('aria-pressed')])).toEqual([
      ['Metadados', 'true'], ['Imagens', 'false'], ['Avaliação', 'false'],
    ])
    expect(rowLabels(wrapper)).toEqual(['Temas', 'Sistemas monetários', 'Casas da moeda', 'Casas da moeda no mapa (1)', 'Estados de conservação (263)'])
    await wrapper.get('[data-testid="complete-tab-grades"]').trigger('click')
    expect(wrapper.find('.stub-grades').exists()).toBe(true)
    await wrapper.get('[data-testid="complete-part-images"]').trigger('click')
    expect(rowLabels(wrapper)).toEqual(['Fotografias (344)', 'Anverso e reverso (18)'])
    expect(wrapper.get('.stub-photos').text()).toBe('none')
    await wrapper.get('[data-testid="complete-tab-photoSides"]').trigger('click')
    expect(wrapper.get('.stub-photos').text()).toBe('oneSide')
    // The part shown again: where it is.
    await wrapper.get('[data-testid="complete-part-images"]').trigger('click')
    expect(wrapper.get('.stub-photos').text()).toBe('oneSide')
    await wrapper.get('[data-testid="complete-part-valuation"]').trigger('click')
    expect(wrapper.get('.stub-values').text()).toBe('missing')
    await wrapper.get('[data-testid="complete-tab-staleValues"]').trigger('click')
    expect(wrapper.get('.stub-values').text()).toBe('stale')
    // From the valuations: to the grades, which Numista prices by.
    await wrapper.get('.stub-values').trigger('click')
    expect(wrapper.find('.stub-grades').exists()).toBe(true)
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual(['grades'])
    // From the grades, once priced: to the valuations.
    await wrapper.get('.stub-grades').trigger('click')
    expect(wrapper.get('.stub-values').text()).toBe('missing')

    // The diagnosis' parts: the first tab of each with something missing that
    // lowers the score (the grades, not the mints' places on the map); the AI's, none.
    const section = wrapper.vm as unknown as { firstLacking: (part: string) => string | null }
    expect(section.firstLacking('metadata')).toBe('grades')
    await wrapper.get('[data-testid="complete-part-metadata"]').trigger('click')
    expect(wrapper.find('.stub-grades').exists()).toBe(true)
    expect(section.firstLacking('images')).toBe('photos')
    expect(section.firstLacking('valuation')).toBe('values')
    expect(section.firstLacking('ai')).toBeNull()
  })

  it("opens a part's first tab that counts in the score when none of it is missing, or before the counts come", () => {
    getCoinHealthList.mockReturnValue(new Promise(() => {}))
    const section = mountSection().vm as unknown as { firstLacking: (part: string) => string | null }
    expect(section.firstLacking('metadata')).toBe('monetarySystems')
    expect(section.firstLacking('valuation')).toBe('values')
  })

  it('opens a tab lacking only what does not lower the score when nothing else of its part is missing', async () => {
    getCoinHealthList.mockResolvedValue({ data: { coins: [], pagination: { total: 1 }, facets: { countries: [], missing: [{ value: 'metadata.theme', count: 4 }, { value: 'metadata.mintLocation', count: 1 }] } } })
    const section = mountSection().vm as unknown as { firstLacking: (part: string) => string | null }
    await flushPromises()
    expect(section.firstLacking('metadata')).toBe('themes')
  })

  it('counts again after a change, and tells Saúde', async () => {
    getCoinHealthList.mockResolvedValueOnce({ data: { coins: [], pagination: { total: 1 }, facets: { countries: [], missing: [{ value: 'metadata.theme', count: 5 }] } } })
    const wrapper = mountSection()
    await flushPromises()
    expect(tabLabels(wrapper)[0]).toBe('Temas (5)')

    getCoinHealthList.mockResolvedValueOnce({ data: { coins: [], pagination: { total: 1 }, facets: { countries: [], missing: [{ value: 'metadata.theme', count: 2 }] } } })
    await wrapper.get('.stub-themes').trigger('click')
    await flushPromises()
    expect(getCoinHealthList).toHaveBeenCalledTimes(2)
    expect(tabLabels(wrapper)[0]).toBe('Temas (2)')
    expect(wrapper.emitted('changed')).toHaveLength(1)
  })

  it('shows the tab asked for, and every tab when the health cannot be read', async () => {
    const asked = mountSection('faceValues')
    await flushPromises()
    expect(tabLabels(asked)).toEqual(['Temas', 'Sistemas monetários', 'Casas da moeda', 'Valores faciais'])
    expect(asked.get('.stub-field').text()).toBe('denomination')

    getCoinHealthList.mockRejectedValue(new Error('offline'))
    const unknown = mountSection()
    await flushPromises()
    expect(tabLabels(unknown)).toHaveLength(13)
  })

  it('adds the consistency tab, after the grades, while some item has something to correct', async () => {
    getCoherenceChecks.mockResolvedValue({ data: { items: [{ coinId: 1487, issues: [] }, { coinId: 1488, issues: [] }], checked: 472 } })
    const wrapper = mountSection()
    await flushPromises()
    expect(rowLabels(wrapper)).toEqual(['Temas', 'Sistemas monetários', 'Casas da moeda', 'Coerência (2)'])
    // It does not lower the score: the metadata's part opens it when nothing else of it is missing.
    const section = wrapper.vm as unknown as { firstLacking: (part: string) => string | null }
    expect(section.firstLacking('metadata')).toBe('coherence')
    await wrapper.get('[data-testid="complete-tab-coherence"]').trigger('click')
    expect(wrapper.find('.stub-coherence').exists()).toBe(true)

    // Unread, the tab stays as it was; never shown for nothing.
    getCoherenceChecks.mockRejectedValue(new Error('offline'))
    const unread = mountSection()
    await flushPromises()
    expect(rowLabels(unread)).toEqual(['Temas', 'Sistemas monetários', 'Casas da moeda'])
  })
})

import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import HealthCompleteData, { type CompleteDataTab } from '@/components/stats/HealthCompleteData.vue'
import { setLocale } from '@/i18n'

const { getCoinHealthList } = vi.hoisted(() => ({ getCoinHealthList: vi.fn() }))
vi.mock('@/api/client', async (importOriginal) => ({ ...(await importOriginal<typeof import('@/api/client')>()), getCoinHealthList }))

const stubs = {
  ThemeSuggestionsPanel: { emits: ['changed'], data: () => ({ loading: false }), template: `<button class="stub-themes" @click="$emit('changed')" />` },
  MonetarySystemSuggestionsPanel: { data: () => ({ loading: true }), template: '<div class="stub-systems" />' },
  MintSuggestionsPanel: { data: () => ({ loading: false }), template: '<div class="stub-mints" />' },
  FieldSuggestionsPanel: { props: ['field'], data: () => ({ loading: false }), template: '<div class="stub-field">{{ field }}</div>' },
  GradeBulkPanel: { emits: ['open-tab'], data: () => ({ loading: false }), template: `<button class="stub-grades" @click="$emit('open-tab', 'values')" />` },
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

const tabLabels = (wrapper: ReturnType<typeof mountSection>) => wrapper.findAll('[role="tab"]').map((tab) => tab.text())

describe('HealthCompleteData', () => {
  beforeEach(() => {
    setLocale('pt-PT')
    getCoinHealthList.mockReset()
    getCoinHealthList.mockResolvedValue({ data: { coins: [], pagination: { total: 0 }, facets: { countries: [], missing: [] } } })
  })

  it('shows the themes, the monetary systems or the mints to complete, one tab each', async () => {
    const wrapper = mountSection()
    await flushPromises()
    expect(wrapper.get('h2').text()).toBe('Completar dados')
    expect(wrapper.attributes('id')).toBe('completar-dados')
    expect(tabLabels(wrapper)).toEqual(['Temas', 'Sistemas monetários', 'Casas da moeda'])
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

    await wrapper.get('[data-testid="complete-tab-mintLocations"]').trigger('click')
    expect(wrapper.get('.stub-field').text()).toBe('mintLocation')
    await wrapper.get('[data-testid="complete-tab-grades"]').trigger('click')
    expect(wrapper.find('.stub-grades').exists()).toBe(true)
    await wrapper.get('[data-testid="complete-tab-photoSides"]').trigger('click')
    expect(wrapper.get('.stub-photos').text()).toBe('oneSide')
    await wrapper.get('[data-testid="complete-tab-staleValues"]').trigger('click')
    expect(wrapper.get('.stub-values').text()).toBe('stale')
    // From the valuations: to the grades, which Numista prices by.
    await wrapper.get('.stub-values').trigger('click')
    expect(wrapper.find('.stub-grades').exists()).toBe(true)
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual(['grades'])
    // From the grades, once priced: to the valuations.
    await wrapper.get('.stub-grades').trigger('click')
    expect(wrapper.get('.stub-values').text()).toBe('missing')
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
    expect(tabLabels(unknown)).toHaveLength(12)
  })
})

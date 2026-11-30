import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { defineComponent, h } from 'vue'
import { mount } from '@vue/test-utils'
import { getCoinDenominations, getCoinEras, getCoinOptions, getCoinPeriods, getCoins, getSets } from '@/api/client'
import { useCoinsStore } from '@/stores/coins'
import { EXTINCT_COUNTRIES, extinctCountryFilter } from '@/utils/countryFilter'
import { resetCoinVocabulary } from '@/i18n/coinVocabulary'
import { useCollectionFilters } from '../useCollectionFilters'

vi.mock('@/api/client', () => ({
  getCoins: vi.fn(),
  getCoinDenominations: vi.fn(),
  getCoinEras: vi.fn(),
  getCoinOptions: vi.fn(),
  getCoinPeriods: vi.fn(),
  getSets: vi.fn(),
}))

describe('useCollectionFilters', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    localStorage.clear()
    sessionStorage.clear()
    vi.clearAllMocks()
    resetCoinVocabulary()
  })

  it('offers the standard sets as filters, even when coin options are unavailable, and filters by one', async () => {
    vi.mocked(getSets).mockResolvedValue({
      data: {
        sets: [
          { id: 2, name: 'Euro 2007', color: '#b08d57', setType: 'standard' },
          { id: 3, name: 'Smart', color: '#6b7280', setType: 'smart' },
        ],
      },
    } as Awaited<ReturnType<typeof getSets>>)
    vi.mocked(getCoins).mockResolvedValue({ data: { coins: [], total: 0 } } as unknown as Awaited<ReturnType<typeof getCoins>>)
    vi.mocked(getCoinOptions).mockRejectedValue({ response: { status: 500 } })

    let filters!: ReturnType<typeof useCollectionFilters>
    const wrapper = mount(defineComponent({
      setup() {
        filters = useCollectionFilters()
        return () => h('div')
      },
    }))
    await filters.fetchUserSets()

    expect(filters.userSets.value).toEqual([{ id: 2, name: 'Euro 2007', color: '#b08d57' }])
    filters.selectedSet.value = '2'
    await vi.waitFor(() => expect(vi.mocked(getCoins).mock.lastCall?.[0]).toMatchObject({ set: '2' }))
    wrapper.unmount()
  })

  it("offers the chosen country's periods, filters by one, and starts again with another country", async () => {
    vi.mocked(getCoins).mockResolvedValue({ data: { coins: [], total: 0 } } as unknown as Awaited<ReturnType<typeof getCoins>>)
    vi.mocked(getCoinPeriods).mockResolvedValue({ data: [{ period: 'República Portuguesa 1986–2001', count: 48 }] } as unknown as Awaited<ReturnType<typeof getCoinPeriods>>)
    let filters!: ReturnType<typeof useCollectionFilters>
    const wrapper = mount(defineComponent({
      setup() {
        filters = useCollectionFilters()
        return () => h('div')
      },
    }))

    filters.selectedCountry.value = 'Portugal'
    await vi.waitFor(() => expect(filters.periodOptions.value).toHaveLength(1))
    expect(getCoinPeriods).toHaveBeenCalledWith('Portugal')
    filters.selectedPeriod.value = 'República Portuguesa 1986–2001'
    await vi.waitFor(() => expect(vi.mocked(getCoins).mock.lastCall?.[0]).toMatchObject({ country: 'Portugal', period: 'República Portuguesa 1986–2001' }))

    vi.mocked(getCoinPeriods).mockResolvedValue({ data: [] } as unknown as Awaited<ReturnType<typeof getCoinPeriods>>)
    filters.selectedCountry.value = 'Espanha'
    await vi.waitFor(() => expect(filters.selectedPeriod.value).toBe(''))
    await vi.waitFor(() => expect(vi.mocked(getCoins).mock.lastCall?.[0]).toMatchObject({ country: 'Espanha', period: undefined }))
    filters.selectedCountry.value = ''
    await vi.waitFor(() => expect(filters.periodOptions.value).toEqual([]))
    wrapper.unmount()
  })

  it('asks for the coins of every extinct country rather than one country', async () => {
    vi.mocked(getCoins).mockResolvedValue({ data: { coins: [], total: 0 } } as unknown as Awaited<ReturnType<typeof getCoins>>)
    let filters!: ReturnType<typeof useCollectionFilters>
    const wrapper = mount(defineComponent({
      setup() {
        filters = useCollectionFilters()
        return () => h('div')
      },
    }))

    filters.selectedCountry.value = EXTINCT_COUNTRIES
    await vi.waitFor(() => expect(getCoins).toHaveBeenCalled())
    expect(vi.mocked(getCoins).mock.lastCall?.[0]).toMatchObject({ extinct: 'true', country: undefined })

    // One of them, from the extinct countries' page.
    filters.selectedCountry.value = extinctCountryFilter('ussr')
    await vi.waitFor(() => expect(vi.mocked(getCoins).mock.lastCall?.[0]).toMatchObject({ extinct: 'ussr', country: undefined }))

    filters.selectedCountry.value = 'Portugal'
    await vi.waitFor(() => expect(vi.mocked(getCoins).mock.lastCall?.[0]).toMatchObject({ country: 'Portugal', extinct: undefined }))

    // The legal tender filter goes to the server as is.
    filters.selectedCirculation.value = 'current'
    await vi.waitFor(() => expect(vi.mocked(getCoins).mock.lastCall?.[0]).toMatchObject({ circulation: 'current', country: 'Portugal' }))

    // So does the commemorative one, together with the others.
    filters.selectedCommemorative.value = 'true'
    await vi.waitFor(() => expect(vi.mocked(getCoins).mock.lastCall?.[0]).toMatchObject({ commemorative: 'true', circulation: 'current' }))

    // And the Numista kind of coin.
    filters.selectedClassification.value = 'non-circulating'
    await vi.waitFor(() => expect(vi.mocked(getCoins).mock.lastCall?.[0]).toMatchObject({ classification: 'non-circulating', commemorative: 'true' }))

    // And only the duplicates to trade, off when not asked for.
    expect(vi.mocked(getCoins).mock.lastCall?.[0]).toMatchObject({ repeated: undefined })
    filters.selectedRepeated.value = true
    await vi.waitFor(() => expect(vi.mocked(getCoins).mock.lastCall?.[0]).toMatchObject({ repeated: 'true', classification: 'non-circulating' }))

    // And only the coins without a grade, off when not asked for.
    expect(vi.mocked(getCoins).mock.lastCall?.[0]).toMatchObject({ ungraded: undefined })
    filters.selectedUngraded.value = true
    await vi.waitFor(() => expect(vi.mocked(getCoins).mock.lastCall?.[0]).toMatchObject({ ungraded: 'true', repeated: 'true' }))
    wrapper.unmount()
  })

  it("offers the collection's face values and filters by one", async () => {
    vi.mocked(getSets).mockResolvedValue({ data: { sets: [] } } as unknown as Awaited<ReturnType<typeof getSets>>)
    vi.mocked(getCoins).mockResolvedValue({ data: { coins: [], total: 0 } } as unknown as Awaited<ReturnType<typeof getCoins>>)
    vi.mocked(getCoinDenominations).mockResolvedValue({
      data: [{ denomination: '2 euro', count: 92 }, { denomination: '5 euro', count: 36 }],
    } as unknown as Awaited<ReturnType<typeof getCoinDenominations>>)

    let filters!: ReturnType<typeof useCollectionFilters>
    const wrapper = mount(defineComponent({
      setup() {
        filters = useCollectionFilters()
        return () => h('div')
      },
    }))
    await filters.fetchUserSets()

    expect(getCoinDenominations).toHaveBeenCalledWith('coin')
    expect(filters.denominationOptions.value.map((option) => option.denomination)).toEqual(['2 euro', '5 euro'])
    filters.selectedDenomination.value = '2 euro'
    await vi.waitFor(() => expect(vi.mocked(getCoins).mock.lastCall?.[0]).toMatchObject({ denomination: '2 euro', kind: 'coin' }))
    wrapper.unmount()
  })

  it('turns every filter off at once with one reload, keeping the search and the order', async () => {
    vi.mocked(getCoins).mockResolvedValue({ data: { coins: [], total: 0 } } as unknown as Awaited<ReturnType<typeof getCoins>>)
    vi.mocked(getCoinPeriods).mockResolvedValue({ data: [] } as unknown as Awaited<ReturnType<typeof getCoinPeriods>>)
    let filters!: ReturnType<typeof useCollectionFilters>
    const wrapper = mount(defineComponent({
      setup() {
        filters = useCollectionFilters()
        return () => h('div')
      },
    }))
    filters.search.value = 'euro'
    filters.sortKey.value = 'year_asc'
    filters.selectedDenomination.value = '2 euro'
    filters.selectedSet.value = '2'
    filters.selectedCountry.value = 'Portugal'
    filters.selectedPresentation.value = 'proof'
    filters.selectedRarity.value = 'rare'
    filters.selectedCirculation.value = 'current'
    filters.selectedCommemorative.value = 'true'
    filters.selectedClassification.value = 'circulating'
    filters.selectedRepeated.value = true
    filters.selectedUngraded.value = true
    filters.selectedEra.value = 'modern'
    await vi.waitFor(() => expect(vi.mocked(getCoins).mock.lastCall?.[0]).toMatchObject({ search: 'euro', country: 'Portugal', set: '2', ungraded: 'true', era: 'modern' }))
    await new Promise((resolve) => setTimeout(resolve, 0))
    vi.mocked(getCoins).mockClear()

    filters.clearFilters()
    await vi.waitFor(() => expect(getCoins).toHaveBeenCalled())
    await new Promise((resolve) => setTimeout(resolve, 0))
    expect(getCoins).toHaveBeenCalledTimes(1)
    expect(vi.mocked(getCoins).mock.lastCall?.[0]).toMatchObject({
      search: 'euro', sort: 'year', order: 'asc',
      denomination: undefined, set: undefined, country: undefined, period: undefined, presentation: undefined, rarity: undefined,
      circulation: undefined, commemorative: undefined, classification: undefined, repeated: undefined, ungraded: undefined, era: undefined,
    })
    wrapper.unmount()
  })

  it("offers the coins' eras, filters by one, and starts with the one the statistics chose", async () => {
    vi.mocked(getSets).mockResolvedValue({ data: { sets: [] } } as unknown as Awaited<ReturnType<typeof getSets>>)
    vi.mocked(getCoins).mockResolvedValue({ data: { coins: [], total: 0 } } as unknown as Awaited<ReturnType<typeof getCoins>>)
    vi.mocked(getCoinEras).mockResolvedValue({
      data: [{ era: 'modern', count: 480 }, { era: 'ancient', count: 2 }],
    } as unknown as Awaited<ReturnType<typeof getCoinEras>>)
    useCoinsStore().selectedEra = 'ancient'

    let filters!: ReturnType<typeof useCollectionFilters>
    const wrapper = mount(defineComponent({
      setup() {
        filters = useCollectionFilters()
        return () => h('div')
      },
    }))
    expect(filters.selectedEra.value).toBe('ancient')
    filters.loadCoins()
    expect(vi.mocked(getCoins).mock.lastCall?.[0]).toMatchObject({ era: 'ancient', kind: 'coin' })
    await filters.fetchUserSets()

    expect(getCoinEras).toHaveBeenCalledWith('coin')
    expect(filters.eraOptions.value.map((option) => option.era)).toEqual(['modern', 'ancient'])
    filters.selectedEra.value = 'modern'
    await vi.waitFor(() => expect(vi.mocked(getCoins).mock.lastCall?.[0]).toMatchObject({ era: 'modern', kind: 'coin' }))
    expect(useCoinsStore().selectedEra).toBe('modern')
    wrapper.unmount()
  })
})

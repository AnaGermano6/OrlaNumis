import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { defineComponent, h } from 'vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import CollectionMapPage from '../CollectionMapPage.vue'
import { setLocale } from '@/i18n'
import { useCoinsStore } from '@/stores/coins'
import type { Coin } from '@/types'
import type { WorldCountryCollection } from '@/utils/worldCountries'

const mocks = vi.hoisted(() => ({
  getCoins: vi.fn(),
  getCoinStatusGroups: vi.fn(),
  getMintLocations: vi.fn(),
  loadWorldCountries: vi.fn(),
  replace: vi.fn(),
  push: vi.fn(),
  query: {} as Record<string, string>,
  mapProps: [] as Record<string, unknown>[],
  mobile: false,
}))

vi.mock('@/composables/useLayout', async () => {
  const { ref } = await import('vue')
  return { useLayout: () => ({ isMobile: ref(mocks.mobile) }) }
})

vi.mock('@/api/client', () => ({
  getCoins: mocks.getCoins,
  getCoinStatusGroups: mocks.getCoinStatusGroups,
  getMintLocations: mocks.getMintLocations,
}))
vi.mock('vue-router', () => ({
  useRoute: () => ({ query: mocks.query }),
  useRouter: () => ({ replace: mocks.replace, push: mocks.push }),
  RouterLink: { template: '<a><slot /></a>' },
}))
vi.mock('@/utils/worldCountries', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/utils/worldCountries')>()),
  loadWorldCountries: mocks.loadWorldCountries,
}))
vi.mock('@/components/map/CountryCoinsMap.vue', () => ({
  default: defineComponent({
    props: {
      collection: { type: Object, required: true },
      points: { type: Array, required: true },
      shades: { type: Map, required: true },
      describe: { type: Function, required: true },
      selectable: { type: Set, required: true },
      selectedKey: { type: String, default: null },
      missing: { type: Set, default: () => new Set() },
      overlays: { type: Array, default: () => [] },
      pins: { type: Array, default: () => [] },
      selectedPin: { type: String, default: null },
      focus: { type: Array, default: null },
    },
    emits: ['select', 'select-pin'],
    setup(props) {
      return () => {
        mocks.mapProps.push({ ...props })
        return h('div', { 'data-testid': 'map' })
      }
    },
  }),
}))

const square = { type: 'Polygon' as const, coordinates: [[[0, 0], [1, 0], [1, 1], [0, 0]]] }
const WORLD: WorldCountryCollection = {
  type: 'FeatureCollection',
  features: [
    { type: 'Feature', properties: { iso: 'PT', name: 'Portugal', namePt: 'Portugal', aliases: ['Portugal'] }, geometry: square },
    { type: 'Feature', properties: { iso: 'FR', name: 'France', namePt: 'França', aliases: ['França'] }, geometry: square },
    { type: 'Feature', properties: { iso: 'RS', name: 'Serbia', namePt: 'Sérvia', aliases: ['Serbia'] }, geometry: square },
    { type: 'Feature', properties: { iso: 'ES', name: 'Spain', namePt: 'Espanha', aliases: ['Espanha'] }, geometry: square },
  ],
}

function coin(id: number, fields: Partial<Coin>): Coin {
  return { id, name: `Coin ${id}`, era: 'modern', images: [], references: [], currentValue: null, ...fields } as Coin
}

const COINS = [
  coin(1, { name: '2 euro 2007', country: 'Portugal', year: 2007, currentValue: 3, mint: 'Imprensa Nacional - Casa da Moeda' }),
  coin(2, { name: '1 escudo 1980', country: 'Portugal', year: 1980, currentValue: 0.5 }),
  coin(3, { name: '2 euro 2020', country: 'França', year: 2020, currentValue: 2 }),
  coin(4, { name: '1 euro 2010', country: 'Mónaco', year: 2010, currentValue: 10 }),
  coin(5, { name: '10 dinar 1987', country: 'Jugoslávia', year: 1987 }),
]

function lastMap() {
  return mocks.mapProps.at(-1)!
}

async function mountPage() {
  const wrapper = mount(CollectionMapPage, {
    global: { stubs: { teleport: true, DesktopPageContext: { template: '<div><slot /></div>' }, AppIconButton: true, RouterLink: { template: '<a><slot /></a>' }, CoinListTable: { props: ['coins'], template: '<ol><li v-for="c in coins" :key="c.id">{{ c.name }}</li></ol>' } } },
  })
  await flushPromises()
  return wrapper
}

describe('CollectionMapPage', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    setLocale('pt-PT')
    Object.values(mocks).forEach((mock) => typeof mock === 'function' && 'mockReset' in mock && mock.mockReset())
    mocks.mapProps.length = 0
    for (const key of Object.keys(mocks.query)) delete mocks.query[key]
    // Two pages of coins.
    mocks.getCoins.mockImplementation(async ({ page }: { page: number }) => ({ data: { coins: page === 1 ? COINS.slice(0, 3) : COINS.slice(3), total: 103 } }))
    mocks.getCoinStatusGroups.mockResolvedValue({ data: { current: [1, 3, 4], demonetized: [2, 5], commemorative: [3], regular: [1, 2, 4] } })
    mocks.getMintLocations.mockResolvedValue({ data: [] })
    mocks.loadWorldCountries.mockResolvedValue(WORLD)
  })
  afterEach(() => setLocale('en'))

  it("on a phone keeps its options behind a floating button, in a sheet, counting the filters on", async () => {
    mocks.mobile = true
    try {
      const wrapper = await mountPage()
      // No options on the page: the floating button opens them.
      expect(wrapper.find('[data-testid="map-metric"]').exists()).toBe(false)
      const button = wrapper.get('[data-testid="gallery-filters-button"]')
      expect(button.attributes('aria-label')).toBe('Opções do mapa')

      await button.trigger('click')
      const sheet = wrapper.get('[data-testid="gallery-filters"]')
      expect(sheet.get('h2').text()).toBe('Opções do mapa')
      // No search on the map.
      expect(sheet.find('[data-testid="gallery-search"]').exists()).toBe(false)
      await sheet.get('[data-testid="map-target"]').setValue('euro')
      await sheet.get('[data-testid="map-circulation"]').setValue('current')
      await sheet.get('[data-testid="gallery-filters-done"]').trigger('click')
      expect(wrapper.find('[data-testid="gallery-filters"]').exists()).toBe(false)
      expect(wrapper.get('[data-testid="gallery-filters-count"]').text()).toBe('2')

      // The sheet's own button turns them off, the target too (none beside the filters there).
      await wrapper.get('[data-testid="gallery-filters-button"]').trigger('click')
      const again = wrapper.get('[data-testid="gallery-filters"]')
      expect(again.find('[data-testid="clear-filters"]').exists()).toBe(false)
      await again.get('[data-testid="gallery-filters-clear"]').trigger('click')
      expect(wrapper.find('[data-testid="gallery-filters-count"]').exists()).toBe(false)
      expect((again.get('[data-testid="map-target"]').element as HTMLSelectElement).value).toBe('')
      expect((again.get('[data-testid="map-circulation"]').element as HTMLSelectElement).value).toBe('')

      // The continents are chosen there too; under the map, their coins and value as numbers.
      expect(wrapper.find('[data-testid="map-continents"]').exists()).toBe(false)
      const kpi = wrapper.get('[data-testid="map-continent-kpi-europe"]')
      // Its coins, its name and what they are worth.
      expect(kpi.findAll('span').map((part) => part.text().replace(/\s/g, ' '))).toEqual(['5', 'Europa', '15,50 US$'])
      expect(kpi.attributes('aria-pressed')).toBe('false')
      const continent = again.get('[data-testid="map-continent"]')
      expect(continent.findAll('option').map((option) => option.text())).toEqual(['Todos os continentes', 'Europa · 5 moedas'])
      await continent.setValue('europe')
      expect(lastMap().focus).not.toBeNull()
      expect(wrapper.get('[data-testid="map-continent-kpi-europe"]').attributes('aria-pressed')).toBe('true')
      // It counts as one on: the sheet's button turns it off with the others.
      expect(again.get('[data-testid="gallery-filters-clear"]').attributes('disabled')).toBeUndefined()
      await again.get('[data-testid="gallery-filters-clear"]').trigger('click')
      expect(lastMap().focus).toBeNull()
      expect((again.get('[data-testid="map-continent"]').element as HTMLSelectElement).value).toBe('')

      // A tap on a continent's numbers zooms there too, and a second back out.
      await wrapper.get('[data-testid="map-continent-kpi-europe"]').trigger('click')
      expect((again.get('[data-testid="map-continent"]').element as HTMLSelectElement).value).toBe('europe')
      await wrapper.get('[data-testid="map-continent-kpi-europe"]').trigger('click')
      expect(lastMap().focus).toBeNull()
      wrapper.unmount()
    } finally {
      mocks.mobile = false
    }
  })

  it('on a phone lists the places in a menu, each with its coins, and chooses one from there', async () => {
    mocks.mobile = true
    try {
      const wrapper = await mountPage()
      expect(wrapper.find('[data-testid="map-country-list"]').exists()).toBe(false)
      const menu = wrapper.get('[data-testid="map-country-menu"]')
      expect(menu.get('h2').text()).toBe('Países')
      await menu.get('[role="combobox"]').trigger('click')
      // The sheets and menus render in place here.
      const options = () => wrapper.findAll('[data-testid="country-select-option"]')
      const labels = options().map((option) => option.text().replace(/\s+/g, ' ').trim())
      expect(labels[0]).toBe('Todos os países')
      expect(labels).toContain('🇵🇹Portugal · 2')
      expect(labels.some((label) => label?.startsWith('Jugoslávia *'))).toBe(true)
      await options().find((option) => option.text().includes('Portugal'))!.trigger('click')
      await flushPromises()
      expect(wrapper.get('[data-testid="map-country-panel"]').text()).toContain('Portugal')
      expect(lastMap().selectedKey).toBe('PT')

      // Every country again: none chosen.
      await wrapper.get('[data-testid="map-country-menu"] [role="combobox"]').trigger('click')
      await options()[0]!.trigger('click')
      await flushPromises()
      expect(lastMap().selectedKey).toBeNull()
      wrapper.unmount()
    } finally {
      mocks.mobile = false
    }
  })

  it('loads every coin and shades countries, territories and nothing off the map', async () => {
    const wrapper = await mountPage()

    expect(mocks.getCoins).toHaveBeenCalledTimes(2)
    expect(wrapper.get('[data-testid="map-summary"]').text()).toContain('4 países')
    expect(wrapper.get('[data-testid="map-summary"]').text()).toContain('5 moedas')
    const shades = lastMap().shades as Map<string, number>
    expect(Object.fromEntries(shades)).toEqual({ PT: 2, FR: 1, MC: 1 })
    expect((lastMap().describe as (key: string, label: string) => string)('PT', 'Portugal')).toBe('Portugal: 2 moedas')
    // The list ranks the places, Yugoslavia off the map.
    expect(wrapper.get('[data-testid="map-country-list"]').text().replace(/\s+/g, ' ')).toContain('Jugoslávia *')
  })

  it('lists the chosen country\'s coins, keeps the choice in the address and opens the gallery on it', async () => {
    const wrapper = await mountPage()
    await wrapper.findAll('[data-testid="map-country-list"] button').find((button) => button.text().startsWith('Portugal'))!.trigger('click')

    const panel = wrapper.get('[data-testid="map-country-panel"]')
    expect(panel.text()).toContain('Portugal')
    expect(panel.text()).toContain('Anos 1980–2007')
    expect(panel.findAll('li').map((item) => item.text())).toEqual(['1 escudo 1980', '2 euro 2007'])
    expect(mocks.replace).toHaveBeenLastCalledWith({ query: { country: 'PT' } })
    expect(lastMap().selectedKey).toBe('PT')

    await panel.findAll('button').find((button) => button.text() === 'Ver na galeria')!.trigger('click')
    expect(useCoinsStore().selectedCountry).toBe('Portugal')
    expect(mocks.push).toHaveBeenCalledWith('/')
  })

  it('colours by value and filters by legal tender, commemorative and years', async () => {
    const wrapper = await mountPage()
    await wrapper.get('[data-testid="map-metric"]').setValue('value')
    expect(wrapper.get('[data-testid="map-legend"]').text()).toContain('Valor por país')

    await wrapper.get('[data-testid="map-circulation"]').setValue('current')
    expect(wrapper.text()).toContain('3 de 5 moedas com estes filtros')
    // Values 3 €, 2 € and 10 €: steps by quarters.
    expect(Object.fromEntries(lastMap().shades as Map<string, number>)).toEqual({ PT: 2, FR: 1, MC: 4 })

    await wrapper.get('[data-testid="map-commemorative"]').setValue('true')
    expect(Object.keys(Object.fromEntries(lastMap().shades as Map<string, number>))).toEqual(['FR'])

    await wrapper.findAll('button').find((button) => button.text() === 'Limpar filtros')!.trigger('click')
    await wrapper.get('[data-testid="map-year-to"]').setValue('1999')
    await wrapper.get('[data-testid="map-year-to"]').trigger('change')
    expect(wrapper.text()).toContain('2 de 5 moedas com estes filtros')
  })

  it('turns the filters and the target off at once, offered while one is on', async () => {
    const wrapper = await mountPage()
    expect(wrapper.find('[data-testid="clear-filters"]').exists()).toBe(false)
    await wrapper.get('[data-testid="map-target"]').setValue('euro')
    await wrapper.get('[data-testid="map-commemorative"]').setValue('true')

    await wrapper.get('[data-testid="clear-filters"]').trigger('click')
    expect((wrapper.get('[data-testid="map-target"]').element as HTMLSelectElement).value).toBe('')
    expect((wrapper.get('[data-testid="map-commemorative"]').element as HTMLSelectElement).value).toBe('')
    expect(wrapper.find('[data-testid="map-target-progress"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="clear-filters"]').exists()).toBe(false)
  })

  it('shows the euro countries still missing and lets one be chosen', async () => {
    const wrapper = await mountPage()
    await wrapper.get('[data-testid="map-target"]').setValue('euro')

    const progress = wrapper.get('[data-testid="map-target-progress"]')
    expect(progress.text()).toContain('Países do euro: moedas de 3 de 25')
    expect((lastMap().missing as Set<string>).has('ES')).toBe(true)
    expect((lastMap().selectable as Set<string>).has('ES')).toBe(true)

    await progress.findAll('button').find((button) => button.text() === 'Espanha')!.trigger('click')
    expect(wrapper.get('[data-testid="map-country-panel"]').text()).toContain('Ainda não tem moedas de Espanha.')
  })

  it('hatches extinct countries, pins mints and narrows the list to a continent', async () => {
    const wrapper = await mountPage()
    await wrapper.get('[data-testid="map-layer-extinct"]').setValue(true)
    expect(lastMap().overlays).toEqual([{ key: 'name:Jugoslávia', places: ['RS', 'HR', 'SI', 'BA', 'MK', 'ME', 'XK'], tooltip: 'Jugoslávia (já não existe): 1 moeda' }])

    await wrapper.get('[data-testid="map-layer-mints"]').setValue(true)
    await flushPromises()
    expect(mocks.getMintLocations).toHaveBeenCalled()
    expect(lastMap().pins).toMatchObject([{ key: 'builtin:incm', count: 1 }])

    const continents = wrapper.get('[data-testid="map-continents"]')
    expect(continents.text()).toContain('Europa')
    await continents.findAll('button').find((button) => button.text().startsWith('Europa'))!.trigger('click')
    expect(lastMap().focus).toContain('PT')
    expect(wrapper.get('[data-testid="map-country-list"]').text()).toContain('Jugoslávia')
  })

  it('reopens on the place kept in the address', async () => {
    mocks.query.country = 'MC'
    const wrapper = await mountPage()
    expect(wrapper.get('[data-testid="map-country-panel"]').text()).toContain('Mónaco')
    expect(lastMap().selectedKey).toBe('MC')
  })

  it('shows the coins in one tab and the banknotes in the other, each in its own words', async () => {
    const notes = [
      coin(11, { name: '1000 escudos 1996', kind: 'banknote', country: 'Portugal', year: 1996, currentValue: 8 }),
      coin(12, { name: '100 francs 1997', kind: 'banknote', country: 'França', year: 1997 }),
    ]
    mocks.getCoins.mockImplementation(async ({ page }: { page: number }) => ({ data: { coins: page === 1 ? [...COINS.slice(0, 3), ...notes] : COINS.slice(3), total: 105 } }))
    const wrapper = await mountPage()

    // The coins' tab first: the banknotes left out.
    expect(wrapper.get('h1').text()).toBe('Mapa da coleção')
    expect(wrapper.get('[data-testid="map-tab-coins"]').attributes('aria-selected')).toBe('true')
    expect(wrapper.get('[data-testid="map-summary"]').text()).toContain('5 moedas')
    expect((lastMap().describe as (key: string, label: string) => string)('PT', 'Portugal')).toBe('Portugal: 2 moedas')
    expect(wrapper.find('[data-testid="map-layer-mints"]').exists()).toBe(true)

    await wrapper.get('[data-testid="map-tab-banknotes"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="map-summary"]').text()).toContain('2 países')
    expect(wrapper.get('[data-testid="map-summary"]').text()).toContain('2 notas')
    expect(Object.fromEntries(lastMap().shades as Map<string, number>)).toEqual({ PT: 1, FR: 1 })
    expect((lastMap().describe as (key: string, label: string) => string)('FR', 'França')).toBe('França: 1 nota')
    // Mints strike coins: no layer of them here.
    expect(wrapper.find('[data-testid="map-layer-mints"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="map-country-panel"]').text()).toContain('ver as notas que já tem dele')
    expect(mocks.replace).toHaveBeenLastCalledWith({ query: { tab: 'banknotes' } })

    // A country's banknotes, opened on the banknotes' page.
    await wrapper.findAll('[data-testid="map-country-list"] button').find((button) => button.text().startsWith('Portugal'))!.trigger('click')
    const panel = wrapper.get('[data-testid="map-country-panel"]')
    expect(panel.findAll('li').map((item) => item.text())).toEqual(['1000 escudos 1996'])
    expect(mocks.replace).toHaveBeenLastCalledWith({ query: { tab: 'banknotes', country: 'PT' } })
    await panel.findAll('button').find((button) => button.text() === 'Ver nas notas')!.trigger('click')
    expect(mocks.push).toHaveBeenCalledWith({ path: '/banknotes', query: { country: 'Portugal' } })
  })

  it('opens on the banknotes kept in the address, and says when none has a country', async () => {
    mocks.query.tab = 'banknotes'
    const wrapper = await mountPage()

    expect(wrapper.get('[data-testid="map-tab-banknotes"]').attributes('aria-selected')).toBe('true')
    expect(wrapper.get('[data-testid="map-empty"]').text()).toBe('Ainda nenhuma nota da coleção tem país.')
    // The coins' tab is still there.
    await wrapper.get('[data-testid="map-tab-coins"]').trigger('click')
    expect(wrapper.find('[data-testid="map-empty"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="map-summary"]').text()).toContain('5 moedas')
  })
})


import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import EuroGridPage from '../EuroGridPage.vue'
import EuroCirculationGrid from '@/components/euro-grid/EuroCirculationGrid.vue'
import EuroCommemorativeGrid from '@/components/euro-grid/EuroCommemorativeGrid.vue'
import { setLocale } from '@/i18n'
import type { CoinRelease, EuroGrid, EuroGridValue } from '@/api/client'

const mocks = vi.hoisted(() => ({ getEuroGrid: vi.fn(), getEuroGridMintages: vi.fn(), saveToWishlist: vi.fn(), removeFromWishlist: vi.fn(), showToast: vi.fn(), mobile: false }))
vi.mock('@/composables/useReleaseWishlist', () => ({ useReleaseWishlist: () => ({ saveToWishlist: mocks.saveToWishlist, removeFromWishlist: mocks.removeFromWishlist }) }))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast: mocks.showToast }) }))
vi.mock('@/api/client', () => ({ getEuroGrid: mocks.getEuroGrid, getEuroGridMintages: mocks.getEuroGridMintages }))
vi.mock('@/composables/useLayout', async () => {
  const { ref } = await import('vue')
  return { useLayout: () => ({ isMobile: ref(mocks.mobile) }) }
})

const VALUES: EuroGridValue[] = ['2euro', '1euro', '50cent', '20cent', '10cent', '5cent', '2cent', '1cent']

function eight(prefix: string, owned: Partial<Record<EuroGridValue, number[]>> = {}, images = true) {
  return VALUES.map((value) => ({ value, imageUrl: images ? `https://www.ecb.europa.eu/${prefix}_${value}.jpg` : undefined, ownedYears: owned[value] ?? [] }))
}

function release(country: string, title: string, from: string, owned = false, volume?: number): CoinRelease {
  return { source: 'ecb', kind: 'commemorative', country, title, faceValue: 2, imageUrl: `https://www.ecb.europa.eu/${country}-${title}.jpg`, pageUrl: 'https://www.ecb.europa.eu/comm', from, to: from, upcoming: false, owned, volume, id: `${country}-${title}` }
}

const GRID: EuroGrid = {
  values: VALUES,
  commonSides: [{ from: 1999, to: 2006, coins: eight('common1') }, { from: 2007, coins: eight('common2') }],
  countries: [
    {
      country: 'BE',
      series: [{ from: 1999, to: 2013, coins: eight('be1', { '1euro': [2002] }) }, { from: 2014, coins: eight('be2', { '1euro': [2015] }) }],
      commemoratives: [release('BE', 'Treaty of Rome', '2007-03', true)],
    },
    {
      country: 'DE',
      series: [{ from: 2002, coins: eight('de') }],
      commemoratives: [release('DE', 'Holstentor', '2006-02'), release('DE', 'Treaty of Rome', '2007-03'), release('DE', 'Mecklenburg', '2007-02', false, 30000000)],
    },
    { country: 'EE', series: [{ from: 2011, coins: eight('ee', {}, false) }], commemoratives: [] },
  ],
}

const text = (value: string) => value.replace(/\s+/g, ' ').trim()

const mounted: { unmount: () => void }[] = []
function mountPage() {
  // The sheets (BaseModal) render in place, where the wrapper finds them.
  const wrapper = mount(EuroGridPage, { global: { stubs: { RouterLink: RouterLinkStub, teleport: true } } })
  mounted.push(wrapper)
  return wrapper
}

describe('EuroGridPage', () => {
  beforeEach(() => {
    setLocale('pt-PT')
    mocks.getEuroGrid.mockResolvedValue({ data: GRID })
    mocks.getEuroGridMintages.mockResolvedValue({ data: { status: 'ok', types: [{ typeId: 13, title: '1 Euro (Philippe)', issues: [
      { id: 1, year: 2014, mintage: 9000000 },
      { id: 2, year: 2015, mintage: 20000, comment: 'Só em conjuntos' },
    ] }] } })
  })

  afterEach(() => {
    // An open sheet hides the floating buttons until it is gone.
    mounted.splice(0).forEach((wrapper) => wrapper.unmount())
    vi.clearAllMocks()
    mocks.mobile = false
  })

  it('shows the circulation coins by country and value, the common side first, ticking those of the collection', async () => {
    const wrapper = mountPage()
    await flushPromises()

    const grid = wrapper.get('[data-testid="euro-grid-circulation"]')
    // The countries by their names: Alemanha, Bélgica, Estónia.
    expect(grid.findAll('[data-testid^="euro-grid-country-"]').map((row) => row.attributes('data-testid'))).toEqual([
      'euro-grid-country-common', 'euro-grid-country-DE', 'euro-grid-country-BE', 'euro-grid-country-EE',
    ])
    expect(text(grid.get('[data-testid="euro-grid-country-common"]').text())).toContain('Faces comuns')
    // Two series of the common side, one of Germany, two of Belgium, one of Estonia: eight coins each.
    const coins = grid.findAll('[data-testid="euro-grid-coin"]')
    expect(coins).toHaveLength(6 * 8)
    const owned = coins.filter((coin) => coin.attributes('data-owned') === 'true')
    expect(owned.map((coin) => text(coin.attributes('aria-label')!))).toEqual([
      '1 € · Bélgica · 1999–2013 · Na coleção', '1 € · Bélgica · Desde 2014 · Na coleção',
    ])
    expect(owned[0]!.find('[data-testid="euro-grid-owned"]').exists()).toBe(true)
    // No ECB image: its value in its place.
    const estonia = coins.slice(5 * 8)
    expect(estonia[0]!.find('img').exists()).toBe(false)
    expect(text(estonia[0]!.text())).toBe('2 €')
    expect(coins[0]!.get('img').attributes('src')).toBe('https://www.ecb.europa.eu/common1_2euro.jpg')
  })

  it("shows a circulation coin's mintages year by year from Numista, ticking the collection's years, asked once", async () => {
    const wrapper = mountPage()
    await flushPromises()
    const philippe = () => wrapper.findAll('[data-testid="euro-grid-coin"]').find((coin) => text(coin.attributes('aria-label')!) === '1 € · Bélgica · Desde 2014 · Na coleção')!

    await philippe().trigger('click')
    await flushPromises()
    const detail = wrapper.get('[data-testid="euro-grid-detail"]')
    expect(text(detail.get('h2').text())).toBe('1 € · Bélgica')
    expect(detail.get('[data-testid="euro-grid-detail-years"]').text()).toBe('Desde 2014')
    expect(text(detail.get('[data-testid="euro-grid-detail-owned"]').text())).toBe('Na coleção: 2015')
    expect(mocks.getEuroGridMintages).toHaveBeenCalledWith('BE', '1euro', 2014, undefined)
    const rows = detail.findAll('[data-testid="euro-grid-mintage"]')
    expect(rows.map((row) => row.findAll('td').map((cell) => text(cell.text())))).toEqual([['2014', '9 000 000'], ['2015 Só em conjuntos', '20 000']])
    // The collection's year ticked; no mint column without mint marks.
    expect(rows[1]!.find('[aria-label="Na coleção"]').exists()).toBe(true)
    expect(rows[0]!.find('[aria-label="Na coleção"]').exists()).toBe(false)
    expect(detail.findAll('th').map((cell) => cell.text())).toEqual(['Ano', 'Tiragem'])
    expect(detail.get('[data-testid="euro-grid-mintages"] a').attributes('href')).toBe('https://en.numista.com/catalogue/pieces13.html')

    // Closed and opened again: Numista is not asked again.
    await detail.get('button[aria-label="Fechar"]').trigger('click')
    await philippe().trigger('click')
    await flushPromises()
    expect(mocks.getEuroGridMintages).toHaveBeenCalledTimes(1)
    expect(wrapper.findAll('[data-testid="euro-grid-mintage"]')).toHaveLength(2)
  })

  it("says why there are no mintages when Numista cannot answer, and the common side has none", async () => {
    mocks.getEuroGridMintages.mockResolvedValue({ data: { status: 'quota_limited', types: [] } })
    const wrapper = mountPage()
    await flushPromises()
    const coins = wrapper.findAll('[data-testid="euro-grid-coin"]')

    await coins[8 * 2]!.trigger('click')
    await flushPromises()
    expect(text(wrapper.get('[data-testid="euro-grid-mintages"]').text())).toContain('Os pedidos ao Numista deste mês acabaram')
    expect(text(wrapper.get('[data-testid="euro-grid-detail-owned"]').text())).toBe('Ainda não está na coleção')

    await wrapper.get('[data-testid="euro-grid-detail"] button[aria-label="Fechar"]').trigger('click')
    await coins[0]!.trigger('click')
    await flushPromises()
    const detail = wrapper.get('[data-testid="euro-grid-detail"]')
    expect(text(detail.get('h2').text())).toBe('2 € · Face comum')
    expect(detail.get('[data-testid="euro-grid-detail-years"]').text()).toBe('1999–2006')
    expect(detail.find('[data-testid="euro-grid-mintages"]').exists()).toBe(false)
    expect(detail.find('[data-testid="euro-grid-detail-owned"]').exists()).toBe(false)
    expect(mocks.getEuroGridMintages).toHaveBeenCalledTimes(1)
  })

  it('filters by country and by what the collection has, fading the others, and clears them at once', async () => {
    const wrapper = mountPage()
    await flushPromises()
    expect(wrapper.find('[data-testid="clear-filters"]').exists()).toBe(false)

    await wrapper.get('[data-testid="euro-grid-country"]').setValue('BE')
    const grid = () => wrapper.get('[data-testid="euro-grid-circulation"]')
    expect(grid().findAll('[data-testid^="euro-grid-country-"]').map((row) => row.attributes('data-testid'))).toEqual(['euro-grid-country-BE'])

    await wrapper.get('[data-testid="euro-grid-state"]').setValue('owned')
    const faded = grid().findAll('[data-testid="euro-grid-coin"]').filter((coin) => coin.attributes('data-faded') === 'true')
    expect(faded).toHaveLength(14)

    await wrapper.get('[data-testid="clear-filters"]').trigger('click')
    expect(grid().findAll('[data-testid^="euro-grid-country-"]')).toHaveLength(4)
    expect(grid().findAll('[data-testid="euro-grid-coin"]').some((coin) => coin.attributes('data-faded') === 'true')).toBe(false)
  })

  it('shows the commemoratives by country and year, a year as wide as its most coins, filtered by year', async () => {
    const wrapper = mountPage()
    await flushPromises()
    await wrapper.get('[data-testid="euro-grid-tab-commemorative"]').trigger('click')

    const grid = () => wrapper.get('[data-testid="euro-grid-commemorative"]')
    expect(grid().findAll('[data-testid="euro-grid-year"]').map((year) => year.text())).toEqual(['2006', '2007'])
    // Germany's two coins of 2007 make the year two coins wide.
    expect(grid().findAll('[data-testid="euro-grid-year"]').map((year) => year.attributes('data-width'))).toEqual(['1', '2'])
    // Estonia has none.
    expect(grid().findAll('[data-testid^="euro-grid-country-"]').map((row) => row.attributes('data-testid'))).toEqual(['euro-grid-country-DE', 'euro-grid-country-BE'])
    expect(grid().findAll('[data-testid="euro-grid-coin"]').filter((coin) => coin.attributes('data-owned') === 'true').map((coin) => text(coin.attributes('aria-label')!)))
      .toEqual(['2 € · Bélgica · 2007 · Treaty of Rome · Na coleção'])

    await wrapper.get('[data-testid="euro-grid-year-filter"]').setValue('2006')
    expect(grid().findAll('[data-testid="euro-grid-year"]').map((year) => year.text())).toEqual(['2006'])
    expect(grid().findAll('[data-testid^="euro-grid-country-"]').map((row) => row.attributes('data-testid'))).toEqual(['euro-grid-country-DE'])
    await wrapper.get('[data-testid="euro-grid-year-filter"]').setValue('')

    // A commemorative tapped: its mintage as the ECB says, adding it.
    const mecklenburg = grid().findAll('[data-testid="euro-grid-coin"]').find((coin) => coin.attributes('aria-label')!.includes('Mecklenburg'))!
    await mecklenburg.trigger('click')
    const detail = wrapper.get('[data-testid="euro-grid-detail"]')
    expect(text(detail.get('h2').text())).toBe('2 € · Alemanha · 2007')
    expect(text(detail.get('[data-testid="euro-grid-detail-volume"]').text())).toBe('Tiragem: 30 000 000')
    expect(detail.find('[data-testid="euro-grid-detail-add"]').exists()).toBe(true)
    expect(mocks.getEuroGridMintages).not.toHaveBeenCalled()
  })

  it('saves a commemorative to the wishlist from its sheet, a heart on it in the grid, and takes it off again', async () => {
    mocks.saveToWishlist.mockResolvedValue({ result: 'saved', coinId: 77 })
    mocks.removeFromWishlist.mockResolvedValue(undefined)
    const wrapper = mountPage()
    await flushPromises()
    await wrapper.get('[data-testid="euro-grid-tab-commemorative"]').trigger('click')
    const mecklenburg = () => wrapper.findAll('[data-testid="euro-grid-coin"]').find((coin) => coin.attributes('aria-label')!.includes('Mecklenburg'))!
    expect(mecklenburg().find('[data-testid="euro-grid-wished"]').exists()).toBe(false)

    await mecklenburg().trigger('click')
    const heart = () => wrapper.get('[data-testid="euro-grid-detail-wishlist"]')
    expect(text(heart().text())).toBe('Guardar na lista de desejos')
    expect(heart().attributes('aria-pressed')).toBe('false')
    await heart().trigger('click')
    await flushPromises()
    expect(mocks.saveToWishlist).toHaveBeenCalledWith(expect.objectContaining({ country: 'DE', title: 'Mecklenburg' }))
    expect(mocks.showToast).toHaveBeenLastCalledWith('Guardada na lista de desejos: Mecklenburg', 'success')
    expect(text(heart().text())).toBe('Na lista de desejos')
    expect(heart().attributes('aria-pressed')).toBe('true')
    expect(heart().attributes('title')).toBe('Retirar da lista de desejos')
    expect(mecklenburg().find('[data-testid="euro-grid-wished"]').exists()).toBe(true)
    expect(text(mecklenburg().attributes('aria-label')!)).toBe('2 € · Alemanha · 2007 · Mecklenburg · Na lista de desejos')

    // A second press takes it off.
    await heart().trigger('click')
    await flushPromises()
    expect(mocks.removeFromWishlist).toHaveBeenCalledWith(77)
    expect(text(heart().text())).toBe('Guardar na lista de desejos')
    expect(mecklenburg().find('[data-testid="euro-grid-wished"]').exists()).toBe(false)

    // One the collection has has no heart.
    await wrapper.get('[data-testid="euro-grid-detail"] button[aria-label="Fechar"]').trigger('click')
    await wrapper.findAll('[data-testid="euro-grid-coin"]').find((coin) => coin.attributes('aria-label')!.includes('Bélgica'))!.trigger('click')
    expect(wrapper.find('[data-testid="euro-grid-detail-wishlist"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="euro-grid-detail-add"]').exists()).toBe(false)
  })

  it('on a phone, keeps the filters behind a floating button, in a sheet', async () => {
    mocks.mobile = true
    const wrapper = mountPage()
    await flushPromises()

    expect(wrapper.find('[data-testid="euro-grid-filters"]').exists()).toBe(false)
    const button = wrapper.get('[data-testid="gallery-filters-button"]')
    expect(button.attributes('aria-label')).toBe('Filtros')
    await button.trigger('click')
    const sheet = wrapper.get('[data-testid="gallery-filters"]')
    expect(sheet.findAll('.section-label').map((label) => label.text())).toEqual(['País', 'Estado'])
    await sheet.get('[data-testid="euro-grid-state"]').setValue('missing')
    expect(text(sheet.get('[data-testid="gallery-filters-done"]').text())).toBe('Ver 30 moedas')
    await sheet.get('[data-testid="gallery-filters-done"]').trigger('click')
    expect(wrapper.get('[data-testid="gallery-filters-count"]').text()).toBe('1')
  })

  it('on a phone, zooms the coins in or out, back to the size that fits, kept for the next visit', async () => {
    mocks.mobile = true
    localStorage.clear()
    const wrapper = mountPage()
    await flushPromises()

    const range = wrapper.get<HTMLInputElement>('[data-testid="euro-grid-zoom-range"]')
    const reset = wrapper.get('[data-testid="euro-grid-zoom-reset"]')
    expect([range.attributes('min'), range.attributes('max'), range.element.value]).toEqual(['0.5', '2.5', '1'])
    expect(reset.attributes('disabled')).toBeDefined()
    expect(wrapper.getComponent(EuroCirculationGrid).props('zoom')).toBe(1)

    await range.setValue('1.8')
    expect(wrapper.getComponent(EuroCirculationGrid).props('zoom')).toBe(1.8)
    expect(range.attributes('aria-valuetext')).toBe('180%')
    expect(localStorage.getItem('euroGrid:zoom')).toBe('1.8')
    // The commemoratives too.
    await wrapper.get('[data-testid="euro-grid-tab-commemorative"]').trigger('click')
    expect(wrapper.getComponent(EuroCommemorativeGrid).props('zoom')).toBe(1.8)
    // Kept for the next visit.
    const again = mountPage()
    await flushPromises()
    expect(again.getComponent(EuroCirculationGrid).props('zoom')).toBe(1.8)

    await reset.trigger('click')
    expect(wrapper.getComponent(EuroCommemorativeGrid).props('zoom')).toBe(1)
    expect(localStorage.getItem('euroGrid:zoom')).toBeNull()
  })

  it('has no zoom on a wider screen: the coins fill it', async () => {
    localStorage.setItem('euroGrid:zoom', '2')
    const wrapper = mountPage()
    await flushPromises()
    expect(wrapper.find('[data-testid="euro-grid-zoom"]').exists()).toBe(false)
    expect(wrapper.getComponent(EuroCirculationGrid).props('zoom')).toBe(1)
    localStorage.clear()
  })

  it('says so when the grid cannot be loaded', async () => {
    mocks.getEuroGrid.mockRejectedValue(new Error('offline'))
    const wrapper = mountPage()
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toContain('Não foi possível carregar as moedas do euro.')
  })
})

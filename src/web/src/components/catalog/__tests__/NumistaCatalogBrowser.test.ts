import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import NumistaCatalogBrowser from '../NumistaCatalogBrowser.vue'
import { setLocale } from '@/i18n'
import type { CoinMarketValue, NumistaCatalogType } from '@/api/client'

const mocks = vi.hoisted(() => ({
  searchNumistaIssuers: vi.fn(),
  searchNumistaCatalog: vi.fn(),
  getNumistaCatalogType: vi.fn(),
  getNumistaTypeMarketValue: vi.fn(),
  searchCoinPhotos: vi.fn(),
  proxyImage: vi.fn(),
  getNumistaTypeHoldings: vi.fn(),
  listCatalogSavedSearches: vi.fn(),
  saveCatalogSearch: vi.fn(),
  deleteCatalogSavedSearch: vi.fn(),
  createCoin: vi.fn(),
  deleteCoin: vi.fn(),
  addOfficialCoinPhotos: vi.fn(),
  listCatalogs: vi.fn(),
  getCoinOptions: vi.fn(),
}))

vi.mock('@/api/client', () => mocks)

const TYPE: NumistaCatalogType = {
  id: 5,
  url: 'https://en.numista.com/catalogue/pieces5.html',
  title: '50 Escudos',
  issuer: { code: 'portugal', name: 'Portugal' },
  minYear: 1968,
  maxYear: 1972,
  denomination: '50 Escudos',
  rulers: [],
  composition: 'Silver (.650)',
  weightGrams: 18,
  diameterMm: 34,
  mints: ['Lisbon'],
  obverse: { description: 'Shield', lettering: 'REPUBLICA\nPORTUGUESA' },
  reverse: {},
  edge: {},
  references: [{ catalogue: 'KM', number: '599' }],
  photos: [{ side: 'obverse', thumbnail: 'https://en.numista.com/o.jpg', copyright: 'Ana Example', license: 'CC BY-NC' }],
}

function marketValue(currency: string, price: number): CoinMarketValue {
  return {
    status: 'ok',
    numistaTypeId: 5,
    issues: [],
    selectedIssueId: 102,
    currency,
    prices: [{ grade: 'f', price: price / 2 }, { grade: 'vf', price }],
    stale: false,
    catalogPhotos: [],
  }
}

async function wait(ms: number) {
  await new Promise((resolve) => setTimeout(resolve, ms))
  await flushPromises()
}

// The one year searched.
async function setYear(wrapper: ReturnType<typeof mount>, year: string) {
  await wrapper.get('#catalog-year').setValue(year)
}

async function searchAndOpenFirstResult() {
  const wrapper = mount(NumistaCatalogBrowser)
  await wrapper.get('#catalog-query').setValue('50 escudos')
  await setYear(wrapper, '1968')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  await wrapper.get('ul li button').trigger('click')
  await flushPromises()
  return wrapper
}

function buttonWithText(wrapper: ReturnType<typeof mount>, text: string) {
  const button = wrapper.findAll('button').find((item) => item.text().includes(text))
  if (!button) throw new Error(`No button with text ${text}`)
  return button
}

describe('NumistaCatalogBrowser', () => {
  beforeEach(() => {
    Object.values(mocks).forEach((mock) => mock.mockReset())
    setActivePinia(createPinia())
    localStorage.clear()
    mocks.listCatalogSavedSearches.mockResolvedValue({ data: { searches: [] } })
    mocks.listCatalogs.mockResolvedValue([])
    mocks.getCoinOptions.mockRejectedValue(new Error('offline'))
    mocks.addOfficialCoinPhotos.mockResolvedValue({ data: { images: [] } })
    setLocale('en')
    URL.createObjectURL = vi.fn(() => 'blob:catalog-photo')
    mocks.proxyImage.mockResolvedValue({ data: new Blob(['x']) })
    mocks.getNumistaTypeHoldings.mockResolvedValue({ data: { types: [] } })
    mocks.searchCoinPhotos.mockResolvedValue({ data: { status: 'ok', query: '', photos: [] } })
    mocks.searchNumistaCatalog.mockResolvedValue({
      data: { status: 'ok', count: 45, page: 1, types: [{ id: 5, title: '50 Escudos', issuer: { code: 'portugal', name: 'Portugal' }, minYear: 1968, maxYear: 1972 }] },
    })
    mocks.getNumistaCatalogType.mockResolvedValue({
      data: { status: 'ok', type: TYPE, issues: [{ id: 101, year: 1967 }, { id: 102, year: 1968, mintage: 1000000 }] },
    })
  })

  afterEach(() => setLocale('en'))

  it('holds the search in one card: the words, the country, the year, the filters and the buttons', () => {
    const wrapper = mount(NumistaCatalogBrowser)
    const card = wrapper.get('[data-testid="catalog-filters"]')

    expect(card.element.tagName).toBe('FORM')
    expect(card.attributes('role')).toBe('search')
    for (const field of ['#catalog-query', '#catalog-country', '#catalog-year', '[data-testid="catalog-status-held"]', '[data-testid="catalog-save-search"]', 'button[type="submit"]']) {
      expect(card.find(field).exists(), field).toBe(true)
    }
    expect(wrapper.findAll('form')).toHaveLength(1)
    // One year, not a range.
    expect(wrapper.find('#catalog-year-from').exists()).toBe(false)
  })

  it("shows no flag for an issuer that is not a country the app knows", async () => {
    mocks.searchNumistaIssuers.mockResolvedValue({ data: { status: 'ok', issuers: [{ code: 'bayreuth_city', name: 'Bayreuth, Cidade de', parent: 'Estados Germânicos' }, { code: 'chine', name: 'China, República Popular da', parent: 'China' }] } })
    const wrapper = mount(NumistaCatalogBrowser)

    await wrapper.get('#catalog-country').setValue('cid')
    await wait(300)

    expect(wrapper.findAll('[role="option"]').map((option) => option.text())).toEqual(['Bayreuth, Cidade de · Estados Germânicos', '🇨🇳China, República Popular da · China'])
  })

  it('suggests countries and searches within the chosen one', async () => {
    mocks.searchNumistaIssuers.mockResolvedValue({ data: { status: 'ok', issuers: [{ code: 'portugal', name: 'Portugal' }, { code: 'portuguese_india', name: 'Portuguese India', parent: 'India' }] } })
    const wrapper = mount(NumistaCatalogBrowser)

    await wrapper.get('#catalog-country').setValue('port')
    await wait(300)

    expect(mocks.searchNumistaIssuers).toHaveBeenCalledWith('port', 'en')
    const options = wrapper.findAll('[role="option"]')
    // Each with its flag: a colony flies its mother country's.
    expect(options.map((option) => option.text())).toEqual(['🇵🇹Portugal', '🇵🇹Portuguese India · India'])
    await options[0]!.trigger('mousedown')
    expect(wrapper.get('[data-testid="catalog-country-chosen"]').text()).toBe('🇵🇹Portugal')
    expect(wrapper.find('#catalog-country').exists()).toBe(false)

    await setYear(wrapper, '-44')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(mocks.searchNumistaCatalog).toHaveBeenCalledWith({ q: undefined, issuer: 'portugal', year: -44, page: 1, lang: 'en' })
    expect(wrapper.text()).toContain('45 coins found')
    expect(wrapper.text()).toContain('50 Escudos')
    expect(wrapper.text()).toContain('Portugal · 1968–1972')

    await buttonWithText(wrapper, 'Show more').trigger('click')
    await flushPromises()
    expect(mocks.searchNumistaCatalog).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 }))
  })

  it('previews a type and hands back the chosen issue, grade and USD price', async () => {
    mocks.getNumistaTypeMarketValue.mockResolvedValue({ data: marketValue('USD', 30) })
    const wrapper = await searchAndOpenFirstResult()

    expect(mocks.getNumistaCatalogType).toHaveBeenCalledWith(5, 'en')
    expect(mocks.getNumistaTypeMarketValue).toHaveBeenCalledWith(5, { currency: 'USD', issueId: undefined, year: 1968 })
    expect(wrapper.text()).toContain('Silver (.650)')
    expect(wrapper.text()).toContain('KM 599')
    expect(wrapper.text()).toContain('© Ana Example · CC BY-NC')
    expect((wrapper.get('select').element as HTMLSelectElement).value).toBe('102')

    const vf = wrapper.findAll('[aria-pressed]').find((card) => card.text().startsWith('VF'))!
    await vf.trigger('click')
    expect(vf.attributes('aria-pressed')).toBe('true')

    await buttonWithText(wrapper, 'Add to collection').trigger('click')
    await flushPromises()

    const [selection] = wrapper.emitted('use')![0] as [Record<string, unknown>]
    expect(selection).toMatchObject({ grade: 'vf', currentValue: 30, wishlist: false, issue: { id: 102 }, photos: {} })
    // Year, country and denomination let the search find a €2 commemorative's ECB image.
    expect(mocks.searchCoinPhotos).toHaveBeenCalledWith({ q: '50 Escudos 1968', numistaTypeId: 5, lang: 'en', kind: 'coin', year: 1968, country: 'Portugal', denomination: '50 Escudos' })
    expect((selection.type as NumistaCatalogType).id).toBe(5)
  })

  it('uses the USD price for the current value when euros are shown, and can add to the wishlist', async () => {
    setLocale('pt-PT')
    // The viewer chose to see Numista's prices in euros; the collection is in dollars.
    localStorage.setItem('numista:marketValueCurrency', 'EUR')
    mocks.getNumistaTypeMarketValue.mockImplementation((_id: number, params: { currency: string }) =>
      Promise.resolve({ data: params.currency === 'USD' ? marketValue('USD', 33) : marketValue('EUR', 30) }))
    const wrapper = await searchAndOpenFirstResult()

    const vf = wrapper.findAll('[aria-pressed]').find((card) => card.text().startsWith('VF'))!
    await vf.trigger('click')
    await buttonWithText(wrapper, 'Quero ter').trigger('click')
    await flushPromises()

    expect(mocks.getNumistaTypeMarketValue).toHaveBeenLastCalledWith(5, { currency: 'USD', issueId: 102 })
    const [selection] = wrapper.emitted('use')![0] as [Record<string, unknown>]
    expect(selection).toMatchObject({ grade: 'vf', currentValue: 33, wishlist: true })
  })

  it('explains provider problems instead of results', async () => {
    mocks.searchNumistaCatalog.mockResolvedValue({ data: { status: 'unconfigured', count: 0, page: 1, types: [] } })
    const wrapper = mount(NumistaCatalogBrowser)

    await wrapper.get('#catalog-query').setValue('denarius')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(wrapper.text()).toContain('Add a Numista API key in Admin')
  })

  it('speaks of banknotes when it searches banknotes', async () => {
    setLocale('pt-PT')
    const banknote: NumistaCatalogType = {
      ...TYPE, title: '1000 Escudos', category: 'banknote', issuingEntity: 'Banco de Portugal', composition: 'Papel',
      diameterMm: 160, heightMm: 75, printers: ['Valora'], watermark: 'Pedro Álvares Cabral', mints: [], weightGrams: undefined,
    }
    mocks.getNumistaCatalogType.mockResolvedValue({ data: { status: 'ok', type: banknote, issues: [] } })
    const wrapper = mount(NumistaCatalogBrowser, { props: { category: 'banknote' } })

    expect(wrapper.text()).toContain('escolha a nota e o ano')
    expect(wrapper.get('label[for="catalog-query"]').text()).toBe('Nota')
    expect(wrapper.get('#catalog-query').attributes('placeholder')).toBe('Procurar notas (ex.: 1000 escudos, Pedro Álvares Cabral)')
    expect(wrapper.text()).not.toContain('a.C.')

    await wrapper.get('#catalog-query').setValue('1000 escudos')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(mocks.searchNumistaCatalog).toHaveBeenCalledWith(expect.objectContaining({ category: 'banknote' }))
    expect(wrapper.text()).toContain('45 notas encontradas')

    await wrapper.get('ul li button').trigger('click')
    await flushPromises()
    // The details are a banknote's: its bank, size, printer and watermark, not a mint or weight.
    const text = wrapper.text()
    for (const part of ['Banco de Portugal', '160 × 75 mm', 'Valora', 'Pedro Álvares Cabral', 'Frente']) expect(text).toContain(part)
    expect(text).not.toContain('Casa da moeda')
    // Short facts side by side, the two sides beside each other with what is written on one line.
    const facts = wrapper.get('[data-testid="catalog-type-facts"]').text()
    for (const part of ['Banco de Portugal', '160 × 75 mm', 'Valora']) expect(facts).toContain(part)
    expect(wrapper.get('[data-testid="catalog-type-sides"]').text()).toContain('“REPUBLICA / PORTUGUESA”')
    // What is chosen for the user's note, and the buttons, apart.
    expect(wrapper.get('[data-testid="catalog-type-choices"]').text()).toContain('Adicionar à coleção')
    // Its real photos are the banknote's.
    expect(wrapper.get('[data-testid="real-photos-title"]').text()).toBe('Fotos reais da nota')
    expect(text).toContain('Ficam guardadas na nota')
    expect(text).not.toContain('Fotos reais da moeda')
  })

  it("searches the 0 euro notes among Numista's exonumia, with or without words of its own", async () => {
    setLocale('pt-PT')
    const wrapper = mount(NumistaCatalogBrowser, { props: { category: 'banknote' } })
    expect(wrapper.find('[data-testid="catalog-souvenir-hint"]').exists()).toBe(false)
    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeDefined()

    await wrapper.get('[data-testid="catalog-souvenir"]').setValue(true)
    expect(wrapper.get('[data-testid="catalog-souvenir"]').element.parentElement?.textContent).toContain('Notas de 0 euro (souvenir)')
    expect(wrapper.get('[data-testid="catalog-souvenir-hint"]').text()).toContain('exonumia')
    // Nothing typed: every 0 euro note.
    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeUndefined()
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(mocks.searchNumistaCatalog).toHaveBeenLastCalledWith(expect.objectContaining({ q: '0 euro', category: 'exonumia' }))

    await wrapper.get('#catalog-query').setValue('Torre de Belém')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(mocks.searchNumistaCatalog).toHaveBeenLastCalledWith(expect.objectContaining({ q: '0 euro Torre de Belém', category: 'exonumia' }))
    // "0 euro" typed is not said twice.
    await wrapper.get('#catalog-query').setValue('0 Euro Lisboa')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(mocks.searchNumistaCatalog).toHaveBeenLastCalledWith(expect.objectContaining({ q: '0 Euro Lisboa', category: 'exonumia' }))

    // Without it, banknotes again.
    await wrapper.get('[data-testid="catalog-souvenir"]').setValue(false)
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(mocks.searchNumistaCatalog).toHaveBeenLastCalledWith(expect.objectContaining({ q: '0 Euro Lisboa', category: 'banknote' }))
  })

  it("shows each result's photos with whose they are, and says when there is none", async () => {
    setLocale('pt-PT')
    mocks.searchNumistaCatalog.mockResolvedValue({
      data: { status: 'ok', count: 3, page: 1, types: [
        { id: 1, title: '10 Euros (DC Comics, Superman logo)', issuer: { code: 'france', name: 'França' }, minYear: 2025, maxYear: 2025, obverseThumbnail: 'https://www.monnaiedeparis.fr/media/catalog/product/logo.jpg', photoSource: 'mdp' },
        { id: 2, title: 'Dinheiro - Afonso II', issuer: { code: 'portugal', name: 'Portugal' }, minYear: 1211, maxYear: 1223, obverseThumbnail: 'https://en.numista.com/catalogue/photos/portugal/d-180.jpg', reverseThumbnail: 'https://en.numista.com/catalogue/photos/portugal/r-180.jpg', photoSource: 'numista' },
        { id: 3, title: 'Mealha - Sancho I', issuer: { code: 'portugal', name: 'Portugal' }, minYear: 1185, maxYear: 1211 },
      ] },
    })
    const wrapper = mount(NumistaCatalogBrowser)
    await wrapper.get('#catalog-query').setValue('moeda')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    const card = (id: number) => wrapper.get(`[data-testid="catalog-result-${id}"]`)
    // The mint's photo, credited; one photo fills the middle of its card.
    expect(card(1).findAll('img')).toHaveLength(1)
    expect(card(1).get('[data-testid="catalog-result-photo-source"]').text()).toBe('Foto: Monnaie de Paris')
    // Numista's photos are shown when the browser is given them…
    expect(card(2).findAll('img')).toHaveLength(2)
    expect(card(2).get('[data-testid="catalog-result-photo-source"]').text()).toBe('Foto: Numista')
    // …and when it is refused them, the card says there is no photo, without asking the server.
    for (const img of card(2).findAll('img')) await img.trigger('error')
    await flushPromises()
    expect(mocks.proxyImage).not.toHaveBeenCalled()
    expect(card(2).find('[data-testid="catalog-result-no-photo"]').text()).toBe('Sem foto')
    expect(card(2).find('[data-testid="catalog-result-photo-source"]').exists()).toBe(false)
    expect(card(3).get('[data-testid="catalog-result-no-photo"]').text()).toBe('Sem foto')
  })

  it('marks the types held or wished for already', async () => {
    setLocale('pt-PT')
    mocks.getNumistaTypeHoldings.mockResolvedValue({ data: { types: [{ id: 5, collection: 2, wishlist: 1 }] } })
    mocks.searchNumistaCatalog.mockResolvedValue({
      data: { status: 'ok', count: 2, page: 1, types: [
        { id: 5, title: '50 Escudos', issuer: { code: 'portugal', name: 'Portugal' }, minYear: 1968, maxYear: 1972 },
        { id: 6, title: '25 Escudos', issuer: { code: 'portugal', name: 'Portugal' }, minYear: 1977, maxYear: 1978 },
      ] },
    })
    const wrapper = mount(NumistaCatalogBrowser, { props: { category: 'banknote' } })
    await flushPromises()
    expect(mocks.getNumistaTypeHoldings).toHaveBeenCalledWith('banknote')
    await wrapper.get('#catalog-query').setValue('escudos')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    const held = wrapper.get('[data-testid="catalog-result-5"]')
    expect(held.get('[data-testid="catalog-result-held"]').text()).toBe('Na coleção · 2')
    expect(held.get('[data-testid="catalog-result-wished"]').text()).toBe('Na lista de desejos')
    expect(wrapper.get('[data-testid="catalog-result-6"]').find('[data-testid="catalog-result-held"]').exists()).toBe(false)
  })

  it('offers the 0 euro notes only for banknotes', () => {
    const wrapper = mount(NumistaCatalogBrowser)
    expect(wrapper.find('[data-testid="catalog-souvenir"]').exists()).toBe(false)
  })

  it('keeps the results to what the collection has, in the order chosen, and asks Numista for one year', async () => {
    setLocale('pt-PT')
    mocks.getNumistaTypeHoldings.mockResolvedValue({ data: { types: [{ id: 2, collection: 1, wishlist: 0 }, { id: 3, collection: 0, wishlist: 1, wishlistCoinId: 30 }] } })
    mocks.searchNumistaCatalog.mockResolvedValue({
      data: { status: 'ok', count: 40, page: 1, types: [
        { id: 1, title: '100 Escudos (Madeira)', issuer: { code: 'portugal', name: 'Portugal' }, minYear: 1981, maxYear: 1981 },
        { id: 2, title: '100 Escudos (25 de Abril)', issuer: { code: 'portugal', name: 'Portugal' }, minYear: 1977, maxYear: 1977 },
        { id: 3, title: '100 Escudos (Açores)', issuer: { code: 'portugal', name: 'Portugal' }, minYear: 1980, maxYear: 1980 },
        { id: 4, title: '100 Escudos (Camões)', issuer: { code: 'portugal', name: 'Portugal' }, minYear: 1989, maxYear: 1991 },
      ] },
    })
    const wrapper = mount(NumistaCatalogBrowser)
    await flushPromises()
    await wrapper.get('#catalog-query').setValue('100 escudos')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    const ids = () => wrapper.findAll('[data-testid^="catalog-result-"][data-testid$="0"], article').map((card) => card.attributes('data-testid')).filter(Boolean)

    // Numista's order, then by year either way and by name.
    expect(ids()).toEqual(['catalog-result-1', 'catalog-result-2', 'catalog-result-3', 'catalog-result-4'])
    await wrapper.get('[data-testid="catalog-sort"]').setValue('yearDesc')
    expect(ids()).toEqual(['catalog-result-4', 'catalog-result-1', 'catalog-result-3', 'catalog-result-2'])
    await wrapper.get('[data-testid="catalog-sort"]').setValue('yearAsc')
    expect(ids()).toEqual(['catalog-result-2', 'catalog-result-3', 'catalog-result-1', 'catalog-result-4'])
    expect(localStorage.getItem('catalog:sort')).toBe('yearAsc')

    // Those the collection has, those it has not, those wished for.
    await wrapper.get('[data-testid="catalog-status-held"]').setValue(true)
    expect(ids()).toEqual(['catalog-result-2'])
    expect(wrapper.get('[data-testid="catalog-result-2"]').classes()).toContain('border-gold')
    await wrapper.get('[data-testid="catalog-status-notHeld"]').setValue(true)
    expect(ids()).toEqual(['catalog-result-3', 'catalog-result-1', 'catalog-result-4'])
    await wrapper.get('[data-testid="catalog-status-wished"]').setValue(true)
    expect(ids()).toEqual(['catalog-result-3'])
    expect(wrapper.get('[data-testid="catalog-result-count"]').text()).toBe('40 moedas encontradas · 1 das 4 carregadas correspondem aos filtros')

    // One year, asked of Numista with the words, which stay in their field.
    await setYear(wrapper, '1980')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(mocks.searchNumistaCatalog).toHaveBeenLastCalledWith({ q: '100 escudos', issuer: undefined, year: 1980, page: 1, lang: 'pt' })
    expect((wrapper.get('#catalog-query').element as HTMLInputElement).value).toBe('100 escudos')

    // As a grid, remembered (a list at first).
    expect(wrapper.get('[data-testid="catalog-results"]').classes()).not.toContain('sm:grid-cols-2')
    await wrapper.get('[data-testid="catalog-layout-grid"]').trigger('click')
    expect(wrapper.get('[data-testid="catalog-results"]').classes()).toContain('sm:grid-cols-2')
    expect(localStorage.getItem('catalog:layout')).toBe('grid')

    // Every filter off at once, the words and the year too: the search starts again.
    await wrapper.get('[data-testid="catalog-clear"]').trigger('click')
    expect((wrapper.get('#catalog-query').element as HTMLInputElement).value).toBe('')
    expect((wrapper.get('#catalog-year').element as HTMLInputElement).value).toBe('')
    expect(wrapper.find('[data-testid="catalog-clear"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="catalog-results"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="catalog-intro"]').exists()).toBe(true)
  })

  it('saves a search, runs a saved one again and forgets it', async () => {
    setLocale('pt-PT')
    mocks.listCatalogSavedSearches.mockResolvedValue({ data: { searches: [
      { id: 7, category: 'coin', issuerCode: 'portugal', issuerName: 'Portugal', query: '100 escudos', yearFrom: 1985, yearTo: 1985, createdAt: '2026-11-30T10:00:00Z' },
      // Saved when a search had a range of years: searched without it.
      { id: 6, category: 'coin', issuerCode: 'portugal', issuerName: 'Portugal', query: '1 escudo', yearFrom: 1970, yearTo: 1990, createdAt: '2026-11-29T10:00:00Z' },
    ] } })
    mocks.saveCatalogSearch.mockResolvedValue({ status: 201, data: { id: 8, category: 'coin', query: 'denário', createdAt: '2026-11-30T11:00:00Z' } })
    mocks.deleteCatalogSavedSearch.mockResolvedValue({})
    const wrapper = mount(NumistaCatalogBrowser)
    await flushPromises()
    expect(mocks.listCatalogSavedSearches).toHaveBeenCalledWith('coin')

    const saved = wrapper.get('[data-testid="catalog-saved-7"]')
    expect(saved.text()).toBe('Portugal · 100 escudos · 1985')
    await saved.trigger('click')
    await flushPromises()
    expect(mocks.searchNumistaCatalog).toHaveBeenCalledWith({ q: '100 escudos', issuer: 'portugal', year: 1985, page: 1, lang: 'pt' })
    expect(wrapper.get('[data-testid="catalog-country-chosen"]').text()).toContain('Portugal')
    expect((wrapper.get('#catalog-query').element as HTMLInputElement).value).toBe('100 escudos')
    expect((wrapper.get('#catalog-year').element as HTMLInputElement).value).toBe('1985')

    const ranged = wrapper.get('[data-testid="catalog-saved-6"]')
    expect(ranged.text()).toBe('Portugal · 1 escudo')
    await ranged.trigger('click')
    await flushPromises()
    expect(mocks.searchNumistaCatalog).toHaveBeenLastCalledWith({ q: '1 escudo', issuer: 'portugal', year: undefined, page: 1, lang: 'pt' })

    await wrapper.get('[data-testid="catalog-clear"]').trigger('click')
    await wrapper.get('#catalog-query').setValue('denário')
    await wrapper.get('[data-testid="catalog-save-search"]').trigger('click')
    await flushPromises()
    expect(mocks.saveCatalogSearch).toHaveBeenCalledWith({ category: 'coin', issuerCode: undefined, issuerName: undefined, query: 'denário', yearFrom: undefined, yearTo: undefined, souvenir: undefined })
    expect(wrapper.get('[data-testid="catalog-saved-8"]').text()).toBe('denário')

    await wrapper.get('[data-testid="catalog-saved-remove-7"]').trigger('click')
    await flushPromises()
    expect(mocks.deleteCatalogSavedSearch).toHaveBeenCalledWith(7)
    expect(wrapper.find('[data-testid="catalog-saved-7"]').exists()).toBe(false)
  })

  it('puts a type straight on the wishlist with its details, and takes it off again', async () => {
    setLocale('pt-PT')
    mocks.createCoin.mockResolvedValue({ data: { id: 41 } })
    mocks.deleteCoin.mockResolvedValue({})
    const wrapper = mount(NumistaCatalogBrowser)
    await flushPromises()
    await wrapper.get('#catalog-query').setValue('50 escudos')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    const heart = () => wrapper.get('[data-testid="catalog-result-wishlist-5"]')
    expect(heart().attributes('aria-pressed')).toBe('false')
    expect(heart().attributes('title')).toBe('Guardar na lista de desejos')
    await heart().trigger('click')
    await flushPromises()

    expect(mocks.getNumistaCatalogType).toHaveBeenCalledWith(5, 'pt')
    const payload = mocks.createCoin.mock.lastCall?.[0]
    expect(payload).toMatchObject({
      kind: 'coin', isWishlist: true, quantity: 1, name: '50 Escudos – Portugal', denomination: '50 Escudos',
      country: 'Portugal', dateRange: '1968–1972', weightGrams: 18,
      references: [{ catalog: 'Numista', number: '5', uri: 'https://en.numista.com/catalogue/pieces5.html' }],
    })
    expect(payload.year).toBeUndefined()
    expect(mocks.addOfficialCoinPhotos).toHaveBeenCalledWith(41, ['obverse', 'reverse'])
    expect(heart().attributes('aria-pressed')).toBe('true')
    expect(wrapper.get('[data-testid="catalog-result-5"]').get('[data-testid="catalog-result-wished"]').text()).toBe('Na lista de desejos')

    // Pressed again: the wish just saved is taken off.
    await heart().trigger('click')
    await flushPromises()
    expect(mocks.deleteCoin).toHaveBeenCalledWith(41)
    expect(heart().attributes('aria-pressed')).toBe('false')
  })

  it('leaves the heart alone when a type is on the wishlist more than once', async () => {
    setLocale('pt-PT')
    mocks.getNumistaTypeHoldings.mockResolvedValue({ data: { types: [{ id: 5, collection: 0, wishlist: 2 }] } })
    const wrapper = mount(NumistaCatalogBrowser)
    await flushPromises()
    await wrapper.get('#catalog-query').setValue('50 escudos')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    const heart = wrapper.get('[data-testid="catalog-result-wishlist-5"]')
    expect(heart.attributes('disabled')).toBeDefined()
    expect(heart.attributes('title')).toBe('Está 2 vezes na lista de desejos: retire-as na lista de desejos')
  })

  it('searches again without the words or the country, and starts over with neither', async () => {
    setLocale('pt-PT')
    mocks.searchNumistaIssuers.mockResolvedValue({ data: { status: 'ok', issuers: [{ code: 'portugal', name: 'Portugal' }] } })
    const wrapper = mount(NumistaCatalogBrowser)
    await flushPromises()
    await wrapper.get('#catalog-country').setValue('port')
    await wait(300)
    await wrapper.findAll('[role="option"]')[0]!.trigger('mousedown')
    // Before any search, choosing a country does not search.
    expect(mocks.searchNumistaCatalog).not.toHaveBeenCalled()
    await wrapper.get('#catalog-query').setValue('50 escudos')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(mocks.searchNumistaCatalog).toHaveBeenLastCalledWith({ q: '50 escudos', issuer: 'portugal', year: undefined, page: 1, lang: 'pt' })

    await wrapper.get('#catalog-query').setValue('')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(mocks.searchNumistaCatalog).toHaveBeenLastCalledWith({ q: undefined, issuer: 'portugal', year: undefined, page: 1, lang: 'pt' })

    mocks.searchNumistaCatalog.mockClear()
    await wrapper.get('[data-testid="catalog-country-chosen"] button').trigger('click')
    await flushPromises()
    expect(mocks.searchNumistaCatalog).not.toHaveBeenCalled()
    expect(wrapper.find('[data-testid="catalog-intro"]').exists()).toBe(true)
  })

  it('has no heart for a type the collection has, unless it is on the wishlist too', async () => {
    setLocale('pt-PT')
    mocks.getNumistaTypeHoldings.mockResolvedValue({ data: { types: [{ id: 5, collection: 1, wishlist: 0 }, { id: 6, collection: 1, wishlist: 1, wishlistCoinId: 60 }] } })
    mocks.searchNumistaCatalog.mockResolvedValue({
      data: { status: 'ok', count: 3, page: 1, types: [
        { id: 5, title: '50 Escudos', issuer: { code: 'portugal', name: 'Portugal' }, minYear: 1968, maxYear: 1972 },
        { id: 6, title: '25 Escudos', issuer: { code: 'portugal', name: 'Portugal' }, minYear: 1977, maxYear: 1978 },
        { id: 7, title: '10 Escudos', issuer: { code: 'portugal', name: 'Portugal' }, minYear: 1971, maxYear: 1974 },
      ] },
    })
    const wrapper = mount(NumistaCatalogBrowser)
    await flushPromises()
    await wrapper.get('#catalog-query').setValue('escudos')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(wrapper.find('[data-testid="catalog-result-wishlist-5"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="catalog-result-wishlist-6"]').attributes('title')).toBe('Retirar da lista de desejos')
    expect(wrapper.get('[data-testid="catalog-result-wishlist-7"]').attributes('title')).toBe('Guardar na lista de desejos')
    // The + stays on every one: another year may still be added.
    expect(wrapper.find('[data-testid="catalog-result-add-5"]').exists()).toBe(true)
  })
})


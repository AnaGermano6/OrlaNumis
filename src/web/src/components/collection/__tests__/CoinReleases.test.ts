import { flushPromises, mount, RouterLinkStub, type VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import CoinReleases from '../CoinReleases.vue'
import { setLocale } from '@/i18n'
import type { CoinRelease } from '@/api/client'
import { releaseAddRoute } from '@/utils/releasePrefill'

const mocks = vi.hoisted(() => ({ getCoinReleases: vi.fn(), saveToWishlist: vi.fn(), removeFromWishlist: vi.fn(), showToast: vi.fn(), mobile: false }))
vi.mock('@/composables/useLayout', async () => {
  const { ref } = await import('vue')
  return { useLayout: () => ({ isMobile: ref(mocks.mobile) }) }
})
vi.mock('@/api/client', () => ({ getCoinReleases: mocks.getCoinReleases }))
vi.mock('@/composables/useReleaseWishlist', () => ({ useReleaseWishlist: () => ({ saveToWishlist: mocks.saveToWishlist, removeFromWishlist: mocks.removeFromWishlist }) }))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast: mocks.showToast }) }))

// Text with the non-breaking spaces of formatted numbers as plain spaces.
function text(element: { text: () => string }): string {
  return element.text().replace(/\s/g, ' ')
}

// The row's country menu (its list is in the page's body): what it shows,
// its options, and choosing the one whose name starts with a text.
const countryMenu = (wrapper: VueWrapper) => wrapper.get('[data-testid="releases-country"]')
const countryOptions = () => [...document.querySelectorAll<HTMLElement>('[data-testid="country-select-option"]')]
async function countryLabels(wrapper: VueWrapper): Promise<string[]> {
  await countryMenu(wrapper).trigger('click')
  const labels = countryOptions().map((option) => (option.textContent ?? '').replace(/\s+/g, ' ').trim())
  await countryMenu(wrapper).trigger('keydown', { key: 'Escape' })
  return labels
}
async function chooseCountry(wrapper: VueWrapper, name: string) {
  await countryMenu(wrapper).trigger('click')
  countryOptions().find((option) => option.textContent?.includes(name))!.click()
  await flushPromises()
}

function release(fields: Partial<CoinRelease>): CoinRelease {
  return { source: 'ecb', kind: 'commemorative', country: 'PT', title: 'Feature', faceValue: 2, imageUrl: 'https://www.ecb.europa.eu/x.jpg', pageUrl: 'https://www.ecb.europa.eu/p', from: '2025-06', to: '2025-06', upcoming: false, owned: false, ...fields }
}

const GROUPS = [
  { source: 'ecb', year: 2025, releases: [
    release({ title: 'Lithuanian Minor', metals: ['base'], country: 'LT', from: '2025-10', to: '2025-12', upcoming: true, imageUrl: 'https://www.ecb.europa.eu/lt.jpg', volume: 500000 }),
    release({ title: 'World scouting', metals: ['base'], country: 'PT', owned: true, imageUrl: 'https://www.ecb.europa.eu/pt.jpg' }),
    release({ title: '35 years of the Erasmus programme', metals: ['base'], country: '', from: '2025-01', to: '2025-12', imageUrl: 'https://www.ecb.europa.eu/eu.jpg' }),
  ] },
  { source: 'mints', year: 2026, releases: [
    release({ source: 'mdp', country: 'FR', title: 'Year of the goat', faceValue: 10, faceValues: [10, 200], metals: ['silver', 'gold'], from: '2027-01', to: '2027-12', upcoming: true, imageUrl: 'https://mdp/goat.jpg' }),
    release({ source: 'incm', title: 'Rotary', faceValue: 2, metals: ['base'], variants: ['BNC', 'Proof'], from: '2026-07', to: '2026-07', imageUrl: 'https://cdn.shopify.com/r.jpg', pageUrl: 'https://loja.incm.pt/products/rotary' }),
    release({ source: 'incm', title: 'FIFA World Cup', faceValue: 7.5, from: '2026-05', to: '2026-05', imageUrl: 'https://cdn.shopify.com/f.jpg' }),
    release({ source: 'mdp', country: 'FR', title: 'Notre-Dame', faceValue: 500, metals: ['gold'], from: '2026-04', to: '2026-04', imageUrl: 'https://mdp/nd.jpg' }),
    release({ source: 'incm', title: 'Caixa Geral de Depósitos', faceValue: 7.5, metals: ['silver'], specialFinish: true, variants: ['Prata Proof', 'Prata FDC'], from: '2026-03', to: '2026-03', imageUrl: 'https://cdn.shopify.com/cgd.jpg' }),
  ] },
]

describe('CoinReleases', () => {
  afterEach(() => { document.body.innerHTML = '' })

  beforeEach(() => {
    setLocale('pt-PT')
    mocks.getCoinReleases.mockReset()
    mocks.getCoinReleases.mockResolvedValue({ data: { groups: GROUPS } })
    mocks.mobile = false
  })

  it("shows the ECB's latest list, what is to come and what the collection has", async () => {
    const wrapper = mount(CoinReleases, { global: { stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()

    expect(wrapper.get('[data-testid="releases-tab-ecb"]').text()).toBe('Moedas de 2 €')
    const cards = wrapper.findAll('[data-testid="release"]')
    expect(cards).toHaveLength(3)
    expect(text(cards[0]!)).toContain('Lituânia · 2 €')
    // Each country with its flag; a joint issue with the euro area's.
    expect(cards.map((card) => card.get('[data-testid="release-flag"]').text())).toEqual(['🇱🇹', '🇵🇹', '🇪🇺'])
    expect(text(cards[0]!)).toContain('outubro')
    expect(text(cards[0]!)).toContain('dezembro de 2025')
    expect(text(cards[0]!)).toContain('Tiragem: 500 000')
    expect(cards[0]!.find('[data-testid="release-upcoming"]').exists()).toBe(true)
    expect(text(cards[1]!)).toContain('junho de 2025')
    expect(cards[1]!.find('[data-testid="release-owned"]').text()).toBe('Na coleção')
    // A joint issue of the whole year.
    expect(text(cards[2]!)).toContain('Área do euro')
    expect(text(cards[2]!)).toContain('2025')
    // The list is last year's while the ECB has not published this year's: the ⓘ says so.
    const info = wrapper.get('[data-testid="releases-info"]')
    expect(info.attributes('title')).toContain('2025')
    expect(wrapper.find('[data-testid="releases-note"]').exists()).toBe(false)
    await info.trigger('click')
    expect(info.attributes('aria-expanded')).toBe('true')
    expect(wrapper.get('[data-testid="releases-note"]').text()).toContain('2025')
    expect(cards[0]!.get('a').attributes()).toMatchObject({ href: 'https://www.ecb.europa.eu/p', target: '_blank', rel: 'noopener noreferrer' })
  })

  it('offers to add each coin to the collection, and to save it to the wishlist at once', async () => {
    const wrapper = mount(CoinReleases, { global: { stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()

    const cards = wrapper.findAll('[data-testid="release"]')
    // Still to come: the wishlist only, with its words.
    expect(cards[0]!.find('[data-testid="release-add"]').exists()).toBe(false)
    expect(cards[0]!.get('[data-testid="release-wishlist"]').text()).toBe('Lista de desejos')
    expect(cards[0]!.get('[data-testid="release-wishlist"]').attributes('aria-label')).toBe('Guardar na lista de desejos')
    // Had: marked, with neither button.
    expect(cards[1]!.get('[data-testid="release-owned"]').text()).toBe('Na coleção')
    expect(cards[1]!.find('[data-testid="release-add"]').exists()).toBe(false)
    expect(cards[1]!.find('[data-testid="release-wishlist"]').exists()).toBe(false)
    // Neither: both, the wishlist as a heart.
    expect(cards[2]!.get('[data-testid="release-add"]').attributes('aria-label')).toBe('Adicionar à coleção')
    expect(cards[2]!.getComponent(RouterLinkStub).props('to')).toEqual(releaseAddRoute(GROUPS[0]!.releases[2]! as CoinRelease))
    const heart = cards[2]!.get('[data-testid="release-wishlist"]')
    expect(heart.text()).toBe('')
    expect(heart.attributes('aria-label')).toBe('Guardar na lista de desejos')
  })

  it('saves a coin to the wishlist and marks it, or says it could not', async () => {
    mocks.saveToWishlist.mockResolvedValueOnce({ result: 'saved', coinId: 31 }).mockRejectedValueOnce(new Error('offline'))
    const wrapper = mount(CoinReleases, { global: { stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()

    const card = () => wrapper.findAll('[data-testid="release"]')[2]!
    await card().get('[data-testid="release-wishlist"]').trigger('click')
    await flushPromises()
    expect(mocks.saveToWishlist).toHaveBeenCalledWith(GROUPS[0]!.releases[2])
    expect(mocks.showToast).toHaveBeenCalledWith('Guardada na lista de desejos: 35 years of the Erasmus programme', 'success')
    expect(card().get('[data-testid="release-on-wishlist"]').text()).toBe('Na lista de desejos')
    // A second press takes it off again.
    expect(card().get('[data-testid="release-wishlist"]').attributes()).toMatchObject({ 'aria-pressed': 'true', 'aria-label': 'Retirar da lista de desejos' })
    expect(card().get('[data-testid="release-wishlist"]').attributes('disabled')).toBeUndefined()

    await wrapper.findAll('[data-testid="release"]')[0]!.get('[data-testid="release-wishlist"]').trigger('click')
    await flushPromises()
    expect(mocks.showToast).toHaveBeenLastCalledWith('Não foi possível guardar na lista de desejos. Tente novamente.', 'error')
    expect(wrapper.findAll('[data-testid="release"]')[0]!.find('[data-testid="release-on-wishlist"]').exists()).toBe(false)
  })

  it('takes a coin off the wishlist with a second press, or says it could not', async () => {
    const onWishlist = { ...GROUPS[0]!.releases[2]!, wishlist: true, wishlistCoinId: 44 }
    mocks.getCoinReleases.mockResolvedValue({ data: { groups: [{ ...GROUPS[0]!, releases: [onWishlist] }] } })
    mocks.saveToWishlist.mockClear()
    mocks.removeFromWishlist.mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce(undefined)
    const wrapper = mount(CoinReleases, { global: { stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()

    const heart = () => wrapper.get('[data-testid="release-wishlist"]')
    expect(wrapper.get('[data-testid="release-on-wishlist"]').text()).toBe('Na lista de desejos')
    expect(heart().attributes('aria-label')).toBe('Retirar da lista de desejos')

    await heart().trigger('click')
    await flushPromises()
    expect(mocks.removeFromWishlist).toHaveBeenCalledWith(44)
    expect(mocks.showToast).toHaveBeenLastCalledWith('Não foi possível retirar da lista de desejos. Tente novamente.', 'error')
    expect(wrapper.find('[data-testid="release-on-wishlist"]').exists()).toBe(true)

    await heart().trigger('click')
    await flushPromises()
    expect(mocks.showToast).toHaveBeenLastCalledWith('Retirada da lista de desejos: 35 years of the Erasmus programme', 'success')
    expect(wrapper.find('[data-testid="release-on-wishlist"]').exists()).toBe(false)
    expect(heart().attributes()).toMatchObject({ 'aria-pressed': 'false', 'aria-label': 'Guardar na lista de desejos' })
    expect(mocks.saveToWishlist).not.toHaveBeenCalled()
  })

  it('still takes a coin the collection has off the wishlist', async () => {
    const both = { ...GROUPS[0]!.releases[2]!, owned: true, wishlist: true, wishlistCoinId: 45 }
    mocks.getCoinReleases.mockResolvedValue({ data: { groups: [{ ...GROUPS[0]!, releases: [both] }] } })
    mocks.removeFromWishlist.mockResolvedValueOnce(undefined)
    const wrapper = mount(CoinReleases, { global: { stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()

    expect(wrapper.find('[data-testid="release-add"]').exists()).toBe(false)
    const heart = wrapper.get('[data-testid="release-wishlist"]')
    expect(heart.attributes('aria-label')).toBe('Retirar da lista de desejos')
    await heart.trigger('click')
    await flushPromises()
    expect(mocks.removeFromWishlist).toHaveBeenCalledWith(45)
    // Off the wishlist, a coin the collection has offers nothing more.
    expect(wrapper.find('[data-testid="release-wishlist"]').exists()).toBe(false)
  })

  it('shows the commemoratives of the countries outside the euro in a tab of their own, each in its currency', async () => {
    mocks.getCoinReleases.mockResolvedValue({ data: { groups: [...GROUPS, { source: 'others', year: 2026, releases: [
      release({ source: 'numista', country: 'US', title: 'Semiquincentennial', faceValue: 0.25, currency: 'USD', imageUrl: 'https://en.numista.com/catalogue/photos/etats-unis/701-180.jpg', pageUrl: 'https://en.numista.com/catalogue/pieces701.html', from: '2026-01', to: '2026-12' }),
      release({ source: 'numista', country: 'GB', title: 'Brexit', faceValue: 0.5, currency: 'GBP', imageUrl: 'https://en.numista.com/catalogue/photos/royaume-uni/501-180.jpg', pageUrl: 'https://en.numista.com/catalogue/pieces501.html', from: '2025-01', to: '2025-12', owned: true }),
    ] }] } })
    const wrapper = mount(CoinReleases, { global: { stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()

    const tab = wrapper.get('[data-testid="releases-tab-others"]')
    expect(tab.text()).toBe('Fora do euro')
    await tab.trigger('click')
    const cards = wrapper.findAll('[data-testid="release"]')
    expect(cards.map((card) => card.find('.line-clamp-3').text())).toEqual(['Semiquincentennial', 'Brexit'])
    expect(text(cards[0]!)).toContain('Estados Unidos · 25 cêntimos')
    expect(text(cards[1]!)).toContain('Reino Unido · 50 pence')
    expect(cards[1]!.find('[data-testid="release-owned"]').exists()).toBe(true)
    // Numista's thumbnails; one the browser cannot show leaves the coin's icon.
    expect(cards[0]!.get('[data-testid="release-image"]').attributes('src')).toBe('https://en.numista.com/catalogue/photos/etats-unis/701-180.jpg')
    await cards[1]!.get('[data-testid="release-image"]').trigger('error')
    expect(cards[1]!.find('[data-testid="release-image"]').exists()).toBe(false)
    expect(cards[1]!.find('[data-testid="release-no-image"]').exists()).toBe(true)
    expect(cards[0]!.find('[data-testid="release-image"]').exists()).toBe(true)
    // Where they come from, under the ⓘ; filtered by country as the others.
    expect(wrapper.get('[data-testid="releases-info"]').attributes('title')).toContain('dos países fora do euro (Reino Unido, Suíça, Estados Unidos, Canadá')
    expect(await countryLabels(wrapper)).toEqual(['Todos os países (2)', '🇺🇸Estados Unidos (1)', '🇬🇧Reino Unido (1)'])
    await chooseCountry(wrapper, 'Reino Unido')
    expect(wrapper.findAll('[data-testid="release"]').map((card) => card.find('.line-clamp-3').text())).toEqual(['Brexit'])
  })

  it("filters what is to come and what is missing, and shows the mints' list", async () => {
    const wrapper = mount(CoinReleases, { global: { stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()

    // The filters in a row of their own under the lists, the status as buttons.
    expect(wrapper.get('[data-testid="releases-filter-row"] [data-testid="releases-status"]').text()).toBe('Estado:TodasEm breveAinda não tenho')
    const status = (option: string) => wrapper.get(`[data-testid="releases-status-${option}"]`)
    expect(status('all').attributes('aria-pressed')).toBe('true')
    await status('upcoming').trigger('click')
    expect(status('upcoming').attributes('aria-pressed')).toBe('true')
    expect(wrapper.findAll('[data-testid="release"]').map((card) => card.find('.line-clamp-3').text())).toEqual(['Lithuanian Minor'])
    await status('missing').trigger('click')
    expect(wrapper.findAll('[data-testid="release"]')).toHaveLength(2)

    await status('all').trigger('click')
    await wrapper.get('[data-testid="releases-tab-mints"]').trigger('click')
    expect(wrapper.get('[data-testid="releases-tab-mints"]').attributes('aria-selected')).toBe('true')
    expect(wrapper.get('[data-testid="releases-tab-mints"]').text()).toBe('Moedas de coleção')
    const cards = wrapper.findAll('[data-testid="release"]')
    expect(cards).toHaveLength(5)
    // A coin dated by its year alone.
    // One design in several face values.
    expect(text(cards[0]!)).toContain('França · 10 € · 200 € · Prata · Ouro')
    expect(text(cards[0]!)).toContain('2027')
    expect(text(cards[1]!)).toContain('Rotary')
    expect(text(cards[1]!)).toContain('BNC · Proof')
    expect(text(cards[1]!)).toContain('julho de 2026')
    expect(text(cards[2]!)).toContain('7,50 €')
    // A base metal goes without saying.
    expect(text(cards[1]!)).toContain('Portugal · 2 €Rotary')
    expect(wrapper.get('[data-testid="releases-info"]').attributes('title')).toContain('Portugal, França e Áustria')
  })

  it('filters each list by country, and starts again with every country on another list', async () => {
    const wrapper = mount(CoinReleases, { global: { stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()

    // The ECB list's countries by name, the joint issue as the euro area.
    expect(await countryLabels(wrapper)).toEqual(['Todos os países (3)', '🇪🇺Área do euro (1)', '🇱🇹Lituânia (1)', '🇵🇹Portugal (1)'])
    await chooseCountry(wrapper, 'Portugal')
    expect(wrapper.findAll('[data-testid="release"]').map((card) => card.find('.line-clamp-3').text())).toEqual(['World scouting'])
    await chooseCountry(wrapper, 'Área do euro')
    expect(wrapper.findAll('[data-testid="release"]').map((card) => card.find('.line-clamp-3').text())).toEqual(['35 years of the Erasmus programme'])

    await wrapper.get('[data-testid="releases-tab-mints"]').trigger('click')
    expect(text(countryMenu(wrapper))).toBe('Todos os países (5)')
    expect(await countryLabels(wrapper)).toEqual(['Todos os países (5)', '🇫🇷França (2)', '🇵🇹Portugal (3)'])
    // A typed letter finds a country, though its flag comes first.
    await countryMenu(wrapper).trigger('click')
    await countryMenu(wrapper).trigger('keydown', { key: 'f' })
    await countryMenu(wrapper).trigger('keydown', { key: 'Enter' })
    await flushPromises()
    expect(wrapper.findAll('[data-testid="release"]').map((card) => card.find('.line-clamp-3').text())).toEqual(['Year of the goat', 'Notre-Dame'])
    await chooseCountry(wrapper, 'Portugal')
    expect(wrapper.findAll('[data-testid="release"]')).toHaveLength(3)
  })

  it('filters the collector coins by metal, and leaves out the special editions', async () => {
    const wrapper = mount(CoinReleases, { global: { stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()
    const titles = () => wrapper.findAll('[data-testid="release"]').map((card) => card.find('.line-clamp-3').text())

    // The metal filter is there when the list has more than one: the €2
    // coins, all of a base metal, have none, as it would choose nothing.
    expect(wrapper.find('[data-testid="releases-metal"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="releases-editions"]').exists()).toBe(false)

    await wrapper.get('[data-testid="releases-tab-mints"]').trigger('click')
    const metal = () => wrapper.get('[data-testid="releases-metal"]')
    expect(metal().findAll('option').map((option) => text(option))).toEqual(['Metal: Todos', 'Metal: Ouro', 'Metal: Prata', 'Metal: Metal comum'])
    await metal().setValue('gold')
    expect(titles()).toEqual(['Year of the goat', 'Notre-Dame'])
    await metal().setValue('silver')
    expect(titles()).toEqual(['Year of the goat', 'Caixa Geral de Depósitos'])
    await metal().setValue('')
    expect(titles()).toHaveLength(5)

    // Without special editions: the gold coin and the proof and FDC ones go;
    // the design also struck in silver stays, and so does a coin whose metal
    // the mint does not say.
    await metal().setValue('gold')
    const editions = wrapper.get('[data-testid="releases-editions"]')
    expect(text(editions)).toBe('Sem edições especiais')
    expect(editions.attributes('aria-pressed')).toBe('false')
    expect(editions.attributes('title')).toBe('Esconde as moedas de ouro e as de acabamento proof ou FDC.')
    await editions.trigger('click')
    expect(editions.attributes('aria-pressed')).toBe('true')
    expect((metal().element as HTMLSelectElement).value).toBe('')
    expect(titles()).toEqual(['Year of the goat', 'Rotary', 'FIFA World Cup'])
  })

  it('turns the country, the status, the metal and the editions off at once, offered while one is on', async () => {
    const wrapper = mount(CoinReleases, { global: { stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()
    await wrapper.get('[data-testid="releases-tab-mints"]').trigger('click')
    const count = () => wrapper.findAll('[data-testid="release"]').length
    const all = count()
    expect(wrapper.find('[data-testid="clear-filters"]').exists()).toBe(false)

    await wrapper.get('[data-testid="releases-status-missing"]').trigger('click')
    await wrapper.get('[data-testid="releases-metal"]').setValue('silver')
    expect(count()).toBeLessThan(all)

    await wrapper.get('[data-testid="clear-filters"]').trigger('click')
    expect(count()).toBe(all)
    expect(wrapper.get('[data-testid="releases-status-all"]').attributes('aria-pressed')).toBe('true')
    expect((wrapper.get('[data-testid="releases-metal"]').element as HTMLSelectElement).value).toBe('')
    expect(wrapper.find('[data-testid="clear-filters"]').exists()).toBe(false)
  })

  it('on a phone, keeps the filters behind a floating button, in a sheet, as the coin gallery', async () => {
    mocks.mobile = true
    // The sheet (BaseModal) renders in place, where the wrapper finds it.
    const wrapper = mount(CoinReleases, { global: { stubs: { RouterLink: RouterLinkStub, teleport: true } } })
    await flushPromises()
    const titles = () => wrapper.findAll('[data-testid="release"]').map((card) => card.find('.line-clamp-3').text())

    // Only the lists and the ⓘ on top; the floating button opens the filters.
    expect(wrapper.find('[data-testid="releases-status"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="releases-tab-ecb"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="releases-info"]').exists()).toBe(true)
    const button = wrapper.get('[data-testid="gallery-fabs"] [data-testid="gallery-filters-button"]')
    expect(button.attributes('aria-label')).toBe('Filtros')

    await button.trigger('click')
    const sheet = () => wrapper.get('[data-testid="gallery-filters"]')
    expect(sheet().get('h2').text()).toBe('Filtros')
    // Each with its name above it, its choices plain; no metal for the €2
    // coins, all of a base metal.
    expect(sheet().findAll('.section-label').map((label) => label.text())).toEqual(['País', 'Estado'])
    expect(sheet().get('[data-testid="releases-status"]').findAll('option').map((option) => text(option))).toEqual(['Todas', 'Em breve', 'Ainda não tenho'])
    expect(sheet().get('[data-testid="gallery-filters-done"]').text()).toBe('Ver 3 moedas')

    await sheet().get('[data-testid="releases-status"]').setValue('missing')
    expect(titles()).toHaveLength(2)
    expect(sheet().get('[data-testid="gallery-filters-done"]').text()).toBe('Ver 2 moedas')
    await sheet().get('[data-testid="gallery-filters-done"]').trigger('click')
    expect(wrapper.find('[data-testid="gallery-filters"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="gallery-filters-count"]').text()).toBe('1')
    expect(wrapper.get('[data-testid="gallery-filters-button"]').attributes('aria-label')).toBe('Filtros · 1 filtro ativo')

    // All off from the sheet.
    await wrapper.get('[data-testid="gallery-filters-button"]').trigger('click')
    await sheet().get('[data-testid="gallery-filters-clear"]').trigger('click')
    expect(titles()).toHaveLength(3)
    expect(wrapper.find('[data-testid="gallery-filters-count"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it("shows the ECB's feature in Portuguese when it gives one, in English otherwise", async () => {
    mocks.getCoinReleases.mockResolvedValue({ data: { groups: [{ source: 'ecb', year: 2026, releases: [
      release({ country: 'FR', title: '400 years of the French Navy', titlePt: '400 anos da Marinha Francesa', imageUrl: 'https://www.ecb.europa.eu/fr.jpg' }),
      release({ country: 'MT', title: 'Il-kelb tal-fenek', imageUrl: 'https://www.ecb.europa.eu/mt.jpg' }),
    ] }] } })
    const titles = (wrapper: ReturnType<typeof mount>) => wrapper.findAll('[data-testid="release"]').map((card) => card.find('.line-clamp-3').text())
    const portuguese = mount(CoinReleases, { global: { stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()
    expect(titles(portuguese)).toEqual(['400 anos da Marinha Francesa', 'Il-kelb tal-fenek'])
    portuguese.unmount()

    setLocale('en')
    const english = mount(CoinReleases, { global: { stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()
    expect(titles(english)).toEqual(['400 years of the French Navy', 'Il-kelb tal-fenek'])
    english.unmount()
  })

  it("shows a country's coins of one series as one card, that opens to show them", async () => {
    mocks.getCoinReleases.mockResolvedValue({ data: { groups: [{ source: 'mints', year: 2026, releases: [
      release({ source: 'mdp', country: 'FR', title: 'Astrological Signs - Pisces', faceValue: 5, from: '2027-01', to: '2027-12', upcoming: true, imageUrl: 'https://mdp/pisces.jpg' }),
      release({ source: 'mdp', country: 'FR', title: 'Astrological Signs - Aries', faceValue: 5, from: '2026-12', to: '2026-12', owned: true, imageUrl: 'https://mdp/aries.jpg' }),
      release({ source: 'incm', country: 'PT', title: 'Berlinde - Jogos de Infância', faceValue: 5, from: '2026-12', to: '2026-12', imageUrl: 'https://incm/berlinde.jpg' }),
      release({ source: 'mdp', country: 'FR', title: 'Astrological signs - Aquarius', faceValue: 250, from: '2026-12', to: '2026-12', imageUrl: 'https://mdp/aquarius.jpg' }),
      // Another country's coin of a series of the same name is not of this one.
      release({ source: 'moe', country: 'AT', title: 'Astrological Signs - Leo', faceValue: 20, from: '2026-11', to: '2026-11', imageUrl: 'https://moe/leo.jpg' }),
    ] }] } })
    const wrapper = mount(CoinReleases, { global: { stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()
    const coins = () => wrapper.findAll('[data-testid="release"]').map((card) => card.find('.line-clamp-3').text())

    // The series where its latest coin comes, the others in their places.
    const series = wrapper.get('[data-testid="release-series"]')
    expect(text(series)).toContain('França · 5 € · 250 €')
    expect(text(series)).toContain('Astrological Signs')
    expect(series.get('[data-testid="release-series-count"]').text()).toBe('3 moedas')
    expect(series.get('[data-testid="release-series-owned"]').text()).toBe('1 na coleção')
    expect(series.get('[data-testid="release-series-image"]').attributes('src')).toBe('https://mdp/pisces.jpg')
    expect(coins()).toEqual(['Berlinde - Jogos de Infância', 'Astrological Signs - Leo'])
    const list = wrapper.get('[data-testid="coin-releases"] ul')
    expect(list.element.children[0]!.getAttribute('data-testid')).toBe('release-series')

    await series.get('[data-testid="release-series-open"]').trigger('click')
    expect(wrapper.find('[data-testid="release-series"]').exists()).toBe(false)
    const open = wrapper.get('[data-testid="release-series-coins"]')
    expect(text(open.get('h3'))).toContain('Astrological Signs · 3 moedas')
    expect(open.findAll('[data-testid="release"]').map((card) => card.find('.line-clamp-3').text())).toEqual(['Astrological Signs - Pisces', 'Astrological Signs - Aries', 'Astrological signs - Aquarius'])

    await open.get('[data-testid="release-series-close"]').trigger('click')
    expect(wrapper.find('[data-testid="release-series-coins"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="release-series"]').exists()).toBe(true)
  })

  it("shows the picture of a series' next coin when its latest's does not load", async () => {
    mocks.getCoinReleases.mockResolvedValue({ data: { groups: [{ source: 'mints', year: 2026, releases: [
      release({ source: 'numista', country: 'SI', title: 'Srečko Kosovel', faceValue: 100, from: '2026-06', imageUrl: 'https://en.numista.com/100.jpg' }),
      release({ source: 'numista', country: 'SI', title: 'Srečko Kosovel', faceValue: 30, from: '2026-06', imageUrl: 'https://en.numista.com/30.jpg' }),
      release({ source: 'numista', country: 'SI', title: 'Srečko Kosovel', faceValue: 3, from: '2026-06', imageUrl: 'https://www.bsi.si/img/kosovel.png' }),
    ] }] } })
    const wrapper = mount(CoinReleases, { global: { stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()
    const image = () => wrapper.find('[data-testid="release-series-image"]')
    expect(image().attributes('src')).toBe('https://en.numista.com/100.jpg')
    await image().trigger('error')
    expect(image().attributes('src')).toBe('https://en.numista.com/30.jpg')
    await image().trigger('error')
    expect(image().attributes('src')).toBe('https://www.bsi.si/img/kosovel.png')
    await image().trigger('error')
    expect(image().exists()).toBe(false)
    wrapper.unmount()
  })

  it('shows 30 cards at first, and more on asking', async () => {
    mocks.getCoinReleases.mockResolvedValue({ data: { groups: [{ source: 'ecb', year: 2026, releases: Array.from({ length: 36 }, (_, i) =>
      release({ title: `Coin ${i}`, country: i % 2 ? 'PT' : 'FR', imageUrl: `https://www.ecb.europa.eu/${i}.jpg` })) }] } })
    const wrapper = mount(CoinReleases, { global: { stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()
    expect(wrapper.findAll('[data-testid="release"]')).toHaveLength(30)
    const more = wrapper.get('[data-testid="releases-more"]')
    expect(more.text()).toBe('Mostrar mais (6)')
    await more.trigger('click')
    expect(wrapper.findAll('[data-testid="release"]')).toHaveLength(36)
    expect(wrapper.find('[data-testid="releases-more"]').exists()).toBe(false)
  })

  it('says so when the lists cannot be loaded', async () => {
    mocks.getCoinReleases.mockRejectedValue(new Error('offline'))
    const wrapper = mount(CoinReleases, { global: { stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toBe('Não foi possível carregar os lançamentos.')
  })
})

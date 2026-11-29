import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import SetAlbum from '@/components/sets/SetAlbum.vue'
import { setLocale } from '@/i18n'
import type { AlbumSlot } from '@/utils/setAlbum'

const wishlist = vi.hoisted(() => ({
  saveToWishlist: vi.fn(),
  saveTypeToWishlist: vi.fn(),
  saveExtinctToWishlist: vi.fn(),
  removeFromWishlist: vi.fn(),
  showToast: vi.fn(),
}))
vi.mock('@/composables/useReleaseWishlist', () => ({ useReleaseWishlist: () => wishlist }))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast: wishlist.showToast }) }))

const stubs = {
  RouterLink: { props: ['to'], template: '<a data-router-link :href="`/coin/${to.params.id}`"><slot /></a>' },
  AuthenticatedImage: { props: ['mediaPath'], template: '<img :data-media="mediaPath" />' },
}

const SLOTS: AlbumSlot[] = [
  { key: 'a', title: 'Rotary', detail: '2 €', year: 2026, country: 'Portugal', owned: false, imageUrl: 'https://ecb/rotary.jpg', pageUrl: 'https://ecb/rotary' },
  { key: 'b', title: 'Gago Coutinho', year: 2022, country: 'Portugal', owned: true, coinId: 5, coinImage: 'coins/gago.jpg' },
  { key: 'c', title: 'Erasmus', year: 2022, country: 'Áustria', owned: true, coinId: 6 },
  { key: 'd', title: 'Ainda sem nada', owned: false },
]

function titles(wrapper: ReturnType<typeof mount>): string[] {
  return wrapper.findAll('[data-testid="album-title"]').map((node) => node.text())
}

describe('SetAlbum', () => {
  beforeEach(() => {
    setLocale('pt-PT')
  })

  it("shows how far the set is, the collection's coins with their photo and the missing ones dashed", () => {
    const wrapper = mount(SetAlbum, { props: { slots: SLOTS }, global: { stubs } })

    expect(wrapper.get('[data-testid="album-progress"]').text().replace(/\s+/g, ' ')).toBe('2 / 4 moedas')
    expect(wrapper.get('[data-testid="album-percent"]').text()).toBe('50%')
    expect(wrapper.get('[role="progressbar"]').attributes('aria-valuenow')).toBe('50')
    const slots = wrapper.findAll('[data-testid="album-slot"]')
    expect(slots.map((slot) => slot.attributes('data-owned'))).toEqual(['false', 'true', 'true', 'false'])
    expect(slots[0]!.classes()).toContain('border-dashed')
    expect(slots[0]!.get('[data-testid="album-missing"]').text()).toBe('Em falta')
    // The coin to find links to its source, its picture faded.
    expect(slots[0]!.get('a').attributes('href')).toBe('https://ecb/rotary')
    expect(slots[0]!.get('img').classes()).toContain('grayscale')
    // The collection's coin opens its page, with its own photo.
    expect(slots[1]!.get('[data-testid="album-owned"]').text()).toBe('Na coleção')
    expect(slots[1]!.get('a').attributes('href')).toBe('/coin/5')
    expect(slots[1]!.get('img').attributes('data-media')).toBe('coins/gago.jpg')
    expect(slots[3]!.find('[data-testid="album-no-image"]').exists()).toBe(true)
  })

  it('filters what the set has or lacks', async () => {
    const wrapper = mount(SetAlbum, { props: { slots: SLOTS }, global: { stubs } })

    expect(wrapper.findAll('[data-testid^="album-show-"]').map((node) => node.text().replace(/\s+/g, ' '))).toEqual(['Todas · 4', 'Na coleção · 2', 'Em falta · 2'])
    await wrapper.get('[data-testid="album-show-missing"]').trigger('click')
    expect(titles(wrapper)).toEqual(['Rotary', 'Ainda sem nada'])
    await wrapper.get('[data-testid="album-show-owned"]').trigger('click')
    expect(titles(wrapper)).toEqual(['Gago Coutinho', 'Erasmus'])
  })

  it('groups by year, newest first, or by country, with the places without one last', async () => {
    const wrapper = mount(SetAlbum, { props: { slots: SLOTS, defaultGroup: 'year' }, global: { stubs } })

    const sections = () => wrapper.findAll('[data-testid="album-section"]').map((node) => node.text().replace(/\s+/g, ' '))
    expect(sections()).toEqual(['2026 · 0 de 1', '2022 · 2 de 2', 'Sem informação · 0 de 1'])
    await wrapper.get('[data-testid="album-group-country"]').trigger('click')
    expect(sections()).toEqual(['🇦🇹Áustria · 1 de 1', '🇵🇹Portugal · 1 de 2', 'Sem informação · 0 de 1'])
    await wrapper.get('[data-testid="album-group-none"]').trigger('click')
    expect(sections()).toEqual([])
    expect(titles(wrapper)).toEqual(['Rotary', 'Gago Coutinho', 'Erasmus', 'Ainda sem nada'])
  })

  it('offers no filters where there is nothing to tell apart', () => {
    const complete = SLOTS.filter((slot) => slot.owned).map((slot) => ({ ...slot, year: 2022, country: 'Portugal' }))
    const wrapper = mount(SetAlbum, { props: { slots: complete, defaultGroup: 'year' }, global: { stubs } })

    expect(wrapper.find('[data-testid^="album-show-"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid^="album-group-"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="album-section"]').exists()).toBe(false)
    expect(wrapper.get('[role="progressbar"]').attributes('aria-valuenow')).toBe('100')
  })

  it('hands the places of a set the page acts on to the page', async () => {
    const wrapper = mount(SetAlbum, { props: { slots: SLOTS, selectable: true }, global: { stubs } })

    expect(wrapper.find('a').exists()).toBe(false)
    await wrapper.findAll('[data-testid="album-slot"] button')[1]!.trigger('click')
    expect(wrapper.emitted('select')).toEqual([[SLOTS[1]]])
  })

  it("saves a checklist's coin not had to the wishlist with its heart, or takes it off", async () => {
    vi.clearAllMocks()
    const rotary = { source: 'ecb', kind: 'commemorative', country: 'PT', title: 'Rotary', faceValue: 2, imageUrl: '', pageUrl: '', from: '2026-07', to: '2026-12', upcoming: false, owned: false } as const
    const type = { key: 'type:501', title: '50 Centavos', owned: false }
    const slots: AlbumSlot[] = [
      { ...SLOTS[0]!, wish: { release: rotary } },
      SLOTS[1]!,
      { key: 'e', title: '50 Centavos', owned: false, wish: { type } },
      { key: 'f', title: 'Erasmus', owned: false, wish: { release: { ...rotary, title: 'Erasmus' } }, wishlist: true, wishlistCoinId: 12 },
      SLOTS[3]!,
    ]
    wishlist.saveToWishlist.mockResolvedValue({ result: 'saved', coinId: 30 })
    wishlist.saveTypeToWishlist.mockResolvedValue({ result: 'already', coinId: 31 })
    const wrapper = mount(SetAlbum, { props: { slots }, global: { stubs } })

    const places = wrapper.findAll('[data-testid="album-slot"]')
    // Only the coins not had that can be wished for; one already on the wishlist says so.
    expect(places.map((place) => place.find('[data-testid="album-wish"]').exists())).toEqual([true, false, true, true, false])
    const heart = places[0]!.get('[data-testid="album-wish"]')
    expect(heart.attributes('aria-label')).toBe('Guardar na lista de desejos')
    expect(heart.attributes('aria-pressed')).toBe('false')
    expect(places[3]!.get('[data-testid="album-wishlist"]').text()).toBe('Na lista de desejos')

    await heart.trigger('click')
    await flushPromises()
    expect(wishlist.saveToWishlist).toHaveBeenCalledWith(rotary, undefined)
    expect(heart.attributes('aria-pressed')).toBe('true')
    expect(places[0]!.get('[data-testid="album-wishlist"]').text()).toBe('Na lista de desejos')
    expect(wishlist.showToast).toHaveBeenLastCalledWith('Guardada na lista de desejos: Rotary', 'success')

    // A type is saved as a type; one already there is said to be.
    await places[2]!.get('[data-testid="album-wish"]').trigger('click')
    await flushPromises()
    expect(wishlist.saveTypeToWishlist).toHaveBeenCalledWith(type)
    expect(wishlist.showToast).toHaveBeenLastCalledWith('Já está na lista de desejos.', 'info')

    // A second press takes it off the wishlist.
    await heart.trigger('click')
    await flushPromises()
    expect(wishlist.removeFromWishlist).toHaveBeenCalledWith(30)
    expect(heart.attributes('aria-pressed')).toBe('false')
    expect(places[0]!.find('[data-testid="album-wishlist"]').exists()).toBe(false)
    await places[3]!.get('[data-testid="album-wish"]').trigger('click')
    await flushPromises()
    expect(wishlist.removeFromWishlist).toHaveBeenLastCalledWith(12)
  })

  it('groups the countries that no longer exist by their groups, in order, with their flags, and wishes for a coin of one', async () => {
    vi.clearAllMocks()
    const ussr = { key: 'extinct:ussr', extinct: 'ussr', countryName: 'União Soviética', year: 1922, toYear: 1991, owned: false }
    const slots: AlbumSlot[] = [
      { key: 'extinct:ussr', title: 'União Soviética', detail: '1922–1991', section: 'Século XX', flagCountry: 'União Soviética', owned: false, wish: { extinct: ussr } },
      { key: 'extinct:czechoslovakia', title: 'Checoslováquia', section: 'Século XX', flagCountry: 'Checoslováquia', owned: true, coinId: 4 },
      { key: 'extinct:baden', title: 'Baden', section: 'Impérios e estados antigos', owned: false },
      { key: 'extinct:portuguese-angola', title: 'Angola (colónia)', section: 'Colónias', flagCountry: 'Portugal', owned: false },
    ]
    wishlist.saveExtinctToWishlist.mockResolvedValue({ result: 'saved', coinId: 40 })
    const wrapper = mount(SetAlbum, { props: { slots, defaultGroup: 'section' }, global: { stubs } })

    expect(wrapper.get('[data-testid="album-group-section"]').attributes('aria-pressed')).toBe('true')
    // The groups as they come, not by name.
    expect(wrapper.findAll('[data-testid="album-section"]').map((node) => node.text().split(' ·')[0])).toEqual(['Século XX', 'Impérios e estados antigos', 'Colónias'])
    const places = wrapper.findAll('[data-testid="album-slot"]')
    // A drawing for the USSR, the emojis of the flags flown, none for Baden.
    expect(places[0]!.find('[data-testid="album-flag"] [data-testid="country-flag-image"]').exists()).toBe(true)
    expect(places[1]!.get('[data-testid="album-flag"]').text()).toBe('🇨🇿')
    expect(places[2]!.find('[data-testid="album-flag"]').exists()).toBe(false)
    expect(places[3]!.get('[data-testid="album-flag"]').text()).toBe('🇵🇹')

    await places[0]!.get('[data-testid="album-wish"]').trigger('click')
    await flushPromises()
    expect(wishlist.saveExtinctToWishlist).toHaveBeenCalledWith(ussr, 'União Soviética')
    expect(wishlist.showToast).toHaveBeenLastCalledWith('Guardada na lista de desejos: União Soviética', 'success')
  })

  it("shows the coin's icon where a picture cannot be shown", async () => {
    const wrapper = mount(SetAlbum, { props: { slots: [SLOTS[0]!, { ...SLOTS[3]!, imageUrl: 'https://en.numista.com/catalogue/photos/portugal/1-180.jpg' }] }, global: { stubs } })
    const places = wrapper.findAll('[data-testid="album-slot"]')
    await places[1]!.get('img').trigger('error')
    expect(places[1]!.find('img').exists()).toBe(false)
    expect(places[1]!.find('[data-testid="album-no-image"]').exists()).toBe(true)
    expect(places[0]!.find('img').exists()).toBe(true)
  })

  it('offers no heart on the places of a set the page acts on', () => {
    const wrapper = mount(SetAlbum, { props: { slots: [{ key: 'x', title: 'Alvo', owned: false, wish: { type: { key: 'type:1', owned: false } } }], selectable: true }, global: { stubs } })
    expect(wrapper.find('[data-testid="album-wish"]').exists()).toBe(false)
  })

  it("shows Germany's coins by mint: the letter by the year, grouped by mint, saved to the wishlist with it", async () => {
    vi.clearAllMocks()
    const wartburg = { source: 'ecb', kind: 'commemorative', country: 'DE', title: 'Wartburg', faceValue: 2, imageUrl: '', pageUrl: '', from: '2022-02', to: '2022-12', upcoming: false, owned: false } as const
    const slots: AlbumSlot[] = ['A', 'D', 'F', 'G', 'J'].map((mint) => ({
      key: `w#${mint}`, title: 'Wartburg', year: 2022, mintMark: mint, owned: mint === 'D', coinId: mint === 'D' ? 4 : undefined, wish: mint === 'D' ? undefined : { release: wartburg },
    }))
    wishlist.saveToWishlist.mockResolvedValue({ result: 'saved', coinId: 40 })
    const wrapper = mount(SetAlbum, { props: { slots }, global: { stubs } })

    const year = wrapper.findAll('[data-testid="album-year"]')
    expect(year.map((node) => node.text())).toEqual(['2022 · A', '2022 · D', '2022 · F', '2022 · G', '2022 · J'])
    expect(year[1]!.attributes('title')).toBe('Munique')

    await wrapper.get('[data-testid="album-group-mint"]').trigger('click')
    expect(wrapper.findAll('[data-testid="album-section"]').map((node) => node.text().replace(/\s+/g, ' '))).toEqual([
      'A · Berlim · 0 de 1', 'D · Munique · 1 de 1', 'F · Estugarda · 0 de 1', 'G · Karlsruhe · 0 de 1', 'J · Hamburgo · 0 de 1',
    ])

    await wrapper.findAll('[data-testid="album-slot"]')[3]!.get('[data-testid="album-wish"]').trigger('click')
    await flushPromises()
    expect(wishlist.saveToWishlist).toHaveBeenCalledWith(wartburg, 'G')
    expect(wishlist.showToast).toHaveBeenLastCalledWith('Guardada na lista de desejos: Wartburg (G)', 'success')
  })
})

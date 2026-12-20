import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import PhotoSuggestionsPanel from '@/components/stats/PhotoSuggestionsPanel.vue'
import type { PhotoSuggestion } from '@/api/client'
import { setLocale } from '@/i18n'

const mocks = vi.hoisted(() => ({
  getPhotoSuggestions: vi.fn(),
  completeCoinPhotos: vi.fn(),
  previewCoinPhotos: vi.fn(),
  importCoinImage: vi.fn(),
  deleteImage: vi.fn(),
  showToast: vi.fn(),
}))
vi.mock('@/api/client', () => ({
  getPhotoSuggestions: mocks.getPhotoSuggestions,
  completeCoinPhotos: mocks.completeCoinPhotos,
  previewCoinPhotos: mocks.previewCoinPhotos,
  importCoinImage: mocks.importCoinImage,
  deleteImage: mocks.deleteImage,
}))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast: mocks.showToast }) }))

const ITEMS: PhotoSuggestion[] = [
  { coinId: 1, kind: 'coin', name: '2 euro 2021', country: 'Portugal', year: 2021, sides: [], numista: true },
  { coinId: 2, kind: 'coin', name: '1 escudo 1969', country: 'Angola', year: 1969, sides: [], numista: true },
  { coinId: 3, kind: 'coin', name: 'Medal', sides: [], numista: false },
]
const image = (id: number, imageType: 'obverse' | 'reverse') => ({ id, coinId: 1, filePath: `uploads/${id}.jpg`, imageType, isPrimary: false, createdAt: '' })

const stubs = {
  AuthenticatedImage: { template: '<img class="stub-image" />' },
  RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' },
  CatalogPhoto: { props: ['url', 'via'], template: '<img class="stub-candidate" :src="url" :data-via="via" />' },
  RealPhotosModal: { props: ['coinId', 'numistaTypeId', 'kind'], emits: ['saved', 'close'], template: `<button class="stub-modal" :data-coin="coinId" @click="$emit('saved'); $emit('close')" />` },
}
const rows = (wrapper: ReturnType<typeof mount>) => wrapper.findAll('[data-testid="photo-suggestion"]')

describe('PhotoSuggestionsPanel', () => {
  beforeEach(() => {
    setLocale('pt-PT')
    mocks.getPhotoSuggestions.mockReset().mockResolvedValue({ data: { items: ITEMS.map((item) => ({ ...item })) } })
    mocks.completeCoinPhotos.mockReset()
    mocks.previewCoinPhotos.mockReset()
    mocks.importCoinImage.mockReset()
    mocks.deleteImage.mockReset().mockResolvedValue({})
    mocks.showToast.mockReset()
  })
  afterEach(() => setLocale('en'))

  it("adds the official photos, then Numista's, one coin at a time, and shows what was added", async () => {
    mocks.completeCoinPhotos
      .mockResolvedValueOnce({ data: { images: [image(10, 'obverse'), image(11, 'reverse')], sources: ['official', 'numista'], refused: false } })
      .mockResolvedValueOnce({ data: { images: [], sources: [], refused: true } })
      .mockResolvedValueOnce({ data: { images: [], sources: [], refused: false } })
    const wrapper = mount(PhotoSuggestionsPanel, { props: { kind: 'none' }, global: { stubs } })
    await flushPromises()
    expect(mocks.getPhotoSuggestions).toHaveBeenCalledWith('none')
    expect((wrapper.get('[data-testid="photo-suggestions-numista"]').element as HTMLInputElement).checked).toBe(true)
    // Added at once, without seeing them first.
    await wrapper.get('[data-testid="photo-suggestions-review"]').setValue(false)

    await wrapper.get('[data-testid="photo-check-all"]').trigger('click')
    await wrapper.get('[data-testid="photo-suggestions-apply"]').trigger('click')
    await flushPromises()

    // Numista's for the linked ones; once Numista refuses, never again.
    expect(mocks.completeCoinPhotos.mock.calls).toEqual([[1, true], [2, true], [3, false]])
    const added = rows(wrapper)[0]!.get('[data-testid="photo-suggestion-added"]')
    expect(added.text()).toContain('Oficial')
    expect(added.text()).toContain('Numista')
    expect(added.get('a').attributes('href')).toBe('/coin/1')
    expect(rows(wrapper)[1]!.get('[data-testid="photo-suggestion-status"]').text()).toContain('Nenhuma fotografia encontrada')
    expect(wrapper.get('[data-testid="photo-suggestions-refused"]').exists()).toBe(true)
    expect(mocks.showToast).toHaveBeenCalledWith('Fotografias juntas a 1', 'success')
    expect(wrapper.emitted('changed')).toHaveLength(1)

    // A wrong one, taken away.
    await wrapper.get('[data-testid="photo-remove-11"]').trigger('click')
    await flushPromises()
    expect(mocks.deleteImage).toHaveBeenCalledWith(1, 11)
    expect(rows(wrapper)[0]!.findAll('[data-testid^="photo-remove-"]')).toHaveLength(1)
  })

  it("leaves Numista's photos out when asked to", async () => {
    mocks.completeCoinPhotos.mockResolvedValue({ data: { images: [], sources: [], refused: false } })
    const wrapper = mount(PhotoSuggestionsPanel, { props: { kind: 'oneSide' }, global: { stubs } })
    await flushPromises()
    await wrapper.get('[data-testid="photo-suggestions-numista"]').setValue(false)
    await wrapper.get('[data-testid="photo-suggestions-review"]').setValue(false)
    await rows(wrapper)[0]!.get('input').setValue(true)
    await wrapper.get('[data-testid="photo-suggestions-apply"]').trigger('click')
    await flushPromises()
    expect(mocks.completeCoinPhotos).toHaveBeenCalledWith(1, false)
    expect(mocks.showToast).toHaveBeenCalledWith('Fotografias juntas a 0', 'info')
  })

  it('shows the photos found before adding the ones kept, and stops asking Numista once it refuses', async () => {
    mocks.previewCoinPhotos
      .mockResolvedValueOnce({ data: { candidates: [
        { side: 'obverse', source: 'official', origin: 'ecb', imageUrl: 'https://www.ecb.europa.eu/pt.jpg', thumbnail: 'https://www.ecb.europa.eu/pt-small.jpg', credit: '© European Central Bank' },
        { side: 'reverse', source: 'numista', origin: 'numista', imageUrl: 'https://en.numista.com/catalogue/photos/r.jpg', credit: '© Jane (CC BY-NC) – https://en.numista.com/catalogue/pieces1.html' },
      ] } })
      .mockResolvedValueOnce({ data: { candidates: [
        { side: 'obverse', source: 'numista', origin: 'numista', imageUrl: 'https://en.numista.com/catalogue/photos/o.jpg', credit: '© Numista' },
      ] } })
      .mockResolvedValueOnce({ data: { candidates: [] } })
    mocks.importCoinImage
      .mockResolvedValueOnce({ data: image(20, 'obverse') })
      .mockRejectedValueOnce({ response: { status: 502, data: { code: 'source_refused' } } })
    const wrapper = mount(PhotoSuggestionsPanel, { props: { kind: 'none' }, global: { stubs } })
    await flushPromises()
    expect((wrapper.get('[data-testid="photo-suggestions-review"]').element as HTMLInputElement).checked).toBe(true)
    await wrapper.get('[data-testid="photo-check-all"]').trigger('click')
    await wrapper.get('[data-testid="photo-suggestions-apply"]').trigger('click')
    await flushPromises()

    // Nothing added yet: what was found, all ticked, the ECB's through the image proxy.
    expect(mocks.previewCoinPhotos.mock.calls).toEqual([[1, true], [2, true], [3, false]])
    expect(mocks.importCoinImage).not.toHaveBeenCalled()
    expect(mocks.completeCoinPhotos).not.toHaveBeenCalled()
    const found = rows(wrapper)[0]!.findAll('.stub-candidate')
    expect(found.map((item) => [item.attributes('src'), item.attributes('data-via')])).toEqual([
      ['https://www.ecb.europa.eu/pt-small.jpg', 'proxy'],
      ['https://en.numista.com/catalogue/photos/r.jpg', 'direct'],
    ])
    expect(rows(wrapper)[2]!.get('[data-testid="photo-suggestion-status"]').text()).toContain('Nenhuma fotografia encontrada')
    expect(wrapper.get('[data-testid="photo-suggestions-apply-bar"]').text()).toContain('3 fotografias escolhidas')

    // Coin 1's Numista photo left out.
    await rows(wrapper)[0]!.findAll('[data-testid="photo-candidate-chosen"]')[1]!.setValue(false)
    await wrapper.get('[data-testid="photo-suggestions-add"]').trigger('click')
    await flushPromises()

    expect(mocks.importCoinImage.mock.calls).toEqual([
      [1, { url: 'https://www.ecb.europa.eu/pt.jpg', imageType: 'obverse', isPrimary: true, credit: '© European Central Bank' }],
      [2, { url: 'https://en.numista.com/catalogue/photos/o.jpg', imageType: 'obverse', isPrimary: true, credit: '© Numista' }],
    ])
    expect(rows(wrapper)[0]!.get('[data-testid="photo-suggestion-added"]').text()).toContain('Oficial')
    expect(wrapper.find('[data-testid="photo-suggestion-candidates"]').exists()).toBe(false)
    // Numista refused the server its photo: told, and not asked again.
    expect(wrapper.get('[data-testid="photo-suggestions-refused"]').exists()).toBe(true)
    expect(mocks.showToast).toHaveBeenCalledWith('1 fotografia junta', 'success')
    expect(wrapper.emitted('changed')).toHaveLength(1)
  })

  it("offers Commons' photos only when seen first, unchosen, one per side, each added as the side picked", async () => {
    mocks.getPhotoSuggestions.mockResolvedValue({ data: { items: [{ coinId: 7, kind: 'coin', name: '50 pfennig 1950 J', country: 'Alemanha', year: 1950, denomination: '50 Pfennig', sides: [], numista: false }] } })
    mocks.previewCoinPhotos.mockResolvedValue({ data: { candidates: [
      { side: 'obverse', source: 'official', origin: 'ecb', imageUrl: 'https://www.ecb.europa.eu/o.jpg', credit: '© European Central Bank' },
      { side: 'reverse', source: 'commons', origin: 'wikimedia', imageUrl: 'https://upload.wikimedia.org/wikipedia/commons/r.jpg', title: '50 Pfennig (1950) - Rückseite', credit: '© Jane (CC BY-SA 4.0) – https://commons.wikimedia.org/wiki/File:R.jpg' },
      { side: '', source: 'commons', origin: 'wikimedia', imageUrl: 'https://upload.wikimedia.org/wikipedia/commons/b.jpg', title: 'Germany 50 Pfennig 1950', credit: '© Wikimedia Commons' },
    ] } })
    mocks.importCoinImage.mockResolvedValueOnce({ data: image(30, 'obverse') }).mockResolvedValueOnce({ data: image(31, 'reverse') })
    const wrapper = mount(PhotoSuggestionsPanel, { props: { kind: 'none' }, global: { stubs } })
    await flushPromises()
    const commons = wrapper.get('[data-testid="photo-suggestions-commons"]')
    expect((commons.element as HTMLInputElement).checked).toBe(false)
    // Never added unseen.
    await wrapper.get('[data-testid="photo-suggestions-review"]').setValue(false)
    expect((commons.element as HTMLInputElement).disabled).toBe(true)
    await wrapper.get('[data-testid="photo-suggestions-review"]').setValue(true)
    await commons.setValue(true)

    await rows(wrapper)[0]!.get('input').setValue(true)
    await wrapper.get('[data-testid="photo-suggestions-apply"]').trigger('click')
    await flushPromises()
    // Looked for by the country's English name, as Commons names it.
    expect(mocks.previewCoinPhotos).toHaveBeenCalledWith(7, false, { country: 'Germany' })
    expect(wrapper.findAll('[data-testid="photo-candidate-commons"]').map((card) => card.text())).toEqual([
      expect.stringContaining('50 Pfennig (1950) - Rückseite'),
      expect.stringContaining('Germany 50 Pfennig 1950'),
    ])
    // The official one chosen, Commons' not.
    expect(wrapper.get('[data-testid="photo-suggestions-apply-bar"]').text()).toContain('1 fotografia escolhida')
    const sides = () => wrapper.findAll('[data-testid="photo-candidate-side"]')
    expect(sides().map((select) => (select.element as HTMLSelectElement).value)).toEqual(['', ''])
    expect(sides()[0]!.findAll('option').map((option) => option.text())).toEqual(['Não juntar', 'Anverso', 'Reverso'])

    // One photo per side: the second as the reverse leaves the first out; as the obverse, the official one.
    await sides()[0]!.setValue('reverse')
    await sides()[1]!.setValue('reverse')
    expect(sides().map((select) => (select.element as HTMLSelectElement).value)).toEqual(['', 'reverse'])
    await sides()[0]!.setValue('obverse')
    expect((wrapper.get('[data-testid="photo-candidate-chosen"]').element as HTMLInputElement).checked).toBe(false)
    expect(wrapper.get('[data-testid="photo-suggestions-apply-bar"]').text()).toContain('2 fotografias escolhidas')

    await wrapper.get('[data-testid="photo-suggestions-add"]').trigger('click')
    await flushPromises()
    expect(mocks.importCoinImage.mock.calls).toEqual([
      [7, { url: 'https://upload.wikimedia.org/wikipedia/commons/r.jpg', imageType: 'obverse', isPrimary: true, credit: '© Jane (CC BY-SA 4.0) – https://commons.wikimedia.org/wiki/File:R.jpg' }],
      [7, { url: 'https://upload.wikimedia.org/wikipedia/commons/b.jpg', imageType: 'reverse', isPrimary: false, credit: '© Wikimedia Commons' }],
    ])
    expect(rows(wrapper)[0]!.get('[data-testid="photo-suggestion-added"]').text()).toContain('Wikimedia Commons')
  })

  it('gives an item photos by hand, from the photo search of its page', async () => {
    mocks.getPhotoSuggestions.mockResolvedValue({ data: { items: [{ ...ITEMS[0]!, numistaTypeId: 6684 }] } })
    const wrapper = mount(PhotoSuggestionsPanel, { props: { kind: 'none' }, global: { stubs } })
    await flushPromises()
    expect(wrapper.find('.stub-modal').exists()).toBe(false)
    await wrapper.get('[data-testid="photo-choose-1"]').trigger('click')
    const modal = wrapper.getComponent(stubs.RealPhotosModal)
    expect(modal.props()).toMatchObject({ coinId: 1, numistaTypeId: 6684, kind: 'coin' })

    await wrapper.get('.stub-modal').trigger('click')
    expect(wrapper.find('.stub-modal').exists()).toBe(false)
    expect(rows(wrapper)[0]!.get('[data-testid="photo-suggestion-status"]').text()).toContain('Fotografias guardadas')
    expect(wrapper.emitted('changed')).toHaveLength(1)
  })
})

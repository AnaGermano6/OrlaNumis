import { config, flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent } from 'vue'
import RealPhotosModal from '../RealPhotosModal.vue'
import type { CoinPhotoCandidate } from '@/api/client'
import type { CoinImage } from '@/types'

// Dialogs (BaseModal) render in place, where the wrapper finds them.
config.global.stubs = { ...config.global.stubs, teleport: true }

const mocks = vi.hoisted(() => ({ importCoinImage: vi.fn(), deleteImage: vi.fn(), uploadImage: vi.fn(), proxyImage: vi.fn(), scrapeImage: vi.fn() }))
vi.mock('@/api/client', () => ({
  importCoinImage: mocks.importCoinImage,
  deleteImage: mocks.deleteImage,
  uploadImage: mocks.uploadImage,
  proxyImage: mocks.proxyImage,
  scrapeImage: mocks.scrapeImage,
}))

const PickerStub = defineComponent({
  name: 'RealPhotoPicker',
  props: { modelValue: Object, initialQuery: String, numistaTypeId: Number },
  emits: ['update:modelValue'],
  template: '<div />',
})

const OBVERSE: CoinPhotoCandidate = { source: 'wikimedia', thumbnail: 't1', imageUrl: 'https://upload.wikimedia.org/wikipedia/commons/a/aa/O.jpg', author: 'Jane', license: 'CC0', pageUrl: 'https://commons.wikimedia.org/wiki/File:O.jpg' }
const REVERSE: CoinPhotoCandidate = { source: 'numista', thumbnail: 't2', imageUrl: 'https://en.numista.com/catalogue/photos/x/r.jpg' }

function mountModal(hasPrimaryImage = false, images: CoinImage[] = []) {
  return mount(RealPhotosModal, {
    props: { coinId: 9, coinName: '50 Escudos 1968', numistaTypeId: 4930, hasPrimaryImage, images },
    global: { stubs: { RealPhotoPicker: PickerStub } },
  })
}

function saveButton(wrapper: ReturnType<typeof mountModal>) {
  return wrapper.findAll('button').find((button) => button.text() === 'Save photos')!
}

describe('RealPhotosModal', () => {
  beforeEach(() => {
    for (const mock of Object.values(mocks)) mock.mockReset()
  })

  // A file chosen in a side's "Upload a photo".
  async function chooseFile(wrapper: ReturnType<typeof mountModal>, side: 'obverse' | 'reverse', file: File) {
    const input = wrapper.get(`[data-testid="real-photos-file-${side}"]`)
    Object.defineProperty(input.element, 'files', { value: [file], configurable: true })
    await input.trigger('change')
  }

  // A link pasted in a side's "Paste a link".
  async function pasteLink(wrapper: ReturnType<typeof mountModal>, side: 'obverse' | 'reverse', link: string) {
    if (!wrapper.find(`[data-testid="real-photos-link-input-${side}"]`).exists()) await wrapper.get(`[data-testid="real-photos-link-${side}"]`).trigger('click')
    await wrapper.get(`[data-testid="real-photos-link-input-${side}"]`).setValue(link)
    await wrapper.get(`[data-testid="real-photos-link-input-${side}"]`).element.form!.dispatchEvent(new Event('submit'))
    await flushPromises()
  }

  it('lays the choice out beside the search: one place for each side, to fill', () => {
    const wrapper = mountModal()
    const selection = wrapper.get('[data-testid="real-photos-selection"]')
    expect(selection.text()).toContain('Your choice')
    expect(wrapper.get('[data-testid="real-photos-slot-obverse"]').text()).toContain('1. Obverse')
    expect(wrapper.get('[data-testid="real-photos-slot-reverse"]').text()).toContain('2. Reverse')
    expect(wrapper.get('[data-testid="real-photos-slot-obverse"]').text()).toContain('Not chosen yet')
    expect(selection.text()).toContain('The author’s credit is saved in the Notes automatically')
  })

  it('saves a photo of the user’s from the computer, and one found on the net with its link in the notes', async () => {
    mocks.uploadImage.mockResolvedValue({ data: {} })
    mocks.proxyImage.mockResolvedValue({ data: new Blob(['png'], { type: 'image/png' }) })
    const wrapper = mountModal()

    await chooseFile(wrapper, 'obverse', new File(['jpg'], 'my coin.JPEG', { type: 'image/jpeg' }))
    expect(wrapper.get('[data-testid="real-photos-slot-obverse"]').text()).toContain('Your photo')
    await pasteLink(wrapper, 'reverse', 'https://www.example.test/lot/1')
    expect(mocks.proxyImage).toHaveBeenCalledWith('https://www.example.test/lot/1')
    expect(wrapper.get('[data-testid="real-photos-slot-reverse"]').text()).toContain('From www.example.test')

    await saveButton(wrapper).trigger('click')
    await flushPromises()

    const [obverse, reverse] = mocks.uploadImage.mock.calls
    expect(obverse!.slice(0, 2)).toEqual([9, expect.any(File)])
    expect((obverse![1] as File).name).toBe('my coin.jpg')
    expect(obverse!.slice(2)).toEqual(['obverse', true, false, undefined])
    expect((reverse![1] as File).name).toBe('photo.png')
    expect(reverse!.slice(2)).toEqual(['reverse', false, false, 'Reverse photo: www.example.test – https://www.example.test/lot/1'])
    expect(mocks.importCoinImage).not.toHaveBeenCalled()
    expect(wrapper.emitted('saved')).toHaveLength(1)
    expect(wrapper.emitted('close')).toHaveLength(1)
  })

  it('takes a page’s own photo for its link, and says when a link gives none', async () => {
    mocks.proxyImage
      .mockRejectedValueOnce(new Error('not an image'))
      .mockResolvedValueOnce({ data: new Blob(['jpg'], { type: 'image/jpeg' }) })
    mocks.scrapeImage.mockResolvedValueOnce({ data: { imageUrl: 'https://www.example.test/img/lot1.jpg' } })
    const wrapper = mountModal()

    await pasteLink(wrapper, 'obverse', 'https://www.example.test/lot/1')
    expect(mocks.scrapeImage).toHaveBeenCalledWith('https://www.example.test/lot/1')
    expect(mocks.proxyImage).toHaveBeenLastCalledWith('https://www.example.test/img/lot1.jpg')
    expect(wrapper.get('[data-testid="real-photos-slot-obverse"]').text()).toContain('From www.example.test')

    mocks.proxyImage.mockRejectedValue(new Error('blocked'))
    mocks.scrapeImage.mockRejectedValue(new Error('blocked'))
    await pasteLink(wrapper, 'reverse', 'https://www.example.test/lot/2')
    expect(wrapper.get('[data-testid="real-photos-problem-reverse"]').text()).toContain('No photo could be got from this link')
    await pasteLink(wrapper, 'reverse', 'not a link')
    expect(wrapper.get('[data-testid="real-photos-problem-reverse"]').text()).toContain('No photo could be got from this link')

    // A file that is no photo the server keeps.
    await chooseFile(wrapper, 'reverse', new File(['<svg/>'], 'coin.svg', { type: 'image/svg+xml' }))
    expect(wrapper.get('[data-testid="real-photos-problem-reverse"]').text()).toBe('The photo must be a JPG, PNG, WebP or GIF.')
    expect(wrapper.get('[data-testid="real-photos-slot-reverse"]').text()).toContain('Not chosen yet')
  })

  it('puts a photo found in place of the user’s for a side, and the other way round', async () => {
    const wrapper = mountModal()
    const picker = wrapper.getComponent(PickerStub)

    await chooseFile(wrapper, 'obverse', new File(['jpg'], 'mine.jpg', { type: 'image/jpeg' }))
    picker.vm.$emit('update:modelValue', { obverse: OBVERSE })
    await flushPromises()
    expect(wrapper.get('[data-testid="real-photos-slot-obverse"]').text()).not.toContain('Your photo')
    expect(wrapper.get('[data-testid="real-photos-slot-obverse"]').text()).toContain('Wikimedia Commons')

    await wrapper.get('[data-testid="real-photos-remove-obverse"]').trigger('click')
    expect(picker.props('modelValue')).toEqual({})
    expect(saveButton(wrapper).attributes('disabled')).toBeDefined()

    // A side with a photo found takes the user's once that one is taken off.
    picker.vm.$emit('update:modelValue', { reverse: REVERSE })
    await flushPromises()
    expect(wrapper.find('[data-testid="real-photos-file-reverse"]').exists()).toBe(false)
    await wrapper.get('[data-testid="real-photos-remove-reverse"]').trigger('click')
    await chooseFile(wrapper, 'reverse', new File(['jpg'], 'mine.jpg', { type: 'image/jpeg' }))
    expect(picker.props('modelValue')).toEqual({})
    expect(wrapper.get('[data-testid="real-photos-slot-reverse"]').text()).toContain('Your photo')
  })

  it('puts a chosen photo in place of the one its side has, and keeps it the main photo', async () => {
    mocks.importCoinImage.mockResolvedValue({ data: {} })
    mocks.deleteImage.mockResolvedValue({ data: { message: 'Image deleted' } })
    const image = (id: number, imageType: string, isPrimary: boolean) => ({ id, coinId: 9, imageType, isPrimary, filePath: `${id}.jpg` }) as CoinImage
    const wrapper = mountModal(true, [image(5, 'obverse', true), image(6, 'reverse', false)])
    expect(wrapper.get('[data-testid="real-photos-replace-hint"]').text()).toContain('takes its place')

    // Only the obverse is chosen: the reverse stays.
    wrapper.getComponent(PickerStub).vm.$emit('update:modelValue', { obverse: OBVERSE })
    await flushPromises()
    await saveButton(wrapper).trigger('click')
    await flushPromises()

    expect(mocks.importCoinImage).toHaveBeenCalledWith(9, expect.objectContaining({ imageType: 'obverse', isPrimary: true }))
    expect(mocks.deleteImage.mock.calls).toEqual([[9, 5]])
    expect(mocks.importCoinImage.mock.invocationCallOrder[0]).toBeLessThan(mocks.deleteImage.mock.invocationCallOrder[0]!)
    expect(wrapper.emitted('close')).toHaveLength(1)
  })

  it('keeps the old photo when the new one is refused, and says when the old one could not be removed', async () => {
    mocks.importCoinImage.mockRejectedValueOnce(new Error('refused')).mockResolvedValueOnce({ data: {} })
    mocks.deleteImage.mockRejectedValue(new Error('offline'))
    const image = (id: number, imageType: string) => ({ id, coinId: 9, imageType, isPrimary: false, filePath: `${id}.jpg` }) as CoinImage
    const wrapper = mountModal(true, [image(5, 'obverse'), image(6, 'reverse')])

    wrapper.getComponent(PickerStub).vm.$emit('update:modelValue', { obverse: OBVERSE, reverse: REVERSE })
    await flushPromises()
    await saveButton(wrapper).trigger('click')
    await flushPromises()

    // The refused obverse leaves the old one; the reverse's old one was asked to go.
    expect(mocks.deleteImage.mock.calls).toEqual([[9, 6]])
    expect(wrapper.emitted('saved')).toHaveLength(1)
    expect(wrapper.emitted('close')).toBeUndefined()
    const alert = wrapper.get('[role="alert"]').text()
    expect(alert).toContain('The source refused the photo (Obverse)')
    expect(alert).toContain('the old one could not be removed (Reverse)')
  })

  it('imports the chosen sides with credit and closes', async () => {
    mocks.importCoinImage.mockResolvedValue({ data: {} })
    const wrapper = mountModal()
    expect(wrapper.getComponent(PickerStub).props('initialQuery')).toBe('50 Escudos 1968')
    expect(saveButton(wrapper).attributes('disabled')).toBeDefined()

    wrapper.getComponent(PickerStub).vm.$emit('update:modelValue', { obverse: OBVERSE, reverse: REVERSE })
    await flushPromises()
    await saveButton(wrapper).trigger('click')
    await flushPromises()

    expect(mocks.importCoinImage).toHaveBeenNthCalledWith(1, 9, {
      url: OBVERSE.imageUrl, imageType: 'obverse', isPrimary: true,
      credit: 'Obverse photo: Jane, CC0, Wikimedia Commons – https://commons.wikimedia.org/wiki/File:O.jpg',
    })
    expect(mocks.importCoinImage).toHaveBeenNthCalledWith(2, 9, {
      url: REVERSE.imageUrl, imageType: 'reverse', isPrimary: false, credit: 'Reverse photo: Numista',
    })
    expect(wrapper.emitted('saved')).toHaveLength(1)
    expect(wrapper.emitted('close')).toHaveLength(1)
  })

  it('keeps the coin primary image and stays open when a source refuses a photo', async () => {
    mocks.importCoinImage.mockResolvedValueOnce({ data: {} }).mockRejectedValueOnce(new Error('refused'))
    const wrapper = mountModal(true)

    wrapper.getComponent(PickerStub).vm.$emit('update:modelValue', { obverse: OBVERSE, reverse: REVERSE })
    await flushPromises()
    await saveButton(wrapper).trigger('click')
    await flushPromises()

    expect(mocks.importCoinImage.mock.calls[0]![1].isPrimary).toBe(false)
    expect(wrapper.emitted('saved')).toHaveLength(1)
    expect(wrapper.emitted('close')).toBeUndefined()
    expect(wrapper.get('[role="alert"]').text()).toContain('The source refused the photo (Reverse)')
  })
})

import { config, flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent } from 'vue'
import RealPhotosModal from '../RealPhotosModal.vue'
import type { CoinPhotoCandidate } from '@/api/client'
import type { CoinImage } from '@/types'

// Dialogs (BaseModal) render in place, where the wrapper finds them.
config.global.stubs = { ...config.global.stubs, teleport: true }

const mocks = vi.hoisted(() => ({ importCoinImage: vi.fn(), deleteImage: vi.fn() }))
vi.mock('@/api/client', () => ({ importCoinImage: mocks.importCoinImage, deleteImage: mocks.deleteImage }))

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
    mocks.importCoinImage.mockReset()
    mocks.deleteImage.mockReset()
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

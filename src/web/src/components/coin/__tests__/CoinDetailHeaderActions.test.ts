import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'
import { mount } from '@vue/test-utils'
import CoinDetailHeaderActions from '../CoinDetailHeaderActions.vue'
import { currentBackFallback } from '@/composables/useBackNavigation'

const pushMock = vi.fn()

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: pushMock }),
}))

const isMobile = ref(false)

vi.mock('@/composables/useLayout', async () => {
  const { ref } = await import('vue')
  return { useLayout: () => ({ isMobile: ref(isMobile.value) }) }
})

const routerLinkStub = {
  props: ['to'],
  template: '<a :href="to"><slot /></a>',
}

describe('CoinDetailHeaderActions', () => {
  beforeEach(() => {
    isMobile.value = false
  })

  it("has no back button of its own: it names the gallery the top bar's arrow falls back to", () => {
    const stubs = { RouterLink: routerLinkStub, ArrowLeft: true, CircleDollarSign: true, Copy: true, Pencil: true, Share2: true, Trash2: true }
    const cases = [
      { props: { isWishlist: true }, to: '/wishlist', label: 'Back to the wishlist' },
      { props: { isWishlist: false }, to: '/', label: 'Back to the coin gallery' },
      { props: { isWishlist: false, isBanknote: true }, to: '/banknotes', label: 'Back to the banknote gallery' },
    ]
    for (const { props, to, label } of cases) {
      const wrapper = mount(CoinDetailHeaderActions, { props: { ...props, coinId: 42 }, global: { stubs } })
      expect(wrapper.text()).not.toContain('Back to')
      expect(currentBackFallback()).toEqual({ to, label })
      wrapper.unmount()
      expect(currentBackFallback()).toBeNull()
    }
  })

  it('offers copying a banknote as a banknote', async () => {
    const wrapper = mount(CoinDetailHeaderActions, {
      props: { isWishlist: false, isBanknote: true, coinId: 42 },
      global: { stubs: { RouterLink: routerLinkStub, ArrowLeft: true, CircleDollarSign: true, Copy: true, Pencil: true, Share2: true, Trash2: true } },
    })

    await wrapper.find('button[aria-label="Open overflow actions"]').trigger('click')
    const copy = wrapper.find('button[aria-label="Copy banknote"]')
    expect(copy.exists()).toBe(true)
    await copy.trigger('click')
    expect(wrapper.emitted('duplicate')).toHaveLength(1)
  })

  it('keeps primary icons visible and moves copy/details into overflow menu', async () => {
    const wrapper = mount(CoinDetailHeaderActions, {
      props: {
        isWishlist: false,
        coinId: 42,
      },
      global: {
        stubs: {
          RouterLink: routerLinkStub,
          ArrowLeft: true,
          CircleDollarSign: true,
          Copy: true,
          Pencil: true,
          Share2: true,
          Trash2: true,
        },
      },
    })

    expect(wrapper.find('button[aria-label="Share"]').exists()).toBe(true)
    expect(wrapper.find('button[aria-label="Edit"]').exists()).toBe(true)
    expect(wrapper.find('button[aria-label="Delete"]').exists()).toBe(true)
    expect(wrapper.find('button[aria-label="Open overflow actions"]').exists()).toBe(true)

    await wrapper.find('button[aria-label="Share"]').trigger('click')

    expect(wrapper.emitted('share')).toHaveLength(1)

    await wrapper.find('button[aria-label="Open overflow actions"]').trigger('click')
    // Selling and shipment tracking are not used in this collection.
    expect(wrapper.find('button[aria-label="Sell Coin"]').exists()).toBe(false)
    expect(wrapper.find('button[aria-label="Copy Coin"]').exists()).toBe(true)
    expect(wrapper.text()).not.toContain('Shipment Tracker')
    expect(wrapper.text()).toContain('Activity Journal')
    expect(wrapper.text()).toContain('Value Trend')
  })

  it('disables the share button while a share card is being generated', () => {
    const wrapper = mount(CoinDetailHeaderActions, {
      props: {
        isWishlist: false,
        coinId: 42,
        sharing: true,
      },
      global: {
        stubs: {
          RouterLink: routerLinkStub,
          ArrowLeft: true,
          CircleDollarSign: true,
          Copy: true,
          Pencil: true,
          Share2: true,
          Trash2: true,
        },
      },
    })

    const shareButton = wrapper.find('button[aria-label="Sharing..."]')
    expect(shareButton.attributes('disabled')).toBeDefined()
  })

  it('emits duplicate from overflow and disables copy while pending', async () => {
    const activeWrapper = mount(CoinDetailHeaderActions, {
      props: {
        isWishlist: false,
        coinId: 42,
      },
      global: {
        stubs: {
          RouterLink: routerLinkStub,
          ArrowLeft: true,
          CircleDollarSign: true,
          Copy: true,
          Pencil: true,
          Share2: true,
          Trash2: true,
        },
      },
    })

    await activeWrapper.find('button[aria-label="Open overflow actions"]').trigger('click')
    await activeWrapper.find('button[aria-label="Copy Coin"]').trigger('click')

    expect(activeWrapper.emitted('duplicate')).toHaveLength(1)

    const pendingWrapper = mount(CoinDetailHeaderActions, {
      props: {
        isWishlist: false,
        coinId: 42,
        duplicating: true,
      },
      global: {
        stubs: {
          RouterLink: routerLinkStub,
          ArrowLeft: true,
          CircleDollarSign: true,
          Copy: true,
          Pencil: true,
          Share2: true,
          Trash2: true,
        },
      },
    })

    await pendingWrapper.find('button[aria-label="Open overflow actions"]').trigger('click')
    const duplicateButton = pendingWrapper.find('button[aria-label="Copying coin..."]')
    expect(duplicateButton.attributes('disabled')).toBeDefined()
  })

  it('emits edit from the primary action row', async () => {
    const wrapper = mount(CoinDetailHeaderActions, {
      props: {
        isWishlist: false,
        coinId: 42,
      },
      global: {
        stubs: {
          RouterLink: routerLinkStub,
          ArrowLeft: true,
          CircleDollarSign: true,
          Copy: true,
          Menu: true,
          Pencil: true,
          Share2: true,
          Trash2: true,
        },
      },
    })

    await wrapper.find('button[aria-label="Edit"]').trigger('click')
    expect(wrapper.emitted('edit')).toHaveLength(1)
  })

  it.each([true, false])('moves share into the overflow menu in the PWA (isWishlist: %s)', async (isWishlist) => {
    isMobile.value = true
    const wrapper = mount(CoinDetailHeaderActions, {
      props: { isWishlist, coinId: 42 },
      global: {
        stubs: { RouterLink: routerLinkStub },
      },
    })

    expect(wrapper.find('button[aria-label="Share"]').exists()).toBe(false)
    expect(wrapper.find('button[aria-label="Edit"]').exists()).toBe(true)
    expect(wrapper.find('button[aria-label="Delete"]').exists()).toBe(true)

    await wrapper.find('button[aria-label="Open overflow actions"]').trigger('click')
    await wrapper.get('button[aria-label="Share"]').trigger('click')
    expect(wrapper.emitted('share')).toHaveLength(1)
  })

  it('keeps share on the action row outside the PWA', async () => {
    const wrapper = mount(CoinDetailHeaderActions, {
      props: { isWishlist: true, coinId: 42 },
      global: {
        stubs: { RouterLink: routerLinkStub },
      },
    })

    expect(wrapper.find('button[aria-label="Share"]').exists()).toBe(true)

    await wrapper.find('button[aria-label="Open overflow actions"]').trigger('click')
    expect(wrapper.findAll('button[aria-label="Share"]')).toHaveLength(1)
  })

  it('names in Portuguese the gallery it goes back to', async () => {
    const { setLocale } = await import('@/i18n')
    setLocale('pt-PT')
    const stubs = { RouterLink: routerLinkStub, ArrowLeft: true, CircleDollarSign: true, Copy: true, Pencil: true, Share2: true, Trash2: true }
    const label = (props: { isWishlist: boolean; isBanknote?: boolean }) => {
      const wrapper = mount(CoinDetailHeaderActions, { props: { ...props, coinId: 42 }, global: { stubs } })
      const name = currentBackFallback()?.label
      wrapper.unmount()
      return name
    }

    expect(label({ isWishlist: false })).toBe('Voltar à galeria de moedas')
    expect(label({ isWishlist: false, isBanknote: true })).toBe('Voltar à galeria de notas')
    expect(label({ isWishlist: true, isBanknote: true })).toBe('Voltar à lista de desejos')
    setLocale('en')
  })
})

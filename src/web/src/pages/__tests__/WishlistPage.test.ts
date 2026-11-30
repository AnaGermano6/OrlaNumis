import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { DOMWrapper, flushPromises, shallowMount } from '@vue/test-utils'
import type { Coin } from '@/types'
import WishlistPage from '../WishlistPage.vue'
import WishlistCard from '@/components/wishlist/WishlistCard.vue'
import { useFloatingButtons } from '@/composables/useFloatingButtons'

// The AI the admin set up can be used.
vi.mock('@/composables/useAiAvailability', async () => {
  const { ref } = await import('vue')
  return { useAiAvailability: () => ({ aiAvailable: ref(true) }) }
})

// The page with its dialogs, which open at the end of the document.
const page = () => new DOMWrapper(document.body)

const mockStore = {
  loading: false,
  coins: [] as Coin[],
  total: 0,
  fetchCoins: vi.fn(),
  removeCoin: vi.fn(),
  selectedRepeated: false,
}
const mockConfirm = vi.hoisted(() => vi.fn())
const mockToast = vi.hoisted(() => vi.fn())
vi.mock('@/composables/useDialog', () => ({ useDialog: () => ({ showConfirm: mockConfirm }) }))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast: mockToast }) }))
let mockIsMobile = false

vi.mock('@/stores/coins', () => ({
  useCoinsStore: () => mockStore,
}))

vi.mock('@/composables/useLayout', async () => {
  const { ref } = await import('vue')
  return { useLayout: () => ({ isMobile: ref(mockIsMobile) }) }
})

const mockPush = vi.hoisted(() => vi.fn())
const mockReplace = vi.hoisted(() => vi.fn())
const mockRoute = vi.hoisted(() => ({ query: {} as Record<string, string> }))
vi.mock('vue-router', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-router')>(),
  useRoute: () => mockRoute,
  useRouter: () => ({ push: mockPush, replace: mockReplace }),
}))

const mockGetWishlistFilters = vi.hoisted(() => vi.fn())
vi.mock('@/api/client', () => ({
  purchaseCoin: vi.fn(),
  checkWishlistAvailability: vi.fn(),
  updateListingStatus: vi.fn(),
  getWishlistFilters: mockGetWishlistFilters,
}))

function createCoin(id: number): Coin {
  return {
    id,
    name: `Coin ${id}`,
    category: 'Roman',
    denomination: 'Denarius',
    ruler: 'Philip I',
    era: 'Roman Empire',
    mint: 'Rome',
    material: 'Silver',
    weightGrams: null,
    diameterMm: null,
    grade: '',
    obverseInscription: '',
    reverseInscription: '',
    obverseDescription: '',
    reverseDescription: '',
    rarityRating: '',
    purchasePrice: 800,
    currentValue: null,
    purchaseDate: null,
    purchaseLocation: '',
    notes: '',
    aiAnalysis: '',
    obverseAnalysis: '',
    reverseAnalysis: '',
    referenceUrl: '',
    referenceText: '',
    isWishlist: true,
    listingStatus: 'available',
    listingCheckedAt: null,
    listingCheckReason: '',
    userId: 1,
    images: [],
    createdAt: '',
    updatedAt: '',
  }
}

const routerLinkStub = {
  props: ['to'],
  template: '<a :href="to" :title="$attrs.title"><slot /></a>',
}

function mountPage() {
  return shallowMount(WishlistPage, {
    global: {
      stubs: {
        RouterLink: routerLinkStub,
        DesktopPageContext: false,
        AppIconButton: false,
        AppTabs: false,
        Teleport: false,
        BaseModal: false,
      },
    },
  })
}

describe('WishlistPage', () => {
  beforeEach(() => {
    mockStore.loading = false
    mockStore.coins = []
    mockStore.total = 0
    mockStore.fetchCoins.mockReset()
    mockGetWishlistFilters.mockReset().mockResolvedValue({ data: { total: 0, countries: [], years: [] } })
    mockIsMobile = false
    mockRoute.query = {}
    mockReplace.mockReset()
    document.body.innerHTML = `
      <div id="desktop-page-title"></div>
      <div id="desktop-page-actions"></div>
    `
  })

  afterEach(() => {
    document.body.innerHTML = ''
  })

  it('does not show the empty state when wishlist coins are present on a single page', () => {
    mockStore.coins = [createCoin(1)]
    mockStore.total = 1

    const wrapper = mountPage()

    expect(mockStore.fetchCoins).toHaveBeenCalledWith({ wishlist: 'true', kind: 'coin', sort: 'updated_at', order: 'desc', page: 1 })
    expect(wrapper.find('[data-testid="wishlist-cards"]').exists()).toBe(true)
    expect(wrapper.findAllComponents(WishlistCard)).toHaveLength(1)
    expect(wrapper.find('.empty-state').exists()).toBe(false)
    expect(wrapper.find('.pagination').exists()).toBe(false)
  })

  it('takes a coin off the wishlist once confirmed, and keeps it when not', async () => {
    mockStore.coins = [createCoin(1), createCoin(2)]
    mockStore.total = 2
    mockStore.removeCoin.mockReset().mockResolvedValue(undefined)
    const wrapper = mountPage()
    mockStore.fetchCoins.mockClear()

    mockConfirm.mockResolvedValueOnce(false)
    wrapper.findAllComponents(WishlistCard)[1]!.vm.$emit('remove', mockStore.coins[1])
    await flushPromises()
    expect(mockConfirm).toHaveBeenLastCalledWith('Remove «Coin 2» from the wishlist? This cannot be undone.', expect.objectContaining({ variant: 'danger' }))
    expect(mockStore.removeCoin).not.toHaveBeenCalled()

    mockConfirm.mockResolvedValueOnce(true)
    wrapper.findAllComponents(WishlistCard)[1]!.vm.$emit('remove', mockStore.coins[1])
    await flushPromises()
    expect(mockStore.removeCoin).toHaveBeenCalledWith(2)
    expect(mockStore.fetchCoins).toHaveBeenCalledWith(expect.objectContaining({ wishlist: 'true' }))

    // When it fails, the user is told.
    mockStore.removeCoin.mockRejectedValueOnce(new Error('offline'))
    mockConfirm.mockResolvedValueOnce(true)
    wrapper.findAllComponents(WishlistCard)[0]!.vm.$emit('remove', mockStore.coins[0])
    await flushPromises()
    expect(mockToast).toHaveBeenCalledWith('Could not remove it from the wishlist. Try again in a moment.', 'error')
  })

  it('offers to filter by country and / or year once the wishlist has more than six coins', async () => {
    mockStore.coins = [createCoin(1)]
    mockStore.total = 1
    mockGetWishlistFilters.mockResolvedValue({ data: { total: 6, countries: [{ country: 'Portugal', count: 4 }], years: [{ year: 2024, count: 6 }] } })
    const few = mountPage()
    await flushPromises()
    expect(few.find('[data-testid="wishlist-filters"]').exists()).toBe(false)
    few.unmount()

    mockGetWishlistFilters.mockResolvedValue({ data: {
      total: 7,
      countries: [{ country: 'France', count: 2 }, { country: 'Portugal', count: 5 }],
      years: [{ year: 2024, count: 4 }, { year: -44, count: 1 }],
    } })
    const wrapper = mountPage()
    await flushPromises()
    const countries = wrapper.get('[data-testid="wishlist-filter-country"]')
    expect(countries.findAll('option').map((option) => option.text())).toEqual(['All countries', '🇫🇷 France (2)', '🇵🇹 Portugal (5)'])
    const years = wrapper.get('[data-testid="wishlist-filter-year"]')
    expect(years.findAll('option').map((option) => option.text())).toEqual(['All years', '2024 (4)', '44 BC (1)'])

    // One country, then one of its years too: from the first page.
    mockStore.fetchCoins.mockClear()
    await countries.setValue('Portugal')
    await flushPromises()
    expect(mockStore.fetchCoins).toHaveBeenLastCalledWith({ wishlist: 'true', kind: 'coin', sort: 'updated_at', order: 'desc', page: 1, country: 'Portugal' })
    await years.setValue('2024')
    await flushPromises()
    expect(mockStore.fetchCoins).toHaveBeenLastCalledWith({ wishlist: 'true', kind: 'coin', sort: 'updated_at', order: 'desc', page: 1, country: 'Portugal', year: 2024 })

    // Nothing matches: said so, and the filters cleared from there.
    mockStore.coins = []
    mockStore.total = 0
    await wrapper.vm.$forceUpdate()
    const noMatch = wrapper.get('[data-testid="wishlist-no-match"]')
    expect(noMatch.text()).toContain('No coin of the wishlist matches these filters')
    await noMatch.get('button').trigger('click')
    await flushPromises()
    expect(mockStore.fetchCoins).toHaveBeenLastCalledWith({ wishlist: 'true', kind: 'coin', sort: 'updated_at', order: 'desc', page: 1 })
    expect(wrapper.find('[data-testid="wishlist-filters-clear"]').exists()).toBe(false)
  })

  it('continues to fetch only wishlist coins and never quick-capture drafts', () => {
    mountPage()

    expect(mockStore.fetchCoins).toHaveBeenCalledWith({ wishlist: 'true', kind: 'coin', sort: 'updated_at', order: 'desc', page: 1 })
  })

  it('shows the empty state when no wishlist coins are present', () => {
    const wrapper = mountPage()

    expect(wrapper.find('.coins-grid').exists()).toBe(false)
    expect(wrapper.find('.empty-state').exists()).toBe(true)
    // The search alerts are gone.
    expect(wrapper.find('a[href="/wishlist/search-alerts"]').exists()).toBe(false)
  })

  it("offers its add dialog, with URL and image-analysis choices, in the app's floating + menu: no button of its own", async () => {
    const wrapper = mountPage()
    await flushPromises()

    expect(wrapper.find('button[title="Add to wishlist"]').exists()).toBe(false)
    const { pageOption } = useFloatingButtons()
    expect(pageOption.value?.label).toBe('Add to wishlist')
    pageOption.value!.action!()
    await wrapper.vm.$nextTick()

    expect(page().get('[role="dialog"]').text()).toContain('Add from URL')
    expect(page().get('[role="dialog"]').text()).toContain('Add from image analysis')
    expect(page().get('a[href="/lookup"]').text()).toContain('Add from image analysis')
  })

  it('offers sharing, and no longer the search alerts, the availability check or its history', () => {
    mockStore.coins = [createCoin(1)]
    mockStore.total = 1

    const wrapper = mountPage()

    expect(wrapper.find('[data-testid="wishlist-share"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/wishlist/search-alerts"]').exists()).toBe(false)
    expect(wrapper.find('a[href="/wishlist/availability-runs"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('Check Availability')
  })

  it("opens the add dialog from the app's floating + on a phone too", async () => {
    mockIsMobile = true

    const wrapper = mountPage()
    await flushPromises()

    expect(wrapper.find('button[aria-label="Add to wishlist"]').exists()).toBe(false)
    useFloatingButtons().pageOption.value!.action!()
    await wrapper.vm.$nextTick()

    expect(page().get('[role="dialog"]').text()).toContain('Add from URL')
    expect(page().get('[role="dialog"]').text()).toContain('Add from image analysis')
  })

  it('keeps only sharing among its icons on a phone', () => {
    mockIsMobile = true
    mockStore.coins = [createCoin(1)]
    mockStore.total = 1

    const wrapper = mountPage()

    const icons = wrapper.findAll('.pwa-actions .pwa-icon-btn')
    expect(icons).toHaveLength(1)
    expect(icons[0]!.attributes('title')).toBe('Share List')
  })


  it('leaves the trade list to a page of its own', () => {
    const wrapper = mountPage()

    expect(wrapper.find('[data-testid="wishlist-trades"]').exists()).toBe(false)
    expect(wrapper.findComponent({ name: 'CollectionRepeated' }).exists()).toBe(false)
  })

  it('shows the wished coins in one tab and the wished banknotes in the other, each with its count', async () => {
    mockGetWishlistFilters.mockResolvedValue({ data: { total: 2, countries: [], years: [], coins: 2, banknotes: 1 } })
    const wrapper = mountPage()
    await flushPromises()

    expect(mockGetWishlistFilters).toHaveBeenCalledWith('coin')
    expect(wrapper.get('[data-testid="wishlist-tab-coins"]').text()).toBe('Coins (2)')
    expect(wrapper.get('[data-testid="wishlist-tab-coins"]').attributes('aria-selected')).toBe('true')
    expect(wrapper.get('[data-testid="wishlist-tab-banknotes"]').text()).toBe('Banknotes (1)')

    mockStore.fetchCoins.mockClear()
    await wrapper.get('[data-testid="wishlist-tab-banknotes"]').trigger('click')
    await flushPromises()
    expect(mockStore.fetchCoins).toHaveBeenCalledWith({ wishlist: 'true', kind: 'banknote', sort: 'updated_at', order: 'desc', page: 1 })
    expect(mockGetWishlistFilters).toHaveBeenLastCalledWith('banknote')
    expect(mockReplace).toHaveBeenLastCalledWith({ query: { tab: 'banknotes' } })
    // None on the wishlist: said in the banknotes' words.
    expect(wrapper.get('[data-testid="wishlist-no-banknotes"]').text()).toContain('No banknote on the wishlist yet')
  })

  it('opens on the banknotes kept in the address, and starts again without the filters on another tab', async () => {
    mockRoute.query = { tab: 'banknotes' }
    mockGetWishlistFilters.mockResolvedValue({ data: { total: 8, countries: [{ country: 'Portugal', count: 8 }], years: [], coins: 0, banknotes: 8 } })
    const wrapper = mountPage()
    await flushPromises()
    expect(mockStore.fetchCoins).toHaveBeenCalledWith(expect.objectContaining({ kind: 'banknote' }))
    expect(wrapper.get('[data-testid="wishlist-tab-banknotes"]').attributes('aria-selected')).toBe('true')

    await wrapper.get('[data-testid="wishlist-filter-country"]').setValue('Portugal')
    await flushPromises()
    expect(mockStore.fetchCoins).toHaveBeenLastCalledWith(expect.objectContaining({ kind: 'banknote', country: 'Portugal' }))

    await wrapper.get('[data-testid="wishlist-tab-coins"]').trigger('click')
    await flushPromises()
    expect(mockStore.fetchCoins).toHaveBeenLastCalledWith({ wishlist: 'true', kind: 'coin', sort: 'updated_at', order: 'desc', page: 1 })
    expect(mockReplace).toHaveBeenLastCalledWith({ query: {} })
  })
})


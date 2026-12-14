import { mount, RouterLinkStub } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import StatsPage from '@/pages/StatsPage.vue'
import type { StatsResponse } from '@/types'
import { coinVocabulary, resetCoinVocabulary } from '@/i18n/coinVocabulary'

const stats: StatsResponse = {
  totalCoins: 42,
  totalWishlist: 7,
  byCategory: [{ category: 'Modern', count: 42 }],
  byTheme: [{ theme: 'Sport', count: 20, coins: 20 }, { theme: 'Fauna', count: 15, coins: 15 }],
  byMaterial: [],
  byGrade: [],
  byEra: [{ era: 'Republic', count: 10 }, { era: 'Empire', count: 32 }],
  byMonetarySystem: [{ monetarySystem: 'Escudo (1911-2001)', count: 30 }, { monetarySystem: 'Euro', count: 12 }],
  byRuler: [{ ruler: 'Augustus', count: 5 }],
  byPriceRange: [],
  values: {
    totalPurchasePrice: 1200,
    totalCurrentValue: 1500,
    avgPurchasePrice: 120,
    avgCurrentValue: 150,
  },
}

const store = vi.hoisted(() => ({
  stats: null as StatsResponse | null,
  fetchStats: vi.fn(),
}))

vi.mock('@/stores/coins', () => ({
  useCoinsStore: () => store,
}))

// The catalogue the progress and countries' cards read.
vi.mock('@/api/client', () => ({
  getCoinCatalogueCountries: vi.fn().mockResolvedValue({ data: { countries: [] } }),
}))

describe('StatsPage', () => {
  beforeEach(() => {
    document.body.innerHTML = `
      <div id="desktop-page-title"></div>
      <div id="desktop-page-actions"></div>
    `
  })

  afterEach(() => {
    document.body.innerHTML = ''
    resetCoinVocabulary()
  })

  it('starts with the collection at a glance, then the distribution charts; no counts of its own', () => {
    store.stats = stats
    coinVocabulary.eraDisplay = 'era'

    const wrapper = mount(StatsPage, {
      global: {
        stubs: {
          PullToRefresh: { template: '<div><slot /></div>' },
          RouterLink: RouterLinkStub,
          StatsHeatMap: { template: '<div class="stub-heatmap" />', methods: { fetchDistribution: () => {} } },
          CollectionOverviewTabs: { template: '<section class="stub-overview" />', methods: { load: () => {} } },
          StatsProgress: { template: '<section class="stub-progress" />' },
        },
      },
    })

    // First the collection at a glance (its tabs), then the statistics.
    const overview = wrapper.find('.stub-overview')
    expect(overview.exists()).toBe(true)
    expect(overview.element.compareDocumentPosition(wrapper.get('[data-testid="stats-monetary-systems"]').element) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    // A line between the tabs (each ending with its pieces' condition) and the rest, the completion progress first.
    const divider = wrapper.get('[data-testid="stats-divider"]')
    expect(divider.element.tagName).toBe('HR')
    expect(overview.element.compareDocumentPosition(divider.element) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    expect(divider.element.nextElementSibling?.classList.contains('stub-progress')).toBe(true)
    // The coins owned and on the wishlist are in its tabs, not counted again here.
    expect(wrapper.text()).not.toContain('Coins Owned')
    expect(wrapper.text()).not.toContain('On Wishlist')

    // The Stats page has no value detail block
    expect(wrapper.text()).not.toContain('Value Summary')
    expect(wrapper.text()).not.toContain('Total Invested')

    // Distribution charts are present
    expect(wrapper.text()).toContain('By Monetary System')
    expect(wrapper.text()).toContain('Escudo (1911-2001)')
    expect(wrapper.text()).toContain('By Theme')
    expect(wrapper.get('[data-testid="stats-themes"]').text()).toContain('Sport')
    expect(wrapper.text()).not.toContain('By Category')
    expect(wrapper.text()).toContain('By Era')
    expect(wrapper.text()).toContain('Top Rulers')
    expect(wrapper.find('.stub-heatmap').exists()).toBe(true)

    expect(wrapper.text()).not.toContain('Open Mint Map')
    expect(wrapper.findAll('a[href^="/stats/"]')).toHaveLength(0)
  })

  it('leaves out themes when no coin has one, eras with one value, and adds up the less common systems', () => {
    store.stats = {
      ...stats,
      byTheme: [],
      byEra: [{ era: 'modern', count: 42 }],
      byMonetarySystem: Array.from({ length: 14 }, (_, i) => ({ monetarySystem: `System ${i + 1}`, count: 20 - i })),
    }

    const wrapper = mount(StatsPage, {
      global: {
        stubs: {
          PullToRefresh: { template: '<div><slot /></div>' },
          RouterLink: RouterLinkStub,
          StatsHeatMap: { template: '<div class="stub-heatmap" />', methods: { fetchDistribution: () => {} } },
          CollectionOverviewTabs: { template: '<section class="stub-overview" />', methods: { load: () => {} } },
        },
      },
    })

    expect(wrapper.text()).not.toContain('By Theme')
    // In their place, the themes the app can propose.
    expect(wrapper.get('[data-testid="stats-no-themes"]').text()).toContain('No coin has a theme yet')
    expect(wrapper.getComponent(RouterLinkStub).props('to')).toEqual({ path: '/stats/health', query: { complete: 'themes' } })
    expect(wrapper.text()).not.toContain('By Era')
    expect(wrapper.find('.stub-heatmap').exists()).toBe(false)
    const systems = wrapper.get('[data-testid="stats-monetary-systems"]').text()
    expect(systems).toContain('System 12')
    expect(systems).not.toContain('System 13')
    expect(systems).toContain('2 other systems')
    expect(systems).toContain('13')
  })

  it('shows the periods in place of the eras by default, and the heat map by period', () => {
    store.stats = {
      ...stats,
      byPeriod: [
        { country: 'Portugal', period: 'União Europeia (Euro)', count: 30 },
        { country: 'Portugal', period: 'República Portuguesa 1986–2001', count: 12 },
      ],
    }

    const wrapper = mount(StatsPage, {
      global: {
        stubs: {
          PullToRefresh: { template: '<div><slot /></div>' },
          RouterLink: RouterLinkStub,
          StatsHeatMap: { props: ['by'], template: '<div class="stub-heatmap" :data-by="by" />', methods: { fetchDistribution: () => {} } },
          CollectionOverviewTabs: { template: '<section class="stub-overview" />', methods: { load: () => {} } },
          StatsProgress: { template: '<section />' },
        },
      },
    })

    expect(wrapper.text()).not.toContain('By Era')
    expect(wrapper.get('[data-testid="stats-periods"]').text()).toContain('União Europeia (Euro)')
    expect(wrapper.get('.stub-heatmap').attributes('data-by')).toBe('period')
    // The rulers' regimes would repeat the periods.
    expect(wrapper.text()).not.toContain('Top Rulers')
  })

  it('hides both the eras and the periods when the era is hidden', () => {
    coinVocabulary.eraDisplay = 'hidden'
    store.stats = { ...stats, byPeriod: [{ country: 'Portugal', period: 'A', count: 2 }, { country: 'Portugal', period: 'B', count: 1 }] }

    const wrapper = mount(StatsPage, {
      global: {
        stubs: {
          PullToRefresh: { template: '<div><slot /></div>' },
          RouterLink: RouterLinkStub,
          StatsHeatMap: { template: '<div class="stub-heatmap" />', methods: { fetchDistribution: () => {} } },
          CollectionOverviewTabs: { template: '<section />', methods: { load: () => {} } },
          StatsProgress: { template: '<section />' },
        },
      },
    })

    expect(wrapper.text()).not.toContain('By Era')
    expect(wrapper.find('[data-testid="stats-periods"]').exists()).toBe(false)
    expect(wrapper.find('.stub-heatmap').exists()).toBe(false)
  })

  it('renders stats from the normal stats store without querying quick-capture drafts', () => {
    store.stats = stats

    const wrapper = mount(StatsPage, {
      global: {
        stubs: {
          PullToRefresh: { template: '<div><slot /></div>' },
          RouterLink: RouterLinkStub,
          StatsHeatMap: { template: '<div />', methods: { fetchDistribution: () => {} } },
          CollectionOverviewTabs: { template: '<section />', methods: { load: () => {} } },
        },
      },
    })

    expect(store.fetchStats).toHaveBeenCalled()
    expect(wrapper.text()).not.toContain('Quick Capture Draft')
  })
})

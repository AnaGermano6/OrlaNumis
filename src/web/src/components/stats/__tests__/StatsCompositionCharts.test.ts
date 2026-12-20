import { mount, RouterLinkStub } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import StatsCompositionCharts from '../StatsCompositionCharts.vue'
import StatsPeriods from '../StatsPeriods.vue'
import StatsRulers from '../StatsRulers.vue'
import { setLocale } from '@/i18n'
import { coinVocabulary, resetCoinVocabulary } from '@/i18n/coinVocabulary'
import type { StatsResponse } from '@/types'

vi.mock('vue-router', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-router')>(),
  useRouter: () => ({ push: vi.fn() }),
}))

const banknotes = {
  totalCoins: 17,
  byTheme: [],
  byMaterial: [{ material: 'Paper', count: 17 }],
  byEra: [{ era: 'modern', count: 17 }],
  byMonetarySystem: [],
  byRuler: [{ ruler: 'Banco de Portugal', count: 5 }],
  rulers: [{ ruler: 'Banco de Portugal', country: 'Portugal', count: 5 }],
  byDecade: [{ decade: 1980, count: 5 }, { decade: 2010, count: 4 }],
} as unknown as StatsResponse

const catalogue = [{ country: 'PT', commemoratives: 40, collector: 10, ownedCommemoratives: 10, ownedCollector: 0 }]

function mountCharts(props: Record<string, unknown>) {
  return mount(StatsCompositionCharts, {
    props: { stats: banknotes, ...props },
    global: { stubs: {
      RouterLink: RouterLinkStub,
      StatsHeatMap: { props: ['by', 'kind'], template: '<div class="stub-heatmap" :data-by="by" :data-kind="kind" />' },
    } },
  })
}

describe('StatsCompositionCharts', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    setLocale('pt-PT')
    coinVocabulary.eraDisplay = 'era'
  })

  afterEach(() => {
    setLocale('en')
    resetCoinVocabulary()
  })

  it("shows the banknotes' decades and rulers, opening their gallery; no catalogue of coins, the themes to propose", () => {
    const wrapper = mountCharts({ kind: 'banknote', catalogue })

    expect(wrapper.find('[data-testid="stats-leaders"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="stats-decades"]').exists()).toBe(true)
    expect(wrapper.getComponent(StatsRulers).props('gallery')).toBe('banknotes')
    // Until a banknote has a theme, the themes the app can propose (the coins' and the banknotes').
    expect(wrapper.get('[data-testid="stats-no-themes"]').text()).toContain('Ainda nenhuma nota tem tema')
    expect(wrapper.get('[data-testid="stats-suggest-themes"]').exists()).toBe(true)
    expect(wrapper.find('.stub-heatmap').exists()).toBe(false)
  })

  it("shows the banknotes' periods and their heat map, both of the banknotes", () => {
    coinVocabulary.eraDisplay = 'period'
    const wrapper = mountCharts({
      kind: 'banknote',
      stats: { ...banknotes, byTheme: [{ theme: 'Fauna', count: 2, coins: 2 }], byPeriod: [{ country: 'Portugal', period: 'A', count: 2 }, { country: 'Portugal', period: 'B', count: 1 }] },
    })

    expect(wrapper.getComponent(StatsPeriods).props('gallery')).toBe('banknotes')
    expect(wrapper.get('.stub-heatmap').attributes()).toMatchObject({ 'data-by': 'period', 'data-kind': 'banknote' })
  })

  it("shows first how much of each country's catalogue the coins fill, on their tab only", () => {
    const coins = mountCharts({ kind: 'coin', catalogue })
    expect(coins.find('[data-testid="stats-leaders"]').exists()).toBe(true)
    expect(coins.getComponent(StatsRulers).props('gallery')).toBe('coins')
    // Until an item has a theme, the themes the app can propose.
    expect(coins.find('[data-testid="stats-no-themes"]').exists()).toBe(true)

    // The whole collection's would repeat it.
    const all = mountCharts({ catalogue })
    expect(all.find('[data-testid="stats-leaders"]').exists()).toBe(false)
    expect(all.find('[data-testid="stats-rulers"]').exists()).toBe(true)
  })
})

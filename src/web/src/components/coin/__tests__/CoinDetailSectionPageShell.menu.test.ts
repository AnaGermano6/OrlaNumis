import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import CoinDetailSectionPageShell from '../CoinDetailSectionPageShell.vue'
import { buildRomanDenariusCore } from '@/test/fixtures/coins'

const coin = buildRomanDenariusCore()
const ai = vi.hoisted(() => ({ available: false }))

vi.mock('@/composables/useCoinDetailSwipeNav', () => ({ useCoinDetailSwipeNav: () => {} }))
vi.mock('@/composables/useAiAvailability', async () => {
  const { ref } = await import('vue')
  return { useAiAvailability: () => ({ aiAvailable: ref(ai.available) }) }
})
vi.mock('@/stores/coins', () => ({
  useCoinsStore: () => ({ loading: false, currentCoin: coin, fetchCoin: vi.fn() }),
}))
vi.mock('vue-router', async (importOriginal) => ({
  ...(await importOriginal<typeof import('vue-router')>()),
  useRoute: () => ({ params: { id: String(coin.id) }, path: `/coin/${coin.id}/health` }),
  useRouter: () => ({ push: vi.fn() }),
}))

function mountShell() {
  return mount(CoinDetailSectionPageShell, {
    props: { sectionTitle: 'Metadata Health' },
    global: { stubs: { CoinDetailOverflowMenu: { props: ['coinId', 'exceptPath'], template: '<nav data-testid="section-menu" :data-except="exceptPath" />' }, AuthenticatedImage: true } },
  })
}

describe('CoinDetailSectionPageShell', () => {
  it('has no menu when the section would only name itself', () => {
    ai.available = false
    expect(mountShell().find('[data-testid="section-menu"]').exists()).toBe(false)
  })

  it('offers the other sections, leaving this one out', () => {
    ai.available = true
    const menu = mountShell().get('[data-testid="section-menu"]')
    expect(menu.attributes('data-except')).toBe(`/coin/${coin.id}/health`)
  })
})

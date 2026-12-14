import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import CoinCard from '@/components/CoinCard.vue'
import type { Coin } from '@/types'
import { setLocale } from '@/i18n'

vi.mock('vue-router', () => ({ useRouter: () => ({ push: vi.fn() }) }))

function card(extra: Partial<Coin>) {
  const coin = { id: 1, name: '1 Escudo 1986', category: 'Modern', material: 'Nickel brass', images: [], ...extra } as unknown as Coin
  return mount(CoinCard, { props: { coin }, global: { stubs: { AuthenticatedImage: true, SafeExternalLink: true } } })
}

describe('CoinCard badge', () => {
  beforeEach(() => setLocale('pt-PT'))
  afterEach(() => setLocale('en'))

  it("shows the coin's monetary system without its dates, in place of the theme", () => {
    const badge = card({ monetarySystem: 'Escudo (1911-2001)' }).get('[data-testid="coin-card-badge"]')
    expect(badge.text()).toBe('Escudo')
    expect(badge.attributes('title')).toBe('Escudo (1911-2001)')
  })

  it('shows the theme while the coin has no monetary system, and nothing without either', () => {
    expect(card({ theme: 'Sport' }).get('[data-testid="coin-card-badge"]').text()).toBe('Desporto')
    expect(card({}).find('[data-testid="coin-card-badge"]').exists()).toBe(false)
  })

  it('marks a coin offered to trade, but not one on the wish list', () => {
    const offered = card({ forTrade: true, quantity: 1 }).get('[data-testid="coin-card-for-trade"]')
    expect(offered.attributes('title')).toBe('Na lista de trocas')
    expect(offered.text()).toBe('Na lista de trocas')
    expect(card({ quantity: 2 }).find('[data-testid="coin-card-for-trade"]').exists()).toBe(false)
    const wished = mount(CoinCard, {
      props: { coin: { id: 2, name: 'Desejada', images: [], forTrade: true } as unknown as Coin, wishlist: true },
      global: { stubs: { AuthenticatedImage: true, SafeExternalLink: true } },
    })
    expect(wished.find('[data-testid="coin-card-for-trade"]').exists()).toBe(false)
  })
})

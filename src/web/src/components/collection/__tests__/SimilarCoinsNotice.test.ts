import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import SimilarCoinsNotice from '../SimilarCoinsNotice.vue'
import { setLocale } from '@/i18n'
import type { SimilarCoin } from '@/api/client'

const mocks = vi.hoisted(() => ({ updateCoinQuantity: vi.fn(), push: vi.fn() }))
vi.mock('@/api/client', () => ({ updateCoinQuantity: mocks.updateCoinQuantity }))
vi.mock('vue-router', () => ({ useRouter: () => ({ push: mocks.push }) }))

const MATCHES: SimilarCoin[] = [
  { id: 1, name: '2 euro 2026 – Rotary', kind: 'coin', year: 2026, quantity: 2, isWishlist: false, imagePath: 'coin-1/a.jpg', reason: 'numista' },
  { id: 2, name: '2 euro 2026 – Rotary', kind: 'coin', year: 2026, quantity: 1, isWishlist: true, reason: 'details' },
  { id: 3, name: '2 euro 2004', kind: 'coin', year: 2004, quantity: 1, isWishlist: false, reason: 'other_year' },
  { id: 4, name: '2 euro 2006', kind: 'coin', year: 2006, quantity: 1, isWishlist: false, reason: 'other_year' },
]

function mountNotice(props: Record<string, unknown>) {
  return mount(SimilarCoinsNotice, { props: { matches: MATCHES, ...props }, global: { stubs: { AuthenticatedImage: true } } })
}

describe('SimilarCoinsNotice', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    setLocale('pt-PT')
    mocks.updateCoinQuantity.mockResolvedValue({ data: {} })
  })

  it('tells of the coin held, wished for and of other years, and adds one to the one held', async () => {
    const wrapper = mountNotice({})
    const held = wrapper.get('[data-testid="similar-in-collection"]')
    expect(held.text()).toContain('Já tem esta moeda na coleção')
    expect(held.text()).toContain('Mesmo tipo e ano no Numista · Quantidade: 2')
    expect(held.get('[data-testid="similar-open"]').attributes('href')).toBe('/coin/1')
    expect(wrapper.get('[data-testid="similar-in-wishlist"]').text()).toContain('pode marcá-la como comprada')
    expect(wrapper.get('[data-testid="similar-other-years"]').text()).toBe('Já tem esta moeda de outros anos: 2004, 2006.')

    await held.get('[data-testid="similar-add-one"]').trigger('click')
    await flushPromises()
    expect(held.get('[data-testid="similar-add-one"]').text()).toBe('Somar 1 (fica com 3)')
    expect(mocks.updateCoinQuantity).toHaveBeenCalledWith(1, 3)
    expect(mocks.push).toHaveBeenCalledWith('/coin/1')
  })

  it('offers no quantity to add to a coin being wished for, and says nothing of nothing', async () => {
    const wrapper = mountNotice({ adding: 'wishlist' })
    expect(wrapper.find('[data-testid="similar-add-one"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="similar-in-wishlist"]').text()).not.toContain('comprada')
    expect(mountNotice({ matches: [] }).find('[data-testid="similar-coins"]').exists()).toBe(false)
  })

  it('says so when the quantity could not be changed', async () => {
    mocks.updateCoinQuantity.mockRejectedValueOnce(new Error('offline'))
    const wrapper = mountNotice({ kind: 'banknote' })
    expect(wrapper.text()).toContain('Já tem esta nota na coleção')
    await wrapper.get('[data-testid="similar-add-one"]').trigger('click')
    await flushPromises()
    expect(mocks.push).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('Não foi possível mudar a quantidade')
  })
})

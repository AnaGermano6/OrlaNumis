import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { reactive } from 'vue'
import TimelinePage from '../TimelinePage.vue'
import type { Coin } from '@/types'

const mocks = vi.hoisted(() => ({ getCoins: vi.fn() }))
vi.mock('@/api/client', () => mocks)
const route = reactive<{ query: Record<string, string> }>({ query: {} })
const replace = vi.fn()
vi.mock('vue-router', async (importOriginal) => ({ ...(await importOriginal<typeof import('vue-router')>()), useRoute: () => route, useRouter: () => ({ replace }) }))

function item(fields: Partial<Coin>): Coin {
  return { id: 1, name: 'Denarius', category: 'Roman', purchaseDate: '2026-08-10', purchasePrice: 10, isWishlist: false, images: [], ...fields } as Coin
}

const ITEMS = [
  item({ id: 1, name: '2 euro 2025 – Erasmus', purchasePrice: 3 }),
  item({ id: 2, name: '500 escudos – Chapa 13', kind: 'banknote', purchaseDate: '2026-07-02', purchasePrice: 25 }),
  item({ id: 3, name: '5000 escudos – Antero', kind: 'banknote', purchaseDate: '2026-07-20', purchasePrice: 40 }),
  item({ id: 4, name: 'Wanted coin', isWishlist: true }),
]

function mountPage() {
  return mount(TimelinePage, {
    global: {
      stubs: {
        PullToRefresh: { template: '<div><slot /></div>' },
        DesktopPageContext: { template: '<div><slot /></div>' },
        AuthenticatedImage: true,
        RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' },
      },
    },
  })
}

describe('TimelinePage', () => {
  beforeEach(() => {
    mocks.getCoins.mockReset()
    mocks.getCoins.mockResolvedValue({ data: { coins: ITEMS } })
    route.query = {}
    replace.mockReset()
  })

  it('shows all the coins, or all the banknotes, never both', async () => {
    const wrapper = mountPage()
    await flushPromises()

    const select = wrapper.get<HTMLSelectElement>('[data-testid="timeline-kind"]')
    expect(select.findAll('option').map((option) => option.text())).toEqual(['All Coins', 'All Banknotes'])
    expect(wrapper.text()).toContain('2 euro 2025 – Erasmus')
    expect(wrapper.text()).not.toContain('Chapa 13')
    expect(wrapper.text()).not.toContain('Wanted coin')
    expect(wrapper.text()).toContain('Coins')
    expect(wrapper.text()).toContain('1 coin')

    await select.setValue('banknote')
    const text = wrapper.text()
    expect(text).not.toContain('Erasmus')
    // Newest first, in one month.
    expect(text.indexOf('Antero')).toBeLessThan(text.indexOf('Chapa 13'))
    expect(text).toContain('Banknotes')
    expect(text).toContain('2 banknotes')
    expect(text).toMatch(/65[.,]00/)
  })

  it('shows one year of purchase, kept in the address', async () => {
    mocks.getCoins.mockResolvedValue({ data: { coins: [
      ...ITEMS,
      item({ id: 5, name: '1 euro 2024 – Portugal', purchaseDate: '2025-03-01', purchasePrice: 2 }),
      item({ id: 6, name: '50 cêntimos 2023 – Espanha', purchaseDate: '2025-11-05', purchasePrice: 1 }),
    ] } })
    const wrapper = mountPage()
    await flushPromises()
    const years = wrapper.get<HTMLSelectElement>('[data-testid="timeline-year"]')
    expect(years.attributes('aria-label')).toBe('Purchase year')
    // The coins' years, newest first, with how many were bought in each.
    expect(years.findAll('option').map((option) => option.text())).toEqual(['All Years', '2026 (1)', '2025 (2)'])
    expect(wrapper.text()).toContain('2025–2026')

    await years.setValue('2025')
    const text = wrapper.text()
    expect(text).not.toContain('Erasmus')
    expect(text.indexOf('50 cêntimos 2023')).toBeLessThan(text.indexOf('1 euro 2024'))
    expect(text).toMatch(/3[.,]00/)
    expect(replace).toHaveBeenLastCalledWith({ query: { year: '2025' } })

    // No banknote was bought in 2025: all their years.
    await wrapper.get('[data-testid="timeline-kind"]').setValue('banknote')
    await flushPromises()
    expect(years.element.value).toBe('')
    expect(wrapper.text()).toContain('2 banknotes')
    expect(replace).toHaveBeenLastCalledWith({ query: { kind: 'banknote' } })
  })

  it('opens at the year and kind of its address, or every year for one with none bought', async () => {
    route.query = { kind: 'banknote', year: '2026' }
    const wrapper = mountPage()
    await flushPromises()
    expect(wrapper.get<HTMLSelectElement>('[data-testid="timeline-kind"]').element.value).toBe('banknote')
    expect(wrapper.get<HTMLSelectElement>('[data-testid="timeline-year"]').element.value).toBe('2026')
    expect(wrapper.text()).toContain('Antero')
    expect(replace).not.toHaveBeenCalled()

    route.query = { year: '1999' }
    const old = mountPage()
    await flushPromises()
    expect(old.get<HTMLSelectElement>('[data-testid="timeline-year"]').element.value).toBe('')
    expect(old.text()).toContain('Erasmus')
  })

  it('says so when no banknote has a purchase date', async () => {
    mocks.getCoins.mockResolvedValue({ data: { coins: [ITEMS[0]] } })
    const wrapper = mountPage()
    await flushPromises()

    await wrapper.get('[data-testid="timeline-kind"]').setValue('banknote')
    expect(wrapper.text()).toContain('Add purchase dates to your banknotes to see them on the timeline.')
  })
})

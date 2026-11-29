import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import StatsExtinctPage from '@/pages/StatsExtinctPage.vue'
import { setLocale } from '@/i18n'
import type { ExtinctCountriesReport } from '@/api/client'

const mocks = vi.hoisted(() => ({
  getExtinctCountries: vi.fn(),
  openGallery: vi.fn(),
  push: vi.fn(),
  replace: vi.fn(),
  route: { query: {} as Record<string, string> },
}))
vi.mock('@/api/client', () => ({ getExtinctCountries: mocks.getExtinctCountries }))
vi.mock('@/composables/useOpenGallery', () => ({ useOpenGallery: () => mocks.openGallery }))
vi.mock('vue-router', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-router')>(),
  useRoute: () => mocks.route,
  useRouter: () => ({ push: mocks.push, replace: mocks.replace }),
}))

const REPORT: ExtinctCountriesReport = {
  owned: 2,
  total: 4,
  groups: [
    { group: 'twentieth', owned: 1, total: 2 },
    { group: 'empires', owned: 0, total: 1 },
    { group: 'colonies', owned: 1, total: 1 },
  ],
  countries: [
    { key: 'yugoslavia', name: 'Jugoslávia', group: 'twentieth', from: 1918, to: 2003, today: ['RS', 'HR'], flag: 'Jugoslávia', coins: 0, wishlist: 1 },
    { key: 'ussr', name: 'União Soviética', group: 'twentieth', from: 1922, to: 1991, today: ['RU', 'UA'], flag: 'União Soviética', coins: 3, wishlist: 0 },
    { key: 'baden', name: 'Baden', group: 'empires', from: 1806, to: 1918, today: ['DE'], coins: 0, wishlist: 0 },
    { key: 'portuguese-angola', name: 'Angola Portuguesa', group: 'colonies', from: 1575, to: 1975, today: ['AO'], flag: 'Portugal', coins: 1, wishlist: 0 },
  ],
}

function mountPage() {
  return mount(StatsExtinctPage, {
    global: { stubs: { PullToRefresh: { template: '<div><slot /></div>' }, DesktopPageContext: { template: '<div><slot /></div>' } } },
  })
}

function names(wrapper: ReturnType<typeof mountPage>): string[] {
  return wrapper.findAll('[data-testid="extinct-name"]').map((node) => node.text())
}

describe('StatsExtinctPage', () => {
  beforeEach(() => {
    setLocale('pt-PT')
    vi.clearAllMocks()
    mocks.route.query = {}
    mocks.getExtinctCountries.mockResolvedValue({ data: REPORT })
  })

  it('counts the countries the collection has, in all and by group, and lists each by group with its years, today and coins', async () => {
    const wrapper = mountPage()
    await flushPromises()

    expect(mocks.getExtinctCountries).toHaveBeenCalledWith('coin')
    const total = wrapper.get('[data-testid="extinct-total"]')
    expect(total.text()).toContain('2 / 4')
    expect(total.text()).toContain('Faltam 2')
    expect(wrapper.get('[data-testid="extinct-percent"]').text()).toMatch(/50\s?%/)
    expect(wrapper.get('[data-testid="extinct-group-colonies"]').text()).toContain('Colónias')

    // The groups in order, their countries by name.
    expect(wrapper.findAll('[data-testid="extinct-section"] h2').map((node) => node.text().split(' ·')[0])).toEqual(['Século XX', 'Impérios e estados antigos', 'Colónias'])
    expect(names(wrapper)).toEqual(['Jugoslávia', 'União Soviética', 'Baden', 'Angola (colónia)'])
    const rows = wrapper.findAll('[data-testid="extinct-country"]')
    expect(rows[0]!.text()).toContain('1918–2003')
    expect(rows[0]!.get('[data-testid="extinct-today"]').text()).toBe('Hoje: 🇷🇸 🇭🇷')
    expect(rows[0]!.get('[data-testid="extinct-wishlist"]').text()).toBe('Na lista de desejos')
    expect(rows[2]!.get('[data-testid="extinct-missing"]').text()).toBe('Em falta')
    // A drawing for the USSR, the flag a colony flew, none for Baden.
    expect(rows[1]!.find('[data-testid="country-flag-image"]').exists()).toBe(true)
    expect(rows[3]!.get('[data-testid="extinct-flag"]').text()).toBe('🇵🇹')
    expect(rows[2]!.find('[data-testid="country-flag-image"]').exists()).toBe(false)

    // A country's coins open in the gallery, of that country alone.
    await rows[1]!.get('[data-testid="extinct-coins"]').trigger('click')
    expect(rows[1]!.get('[data-testid="extinct-coins"]').text()).toBe('3 moedas')
    expect(mocks.openGallery).toHaveBeenCalledWith({ country: '@extinct:ussr' })
  })

  it('shows only a group, what the collection has or lacks, or the countries searched for', async () => {
    const wrapper = mountPage()
    await flushPromises()

    await wrapper.get('[data-testid="extinct-group-twentieth"]').trigger('click')
    expect(names(wrapper)).toEqual(['Jugoslávia', 'União Soviética'])
    expect(wrapper.get('[data-testid="extinct-show-missing"]').text()).toBe('Em falta · 1')
    await wrapper.get('[data-testid="extinct-show-missing"]').trigger('click')
    expect(names(wrapper)).toEqual(['Jugoslávia'])

    // The total's card shows every group again, as the group's card a second time.
    expect(wrapper.get('[data-testid="extinct-total"]').attributes('aria-pressed')).toBe('false')
    await wrapper.get('[data-testid="extinct-total"]').trigger('click')
    expect(wrapper.get('[data-testid="extinct-total"]').attributes('aria-pressed')).toBe('true')
    expect(wrapper.get('[data-testid="extinct-group-twentieth"]').attributes('aria-pressed')).toBe('false')
    expect(names(wrapper)).toEqual(['Jugoslávia', 'Baden'])
    await wrapper.get('[data-testid="extinct-group-empires"]').trigger('click')
    expect(names(wrapper)).toEqual(['Baden'])
    await wrapper.get('[data-testid="extinct-group-empires"]').trigger('click')
    expect(names(wrapper)).toEqual(['Jugoslávia', 'Baden'])
    await wrapper.get('[data-testid="extinct-show-all"]').trigger('click')
    await wrapper.get('[data-testid="extinct-search"]').setValue('angola')
    expect(names(wrapper)).toEqual(['Angola (colónia)'])
    await wrapper.get('[data-testid="extinct-search"]').setValue('atlântida')
    expect(wrapper.get('[data-testid="extinct-nothing"]').text()).toBe('Nenhum país corresponde.')
  })

  it("has the banknotes' countries in a tab of their own, kept in the address, which open in the banknotes' gallery", async () => {
    const banknotes: ExtinctCountriesReport = {
      ...REPORT,
      owned: 1,
      countries: REPORT.countries.map((country) => ({ ...country, coins: country.key === 'yugoslavia' ? 2 : 0, wishlist: 0 })),
    }
    mocks.getExtinctCountries.mockImplementation((kind: string) => Promise.resolve({ data: kind === 'banknote' ? banknotes : REPORT }))
    const wrapper = mountPage()
    await flushPromises()
    expect(wrapper.get('[data-testid="extinct-tab-coin"]').attributes('aria-selected')).toBe('true')
    expect(wrapper.get('[data-testid="extinct-tab-banknote"]').text()).toBe('Notas')

    await wrapper.get('[data-testid="extinct-tab-banknote"]').trigger('click')
    await flushPromises()
    expect(mocks.getExtinctCountries).toHaveBeenLastCalledWith('banknote')
    expect(mocks.replace).toHaveBeenLastCalledWith({ query: { kind: 'banknote' } })
    expect(wrapper.get('[data-testid="extinct-total"]').text()).toContain('1 / 4')
    const notes = wrapper.get('[data-testid="extinct-coins"]')
    expect(notes.text()).toBe('2 notas')
    await notes.trigger('click')
    expect(mocks.push).toHaveBeenCalledWith({ name: 'banknotes', query: { extinct: 'yugoslavia' } })

    // Back to the coins: read once already, not asked again.
    await wrapper.get('[data-testid="extinct-tab-coin"]').trigger('click')
    await flushPromises()
    expect(mocks.getExtinctCountries).toHaveBeenCalledTimes(2)
    expect(mocks.replace).toHaveBeenLastCalledWith({ query: {} })
    expect(wrapper.get('[data-testid="extinct-total"]').text()).toContain('2 / 4')
  })

  it("opens on the banknotes' tab when the address asks for it", async () => {
    mocks.route.query = { kind: 'banknote' }
    const wrapper = mountPage()
    await flushPromises()
    expect(mocks.getExtinctCountries).toHaveBeenCalledWith('banknote')
    expect(wrapper.get('[data-testid="extinct-tab-banknote"]').attributes('aria-selected')).toBe('true')
  })

  it('says when the countries could not be loaded, and tries again', async () => {
    mocks.getExtinctCountries.mockRejectedValueOnce(new Error('offline'))
    const wrapper = mountPage()
    await flushPromises()
    expect(wrapper.get('[data-testid="extinct-failed"]').text()).toContain('Não foi possível carregar os países extintos.')
    await wrapper.get('[data-testid="extinct-failed"] button').trigger('click')
    await flushPromises()
    expect(names(wrapper)).toHaveLength(4)
  })
})

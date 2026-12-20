import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent, h } from 'vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useToast } from '@/composables/useToast'
import BanknotesPage from '../BanknotesPage.vue'
import { setLocale } from '@/i18n'
import { coinVocabulary, resetCoinVocabulary } from '@/i18n/coinVocabulary'
import type { Coin } from '@/types'
import { useFloatingButtons } from '@/composables/useFloatingButtons'

const mocks = vi.hoisted(() => ({
  getCoins: vi.fn(),
  getCoinCountries: vi.fn(),
  replace: vi.fn(),
  route: { query: {} as Record<string, string> },
  bulkAction: vi.fn(),
  getSets: vi.fn(),
  getCollectionSummary: vi.fn(),
  getCoinEras: vi.fn(),
  getCoinDenominations: vi.fn(),
  getCoinIds: vi.fn(),
  confirm: vi.fn(),
  alert: vi.fn(),
  mobile: false,
}))

vi.mock('@/composables/useLayout', async () => {
  const { ref } = await import('vue')
  return { useLayout: () => ({ isMobile: ref(mocks.mobile) }) }
})

vi.mock('@/composables/useDialog', () => ({ useDialog: () => ({ showConfirm: mocks.confirm, showAlert: mocks.alert }) }))

vi.mock('vue-router', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-router')>(),
  useRoute: () => mocks.route,
  useRouter: () => ({ replace: mocks.replace }),
}))

vi.mock('@/api/client', () => ({
  getCoins: mocks.getCoins,
  getCoinCountries: mocks.getCoinCountries,
  bulkAction: mocks.bulkAction,
  newBulkUndoKey: () => 'change-1',
  undoBulkAction: vi.fn(),
  getSets: mocks.getSets,
  getCollectionSummary: mocks.getCollectionSummary,
  getCoinEras: mocks.getCoinEras,
  getCoinDenominations: mocks.getCoinDenominations,
  getCoinIds: mocks.getCoinIds,
}))
vi.mock('@/components/CoinCard.vue', () => ({
  default: defineComponent({
    props: { coin: { type: Object, required: true }, selectable: Boolean, selected: Boolean },
    emits: ['toggle-select'],
    setup: (props, { emit }) => () => h('article', {
      'data-testid': 'card', 'data-selectable': String(props.selectable), 'data-selected': String(props.selected),
      onClick: () => emit('toggle-select', (props.coin as Coin).id),
    }, (props.coin as Coin).name),
  }),
}))
vi.mock('@/components/collection/CoinListTable.vue', () => ({
  default: defineComponent({
    props: { coins: { type: Array, required: true }, showPresentation: { type: Boolean, default: true } },
    setup: (props) => () => h('table', { 'data-testid': 'list', 'data-presentation': String(props.showPresentation) }, `${props.coins.length}`),
  }),
}))

const RouterLinkStub = defineComponent({
  props: { to: { type: String, required: true } },
  setup: (props, { slots }) => () => h('a', { href: props.to }, slots.default?.()),
})

function banknote(id: number, name: string, country = 'Portugal', extra: Partial<Coin> = {}): Coin {
  return { id, name, kind: 'banknote', country, images: [], ...extra } as unknown as Coin
}

function mountPage(stubs: Record<string, unknown> = {}) {
  return mount(BanknotesPage, { global: { stubs: { RouterLink: RouterLinkStub, 'router-link': RouterLinkStub, ...stubs } } })
}

describe('BanknotesPage', () => {
  beforeEach(() => {
    setLocale('pt-PT')
    localStorage.clear()
    mocks.route.query = {}
    mocks.getCoins.mockResolvedValue({ data: { coins: [banknote(1, '1000 escudos'), banknote(2, '500 escudos')], total: 2 } })
    mocks.getCoinCountries.mockResolvedValue({ data: [{ country: 'Portugal', count: 2 }] })
    mocks.getCollectionSummary.mockResolvedValue({ data: { classifications: [] } })
    mocks.getCoinEras.mockResolvedValue({ data: [{ era: 'modern', count: 2 }] })
    mocks.getCoinDenominations.mockResolvedValue({ data: [{ denomination: '500 Escudos', count: 1 }] })
  })

  afterEach(() => {
    resetCoinVocabulary()
    vi.clearAllMocks()
    vi.useRealTimers()
    mocks.mobile = false
  })

  it('lists only banknotes of the collection, without the numbers of the Collection page', async () => {
    const wrapper = mountPage()
    await flushPromises()

    expect(mocks.getCoins).toHaveBeenCalledWith(expect.objectContaining({ kind: 'banknote', wishlist: 'false', page: 1, limit: 100, sort: 'updated_at', order: 'desc' }))
    expect(mocks.getCoinCountries).toHaveBeenCalledWith('banknote')
    expect(wrapper.findAll('[data-testid="card"]').map((card) => card.text())).toEqual(['1000 escudos', '500 escudos'])
    expect(wrapper.find('[data-testid="banknotes-kpi-banknotes"]').exists()).toBe(false)
    // Adding a banknote is the app's floating +, the page's only (it offers a coin or a banknote anywhere).
    expect(wrapper.find('[data-testid="banknotes-add"]').exists()).toBe(false)
    expect(useFloatingButtons().pageOption.value).toBeNull()
    expect(wrapper.get('h1').text()).toBe('Galeria de notas')
  })

  it('filters by country and search, and remembers the list layout', async () => {
    vi.useFakeTimers()
    const wrapper = mountPage()
    await flushPromises()

    await wrapper.get('[data-testid="banknotes-country"]').trigger('click')
    const options = [...document.querySelectorAll<HTMLElement>('[data-testid="country-select-option"]')]
    expect(options.map((option) => option.textContent?.trim())).toEqual(['Todos os países', '🇵🇹Portugal (2)'])
    options[1]!.click()
    await flushPromises()
    expect(mocks.getCoins).toHaveBeenLastCalledWith(expect.objectContaining({ kind: 'banknote', country: 'Portugal' }))

    await wrapper.get('input[type="text"]').setValue('escudos')
    vi.advanceTimersByTime(300)
    await flushPromises()
    expect(mocks.getCoins).toHaveBeenLastCalledWith(expect.objectContaining({ search: 'escudos', country: 'Portugal' }))

    const listButton = wrapper.findAll('button').find((button) => button.text() === 'Lista')!
    await listButton.trigger('click')
    expect(wrapper.find('[data-testid="list"]').exists()).toBe(true)
    expect(localStorage.getItem('banknotes:layout')).toBe('list')
  })

  it('keeps the search and filters in a column beside the banknotes, in sight while they scroll, as the coin gallery', async () => {
    const wrapper = mountPage()
    await flushPromises()

    expect(wrapper.get('[data-testid="banknotes-layout-columns"]').classes()).toContain('grid')
    const card = wrapper.get('[data-testid="banknotes-search-card"]')
    expect(card.element.tagName).toBe('ASIDE')
    expect(card.classes()).toEqual(expect.arrayContaining(['sticky', 'top-[76px]', 'flex-col', 'overflow-y-auto']))
    expect(card.find('input[type="text"]').exists()).toBe(true)
    expect(card.find('[data-testid="banknotes-country"]').exists()).toBe(true)
    // The filters one under another.
    expect(card.get('[data-testid="banknotes-filters"]').classes()).toContain('flex-col')
  })

  it("shows only those without a grade when opened from the statistics', until the filter is removed", async () => {
    mocks.route.query = { ungraded: 'true' }
    const wrapper = mountPage()
    await flushPromises()

    expect(mocks.getCoins).toHaveBeenLastCalledWith(expect.objectContaining({ kind: 'banknote', ungraded: 'true' }))
    const chip = wrapper.get('[data-testid="banknotes-filter-ungraded"]')
    expect(chip.text()).toBe('Só sem estado de conservação')

    await chip.trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="banknotes-filter-ungraded"]').exists()).toBe(false)
    expect(mocks.getCoins).toHaveBeenLastCalledWith(expect.not.objectContaining({ ungraded: 'true' }))
    expect(mocks.replace).toHaveBeenLastCalledWith({ query: {} })
  })

  it("shows only those of a period of a country, or a ruler's, when opened from the statistics", async () => {
    mocks.route.query = { country: 'Portugal', period: 'República Portuguesa 1910–1969', search: 'Carmona' }
    const wrapper = mountPage()
    await flushPromises()

    expect(mocks.getCoins).toHaveBeenLastCalledWith(expect.objectContaining({ kind: 'banknote', country: 'Portugal', period: 'República Portuguesa 1910–1969', search: 'Carmona' }))
    const chip = wrapper.get('[data-testid="banknotes-filter-period"]')
    expect(chip.text()).toBe('República Portuguesa 1910–1969')

    await chip.trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="banknotes-filter-period"]').exists()).toBe(false)
    expect(mocks.getCoins).toHaveBeenLastCalledWith(expect.objectContaining({ country: 'Portugal', period: undefined }))
    expect(mocks.replace).toHaveBeenLastCalledWith({ query: { country: 'Portugal', search: 'Carmona' } })
  })

  it("says there is none yet, adding the first being the app's floating +", async () => {
    mocks.getCoins.mockResolvedValue({ data: { coins: [], total: 0 } })
    const wrapper = mountPage()
    await flushPromises()

    const empty = wrapper.get('[data-testid="banknotes-empty"]')
    expect(empty.text()).toContain('Ainda não tem notas de banco')
    expect(empty.find('a').exists()).toBe(false)
  })

  it("shows only the duplicates to trade when opened from the Collection page's, until the filter is removed", async () => {
    mocks.route.query = { repeated: 'true' }
    const wrapper = mountPage()
    await flushPromises()

    expect(mocks.getCoins).toHaveBeenLastCalledWith(expect.objectContaining({ kind: 'banknote', repeated: 'true' }))
    const chip = wrapper.get('[data-testid="banknotes-filter-repeated"]')
    expect(chip.text()).toBe('Só repetidas para troca')
    await chip.trigger('click')
    await flushPromises()
    expect(mocks.replace).toHaveBeenCalledWith({ query: {} })
    expect(mocks.getCoins).toHaveBeenLastCalledWith(expect.objectContaining({ repeated: undefined }))
    expect(wrapper.find('[data-testid="banknotes-filter-repeated"]').exists()).toBe(false)
  })

  it("shows only those on the trade list when opened from the trade list's link, or chosen among the filters", async () => {
    mocks.route.query = { trade: 'true' }
    const wrapper = mountPage()
    await flushPromises()

    expect(mocks.getCoins).toHaveBeenLastCalledWith(expect.objectContaining({ kind: 'banknote', trade: 'true' }))
    const chip = wrapper.get('[data-testid="banknotes-filter-trade"]')
    expect(chip.text()).toBe('Só na lista de trocas')
    expect((wrapper.get('[data-testid="banknotes-trade-filter"] input').element as HTMLInputElement).checked).toBe(true)
    await chip.trigger('click')
    await flushPromises()
    expect(mocks.replace).toHaveBeenCalledWith({ query: {} })
    expect(mocks.getCoins).toHaveBeenLastCalledWith(expect.objectContaining({ trade: undefined }))

    await wrapper.get('[data-testid="banknotes-trade-filter"] input').setValue(true)
    await flushPromises()
    expect(mocks.getCoins).toHaveBeenLastCalledWith(expect.objectContaining({ trade: 'true' }))
  })

  it('selects every banknote of the search past those loaded', async () => {
    mocks.getCoins.mockResolvedValue({ data: { coins: [banknote(1, '1000 escudos'), banknote(2, '500 escudos')], total: 2300 } })
    mocks.getCoinIds.mockResolvedValue({ data: { ids: [1, 2, 3, 4], total: 4 } })
    const wrapper = mountPage()
    await flushPromises()
    await wrapper.get('[data-testid="banknotes-select"]').trigger('click')
    await flushPromises()

    const bar = wrapper.get('[data-testid="banknotes-select-bar"]')
    expect(bar.findAll('button').map((button) => button.text())).toEqual(['Selecionar esta página', 'Selecionar as 2300 notas', 'Desmarcar tudo'])
    await wrapper.get('[data-testid="banknotes-select-search"]').trigger('click')
    await flushPromises()
    expect(mocks.getCoinIds).toHaveBeenCalledWith(expect.objectContaining({ kind: 'banknote', wishlist: 'false' }))
    expect(wrapper.get('[data-testid="banknotes-selected-count"]').text()).toBe('4 selecionadas')
  })

  it("shows only those still legal tender, or no longer, when opened from the overview's, until the filter is removed", async () => {
    mocks.route.query = { circulation: 'demonetized' }
    const wrapper = mountPage()
    await flushPromises()

    expect(mocks.getCoins).toHaveBeenLastCalledWith(expect.objectContaining({ kind: 'banknote', circulation: 'demonetized' }))
    const chip = wrapper.get('[data-testid="banknotes-filter-circulation"]')
    expect(chip.text()).toBe('Só notas desmonetizadas')
    await chip.trigger('click')
    await flushPromises()
    expect(mocks.replace).toHaveBeenCalledWith({ query: {} })
    expect(mocks.getCoins).toHaveBeenLastCalledWith(expect.objectContaining({ circulation: undefined }))
    expect(wrapper.find('[data-testid="banknotes-filter-circulation"]').exists()).toBe(false)
  })

  it('shows only the banknotes of a country that no longer exists when opened from its page, until another country is chosen', async () => {
    mocks.route.query = { extinct: 'ussr' }
    const wrapper = mountPage()
    await flushPromises()
    expect(mocks.getCoins).toHaveBeenLastCalledWith(expect.objectContaining({ kind: 'banknote', extinct: 'ussr', country: undefined }))

    // The country's menu names it, and offers the others.
    await wrapper.get('[data-testid="banknotes-country"]').trigger('click')
    const options = [...document.querySelectorAll<HTMLElement>('[data-testid="country-select-option"]')]
    expect(options.map((option) => option.textContent?.trim())).toEqual(['Todos os países', 'União Soviética', '🇵🇹Portugal (2)'])
    options[2]!.click()
    await flushPromises()
    expect(mocks.getCoins).toHaveBeenLastCalledWith(expect.objectContaining({ country: 'Portugal', extinct: undefined }))
    expect(mocks.replace).toHaveBeenLastCalledWith({ query: {} })
  })

  it("offers the banknotes of every country that no longer exists among the countries' P's", async () => {
    mocks.getCoinCountries.mockResolvedValue({ data: [{ country: 'Angola', count: 2 }, { country: 'Países Baixos', count: 1 }, { country: 'Portugal', count: 5 }, { country: 'União Soviética', count: 1 }] })
    mocks.getCollectionSummary.mockResolvedValue({ data: { classifications: [], extinctCountries: 1 } })
    const wrapper = mountPage()
    await flushPromises()

    await wrapper.get('[data-testid="banknotes-country"]').trigger('click')
    const options = [...document.querySelectorAll<HTMLElement>('[data-testid="country-select-option"]')]
    expect(options.map((option) => option.textContent?.replace(/\s+/g, ' ').trim())).toEqual([
      'Todos os países', '🇦🇴Angola (2)', '🇳🇱Países Baixos (1)', 'Países extintos (1)', '🇵🇹Portugal (5)', 'União Soviética (1)',
    ])
    options[3]!.click()
    await flushPromises()
    expect(mocks.getCoins).toHaveBeenLastCalledWith(expect.objectContaining({ kind: 'banknote', extinct: 'true', country: undefined }))
    expect(wrapper.get('[data-testid="banknotes-country"]').text()).toBe('Países extintos (1)')
  })

  it('turns every filter off at once, those the address brought too, keeping the search', async () => {
    mocks.route.query = { repeated: 'true', ungraded: 'true', from: 'overview' }
    const wrapper = mountPage()
    await flushPromises()
    expect(mocks.getCoins).toHaveBeenLastCalledWith(expect.objectContaining({ repeated: 'true', ungraded: 'true' }))

    await wrapper.get('[data-testid="banknotes-search-card"] input').setValue('escudos')
    const clear = wrapper.get('[data-testid="banknotes-search-card"] [data-testid="clear-filters"]')
    expect(clear.text()).toBe('Limpar filtros')
    await clear.trigger('click')
    await flushPromises()
    await vi.waitFor(() => expect(mocks.getCoins).toHaveBeenLastCalledWith(expect.objectContaining({ repeated: undefined, ungraded: undefined, search: 'escudos' })))
    expect(mocks.replace).toHaveBeenLastCalledWith({ query: { from: 'overview' } })
    expect(wrapper.find('[data-testid="banknotes-filter-repeated"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="clear-filters"]').exists()).toBe(false)
    // Its search's pending reload goes with it.
    wrapper.unmount()
  })

  it('shows the banknotes country by country, every page of them, and the list without presentation', async () => {
    const first = Array.from({ length: 100 }, (_, index) => banknote(index + 1, `Nota ${index + 1}`, index % 2 ? 'Angola' : 'Portugal'))
    mocks.getCoins
      .mockResolvedValueOnce({ data: { coins: first, total: 102 } })
      .mockResolvedValueOnce({ data: { coins: [banknote(101, 'Sem país', ''), banknote(102, '50 Dólares', 'Estados Unidos')], total: 102 } })
    const wrapper = mountPage()
    await flushPromises()

    expect(mocks.getCoins).toHaveBeenNthCalledWith(2, expect.objectContaining({ page: 2, limit: 100 }))
    const groups = wrapper.findAll('[data-testid="banknotes-group"]')
    expect(groups.map((group) => group.get('h2').text().replace(/\s+/g, ' '))).toEqual([
      '🇦🇴 Angola 50 notas', '🇺🇸 Estados Unidos 1 nota', '🇵🇹 Portugal 50 notas', 'Sem país 1 nota',
    ])
    expect(groups[1]!.findAll('[data-testid="card"]').map((card) => card.text())).toEqual(['50 Dólares'])

    await wrapper.findAll('button').find((button) => button.text() === 'Lista')!.trigger('click')
    expect(wrapper.findAll('[data-testid="list"]').map((list) => list.attributes('data-presentation'))).toEqual(['false', 'false', 'false', 'false'])
  })

  it('gives every banknote selected one grade or one theme', async () => {
    mocks.getSets.mockResolvedValue({ data: { sets: [] } })
    mocks.bulkAction.mockResolvedValue({ affected: 2, undoable: false })
    const wrapper = mountPage()
    await flushPromises()
    await wrapper.get('[data-testid="banknotes-select"]').trigger('click')
    await wrapper.findAll('[data-testid="banknotes-select-bar"] button').find((button) => button.text() === 'Selecionar tudo')!.trigger('click')

    await wrapper.get('[data-testid="bulk-grade"]').trigger('click')
    const picker = wrapper.findComponent({ name: 'BulkValuePickerModal' })
    expect(picker.props('open')).toBe(true)
    expect(picker.props('title')).toBe('Grau de 2 notas')
    expect((picker.props('options') as Array<{ value: string }>).map((option) => option.value)).toContain('P')
    picker.vm.$emit('select', 'VF')
    await flushPromises()

    expect(mocks.bulkAction).toHaveBeenCalledWith([1, 2], 'grade', { value: 'VF', undoKey: 'change-1' })
    expect(wrapper.find('[data-testid="banknotes-select-bar"]').exists()).toBe(false)
    // Said in a toast; nothing kept to undo, so no «Anular».
    const { toasts } = useToast()
    expect(toasts.value.at(-1)).toMatchObject({ message: expect.stringMatching(/^2 notas alteradas \(Grau: VF/), kind: 'success' })
    expect(toasts.value.at(-1)!.action).toBeUndefined()
    mocks.bulkAction.mockResolvedValue({ affected: 2, undoable: true })

    await wrapper.get('[data-testid="banknotes-select"]').trigger('click')
    await wrapper.findAll('[data-testid="banknotes-select-bar"] button').find((button) => button.text() === 'Selecionar tudo')!.trigger('click')
    await wrapper.get('[data-testid="bulk-theme"]').trigger('click')
    expect(wrapper.findComponent({ name: 'BulkValuePickerModal' }).props('unsetLabel')).toBe('Sem tema')
    wrapper.findComponent({ name: 'BulkValuePickerModal' }).vm.$emit('select', '')
    await flushPromises()

    expect(mocks.bulkAction).toHaveBeenLastCalledWith([1, 2], 'theme', { value: '', undoKey: 'change-1' })
    expect(toasts.value.at(-1)).toMatchObject({ message: '2 notas alteradas (Tema: Sem tema)', action: { label: 'Anular' } })
    toasts.value = []
  })

  it('asks before changing 20 banknotes or more at once, saying the change', async () => {
    const many = Array.from({ length: 25 }, (_, index) => banknote(index + 1, `Nota ${index + 1}`))
    mocks.getCoins.mockResolvedValue({ data: { coins: many, total: 25 } })
    mocks.getSets.mockResolvedValue({ data: { sets: [{ id: 3, name: 'Notas de Portugal', color: '#c9a84c', setType: 'standard' }] } })
    mocks.bulkAction.mockResolvedValue({ affected: 25, undoable: false })
    mocks.confirm.mockResolvedValueOnce(false).mockResolvedValueOnce(true).mockResolvedValueOnce(false)
    const wrapper = mountPage()
    await flushPromises()
    const selectAll = async () => {
      await wrapper.get('[data-testid="banknotes-select"]').trigger('click')
      await flushPromises()
      await wrapper.findAll('[data-testid="banknotes-select-bar"] button').find((button) => button.text() === 'Selecionar tudo')!.trigger('click')
    }
    await selectAll()

    await wrapper.get('[data-testid="bulk-theme"]').trigger('click')
    wrapper.findComponent({ name: 'BulkValuePickerModal' }).vm.$emit('select', 'Sport')
    await flushPromises()
    expect(mocks.confirm).toHaveBeenLastCalledWith('Vai alterar 25 notas de uma vez (Tema: Desporto). Pode anular logo a seguir, no aviso que aparece. Continuar?', { confirmLabel: 'Alterar' })
    // Said no: nothing changes, the selection stays.
    expect(mocks.bulkAction).not.toHaveBeenCalled()
    expect(wrapper.get('[data-testid="banknotes-selected-count"]').text()).toBe('25 selecionadas')

    await wrapper.get('[data-testid="bulk-grade"]').trigger('click')
    wrapper.findComponent({ name: 'BulkValuePickerModal' }).vm.$emit('select', '')
    await flushPromises()
    expect(mocks.confirm).toHaveBeenLastCalledWith('Vai alterar 25 notas de uma vez (Grau: Sem grau). Pode anular logo a seguir, no aviso que aparece. Continuar?', { confirmLabel: 'Alterar' })
    expect(mocks.bulkAction).toHaveBeenCalledWith(many.map((item) => item.id), 'grade', { value: '', undoKey: 'change-1' })

    await selectAll()
    wrapper.findComponent({ name: 'BulkSetPickerModal' }).vm.$emit('select', 3)
    await flushPromises()
    expect(mocks.confirm).toHaveBeenLastCalledWith('Vai alterar 25 notas de uma vez (juntar ao conjunto «Notas de Portugal»). Pode anular logo a seguir, no aviso que aparece. Continuar?', { confirmLabel: 'Alterar' })
    expect(mocks.bulkAction).toHaveBeenCalledTimes(1)
  })

  it('lets go of the banknotes selected once the search or a filter changes, not of those of another page', async () => {
    const wrapper = mountPage()
    await flushPromises()
    await wrapper.get('[data-testid="banknotes-select"]').trigger('click')
    await flushPromises()
    await wrapper.findAll('[data-testid="banknotes-select-bar"] button').find((button) => button.text() === 'Selecionar tudo')!.trigger('click')
    expect(wrapper.get('[data-testid="banknotes-selected-count"]').text()).toBe('2 selecionadas')

    await wrapper.get('[data-testid="banknotes-search-card"] input').setValue('escudos')
    await flushPromises()
    expect(wrapper.get('[data-testid="banknotes-selected-count"]').text()).toBe('0 selecionadas')
    wrapper.unmount()
  })

  it('selects banknotes, every one at once, to add to a set or delete, as in the coin gallery', async () => {
    mocks.getSets.mockResolvedValue({ data: { sets: [{ id: 3, name: 'Notas de Portugal', color: '#c9a84c', setType: 'standard' }, { id: 4, name: 'Catálogo', color: '#fff', setType: 'checklist' }] } })
    mocks.bulkAction.mockResolvedValue({ affected: 0, undoable: false })
    const wrapper = mountPage()
    await flushPromises()
    expect(wrapper.find('[data-testid="banknotes-select-bar"]').exists()).toBe(false)

    await wrapper.get('[data-testid="banknotes-select"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="banknotes-select"]').attributes('aria-pressed')).toBe('true')
    expect(wrapper.findAll('[data-testid="card"]').map((card) => card.attributes('data-selectable'))).toEqual(['true', 'true'])
    await wrapper.findAll('[data-testid="card"]')[1]!.trigger('click')
    expect(wrapper.get('[data-testid="banknotes-selected-count"]').text()).toBe('1 selecionada')
    await wrapper.findAll('[data-testid="banknotes-select-bar"] button').find((button) => button.text() === 'Selecionar tudo')!.trigger('click')
    expect(wrapper.text()).toContain('2 notas selecionadas')

    // Only the standard sets, as in the coin gallery.
    const picker = wrapper.findComponent({ name: 'BulkSetPickerModal' })
    expect((picker.props('sets') as Array<{ id: number }>).map((set) => set.id)).toEqual([3])
    picker.vm.$emit('select', 3)
    await flushPromises()
    expect(mocks.bulkAction).toHaveBeenCalledWith([1, 2], 'set', { setId: 3, undoKey: 'change-1' })
    expect(wrapper.find('[data-testid="banknotes-select-bar"]').exists()).toBe(false)

    // Deleted after confirming; not when the user says no.
    await wrapper.get('[data-testid="banknotes-select"]').trigger('click')
    await wrapper.findAll('[data-testid="banknotes-select-bar"] button').find((button) => button.text() === 'Selecionar tudo')!.trigger('click')
    mocks.confirm.mockResolvedValueOnce(false).mockResolvedValueOnce(true)
    const remove = () => wrapper.findAll('button').find((button) => button.text() === 'Eliminar')!
    await remove().trigger('click')
    await flushPromises()
    expect(mocks.bulkAction).toHaveBeenCalledTimes(1)
    await remove().trigger('click')
    await flushPromises()
    expect(mocks.confirm).toHaveBeenLastCalledWith('Eliminar 2 notas? Esta ação não pode ser anulada.', expect.objectContaining({ variant: 'danger' }))
    expect(mocks.bulkAction).toHaveBeenLastCalledWith([1, 2], 'delete')
    expect(wrapper.find('[data-testid="banknotes-select-bar"]').exists()).toBe(false)
  })

  it('views all the banknotes, or by country, monetary system, year or rarity, and remembers the choice', async () => {
    mocks.getCoins.mockResolvedValue({ data: { coins: [
      banknote(1, '20 Escudos 1971', 'Portugal', { year: 1971, rarity: 'common', monetarySystem: 'Escudo (1911-2001)' }),
      banknote(2, '100 Escudos 1972', 'Angola', { year: 1972, rarity: 'scarce', monetarySystem: 'Escudo (1958-1977)' }),
      banknote(3, '20 Escudos 1978', 'Portugal', { year: 1978, rarity: 'common', monetarySystem: 'Escudo (1911-2001)' }),
    ], total: 3 } })
    const wrapper = mountPage()
    await flushPromises()
    const headings = () => wrapper.findAll('[data-testid="banknotes-group"] h2').map((heading) => heading.text().replace(/\s+/g, ' '))

    const groupBy = wrapper.get('[data-testid="banknotes-group-by"]')
    expect(groupBy.findAll('option').map((option) => option.text())).toEqual(['Todas as notas', 'País', 'Sistema monetário', 'Ano', 'Raridade'])
    expect(headings()).toEqual(['🇦🇴 Angola 1 nota', '🇵🇹 Portugal 2 notas'])

    // All of them in one list, in the order asked for, without groups.
    await groupBy.setValue('none')
    expect(headings()).toEqual([])
    const sections = wrapper.findAll('[data-testid="banknotes-group"]')
    expect(sections).toHaveLength(1)
    expect(sections[0]!.attributes('aria-label')).toBe('Todas as notas')
    expect(sections[0]!.text()).toContain('20 Escudos 1971')
    expect(sections[0]!.text()).toContain('100 Escudos 1972')
    expect(localStorage.getItem('banknotes:groupBy')).toBe('none')

    await groupBy.setValue('monetarySystem')
    expect(headings()).toEqual(['Escudo (1911-2001) 2 notas', 'Escudo (1958-1977) 1 nota'])

    await groupBy.setValue('year')
    expect(headings()).toEqual(['1971 1 nota', '1972 1 nota', '1978 1 nota'])
    expect(wrapper.find('[data-testid="group-flag"]').exists()).toBe(false)
    expect(localStorage.getItem('banknotes:groupBy')).toBe('year')

    await groupBy.setValue('rarity')
    expect(headings()).toEqual(['Comum 2 notas', 'Escassa 1 nota'])
    // The banknotes are asked for once: grouping is done here.
    expect(mocks.getCoins).toHaveBeenCalledTimes(1)
  })

  it('puts first the group of the banknote the order chosen puts first, the groups in their own order otherwise', async () => {
    const byUpdate = [banknote(1, '20 Escudos', 'Portugal'), banknote(2, '100 Kwanzas', 'Angola'), banknote(3, '5 Dólares', 'Estados Unidos')]
    // The dearest first: the United States' and Portugal's before Angola's.
    const byPrice = [banknote(3, '5 Dólares', 'Estados Unidos'), banknote(1, '20 Escudos', 'Portugal'), banknote(2, '100 Kwanzas', 'Angola')]
    mocks.getCoins.mockImplementation(({ sort }: { sort: string }) =>
      Promise.resolve({ data: { coins: sort === 'current_value' ? byPrice : byUpdate, total: 3 } }))
    const wrapper = mountPage()
    await flushPromises()
    const headings = () => wrapper.findAll('[data-testid="banknotes-group"] h2').map((heading) => heading.text().replace(/\s+/g, ' '))
    expect(headings()).toEqual(['🇦🇴 Angola 1 nota', '🇺🇸 Estados Unidos 1 nota', '🇵🇹 Portugal 1 nota'])

    await wrapper.get('[data-testid="banknotes-sort"]').setValue('current_value_desc')
    await flushPromises()
    expect(mocks.getCoins).toHaveBeenLastCalledWith(expect.objectContaining({ sort: 'current_value', order: 'desc' }))
    expect(headings()).toEqual(['🇺🇸 Estados Unidos 1 nota', '🇵🇹 Portugal 1 nota', '🇦🇴 Angola 1 nota'])

    await wrapper.get('[data-testid="banknotes-sort"]').setValue('updated_at_desc')
    await flushPromises()
    expect(headings()).toEqual(['🇦🇴 Angola 1 nota', '🇺🇸 Estados Unidos 1 nota', '🇵🇹 Portugal 1 nota'])
  })

  it("filters by Numista's kind of banknote, offered only when Numista says one", async () => {
    const plain = mountPage()
    await flushPromises()
    expect(mocks.getCollectionSummary).toHaveBeenCalledWith('banknote')
    expect(plain.find('[data-testid="banknotes-classification"]').exists()).toBe(false)

    mocks.getCollectionSummary.mockResolvedValue({ data: { classifications: [
      { key: 'standard', label: 'Cédulas circulantes comuns', count: 12 },
      { key: 'Cédulas de emergência', label: 'Cédulas de emergência', count: 1 },
    ] } })
    const wrapper = mountPage()
    await flushPromises()
    const select = wrapper.get('[data-testid="banknotes-classification"]')
    expect(select.findAll('option').map((option) => option.text())).toEqual(['Todos os tipos', 'Circulantes comuns (12)', 'Cédulas de emergência (1)'])
    await select.setValue('standard')
    await flushPromises()
    expect(mocks.getCoins).toHaveBeenLastCalledWith(expect.objectContaining({ kind: 'banknote', classification: 'standard' }))
  })

  it('on a phone, is laid out as the coin gallery: a floating button opening the search and filters', async () => {
    mocks.mobile = true
    mocks.route.query = { repeated: 'true' }
    // The sheet (BaseModal) renders in place, where the wrapper finds it.
    const wrapper = mountPage({ teleport: true })
    await flushPromises()

    // No title, filters card nor search on top: floating, adding a banknote
    // and the search's button (one filter on).
    expect(wrapper.find('h1').exists()).toBe(false)
    expect(wrapper.find('[data-testid="banknotes-filters"]').exists()).toBe(false)
    expect(wrapper.find('input[type="text"]').exists()).toBe(false)
    const fabs = wrapper.get('[data-testid="gallery-fabs"]')
    expect(fabs.get('[data-testid="gallery-filters-count"]').text()).toBe('1')
    expect(fabs.get('[data-testid="gallery-filters-button"]').attributes('aria-label')).toBe('Pesquisar e filtrar · 1 filtro ativo')
    expect(useFloatingButtons().searchFloating.value).toBe(true)
    expect(wrapper.find('[data-testid="banknotes-filter-repeated"]').exists()).toBe(true)

    // The search, then the filters, in the sheet.
    await wrapper.get('[data-testid="gallery-filters-button"]').trigger('click')
    const sheet = () => wrapper.get('[data-testid="gallery-filters"]')
    expect(sheet().get('h2').text()).toBe('Pesquisa, filtros e vista')
    expect(sheet().get('input[type="text"]').attributes('placeholder')).toBe('Pesquisar notas por nome, país, inscrição…')
    expect(sheet().find('[data-testid="banknotes-filters"]').exists()).toBe(true)
    expect(sheet().get('[data-testid="gallery-filters-done"]').text()).toBe('Ver 2 notas')

    // Every filter off from the sheet, the one the address brought too.
    await sheet().get('[data-testid="gallery-filters-clear"]').trigger('click')
    await flushPromises()
    expect(mocks.replace).toHaveBeenLastCalledWith({ query: {} })
    expect(wrapper.find('[data-testid="gallery-filters-count"]').exists()).toBe(false)
    expect(sheet().get('[data-testid="gallery-filters-clear"]').attributes('disabled')).toBeDefined()

    await sheet().get('[data-testid="banknotes-select"]').trigger('click')
    expect(wrapper.findAll('[data-testid="card"]').map((card) => card.attributes('data-selectable'))).toEqual(['true', 'true'])
    await sheet().findAll('button').find((button) => button.text() === 'Lista')!.trigger('click')
    expect(wrapper.find('[data-testid="list"]').exists()).toBe(true)

    // A search going on is said above the list, to clear it.
    await sheet().get('input[type="text"]').setValue('escudos')
    await sheet().get('[data-testid="gallery-filters-done"]').trigger('click')
    expect(wrapper.find('[data-testid="gallery-filters"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="gallery-search-active"]').text()).toBe('escudos')
    await wrapper.get('[data-testid="gallery-search-clear"]').trigger('click')
    expect(wrapper.find('[data-testid="gallery-search-active"]').exists()).toBe(false)
  })

  it("shows only an era's banknotes when opened from the statistics', and offers the eras when there are several", async () => {
    coinVocabulary.eraDisplay = 'era'
    mocks.route.query = { era: 'modern', from: 'stats' }
    const wrapper = mountPage()
    await flushPromises()

    expect(mocks.getCoinEras).toHaveBeenCalledWith('banknote')
    expect(mocks.getCoins).toHaveBeenCalledWith(expect.objectContaining({ kind: 'banknote', era: 'modern' }))
    const select = wrapper.get('[data-testid="banknotes-search-card"] [data-testid="banknotes-era"]')
    expect(select.findAll('option').map((option) => option.text())).toEqual(['Todas as épocas', 'moderna (2)'])

    mocks.getCoins.mockClear()
    await select.setValue('')
    await flushPromises()
    expect(mocks.getCoins).toHaveBeenCalledWith(expect.objectContaining({ kind: 'banknote', era: undefined }))
    expect(mocks.replace).toHaveBeenLastCalledWith({ query: { from: 'stats' } })
    wrapper.unmount()
  })

  it('has no era filter when every banknote is of one era', async () => {
    coinVocabulary.eraDisplay = 'era'
    const wrapper = mountPage()
    await flushPromises()
    expect(wrapper.find('[data-testid="banknotes-era"]').exists()).toBe(false)
    wrapper.unmount()

    mocks.getCoinEras.mockResolvedValue({ data: [{ era: 'modern', count: 2 }, { era: 'ancient', count: 1 }] })
    const several = mountPage()
    await flushPromises()
    mocks.getCoins.mockClear()
    await several.get('[data-testid="banknotes-search-card"] [data-testid="banknotes-era"]').setValue('ancient')
    await flushPromises()
    expect(mocks.getCoins).toHaveBeenCalledWith(expect.objectContaining({ kind: 'banknote', era: 'ancient' }))
    several.unmount()
  })

  it('filters the banknotes by face value, as the coin gallery', async () => {
    const wrapper = mountPage()
    await flushPromises()
    expect(mocks.getCoinDenominations).toHaveBeenCalledWith('banknote')
    // One face value only: no filter.
    expect(wrapper.find('[data-testid="banknotes-search-card"] [data-testid="denomination-filter"]').exists()).toBe(false)
    wrapper.unmount()

    mocks.getCoinDenominations.mockResolvedValue({ data: [{ denomination: '500 Escudos', count: 1 }, { denomination: '1000 Escudos', count: 1 }] })
    mocks.route.query = { denomination: '1000 Escudos' }
    const several = mountPage()
    await flushPromises()
    expect(several.get('[data-testid="banknotes-search-card"] [data-testid="denomination-filter"]').text()).toBe('1000 Escudos (1)')
    expect(mocks.getCoins).toHaveBeenCalledWith(expect.objectContaining({ kind: 'banknote', denomination: '1000 Escudos' }))
    mocks.getCoins.mockClear()
    await several.get('[data-testid="banknotes-search-card"] [data-testid="clear-filters"]').trigger('click')
    await flushPromises()
    expect(mocks.getCoins).toHaveBeenCalledWith(expect.objectContaining({ kind: 'banknote', denomination: undefined }))
    several.unmount()
  })

  it("shows only a country's banknotes when opened from the collection's map, until another is chosen", async () => {
    mocks.route.query = { country: 'Portugal' }
    const wrapper = mountPage()
    await flushPromises()
    expect(mocks.getCoins).toHaveBeenCalledWith(expect.objectContaining({ kind: 'banknote', country: 'Portugal' }))

    mocks.getCoins.mockClear()
    await wrapper.get('[data-testid="banknotes-search-card"] [data-testid="clear-filters"]').trigger('click')
    await flushPromises()
    expect(mocks.getCoins).toHaveBeenCalledWith(expect.objectContaining({ kind: 'banknote', country: undefined }))
    expect(mocks.replace).toHaveBeenCalledWith({ query: {} })
    wrapper.unmount()
  })
})


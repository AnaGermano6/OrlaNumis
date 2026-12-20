import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import ValueSuggestionsPanel from '@/components/stats/ValueSuggestionsPanel.vue'
import type { ValueSuggestion } from '@/api/client'
import { setLocale } from '@/i18n'

const mocks = vi.hoisted(() => ({
  getValueSuggestions: vi.fn(),
  fetchValueSuggestions: vi.fn(),
  applyValueSuggestions: vi.fn(),
  undoValueSuggestions: vi.fn(),
  showToast: vi.fn(),
  admin: true,
}))
vi.mock('@/api/client', () => ({
  VALUE_FETCH_BATCH: 2,
  BULK_BATCH_SIZE: 200,
  getValueSuggestions: mocks.getValueSuggestions,
  fetchValueSuggestions: mocks.fetchValueSuggestions,
  applyValueSuggestions: mocks.applyValueSuggestions,
  undoValueSuggestions: mocks.undoValueSuggestions,
  undoBulkAction: vi.fn(),
  newBulkUndoKey: () => 'k1',
}))
vi.mock('@/composables/useToast', () => ({ useToast: () => ({ showToast: mocks.showToast }) }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ isAdmin: mocks.admin }) }))
const stubs = { RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' } }

const row = (coinId: number, status: ValueSuggestion['status'], extra: Partial<ValueSuggestion> = {}): ValueSuggestion =>
  ({ coinId, kind: 'coin', name: `Coin ${coinId}`, country: 'Portugal', grade: 'UNC', status, ...extra })

const list = (suggestions: ValueSuggestion[], extra = {}) =>
  ({ data: { suggestions, currency: 'EUR', withoutGrade: 0, unlinked: 0, quotaPaused: false, ...extra } })

const rows = (wrapper: ReturnType<typeof mount>) => wrapper.findAll('[data-testid="value-suggestion"]')

describe('ValueSuggestionsPanel', () => {
  beforeEach(() => {
    setLocale('pt-PT')
    mocks.getValueSuggestions.mockReset()
    mocks.fetchValueSuggestions.mockReset().mockResolvedValue({ data: { fetched: 2, status: 'ok' } })
    mocks.applyValueSuggestions.mockReset().mockResolvedValue({ data: { updated: 1, confirmed: 1, skipped: 0, undoable: true } })
    mocks.undoValueSuggestions.mockReset().mockResolvedValue({ data: { restored: 2 } })
    mocks.admin = true
    mocks.showToast.mockReset()
  })
  afterEach(() => setLocale('en'))

  it("shows Numista's price for each grade, ticked, and the ones left out", async () => {
    mocks.getValueSuggestions.mockResolvedValue(list([
      row(1, 'price', { price: 2.75, priceDate: '2026-12-01T00:00:00Z' }),
      row(2, 'price', { price: 1, currentValue: 1, valueDate: '2026-01-05T00:00:00Z' }),
      row(3, 'noPrice'),
      row(4, 'unknown'),
    ], { withoutGrade: 12, unlinked: 1 }))
    const wrapper = mount(ValueSuggestionsPanel, { props: { kind: 'stale' } })
    await flushPromises()

    expect(mocks.getValueSuggestions).toHaveBeenCalledWith('stale')
    const boxes = rows(wrapper).map((item) => item.get('input').element as HTMLInputElement)
    expect(boxes.map((box) => box.checked)).toEqual([true, true, false, false])
    expect(boxes.map((box) => box.disabled)).toEqual([false, false, true, true])
    expect(rows(wrapper)[0]!.get('[data-testid="value-suggestion-price"]').text()).toContain('2,75')
    expect(rows(wrapper)[1]!.get('[data-testid="value-suggestion-price"]').text()).toContain('Igual ao atual')
    expect(rows(wrapper)[2]!.get('[data-testid="value-suggestion-price"]').text()).toBe('Sem preço para o estado')
    expect(wrapper.get('[data-testid="value-suggestions-without-grade"]').text()).toContain('12 não têm')
    expect(wrapper.get('[data-testid="value-suggestions-unlinked"]').text()).toContain('1 não está ligada')
    expect(wrapper.get('[data-testid="value-suggestions-ask"]').text()).toContain('para 1')

    await wrapper.get('[data-testid="value-suggestions-without-grade"] button').trigger('click')
    expect(wrapper.emitted('open-tab')).toEqual([['grades']])

    await wrapper.get('[data-testid="value-suggestions-apply"]').trigger('click')
    await flushPromises()
    expect(mocks.applyValueSuggestions).toHaveBeenCalledWith([1, 2], 'k1')
    expect(wrapper.emitted('changed')).toHaveLength(1)
    // «Anular» puts the values back, and Saúde counts again.
    const [message, kind, , action] = mocks.showToast.mock.calls.at(-1)!
    expect([message, kind]).toEqual(['2 avaliações atualizadas', 'success'])
    await action.run()
    await flushPromises()
    expect(mocks.undoValueSuggestions).toHaveBeenCalledWith('k1')
    expect(wrapper.emitted('changed')).toHaveLength(2)
  })

  it('says when the daily update of values is off, with the way to switch it on', async () => {
    mocks.getValueSuggestions.mockResolvedValue(list([row(1, 'price', { price: 2 })], { dailyUpdates: false }))
    const wrapper = mount(ValueSuggestionsPanel, { props: { kind: 'stale' }, global: { stubs } })
    await flushPromises()
    expect(wrapper.get('[data-testid="value-suggestions-daily-off"]').text()).toContain('desligada')
    expect(wrapper.get('[data-testid="value-suggestions-daily-on"]').attributes('href')).toBe('/admin?tab=schedules')
    wrapper.unmount()

    mocks.admin = false
    const user = mount(ValueSuggestionsPanel, { props: { kind: 'stale' }, global: { stubs } })
    await flushPromises()
    expect(user.find('[data-testid="value-suggestions-daily-on"]').exists()).toBe(false)
    expect(user.get('[data-testid="value-suggestions-daily-off"]').text()).toContain('Um administrador')
    user.unmount()

    mocks.getValueSuggestions.mockResolvedValue(list([row(1, 'price', { price: 2 })], { dailyUpdates: true }))
    const on = mount(ValueSuggestionsPanel, { props: { kind: 'stale' }, global: { stubs } })
    await flushPromises()
    expect(on.find('[data-testid="value-suggestions-daily-off"]').exists()).toBe(false)
    on.unmount()
  })

  it('asks Numista for the missing prices a few at a time, and stops when the quota is spent', async () => {
    mocks.getValueSuggestions
      .mockResolvedValueOnce(list([row(1, 'unknown'), row(2, 'unknown'), row(3, 'unknown')]))
      .mockResolvedValue(list([row(1, 'price', { price: 3 }), row(2, 'noPrice'), row(3, 'unknown')]))
    mocks.fetchValueSuggestions
      .mockResolvedValueOnce({ data: { fetched: 2, status: 'ok' } })
      .mockResolvedValueOnce({ data: { fetched: 0, status: 'quota_limited' } })
    const wrapper = mount(ValueSuggestionsPanel, { props: { kind: 'missing' } })
    await flushPromises()
    await wrapper.get('[data-testid="value-suggestions-fetch"]').trigger('click')
    await flushPromises()

    expect(mocks.fetchValueSuggestions).toHaveBeenNthCalledWith(1, [1, 2])
    expect(mocks.fetchValueSuggestions).toHaveBeenNthCalledWith(2, [3])
    expect(mocks.showToast).toHaveBeenCalledWith(expect.stringContaining('quase gastos'), 'error')
    // The list again, with the new price ticked.
    expect((rows(wrapper)[0]!.get('input').element as HTMLInputElement).checked).toBe(true)
  })

  it('does not ask when the quota is spent', async () => {
    mocks.getValueSuggestions.mockResolvedValue(list([row(1, 'unknown')], { quotaPaused: true, requestsLeft: 0 }))
    const wrapper = mount(ValueSuggestionsPanel, { props: { kind: 'missing' } })
    await flushPromises()
    expect(wrapper.get('[data-testid="value-suggestions-ask"]').text()).toContain('quase gastos')
    expect(wrapper.get('[data-testid="value-suggestions-fetch"]').attributes('disabled')).toBeDefined()
    expect(wrapper.find('[data-testid="value-suggestions-requests-left"]').exists()).toBe(false)
  })

  it("tells how many requests to Numista are left this month, when it is known", async () => {
    mocks.getValueSuggestions.mockResolvedValue(list([row(1, 'unknown')], { requestsLeft: 540 }))
    const wrapper = mount(ValueSuggestionsPanel, { props: { kind: 'missing' } })
    await flushPromises()
    expect(wrapper.get('[data-testid="value-suggestions-requests-left"]').text())
      .toBe('Este mês a app ainda pode fazer 540 pedidos ao Numista; cada preço gasta um ou dois.')

    // No Numista key: nothing said.
    mocks.getValueSuggestions.mockResolvedValue(list([row(1, 'unknown')]))
    const none = mount(ValueSuggestionsPanel, { props: { kind: 'missing' } })
    await flushPromises()
    expect(none.find('[data-testid="value-suggestions-requests-left"]').exists()).toBe(false)
    wrapper.unmount()
    none.unmount()
  })
})

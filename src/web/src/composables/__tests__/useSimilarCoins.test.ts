import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent, h, reactive } from 'vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { numistaTypeOf, useSimilarCoins } from '@/composables/useSimilarCoins'
import { setLocale } from '@/i18n'
import type { SimilarCoinsQuery } from '@/api/client'

const mocks = vi.hoisted(() => ({ findSimilarCoins: vi.fn(), showConfirm: vi.fn() }))
vi.mock('@/api/client', () => ({ findSimilarCoins: mocks.findSimilarCoins }))
vi.mock('@/composables/useDialog', () => ({ useDialog: () => ({ showConfirm: mocks.showConfirm }) }))

function withSimilar(query: SimilarCoinsQuery) {
  let api!: ReturnType<typeof useSimilarCoins>
  const state = reactive(query)
  mount(defineComponent({ setup() { api = useSimilarCoins(() => ({ ...state })); return () => h('div') } }))
  return { api, state }
}

describe('useSimilarCoins', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.clearAllMocks()
    setLocale('pt-PT')
    mocks.findSimilarCoins.mockResolvedValue({ data: { matches: [] } })
  })
  afterEach(() => vi.useRealTimers())

  it('looks only for an item known enough, once the user stops typing', async () => {
    const { state } = withSimilar({ kind: 'coin', country: 'Portugal' })
    await vi.advanceTimersByTimeAsync(500)
    expect(mocks.findSimilarCoins).not.toHaveBeenCalled()

    state.denomination = '2 euro'
    state.year = 2026
    await vi.advanceTimersByTimeAsync(100)
    state.name = '2 euro 2026 – Rotary'
    await vi.advanceTimersByTimeAsync(500)
    expect(mocks.findSimilarCoins).toHaveBeenCalledTimes(1)
    expect(mocks.findSimilarCoins).toHaveBeenCalledWith({ kind: 'coin', country: 'Portugal', denomination: '2 euro', year: 2026, name: '2 euro 2026 – Rotary' })
  })

  it('asks before adding an item held or wished for already, and not for another year of its type', async () => {
    vi.useRealTimers()
    const { api } = withSimilar({ kind: 'coin', numistaTypeId: 65 })
    mocks.findSimilarCoins.mockResolvedValue({ data: { matches: [{ id: 3, name: '2 euro 2004', kind: 'coin', quantity: 1, isWishlist: false, reason: 'other_year' }] } })
    expect(await api.confirmNotDuplicate('collection')).toBe(true)
    expect(mocks.showConfirm).not.toHaveBeenCalled()

    mocks.findSimilarCoins.mockResolvedValue({ data: { matches: [{ id: 4, name: '2 euro 2006', kind: 'coin', quantity: 1, isWishlist: false, reason: 'numista' }] } })
    mocks.showConfirm.mockResolvedValueOnce(false)
    expect(await api.confirmNotDuplicate('collection')).toBe(false)
    expect(mocks.showConfirm).toHaveBeenLastCalledWith(expect.stringContaining('«2 euro 2006» já está na coleção'), expect.objectContaining({ title: 'Já existe na coleção' }))

    // Wished for while held: asked too.
    mocks.showConfirm.mockResolvedValueOnce(true)
    expect(await api.confirmNotDuplicate('wishlist')).toBe(true)
    // A lookup that fails does not stop the user.
    mocks.findSimilarCoins.mockRejectedValueOnce(new Error('offline'))
    expect(await api.confirmNotDuplicate('collection')).toBe(true)
    await flushPromises()
  })

  it('finds the Numista type among references', () => {
    expect(numistaTypeOf([{ catalog: 'KM', number: '1' }, { catalog: ' numista ', number: ' 123 ' }])).toBe(123)
    expect(numistaTypeOf([{ catalog: 'Numista', number: 'abc' }])).toBeUndefined()
    expect(numistaTypeOf(undefined)).toBeUndefined()
  })
})

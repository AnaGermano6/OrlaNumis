import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import StatsEras from '../StatsEras.vue'
import { setLocale } from '@/i18n'
import { useCoinsStore } from '@/stores/coins'

const push = vi.hoisted(() => vi.fn())
vi.mock('vue-router', () => ({ useRouter: () => ({ push }) }))

const ERAS = [
  { era: 'modern', count: 535, coins: 480, banknotes: 55 },
  { era: 'ancient', count: 2, coins: 2 },
  { era: 'medieval', count: 3, banknotes: 3 },
]

describe('StatsEras', () => {
  beforeEach(() => {
    setLocale('pt-PT')
    setActivePinia(createPinia())
    push.mockReset()
  })

  it('shows each era as a bar to open, with its count', () => {
    const wrapper = mount(StatsEras, { props: { eras: ERAS } })

    expect(wrapper.text()).toContain('Por época')
    expect(wrapper.text()).toContain('Toque numa época para ver as suas moedas e notas.')
    const modern = wrapper.get('[data-testid="bar-open-modern"]')
    expect(modern.element.tagName).toBe('BUTTON')
    expect(modern.text()).toContain('moderna')
    expect(modern.text()).toContain('535')
    expect(modern.attributes('title')).toBe('Ver só a época «moderna»')
  })

  it('opens the gallery with only the coins of an era that has no banknotes', async () => {
    const store = useCoinsStore()
    store.selectedCountry = 'Portugal'
    store.searchQuery = 'escudo'
    const wrapper = mount(StatsEras, { props: { eras: ERAS } })

    await wrapper.get('[data-testid="bar-open-ancient"]').trigger('click')

    expect(store.selectedEra).toBe('ancient')
    expect(store.selectedCountry).toBe('')
    expect(store.searchQuery).toBe('')
    expect(push).toHaveBeenCalledWith('/')
  })

  it('opens the banknotes of an era that has only banknotes', async () => {
    const wrapper = mount(StatsEras, { props: { eras: ERAS } })

    await wrapper.get('[data-testid="bar-open-medieval"]').trigger('click')

    expect(push).toHaveBeenCalledWith({ path: '/banknotes', query: { era: 'medieval' } })
  })

  it('asks between the coins and the banknotes of an era that has both', async () => {
    const store = useCoinsStore()
    const wrapper = mount(StatsEras, { props: { eras: ERAS } })
    const modern = wrapper.get('[data-testid="bar-open-modern"]')
    expect(modern.attributes('aria-expanded')).toBe('false')

    await modern.trigger('click')
    expect(push).not.toHaveBeenCalled()
    expect(modern.attributes('aria-expanded')).toBe('true')
    expect(wrapper.get('[data-testid="era-coins-modern"]').text()).toBe('Ver 480 moedas')
    expect(wrapper.get('[data-testid="era-banknotes-modern"]').text()).toBe('Ver 55 notas')

    await wrapper.get('[data-testid="era-banknotes-modern"]').trigger('click')
    expect(push).toHaveBeenCalledWith({ path: '/banknotes', query: { era: 'modern' } })

    await wrapper.get('[data-testid="era-coins-modern"]').trigger('click')
    expect(store.selectedEra).toBe('modern')
    expect(push).toHaveBeenLastCalledWith('/')

    // A second click closes the choice.
    await modern.trigger('click')
    expect(wrapper.find('[data-testid="era-choice-modern"]').exists()).toBe(false)
  })

  it('counts every item a coin when the server does not split them', async () => {
    const store = useCoinsStore()
    const wrapper = mount(StatsEras, { props: { eras: [{ era: 'modern', count: 10 }, { era: 'ancient', count: 1 }] } })

    await wrapper.get('[data-testid="bar-open-modern"]').trigger('click')

    expect(wrapper.find('[data-testid="era-choice-modern"]').exists()).toBe(false)
    expect(store.selectedEra).toBe('modern')
  })
})

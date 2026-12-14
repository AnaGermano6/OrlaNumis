import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import StatsPeriods from '../StatsPeriods.vue'
import { setLocale } from '@/i18n'

const openGallery = vi.hoisted(() => vi.fn())
vi.mock('@/composables/useOpenGallery', () => ({ useOpenGallery: () => openGallery }))

const PERIODS = [
  { country: 'Portugal', period: 'União Europeia (Euro)', count: 120 },
  { country: 'Reino Unido', period: 'Rainha Isabel II', count: 40 },
  { country: 'Portugal', period: 'República Portuguesa 1986–2001', count: 25 },
]

describe('StatsPeriods', () => {
  beforeEach(() => {
    setLocale('pt-PT')
    openGallery.mockReset()
  })

  it('shows each period with its country and count, and opens its coins', async () => {
    const wrapper = mount(StatsPeriods, { props: { periods: PERIODS } })

    expect(wrapper.text()).toContain('Por período')
    const card = wrapper.get('[data-testid="stats-periods"]')
    expect(card.text()).toContain('União Europeia (Euro)')
    expect(wrapper.findAll('[data-testid="stats-period-country"]').map((country) => country.text())).toEqual(['Portugal', 'Reino Unido', 'Portugal'])
    expect(card.text()).toContain('120')
    expect(wrapper.find('[data-testid="stats-periods-all"]').exists()).toBe(false)

    const bars = wrapper.findAll('button[title^="Ver as moedas de"]')
    expect(bars).toHaveLength(3)
    expect(bars[1]!.attributes('title')).toBe('Ver as moedas de Rainha Isabel II')
    await bars[1]!.trigger('click')

    expect(openGallery).toHaveBeenCalledWith({ country: 'Reino Unido', period: 'Rainha Isabel II' })
  })

  it('shows the first twelve, then every period on asking', async () => {
    const periods = Array.from({ length: 15 }, (_, i) => ({ country: 'Portugal', period: `Período ${i + 1}`, count: 30 - i }))
    const wrapper = mount(StatsPeriods, { props: { periods } })

    expect(wrapper.findAll('button[title^="Ver as moedas de"]')).toHaveLength(12)
    const more = wrapper.get('[data-testid="stats-periods-all"]')
    expect(more.text()).toBe('Ver mais 3 períodos')

    await more.trigger('click')

    expect(wrapper.findAll('button[title^="Ver as moedas de"]')).toHaveLength(15)
    expect(wrapper.find('[data-testid="stats-periods-all"]').exists()).toBe(false)
  })
})

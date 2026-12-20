import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import StatsHeatMap from '@/components/stats/StatsHeatMap.vue'

const mockGetDistribution = vi.fn()
const mockOpenGallery = vi.fn()
const mockOpenBanknotes = vi.fn()

vi.mock('@/api/client', () => ({
  getDistribution: (by?: string, kind?: string) => (kind ? mockGetDistribution(by, kind) : mockGetDistribution(by)),
}))

vi.mock('@/composables/useOpenBanknotes', () => ({
  useOpenBanknotes: () => mockOpenBanknotes,
}))

vi.mock('@/composables/useOpenGallery', () => ({
  useOpenGallery: () => mockOpenGallery,
}))

function exposedFetchDistribution(wrapper: ReturnType<typeof mount>): Promise<void> {
  return (wrapper.vm as unknown as { fetchDistribution: () => Promise<void> }).fetchDistribution()
}

describe('StatsHeatMap', () => {
  beforeEach(() => {
    mockGetDistribution.mockReset()
    mockOpenGallery.mockReset()
    mockOpenBanknotes.mockReset()
    mockGetDistribution.mockResolvedValue({
      data: {
        cells: [
          { era: 'modern', theme: 'Sport', count: 3 },
          { era: 'modern', theme: 'Fauna', count: 0 },
          { era: 'medieval', theme: 'History', count: 1 },
        ],
      },
    })
  })

  it('loads the distribution when it appears, and again when asked', async () => {
    const wrapper = mount(StatsHeatMap)
    await flushPromises()
    expect(mockGetDistribution).toHaveBeenCalledTimes(1)

    await exposedFetchDistribution(wrapper)
    await flushPromises()

    expect(mockGetDistribution).toHaveBeenCalledTimes(2)
    expect(wrapper.text()).toContain('Collection Distribution')
    expect(wrapper.text()).toContain('Sport')
    expect(wrapper.text()).toContain('Fauna')
    expect(wrapper.text()).toContain('modern')
    expect(wrapper.find('[title="modern / Sport: 3 coins"]').text()).toBe('3')
    expect(wrapper.find('[title="medieval / History: 1 coins"]').text()).toBe('1')
    // As the euro grid: never taller than the screen leaves it, scrolling inside
    // with the themes kept on top and the rows' names on the left.
    const scroller = wrapper.get('[data-testid="heat-map-scroller"]')
    expect(scroller.classes()).toEqual(expect.arrayContaining(['overflow-auto', 'max-h-[calc(100dvh-14rem)]', 'md:max-h-[calc(100dvh-16rem)]']))
    expect(scroller.attributes()).toMatchObject({ role: 'region', tabindex: '0', 'aria-label': 'Collection distribution heat map' })
    expect(wrapper.findAll('[data-testid="heat-map-theme"]').every((theme) => theme.classes('sticky') && theme.classes('top-0'))).toBe(true)
    expect(wrapper.findAll('[data-testid="heat-map-row"]').every((row) => row.classes('sticky') && row.classes('left-0'))).toBe(true)
  })

  it('opens the gallery with the era and theme filters when a populated heatmap cell is clicked', async () => {
    const wrapper = mount(StatsHeatMap)

    await exposedFetchDistribution(wrapper)
    await flushPromises()
    await wrapper.find('[title="modern / Sport: 3 coins"]').trigger('click')

    expect(mockOpenGallery).toHaveBeenCalledWith({ era: 'modern', theme: 'Sport' })
  })

  it('counts only the banknotes when asked, and opens their gallery', async () => {
    const wrapper = mount(StatsHeatMap, { props: { kind: 'banknote' } })
    await flushPromises()

    expect(mockGetDistribution).toHaveBeenCalledWith('era', 'banknote')
    await wrapper.find('[title="modern / Sport: 3 coins"]').trigger('click')
    expect(mockOpenBanknotes).toHaveBeenCalledWith({ era: 'modern', theme: 'Sport' })
    expect(mockOpenGallery).not.toHaveBeenCalled()
  })

  it('does not navigate when an empty heatmap cell is clicked', async () => {
    const wrapper = mount(StatsHeatMap)

    await exposedFetchDistribution(wrapper)
    await flushPromises()
    await wrapper.find('[title="modern / Fauna: 0 coins"]').trigger('click')

    expect(mockOpenGallery).not.toHaveBeenCalled()
  })

  it('crosses each period of each country with the themes, and opens both filters', async () => {
    mockGetDistribution.mockResolvedValue({
      data: {
        cells: [
          { era: '', country: 'Portugal', period: 'União Europeia (Euro)', theme: 'Sport', count: 4 },
          { era: '', country: 'Reino Unido', period: 'Rainha Isabel II', theme: 'Fauna', count: 2 },
        ],
      },
    })
    const wrapper = mount(StatsHeatMap, { props: { by: 'period' } })
    await flushPromises()

    expect(mockGetDistribution).toHaveBeenCalledWith('period')
    expect(wrapper.text()).toContain('Rainha Isabel II')
    expect(wrapper.find('[title="Rainha Isabel II · Reino Unido"]').exists()).toBe(true)
    await wrapper.find('[title="União Europeia (Euro) · Portugal / Sport: 4 coins"]').trigger('click')

    expect(mockOpenGallery).toHaveBeenCalledWith({ country: 'Portugal', period: 'União Europeia (Euro)', theme: 'Sport' })
  })
})

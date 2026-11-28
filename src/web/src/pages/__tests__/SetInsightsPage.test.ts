import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import SetInsightsPage from '@/pages/SetInsightsPage.vue'
import { currentBackFallback } from '@/composables/useBackNavigation'

const mockCreateSetSnapshot = vi.fn()
const mockGetSet = vi.fn()
const mockGetSetAnalytics = vi.fn()
const mockGetSetTrends = vi.fn()
const mockPush = vi.fn()

vi.mock('@/api/client', () => ({
  createSetSnapshot: (...args: unknown[]) => mockCreateSetSnapshot(...args),
  getSet: (...args: unknown[]) => mockGetSet(...args),
  getSetAnalytics: (...args: unknown[]) => mockGetSetAnalytics(...args),
  getSetTrends: (...args: unknown[]) => mockGetSetTrends(...args),
}))

vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { id: '7' } }),
  useRouter: () => ({ push: mockPush }),
}))

const setFixture = {
  id: 7,
  name: 'Imperial Portrait Types',
  color: '#c9a84c',
}

describe('SetInsightsPage', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mockGetSet.mockResolvedValue({ data: setFixture })
    mockGetSetAnalytics.mockResolvedValue({ data: { roiPercent: 8.4, acquisitionRatePerMonth: 0.9 } })
    mockGetSetTrends.mockResolvedValue({
      data: {
        snapshots: [{ snapshotDate: '2026-08-01T00:00:00Z', totalValue: 1234.56 }],
      },
    })
    mockCreateSetSnapshot.mockResolvedValue({})
  })

  it('loads analytics and value trend data', async () => {
    const wrapper = mount(SetInsightsPage)
    await flushPromises()

    expect(mockGetSet).toHaveBeenCalledWith(7)
    expect(mockGetSetAnalytics).toHaveBeenCalledWith(7)
    expect(mockGetSetTrends).toHaveBeenCalledWith(7, '1y')
    expect(wrapper.text()).toContain('Analytics')
    expect(wrapper.text()).toContain('8.4%')
    expect(wrapper.text()).toContain('0.9/mo')
  })

  it("names its set for the top bar's arrow, with no back button of its own", async () => {
    const wrapper = mount(SetInsightsPage)
    await flushPromises()

    expect(wrapper.find('button.btn.btn-ghost').exists()).toBe(false)
    expect(currentBackFallback()).toEqual({ to: { name: 'set-detail', params: { id: 7 } }, label: 'Back to Set' })
    wrapper.unmount()
  })

  it('captures a snapshot from the trend card action', async () => {
    const wrapper = mount(SetInsightsPage)
    await flushPromises()

    await wrapper.find('button.btn.btn-secondary').trigger('click')
    expect(mockCreateSetSnapshot).toHaveBeenCalledWith(7)
  })
})

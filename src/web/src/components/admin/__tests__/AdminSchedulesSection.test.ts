import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'
import AdminSchedulesSection from '../AdminSchedulesSection.vue'

const mocks = vi.hoisted(() => ({
  getAvailabilityRuns: vi.fn(),
  getAvailabilityCycles: vi.fn(),
  getAvailabilityCycleDetail: vi.fn(),
  getAvailabilityRunDetail: vi.fn(),
  triggerAvailabilityCheck: vi.fn(),
  getValuationRuns: vi.fn(),
  getValuationRunDetail: vi.fn(),
  triggerValuation: vi.fn(),
  cancelValuationRun: vi.fn(),
}))

vi.mock('@/api/client', () => mocks)

const aiAvailable = ref(true)
vi.mock('@/composables/useAiAvailability', () => ({
  useAiAvailability: () => ({ aiAvailable }),
}))

vi.mock('@/composables/useSafeExternalLink', () => ({
  sanitizeExternalUrl: (url: string | null | undefined) => url ?? null,
}))

describe('AdminSchedulesSection', () => {
  beforeEach(() => {
    Object.values(mocks).forEach(mock => mock.mockReset())
    aiAvailable.value = true
    mocks.getAvailabilityRuns.mockResolvedValue({ data: { runs: [], total: 0 } })
    mocks.getAvailabilityCycles.mockResolvedValue({ data: { cycles: [], total: 0, page: 1, limit: 5 } })
    mocks.getAvailabilityCycleDetail.mockResolvedValue({ data: { children: [] } })
    mocks.getValuationRuns.mockResolvedValue({ data: { runs: [], total: 0 } })
  })

  it('renders every schedule workflow and loads each run history', async () => {
    const wrapper = mount(AdminSchedulesSection, {
      props: buildProps(),
      global: {
        stubs: {
          SafeExternalLink: { template: '<a><slot /></a>' },
          RouterLink: RouterLinkStub,
        },
      },
    })
    await flushPromises()

    for (const heading of [
      'Wishlist Availability Check',
      'Collection Valuation',
      'Automatic Full Backup',
    ]) {
      expect(wrapper.text()).toContain(heading)
    }

    expect(mocks.getAvailabilityRuns).toHaveBeenCalled()
    // These schedules were removed.
    for (const removed of ['Wishlist Search Alerts', 'ParcelApp', 'Auction Watch Bid Digest', 'Auction Ending Alerts', 'Auction Price Alerts', 'Collection Health Snapshots', 'Coin of the Day', 'Purchase Reminder Delivery']) {
      expect(wrapper.text()).not.toContain(removed)
    }
    expect(mocks.getValuationRuns).toHaveBeenCalled()
  })

  it('describes the valuation with its own repeat interval', async () => {
    const wrapper = mount(AdminSchedulesSection, {
      props: { ...buildProps(), settings: { ...buildProps().settings, ValuationCheckIntervalDays: '3' } },
      global: {
        stubs: {
          SafeExternalLink: { template: '<a><slot /></a>' },
          RouterLink: RouterLinkStub,
        },
      },
    })
    await flushPromises()

    expect(wrapper.text()).toContain('Runs every 3 days at 03:00')
  })

  it('leaves the valuation out when there is no AI', async () => {
    aiAvailable.value = false
    const wrapper = mount(AdminSchedulesSection, {
      props: buildProps(),
      global: {
        stubs: {
          SafeExternalLink: { template: '<a><slot /></a>' },
          RouterLink: RouterLinkStub,
        },
      },
    })
    await flushPromises()

    expect(wrapper.text()).not.toContain('Collection Valuation')
    expect(wrapper.text()).toContain('Wishlist Availability Check')
    expect(wrapper.text()).toContain('Automatic Full Backup')
    expect(mocks.getValuationRuns).not.toHaveBeenCalled()
  })

  it('keeps the availability run history next to its own schedule settings', async () => {
    const wrapper = mount(AdminSchedulesSection, {
      props: buildProps(),
      global: {
        stubs: {
          SafeExternalLink: { template: '<a><slot /></a>' },
          RouterLink: RouterLinkStub,
        },
      },
    })
    await flushPromises()

    const text = wrapper.text()
    const availabilitySettings = text.indexOf('Wishlist Availability Check')
    const availabilityHistory = text.indexOf('Availability Run History')
    const valuationSettings = text.indexOf('Collection Valuation')

    expect(availabilitySettings).toBeLessThan(availabilityHistory)
    expect(availabilityHistory).toBeLessThan(valuationSettings)
  })
})

function buildProps() {
  return {
    settings: {
      WishlistCheckEnabled: 'true',
      WishlistCheckStartTime: '08:00',
      WishlistCheckInterval: '10080',
      WishlistSearchAlertsCheckEnabled: 'true',
      WishlistSearchAlertsCheckStartTime: '08:00',
    },
    settingsSaving: false,
    availSettingsMsg: '',
    availSettingsError: false,
    valSettingsMsg: '',
    valSettingsError: false,
  }
}

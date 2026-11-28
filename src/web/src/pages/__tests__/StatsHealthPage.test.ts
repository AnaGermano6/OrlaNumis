import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import StatsHealthPage from '@/pages/StatsHealthPage.vue'
import type { CollectionHealth } from '@/types'
import { currentBackFallback } from '@/composables/useBackNavigation'

const mockHealth: CollectionHealth = {
  overallScore: 85,
  score: 85,
  grade: 'B',
  fields: {
    denomination: { score: 90, filled: 45, total: 50 },
    ruler: { score: 80, filled: 40, total: 50 },
  },
}

const store = vi.hoisted(() => ({
  collectionHealth: null as CollectionHealth | null,
  healthLoading: false,
  fetchCollectionHealth: vi.fn(() => Promise.resolve()),
}))

vi.mock('@/stores/coins', () => ({
  useCoinsStore: () => store,
}))

describe('StatsHealthPage', () => {
  it('renders the diagnosis and the priority actions when data is available', () => {
    store.collectionHealth = mockHealth
    store.healthLoading = false

    const wrapper = mount(StatsHealthPage, {
      global: {
        stubs: {
          PullToRefresh: { template: '<div><slot /></div>' },
          HealthPriorities: { template: '<section class="stub-priorities" />', methods: { load: () => {} } },
          RouterLink: { template: '<a><slot /></a>' },
        },
      },
    })

    expect(wrapper.text()).toContain('Health')
    expect(wrapper.findComponent({ name: 'HealthDiagnosis' }).exists()).toBe(true)
    expect(wrapper.find('.stub-priorities').exists()).toBe(true)
  })

  it('shows empty state when no health data exists', () => {
    store.collectionHealth = null
    store.healthLoading = false

    const wrapper = mount(StatsHealthPage, {
      global: {
        stubs: {
          PullToRefresh: { template: '<div><slot /></div>' },
          HealthPriorities: { template: '<section class="stub-priorities" />', methods: { load: () => {} } },
          RouterLink: { template: '<a><slot /></a>' },
        },
      },
    })

    expect(wrapper.findComponent({ name: 'CollectionHealthEmptyState' }).exists()).toBe(true)
  })

  it("names the statistics for the top bar's arrow, with no back link of its own", () => {
    store.collectionHealth = mockHealth
    store.healthLoading = false

    const wrapper = mount(StatsHealthPage, {
      global: {
        stubs: {
          PullToRefresh: { template: '<div><slot /></div>' },
          HealthPriorities: { template: '<section class="stub-priorities" />', methods: { load: () => {} } },
          RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' },
        },
      },
    })

    expect(wrapper.find('a[href="/stats"]').exists()).toBe(false)
    expect(currentBackFallback()).toEqual({ to: '/stats', label: 'Back to Stats' })
    wrapper.unmount()
  })
})

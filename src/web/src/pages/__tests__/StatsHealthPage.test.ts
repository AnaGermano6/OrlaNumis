import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'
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

const route = await vi.hoisted(async () => (await import('vue')).reactive({ query: {} as Record<string, string> }))
vi.mock('vue-router', async (importOriginal) => ({ ...(await importOriginal<typeof import('vue-router')>()), useRoute: () => route }))

const completeData = { props: ['modelValue'], data: () => ({ loaded: true }), template: '<section class="stub-complete" :data-tab="modelValue" />' }

describe('StatsHealthPage', () => {
  it('renders the diagnosis and the priority actions when data is available', () => {
    store.collectionHealth = mockHealth
    store.healthLoading = false

    const wrapper = mount(StatsHealthPage, {
      global: {
        stubs: {
          PullToRefresh: { template: '<div><slot /></div>' },
          HealthPriorities: { template: '<section class="stub-priorities" />', methods: { load: () => {} } },
          HealthCompleteData: completeData,
          RouterLink: { template: '<a><slot /></a>' },
        },
      },
    })

    expect(wrapper.text()).toContain('Health')
    expect(wrapper.findComponent({ name: 'HealthDiagnosis' }).exists()).toBe(true)
    expect(wrapper.find('.stub-priorities').exists()).toBe(true)
    // Last, «Completar dados», at the themes.
    expect(wrapper.get('.stub-complete').attributes('data-tab')).toBe('themes')
  })

  it("opens «Completar dados» at the tab asked for (the old suggestion pages' addresses), and at a priority hint's", async () => {
    store.collectionHealth = mockHealth
    store.healthLoading = false
    route.query = { complete: 'monetarySystems' }
    const scrolled = vi.fn()
    const wrapper = mount(StatsHealthPage, {
      attachTo: document.body,
      global: {
        stubs: {
          PullToRefresh: { template: '<div><slot /></div>' },
          HealthPriorities: { name: 'HealthPriorities', emits: ['complete-data'], template: '<section class="stub-priorities" />', data: () => ({ loaded: false }), methods: { load: () => {} } },
          HealthCompleteData: { ...completeData, template: '<section id="completar-dados" class="stub-complete" :data-tab="modelValue" />' },
          RouterLink: { template: '<a><slot /></a>' },
        },
      },
    })
    expect(wrapper.get('.stub-complete').attributes('data-tab')).toBe('monetarySystems')

    // Down to it once the priorities have come.
    Element.prototype.scrollIntoView = scrolled
    const priorities = wrapper.findComponent({ name: 'HealthPriorities' })
    await nextTick()
    expect(scrolled).not.toHaveBeenCalled()
    ;(priorities.vm as unknown as { loaded: boolean }).loaded = true
    await nextTick()
    await nextTick()
    expect(scrolled).toHaveBeenCalledOnce()
    scrolled.mockClear()

    priorities.vm.$emit('complete-data', 'themes')
    await nextTick()
    await nextTick()
    expect(wrapper.get('.stub-complete').attributes('data-tab')).toBe('themes')
    expect(scrolled).toHaveBeenCalled()
    priorities.vm.$emit('complete-data', 'mints')
    await nextTick()
    expect(wrapper.get('.stub-complete').attributes('data-tab')).toBe('mints')

    // Open already (as /stats/health), led here by another address (/stats/monetary-systems).
    route.query = {}
    await nextTick()
    scrolled.mockClear()
    route.query = { complete: 'monetarySystems' }
    await nextTick()
    await nextTick()
    expect(wrapper.get('.stub-complete').attributes('data-tab')).toBe('monetarySystems')
    expect(scrolled).toHaveBeenCalledOnce()
    route.query = { complete: 'mints' }
    await nextTick()
    expect(wrapper.get('.stub-complete').attributes('data-tab')).toBe('mints')
    route.query = {}
    wrapper.unmount()
  })

  it('shows empty state when no health data exists', () => {
    store.collectionHealth = null
    store.healthLoading = false

    const wrapper = mount(StatsHealthPage, {
      global: {
        stubs: {
          PullToRefresh: { template: '<div><slot /></div>' },
          HealthPriorities: { template: '<section class="stub-priorities" />', methods: { load: () => {} } },
          HealthCompleteData: completeData,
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
          HealthCompleteData: completeData,
          RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' },
        },
      },
    })

    expect(wrapper.find('a[href="/stats"]').exists()).toBe(false)
    expect(currentBackFallback()).toEqual({ to: '/stats', label: 'Back to Stats' })
    wrapper.unmount()
  })
})

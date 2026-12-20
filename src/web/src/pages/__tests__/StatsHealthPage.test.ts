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
  it('renders the diagnosis and «Completar dados», without a list of coins to fix one at a time', () => {
    store.collectionHealth = mockHealth
    store.healthLoading = false

    const wrapper = mount(StatsHealthPage, {
      global: {
        stubs: {
          PullToRefresh: { template: '<div><slot /></div>' },
          HealthCompleteData: completeData,
          RouterLink: { template: '<a><slot /></a>' },
        },
      },
    })

    expect(wrapper.text()).toContain('Health')
    expect(wrapper.findComponent({ name: 'HealthDiagnosis' }).exists()).toBe(true)
    expect(wrapper.find('[data-testid="health-priorities"]').exists()).toBe(false)
    // Last, «Completar dados», at the themes.
    expect(wrapper.get('.stub-complete').attributes('data-tab')).toBe('themes')
  })

  it("opens «Completar dados» at the tab asked for (the old suggestion pages' addresses), and at a part of the diagnosis's", async () => {
    store.collectionHealth = mockHealth
    store.healthLoading = false
    route.query = { complete: 'monetarySystems' }
    const scrolled = vi.fn()
    const wrapper = mount(StatsHealthPage, {
      attachTo: document.body,
      global: {
        stubs: {
          PullToRefresh: { template: '<div><slot /></div>' },
          HealthDiagnosis: { name: 'HealthDiagnosis', emits: ['complete'], template: '<section class="stub-diagnosis" />' },
          HealthCompleteData: {
            ...completeData,
            name: 'HealthCompleteData',
            data: () => ({ loaded: false }),
            methods: { firstLacking: (part: string) => ({ metadata: 'mints', images: 'photos' })[part] },
            template: '<section id="completar-dados" class="stub-complete" :data-tab="modelValue" />',
          },
          RouterLink: { template: '<a><slot /></a>' },
        },
      },
    })
    expect(wrapper.get('.stub-complete').attributes('data-tab')).toBe('monetarySystems')

    // Down to it once its list has come.
    Element.prototype.scrollIntoView = scrolled
    const section = wrapper.findComponent({ name: 'HealthCompleteData' })
    await nextTick()
    expect(scrolled).not.toHaveBeenCalled()
    ;(section.vm as unknown as { loaded: boolean }).loaded = true
    await nextTick()
    await nextTick()
    expect(scrolled).toHaveBeenCalledOnce()
    scrolled.mockClear()

    // A part of the diagnosis: its first tab with items lacking it.
    const diagnosis = wrapper.findComponent({ name: 'HealthDiagnosis' })
    diagnosis.vm.$emit('complete', 'images')
    await nextTick()
    await nextTick()
    expect(wrapper.get('.stub-complete').attributes('data-tab')).toBe('photos')
    expect(scrolled).toHaveBeenCalled()
    diagnosis.vm.$emit('complete', 'metadata')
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

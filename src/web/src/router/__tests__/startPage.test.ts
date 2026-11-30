import { createPinia, setActivePinia } from 'pinia'
import { describe, expect, it, vi } from 'vitest'

// The pages themselves are not needed: only where the router goes.
vi.mock('@/pages/CollectionPage.vue', () => ({ default: { template: '<div />' } }))
vi.mock('@/pages/CollectionOverviewPage.vue', () => ({ default: { template: '<div />' } }))

describe('the page the app opens on', () => {
  it('is the new releases when the app is opened at its address alone; the gallery opens from within', async () => {
    setActivePinia(createPinia())
    const { useAuthStore } = await import('@/stores/auth')
    useAuthStore().token = 'token'
    const { default: router } = await import('@/router')

    await router.push('/')
    expect(router.currentRoute.value.name).toBe('collection-overview')
    expect(router.currentRoute.value.path).toBe('/collection')

    await router.push('/')
    expect(router.currentRoute.value.name).toBe('collection')
  })
})

describe('the pages that need the AI', () => {
  it('open the new releases instead while the AI the admin set up cannot be used', async () => {
    vi.resetModules()
    const getAIStatus = vi.fn().mockResolvedValue({ data: { available: false } })
    vi.doMock('@/api/client', async (importOriginal) => ({ ...(await importOriginal<typeof import('@/api/client')>()), getAIStatus }))
    vi.doMock('@/pages/CoinLookupPage.vue', () => ({ default: { template: '<div />' } }))
    vi.doMock('@/pages/DeepAnalysisHistoryPage.vue', () => ({ default: { template: '<div />' } }))
    setActivePinia(createPinia())
    const { useAuthStore } = await import('@/stores/auth')
    useAuthStore().token = 'token'
    const { default: router } = await import('@/router')
    const { loadAiAvailability } = await import('@/composables/useAiAvailability')

    await router.push('/stats')
    await router.push('/lookup')
    expect(router.currentRoute.value.name).toBe('collection-overview')
    await router.push('/deep-analysis/history')
    expect(router.currentRoute.value.name).toBe('collection-overview')

    getAIStatus.mockResolvedValue({ data: { available: true } })
    await loadAiAvailability(true)
    await router.push('/lookup')
    expect(router.currentRoute.value.name).toBe('lookup')
  })
})

describe("a coin's AI analysis", () => {
  it('opens the coin itself instead while the AI cannot be used', async () => {
    vi.resetModules()
    const getAIStatus = vi.fn().mockResolvedValue({ data: { available: false } })
    vi.doMock('@/api/client', async (importOriginal) => ({ ...(await importOriginal<typeof import('@/api/client')>()), getAIStatus }))
    vi.doMock('@/pages/CoinDetailPage.vue', () => ({ default: { template: '<div />' } }))
    vi.doMock('@/pages/CoinDetailAnalysisPage.vue', () => ({ default: { template: '<div />' } }))
    setActivePinia(createPinia())
    const { useAuthStore } = await import('@/stores/auth')
    useAuthStore().token = 'token'
    const { default: router } = await import('@/router')
    const { loadAiAvailability } = await import('@/composables/useAiAvailability')

    await router.push('/coin/7/analysis')
    expect(router.currentRoute.value.name).toBe('coin-detail')
    expect(router.currentRoute.value.path).toBe('/coin/7')

    getAIStatus.mockResolvedValue({ data: { available: true } })
    await loadAiAvailability(true)
    await router.push('/coin/7/analysis')
    expect(router.currentRoute.value.name).toBe('coin-detail-analysis')
  })
})

describe("a coin's value, notes, actions and journal pages", () => {
  it('are gone: an old link opens the coin', async () => {
    vi.resetModules()
    vi.doMock('@/pages/CoinDetailPage.vue', () => ({ default: { template: '<div />' } }))
    vi.doMock('@/pages/CoinDetailHealthPage.vue', () => ({ default: { template: '<div />' } }))
    vi.doMock('@/pages/StatsPage.vue', () => ({ default: { template: '<div />' } }))
    setActivePinia(createPinia())
    const { useAuthStore } = await import('@/stores/auth')
    useAuthStore().token = 'token'
    const { default: router } = await import('@/router')

    for (const section of ['valuation', 'notes', 'actions', 'journal']) {
      await router.push('/stats')
      await router.push(`/coin/7/${section}`)
      expect(router.currentRoute.value.name).toBe('coin-detail')
      expect(router.currentRoute.value.path).toBe('/coin/7')
    }
    // The health is still a page.
    await router.push('/coin/7/health')
    expect(router.currentRoute.value.name).toBe('coin-detail-health')
  })
})


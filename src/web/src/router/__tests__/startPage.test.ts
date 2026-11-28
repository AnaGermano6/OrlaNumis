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

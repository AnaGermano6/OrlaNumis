import { beforeEach, describe, expect, it, vi } from 'vitest'

const getAIStatus = vi.hoisted(() => vi.fn())
vi.mock('@/api/client', () => ({ getAIStatus }))

describe('useAiAvailability', () => {
  beforeEach(() => {
    vi.resetModules()
    getAIStatus.mockReset()
    localStorage.clear()
  })

  it('asks the server once, and again when asked to; keeps the answer for the next visit', async () => {
    const { loadAiAvailability, useAiAvailability } = await import('@/composables/useAiAvailability')
    const { aiAvailable } = useAiAvailability()
    expect(aiAvailable.value).toBe(false)

    getAIStatus.mockResolvedValue({ data: { available: true } })
    expect(await loadAiAvailability()).toBe(true)
    expect(await loadAiAvailability()).toBe(true)
    expect(getAIStatus).toHaveBeenCalledTimes(1)
    expect(aiAvailable.value).toBe(true)
    expect(localStorage.getItem('aiAvailable')).toBe('true')

    // The admin took the AI away.
    getAIStatus.mockResolvedValue({ data: { available: false } })
    expect(await loadAiAvailability(true)).toBe(false)
    expect(aiAvailable.value).toBe(false)
  })

  it("starts from this browser's last answer, offers nothing when the server cannot say, and forgets on signing out", async () => {
    localStorage.setItem('aiAvailable', 'true')
    const { loadAiAvailability, resetAiAvailability, useAiAvailability } = await import('@/composables/useAiAvailability')
    const { aiAvailable } = useAiAvailability()
    expect(aiAvailable.value).toBe(true)

    getAIStatus.mockRejectedValue(new Error('offline'))
    expect(await loadAiAvailability(true)).toBe(false)
    expect(aiAvailable.value).toBe(false)

    getAIStatus.mockResolvedValue({ data: { available: true } })
    await loadAiAvailability(true)
    resetAiAvailability()
    expect(aiAvailable.value).toBe(false)
    expect(localStorage.getItem('aiAvailable')).toBe('false')
  })
})

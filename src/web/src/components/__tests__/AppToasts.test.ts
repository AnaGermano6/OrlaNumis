import { mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import AppToasts from '@/components/AppToasts.vue'
import { useToast } from '@/composables/useToast'

describe('AppToasts', () => {
  afterEach(() => {
    const { toasts } = useToast()
    toasts.value = []
    vi.useRealTimers()
  })

  it('shows a toast\'s button, which closes it and runs', async () => {
    vi.useFakeTimers()
    const run = vi.fn()
    const { showToast } = useToast()
    const wrapper = mount(AppToasts, { attachTo: document.body })
    showToast('455 moedas alteradas (Tema: Desporto)', 'success', 10_000, { label: 'Anular', run })
    await wrapper.vm.$nextTick()

    const button = document.querySelector<HTMLButtonElement>('[data-testid="toast-action"]')!
    expect(button.textContent?.trim()).toBe('Anular')
    // Still there after a plain toast's time.
    vi.advanceTimersByTime(4_000)
    await wrapper.vm.$nextTick()
    expect(document.querySelector('[data-testid="toast-action"]')).not.toBeNull()

    button.click()
    await wrapper.vm.$nextTick()
    expect(run).toHaveBeenCalledOnce()
    expect(document.querySelector('[data-testid="toast-action"]')).toBeNull()
    wrapper.unmount()
  })

  it('has no button on a plain toast', async () => {
    const { showToast } = useToast()
    const wrapper = mount(AppToasts, { attachTo: document.body })
    showToast('Guardado', 'success')
    await wrapper.vm.$nextTick()
    expect(document.body.textContent).toContain('Guardado')
    expect(document.querySelector('[data-testid="toast-action"]')).toBeNull()
    wrapper.unmount()
  })
})

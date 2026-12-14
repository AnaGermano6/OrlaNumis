import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import ThemeSelect from '@/components/coin/ThemeSelect.vue'
import { setLocale } from '@/i18n'
import { coinVocabulary, resetCoinVocabulary } from '@/i18n/coinVocabulary'

vi.mock('@/api/client', () => ({
  getCoinOptions: vi.fn().mockRejectedValue(new Error('offline')),
}))

describe('ThemeSelect', () => {
  beforeEach(() => {
    resetCoinVocabulary()
    coinVocabulary.themes = ['Sport', 'Fauna']
    setLocale('pt-PT')
  })
  afterEach(() => setLocale('en'))

  it('offers no theme and the themes, in Portuguese, and sets the stored value', async () => {
    const wrapper = mount(ThemeSelect, { props: { modelValue: undefined } })
    const select = wrapper.get('[data-testid="coin-theme"]')
    expect(select.findAll('option').map((option) => option.text())).toEqual(['Sem tema', 'Desporto', 'Fauna'])
    expect((select.element as HTMLSelectElement).value).toBe('')

    await select.setValue('Sport')
    expect(wrapper.emitted('update:modelValue')).toEqual([['Sport']])
  })

  it('keeps a theme the list no longer has while the coin has it', () => {
    const wrapper = mount(ThemeSelect, { props: { modelValue: 'Rivers' } })
    const select = wrapper.get('[data-testid="coin-theme"]')
    expect(select.findAll('option').map((option) => option.text())).toEqual(['Sem tema', 'Rivers', 'Desporto', 'Fauna'])
    expect((select.element as HTMLSelectElement).value).toBe('Rivers')
  })
})

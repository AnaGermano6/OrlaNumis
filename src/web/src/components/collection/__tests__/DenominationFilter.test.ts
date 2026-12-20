import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import DenominationFilter from '../DenominationFilter.vue'
import { setLocale } from '@/i18n'

const DENOMINATIONS = [
  { denomination: '1 Escudo', count: 28 },
  { denomination: '10 Escudos', count: 7 },
  { denomination: '1 Euro', count: 4 },
  { denomination: '2 Euro', count: 95 },
  { denomination: '2½ Euro', count: 2 },
  { denomination: '1/2 Penny', count: 1 },
]

const options = () => [...document.querySelectorAll<HTMLElement>('[data-testid="country-select-option"]')]

describe('DenominationFilter', () => {
  beforeEach(() => setLocale('pt-PT'))
  afterEach(() => { document.body.innerHTML = '' })

  it("lists the face values in the server's order with their counts, a typed letter finding a unit and a number an amount", async () => {
    const wrapper = mount(DenominationFilter, { props: { modelValue: '', denominations: DENOMINATIONS }, attachTo: document.body })
    const menu = wrapper.get('[data-testid="denomination-filter"]')
    expect(menu.text()).toBe('Todos os valores')

    await menu.trigger('click')
    expect(options().map((option) => option.textContent?.trim())).toEqual(['Todos os valores', '1 Escudo (28)', '10 Escudos (7)', '1 Euro (4)', '2 Euro (95)', '2½ Euro (2)', '1/2 Penny (1)'])
    // «e» the first Escudo, «eu» the first Euro.
    await menu.trigger('keydown', { key: 'e' })
    expect(menu.attributes('aria-activedescendant')).toBe(options()[1]!.id)
    await menu.trigger('keydown', { key: 'u' })
    expect(menu.attributes('aria-activedescendant')).toBe(options()[3]!.id)
    await menu.trigger('keydown', { key: 'Enter' })
    expect(wrapper.emitted('update:modelValue')).toEqual([['1 Euro']])

    // «p» the Penny, though it starts with its amount.
    await menu.trigger('click')
    await new Promise((resolve) => setTimeout(resolve, 600))
    await menu.trigger('keydown', { key: 'p' })
    expect(menu.attributes('aria-activedescendant')).toBe(options()[6]!.id)
    wrapper.unmount()
  })
})

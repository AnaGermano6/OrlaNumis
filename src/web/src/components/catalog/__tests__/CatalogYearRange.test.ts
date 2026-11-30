import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import CatalogYearRange from '../CatalogYearRange.vue'

describe('CatalogYearRange', () => {
  it('takes the years typed, an empty or impossible one as no limit', async () => {
    const wrapper = mount(CatalogYearRange, { props: { bounds: null } })
    expect(wrapper.find('[data-testid="catalog-year-slider"]').exists()).toBe(false)

    // Setting a field's value fires its change, as leaving it does.
    await wrapper.get('#catalog-year-from').setValue('1970')
    await wrapper.get('#catalog-year-to').setValue('0')
    expect(wrapper.emitted('update:yearFrom')).toEqual([[1970]])
    expect(wrapper.emitted('update:yearTo')).toEqual([[undefined]])

    await wrapper.get('#catalog-year-to').trigger('keydown', { key: 'Enter' })
    expect(wrapper.emitted('submit')).toHaveLength(1)
  })

  it("slides within the results' years, never crossing, an end of the line being no limit", async () => {
    const wrapper = mount(CatalogYearRange, { props: { bounds: { min: 1970, max: 1990 }, yearTo: 1980 } })
    const from = wrapper.get('[data-testid="catalog-year-slider-from"]')
    const to = wrapper.get('[data-testid="catalog-year-slider-to"]')
    expect((from.element as HTMLInputElement).value).toBe('1970')
    expect((to.element as HTMLInputElement).value).toBe('1980')

    await from.setValue('1975')
    await from.setValue('1985')
    await from.setValue('1970')
    expect(wrapper.emitted('update:yearFrom')).toEqual([[1975], [1980], [undefined]])

    await to.setValue('1990')
    expect(wrapper.emitted('update:yearTo')).toEqual([[undefined]])
  })
})

import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import AppTabs from '../AppTabs.vue'

const TABS = [{ id: 'a', label: 'A' }, { id: 'b', label: 'B' }, { id: 'c', label: 'C' }]

/** Lays the row out: 300 px wide, each tab 200 px, the row scrolled by `scrollLeft`. */
function layOut(row: HTMLElement) {
  row.getBoundingClientRect = () => ({ left: 0, right: 300 }) as DOMRect
  row.querySelectorAll<HTMLElement>('[role="tab"]').forEach((tab, index) => {
    tab.getBoundingClientRect = () => ({ left: index * 200 - row.scrollLeft, right: index * 200 + 200 - row.scrollLeft }) as DOMRect
  })
}

describe('AppTabs', () => {
  it('scrolls the row, not the page, to a tab chosen past its edge', async () => {
    const wrapper = mount(AppTabs, { props: { tabs: TABS, modelValue: 'a', idPrefix: 't', label: 'Tabs' }, attachTo: document.body })
    const row = wrapper.get('[role="tablist"]').element as HTMLElement
    layOut(row)

    // C (400–600) past the right edge: the row goes by 300.
    await wrapper.setProps({ modelValue: 'c' })
    expect(row.scrollLeft).toBe(300)
    // B (200–400, at -100–100 now) past the left edge: back by 100.
    await wrapper.setProps({ modelValue: 'b' })
    expect(row.scrollLeft).toBe(200)
    // Already in the row: left where it is.
    await wrapper.setProps({ modelValue: 'c' })
    expect(row.scrollLeft).toBe(300)
    wrapper.unmount()
  })
})

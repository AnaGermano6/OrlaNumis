import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import StatsPage from '@/pages/StatsPage.vue'
import { setLocale } from '@/i18n'

const load = vi.hoisted(() => vi.fn())

function mountPage() {
  return mount(StatsPage, {
    global: {
      stubs: {
        PullToRefresh: { props: ['onRefresh'], template: '<div><button class="refresh" @click="onRefresh()" /><slot /></div>' },
        CollectionOverviewTabs: { template: '<section class="stub-overview" />', methods: { load } },
      },
    },
  })
}

describe('StatsPage', () => {
  beforeEach(() => {
    setLocale('pt-PT')
    document.body.innerHTML = '<div id="desktop-page-title"></div><div id="desktop-page-actions"></div>'
  })

  afterEach(() => {
    document.body.innerHTML = ''
    setLocale('en')
    vi.clearAllMocks()
  })

  it('shows the whole collection, its coins and its banknotes in their tabs, and nothing else', () => {
    const wrapper = mountPage()

    expect(wrapper.get('h1').text()).toBe('Estatísticas')
    expect(wrapper.find('.stub-overview').exists()).toBe(true)
    // What the collection is made of is in the tabs now: no page of its own to go to.
    expect(wrapper.find('a').exists()).toBe(false)
    expect(wrapper.find('[data-testid="stats-divider"]').exists()).toBe(false)
  })

  it('loads the tabs again on a pull to refresh', async () => {
    const wrapper = mountPage()
    await wrapper.get('.refresh').trigger('click')
    expect(load).toHaveBeenCalledTimes(1)
  })
})

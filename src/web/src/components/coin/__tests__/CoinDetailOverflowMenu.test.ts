import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import CoinDetailOverflowMenu from '../CoinDetailOverflowMenu.vue'
import { setLocale } from '@/i18n'

const ai = vi.hoisted(() => ({ available: false }))
vi.mock('@/composables/useAiAvailability', async () => {
  const { ref } = await import('vue')
  return { useAiAvailability: () => ({ aiAvailable: ref(ai.available) }) }
})

const RouterLinkStub = { props: ['to'], template: '<a :href="to"><slot /></a>' }

async function openMenu() {
  const wrapper = mount(CoinDetailOverflowMenu, {
    props: { coinId: 7 },
    global: { stubs: { RouterLink: RouterLinkStub, 'router-link': RouterLinkStub, teleport: true } },
  })
  await wrapper.get('button[aria-label]').trigger('click')
  return wrapper
}

describe('CoinDetailOverflowMenu', () => {
  beforeEach(() => setLocale('pt-PT'))

  it("offers a coin's or banknote's AI analysis only when the AI can be used, as the agent", async () => {
    ai.available = false
    const without = await openMenu()
    const links = without.findAll('a').map((link) => link.attributes('href'))
    expect(links).toEqual(['/coin/7/health'])

    ai.available = true
    const withAi = await openMenu()
    expect(withAi.findAll('a').map((link) => link.attributes('href'))).toEqual(['/coin/7/health', '/coin/7/analysis'])
  })

  it('does not list the section it is shown on', async () => {
    ai.available = true
    const wrapper = mount(CoinDetailOverflowMenu, {
      props: { coinId: 7, exceptPath: '/coin/7/health' },
      global: { stubs: { RouterLink: RouterLinkStub, 'router-link': RouterLinkStub, teleport: true } },
    })
    await wrapper.get('button[aria-label]').trigger('click')
    expect(wrapper.findAll('a').map((link) => link.attributes('href'))).toEqual(['/coin/7/analysis'])
  })
})


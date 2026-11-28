import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import SettingsMenuOrder from '@/components/settings/SettingsMenuOrder.vue'
import { useNavMenu } from '@/composables/useNavMenu'
import { loadAiAvailability } from '@/composables/useAiAvailability'

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({ user: { id: 3 } }),
}))

const ai = vi.hoisted(() => ({ available: true }))
vi.mock('@/api/client', () => ({ getAIStatus: async () => ({ data: { available: ai.available } }) }))

function order(wrapper: ReturnType<typeof mount>) {
  return wrapper.findAll('li').map((row) => row.attributes('data-id'))
}

describe('SettingsMenuOrder', () => {
  beforeEach(async () => {
    localStorage.clear()
    ai.available = true
    await loadAiAvailability(true)
  })

  it("lists the menu's sections, each moved up or down; the menu follows and the order is kept for the account", async () => {
    const wrapper = mount(SettingsMenuOrder)
    expect(order(wrapper)).toEqual(['collection', 'lookup', 'agent', 'stats', 'sets'])
    expect(wrapper.findAll('li').map((row) => row.text())).toEqual(['Collection', 'Identify Coin', 'Agent', 'Stats', 'Sets'])
    // The first goes no higher, the last no lower.
    const rows = wrapper.findAll('li')
    expect(rows[0]!.get('[data-testid="menu-order-up"]').attributes('disabled')).toBeDefined()
    expect(rows[4]!.get('[data-testid="menu-order-down"]').attributes('disabled')).toBeDefined()
    expect(rows[0]!.get('[data-testid="menu-order-down"]').attributes('aria-label')).toBe('Move Collection down')

    await rows[0]!.get('[data-testid="menu-order-down"]').trigger('click')
    expect(order(wrapper)).toEqual(['lookup', 'collection', 'agent', 'stats', 'sets'])
    await wrapper.get('li[data-id="sets"] [data-testid="menu-order-up"]').trigger('click')
    expect(order(wrapper)).toEqual(['lookup', 'collection', 'agent', 'sets', 'stats'])

    expect(JSON.parse(localStorage.getItem('sidebarNavOrder:3')!)).toEqual(['lookup', 'collection', 'agent', 'sets', 'stats'])
    // The menu in the top bar reads the same order.
    expect(useNavMenu().items.value.map((item) => item.id)).toEqual(['lookup', 'collection', 'agent', 'sets', 'stats'])
  })

  it('keeps an order chosen before, leaving out what is no longer a section and adding the new ones', () => {
    localStorage.setItem('sidebarNavOrder:3', JSON.stringify(['stats', 'add-coin', 'agent']))
    const wrapper = mount(SettingsMenuOrder)
    expect(order(wrapper)).toEqual(['stats', 'agent', 'collection', 'lookup', 'sets'])
  })

  it('leaves out identifying a coin and the agent without the AI, and moves the others around them', async () => {
    ai.available = false
    await loadAiAvailability(true)
    const wrapper = mount(SettingsMenuOrder)
    expect(order(wrapper)).toEqual(['collection', 'stats', 'sets'])

    await wrapper.get('li[data-id="stats"] [data-testid="menu-order-up"]').trigger('click')
    expect(order(wrapper)).toEqual(['stats', 'collection', 'sets'])
    // Those not shown keep their places.
    expect(JSON.parse(localStorage.getItem('sidebarNavOrder:3')!)).toEqual(['stats', 'lookup', 'agent', 'collection', 'sets'])
  })
})

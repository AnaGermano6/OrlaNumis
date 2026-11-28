import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { defineComponent, h } from 'vue'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createRouter, createWebHistory, RouterView, type Router } from 'vue-router'
import { currentBackFallback, menuLink, useBackButton, useBackFallback } from '@/composables/useBackNavigation'

// The browser's history, as the app has it: the entry before is in its state.
const Health = defineComponent({
  setup() {
    useBackFallback('/stats', 'Back to Stats')
    return () => h('p', 'Health')
  },
})
const Page = defineComponent({ setup: () => () => h('p') })

const Shell = defineComponent({
  setup() {
    const { visible, label, goBack } = useBackButton()
    return () => h('div', [visible.value ? h('button', { 'data-testid': 'back', 'aria-label': label.value, onClick: goBack }) : null, h(RouterView)])
  },
})

let router: Router
let wrapper: VueWrapper | null = null

async function mountShell() {
  wrapper = mount(Shell, { global: { plugins: [router] } })
  await flushPromises()
}

// The browser goes back after a task.
async function wentBack() {
  await new Promise((resolve) => setTimeout(resolve, 20))
  await flushPromises()
}

function back() {
  return wrapper!.find('[data-testid="back"]')
}

describe('useBackNavigation', () => {
  beforeEach(() => {
    window.history.replaceState(null, '', '/')
    router = createRouter({
      history: createWebHistory(),
      routes: [
        { path: '/login', component: Page },
        { path: '/', component: Page, meta: { requiresAuth: true } },
        { path: '/stats', component: Page, meta: { requiresAuth: true } },
        { path: '/stats/health', component: Health, meta: { requiresAuth: true } },
      ],
    })
  })

  afterEach(() => {
    wrapper?.unmount()
    wrapper = null
  })

  it('goes back to the page it was reached from through a link, where it was', async () => {
    await router.push('/stats')
    await mountShell()
    expect(back().exists()).toBe(false)

    await router.push('/')
    expect(back().attributes('aria-label')).toBe('Back')
    await back().trigger('click')
    await wentBack()
    expect(router.currentRoute.value.path).toBe('/stats')
    expect(back().exists()).toBe(false)
  })

  it("has nothing to go back to from the menu's pages but the page they are under", async () => {
    await router.push('/stats')
    await mountShell()

    await router.push(menuLink('/'))
    expect(back().exists()).toBe(false)
    // The page keeps saying it is the menu's when it changes its address.
    await router.replace({ query: { country: 'PT' } })
    expect(back().exists()).toBe(false)

    await router.push(menuLink('/stats/health'))
    expect(currentBackFallback()).toEqual({ to: '/stats', label: 'Back to Stats' })
    expect(back().attributes('aria-label')).toBe('Back to Stats')
    await back().trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/stats')
    expect(currentBackFallback()).toBeNull()
  })

  it('goes back through history, not to the page above, when reached through a link', async () => {
    await router.push('/')
    await mountShell()

    await router.push('/stats/health')
    expect(back().attributes('aria-label')).toBe('Back')
    await back().trigger('click')
    await wentBack()
    expect(router.currentRoute.value.path).toBe('/')
  })

  it('does not go back to signing in', async () => {
    await router.push('/login')
    await mountShell()

    await router.push('/stats')
    expect(back().exists()).toBe(false)
  })
})

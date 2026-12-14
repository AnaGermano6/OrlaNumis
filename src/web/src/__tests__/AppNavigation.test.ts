import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter, type Router } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import en from '@/i18n/locales/en'

const __filename = fileURLToPath(import.meta.url)
const __dirname = path.dirname(__filename)
const appPath = path.resolve(__dirname, '../App.vue')
// The menu's sections and their pages.
const menuPath = path.resolve(__dirname, '../composables/useNavMenu.ts')

const mockIsMobile = vi.hoisted(() => ({ value: false }))
const mockGetSets = vi.hoisted(() => vi.fn())
const mockAi = vi.hoisted(() => ({ available: true }))

vi.mock('@/composables/useLayout', async () => {
  const { ref } = await import('vue')
  return { useLayout: () => ({ isMobile: ref(mockIsMobile.value) }) }
})

vi.mock('virtual:pwa-register', () => ({
  registerSW: () => vi.fn(async () => undefined),
}))

// Public-dir asset referenced by App.vue's brand <img>; the Vitest module
// runner cannot resolve root-absolute public assets.
vi.mock('/coin-logo.jpg', () => ({ default: '/coin-logo.jpg' }))

vi.mock('@/api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/api/client')>()
  return {
    ...actual,
    getSets: (...args: unknown[]) => mockGetSets(...args),
    getMe: vi.fn(async () => ({ data: { id: 1, emailMissing: false, createdAt: '2020-01-01T00:00:00Z' } })),
    getAIStatus: vi.fn(async () => ({ data: { available: mockAi.available } })),
    getCoinOptions: vi.fn(async () => ({ data: { categories: [], eras: [], labels: {} } })),
    updateProfile: vi.fn(async () => ({ data: {} })),
  }
})

describe('App menu sections', () => {
  it('offers the overview, the gallery and the banknotes under Collection, without the removed tray views', () => {
    const source = fs.readFileSync(menuPath, 'utf8')
    const routerSource = fs.readFileSync(path.resolve(__dirname, '../router/index.ts'), 'utf8')

    expect(source).toContain("labelKey: 'nav.collectionOverview', to: '/collection'")
    expect(source).toContain("labelKey: 'nav.gallery', to: '/'")
    expect(source).toContain("labelKey: 'nav.banknotes', to: '/banknotes'")
    // The trade list, on a page of its own, after the wishlist.
    expect(source).toContain("{ id: 'collection-wishlist', labelKey: 'nav.wishlist', to: '/wishlist' },\n      { id: 'collection-trades', labelKey: 'nav.trades', to: '/trades' },")
    expect(routerSource).toContain("path: '/trades'")
    // The installed app opens on the new releases.
    expect(fs.readFileSync(path.resolve(__dirname, '../../vite.config.ts'), 'utf8')).toContain("start_url: '/collection'")
    expect(routerSource).toContain("path: '/collection'")
    expect(source).not.toContain("to: '/tray'")
    expect(source).not.toContain("to: '/storage-trays'")
    // Old links open the gallery.
    expect(routerSource).toContain("{ path: '/:pathMatch(.*)*', name: 'not-found', redirect: '/' }")
  })

  it('renders Stats as a section with dedicated route children', () => {
    const source = fs.readFileSync(menuPath, 'utf8')

    expect(source).toContain("labelKey: 'nav.stats'")
    expect(source).toContain("labelKey: 'nav.timeline', to: '/stats/timeline'")
    expect(source).toContain("labelKey: 'nav.map', to: '/stats/mint-map'")
    expect(source).toContain("labelKey: 'nav.health', to: '/stats/health'")
    // The value details page was removed.
    expect(source).not.toContain("to: '/stats/value-trends'")
    expect([en.nav.stats, en.nav.timeline, en.nav.map, en.nav.health])
      .toEqual(['Stats', 'Timeline', 'Map', 'Health'])
    expect(source).not.toContain("id: 'stats-emperors'")
    expect(source).not.toContain("to: '/stats/emperors'")
    expect(source).not.toContain("id: 'timeline'")
    expect(source).not.toContain("labelKey: 'nav.collectionDistribution'")
    expect(source).not.toContain('#collection-health')
    expect(source).not.toContain('#value-over-time')
  })

  it('renders Sets as a section, without the removed Emperors, pins, notifications or Quick Access', () => {
    const source = fs.readFileSync(menuPath, 'utf8')

    expect(source).toContain("labelKey: 'nav.sets'")
    expect(source).toContain("labelKey: 'nav.mySets', to: '/sets'")
    expect([en.nav.sets, en.nav.mySets]).toEqual(['Sets', 'My Sets'])
    expect(source).not.toContain('emperor')
    expect(source).not.toContain('sets-pinned-')
    expect(source).not.toContain('/notifications')
    expect(source).not.toContain('/quick-access')
  })

  it('uses Identify Coin as the single merged quick capture entry point', () => {
    const source = fs.readFileSync(menuPath, 'utf8')
    const app = fs.readFileSync(appPath, 'utf8')

    expect(source).not.toContain("id: 'quick-capture'")
    expect(source).not.toContain("labelKey: 'nav.quickCapture'")
    expect(source).not.toContain("to: '/quick-capture'")
    expect(source).toContain("id: 'lookup'")
    expect(source).toContain("labelKey: 'nav.identifyCoin'")
    expect(source).toContain("to: '/lookup'")
    // Adding a coin (or a banknote) is the floating +.
    const addFab = fs.readFileSync(path.resolve(__dirname, '../components/nav/AddFab.vue'), 'utf8')
    expect(app).toContain('<AddFab')
    expect(addFab).toContain("{ id: 'coin', label: t('nav.addCoin'), icon: Coins, to: '/add' }")
    expect(addFab).toContain("{ id: 'banknote', label: t('banknotes.add'), icon: Banknote, to: '/banknotes/add' }")
    expect([en.nav.identifyCoin, en.nav.addCoin]).toEqual(['Identify Coin', 'Add Coin'])
  })

  it('preserves AI intake identification navigation without adding Quick Capture AI expansion', () => {
    const source = fs.readFileSync(menuPath, 'utf8')
    const routerSource = fs.readFileSync(path.resolve(__dirname, '../router/index.ts'), 'utf8')

    expect(source).toContain("id: 'lookup'")
    expect(source).toContain("labelKey: 'nav.identifyCoin'")
    expect(source).toContain("to: '/lookup'")
    expect(routerSource).toContain("path: '/lookup'")
    expect(routerSource).not.toContain('/quick-capture/intake')
    expect(routerSource).not.toContain('/quick-capture/ai')
  })

  it('has no Getting Started link: the guide opens from the first-login prompt and Settings → Help', () => {
    const source = fs.readFileSync(appPath, 'utf8')

    expect(source).not.toContain('gettingStarted')
    // The first-login prompt still opens the guide.
    expect(source).toContain('@click="openOnboardingGuide"')
    expect(source).toContain("query: { tab: 'help' }")
  })

  it('has no shipment tracker, auctions or calendar: their old addresses lead elsewhere', () => {
    const source = fs.readFileSync(menuPath, 'utf8')
    const routerSource = fs.readFileSync(path.resolve(__dirname, '../router/index.ts'), 'utf8')

    for (const id of ['shipments', 'auctions', 'calendar']) expect(source).not.toContain(`id: '${id}'`)
    expect(routerSource).not.toContain('CoinDetailShipmentPage')
    expect(routerSource).not.toContain('CalendarPage')
    for (const path of ['/coin/:id/shipment', '/auctions', '/calendar']) expect(routerSource).not.toContain(`path: '${path}'`)
    expect(routerSource).toContain("{ path: '/:pathMatch(.*)*', name: 'not-found', redirect: '/' }")
  })

  it('keeps the same app-wide Agent drawer entry points for legacy chat and Coin Copilot', () => {
    const source = fs.readFileSync(appPath, 'utf8')

    expect(fs.readFileSync(menuPath, 'utf8')).toContain('{ id: \'agent\', labelKey: \'nav.agent\'')
    expect(source).toContain('handleAgentFabClick')
    expect(source).toContain('<CoinSearchChat v-if="showChat && aiAvailable"')
    expect(source.match(/<CoinSearchChat v-if="showChat && aiAvailable"/g) ?? []).toHaveLength(1)
  })
})

// Behavioural coverage for the mounted top bar and its menu.
describe('App top bar', () => {
  let router: Router
  let wrapper: VueWrapper | null = null
  // The wishlist's dialogs opened by the floating +.
  const addDialogs: string[] = []

  async function mountApp(initialPath = '/') {
    const DesktopPageContext = (await import('../components/DesktopPageContext.vue')).default
    const ContextPage = {
      components: { DesktopPageContext },
      template: `
        <DesktopPageContext title="Wishlist">
          <template #actions><button aria-label="Add to wishlist">Add</button></template>
        </DesktopPageContext>
        <div>Context page</div>
      `,
    }
    const { useBackFallback } = await import('../composables/useBackNavigation')
    const { useFloatingAdd } = await import('../composables/useFloatingButtons')
    // A page under another: the sets'.
    const UnderSets = { setup: () => useBackFallback('/sets', 'Back to Sets'), template: '<div>Under the sets</div>' }
    // A page adding something besides: a wanted coin, in a dialog.
    const Wishlist = { setup: () => useFloatingAdd({ action: () => addDialogs.push('dialog'), label: 'Add to wishlist' }), template: '<div>Wishlist</div>' }
    router = createRouter({
      history: createMemoryHistory(),
      routes: [
        { path: '/', name: 'collection', component: { template: '<div />' } },
        { path: '/under-sets', name: 'under-sets', component: UnderSets },
        { path: '/wishlist', name: 'wishlist', component: Wishlist },
        { path: '/sets', name: 'sets', component: { template: '<div />' } },
        { path: '/sets/:id', name: 'set-detail', component: { template: '<div />' } },
        { path: '/context', name: 'context', component: ContextPage },
        { path: '/plain', name: 'plain', component: { template: '<div>Plain page</div>' } },
        { path: '/login', name: 'login', component: { template: '<div />' } },
        { path: '/:pathMatch(.*)*', name: 'catch-all', component: { template: '<div />' } },
      ],
    })
    await router.push(initialPath)
    await router.isReady()

    const App = (await import('../App.vue')).default
    wrapper = mount(App, {
      attachTo: document.body,
      global: {
        plugins: [router],
        stubs: {
          CoinSearchChat: true,
          AppDialog: true,
          AppToasts: true,
          PwaInstallPrompt: true,
          PwaUpdateBanner: true,
        },
      },
    })
    await flushPromises()
    return wrapper
  }

  beforeEach(() => {
    vi.clearAllMocks()
    localStorage.clear()
    localStorage.setItem('token', 'test-token')
    localStorage.setItem('user', JSON.stringify({ id: 1, username: 'tester', role: 'user' }))
    setActivePinia(createPinia())
    mockIsMobile.value = false
    mockAi.available = true
    mockGetSets.mockReset()
  })

  afterEach(() => {
    wrapper?.unmount()
    wrapper = null
    document.body.innerHTML = ''
  })

  it("shows a page's title and actions at its top, and the next page's own", async () => {
    await mountApp('/context')

    const context = wrapper!.get('main [data-testid="page-context"]')
    expect(context.get('h1').text()).toBe('Wishlist')
    expect(context.get('[aria-label="Add to wishlist"]').text()).toBe('Add')

    await router.push('/plain')
    await flushPromises()
    expect(wrapper!.find('[data-testid="page-context"]').exists()).toBe(false)
  })

  it('has the menu in the top bar on a wider screen, its pages in lists, and the account on the right', async () => {
    await mountApp('/sets/7')

    const menu = wrapper!.get('nav [data-testid="top-nav"]')
    expect(menu.findAll(':scope > ul > li').map((item) => item.attributes('data-id'))).toEqual(['collection', 'lookup', 'agent', 'stats', 'sets'])
    expect(wrapper!.find('aside').exists()).toBe(false)
    expect(wrapper!.find('[role="group"][aria-label="Language"]').exists()).toBe(true)
    expect(wrapper!.find('[data-testid="add-coin"]').exists()).toBe(false)
    expect(wrapper!.get('[data-testid="brand-home"]').attributes('href')).toBe('/collection')

    // The wishlist is under the collection.
    await menu.get('li[data-id="collection"] button').trigger('click')
    const collection = menu.findAll('li[data-id="collection"] a')
    expect(collection.map((link) => link.attributes('href'))).toEqual(['/collection', '/', '/banknotes', '/wishlist', '/trades'])
    await menu.get('li[data-id="collection"] button').trigger('click')

    // The statistics' own page comes first in their list.
    await menu.get('li[data-id="stats"] button').trigger('click')
    expect(menu.findAll('li[data-id="stats"] a').map((link) => link.attributes('href'))).toEqual(['/stats', '/stats/timeline', '/stats/mint-map', '/stats/extinct', '/stats/health', '/stats/themes'])
    await menu.get('li[data-id="stats"] button').trigger('click')

    // The page open is under Sets.
    const sets = menu.get('li[data-id="sets"] button')
    expect(sets.classes()).toContain('text-gold')
    await sets.trigger('click')
    const links = menu.findAll('li[data-id="sets"] a')
    expect(links.map((link) => link.text())).toEqual(['My Sets', 'Commemorative catalogue', 'Euro grid'])
    expect(links.map((link) => link.attributes('href'))).toEqual(['/sets', '/sets/commemoratives', '/sets/euro-grid'])

    // The account's menu: settings and signing out.
    await wrapper!.get('[data-testid="account-menu"] button').trigger('click')
    const account = wrapper!.get('[data-testid="account-menu"]')
    expect(account.findAll('a').map((link) => link.attributes('href'))).toEqual(['/settings'])
    await account.findAll('button').find((button) => button.text() === 'Logout')!.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/login')
  })

  it('marks only the most specific page open in a menu list', async () => {
    await mountApp('/stats/timeline')

    const menu = wrapper!.get('nav [data-testid="top-nav"]')
    await menu.get('li[data-id="stats"] button').trigger('click')
    const current = menu.findAll('li[data-id="stats"] a').filter((link) => link.classes().includes('text-gold'))
    expect(current.map((link) => link.attributes('href'))).toEqual(['/stats/timeline'])
  })

  it("on a phone has the menu in the top bar too: its icons, a section's pages across the screen, adding a coin and the account", async () => {
    mockIsMobile.value = true
    await mountApp('/sets/7')

    const menu = wrapper!.get('nav [data-testid="top-nav"]')
    expect(menu.findAll(':scope > ul > li').map((item) => item.attributes('data-id'))).toEqual(['collection', 'lookup', 'agent', 'stats', 'sets'])
    expect(wrapper!.find('aside').exists()).toBe(false)
    expect(wrapper!.get('[data-testid="brand-home"]').attributes('href')).toBe('/collection')
    // Only their icons, each named for screen readers; the open page's marked.
    const sets = menu.get('li[data-id="sets"] button')
    expect(sets.text()).toBe('')
    expect(sets.attributes('aria-label')).toBe('Sets')
    expect(sets.classes()).toContain('text-gold')

    // Its pages are read only once opened, across the screen, under its name.
    expect(menu.find('li[data-id="sets"] a').exists()).toBe(false)
    await sets.trigger('click')
    const panel = menu.get('li[data-id="sets"] [data-sheet]')
    expect(panel.get('p').text()).toBe('Sets')
    expect(panel.findAll('a').map((link) => link.text())).toEqual(['My Sets', 'Commemorative catalogue', 'Euro grid'])
    expect(panel.findAll('a').map((link) => link.attributes('href'))).toEqual(['/sets', '/sets/commemoratives', '/sets/euro-grid'])
    expect(mockGetSets).not.toHaveBeenCalled()
    // A second tap closes it.
    await sets.trigger('click')
    expect(menu.find('li[data-id="sets"] a').exists()).toBe(false)

    // Adding a coin floats; the language is in Settings.
    expect(wrapper!.find('[data-testid="add-coin"]').exists()).toBe(false)
    expect(document.body.querySelector('[data-testid="add-fab"]')).not.toBeNull()
    expect(wrapper!.find('[role="group"][aria-label="Language"]').exists()).toBe(false)

    // The account's menu, across the screen too.
    await wrapper!.get('[data-testid="account-menu"] button').trigger('click')
    const account = wrapper!.get('[data-testid="account-menu"] [data-sheet]')
    expect(account.findAll('a').map((link) => link.attributes('href'))).toEqual(['/settings'])
  })

  it('opens the agent from its section of the menu', async () => {
    mockIsMobile.value = true
    await mountApp()

    expect(wrapper!.findComponent({ name: 'CoinSearchChat' }).exists()).toBe(false)
    await wrapper!.get('nav [data-testid="top-nav"] li[data-id="agent"] button').trigger('click')
    expect(wrapper!.findComponent({ name: 'CoinSearchChat' }).exists()).toBe(true)
  })

  it('shows the sections in the order chosen in Settings', async () => {
    localStorage.setItem('sidebarNavOrder:1', JSON.stringify(['sets', 'add-coin', 'collection']))
    await mountApp()

    const menu = wrapper!.get('nav [data-testid="top-nav"]')
    expect(menu.findAll(':scope > ul > li').map((item) => item.attributes('data-id'))).toEqual(['sets', 'collection', 'lookup', 'agent', 'stats'])
  })

  it("shows the arrow back where there is a page to go back to: on a phone in the brand's place", async () => {
    await mountApp('/plain')
    expect(wrapper!.find('[data-testid="app-back"]').exists()).toBe(false)
    expect(wrapper!.find('[data-testid="brand-home"]').exists()).toBe(true)
    wrapper!.unmount()

    await mountApp('/under-sets')
    expect(wrapper!.get('[data-testid="app-back"]').attributes('aria-label')).toBe('Back to Sets')
    expect(wrapper!.find('[data-testid="brand-home"]').exists()).toBe(true)
    wrapper!.unmount()

    mockIsMobile.value = true
    await mountApp('/under-sets')
    expect(wrapper!.find('[data-testid="brand-home"]').exists()).toBe(false)
    await wrapper!.get('[data-testid="app-back"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/sets')
    expect(wrapper!.find('[data-testid="app-back"]').exists()).toBe(false)
    expect(wrapper!.find('[data-testid="brand-home"]').exists()).toBe(true)
  })

  it('offers neither identifying a coin nor the agent while the AI the admin set up cannot be used', async () => {
    mockAi.available = false
    mockIsMobile.value = true
    await mountApp('/sets')

    const menu = wrapper!.get('nav [data-testid="top-nav"]')
    expect(menu.findAll(':scope > ul > li').map((item) => item.attributes('data-id'))).toEqual(['collection', 'stats', 'sets'])
    expect(document.body.querySelector('[aria-label="Open AI Agent"]')).toBeNull()
  })

  it('floats the only + on every page but the adding ones: a coin or a banknote to choose, and what the page adds', async () => {
    const q = (selector: string) => document.body.querySelector<HTMLElement>(selector)
    const options = () => [...document.body.querySelectorAll<HTMLElement>('[data-testid="add-menu"] [role="menuitem"]')]
    await mountApp('/plain')
    const fab = q('[data-testid="add-fab"]')!
    expect(fab.getAttribute('aria-label')).toBe('Add')
    expect(q('[data-testid="add-menu"]')).toBeNull()

    // A tap opens the choice; a tap elsewhere closes it.
    fab.click()
    await flushPromises()
    expect(fab.getAttribute('aria-expanded')).toBe('true')
    expect(options().map((option) => [option.textContent?.trim(), option.getAttribute('href')])).toEqual([['Add Coin', '/add'], ['Add banknote', '/banknotes/add']])
    document.body.click()
    await flushPromises()
    expect(q('[data-testid="add-menu"]')).toBeNull()

    // The wishlist's adds a wanted coin in its dialog besides.
    await router.push('/wishlist')
    await flushPromises()
    q('[data-testid="add-fab"]')!.click()
    await flushPromises()
    expect(options().map((option) => option.textContent?.trim())).toEqual(['Add Coin', 'Add banknote', 'Add to wishlist'])
    addDialogs.length = 0
    q('[data-testid="add-page"]')!.click()
    await flushPromises()
    expect(addDialogs).toEqual(['dialog'])
    expect(q('[data-testid="add-menu"]')).toBeNull()

    for (const adding of ['/add', '/banknotes/add']) {
      await router.push(adding)
      await flushPromises()
      expect(q('[data-testid="add-fab"]')).toBeNull()
    }
    wrapper!.unmount()

    // On a phone too, above the agent's button.
    mockIsMobile.value = true
    await mountApp('/plain')
    expect(q('[data-testid="add-fab"]')?.parentElement?.style.bottom).toBe('calc(88px + env(safe-area-inset-bottom))')
  })

  it('has no notification bell or Quick Access link', async () => {
    await mountApp()

    expect(wrapper!.find('nav a[aria-label="Notifications"]').exists()).toBe(false)
    expect(wrapper!.find('nav a[aria-label="Quick Access"]').exists()).toBe(false)
  })

  it("signs out to the login page from a phone's account menu", async () => {
    mockIsMobile.value = true
    await mountApp()

    await wrapper!.get('[data-testid="account-menu"] button').trigger('click')
    const logoutButton = wrapper!.get('[data-testid="account-menu"]').findAll('button').find((el) => el.text() === 'Logout')
    await logoutButton!.trigger('click')
    await flushPromises()

    expect(router.currentRoute.value.path).toBe('/login')
    expect(useAuthStore().user).toBeNull()
  })
})

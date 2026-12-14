// The app's menu: its sections, in the order the account chose (Settings →
// Appearance), those with pages under them with their pages. The top bar
// shows it, on a phone as on a wider screen. The order is kept in this
// browser, for each account. Identifying a coin and the agent are there
// only when the AI the admin set up can be used.
import { computed, markRaw, ref, type Component } from 'vue'
import { BarChart3, Bot, Landmark, Layers3, Search } from 'lucide-vue-next'
import { useAuthStore } from '@/stores/auth'
import { useAiAvailability } from '@/composables/useAiAvailability'
import { t, type MessageKey } from '@/i18n'

export interface NavSection {
  id: string
  labelKey: MessageKey
  icon: Component
  /** Its page; none for the agent, which opens the chat. */
  to?: string
  /** Offered only when the AI the admin set up can be used. */
  requiresAi?: boolean
  children?: { id: string; labelKey: MessageKey; to: string }[]
}

export interface NavMenuItem {
  id: string
  label: string
  icon: Component
  to?: string
  children?: { id: string; label: string; to: string }[]
}

export const NAV_SECTIONS: NavSection[] = [
  {
    id: 'collection',
    labelKey: 'nav.collection',
    icon: markRaw(Landmark),
    to: '/collection',
    children: [
      { id: 'collection-overview', labelKey: 'nav.collectionOverview', to: '/collection' },
      { id: 'collection-gallery', labelKey: 'nav.gallery', to: '/' },
      { id: 'collection-banknotes', labelKey: 'nav.banknotes', to: '/banknotes' },
      { id: 'collection-wishlist', labelKey: 'nav.wishlist', to: '/wishlist' },
      { id: 'collection-trades', labelKey: 'nav.trades', to: '/trades' },
    ],
  },
  {
    id: 'lookup',
    labelKey: 'nav.identifyCoin',
    icon: markRaw(Search),
    to: '/lookup',
    requiresAi: true,
    children: [
      { id: 'lookup-identify', labelKey: 'nav.identifyCoin', to: '/lookup' },
      { id: 'lookup-history', labelKey: 'nav.analysisHistory', to: '/deep-analysis/history' },
    ],
  },
  { id: 'agent', labelKey: 'nav.agent', icon: markRaw(Bot), requiresAi: true },
  {
    id: 'stats',
    labelKey: 'nav.stats',
    icon: markRaw(BarChart3),
    to: '/stats',
    children: [
      { id: 'stats-overview', labelKey: 'nav.stats', to: '/stats' },
      { id: 'stats-timeline', labelKey: 'nav.timeline', to: '/stats/timeline' },
      { id: 'stats-map', labelKey: 'nav.map', to: '/stats/mint-map' },
      { id: 'stats-extinct', labelKey: 'nav.extinctCountries', to: '/stats/extinct' },
      { id: 'stats-health', labelKey: 'nav.health', to: '/stats/health' },
      { id: 'stats-themes', labelKey: 'nav.themeSuggestions', to: '/stats/themes' },
    ],
  },
  {
    id: 'sets',
    labelKey: 'nav.sets',
    icon: markRaw(Layers3),
    to: '/sets',
    children: [
      { id: 'sets-list', labelKey: 'nav.mySets', to: '/sets' },
      { id: 'sets-commemoratives', labelKey: 'nav.commemorativeCatalogue', to: '/sets/commemoratives' },
      { id: 'sets-euro-grid', labelKey: 'nav.euroGrid', to: '/sets/euro-grid' },
    ],
  },
]

// Bumped when an order is saved, so every menu shown reads it again.
const saved = ref(0)

function readOrder(key: string): string[] {
  try {
    const value: unknown = JSON.parse(localStorage.getItem(key) ?? '[]')
    return Array.isArray(value) ? value.filter((id): id is string => typeof id === 'string') : []
  } catch {
    return []
  }
}

// The sections in the order saved; those it does not name (new ones) after
// them, and the ids it names that are no longer sections left out.
function inOrder(order: string[]): NavSection[] {
  const byId = new Map(NAV_SECTIONS.map((section) => [section.id, section]))
  const sections: NavSection[] = []
  for (const id of order) {
    const section = byId.get(id)
    if (section) {
      sections.push(section)
      byId.delete(id)
    }
  }
  return [...sections, ...byId.values()]
}

/** The menu's sections, translated, in the account's order; and moving one. */
export function useNavMenu() {
  const auth = useAuthStore()
  // The key the side menu kept the order under, so an order chosen there stays.
  const key = computed(() => `sidebarNavOrder:${auth.user?.id || 'default'}`)
  const { aiAvailable } = useAiAvailability()
  const sections = computed(() => {
    void saved.value
    return inOrder(readOrder(key.value))
  })
  const shown = computed(() => sections.value.filter((section) => !section.requiresAi || aiAvailable.value))
  const items = computed<NavMenuItem[]>(() => shown.value.map((section) => ({
    id: section.id,
    label: t(section.labelKey),
    icon: section.icon,
    to: section.to,
    children: section.children?.map((child) => ({ id: child.id, label: t(child.labelKey), to: child.to })),
  })))

  /** Moves a section one place up (-1) or down (+1) among those shown; those not shown keep their places. */
  function move(id: string, step: -1 | 1) {
    const visible = shown.value.map((section) => section.id)
    const from = visible.indexOf(id)
    const to = from + step
    if (from < 0 || to < 0 || to >= visible.length) return
    visible.splice(to, 0, ...visible.splice(from, 1))
    let next = 0
    const order = sections.value.map((section) => (visible.includes(section.id) ? visible[next++]! : section.id))
    try {
      localStorage.setItem(key.value, JSON.stringify(order))
    } catch {
      // Without storage (a private window that refuses it) the order stays as it was.
    }
    saved.value += 1
  }

  return { items, move }
}

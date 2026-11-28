// Going back to the page before: the top bar's arrow. A page reached
// through a link of another page of the app goes back to that page, as the
// browser's back would (where it was left); a page under another (a set's,
// the map's…) names that one, to go to when it was opened otherwise (from
// the menu, or from outside the app). The menu's links say so in the
// history entry they make: a page opened from the menu has nothing to go
// back to but the page it is under.
import { computed, onBeforeUnmount, onMounted, shallowRef, toValue, type MaybeRefOrGetter } from 'vue'
import { useRoute, useRouter, type RouteLocationRaw } from 'vue-router'
import { t } from '@/i18n'

/** The history state of a navigation from the menu (kept when the page then replaces its address). */
export const MENU_NAVIGATION = { menu: true }

/** A link of the menu: the page, and the state saying it is the menu's. */
export function menuLink(path: string): RouteLocationRaw {
  return { path, state: MENU_NAVIGATION }
}

interface Fallback {
  to: () => RouteLocationRaw
  label: () => string
}

// The pages shown that name the page they are under: the last mounted is the one shown.
const fallbacks = shallowRef<Fallback[]>([])
const fallback = computed(() => {
  const last = fallbacks.value.at(-1)
  return last ? { to: last.to(), label: last.label() } : null
})

/** The page the shown one is under, as it names it; none when it names none. */
export function currentBackFallback(): { to: RouteLocationRaw; label: string } | null {
  return fallback.value
}

/** The page the current one is under, and the arrow's name for it ("Voltar aos conjuntos"). */
export function useBackFallback(to: MaybeRefOrGetter<RouteLocationRaw>, label: MaybeRefOrGetter<string>) {
  const entry: Fallback = { to: () => toValue(to), label: () => toValue(label) }
  onMounted(() => {
    fallbacks.value = [...fallbacks.value, entry]
  })
  onBeforeUnmount(() => {
    fallbacks.value = fallbacks.value.filter((other) => other !== entry)
  })
}

/** Whether the top bar shows the arrow, its name, and going back. */
export function useBackButton() {
  const route = useRoute()
  const router = useRouter()

  // Reached through a link: the history entry before is a page of the app
  // (one signed in to), and this one is not the menu's.
  const cameByLink = computed(() => {
    void route.fullPath
    const state = (router.options.history.state ?? {}) as { back?: unknown; menu?: unknown }
    if (state.menu || typeof state.back !== 'string') return false
    return router.resolve(state.back).meta.requiresAuth === true
  })

  const visible = computed(() => cameByLink.value || fallback.value !== null)
  const label = computed(() => (cameByLink.value ? t('common.back') : fallback.value?.label) ?? t('common.back'))

  function goBack() {
    if (cameByLink.value) router.back()
    else if (fallback.value) void router.push(fallback.value.to)
  }

  return { visible, label, goBack }
}

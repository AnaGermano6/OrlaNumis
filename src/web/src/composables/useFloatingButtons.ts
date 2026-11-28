// The floating buttons at the bottom right. On a phone, from the bottom:
// the agent's (with the AI), a gallery's search, then adding; on a wider
// screen, adding alone. Adding offers a coin or a banknote, and what the
// page shown adds besides (the wishlist a wanted coin): the floating button
// is the only one adding on a page.
import { computed, onBeforeUnmount, onMounted, shallowRef, toValue, type MaybeRefOrGetter } from 'vue'

export interface FloatingAdd {
  label: MaybeRefOrGetter<string>
  /** The page adding it… */
  to?: string
  /** …or what the page does (the wishlist's dialog). */
  action?: () => void
}

// The pages shown saying what they add besides: the last mounted is the one shown.
const adds = shallowRef<FloatingAdd[]>([])
// The galleries' search buttons shown (one at most).
const searches = shallowRef(0)

/** The page offers what it adds besides a coin or a banknote while it is shown. */
export function useFloatingAdd(add: FloatingAdd) {
  onMounted(() => {
    adds.value = [...adds.value, add]
  })
  onBeforeUnmount(() => {
    adds.value = adds.value.filter((other) => other !== add)
  })
}

/** A gallery's search button is floating, below the "+". */
export function useFloatingSearch() {
  onMounted(() => {
    searches.value += 1
  })
  onBeforeUnmount(() => {
    searches.value -= 1
  })
}

/** What the page shown adds besides, and whether a gallery's search floats. */
export function useFloatingButtons() {
  const pageOption = computed(() => {
    const add = adds.value.at(-1)
    return add ? { label: toValue(add.label), to: add.to, action: add.action } : null
  })
  const searchFloating = computed(() => searches.value > 0)
  return { pageOption, searchFloating }
}

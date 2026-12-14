import { useRouter } from 'vue-router'
import { useCoinsStore } from '@/stores/coins'

/** The coin gallery's filters a card or a list can open it with. */
export interface GalleryFilter {
  classification?: string
  circulation?: string
  commemorative?: string
  presentation?: string
  country?: string
  /** Only the coins of one period of the country (with country). */
  period?: string
  /** Only the coins held more than once (to trade). */
  repeated?: boolean
  /** Only the coins on the trade list (held more than once, or offered to trade). */
  trade?: boolean
  /** Only the coins without a grade. */
  ungraded?: boolean
  /** Only the coins of one era (modern, ancient…). */
  era?: string
  /** Only the coins of one theme (Sport…). */
  theme?: string
  /** The gallery's search ("Terceira República"). */
  search?: string
}

/**
 * Opens the coin gallery with only the given filters on: the search and every
 * other filter are cleared first.
 */
export function useOpenGallery() {
  const router = useRouter()
  const store = useCoinsStore()
  return (filter: GalleryFilter = {}) => {
    store.searchQuery = filter.search ?? ''
    store.selectedDenomination = ''
    store.selectedRarity = ''
    store.selectedClassification = filter.classification ?? ''
    store.selectedCirculation = filter.circulation ?? ''
    store.selectedCommemorative = filter.commemorative ?? ''
    store.selectedPresentation = filter.presentation ?? ''
    store.selectedCountry = filter.country ?? ''
    store.selectedPeriod = filter.country ? filter.period ?? '' : ''
    store.selectedRepeated = filter.repeated ?? false
    store.selectedTrade = filter.trade ?? false
    store.selectedUngraded = filter.ungraded ?? false
    store.selectedEra = filter.era ?? ''
    store.selectedTheme = filter.theme ?? ''
    void router.push('/')
  }
}

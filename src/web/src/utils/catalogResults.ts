// The catalogue search's results as shown: kept to the place in the
// collection chosen beside them, in the order chosen. Numista sends them page
// by page; these choices apply to the pages loaded (the year is asked of
// Numista itself).
import type { CatalogSavedSearch, NumistaCatalogSearchItem, NumistaTypeHolding } from '@/api/client'
import { formatNumistaYear } from '@/utils/numistaCatalog'

/** Every result, those the collection has, those it has not, or those on the wishlist. */
export const CATALOG_STATUSES = ['all', 'held', 'notHeld', 'wished'] as const
export type CatalogStatus = typeof CATALOG_STATUSES[number]

/** Numista's order, by year (the first year a type was issued) either way, or by name. */
export const CATALOG_SORTS = ['relevance', 'yearAsc', 'yearDesc', 'name'] as const
export type CatalogSort = typeof CATALOG_SORTS[number]

export interface CatalogResultFilters {
  status: CatalogStatus
}

function statusOf(item: NumistaCatalogSearchItem, holdings: Map<number, NumistaTypeHolding>): { held: boolean; wished: boolean } {
  const holding = holdings.get(item.id)
  return { held: (holding?.collection ?? 0) > 0, wished: (holding?.wishlist ?? 0) > 0 }
}

export function filterCatalogResults(items: NumistaCatalogSearchItem[], filters: CatalogResultFilters, holdings: Map<number, NumistaTypeHolding>): NumistaCatalogSearchItem[] {
  return items.filter((item) => {
    const { held, wished } = statusOf(item, holdings)
    switch (filters.status) {
      case 'held': return held
      case 'notHeld': return !held
      case 'wished': return wished
      default: return true
    }
  })
}

// Types without a year go last, whichever way.
function compareYears(a: number | undefined, b: number | undefined, direction: 1 | -1): number {
  if (a === undefined || b === undefined) return a === b ? 0 : a === undefined ? 1 : -1
  return (a - b) * direction
}

export function sortCatalogResults(items: NumistaCatalogSearchItem[], sort: CatalogSort, locale?: string): NumistaCatalogSearchItem[] {
  if (sort === 'relevance') return items
  const sorted = [...items]
  const byName = (a: NumistaCatalogSearchItem, b: NumistaCatalogSearchItem) => a.title.localeCompare(b.title, locale, { numeric: true, sensitivity: 'base' })
  if (sort === 'name') return sorted.sort(byName)
  const direction = sort === 'yearAsc' ? 1 : -1
  return sorted.sort((a, b) => {
    const first = direction === 1 ? a.minYear ?? a.maxYear : a.maxYear ?? a.minYear
    const second = direction === 1 ? b.minYear ?? b.maxYear : b.maxYear ?? b.minYear
    return compareYears(first, second, direction) || byName(a, b)
  })
}

/**
 * A saved search as a line: "Portugal · 100 escudos · 1985". Its year is one
 * (the first and the last the same); a range saved before is searched without
 * it, so it is not shown.
 */
export function savedSearchLabel(search: Pick<CatalogSavedSearch, 'issuerName' | 'query' | 'yearFrom' | 'yearTo'>, souvenirLabel = ''): string {
  const year = search.yearFrom !== undefined && search.yearFrom === search.yearTo ? formatNumistaYear(search.yearFrom) : ''
  return [search.issuerName, souvenirLabel, search.query, year].filter(Boolean).join(' · ')
}

/** A year typed: a whole number, not 0 (there was no year 0), within -5000..3000; else none. */
export function parseYear(text: string): number | undefined {
  const year = Number(text.trim())
  return text.trim() !== '' && Number.isInteger(year) && year !== 0 && year >= -5000 && year <= 3000 ? year : undefined
}

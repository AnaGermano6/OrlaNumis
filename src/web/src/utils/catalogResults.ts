// The catalogue search's results as shown: kept to the years and the place in
// the collection chosen beside them, in the order chosen. Numista sends them
// page by page; these choices apply to the pages loaded.
import type { CatalogSavedSearch, NumistaCatalogSearchItem, NumistaTypeHolding } from '@/api/client'
import { formatNumistaYear } from '@/utils/numistaCatalog'

/** Every result, those the collection has, those it has not, or those on the wishlist. */
export const CATALOG_STATUSES = ['all', 'held', 'notHeld', 'wished'] as const
export type CatalogStatus = typeof CATALOG_STATUSES[number]

/** Numista's order, by year (the first year a type was issued) either way, or by name. */
export const CATALOG_SORTS = ['relevance', 'yearAsc', 'yearDesc', 'name'] as const
export type CatalogSort = typeof CATALOG_SORTS[number]

export interface CatalogResultFilters {
  yearFrom?: number
  yearTo?: number
  status: CatalogStatus
}

/** Whether a type was issued in any year of the range (one without years is not). */
export function issuedWithin(item: NumistaCatalogSearchItem, from?: number, to?: number): boolean {
  if (from === undefined && to === undefined) return true
  const first = item.minYear ?? item.maxYear
  const last = item.maxYear ?? item.minYear
  if (first === undefined || last === undefined) return false
  return (from === undefined || last >= from) && (to === undefined || first <= to)
}

function statusOf(item: NumistaCatalogSearchItem, holdings: Map<number, NumistaTypeHolding>): { held: boolean; wished: boolean } {
  const holding = holdings.get(item.id)
  return { held: (holding?.collection ?? 0) > 0, wished: (holding?.wishlist ?? 0) > 0 }
}

export function filterCatalogResults(items: NumistaCatalogSearchItem[], filters: CatalogResultFilters, holdings: Map<number, NumistaTypeHolding>): NumistaCatalogSearchItem[] {
  return items.filter((item) => {
    if (!issuedWithin(item, filters.yearFrom, filters.yearTo)) return false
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

/** The earliest and the latest year of the results, for the years' slider; none without years. */
export function catalogYearBounds(items: NumistaCatalogSearchItem[]): { min: number; max: number } | null {
  const years = items.flatMap((item) => [item.minYear, item.maxYear]).filter((year): year is number => year !== undefined)
  if (!years.length) return null
  return { min: Math.min(...years), max: Math.max(...years) }
}

/** A saved search as a line: "Portugal · 100 escudos · 1970–1990". */
export function savedSearchLabel(search: Pick<CatalogSavedSearch, 'issuerName' | 'query' | 'yearFrom' | 'yearTo'>, souvenirLabel = ''): string {
  const years = search.yearFrom !== undefined && search.yearTo !== undefined
    ? search.yearFrom === search.yearTo ? formatNumistaYear(search.yearFrom) : `${formatNumistaYear(search.yearFrom)}–${formatNumistaYear(search.yearTo)}`
    : search.yearFrom !== undefined ? `≥ ${formatNumistaYear(search.yearFrom)}`
      : search.yearTo !== undefined ? `≤ ${formatNumistaYear(search.yearTo)}` : ''
  return [search.issuerName, souvenirLabel, search.query, years].filter(Boolean).join(' · ')
}

/** A year typed: a whole number, not 0 (there was no year 0), within -5000..3000; else none. */
export function parseYear(text: string): number | undefined {
  const year = Number(text.trim())
  return text.trim() !== '' && Number.isInteger(year) && year !== 0 && year >= -5000 && year <= 3000 ? year : undefined
}

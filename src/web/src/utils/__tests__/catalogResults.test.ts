import { describe, expect, it } from 'vitest'
import type { NumistaCatalogSearchItem, NumistaTypeHolding } from '@/api/client'
import { catalogYearBounds, filterCatalogResults, issuedWithin, parseYear, savedSearchLabel, sortCatalogResults } from '../catalogResults'
import { setLocale } from '@/i18n'

function item(id: number, title: string, minYear?: number, maxYear?: number): NumistaCatalogSearchItem {
  return { id, title, issuer: { code: 'portugal', name: 'Portugal' }, minYear, maxYear }
}

const ITEMS = [item(1, '100 Escudos (Madeira)', 1981, 1981), item(2, '10 Escudos', 1971, 1974), item(3, 'Sem ano'), item(4, '100 Escudos', 1989, 1991)]

describe('catalogResults', () => {
  it('keeps a type issued in any year of the range; one without years only when there is none', () => {
    expect(issuedWithin(ITEMS[1]!, 1974, 1980)).toBe(true)
    expect(issuedWithin(ITEMS[1]!, 1975)).toBe(false)
    expect(issuedWithin(ITEMS[3]!, undefined, 1989)).toBe(true)
    expect(issuedWithin(ITEMS[2]!, 1900, 2000)).toBe(false)
    expect(issuedWithin(ITEMS[2]!)).toBe(true)
  })

  it('filters by what the collection has of each type', () => {
    const holdings = new Map<number, NumistaTypeHolding>([[1, { id: 1, collection: 2, wishlist: 0 }], [4, { id: 4, collection: 0, wishlist: 1 }]])
    const ids = (status: 'all' | 'held' | 'notHeld' | 'wished') => filterCatalogResults(ITEMS, { status }, holdings).map((entry) => entry.id)
    expect(ids('all')).toEqual([1, 2, 3, 4])
    expect(ids('held')).toEqual([1])
    expect(ids('notHeld')).toEqual([2, 3, 4])
    expect(ids('wished')).toEqual([4])
  })

  it('sorts by year either way, those without one last, or by name', () => {
    const ids = (sort: 'relevance' | 'yearAsc' | 'yearDesc' | 'name') => sortCatalogResults(ITEMS, sort, 'pt').map((entry) => entry.id)
    expect(ids('relevance')).toEqual([1, 2, 3, 4])
    expect(ids('yearAsc')).toEqual([2, 1, 4, 3])
    expect(ids('yearDesc')).toEqual([4, 1, 2, 3])
    expect(ids('name')).toEqual([2, 4, 1, 3])
  })

  it("spans the results' years, and reads the years typed", () => {
    expect(catalogYearBounds(ITEMS)).toEqual({ min: 1971, max: 1991 })
    expect(catalogYearBounds([ITEMS[2]!])).toBeNull()
    expect(parseYear(' 1970 ')).toBe(1970)
    expect(parseYear('-44')).toBe(-44)
    for (const text of ['', '0', '19.5', 'abc', '9000']) expect(parseYear(text)).toBeUndefined()
  })

  it('names a saved search by its country, words and years', () => {
    setLocale('pt-PT')
    expect(savedSearchLabel({ issuerName: 'Portugal', query: '100 escudos', yearFrom: 1970, yearTo: 1990 })).toBe('Portugal · 100 escudos · 1970–1990')
    expect(savedSearchLabel({ query: 'denário', yearFrom: -44, yearTo: -44 })).toBe('denário · 44 a.C.')
    expect(savedSearchLabel({ issuerName: 'Portugal', yearFrom: 2002 })).toBe('Portugal · ≥ 2002')
    expect(savedSearchLabel({ query: 'Lisboa' }, '0 euro')).toBe('0 euro · Lisboa')
    setLocale('en')
  })
})

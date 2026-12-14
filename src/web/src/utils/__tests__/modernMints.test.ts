import { describe, expect, it } from 'vitest'
import { MODERN_MINTS, findMintPlace } from '@/utils/modernMints'

const find = (mint: string, iso?: string) => findMintPlace(mint, iso, MODERN_MINTS)?.key

describe('findMintPlace', () => {
  it('finds modern mints written as the collection writes them', () => {
    expect(find('Imprensa Nacional - Casa da Moeda')).toBe('builtin:incm')
    expect(find('Imprensa Nacional - Casa da Moeda (INCM)')).toBe('builtin:incm')
    expect(find('Imprensa Nacional - Casa da Moeda (incm)')).toBe('builtin:incm')
    expect(find('Royal Mint')).toBe('builtin:royal-mint')
    expect(find('Royal Mint (Tower Hill)')).toBe('builtin:tower-hill')
    expect(find('Casa da Moeda de Paris')).toBe('builtin:paris')
    expect(find('Royal Mint of Madrid (M)')).toBe('builtin:madrid')
    expect(find('Roma (R)')).toBe('builtin:rome')
    expect(find('Mexican Mint (Mo)')).toBe('builtin:mexico')
    expect(find('Porto (PPPP)')).toBe('builtin:porto')
    expect(find('Austrian Mint')).toBe('builtin:vienna')
    expect(find('Casa da Moeda da Áustria')).toBe('builtin:vienna')
    expect(find('Fabrika Suvenir')).toBe('builtin:samokov')
  })

  it('names every mint in Portuguese, as the server does', () => {
    const names = MODERN_MINTS.map((place) => place.name)
    for (const english of ['Royal Mint', 'Austrian Mint', 'Royal Dutch Mint', 'Mexican Mint', 'Japan Mint', 'Irish Mint']) {
      expect(names).not.toContain(english)
    }
    expect(names).toContain('Casa da Moeda Real do Reino Unido')
    expect(new Set(MODERN_MINTS.map((place) => place.key)).size).toBe(MODERN_MINTS.length)
  })

  it('reads a mint mark by the coin\'s country', () => {
    expect(find('D', 'DE')).toBe('builtin:munich')
    expect(find('D', 'US')).toBe('builtin:denver')
    expect(find('A', 'DE')).toBe('builtin:berlin')
    expect(find('J', 'DE')).toBe('builtin:hamburg')
    expect(find('B', 'FR')).toBe('builtin:beaumont')
    expect(find('BI', 'IT')).toBe('builtin:birmingham')
    expect(find('L', 'RU')).toBe('builtin:st-petersburg')
    expect(find('B', 'AR')).toBe('builtin:royal-mint')
    expect(find('State Mint', 'RO')).toBe('builtin:bucharest')
    // Alone, a letter names no mint.
    expect(find('D')).toBeUndefined()
    expect(find('State Mint')).toBeUndefined()
    expect(find('')).toBeUndefined()
  })
})

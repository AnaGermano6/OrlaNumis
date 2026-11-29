import { beforeEach, describe, expect, it } from 'vitest'
import { setLocale } from '@/i18n'
import { euroGridSizes, euroValueLabel, fadedByState, seriesYears } from '@/utils/euroGrid'

describe('euroGrid', () => {
  beforeEach(() => setLocale('pt-PT'))

  it("sizes the coins to the grid's width: so many across, filling it, or at most so large", () => {
    const sizes = euroGridSizes(8, { smallest: '1.75rem' })
    expect(sizes['--euro-grid-label']).toBe('clamp(3rem, 15cqw, 9rem)')
    // The circulation coins: the eight fill the width, however wide or narrow.
    expect(sizes['--euro-grid-cell']).toBe('max(1.75rem, calc((100cqw - var(--euro-grid-label) - 2px) / 8))')
    // The commemoratives: five across at least, none larger than given.
    expect(euroGridSizes(5, { largest: '6.5rem' })['--euro-grid-cell']).toBe('clamp(2.25rem, calc((100cqw - var(--euro-grid-label) - 2px) / 5), 6.5rem)')
    // Never fewer than one across.
    expect(euroGridSizes(0)['--euro-grid-cell']).toContain('/ 1)')
    // Zoomed on a phone: from the size that fits.
    expect(euroGridSizes(8, { smallest: '1.75rem', zoom: 1.5 })['--euro-grid-cell']).toBe('calc(max(1.75rem, calc((100cqw - var(--euro-grid-label) - 2px) / 8)) * 1.5)')
  })

  it('names the values, the series and what fades', () => {
    expect(euroValueLabel('2euro').replace(/\s/g, ' ')).toBe('2 €')
    expect(euroValueLabel('50cent')).toBe('50 cent')
    expect(seriesYears({ from: 2008, to: 2013 })).toBe('2008–2013')
    expect(seriesYears({ from: 2014 })).toBe('Desde 2014')
    expect([fadedByState(true, 'all'), fadedByState(true, 'owned'), fadedByState(true, 'missing'), fadedByState(false, 'owned')]).toEqual([false, false, true, true])
  })
})

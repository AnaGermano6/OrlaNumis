// Labels and choices of the euro grid: every euro coin by country, the
// circulation coins series by series and the €2 commemoratives year by year.
import type { CoinRelease, EuroGridCoin, EuroGridSeries, EuroGridValue } from '@/api/client'
import { t } from '@/i18n'
import { formatFaceValue } from '@/utils/coinReleases'

/** A coin of the grid chosen to see: a circulation coin of a series (country '' for the common side), or a €2 commemorative. */
export type EuroGridSelection =
  | { kind: 'circulation'; country: string; series: EuroGridSeries; coin: EuroGridCoin }
  | { kind: 'commemorative'; release: CoinRelease }

/** Which coins stand out: every one, those of the collection, or those it misses (the others fade). */
export type EuroGridState = 'all' | 'owned' | 'missing'

/** "2 €", "50 cent". */
export function euroValueLabel(value: EuroGridValue): string {
  const amount = Number.parseInt(value, 10)
  return value.endsWith('euro') ? formatFaceValue(amount) : t('sets.euroGrid.cent', { value: amount })
}

/** A series' years: "2008–2013", or "Since 2014" while it is still struck. */
export function seriesYears(series: Pick<EuroGridSeries, 'from' | 'to'>): string {
  return series.to ? t('sets.euroGrid.series', { from: series.from, to: series.to }) : t('sets.euroGrid.seriesSince', { from: series.from })
}

/** The year a commemorative was first issued. */
export function releaseYear(release: CoinRelease): number {
  return Number.parseInt(release.from.slice(0, 4), 10)
}

/**
 * The grid's sizes, to its width (a phone, a tablet, a computer): the
 * countries' column a share of it, and the coins as wide as `columns` of
 * them fill the rest, never smaller than `smallest`; at most `largest` when
 * given (the rest of the coins then a scroll away), else filling the width
 * whatever it is. Set on the grid's scroll box (a size container), they are
 * used by its cells, so the box's width (100cqw) is the one they share; a
 * hair less, so rounding never scrolls it sideways.
 */
export function euroGridSizes(columns: number, { smallest = '2.25rem', largest, zoom = 1 }: { smallest?: string; largest?: string; zoom?: number } = {}): Record<string, string> {
  const share = `calc((100cqw - var(--euro-grid-label) - 2px) / ${Math.max(1, columns)})`
  const fit = largest ? `clamp(${smallest}, ${share}, ${largest})` : `max(${smallest}, ${share})`
  return {
    '--euro-grid-label': 'clamp(3rem, 15cqw, 9rem)',
    // Zoomed in or out on a phone, from the size that fits.
    '--euro-grid-cell': zoom === 1 ? fit : `calc(${fit} * ${zoom})`,
  }
}

/** A phone's zoom of the grid's coins: from half the size that fits to two and a half times it. */
export const EURO_GRID_ZOOM = { min: 0.5, max: 2.5, step: 0.1 } as const

const ZOOM_KEY = 'euroGrid:zoom'

/** The zoom this browser kept; 1 (the size that fits) when none, or one it cannot read. */
export function readEuroGridZoom(): number {
  try {
    const zoom = Number.parseFloat(localStorage.getItem(ZOOM_KEY) ?? '')
    return zoom >= EURO_GRID_ZOOM.min && zoom <= EURO_GRID_ZOOM.max ? zoom : 1
  } catch {
    return 1
  }
}

/** Keeps the zoom for the next visit; the size that fits is kept as none. */
export function keepEuroGridZoom(zoom: number) {
  try {
    if (zoom === 1) localStorage.removeItem(ZOOM_KEY)
    else localStorage.setItem(ZOOM_KEY, String(zoom))
  } catch {
    // It applies for this visit.
  }
}

/** Whether a coin fades under the state chosen: one of the collection when only the missing stand out, and the reverse. */
export function fadedByState(owned: boolean, state: EuroGridState): boolean {
  return state === 'owned' ? !owned : state === 'missing' ? owned : false
}

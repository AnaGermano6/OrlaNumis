// Labels of the coins the ECB lists and the mints sell (new releases and the
// catalogue of commemorative and collector coins).
import type { CoinRelease } from '@/api/client'
import { intlLocale, locale, t, type MessageKey } from '@/i18n'
import { numberFormat } from '@/utils/numberFormat'

/** What a coin shows, in Portuguese when the ECB gives it so and the app speaks it. */
export function releaseTitle(release: Pick<CoinRelease, 'title' | 'titlePt'>): string {
  return locale.value === 'pt-PT' && release.titlePt ? release.titlePt : release.title
}

/** The country key of the euro area's joint issues. */
export const JOINT_ISSUE = 'EU'

/** A country's name from its ISO code; the euro area for a joint issue. */
export function releaseCountryName(code: string): string {
  if (!code || code === JOINT_ISSUE) return t('collectionOverview.releases.jointIssue')
  try {
    return new Intl.DisplayNames([intlLocale()], { type: 'region' }).of(code) ?? code
  } catch {
    return code
  }
}

/** The currencies the catalogue has coins in besides the euro: Portugal's escudo, those the euro replaced, and those of countries outside it. */
export const CATALOGUE_CURRENCIES = [
  'PTE', 'DEM', 'FRF', 'ESP', 'ITL', 'GBP', 'CHF', 'USD', 'CAD', 'AUD', 'NZD', 'PLN', 'HUF', 'RON', 'RUB',
  'BRL', 'MXN', 'ARS', 'JPY', 'DKK', 'NOK', 'GIP', 'IMP', 'JEP', 'GGP',
] as const
export type CatalogueCurrency = (typeof CATALOGUE_CURRENCIES)[number]

export function isCatalogueCurrency(value: unknown): value is CatalogueCurrency {
  return CATALOGUE_CURRENCIES.includes(value as CatalogueCurrency)
}

/** A currency's name: "Escudos", "Libras"; the code for one the catalogue does not have. */
export function catalogueCurrencyName(currency: string): string {
  return isCatalogueCurrency(currency) ? t(`sets.catalogue.currencies.${currency}`) : currency
}

// The currencies whose face values below one are said in hundredths ("50 pence").
const SMALL_UNITS = new Set(['DEM', 'FRF', 'ESP', 'GBP', 'CHF', 'USD', 'CAD', 'AUD', 'NZD', 'PLN', 'RON', 'RUB', 'BRL', 'MXN', 'ARS', 'DKK', 'NOK', 'GIP', 'IMP', 'JEP', 'GGP'])

/**
 * A face value in a currency of the catalogue other than the euro and the
 * escudo, in its words: "5 marcos", "2 libras", "50 pence", "25 cêntimos";
 * '' for another currency. Grouped as a number reads ("1 000 liras") unless
 * grouping is false.
 */
export function currencyFaceValue(value: number, currency: string, grouping = true): string {
  if (!isCatalogueCurrency(currency) || currency === 'PTE') return ''
  const small = value < 1 && SMALL_UNITS.has(currency)
  const amount = small ? Math.round(value * 100) : value
  const key = (small ? `sets.catalogue.units.${currency}small` : `sets.catalogue.units.${currency}`) as MessageKey
  return t(key, { count: amount, value: numberFormat({ maximumFractionDigits: 2, useGrouping: grouping }).format(amount) })
}

/** A face value in euros (whatever the collection currency), in escudos ("PTE"), or in another currency of the catalogue ("50 pence"). */
export function formatFaceValue(value: number, currency = 'EUR'): string {
  if (currency === 'PTE') return t('sets.catalogue.escudos', { value: numberFormat().format(value) })
  const other = currencyFaceValue(value, currency)
  if (other) return other
  return numberFormat({ style: 'currency', currency, minimumFractionDigits: Number.isInteger(value) ? 0 : 2 }).format(value)
}

/** "2 €", "200 escudos", or every face value of a design: "10 € · 200 €". */
export function releaseFaceValues(release: CoinRelease): string {
  return (release.faceValues ?? [release.faceValue]).map((value) => formatFaceValue(value, release.currency)).join(' · ')
}

function month(value: string): Date {
  const [year, monthNumber] = value.split('-').map(Number)
  return new Date(year ?? 1970, (monthNumber ?? 1) - 1, 1)
}

/** "novembro de 2025", "outubro – dezembro de 2025", or the year alone. */
export function releasePeriod(release: CoinRelease): string {
  if (!release.from) return release.issueText ?? ''
  const year = release.from.slice(0, 4)
  if (release.from === `${year}-01` && release.to === `${year}-12`) return year
  const format = new Intl.DateTimeFormat(intlLocale(), { month: 'long', year: 'numeric' })
  return release.from === release.to ? format.format(month(release.from)) : format.formatRange(month(release.from), month(release.to))
}

export function formatCount(value: number): string {
  return numberFormat().format(value)
}

/**
 * A special edition: a coin struck in gold only, or in proof or FDC finish
 * only ("Prata Proof", "Prata FDC"). A design also struck otherwise is not;
 * neither is one whose metal and finish the source does not say.
 */
export function isSpecialEdition(release: CoinRelease): boolean {
  const metals = release.metals ?? []
  return !!release.specialFinish || (metals.length > 0 && metals.every((metal) => metal === 'gold'))
}

/** A coin of the list, or a series of a country's coins shown as one. */
export type ReleaseEntry =
  | { kind: 'coin'; key: string; release: CoinRelease }
  | { kind: 'series'; key: string; name: string; country: string; releases: CoinRelease[] }

/**
 * The series a coin's title names: what comes before " - " or " – "
 * ("Astrological Signs - Pisces", "Lord of the Rings – Gollum"), what comes
 * after " — " (the INCM's "Albarnaz — Faróis de Portugal"); else the title
 * itself, a design in several metals or face values.
 */
export function releaseSeriesName(title: string): string {
  const after = title.split(' — ')
  if (after.length > 1) return after[after.length - 1]!.trim()
  return title.split(/ [-–] /)[0]!.trim()
}

/**
 * The coins in their order, a country's coins of one series together as one
 * entry where it first comes (the latest); a series of a single coin is that coin.
 */
export function groupReleaseSeries(releases: CoinRelease[]): ReleaseEntry[] {
  const series = new Map<string, CoinRelease[]>()
  const keyOf = (release: CoinRelease) =>
    `${release.country || JOINT_ISSUE}|${releaseSeriesName(releaseTitle(release)).toLocaleLowerCase().replace(/\s+/g, ' ')}`
  for (const release of releases) {
    const key = keyOf(release)
    series.set(key, [...(series.get(key) ?? []), release])
  }
  const entries: ReleaseEntry[] = []
  const placed = new Set<string>()
  for (const release of releases) {
    const key = keyOf(release)
    const members = series.get(key)!
    if (members.length === 1) {
      entries.push({ kind: 'coin', key: `${release.source}|${release.imageUrl}|${release.pageUrl}`, release })
    } else if (!placed.has(key)) {
      placed.add(key)
      entries.push({ kind: 'series', key, name: releaseSeriesName(releaseTitle(release)), country: release.country, releases: members })
    }
  }
  return entries
}

/** A series' period: from its first coin's to its last's; years alone ("2025 – 2026") for coins known by the year. */
export function releaseSeriesPeriod(releases: CoinRelease[]): string {
  const dated = releases.filter((release) => release.from)
  if (!dated.length) return ''
  const from = dated.map((release) => release.from).sort()[0]!
  const to = dated.map((release) => release.to || release.from).sort().at(-1)!
  if (from.endsWith('-01') && to.endsWith('-12') && from.slice(0, 4) !== to.slice(0, 4)) return `${from.slice(0, 4)} – ${to.slice(0, 4)}`
  return releasePeriod({ ...dated[0]!, from, to })
}

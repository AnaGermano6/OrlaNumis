// A set shown as an album: a place for each coin, filled by a coin of the
// collection or waiting for one.
import type { ChecklistDefinition, ChecklistSlot, Coin, CoinSetCompletion } from '@/types'
import type { CoinRelease } from '@/api/endpoints/coins'
import { t } from '@/i18n'
import type { MessageKey } from '@/i18n/types'
import { catalogueCurrencyName, formatFaceValue, releaseCountryName } from '@/utils/coinReleases'
import { flagOfCode, withFlagOfCode } from '@/utils/countryFlags'

export interface AlbumSlot {
  key: string
  title: string
  /** Under the title: a face value, or the coin filling a challenge's slot. */
  detail?: string
  year?: number | null
  /** The country's name, to group by. */
  country?: string
  /** The mint of Germany's coins listed once for each: A, D, F, G or J. */
  mintMark?: string
  /** The flag before the title, when the title is the country. */
  flag?: string
  /** A country's name its flag is drawn by (a drawing of a country that no longer exists, or an emoji), before the title. */
  flagCountry?: string
  /** The section a place is grouped in, in the order they first come: an extinct country's group. */
  section?: string
  owned: boolean
  /** Wanted: a goal set's coin on the wishlist, or a checklist's coin not had that is on it. */
  wishlist?: boolean
  /** The wishlist's coin that is a checklist's coin not had, to take it off. */
  wishlistCoinId?: number
  /** A checklist's coin not had that can be saved to the wishlist: the catalogue's coin, or a type set's type. */
  wish?: AlbumWish
  /** The collection's coin: its page and photo (an authenticated media path). */
  coinId?: number
  coinImage?: string
  /** A picture of the coin to find, and the page that describes it. */
  imageUrl?: string
  pageUrl?: string
  /** A slot the page acts on itself (an agentic set's, to assign a coin). */
  targetId?: number
}

/** What a coin not had is saved to the wishlist as: the catalogue's coin, a Numista type of a type set, or a coin of a country that no longer exists. */
export type AlbumWish = { release: CoinRelease } | { type: ChecklistSlot } | { extinct: ChecklistSlot }

/** The photo a coin is known by: its obverse, else its primary, else its first. */
export function coinPhoto(coin: Pick<Coin, 'images'>): string | undefined {
  const images = coin.images ?? []
  return (images.find((image) => image.imageType === 'obverse') ?? images.find((image) => image.isPrimary) ?? images[0])?.filePath
}

/** "1 cêntimo", "50 cêntimos", "2 €". */
export function euroCoinName(value: number): string {
  return value < 1 ? t('sets.album.cents', { count: Math.round(value * 100) }) : formatFaceValue(value)
}

/** A checklist slot as the album shows it. */
export function checklistAlbumSlot(slot: ChecklistSlot, definition: ChecklistDefinition): AlbumSlot {
  const album: AlbumSlot = {
    key: slot.key,
    title: slot.title ?? '',
    year: slot.year || null,
    owned: slot.owned,
    coinId: slot.coinId,
    coinImage: slot.coinImage,
    imageUrl: slot.imageUrl,
    pageUrl: slot.pageUrl,
  }
  if (!slot.owned) {
    if (slot.release) album.wish = { release: slot.release }
    else if (slot.key.startsWith('type:')) album.wish = { type: slot }
    else if (slot.extinct && slot.countryName) album.wish = { extinct: slot }
    album.wishlist = slot.wishlist === true
    album.wishlistCoinId = slot.wishlistCoinId
  }
  const country = slot.country ? releaseCountryName(slot.country) : ''
  if (definition.source === 'catalogue') {
    if (slot.mintMark) album.mintMark = slot.mintMark
    album.detail = (slot.faceValues ?? (slot.faceValue ? [slot.faceValue] : [])).map((value) => formatFaceValue(value, slot.currency)).join(' · ')
  } else if (definition.challenge === 'escudo-types' || definition.challenge === 'reis-types') {
    // A type: its face value and look, and the years it was struck in.
    album.year = null
    album.detail = slot.toYear && slot.year ? `${slot.year}–${slot.toYear}` : slot.year ? String(slot.year) : undefined
  } else if (definition.challenge === 'extinct-countries') {
    // A country that no longer exists: its name and flag, in its group; the
    // years it existed, or the coin filling it.
    album.title = extinctCountryName(slot.extinct)
    album.year = null
    album.flagCountry = slot.flag || undefined
    album.section = slot.group ? t(`extinct.groups.${slot.group}`) : undefined
    album.detail = slot.coinName ?? extinctYears(slot.year, slot.toYear)
  } else if (definition.challenge === 'annual-series') {
    album.title = euroCoinName(slot.faceValue ?? 0)
    album.detail = slot.coinName
  } else {
    // A country's slot: the country (no grouping by it), and the coin filling it.
    album.title = country
    album.flag = flagOfCode(slot.country) || undefined
    album.detail = definition.challenge === 'joint-issue' ? slot.coinName : (slot.coinName ?? t('sets.album.anyEuroCoin'))
  }
  return album
}

/** A country that no longer exists by its key ("ussr" → "União Soviética"); the key itself when the app does not name it. */
export function extinctCountryName(key: string | null | undefined): string {
  if (!key) return ''
  const name = key.replace(/-([a-z0-9])/g, (_, letter: string) => letter.toUpperCase())
  const message = `extinct.countries.${name}` as MessageKey
  const translated = t(message)
  return translated === message ? key : translated
}

/** "1922–1991", or the one year known. */
export function extinctYears(from?: number | null, to?: number | null): string | undefined {
  if (from && to) return t('extinct.years', { from, to })
  return from ? String(from) : undefined
}

/** A coin of a standard, smart or goal set: a goal set's wishlist coins are still to find. */
export function coinAlbumSlot(coin: Coin, goal: boolean): AlbumSlot {
  const wishlist = goal && coin.isWishlist
  return {
    key: `coin:${coin.id}`,
    title: coin.name,
    detail: coin.denomination || undefined,
    year: coin.year ?? null,
    country: coin.country || undefined,
    owned: !wishlist,
    wishlist,
    coinId: coin.id,
    coinImage: coinPhoto(coin),
  }
}

/** An agentic set's slots: its targets, each filled by the coin assigned to it. */
export function agenticAlbumSlots(completion: CoinSetCompletion | null): AlbumSlot[] {
  const matches = completion?.targetMatches?.length
    ? completion.targetMatches
    : (completion?.targets ?? completion?.missingTargets ?? []).map((target) => ({ target, coin: null }))
  return matches.map(({ target, coin }) => ({
    key: `target:${target.id}`,
    title: coin?.name ?? target.label,
    detail: coin ? target.label : undefined,
    year: target.year ?? coin?.year ?? null,
    country: target.country ?? coin?.country ?? undefined,
    owned: Boolean(coin),
    coinId: coin?.id,
    coinImage: coin ? coinPhoto(coin) : undefined,
    targetId: target.id,
  }))
}

/** What a checklist set lists, in a line: "Catálogo · Portugal · 2 €". */
export function checklistDescription(definition: ChecklistDefinition): string {
  if (definition.source === 'catalogue') {
    const parts = [t('sets.album.fromCatalogue'), withFlagOfCode(definition.country, releaseCountryName(definition.country ?? ''))]
    if (definition.currency) parts.push(catalogueCurrencyName(definition.currency))
    if (definition.faceValue) parts.push(formatFaceValue(definition.faceValue, definition.currency || undefined))
    if (definition.mintMarks) parts.push(t('sets.album.byMint'))
    return parts.join(' · ')
  }
  switch (definition.challenge) {
    case 'euro-countries': return t('sets.challenges.euroCountries.title')
    case 'escudo-types': return t('sets.challenges.escudoTypes.title')
    case 'extinct-countries': return t('sets.challenges.extinctCountries.title')
    case 'reis-types': return t('sets.challenges.reisTypes.title')
    case 'joint-issue': return t('sets.challenges.jointIssue.description', { year: definition.year ?? '' })
    case 'annual-series': return t('sets.challenges.annualSeries.named', { country: withFlagOfCode(definition.country, releaseCountryName(definition.country ?? '')), year: definition.year ?? '' })
    default: return ''
  }
}

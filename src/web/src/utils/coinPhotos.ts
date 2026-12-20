import type { CoinPhotoCandidate } from '@/api/client'
import { t } from '@/i18n'
import type { Coin } from '@/types'
import { countryEnglishName, countryFlagCode } from '@/utils/countryFlags'

export type PhotoSide = 'obverse' | 'reverse'

/** Photos chosen for each side of a coin. */
export interface RealPhotoChoice {
  obverse?: CoinPhotoCandidate
  reverse?: CoinPhotoCandidate
}

export function photoSourceName(photo: Pick<CoinPhotoCandidate, 'source'>): string {
  if (photo.source === 'ecb') return t('photos.sources.ecb')
  if (photo.source === 'incm') return t('photos.sources.incm')
  if (photo.source === 'mdp') return 'Monnaie de Paris'
  if (photo.source === 'moe') return 'Münze Österreich'
  if (photo.source === 'cfn') return 'CFN (Vaticano)'
  return photo.source === 'numista' ? 'Numista' : 'Wikimedia Commons'
}

/** What a photo search needs to find a coin's ECB image and its photos on Commons, besides its Numista type. */
export interface CoinPhotoDetails {
  year?: number
  country?: string
  denomination?: string
  subject?: string
}

/**
 * A coin's year, country (in English when it can be, as Commons names coin
 * photos), denomination and subject for a photo search. The subject is what
 * follows " – " in the name, unless that is just the country ("2 euro 2026 D
 * – Bremen, Casa do Clima" has one, "… 2022 – Portugal" not).
 */
export function coinPhotoDetails(coin: Pick<Coin, 'name' | 'country' | 'year' | 'denomination'>): CoinPhotoDetails {
  const country = coin.country?.trim() ?? ''
  const separator = coin.name.indexOf(' – ')
  const detail = separator >= 0 ? coin.name.slice(separator + 3).trim() : ''
  return {
    year: coin.year ?? undefined,
    country: countryEnglishName(country),
    denomination: coin.denomination?.trim() || undefined,
    subject: detail && detail.toLowerCase() !== country.toLowerCase() ? detail : undefined,
  }
}

/** The source's name, unless the author already says it ("Monnaie de Paris"). */
function sourceUnlessAuthor(photo: CoinPhotoCandidate): string {
  const source = photoSourceName(photo)
  return source === photo.author ? '' : source
}

/** "© Author · CC BY-SA 4.0 · Wikimedia Commons" shown under a photo. */
export function photoCaption(photo: CoinPhotoCandidate): string {
  return [photo.author ? `© ${photo.author}` : '', photo.license ?? '', sourceUnlessAuthor(photo)].filter(Boolean).join(' · ')
}

/** The credit line kept in the coin's notes once a photo is saved. */
export function photoCreditLine(side: PhotoSide, photo: CoinPhotoCandidate): string {
  const credit = [photo.author, photo.license, sourceUnlessAuthor(photo)].filter(Boolean).join(', ')
  const line = t(side === 'obverse' ? 'photos.creditObverse' : 'photos.creditReverse', { credit })
  return photo.pageUrl ? `${line} – ${photo.pageUrl}` : line
}

/** Wikimedia hosts are not in the app's CSP, so their photos go through the image proxy. */
export function photoLoadVia(photo: Pick<CoinPhotoCandidate, 'source'>): 'direct' | 'proxy' {
  return photo.source === 'numista' || isMintPhoto(photo) ? 'direct' : 'proxy'
}

/** A mint's own photo (its shop's), named as the mint names the coin. */
export function isMintPhoto(photo: Pick<CoinPhotoCandidate, 'source'>): boolean {
  return photo.source === 'incm' || photo.source === 'mdp' || photo.source === 'moe' || photo.source === 'cfn'
}

/** A banknote has a front and a back; a coin an obverse and a reverse. */
export function photoSideLabel(side: PhotoSide, kind: 'coin' | 'banknote' = 'coin'): string {
  if (kind === 'banknote') return side === 'obverse' ? t('banknoteForm.front') : t('banknoteForm.back')
  return side === 'obverse' ? t('common.obverse') : t('common.reverse')
}

/**
 * Shorter searches to try when one finds nothing: the parts of its words
 * ("20 Euro (2002 Series) – Zona do Euro" gives "20 Euro" and "2002 Series"),
 * leaving out a country alone, which finds every coin of it.
 */
export function photoQuerySuggestions(query: string): string[] {
  const whole = query.replace(/\s+/g, ' ').trim().toLocaleLowerCase()
  const found: string[] = []
  for (const raw of query.split(/\s[–—-]\s|[(),;]/)) {
    const part = raw.replace(/\s+/g, ' ').trim()
    const key = part.toLocaleLowerCase()
    if (part.length < 2 || key === whole || countryFlagCode(part)) continue
    if (found.some((other) => other.toLocaleLowerCase() === key)) continue
    found.push(part)
  }
  return found.slice(0, 3)
}

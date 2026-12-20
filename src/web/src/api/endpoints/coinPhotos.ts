// Real coin photos from public sources (ECB, the Portuguese, French and
// Austrian mints, Numista catalogue, Wikimedia Commons), found by search and imported
// into a coin with their credit.
import { api } from '@/api/http'
import type { NumistaDataStatus } from '@/api/endpoints/coins'
import type { CoinImage } from '@/types'

export interface CoinPhotoCandidate {
  source: 'numista' | 'wikimedia' | 'ecb' | 'incm' | 'mdp' | 'moe' | 'cfn'
  /** Set when the source says which side the photo shows. */
  side?: 'obverse' | 'reverse'
  thumbnail: string
  /** Full-size photo to import. */
  imageUrl: string
  pageUrl?: string
  title?: string
  author?: string
  license?: string
  /** "exact" when the source identified this very coin (ECB, a mint's shop). */
  match?: 'exact'
}

export interface CoinPhotoSearchResult {
  status: NumistaDataStatus
  query: string
  photos: CoinPhotoCandidate[]
}

export interface CoinPhotoSearchParams {
  q?: string
  numistaTypeId?: number
  lang: string
  /** With a year, a €2 commemorative's ECB image is looked up too. */
  year?: number
  /** In English when it can be: Wikimedia Commons names coin photos in English. */
  country?: string
  denomination?: string
  subject?: string
  /** What the photos are of; a coin when not given. */
  kind?: 'coin' | 'banknote'
}

export const searchCoinPhotos = (params: CoinPhotoSearchParams) =>
  api.get<CoinPhotoSearchResult>('/coin-photos/search', { params })

/**
 * Gives a euro coin the European Central Bank's images of the sides asked for
 * that it has no image of; the credit is appended to the coin's notes.
 */
export const addOfficialCoinPhotos = (coinId: number, sides: Array<'obverse' | 'reverse'>) =>
  api.post<{ images: CoinImage[] }>(`/coins/${coinId}/official-photos`, { sides })

/**
 * Gives an item photos of the sides it has none of: the official ones, then,
 * with numista, the Numista catalogue's (credited in its notes). refused
 * tells that Numista did not give its photos.
 */
export const completeCoinPhotos = (coinId: number, numista: boolean) =>
  api.post<{ images: CoinImage[]; sources: Array<'official' | 'numista'>; refused: boolean }>(`/coins/${coinId}/complete-photos`, { numista })

/** A photo completeCoinPhotos would add to one side of an item, shown first to be checked. */
export interface CompletePhotoCandidate {
  /** '' for a Wikimedia Commons photo whose file name names no side: its side is the user's to choose. */
  side: 'obverse' | 'reverse' | ''
  source: 'official' | 'numista' | 'commons'
  /** Who has it, as the photo search names it (ecb, incm, mdp, moe, cfn, numista, wikimedia). */
  origin: CoinPhotoCandidate['source']
  imageUrl: string
  thumbnail?: string
  /** The line to keep in the item's notes (importCoinImage's credit). */
  credit: string
  /** A Wikimedia Commons photo's file name, to tell what it shows. */
  title?: string
}

/**
 * The photos completeCoinPhotos would add, adding none: the chosen ones are
 * added with importCoinImage. With commons, Wikimedia Commons photos too,
 * found by the item's country in English (as Commons names it), face value
 * and year, to be chosen one by one.
 */
export const previewCoinPhotos = (coinId: number, numista: boolean, commons?: { country?: string }) =>
  api.post<{ candidates: CompletePhotoCandidate[] }>(`/coins/${coinId}/complete-photos`, {
    numista,
    preview: true,
    ...(commons ? { commons: true, country: commons.country } : {}),
  })

/** Saves a found photo as a coin image; the credit is appended to the coin's notes. */
export const importCoinImage = (
  coinId: number,
  body: { url: string; imageType: 'obverse' | 'reverse'; isPrimary: boolean; credit?: string },
) => api.post<CoinImage>(`/coins/${coinId}/images/import`, body)


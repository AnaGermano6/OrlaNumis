// Numista catalogue browsing: find a coin type and add it with its details
// filled in. Responses are cached server-side to stay inside Numista's free plan.
import { api } from '@/api/http'
import type { CoinMarketValue, CoinRelease, NumistaCatalogPhoto, NumistaDataStatus, NumistaIssueSummary } from '@/api/endpoints/coins'

export interface NumistaCatalogIssuer {
  code: string
  name: string
  /** Wider region or country the issuer belongs to, when different. */
  parent?: string
}

export interface NumistaCatalogSearchItem {
  id: number
  title: string
  issuer: NumistaCatalogIssuer
  minYear?: number
  maxYear?: number
  obverseThumbnail?: string
  reverseThumbnail?: string
  /** Whose the thumbnails are: the ECB's, a mint's, or Numista's (which the browser may be refused). */
  photoSource?: 'ecb' | 'incm' | 'mdp' | 'moe' | 'cfn' | 'numista'
}

export interface NumistaCatalogSearchResult {
  status: NumistaDataStatus
  count: number
  page: number
  types: NumistaCatalogSearchItem[]
}

export interface NumistaCatalogSide {
  description?: string
  lettering?: string
}

export interface NumistaCatalogReference {
  catalogue: string
  number: string
}

export interface NumistaCatalogType {
  id: number
  /** Canonical Numista page, as required for a Numista catalogue reference. */
  url: string
  title: string
  issuer: NumistaCatalogIssuer
  minYear?: number
  maxYear?: number
  denomination?: string
  currency?: string
  /** The type's monetary system, as a coin stores it ("Escudo (1911-2001)", "Euro"). */
  monetarySystem?: string
  rulers: string[]
  composition?: string
  technique?: string
  weightGrams?: number
  /** A coin's diameter, or a banknote's width. */
  diameterMm?: number
  /** A banknote's height. */
  heightMm?: number
  thicknessMm?: number
  shape?: string
  /** Banknotes: who printed them, their watermark and the issuing bank. */
  printers?: string[]
  watermark?: string
  issuingEntity?: string
  /** "coin", "banknote" or "exonumia". */
  category?: string
  series?: string
  /** Numista's comments say the type's coins are issued in a coin card. */
  issuedInCoincard?: boolean
  mints: string[]
  obverse: NumistaCatalogSide
  reverse: NumistaCatalogSide
  edge: NumistaCatalogSide
  references: NumistaCatalogReference[]
  photos: NumistaCatalogPhoto[]
}

export interface NumistaCatalogTypeResult {
  status: NumistaDataStatus
  type?: NumistaCatalogType
  issues: NumistaIssueSummary[]
}

export const searchNumistaIssuers = (q: string, lang: string) =>
  api.get<{ status: NumistaDataStatus; issuers: NumistaCatalogIssuer[] }>('/numista/catalog/issuers', { params: { q, lang } })

export interface NumistaCatalogSearchParams {
  q?: string
  issuer?: string
  /** Reference catalogue code ("KM" or "Y"), searched together with number. */
  catalogue?: string
  number?: string
  year?: number
  page?: number
  /** Types per page, 1–50 (default 20). */
  count?: number
  lang: string
  /** Banknotes instead of coins, or the exonumia, where the 0 euro souvenir notes are. */
  category?: 'coin' | 'banknote' | 'exonumia'
}

export const searchNumistaCatalog = (params: NumistaCatalogSearchParams) =>
  api.get<NumistaCatalogSearchResult>('/numista/catalog/search', { params })

/** A catalogue search the user saved, to run again. */
export interface CatalogSavedSearch {
  id: number
  category: 'coin' | 'banknote'
  issuerCode?: string
  issuerName?: string
  query?: string
  yearFrom?: number
  yearTo?: number
  /** The 0 euro notes (banknotes only). */
  souvenir?: boolean
  createdAt: string
}

export type CatalogSavedSearchInput = Omit<CatalogSavedSearch, 'id' | 'createdAt'>

/** The user's saved searches of coins or of banknotes, the latest first. */
export const listCatalogSavedSearches = (category: 'coin' | 'banknote') =>
  api.get<{ searches: CatalogSavedSearch[] }>('/numista/catalog/saved-searches', { params: { category } })

/** Saves a search; one saved before comes back with status 200 instead of 201. */
export const saveCatalogSearch = (search: CatalogSavedSearchInput) =>
  api.post<CatalogSavedSearch>('/numista/catalog/saved-searches', search)

export const deleteCatalogSavedSearch = (id: number) => api.delete(`/numista/catalog/saved-searches/${id}`)

export const getNumistaCatalogType = (typeId: number, lang: string) =>
  api.get<NumistaCatalogTypeResult>(`/numista/catalog/types/${typeId}`, { params: { lang } })

export interface NumistaCatalogIssuesResult {
  status: NumistaDataStatus
  issues: NumistaIssueSummary[]
  /** Numista could not be reached; the stored issues are shown. */
  stale: boolean
}

/** A type's issues, to tell which one an item is: from the server's cache, without prices. */
export const getNumistaTypeIssues = (typeId: number) =>
  api.get<NumistaCatalogIssuesResult>(`/numista/catalog/types/${typeId}/issues`)

export const getNumistaTypeMarketValue = (typeId: number, params: { currency: string; issueId?: number; year?: number }) =>
  api.get<CoinMarketValue>(`/numista/catalog/types/${typeId}/market-value`, { params })

/** The Numista type of a new coin, when it is sure, and Numista's coins of its country, year and face value it may be. */
export interface ReleaseNumistaType {
  status: NumistaDataStatus
  typeId?: number
  candidates: NumistaCatalogSearchItem[]
}

export const getReleaseNumistaType = (release: CoinRelease) =>
  api.get<ReleaseNumistaType>('/coin-releases/numista-type', {
    params: {
      source: release.source,
      country: release.country || undefined,
      title: release.title,
      faceValue: release.faceValue,
      from: release.from,
      pageUrl: release.pageUrl || undefined,
      imageUrl: release.imageUrl || undefined,
    },
  })

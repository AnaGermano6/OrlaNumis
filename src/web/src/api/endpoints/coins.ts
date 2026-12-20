// coins endpoints. Split out of the former monolithic client.ts;
// re-exported from '@/api/client' so existing imports keep working.
import { api } from '@/api/http'
import type {
  AIJob,
  AIJobStartResponse,
  CatalogRegistry,
  Coin,
  CoinHealthItem,
  CoinHealthListResponse,
  HealthChecklistDimension,
  CoinImage,
  CoinKind,
  CoinListResponse,
  CoinLookupImageRole,
  CoinLookupResponse,
  CoinMutationPayload,
  CoinRecommendation,
  CoinReference,
  CoinReferenceInput,
  ExtinctGroup,
  IntakeCommitRequest,
  IntakeCommitResponse,
  IntakeDraft,
  Material,
  NumistaEnrichmentRequest,
  NumistaLookupOutcome,
  NumistaLookupRequest,
  NumistaQueryProposal,
  NumistaQueryProposalRequest,
  NumistaSearchResponse,
  QuickCaptureDraft,
  QuickCaptureDraftInput,
  QuickCaptureDraftListResponse,
  QuickCaptureDraftStatus,
  QuickCaptureDraftUpdateInput,
  QuickCapturePromoteRequest,
  QuickCapturePromotionResponse,
} from '@/types'
import { appendOptionalFormValue } from '@/api/endpoints/_shared'

// Coins
export const getCoins = (params?: {
  /** Only coins or only banknotes; every item when omitted. */
  kind?: CoinKind
  category?: string
  /** Only coins of one theme. */
  theme?: string
  era?: string
  country?: string
  /** Only the items of one period of the country (with country). */
  period?: string
  /** Only coins of one face value, as written ("2 euro"). */
  denomination?: string
  /** "true": only coins of countries that no longer exist. */
  extinct?: string
  /** Only coins still legal tender, or no longer. */
  circulation?: string
  /** "true": only commemorative coins; "false": only the others. */
  commemorative?: string
  /** Only coins of one Numista kind of coin (a CollectionClassification key). */
  classification?: string
  presentation?: string
  /** "true": only coins held more than once (to trade). */
  repeated?: string
  /** "true": only coins on the trade list (held more than once, or offered to trade). */
  trade?: string
  /** "true": only coins without a grade. */
  ungraded?: string
  /** Only coins of one year (negative before Christ). */
  year?: number
  rarity?: string
  search?: string
  wishlist?: string
  set?: string
  page?: number
  limit?: number
  sort?: string
  order?: string
  seed?: number
}) => api.get<CoinListResponse>('/coins', { params })

const NULLABLE_FIELDS: (keyof Coin)[] = ['weightGrams', 'diameterMm', 'widthMm', 'heightMm', 'purchasePrice', 'currentValue', 'purchaseDate', 'mintLocationId', 'year']

function sanitizeCoin(coin: CoinMutationPayload): CoinMutationPayload {
  const clean: Record<string, unknown> = { ...coin }
  for (const field of NULLABLE_FIELDS) {
    if (clean[field] === '' || clean[field] === undefined) {
      clean[field] = null
    }
  }
  delete clean.mintLocation
  // Default currentValue to purchasePrice if not set (preserve 0 as valid)
  if (clean.currentValue == null && clean.purchasePrice != null) {
    clean.currentValue = clean.purchasePrice
  }
  // Convert date-only strings (YYYY-MM-DD) to RFC3339 for Go
  if (typeof clean.purchaseDate === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(clean.purchaseDate)) {
    clean.purchaseDate = clean.purchaseDate + 'T00:00:00Z'
  }
  return clean as CoinMutationPayload
}

export const getCoin = (id: number) => api.get<Coin>(`/coins/${id}`)

/** Changes how many of a coin the collection has, and nothing else of it. */
export const updateCoinQuantity = (id: number, quantity: number) => api.put<Coin>(`/coins/${id}`, { quantity })

/** An item about to be added, as far as it is known. */
export interface SimilarCoinsQuery {
  kind: 'coin' | 'banknote'
  name?: string
  country?: string
  denomination?: string
  year?: number
  numistaTypeId?: number
  numistaIssueId?: number
  serialNumber?: string
}

/** One of the user's items like the one being added, and why. */
export interface SimilarCoin {
  id: number
  name: string
  kind: 'coin' | 'banknote'
  year?: number
  country?: string
  denomination?: string
  quantity: number
  isWishlist: boolean
  imagePath?: string
  /** The very note, the same Numista type and year, the same details; or the same type of another year (another coin). */
  reason: 'serial' | 'numista' | 'details' | 'other_year'
}

/** The user's items (collection and wishlist) like the one about to be added, the likest first. */
export const findSimilarCoins = (params: SimilarCoinsQuery) =>
  api.get<{ matches: SimilarCoin[] }>('/coins/similar', { params })

/** How many of a Numista type the user has, in the collection and on the wishlist. */
export interface NumistaTypeHolding {
  id: number
  collection: number
  wishlist: number
  /** The wishlist's item of the type when it has only one (a heart takes it off). */
  wishlistCoinId?: number
}

export const getNumistaTypeHoldings = (kind: 'coin' | 'banknote') =>
  api.get<{ types: NumistaTypeHolding[] }>('/coins/numista-types', { params: { kind } })

/** Whether a coin is still legal tender and whether it is commemorative; null when nobody knows. */
export interface CoinStatus {
  /** Still legal tender (a collector coin can be, while not "current" in the KPI). */
  current: boolean | null
  /** Issued for collectors rather than for circulation (Numista's "non-circulating coins"). */
  nonCirculating?: boolean | null
  /** When it stopped being legal tender, if Numista says (usually YYYY-MM-DD). */
  demonetizationDate?: string
  commemorative: boolean | null
  commemoratedTopic?: string
}

export const getCoinStatus = (id: number) => api.get<CoinStatus>(`/coins/${id}/status`)

/** Collection coin IDs by legal tender and commemorative status; a coin nobody knows about is in neither list of a pair. */
export interface CoinStatusGroups {
  /** Circulation coins still legal tender. */
  current: number[]
  demonetized: number[]
  /** Collector (non-circulating) coins, not demonetized. */
  nonCirculating?: number[]
  commemorative: number[]
  regular: number[]
}

export const getCoinStatusGroups = () => api.get<CoinStatusGroups>('/coins/statuses')

export const createCoin = (coin: CoinMutationPayload) => api.post<Coin>('/coins', sanitizeCoin(coin))

export interface MatchCategoryEraResponse {
  match: string
  matched: boolean
}

export const matchCategoryEra = (type: 'category' | 'era', value: string) =>
  api.post<MatchCategoryEraResponse>('/coins/match-category-era', { type, value })

export interface CoinOptionLabels {
  categories: Record<string, string>
  themes?: Record<string, string>
  eras: Record<string, string>
}

export interface CoinOptionsResponse {
  categories: string[]
  /** The themes a coin may have, in the admin's order. */
  themes?: string[]
  eras: string[]
  /** Admin-defined display names keyed by locale (e.g. `pt-PT`), then by stored value. */
  labels: Record<string, CoinOptionLabels>
  /** Collection currency coin prices and values are kept in. */
  currency?: string
  /** How the app shows the era: as it is, hidden, or with the period in its place. */
  eraDisplay?: EraDisplay
}

/** How the app shows the era (Admin › Propriedades). */
export type EraDisplay = 'era' | 'hidden' | 'period'

/** Configured category, theme and era choices; readable by every signed-in user. */
export const getCoinOptions = () => api.get<CoinOptionsResponse>('/coin-options')

export type NumistaDataStatus =
  | 'ok'
  | 'not_linked'
  | 'no_issues'
  | 'no_prices'
  | 'unconfigured'
  | 'unauthorized'
  | 'quota_limited'
  | 'unavailable'

/** One issue (year / mint mark variant) of a Numista type. Year is negative for BC. */
export interface NumistaIssueSummary {
  id: number
  year?: number
  minYear?: number
  maxYear?: number
  mintLetter?: string
  mintage?: number
  comment?: string
  /** A banknote issue: the date printed on it (with year), its signatories, its own Pick number ("176a") and its kind of note. */
  month?: number
  day?: number
  signatures?: NumistaIssueSignature[]
  pick?: string
  variant?: 'replacement' | 'specimen'
}

/** One of the people who signed a banknote issue. */
export interface NumistaIssueSignature {
  name: string
  title?: string
}

/** Numista's estimated price for one grade: g, vg, f, vf, xf, au or unc. */
export interface NumistaGradePrice {
  grade: string
  price: number
}

/** A reference photo from the Numista catalogue; always show its credit. */
export interface NumistaCatalogPhoto {
  side: 'obverse' | 'reverse'
  thumbnail: string
  picture?: string
  copyright?: string
  license?: string
}

export interface CoinMarketValue {
  status: NumistaDataStatus
  numistaTypeId?: number
  numistaUrl?: string
  issues: NumistaIssueSummary[]
  selectedIssueId?: number
  currency: string
  prices: NumistaGradePrice[]
  /** When Numista last returned these prices. */
  fetchedAt?: string
  /** True when a refresh failed and stored values are shown. */
  stale: boolean
  catalogPhotos: NumistaCatalogPhoto[]
}

/** Numista's estimated price per grade for the coin's linked Numista type (cached server-side for days). */
export const getCoinMarketValue = (coinId: number, params: { currency: string; issueId?: number; lang?: string }) =>
  api.get<CoinMarketValue>(`/coins/${coinId}/market-value`, { params })

export async function createIntakeDraft(images: File[], coinCardImage?: File) {
  const formData = new FormData()
  for (const image of images) {
    formData.append('images', image)
  }
  if (coinCardImage) {
    formData.append('coinCardImage', coinCardImage)
  }
  return api.post<IntakeDraft>('/coins/intake/draft', formData)
}


export async function createQuickCaptureDraft(input: QuickCaptureDraftInput) {
  const formData = new FormData()
  appendOptionalFormValue(formData, 'workingTitle', input.workingTitle)
  appendOptionalFormValue(formData, 'dateRange', input.dateRange)
  appendOptionalFormValue(formData, 'era', input.era)
  appendOptionalFormValue(formData, 'acquisitionSource', input.acquisitionSource)
  appendOptionalFormValue(formData, 'notes', input.notes)
  appendOptionalFormValue(formData, 'source', input.source)
  appendOptionalFormValue(formData, 'ngcCertNumber', input.ngcCertNumber)
  appendOptionalFormValue(formData, 'ngcLookupUrl', input.ngcLookupUrl)
  appendOptionalFormValue(formData, 'ngcGrade', input.ngcGrade)
  appendOptionalFormValue(formData, 'labelText', input.labelText)
  appendOptionalFormValue(formData, 'aiConfidence', input.aiConfidence)
  appendOptionalFormValue(formData, 'selectedNumistaId', input.selectedNumistaId)
  appendOptionalFormValue(formData, 'selectedNumistaUrl', input.selectedNumistaUrl)
  if (input.purchasePrice !== undefined && input.purchasePrice !== null) {
    formData.append('purchasePrice', String(input.purchasePrice))
  }
  if (input.obverseImage) formData.append('obverseImage', input.obverseImage)
  if (input.reverseImage) formData.append('reverseImage', input.reverseImage)
  for (const image of input.detailImages ?? []) {
    formData.append('detailImages', image)
  }
  return api.post<QuickCaptureDraft>('/quick-capture/drafts', formData)
}

export const listQuickCaptureDrafts = (params?: { status?: QuickCaptureDraftStatus; page?: number; limit?: number }) =>
  api.get<QuickCaptureDraftListResponse>('/quick-capture/drafts', { params })

export const getQuickCaptureDraft = (id: number) => api.get<QuickCaptureDraft>(`/quick-capture/drafts/${id}`)

export async function updateQuickCaptureDraft(id: number, input: QuickCaptureDraftUpdateInput) {
  const formData = new FormData()
  formData.append('workingTitle', input.workingTitle)
  formData.append('dateRange', input.dateRange)
  formData.append('era', input.era)
  formData.append('acquisitionSource', input.acquisitionSource)
  formData.append('notes', input.notes)
  appendOptionalFormValue(formData, 'source', input.source)
  appendOptionalFormValue(formData, 'ngcCertNumber', input.ngcCertNumber)
  appendOptionalFormValue(formData, 'ngcLookupUrl', input.ngcLookupUrl)
  appendOptionalFormValue(formData, 'ngcGrade', input.ngcGrade)
  appendOptionalFormValue(formData, 'labelText', input.labelText)
  appendOptionalFormValue(formData, 'aiConfidence', input.aiConfidence)
  appendOptionalFormValue(formData, 'selectedNumistaId', input.selectedNumistaId)
  appendOptionalFormValue(formData, 'selectedNumistaUrl', input.selectedNumistaUrl)
  if (input.clearSelectedNumista) formData.append('clearSelectedNumista', 'true')
  if (input.purchasePrice !== null && input.purchasePrice !== undefined) {
    formData.append('purchasePrice', String(input.purchasePrice))
  }
  if (input.removeImageIds) {
    formData.append('removeImageIds', input.removeImageIds)
  }
  if (input.replaceObverse) formData.append('replaceObverse', 'true')
  if (input.replaceReverse) formData.append('replaceReverse', 'true')
  if (input.obverseImage) formData.append('obverseImage', input.obverseImage)
  if (input.reverseImage) formData.append('reverseImage', input.reverseImage)
  for (const file of input.detailImages ?? []) {
    formData.append('detailImages', file)
  }
  return api.put<QuickCaptureDraft>(`/quick-capture/drafts/${id}`, formData)
}

export const discardQuickCaptureDraft = (id: number) =>
  api.post<QuickCaptureDraft>(`/quick-capture/drafts/${id}/discard`)

export const promoteQuickCaptureDraft = (id: number, request: QuickCapturePromoteRequest) =>
  api.post<QuickCapturePromotionResponse>(`/quick-capture/drafts/${id}/promote`, request)

export const commitIntakeDraft = (request: IntakeCommitRequest) =>
  api.post<IntakeCommitResponse>('/coins/intake/commit', {
    ...request,
    overrides: request.overrides ? sanitizeCoin(request.overrides) : undefined,
  })

export const updateCoin = (id: number, coin: CoinMutationPayload, params?: Record<string, string>) =>
  api.put<Coin>(`/coins/${id}`, sanitizeCoin(coin), { params })

export const purchaseCoin = (id: number, data?: { purchasePrice?: number; purchaseDate?: string; purchaseLocation?: string }) =>
  api.post<Coin>(`/coins/${id}/purchase`, data || {})


export const deleteCoin = (id: number) => api.delete(`/coins/${id}`)

/** The wishlist coins a collection coin is: of its Numista type, official photo, or year and name. */
export const getWishlistMatches = (id: number) => api.get<{ coins: Array<{ id: number; name: string }> }>(`/coins/${id}/wishlist-matches`)

export const createCoinReference = (coinId: number, reference: CoinReferenceInput) =>
  api.post<CoinReference>(`/coins/${coinId}/references`, reference)

export const updateCoinReference = (coinId: number, referenceId: number, reference: CoinReferenceInput) =>
  api.put<CoinReference>(`/coins/${coinId}/references/${referenceId}`, reference)

export const deleteCoinReference = (coinId: number, referenceId: number) =>
  api.delete(`/coins/${coinId}/references/${referenceId}`)

export const getCoinRecommendations = (coinId: number) =>
  api.get<{ recommendations: CoinRecommendation[] }>(`/coins/${coinId}/recommendations`)

export const acceptCoinRecommendation = (coinId: number, recommendationId: number) =>
  api.post(`/coins/${coinId}/recommendations/${recommendationId}/accept`)

export const rejectCoinRecommendation = (coinId: number, recommendationId: number) =>
  api.post(`/coins/${coinId}/recommendations/${recommendationId}/reject`)

// Catalog Registry
export const listCatalogs = async () => {
  const res = await api.get<{ catalogs: CatalogRegistry[] }>('/catalogs')
  return res.data.catalogs ?? []
}

/** A theme proposed for an item with none (GET /coins/theme-suggestions). */
export interface ThemeSuggestion {
  coinId: number
  kind: 'coin' | 'banknote'
  name: string
  country?: string
  year?: number | null
  /** One of Admin › Propriedades' themes, as stored ("Sport"). */
  theme: string
  /** Its name (what it celebrates) or, a weaker clue, its sides' descriptions. */
  source: 'name' | 'description'
  /** The words that gave the theme, as written ("Jogos Olímpicos"). */
  match: string
}

export interface MonetarySystemSuggestion {
  coinId: number
  kind: 'coin' | 'banknote'
  name: string
  country?: string
  year?: number | null
  denomination?: string
  /** As a coin stores it ("Euro", "Escudo (1911-2001)"). */
  monetarySystem: string
  /** Its Numista type, as the app keeps it (sure), or its country and year (a guess to check). */
  source: 'numista' | 'country'
}

/** A monetary system for each item of the collection with none; nothing is saved. */
export const getMonetarySystemSuggestions = () => api.get<{ suggestions: MonetarySystemSuggestion[] }>('/coins/monetary-system-suggestions')

export interface MintSuggestion {
  coinId: number
  name: string
  country?: string
  year?: number | null
  denomination?: string
  /** As the coin will store it: the way the collection writes it ("Imprensa Nacional - Casa da Moeda"). */
  mint: string
  /** The mint mark the year's Numista issues show ("INCM", "B"), when they show one. */
  mark?: string
  /** Whether the mint is on the map of mints. */
  onMap: boolean
  /** Every Numista issue of the coin's year names it (by its mark or in a note), or its Numista type was struck there only. */
  source: 'issues' | 'type'
}

/** A mint for each coin of the collection with none, from its Numista type and issues as the app keeps them; nothing is saved. */
export const getMintSuggestions = () => api.get<{ suggestions: MintSuggestion[] }>('/coins/mint-suggestions')

/** What Saúde › Completar dados proposes from the cached Numista types, or lists to give a grade to. */
export type DataSuggestionField = 'denomination' | 'country' | 'material' | 'mintLocation' | 'grade'

export interface DataSuggestion {
  coinId: number
  kind: 'coin' | 'banknote'
  name: string
  country?: string
  year?: number | null
  denomination?: string
  /** The item's primary (or obverse, or first) image, if any. */
  imagePath?: string
  /** What the item will store (a material as stored, "Copper-nickel"; a mint as the collection writes it); none for the grade. */
  value?: string
  /** The mint the item has, which names no place on the map (mintLocation only). */
  written?: string
  /** For the grade: linked to Numista with no value (missing) or an old one (stale), to price once graded. */
  needsValue?: 'missing' | 'stale'
}

/** Proposals for one field (no Numista request), and the items lacking it that got none, to fix by hand. */
export const getDataSuggestions = (field: DataSuggestionField) =>
  api.get<{ suggestions: DataSuggestion[]; unresolved: number; unresolvedItems?: DataSuggestion[] }>('/coins/data-suggestions', { params: { field } })

export interface ValueSuggestion {
  coinId: number
  kind: 'coin' | 'banknote'
  name: string
  country?: string
  year?: number | null
  denomination?: string
  imagePath?: string
  grade: string
  currentValue?: number | null
  /** When the value was last set (or the item bought). */
  valueDate?: string | null
  /** Numista's price for the item's grade (status price), fetched at priceDate. */
  price?: number | null
  priceDate?: string | null
  /** A price kept by the app, none for the grade, or Numista still to be asked. */
  status: 'price' | 'noPrice' | 'unknown'
}

export interface ValueSuggestions {
  suggestions: ValueSuggestion[]
  currency: string
  /** Left out: no grade Numista prices, or no Numista type. */
  withoutGrade: number
  unlinked: number
  /** This month's Numista requests are nearly spent: no price is asked for until next month. */
  quotaPaused: boolean
  /** How many more requests the app may make to Numista this month before it stops asking; absent with no key. */
  requestsLeft?: number
  /** The daily update of values from Numista (Admin › Agendamentos) is on. */
  dailyUpdates?: boolean
}

/** The items with no value (missing) or an old one (stale), with Numista's price for their grade when the app keeps it. */
export const getValueSuggestions = (kind: 'missing' | 'stale') =>
  api.get<ValueSuggestions>('/coins/value-suggestions', { params: { kind } })

/** The most items one request asks Numista the prices of. */
export const VALUE_FETCH_BATCH = 10

/** Asks Numista the prices of up to VALUE_FETCH_BATCH of the items; status tells why it stopped, if it did. */
export const fetchValueSuggestions = (coinIds: number[]) =>
  api.post<{ fetched: number; status: string }>('/coins/value-suggestions/fetch', { coinIds })

/**
 * Makes Numista's price for their grade the items' current value (the one
 * replaced stays in the value history). With an undoKey, undoable tells
 * whether undoValueSuggestions can put the values back.
 */
export const applyValueSuggestions = (coinIds: number[], undoKey?: string) =>
  api.post<{ updated: number; confirmed: number; skipped: number; undoable?: boolean }>('/coins/value-suggestions/apply', { coinIds, undoKey })

/** Puts back the values the last application of prices (its undoKey) replaced. */
export const undoValueSuggestions = (undoKey: string) =>
  api.post<{ restored: number }>('/coins/value-suggestions/undo', { undoKey })

export interface PhotoSuggestion {
  coinId: number
  kind: 'coin' | 'banknote'
  name: string
  country?: string
  year?: number | null
  denomination?: string
  imagePath?: string
  /** The sides the item has a photo of. */
  sides: Array<'obverse' | 'reverse'>
  /** It has a Numista type (numistaTypeId), whose catalogue photos may be added. */
  numista: boolean
  numistaTypeId?: number
}

/** One thing that does not agree in an item: found is what the item says, expected the other side. */
export interface CoherenceIssue {
  code: 'futureYear' | 'euroBefore1999' | 'boughtBeforeMade' | 'boughtInFuture' | 'nameYear' | 'nameValue' | 'typeYears' | 'sameTypeValue' | 'sameTypeCountry'
  found: string
  expected?: string
  /** The Numista type whose years the item's year is not among (typeYears). */
  numistaTypeId?: number
  typeTitle?: string
  /** The other item of the same Numista type (sameTypeValue, sameTypeCountry). */
  otherCoinId?: number
  otherName?: string
}

/** An item of the collection in which something does not agree. */
export interface CoherenceItem {
  coinId: number
  kind: 'coin' | 'banknote'
  name: string
  country?: string
  year?: number | null
  denomination?: string
  imagePath?: string
  issues: CoherenceIssue[]
}

/** What surely does not agree in the collection's items; nothing is changed. */
export const getCoherenceChecks = () => api.get<{ items: CoherenceItem[]; checked: number }>('/coins/coherence-checks')

/** The items with no photo (none) or one only (oneSide). */
export const getPhotoSuggestions = (kind: 'none' | 'oneSide') =>
  api.get<{ items: PhotoSuggestion[] }>('/coins/photo-suggestions', { params: { kind } })

/** A theme for each item of the collection with none, from its words; nothing is saved. */
export const getThemeSuggestions = () => api.get<{ suggestions: ThemeSuggestion[] }>('/coins/theme-suggestions')

// Bulk Operations

/** The most items the server takes in one bulk request. */
export const BULK_BATCH_SIZE = 200

/** A key for one bulk change that can be undone, sent with each of its requests. */
export const newBulkUndoKey = (): string =>
  globalThis.crypto?.randomUUID?.() ?? `${Date.now().toString(36)}-${Math.random().toString(36).slice(2)}`

/**
 * Runs a bulk action on any number of items, BULK_BATCH_SIZE per request (a
 * whole search can be selected), and says how many were changed in all. A
 * request that fails stops it: the batches before it stay done. With an
 * undoKey (the same for every call of one change), the server keeps what a
 * set or value action replaces: undoable tells whether undoBulkAction can put
 * it back.
 */
export const bulkAction = async (
  coinIds: number[],
  action: string,
  opts?: { setId?: number; value?: string; undoKey?: string }
) => {
  let affected = 0
  let undoable = false
  for (let start = 0; start < coinIds.length; start += BULK_BATCH_SIZE) {
    const payload: { coinIds: number[]; action: string; setId?: number; value?: string; undoKey?: string } = {
      coinIds: coinIds.slice(start, start + BULK_BATCH_SIZE),
      action,
    }
    if (opts?.setId !== undefined) payload.setId = opts.setId
    if (opts?.value !== undefined) payload.value = opts.value
    if (opts?.undoKey) payload.undoKey = opts.undoKey
    const res = await api.post<{ message: string; affected: number; undoable?: boolean }>('/coins/bulk', payload)
    affected += res.data.affected ?? 0
    undoable = undoable || res.data.undoable === true
  }
  return { affected, undoable }
}

/** Puts back what the user's last bulk change, the one of undoKey, replaced (410 when it is no longer there). */
export const undoBulkAction = (undoKey: string) =>
  api.post<{ message: string; affected: number }>('/coins/bulk/undo', { undoKey })

/** The ids of every item the list's filters keep (at most 5000), and how many there are. */
export const getCoinIds = (params: Parameters<typeof getCoins>[0]) =>
  api.get<{ ids: number[]; total: number }>('/coins/ids', { params })

// Numista
export const searchNumista = (q: string) => api.get<NumistaSearchResponse>('/numista/search', { params: { q } })

export const proposeNumistaQuery = (request: NumistaQueryProposalRequest) =>
  api.post<NumistaQueryProposal>('/numista/query-proposal', request)

export const lookupNumista = (request: NumistaLookupRequest) =>
  api.post<NumistaLookupOutcome>('/numista/lookup', request)

export const enrichNumista = (request: NumistaEnrichmentRequest, signal?: AbortSignal) =>
  api.post<NumistaLookupOutcome>('/numista/enrich', request, { signal })

// Coin Lookup
export async function lookupCoin(
  images: File[],
  notes = '',
  imageRoles: CoinLookupImageRole[] = [],
  includePriceEstimate = false,
) {
  const formData = new FormData()
  for (const [index, image] of images.entries()) {
    formData.append('images', image)
    const role = imageRoles[index]
    if (role) formData.append('imageRoles', role)
  }
  if (notes.trim()) {
    formData.append('notes', notes.trim())
  }
  if (includePriceEstimate) {
    formData.append('includePriceEstimate', 'true')
  }
  return api.post<CoinLookupResponse>('/coins/lookup', formData)
}



// Images
/** `credit`, when given, says where the photo comes from; the server adds it to the coin's notes. */
export const uploadImage = (coinId: number, file: File, imageType: string, isPrimary: boolean, circleClip?: boolean, credit?: string) => {
  const formData = new FormData()
  formData.append('image', file)
  formData.append('imageType', imageType)
  formData.append('isPrimary', String(isPrimary))
  if (circleClip) {
    formData.append('circleClip', 'true')
  }
  if (credit) {
    formData.append('credit', credit)
  }
  return api.post<CoinImage>(`/coins/${coinId}/images`, formData)
}

export const deleteImage = (coinId: number, imageId: number) =>
  api.delete<{ message: string; cleanupPending?: boolean }>(`/coins/${coinId}/images/${imageId}`)

/** Swaps the coin's obverse and reverse images; returns its images. */
export const swapCoinImageSides = (coinId: number) => api.post<CoinImage[]>(`/coins/${coinId}/images/swap-sides`)

// Analysis
export const analyzeCoin = (coinId: number, side?: 'obverse' | 'reverse') => {
  const params = side ? `?side=${side}` : ''
  return api.post<AIJobStartResponse>(`/coins/${coinId}/analyze${params}`)
}

export const gradeCoin = (coinId: number) =>
  api.post<AIJobStartResponse>(`/coins/${coinId}/grade`)

export const getAIJob = (id: string | number) =>
  api.get<AIJob>(`/ai-jobs/${id}`)

export const getCoinAIJobs = (coinId: number, activeOnly = false) =>
  api.get<AIJob[] | { jobs?: AIJob[] }>(`/coins/${coinId}/ai-jobs`, { params: { activeOnly } })

export const deleteAnalysis = (coinId: number, side: 'obverse' | 'reverse') =>
  api.delete<{ coin: Coin }>(`/coins/${coinId}/analyze?side=${side}`)

export const extractText = (file: File) => {
  const formData = new FormData()
  formData.append('image', file)
  return api.post<{ text: string }>('/extract-text', formData)
}

/**
 * The coins' health. "priority" lists only the coins that miss something, the
 * most urgent first, and with a dimension only what they miss of it.
 */
export const getCoinHealthList = (params?: {
  scope?: 'all' | 'needs_attention' | 'priority'
  dimension?: HealthChecklistDimension
  /** With the priority scope: only the coins of one country, as written on them. */
  country?: string
  /** With the priority scope: only the coins that miss one item (its key, e.g. "images.any"). */
  missing?: string
  page?: number
  limit?: number
}) =>
  api.get<CoinHealthListResponse>('/coins/health', { params })

export const getCoinHealth = (coinId: number) =>
  api.get<CoinHealthItem>(`/coins/${coinId}/health`)

// Autocomplete suggestions
export const getSuggestions = (field: string, q: string) =>
  api.get<string[]>('/suggestions', { params: { field, q } })

export const proxyImage = (url: string) =>
  api.get('/proxy-image', { params: { url }, responseType: 'blob' })

export const scrapeImage = (url: string) =>
  api.get<{ imageUrl: string }>('/scrape-image', { params: { url } })


export const updateListingStatus = (coinId: number, status: string) =>
  api.put(`/coins/${coinId}/listing-status`, { status })

export interface CoinCountryCount {
  country: string
  count: number
}

/** A period of a country's coins, how many it has and the years they span. */
export interface CoinPeriodCount {
  period: string
  count: number
  fromYear?: number
  toYear?: number
}

export interface CoinDenominationCount {
  denomination: string
  count: number
}

/** An era of the collection with how many of its coins (or banknotes) have it. */
export interface CoinEraCount {
  era: string
  count: number
}

/** The collection's eras (not the wishlist's), of its coins or its banknotes, the most common first. */
export const getCoinEras = (kind: CoinKind) => api.get<CoinEraCount[]>('/coins/eras', { params: { kind } })

/** A theme of the collection with how many of its coins (or banknotes) have it. */
export interface CoinThemeCount {
  theme: string
  count: number
}

/** The collection's themes (not the wishlist's), of its coins or its banknotes, the most common first. */
export const getCoinThemes = (kind: CoinKind) => api.get<CoinThemeCount[]>('/coins/themes', { params: { kind } })

/** Face values of the collection (not the wishlist) with coin counts, the most common first. */
export const getCoinDenominations = (kind?: CoinKind) => api.get<CoinDenominationCount[]>('/coins/denominations', kind ? { params: { kind } } : undefined)

/** Countries of the collection (not the wishlist) with coin counts. */
/** The collection's countries, of its coins or its banknotes (every item when kind is omitted). */
/** A country's periods, the most recent first. */
export const getCoinPeriods = (country: string, kind: CoinKind = 'coin') => api.get<CoinPeriodCount[]>('/coins/periods', { params: { country, kind } })

export const getCoinCountries = (kind?: CoinKind) => api.get<CoinCountryCount[]>('/coins/countries', kind ? { params: { kind } } : undefined)

/** A country that no longer exists with how many of the collection's items, and of the wishlist's, are of it. Years are those it existed; today the ISO codes of the countries it is part of. */
export interface ExtinctCountryCount {
  key: string
  name: string
  group: ExtinctGroup
  from: number
  to: number
  today: string[]
  flag?: string
  coins: number
  wishlist: number
}

/** Every country that no longer exists the app knows, by group, with how many of them the collection has. */
export interface ExtinctCountriesReport {
  owned: number
  total: number
  groups: { group: ExtinctGroup; owned: number; total: number }[]
  countries: ExtinctCountryCount[]
}

export const getExtinctCountries = (kind?: CoinKind) => api.get<ExtinctCountriesReport>('/coins/extinct-countries', kind ? { params: { kind } } : undefined)

/** What the wishlist can be filtered by: its countries and years, each with its items, and how many items it has. */
export interface WishlistFilters {
  total: number
  /** Alphabetically. */
  countries: CoinCountryCount[]
  /** The most recent first. */
  years: { year: number; count: number }[]
  /** How many coins and banknotes the whole wishlist has, whichever kind the rest is of. */
  coins?: number
  banknotes?: number
}

/** The wishlist's countries and years, of its coins or its banknotes (every item when kind is omitted). */
export const getWishlistFilters = (kind?: CoinKind) => api.get<WishlistFilters>('/coins/wishlist-filters', kind ? { params: { kind } } : undefined)

export interface CoinCountryFillResult {
  status: NumistaDataStatus
  updated: number
  /** Linked coins still without a country; call again to continue. */
  remaining: number
  failed: number
}

/** Fills missing countries from the coins' Numista types (up to 25 per call). */
export const fillCountriesFromNumista = (lang: string, coinId?: number) =>
  api.post<CoinCountryFillResult>('/coins/country-from-numista', null, { params: { lang, coinId } })

/** What a fill from Numista sets on one coin: only the fields it fills are present. */
export interface CoinNumistaFillChange {
  coinId: number
  name: string
  isWishlist: boolean
  material?: Material
  /** Numista's words for the metal ("Cuproníquel (75% Cu, 25% Ni)"). */
  composition?: string
  /** On a correction, the material it replaces. */
  previousMaterial?: Material
  weightGrams?: number
  diameterMm?: number
  presentation?: string
  /** The type's monetary system ("Escudo (1911-2001)", "Euro"). */
  monetarySystem?: string
}

/** A fill of coin records from the cached Numista types: what it would change, or changed. */
export interface CoinNumistaFillResult {
  applied: boolean
  /** Coins that get at least one field. */
  coins: number
  materials: number
  weights: number
  diameters: number
  presentations: number
  /** Coins and banknotes that get a monetary system. */
  monetarySystems: number
  /** Materials set, by material. */
  byMaterial: Record<string, number>
  /** Coins whose Numista composition fits none of the app's materials. */
  unmatched: number
  /** Coins linked to a Numista type the app has not cached yet. */
  notCached: number
  changes: CoinNumistaFillChange[]
  /** Coins whose material is set but differs from Numista's composition. */
  corrections: CoinNumistaFillChange[]
  /** Corrections saved. */
  corrected: number
}

/** The coins a gallery's filters keep (or every one), as an Excel workbook or a CSV, and the file's name. */
export async function exportCoins(params: Record<string, unknown>, format: 'xlsx' | 'csv', lang: string): Promise<{ blob: Blob; filename: string }> {
  const res = await api.get<Blob>('/coins/export', { params: { ...params, format, lang }, responseType: 'blob' })
  const disposition = String(res.headers?.['content-disposition'] ?? '')
  const filename = /filename="?([^";]+)"?/.exec(disposition)?.[1] ?? `collection.${format}`
  return { blob: res.data, filename }
}

/** A list to send to other collectors: the duplicates to trade, the wishlist, or both. */
export interface ShareListRequest {
  list: 'trades' | 'wishlist' | 'both'
  format: 'pdf' | 'csv'
  /** "pt" or "en". */
  lang: string
  includeValues: boolean
  /** Printed at the top; not stored. */
  contact: string
}

/** Makes the list's file, and the name the server gives it. */
export async function downloadShareList(request: ShareListRequest): Promise<{ blob: Blob; filename: string }> {
  const res = await api.post<Blob>('/coins/share-list', request, { responseType: 'blob' })
  const disposition = String(res.headers?.['content-disposition'] ?? '')
  const filename = /filename="?([^";]+)"?/.exec(disposition)?.[1] ?? `${request.list}.${request.format}`
  return { blob: res.data, filename }
}

/** What completing coin records from the cached Numista types would change. No Numista request. */
export const previewNumistaFill = () => api.get<CoinNumistaFillResult>('/coins/numista-fill')

/** Completes coin records from the cached Numista types, with the material corrections when asked. */
export const applyNumistaFill = (corrections: boolean) =>
  api.post<CoinNumistaFillResult>('/coins/numista-fill', null, { params: { corrections } })

/** One Numista kind of coin and how many collection coins are of it. */
export interface CollectionClassification {
  /** "standard", "circulating-commemorative", "non-circulating" or another kind's label. */
  key: string
  /** Numista's name for it, in the language it was looked up in. */
  label: string
  count: number
}

export interface CollectionSummary {
  /**
   * Coins in the collection (not the wishlist), counting quantities: a
   * coin held three times counts three. The other counts and totalValue count
   * quantities too.
   */
  coins: number
  /** Each different coin once, whatever its quantity. */
  uniqueCoins?: number
  /** Distinct types: same Numista type, or same name when not linked, count once. */
  types: number
  countries: number
  /** Countries of the collection that no longer exist (among countries). */
  extinctCountries?: number
  /** How many countries that no longer exist the app knows (GET /coins/extinct-countries lists them). */
  extinctTotal?: number
  /** Coins still legal tender, as Numista says of their types. */
  currentCoins?: number
  /** Coins Numista says nothing of (not linked to it), left out of currentCoins. */
  circulationUnknown?: number
  /** Coins whose Numista type commemorates something. */
  commemorativeCoins?: number
  /** Coins Numista says nothing of, left out of commemorativeCoins. */
  commemorativeUnknown?: number
  /** Numista's kinds of coin found in the collection, the usual ones first. */
  classifications?: CollectionClassification[]
  /**
   * The items by circulation, each once (as the gallery lists them): still
   * legal tender, no longer (with those of extinct countries), collector
   * items, and those Numista says nothing of.
   */
  circulation?: { current: number; demonetized: number; nonCirculating: number; unknown: number }
  /** The pieces held of each grade, with their quantities; those without one are the rest of coins. */
  byGrade?: { grade: string; count: number }[]
  withoutCountry: number
  /** Coins whose presentation is "coincard". */
  coincards: number
  /** Collection currency: totalValue and the highlights' values are in it. */
  currency?: string
  /** Sum of current values in the collection currency. */
  totalValue: number
  /** Coins without a current value, left out of totalValue. */
  unvaluedCoins: number
  /** What the pieces with a purchase price cost, each times its quantity, in the collection currency. */
  invested?: number
  /** The pieces held that have a purchase price (the others are left out of invested). */
  investedPieces?: number
  /** Different coins held more than once, and the copies beyond the first (to trade). */
  repeatedCoins?: number
  spareCoins?: number
  /** totalValue in euros (converted at the ECB rate for a dollar collection); null when no rate is available. */
  totalValueEur: number | null
  /**
   * Sum of the face values in the collection currency: those in euros, and
   * in escudos at their fixed rate to the euro; null when it cannot be
   * converted to the collection currency.
   */
  faceValue?: number | null
  /** Items held whose face value is not in euros or escudos, left out of faceValue. */
  withoutFaceValue?: number
  /** How much more, in percent, the items with a face value and a value are worth than their face value; null when none has both. */
  valueOverFace?: number | null
  exchangeRate?: { usdPerEur: number; date: string }
  highlights?: CollectionHighlights
}

/** A notable coin of the collection, shown under the gallery KPIs. */
export interface CoinHighlight {
  id: number
  name: string
  country: string
  year: number | null
  dateRange: string
  rarity: string
  grade: string
  /** In US dollars, like every stored value. */
  currentValue: number | null
  imagePath?: string
}

export interface CollectionHighlights {
  rarest: CoinHighlight | null
  oldest: CoinHighlight | null
  mostValuable: CoinHighlight | null
}

/** The ECB euro reference rates: how much of each currency one euro buys. */
export interface ExchangeRates {
  date: string
  perEur: Record<string, number>
  /** The currencies a collection can be kept in, the euro first. */
  currencies: string[]
}

export const getExchangeRates = () => api.get<ExchangeRates>('/exchange-rates')

/** The collection's headline numbers, for its coins or its banknotes (every item when kind is omitted). */
export const getCollectionSummary = (kind?: CoinKind) => api.get<CollectionSummary>('/coins/summary', kind ? { params: { kind } } : undefined)

/** A coin the ECB lists or a mint sells, issued lately or to come. */
export interface CoinRelease {
  /** The ECB, the mint (Portugal's incm, France's mdp, Austria's moe, the Vatican's cfn), or Numista (Portugal's escudos). */
  source: 'ecb' | 'incm' | 'mdp' | 'moe' | 'cfn' | 'numista'
  /** A commemorative (circulating) coin, or a collector (non-circulating) one. */
  kind: 'commemorative' | 'collector'
  /** ISO code of the issuing country; '' for a joint issue of the euro area. */
  country: string
  /** The ECB's feature (in English) or the mint's name for the design. */
  title: string
  /** The ECB's feature in Portuguese, when its Portuguese page gives it. */
  titlePt?: string
  /** Finishes and metals the mint sells the design in. */
  variants?: string[]
  /** The lowest face value; faceValues lists them all when the design has several. */
  faceValue: number
  faceValues?: number[]
  /** The face value's currency when not euros: "PTE" for escudos. */
  currency?: string
  /** The kinds of metal the design is struck in; none when the mint does not say. */
  metals?: CoinReleaseMetal[]
  /** Every coin of it is in a collector's finish: proof or "flor de cunho" (FDC). */
  specialFinish?: boolean
  /** '' when there is no picture to show (Numista's are refused to the app). */
  imageUrl: string
  pageUrl: string
  /** First and last month of the issue period, YYYY-MM; January to December when only the year is known. */
  from: string
  to: string
  issueText?: string
  /** How many are struck, when the source says. */
  volume?: number
  upcoming: boolean
  owned: boolean
  /** A coin of the wishlist is this one; wishlistCoinId is that coin. */
  wishlist?: boolean
  wishlistCoinId?: number
  /** Identifies a coin of the catalogue, to hide it or join it to another. */
  id?: string
  /** For a coin joined to another of the catalogue: that one's id. */
  sameAs?: string
}

/** Gold, silver, or a base metal (cupronickel, nickel brass, copper…). */
export type CoinReleaseMetal = 'gold' | 'silver' | 'base'

export interface CoinReleaseGroup {
  /** The €2 coins (the ECB's commemoratives, and the mints' €2 coins it does not list yet), the mints' collector coins, or the commemoratives of this year and the last of the countries outside the euro (from Numista). */
  source: 'ecb' | 'mints' | 'others'
  /** The year of the ECB's list (0 when it could not be read); for the mints, the current year. */
  year: number
  releases: CoinRelease[]
}

/** New and upcoming coins: the ECB's €2 commemoratives and the collector coins of the mints of Portugal, France and Austria. */
export const getCoinReleases = () => api.get<{ groups: CoinReleaseGroup[] }>('/coin-releases')

/** A country of the catalogue: its €2 commemoratives and collector coins, and how many of each the user has. */
export interface CatalogueCountry {
  /** ISO code, e.g. PT. */
  country: string
  /** "PTE" for Portugal's coins in escudos; absent for the euro. */
  currency?: string
  commemoratives: number
  collector: number
  ownedCommemoratives: number
  ownedCollector: number
  /** A euro country's €2 commemoratives year by year, oldest first, and how many of each the collection has. */
  commemorativeYears?: CatalogueYear[]
  /** A country in another currency whose coins are still being read from Numista: some, or all, are still to come. */
  pending?: boolean
}

/** A €2 coin the euro area's countries issued together (the Treaty of Rome in 2007…), with each country's version. */
export interface JointIssue {
  year: number
  /** The ECB's feature, in English. */
  title: string
  pageUrl: string
  coins: { country: string; imageUrl: string }[]
}

/** The euro area's joint issues, newest first. */
export const getJointIssues = () => api.get<{ issues: JointIssue[] }>('/coin-catalogue/joint-issues')

/** How many coins of one year a part of the catalogue has, and how many of them the collection has. */
export interface CatalogueYear {
  year: number
  total: number
  owned: number
}

/**
 * The countries of the catalogue of commemorative and collector coins, each in
 * its currency (the euro, or Portugal's escudo); and year by year, oldest
 * first, the euro area's €2 commemoratives and each euro country's
 * circulation coins (the eight of each year).
 */
export const getCoinCatalogueCountries = () =>
  api.get<{ countries: CatalogueCountry[]; commemorativeYears?: CatalogueYear[]; circulation?: { country: string; years: CatalogueYear[] }[] }>('/coin-catalogue/countries')

/** A country's coins in euros, or in another currency ("PTE": Portugal's escudos), newest first; complete is false while coins from Numista are partly listed. Hidden are the coins the user hid, or joined to another (sameAs). */
export const getCoinCatalogue = (country: string, currency?: string) =>
  api.get<{ country: string; coins: CoinRelease[]; hidden?: CoinRelease[]; complete: boolean }>('/coin-catalogue', { params: currency ? { country, currency } : { country } })

/** One of the eight euro face values, as the grid names them, from the highest. */
export type EuroGridValue = '2euro' | '1euro' | '50cent' | '20cent' | '10cent' | '5cent' | '2cent' | '1cent'

/** A euro circulation coin of a series in the grid. */
export interface EuroGridCoin {
  value: EuroGridValue
  /** The ECB's image of its side; absent when the ECB shows none. */
  imageUrl?: string
  /** The years of the series the collection has it of. */
  ownedYears: number[]
}

/** A series of a country's circulation coins (a new monarch, pope or design), or of the common side. */
export interface EuroGridSeries {
  from: number
  /** Its last year; absent while it is still struck. */
  to?: number
  coins: EuroGridCoin[]
}

/** A euro country's circulation coins series by series, and its €2 commemoratives, oldest first. */
export interface EuroGridCountry {
  /** ISO code, e.g. BE. */
  country: string
  series: EuroGridSeries[]
  commemoratives: CoinRelease[]
}

/** Every euro coin by country, for a grid: the eight face values, the common side's two series, and each country's coins. */
export interface EuroGrid {
  values: EuroGridValue[]
  commonSides: EuroGridSeries[]
  countries: EuroGridCountry[]
}

/** Every euro coin by country, marking those the collection has. */
export const getEuroGrid = () => api.get<EuroGrid>('/coin-catalogue/euro-grid')

/** How many of a euro circulation coin were struck, year by year: each of its Numista types of the series' years, with their issues. */
export interface EuroGridMintages {
  status: NumistaDataStatus
  types: { typeId: number; title: string; issues: NumistaIssueSummary[] }[]
}

/** A country's coin of a face value struck from one year to another (to absent: still struck), as Numista lists its mintages. */
export const getEuroGridMintages = (country: string, value: EuroGridValue, from: number, to?: number) =>
  api.get<EuroGridMintages>('/coin-catalogue/euro-grid/mintages', { params: to ? { country, value, from, to } : { country, value, from } })

/** Hides a coin from the user's catalogue and the sets made from it. */
export const hideCatalogueCoin = (id: string) => api.put<void>('/coin-catalogue/overrides', { id })

/** Says a coin of the catalogue is the same as another of its country, listed in its place. */
export const joinCatalogueCoin = (id: string, sameAs: string) => api.put<void>('/coin-catalogue/overrides', { id, sameAs })

/** Lists a hidden or joined coin of the catalogue again. */
export const showCatalogueCoin = (id: string) => api.delete<void>('/coin-catalogue/overrides', { params: { id } })

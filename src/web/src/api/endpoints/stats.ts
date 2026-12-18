// stats endpoints. Split out of the former monolithic client.ts;
// re-exported from '@/api/client' so existing imports keep working.
import { api } from '@/api/http'
import type {
  CollectionHealthSummary,
  StatsResponse,
} from '@/types'

/** The statistics of every item, or only of the coins or the banknotes. */
export type StatsKind = '' | 'coin' | 'banknote'

// Stats
export const getStats = (kind: StatsKind = '') => api.get<StatsResponse>('/stats', kind ? { params: { kind } } : undefined)

/** How many coins have each era and theme (those with both). */
/** A cell of the heat map: an era's (or a country's period's) coins of a theme. */
export interface DistributionCell {
  era: string
  period?: string
  country?: string
  theme: string
  count: number
}

/** The heat map's cells, its rows the eras or (by: 'period') each country's periods; of every item, or of one kind. */
export const getDistribution = (by: 'era' | 'period' = 'era', kind: StatsKind = '') => {
  const params = { ...(by === 'period' ? { by } : {}), ...(kind ? { kind } : {}) }
  return api.get<{ cells: DistributionCell[] }>('/stats/distribution', Object.keys(params).length ? { params } : undefined)
}

export const getCollectionHealthSummary = () => api.get<CollectionHealthSummary>('/stats/health')

// Coin of the Day

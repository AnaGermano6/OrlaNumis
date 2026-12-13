// stats endpoints. Split out of the former monolithic client.ts;
// re-exported from '@/api/client' so existing imports keep working.
import { api } from '@/api/http'
import type {
  CollectionHealthSummary,
  StatsResponse,
} from '@/types'

// Stats
export const getStats = () => api.get<StatsResponse>('/stats')

/** How many coins have each era and theme (those with both). */
/** A cell of the heat map: an era's (or a country's period's) coins of a theme. */
export interface DistributionCell {
  era: string
  period?: string
  country?: string
  theme: string
  count: number
}

/** The heat map's cells, its rows the eras or (by: 'period') each country's periods. */
export const getDistribution = (by: 'era' | 'period' = 'era') =>
  api.get<{ cells: DistributionCell[] }>('/stats/distribution', by === 'period' ? { params: { by } } : undefined)

export const getCollectionHealthSummary = () => api.get<CollectionHealthSummary>('/stats/health')

// Coin of the Day

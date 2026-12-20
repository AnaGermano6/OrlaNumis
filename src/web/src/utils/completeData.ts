// Saúde › Completar dados: its tabs, and which completes each item the
// health check finds missing.
import type { HealthChecklistDimension } from '@/types'

/** «Completar dados»'s tabs, in their order. */
export const COMPLETE_DATA_TABS = [
  'themes', 'monetarySystems', 'mints', 'mintLocations', 'faceValues', 'countries', 'materials',
  'grades', 'coherence', 'photos', 'photoSides', 'values', 'staleValues',
] as const
export type CompleteDataTab = (typeof COMPLETE_DATA_TABS)[number]

/** The tab that completes each item of the health check (its key, "images.any"); the AI's have none. */
export const COMPLETE_DATA_TAB_OF: Record<string, CompleteDataTab> = {
  'metadata.theme': 'themes',
  'metadata.monetarySystem': 'monetarySystems',
  'metadata.mint': 'mints',
  'metadata.mintLocation': 'mintLocations',
  'metadata.denomination': 'faceValues',
  'metadata.country': 'countries',
  'metadata.material': 'materials',
  'metadata.grade': 'grades',
  'images.any': 'photos',
  'images.coverage': 'photoSides',
  'valuation.value': 'values',
  'valuation.freshness': 'staleValues',
}

/** The parts of the health score «Completar dados» completes, in their order; the AI's analyses it does not. */
export const COMPLETE_DATA_PARTS = ['metadata', 'images', 'valuation'] as const satisfies readonly HealthChecklistDimension[]
export type CompleteDataPart = (typeof COMPLETE_DATA_PARTS)[number]

/** The tabs that complete each part of the health score, in their order. */
export const COMPLETE_DATA_TABS_OF_PART: Record<CompleteDataPart, CompleteDataTab[]> = {
  metadata: ['themes', 'monetarySystems', 'mints', 'mintLocations', 'faceValues', 'countries', 'materials', 'grades', 'coherence'],
  images: ['photos', 'photoSides'],
  valuation: ['values', 'staleValues'],
}

/** The part of the score a tab completes. */
export function completeDataPartOf(tab: CompleteDataTab): CompleteDataPart {
  return COMPLETE_DATA_PARTS.find((part) => COMPLETE_DATA_TABS_OF_PART[part].includes(tab))!
}

/**
 * The tabs whose lack does not lower the score: a theme is optional, a
 * mint's place on the map too, and what does not agree is there to correct.
 */
export const UNSCORED_TABS: readonly CompleteDataTab[] = ['themes', 'mintLocations', 'coherence']

// Saúde › Completar dados: its tabs, and which completes each item the
// health check finds missing.

/** «Completar dados»'s tabs, in their order. */
export const COMPLETE_DATA_TABS = [
  'themes', 'monetarySystems', 'mints', 'mintLocations', 'faceValues', 'countries', 'materials',
  'grades', 'photos', 'photoSides', 'values', 'staleValues',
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

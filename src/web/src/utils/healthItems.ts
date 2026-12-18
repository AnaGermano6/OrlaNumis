// What a collection health checklist item asks for, in the app's language;
// the server's checklist keys ("metadata.grade") name them.
import { t } from '@/i18n'
import type { HealthQuickAction } from '@/types'

const ITEM_MESSAGES = {
  'metadata.denomination': 'health.items.denomination',
  'metadata.country': 'health.items.country',
  'metadata.monetarySystem': 'health.items.monetarySystem',
  'metadata.mint': 'health.items.mint',
  'metadata.mintLocation': 'health.items.mintLocation',
  'metadata.theme': 'health.items.theme',
  'metadata.material': 'health.items.material',
  'metadata.grade': 'health.items.grade',
  'images.any': 'health.items.anyImage',
  'images.coverage': 'health.items.bothImages',
  'valuation.value': 'health.items.value',
  'valuation.freshness': 'health.items.recentValue',
  'ai.analysis': 'health.items.aiAnalysis',
  'ai.coverage': 'health.items.aiCoverage',
} as const

/** The item's label; an item the app does not know keeps the server's label, or its key. */
export function healthItemLabel(key: string, fallback = ''): string {
  const message = ITEM_MESSAGES[key as keyof typeof ITEM_MESSAGES]
  return message ? t(message) : fallback || key
}

/**
 * Where a quick action of the collection health takes a coin: its AI
 * analysis, or its edit page, for the rest (the value too is set by hand
 * there).
 */
export function healthActionPath(coinId: number, action: HealthQuickAction): string {
  return action === 'run_ai_analysis' ? `/coin/${coinId}/analysis` : `/edit/${coinId}`
}

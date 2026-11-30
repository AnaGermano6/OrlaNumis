// T001: Coin detail section constants for #219
// These constants define the standard section links shown on the coin detail overview page.
// title/description are getters so they follow the current UI locale wherever they are read.
import { t } from '@/i18n'

export interface CoinDetailSection {
  id: 'analysis' | 'health'
  title: string
  description: string
  route: (coinId: number) => string
  /** Needs the AI the admin set up (Admin › IA): not offered without it. */
  requiresAi?: boolean
}

export const COIN_DETAIL_SECTIONS: Record<string, CoinDetailSection> = {
  health: {
    id: 'health',
    get title() { return t('coinDetail.sections.health.title') },
    get description() { return t('coinDetail.sections.health.description') },
    route: (coinId: number) => `/coin/${coinId}/health`,
  },
  analysis: {
    id: 'analysis',
    get title() { return t('coinDetail.sections.analysis.title') },
    get description() { return t('coinDetail.sections.analysis.description') },
    route: (coinId: number) => `/coin/${coinId}/analysis`,
    requiresAi: true,
  },
}

export const SECTION_ORDER: CoinDetailSection['id'][] = ['health', 'analysis']

/** The sections offered, in order: the AI analysis only when the AI can be used. */
export function shownSections(aiAvailable: boolean): CoinDetailSection[] {
  return SECTION_ORDER.map((id) => COIN_DETAIL_SECTIONS[id]!).filter((section) => !section.requiresAi || aiAvailable)
}

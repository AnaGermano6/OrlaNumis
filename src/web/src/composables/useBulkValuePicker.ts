import { computed, ref } from 'vue'
import { coinVocabulary, themeLabel } from '@/i18n/coinVocabulary'
import { t } from '@/i18n'
import { BANKNOTE_GRADES, banknoteGradeLabel } from '@/utils/banknoteAttributes'
import { COIN_FINISHES, COIN_GRADES, COIN_PRESENTATIONS, COIN_RARITIES, coinGradeLabel, presentationLabel, rarityLabel } from '@/utils/coinAttributes'

/** From how many items a change at once is asked about first: there is no undo. */
export const BULK_CONFIRM_FROM = 20

/** What several items selected can be given at once. */
export type BulkValueAction = 'grade' | 'theme' | 'rarity' | 'presentation' | 'trade'

/**
 * The choice of one grade, theme, rarity or presentation for every coin (or
 * banknote) selected, or whether they are offered to trade: which is being
 * chosen, its options as the forms name them, its title, a line under it,
 * and the choice that takes the value away (none for the trade list).
 */
export function useBulkValuePicker(kind: 'coin' | 'banknote', count: () => number) {
  const picking = ref<BulkValueAction | null>(null)

  const options = computed(() => {
    switch (picking.value) {
      case 'theme': return coinVocabulary.themes.map((value) => ({ value, label: themeLabel(value) }))
      case 'rarity': return COIN_RARITIES.map((value) => ({ value, label: rarityLabel(value) }))
      case 'presentation': return COIN_PRESENTATIONS.map((value) => ({ value, label: presentationLabel(value) }))
      case 'trade': return [
        { value: 'true', label: t('collection.bulk.tradeAdd') },
        { value: 'false', label: t('collection.bulk.tradeRemove') },
      ]
    }
    if (kind === 'banknote') return BANKNOTE_GRADES.map((value) => ({ value, label: banknoteGradeLabel(value) }))
    return [...COIN_GRADES, ...COIN_FINISHES].map((value) => ({ value, label: coinGradeLabel(value) }))
  })

  const title = computed(() => {
    const n = count()
    const banknote = kind === 'banknote'
    switch (picking.value) {
      case 'theme': return banknote ? t('banknotes.bulk.themeTitle', { count: n }) : t('collection.bulk.themeTitle', { count: n })
      case 'rarity': return banknote ? t('banknotes.bulk.rarityTitle', { count: n }) : t('collection.bulk.rarityTitle', { count: n })
      case 'presentation': return t('collection.bulk.presentationTitle', { count: n })
      case 'trade': return banknote ? t('banknotes.bulk.tradeTitle', { count: n }) : t('collection.bulk.tradeTitle', { count: n })
    }
    return banknote ? t('banknotes.bulk.gradeTitle', { count: n }) : t('collection.bulk.gradeTitle', { count: n })
  })

  const hint = computed(() => (picking.value === 'trade' ? t('collection.bulk.tradeHint') : ''))

  const unsetLabel = computed(() => {
    switch (picking.value) {
      case 'theme': return t('coinFields.noTheme')
      case 'rarity': return t('collection.groups.noRarity')
      case 'presentation': return t('collection.groups.noPresentation')
      case 'trade': return ''
    }
    return t('collection.bulk.noGrade')
  })

  // The change chosen, said in the question asked before many items change
  // ("Tema: Desporto", "Grau: Sem grau", "Adicionar à lista de trocas").
  function describe(value: string): string {
    const label = options.value.find((option) => option.value === value)?.label ?? (value || unsetLabel.value)
    switch (picking.value) {
      case 'trade': return label
      case 'theme': return `${t('coinFields.theme')}: ${label}`
      case 'rarity': return `${t('coinFields.rarity')}: ${label}`
      case 'presentation': return `${t('coinFields.presentation')}: ${label}`
    }
    return `${t('coinFields.grade')}: ${label}`
  }

  return { picking, options, title, hint, unsetLabel, describe }
}

/**
 * The question asked before a change of BULK_CONFIRM_FROM items or more
 * ("Vai alterar 455 moedas de uma vez: Tema: Desporto. Continuar?"); '' below it.
 */
export function bulkChangeQuestion(kind: 'coin' | 'banknote', count: number, change: string): string {
  if (count < BULK_CONFIRM_FROM) return ''
  return kind === 'banknote' ? t('banknotes.bulk.confirmMany', { count, change }) : t('collection.bulk.confirmMany', { count, change })
}

/** What a toast says once items are offered to trade, or no longer. */
export function bulkTradeToast(kind: 'coin' | 'banknote', offered: boolean, count: number): string {
  if (kind === 'banknote') return offered ? t('banknotes.bulk.tradeAdded', { count }) : t('banknotes.bulk.tradeRemoved', { count })
  return offered ? t('collection.bulk.tradeAdded', { count }) : t('collection.bulk.tradeRemoved', { count })
}

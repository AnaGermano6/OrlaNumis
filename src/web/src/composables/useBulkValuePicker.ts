import { computed, ref } from 'vue'
import { coinVocabulary, themeLabel } from '@/i18n/coinVocabulary'
import { t } from '@/i18n'
import { BANKNOTE_GRADES, banknoteGradeLabel } from '@/utils/banknoteAttributes'
import { COIN_FINISHES, COIN_GRADES, COIN_PRESENTATIONS, COIN_RARITIES, coinGradeLabel, presentationLabel, rarityLabel } from '@/utils/coinAttributes'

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

  return { picking, options, title, hint, unsetLabel }
}

/** What a toast says once items are offered to trade, or no longer. */
export function bulkTradeToast(kind: 'coin' | 'banknote', offered: boolean, count: number): string {
  if (kind === 'banknote') return offered ? t('banknotes.bulk.tradeAdded', { count }) : t('banknotes.bulk.tradeRemoved', { count })
  return offered ? t('collection.bulk.tradeAdded', { count }) : t('collection.bulk.tradeRemoved', { count })
}

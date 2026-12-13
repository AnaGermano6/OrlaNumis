import { computed, ref } from 'vue'
import { coinVocabulary, themeLabel } from '@/i18n/coinVocabulary'
import { t } from '@/i18n'
import { BANKNOTE_GRADES, banknoteGradeLabel } from '@/utils/banknoteAttributes'
import { COIN_FINISHES, COIN_GRADES, coinGradeLabel } from '@/utils/coinAttributes'

/** What several items selected can be given at once. */
export type BulkValueAction = 'grade' | 'theme'

/**
 * The choice of one grade or theme for every coin (or banknote) selected:
 * which is being chosen, its options as the forms name them, its title and
 * the choice that takes it away.
 */
export function useBulkValuePicker(kind: 'coin' | 'banknote', count: () => number) {
  const picking = ref<BulkValueAction | null>(null)

  const options = computed(() => {
    if (picking.value === 'theme') return coinVocabulary.themes.map((value) => ({ value, label: themeLabel(value) }))
    if (kind === 'banknote') return BANKNOTE_GRADES.map((value) => ({ value, label: banknoteGradeLabel(value) }))
    return [...COIN_GRADES, ...COIN_FINISHES].map((value) => ({ value, label: coinGradeLabel(value) }))
  })

  const title = computed(() => {
    const n = count()
    if (picking.value === 'theme') return kind === 'banknote' ? t('banknotes.bulk.themeTitle', { count: n }) : t('collection.bulk.themeTitle', { count: n })
    return kind === 'banknote' ? t('banknotes.bulk.gradeTitle', { count: n }) : t('collection.bulk.gradeTitle', { count: n })
  })

  const unsetLabel = computed(() => (picking.value === 'theme' ? t('coinFields.noTheme') : t('collection.bulk.noGrade')))

  return { picking, options, title, unsetLabel }
}

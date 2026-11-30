// Looks, as an item is being filled in, for the user's items like it (in the
// collection or on the wishlist), so that it is not added twice by mistake;
// and asks before saving one that is there already.
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { findSimilarCoins, type SimilarCoin, type SimilarCoinsQuery } from '@/api/client'
import { useDialog } from '@/composables/useDialog'
import { t } from '@/i18n'
import type { CoinReference, CoinReferenceInput } from '@/types'

/** The Numista type among an item's references, if any. */
export function numistaTypeOf(references: Array<Pick<CoinReference | CoinReferenceInput, 'catalog' | 'number'>> | undefined): number | undefined {
  const number = Number(references?.find((reference) => reference.catalog.trim().toLowerCase() === 'numista')?.number.trim())
  return Number.isInteger(number) && number > 0 ? number : undefined
}

/** Whether an item is known enough to be looked for: its Numista type, its serial number, or its country, face value and year. */
function searchable(query: SimilarCoinsQuery): boolean {
  return Boolean(query.numistaTypeId || query.serialNumber?.trim() || (query.country?.trim() && query.denomination?.trim() && query.year))
}

export function useSimilarCoins(query: () => SimilarCoinsQuery | null, delay = 400) {
  const matches = ref<SimilarCoin[]>([])
  let timer: ReturnType<typeof setTimeout> | undefined
  let seq = 0

  async function look(current: SimilarCoinsQuery | null) {
    const mine = ++seq
    if (!current || !searchable(current)) {
      matches.value = []
      return
    }
    try {
      const res = await findSimilarCoins(current)
      if (mine === seq) matches.value = res.data.matches
    } catch {
      // Not knowing is no reason to stop the user adding the item.
      if (mine === seq) matches.value = []
    }
  }

  watch(() => JSON.stringify(query()), () => {
    clearTimeout(timer)
    timer = setTimeout(() => void look(query()), delay)
  }, { immediate: true })
  onBeforeUnmount(() => clearTimeout(timer))

  /** The same item, not another year's of its type. */
  const duplicates = computed(() => matches.value.filter((match) => match.reason !== 'other_year'))

  /** Looks now (when saving), and asks before adding an item that is there already; true to go on. */
  async function confirmNotDuplicate(adding: 'collection' | 'wishlist'): Promise<boolean> {
    clearTimeout(timer)
    await look(query())
    const same = duplicates.value.find((match) => match.isWishlist === (adding === 'wishlist')) ?? (adding === 'wishlist' ? duplicates.value.find((match) => !match.isWishlist) : undefined)
    if (!same) return true
    const { showConfirm } = useDialog()
    return showConfirm(t(same.isWishlist ? 'addCoin.similar.confirmWishlist' : 'addCoin.similar.confirm', { name: same.name }), {
      title: t('addCoin.similar.confirmTitle'),
      confirmLabel: t('addCoin.similar.addAnyway'),
    })
  }

  return { matches, duplicates, confirmNotDuplicate }
}

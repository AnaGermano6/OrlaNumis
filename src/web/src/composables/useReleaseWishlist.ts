// Saves a new coin (from the releases or the catalogue) to the wishlist at
// once, with its official images, or a type of a type set; and takes it off
// again.
import { addOfficialCoinPhotos, type CoinRelease } from '@/api/client'
import { useCoinsStore } from '@/stores/coins'
import { useCoinOptions } from '@/composables/useCoinOptions'
import type { ChecklistSlot, CoinMutationPayload } from '@/types'
import { buildExtinctWishlistCoin, buildReleaseWishlistCoin, buildTypeWishlistCoin, type ReleasePrefillOptions } from '@/utils/releasePrefill'

/** Saved, or already on the wishlist (the server refuses a second coin of the same shop page). */
export type WishlistSaveResult = 'saved' | 'already'

export interface WishlistSave {
  result: WishlistSaveResult
  /** The wishlist coin: the one saved, or the one already there. */
  coinId?: number
}

export function useReleaseWishlist() {
  // The store is reached when a coin is saved or taken off: a page that only
  // shows the hearts (a set's album) needs none until then.
  let store: ReturnType<typeof useCoinsStore> | null = null
  const coins = () => (store ??= useCoinsStore())
  const { categoryOptions, materialOptions, loadOptions } = useCoinOptions()
  let optionsLoaded: Promise<void> | null = null

  async function save(build: (options: ReleasePrefillOptions) => CoinMutationPayload): Promise<WishlistSave> {
    optionsLoaded ??= loadOptions()
    await optionsLoaded
    try {
      const coinId = (await coins().addCoin(build({ categories: categoryOptions.value, materials: materialOptions.value }))).id
      return { result: 'saved', coinId }
    } catch (error) {
      const data = (error as { response?: { data?: { code?: string; coinId?: number } } })?.response?.data
      if (data?.code === 'wishlist_duplicate') return { result: 'already', coinId: data.coinId }
      throw error
    }
  }

  /** A coin of the releases or the catalogue; of one of Germany's mints, by its letter. */
  async function saveToWishlist(release: CoinRelease, mint?: string): Promise<WishlistSave> {
    const saved = await save((options) => buildReleaseWishlistCoin(release, options, mint))
    if (saved.result === 'saved' && saved.coinId) {
      try {
        await addOfficialCoinPhotos(saved.coinId, ['obverse', 'reverse'])
      } catch {
        // The official images are a convenience; the coin is saved.
      }
    }
    return saved
  }

  /** A type set's type: without pictures (Numista refuses its images to the app). */
  async function saveTypeToWishlist(slot: ChecklistSlot): Promise<WishlistSave> {
    return save((options) => buildTypeWishlistCoin(slot, options))
  }

  /** A coin of a country that no longer exists, any: named by the country (its name as the app shows it). */
  async function saveExtinctToWishlist(slot: ChecklistSlot, name: string): Promise<WishlistSave> {
    return save((options) => buildExtinctWishlistCoin(slot, name, options))
  }

  /** Takes a coin off the wishlist: a wishlist coin is only the wish, so it is deleted. */
  async function removeFromWishlist(coinId: number): Promise<void> {
    await coins().removeCoin(coinId)
  }

  return { saveToWishlist, saveTypeToWishlist, saveExtinctToWishlist, removeFromWishlist }
}

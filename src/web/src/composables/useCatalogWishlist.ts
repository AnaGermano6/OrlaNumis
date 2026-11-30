// Puts a type of the Numista catalogue straight on the wishlist (the search's
// heart), with the details of its type as the add form would fill them in,
// without a year; and takes it off again.
import {
  addOfficialCoinPhotos,
  getNumistaCatalogType,
  listCatalogs,
  type NumistaCatalogSearchItem,
} from '@/api/client'
import { useCoinOptions } from '@/composables/useCoinOptions'
import { useCoinsStore } from '@/stores/coins'
import type { CatalogRegistry, CoinMutationPayload } from '@/types'
import { buildBanknotePrefill } from '@/utils/banknotePrefill'
import { buildCatalogPrefill, type CatalogPrefill } from '@/utils/numistaCatalogPrefill'
import { numistaLang } from '@/utils/numistaCatalog'

/** Numista said why it could not give the type (its quota, no key…). */
export class CatalogTypeUnavailable extends Error {
  constructor(readonly status: string) {
    super(`Numista type unavailable: ${status}`)
  }
}

/** The form's values as a wishlist item: empty ones left out, one of it. */
export function wishlistPayload(prefill: CatalogPrefill, kind: 'coin' | 'banknote'): CoinMutationPayload {
  const fields: Record<string, unknown> = {}
  for (const [key, value] of Object.entries(prefill.fields)) {
    if (value === undefined || value === null) continue
    if (typeof value === 'string') {
      if (value.trim()) fields[key] = value.trim()
      continue
    }
    fields[key] = value
  }
  return {
    ...fields,
    kind,
    name: (fields.name as string | undefined) || 'Untitled',
    category: (fields.category as CoinMutationPayload['category']) || 'Other',
    material: (fields.material as CoinMutationPayload['material']) || (kind === 'banknote' ? 'Paper' : 'Other'),
    quantity: 1,
    isWishlist: true,
    references: prefill.references,
  }
}

export function useCatalogWishlist(category: 'coin' | 'banknote') {
  const { categoryOptions, eraOptions, materialOptions, loadOptions } = useCoinOptions()
  let optionsLoaded: Promise<void> | null = null
  let store: ReturnType<typeof useCoinsStore> | null = null
  const coins = () => (store ??= useCoinsStore())

  /** Saves the type to the wishlist; returns the new item's id. */
  async function saveToWishlist(item: NumistaCatalogSearchItem): Promise<number> {
    optionsLoaded ??= loadOptions()
    const [typeRes, registry] = await Promise.all([
      getNumistaCatalogType(item.id, numistaLang()),
      listCatalogs().catch((): CatalogRegistry[] => []),
      optionsLoaded,
    ])
    const type = typeRes.data.type
    if (typeRes.data.status !== 'ok' || !type) throw new CatalogTypeUnavailable(typeRes.data.status)
    const selection = { type, wishlist: true }
    const prefill = category === 'banknote'
      ? buildBanknotePrefill(selection, { categories: categoryOptions.value, eras: eraOptions.value, registry })
      : buildCatalogPrefill(selection, { categories: categoryOptions.value, eras: eraOptions.value, materials: materialOptions.value, registry })
    const saved = await coins().addCoin(wishlistPayload(prefill, category))
    if (category === 'coin') {
      try {
        await addOfficialCoinPhotos(saved.id, ['obverse', 'reverse'])
      } catch {
        // The official images are a convenience; the wish is saved.
      }
    }
    return saved.id
  }

  /** Takes an item off the wishlist: a wishlist item is only the wish, so it is deleted. */
  async function removeFromWishlist(coinId: number): Promise<void> {
    await coins().removeCoin(coinId)
  }

  return { saveToWishlist, removeFromWishlist }
}

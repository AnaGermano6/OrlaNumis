// wishlist endpoints. Split out of the former monolithic client.ts;
// re-exported from '@/api/client' so existing imports keep working.
import { api } from '@/api/http'
import type { WishlistURLAnalysis } from '@/types'

export const analyzeWishlistURL = (url: string, signal?: AbortSignal) =>
  api.post<WishlistURLAnalysis>('/wishlist/url-intake/analyze', { url }, { signal })

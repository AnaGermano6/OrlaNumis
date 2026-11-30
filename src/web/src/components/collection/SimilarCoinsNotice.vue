<template>
  <div v-if="inCollection.length || inWishlist.length || otherYears" class="mb-4 grid gap-2" data-testid="similar-coins">
    <section v-if="inCollection.length" class="rounded-md border border-status-warning-border bg-status-warning-bg p-3" role="alert" data-testid="similar-in-collection">
      <h2 class="m-0 flex items-center gap-2 text-base font-medium text-warning">
        <TriangleAlert :size="18" aria-hidden="true" />
        {{ kind === 'banknote' ? t('addCoin.similar.inCollectionBanknote') : t('addCoin.similar.inCollection') }}
      </h2>
      <ul class="m-0 mt-2 grid list-none gap-2 p-0">
        <li v-for="match in inCollection" :key="match.id" class="flex min-w-0 flex-wrap items-center gap-3" data-testid="similar-coin">
          <span class="flex h-12 w-12 shrink-0 items-center justify-center overflow-hidden rounded-sm border border-border-subtle bg-input">
            <AuthenticatedImage v-if="match.imagePath" :media-path="match.imagePath" :alt="match.name" class="h-full w-full object-contain" />
            <Coins v-else :size="20" class="text-text-muted" aria-hidden="true" />
          </span>
          <span class="min-w-0 flex-1">
            <strong class="block font-medium text-text-primary [overflow-wrap:anywhere]">{{ match.name }}</strong>
            <span class="block text-chip text-text-secondary">{{ details(match) }}</span>
          </span>
          <span class="flex shrink-0 flex-wrap gap-2">
            <a :href="coinHref(match)" target="_blank" rel="noopener" class="btn btn-secondary btn-sm" data-testid="similar-open">{{ t('addCoin.similar.open') }}</a>
            <button
              v-if="adding === 'collection'"
              type="button"
              class="btn btn-primary btn-sm"
              :disabled="addingOne !== null"
              data-testid="similar-add-one"
              @click="addOne(match)"
            >
              {{ t('addCoin.similar.addOne', { quantity: match.quantity + 1 }) }}
            </button>
          </span>
        </li>
      </ul>
      <p v-if="failed" class="m-0 mt-2 text-chip text-byzantine" role="status">{{ t('addCoin.similar.addOneFailed') }}</p>
    </section>

    <section v-if="inWishlist.length" class="rounded-md border border-gold bg-gold-glow p-3" role="status" data-testid="similar-in-wishlist">
      <h2 class="m-0 text-base font-medium text-text-primary">
        {{ kind === 'banknote' ? t('addCoin.similar.inWishlistBanknote') : t('addCoin.similar.inWishlist') }}
      </h2>
      <p v-if="adding === 'collection'" class="m-0 mt-1 text-chip text-text-secondary">{{ t('addCoin.similar.wishlistHint') }}</p>
      <ul class="m-0 mt-2 grid list-none gap-1 p-0">
        <li v-for="match in inWishlist" :key="match.id" class="flex min-w-0 flex-wrap items-center gap-2">
          <span class="min-w-0 flex-1 text-body text-text-primary [overflow-wrap:anywhere]">{{ match.name }}</span>
          <a :href="coinHref(match)" target="_blank" rel="noopener" class="btn btn-secondary btn-sm">{{ t('addCoin.similar.open') }}</a>
        </li>
      </ul>
    </section>

    <p v-if="otherYears" class="m-0 text-chip text-text-secondary" data-testid="similar-other-years">{{ otherYears }}</p>
  </div>
</template>

<script setup lang="ts">
// Tells, while an item is being added, that the user has it already: in the
// collection (with a way to add one to its quantity instead), on the wishlist,
// or of other years of its Numista type.
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Coins, TriangleAlert } from 'lucide-vue-next'
import { updateCoinQuantity, type SimilarCoin } from '@/api/client'
import AuthenticatedImage from '@/components/AuthenticatedImage.vue'
import { t } from '@/i18n'
import { formatNumistaYear } from '@/utils/numistaCatalog'

const props = withDefaults(defineProps<{
  matches: SimilarCoin[]
  kind?: 'coin' | 'banknote'
  /** Where the item is being added. */
  adding?: 'collection' | 'wishlist'
}>(), { kind: 'coin', adding: 'collection' })

const router = useRouter()
const addingOne = ref<number | null>(null)
const failed = ref(false)

const inCollection = computed(() => props.matches.filter((match) => match.reason !== 'other_year' && !match.isWishlist))
const inWishlist = computed(() => props.matches.filter((match) => match.reason !== 'other_year' && match.isWishlist))
const otherYears = computed(() => {
  const years = [...new Set(props.matches.filter((match) => match.reason === 'other_year' && !match.isWishlist && match.year != null).map((match) => formatNumistaYear(match.year!)))]
  if (!years.length) return ''
  return t(props.kind === 'banknote' ? 'addCoin.similar.otherYearsBanknote' : 'addCoin.similar.otherYears', { years: years.join(', ') })
})

function details(match: SimilarCoin): string {
  return [
    match.reason !== 'other_year' ? t(`addCoin.similar.reasons.${match.reason}`) : '',
    t('addCoin.similar.quantity', { quantity: match.quantity }),
  ].filter(Boolean).join(' · ')
}

// Opened in a new tab, so the form being filled in stays.
function coinHref(match: SimilarCoin): string {
  return `/coin/${match.id}`
}

// One more of the coin held, instead of a second entry: then its page.
async function addOne(match: SimilarCoin) {
  addingOne.value = match.id
  failed.value = false
  try {
    await updateCoinQuantity(match.id, match.quantity + 1)
    await router.push(coinHref(match))
  } catch {
    failed.value = true
  } finally {
    addingOne.value = null
  }
}
</script>

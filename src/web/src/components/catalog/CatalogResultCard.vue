<template>
  <!-- A type of the search: its photos, name, country, years and Numista number;
       what the collection has of it; a heart for the wishlist and a + to add it.
       A row of the list, or a card of the grid. -->
  <article
    class="relative min-w-0 rounded-lg border-2 bg-card transition-colors hover:border-gold"
    :class="[
      held ? 'border-gold' : 'border-[var(--accent-gold-dim)]',
      layout === 'grid' ? 'flex h-full flex-col overflow-hidden' : 'flex flex-wrap items-center gap-x-4 gap-y-3 p-3 sm:p-4',
    ]"
    :data-testid="`catalog-result-${item.id}`"
  >
    <button
      type="button"
      class="min-w-0 rounded-md text-left focus-visible:outline-2 focus-visible:outline-gold focus-visible:outline-offset-2"
      :class="layout === 'grid' ? 'flex h-full w-full flex-col' : 'flex flex-1 basis-[min(100%,24rem)] items-center gap-3 sm:gap-4'"
      @click="$emit('open')"
    >
      <span
        class="relative grid shrink-0 grid-cols-2 items-center gap-2"
        :class="layout === 'grid' ? 'aspect-[2/1] w-full bg-input px-4 py-4' : 'w-28 sm:w-40 xl:w-44'"
      >
        <template v-if="photos.length">
          <span
            v-for="photo in photos"
            :key="photo.url"
            class="min-w-0"
            :class="{ 'col-span-2 mx-auto w-1/2': photos.length === 1 }"
          >
            <CatalogPhoto :url="photo.url" :alt="photo.alt" fluid bare :proxy="proxy" @unavailable="$emit('unavailable', photo.url)" />
          </span>
        </template>
        <span v-else class="col-span-2 flex flex-col items-center gap-1 py-2 text-text-muted" data-testid="catalog-result-no-photo">
          <Coins :size="28" aria-hidden="true" />
          <span class="text-2xs">{{ t('catalog.noPhoto') }}</span>
        </span>
        <!-- On the photos in a grid: held or wished for already. -->
        <span v-if="layout === 'grid' && (held || wished)" class="absolute bottom-2 left-2 flex flex-wrap gap-1">
          <span v-if="held" class="rounded-full border border-gold bg-card px-2.5 py-0.5 text-chip text-text-primary" data-testid="catalog-result-held">{{ t('catalog.held', { count: holding!.collection }) }}</span>
          <span v-if="wished" class="rounded-full border border-border-subtle bg-card px-2.5 py-0.5 text-chip text-text-primary" data-testid="catalog-result-wished">{{ t('catalog.wished') }}</span>
        </span>
      </span>
      <span class="flex min-w-0 flex-1 flex-col gap-1.5" :class="{ 'p-3': layout === 'grid' }">
        <strong class="block text-lg font-medium leading-snug text-text-primary [overflow-wrap:anywhere] sm:text-xl">{{ item.title }}</strong>
        <span class="flex flex-wrap items-center gap-x-2 gap-y-1 text-body text-text-secondary">
          <span v-if="meta">{{ meta }}</span>
          <span v-if="meta" aria-hidden="true">·</span>
          <span class="rounded-md bg-input px-2 py-0.5 text-text-primary" data-testid="catalog-result-number">{{ t('catalog.number', { id: item.id }) }}</span>
        </span>
        <span v-if="credit" class="block text-2xs text-text-muted" data-testid="catalog-result-photo-source">{{ credit }}</span>
      </span>
    </button>

    <span class="flex items-center gap-2" :class="layout === 'grid' ? 'absolute right-2 top-2' : 'ml-auto min-w-0 flex-wrap justify-end'">
      <!-- In a list, beside the buttons: held or wished for already. -->
      <template v-if="layout === 'list'">
        <span v-if="held" class="whitespace-nowrap rounded-full border border-gold px-3 py-1 text-body text-text-primary" data-testid="catalog-result-held">{{ t('catalog.held', { count: holding!.collection }) }}</span>
        <span v-if="wished" class="whitespace-nowrap rounded-full border border-border-subtle px-3 py-1 text-body text-text-primary" data-testid="catalog-result-wished">{{ t('catalog.wished') }}</span>
      </template>
      <!-- The heart only for what the collection has not (or to take a wish off again). -->
      <button
        v-if="!held || wished"
        type="button"
        class="inline-flex h-11 w-11 items-center justify-center rounded-full border border-border-subtle bg-card text-text-secondary transition-colors hover:text-loss focus-visible:outline-2 focus-visible:outline-gold focus-visible:outline-offset-2 disabled:opacity-60"
        :disabled="wishlistBusy || (wished && !holding?.wishlistCoinId)"
        :aria-pressed="wished"
        :aria-label="wishlistLabel"
        :title="wishlistLabel"
        :data-testid="`catalog-result-wishlist-${item.id}`"
        @click="$emit('wishlist')"
      >
        <Heart :size="20" :class="wished ? 'fill-current text-loss' : ''" aria-hidden="true" />
      </button>
      <button
        type="button"
        class="inline-flex h-11 w-11 items-center justify-center rounded-md bg-gold text-surface shadow-sm transition-opacity hover:opacity-90 focus-visible:outline-2 focus-visible:outline-gold focus-visible:outline-offset-2"
        :aria-label="t('catalog.addTitle', { title: item.title })"
        :title="t('catalog.addTitle', { title: item.title })"
        :data-testid="`catalog-result-add-${item.id}`"
        @click="$emit('open')"
      >
        <Plus :size="24" aria-hidden="true" />
      </button>
    </span>
  </article>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Coins, Heart, Plus } from 'lucide-vue-next'
import type { NumistaCatalogSearchItem, NumistaTypeHolding } from '@/api/client'
import CatalogPhoto from '@/components/catalog/CatalogPhoto.vue'
import { t } from '@/i18n'
import { numistaYearRange } from '@/utils/numistaCatalog'

const props = defineProps<{
  item: NumistaCatalogSearchItem
  layout: 'grid' | 'list'
  /** The photos the browser can be given, with their alternative texts. */
  photos: Array<{ url: string; alt: string }>
  /** Whose the photos are ("Foto: Monnaie de Paris"); none without photos. */
  credit: string
  /** Try the image proxy when the browser is refused a photo (not Numista's, which refuses it too). */
  proxy: boolean
  holding?: NumistaTypeHolding
  /** The heart is saving or taking it off. */
  wishlistBusy?: boolean
}>()

defineEmits<{
  /** The row or its +: the type, to add it. */
  open: []
  wishlist: []
  unavailable: [url: string]
}>()

const held = computed(() => (props.holding?.collection ?? 0) > 0)
const wished = computed(() => (props.holding?.wishlist ?? 0) > 0)
const meta = computed(() => [props.item.issuer.name, numistaYearRange(props.item.minYear, props.item.maxYear)].filter(Boolean).join(' · '))
const wishlistLabel = computed(() => {
  if (!wished.value) return t('catalog.wishlist.save')
  if (props.holding?.wishlistCoinId) return t('catalog.wishlist.remove')
  return t('catalog.wishlist.onMany', { count: props.holding?.wishlist ?? 0 })
})
</script>

<template>
  <div class="grid min-w-0 gap-4">
    <NumistaCatalogTypePreview
      v-if="selectedTypeId"
      :type-id="selectedTypeId"
      :category="category"
      :year-hint="searchedYear"
      @back="selectedTypeId = null"
      @use="$emit('use', $event)"
    />

    <!-- As a catalogue: the filters on the left, the search and its results on the right. -->
    <div v-else class="grid min-w-0 grid-cols-[minmax(0,1fr)] items-start gap-5 lg:grid-cols-[18rem_minmax(0,1fr)]">
      <!-- A phone shows the filters when asked (wrapped: a button's own display would show it on a computer). -->
      <div class="lg:hidden">
        <button
          type="button"
          class="btn btn-secondary w-full justify-center"
          :aria-expanded="filtersOpen"
          aria-controls="catalog-filters"
          data-testid="catalog-filters-toggle"
          @click="filtersOpen = !filtersOpen"
        >
          <SlidersHorizontal :size="16" aria-hidden="true" />
          {{ activeFilterCount ? t('catalog.filters.toggleOn', { count: activeFilterCount }) : t('catalog.filters.toggle') }}
        </button>
      </div>

      <aside
        id="catalog-filters"
        class="min-w-0 flex-col gap-5 rounded-lg border border-border-subtle bg-card p-5 shadow-card lg:sticky lg:top-[76px] lg:col-start-1 lg:row-start-1 lg:flex"
        :class="filtersOpen ? 'flex' : 'hidden'"
        :aria-label="t('catalog.filters.title')"
        data-testid="catalog-filters"
      >
        <h2 class="section-label m-0">{{ t('catalog.filters.title') }}</h2>

        <CatalogCountryPicker :model-value="country" @update:model-value="setCountry" />

        <!-- The words searched, as a chip; typed in the search bar. -->
        <div class="flex min-w-0 flex-col gap-1">
          <span class="form-label">{{ text('query') }}</span>
          <CatalogFilterChip
            v-if="appliedQuery"
            :label="appliedQuery"
            :remove-label="t('catalog.filters.removeWords', { words: appliedQuery })"
            data-testid="catalog-query-chip"
            @remove="removeWords"
          />
          <p v-else class="m-0 text-chip text-text-muted">{{ t('catalog.filters.wordsHint') }}</p>
        </div>

        <div class="grid gap-2">
          <span class="form-label mb-0">{{ t('catalog.filters.years') }}</span>
          <CatalogYearRange v-model:year-from="yearFrom" v-model:year-to="yearTo" :bounds="yearBounds" @submit="runSearch(1)" />
          <p class="m-0 text-chip text-text-muted">{{ text('yearHint') }}</p>
        </div>

        <!-- The 0 euro notes are not banknotes for Numista: they are in its exonumia. -->
        <div v-if="category === 'banknote'" class="grid gap-1">
          <label class="flex w-fit items-center gap-2 text-body text-text-primary">
            <input v-model="souvenir" type="checkbox" class="h-4 w-4 accent-[var(--accent-gold)]" data-testid="catalog-souvenir" />
            {{ t('catalog.banknote.souvenir') }}
          </label>
          <p v-if="souvenir" class="m-0 text-chip text-text-muted" data-testid="catalog-souvenir-hint">{{ t('catalog.banknote.souvenirHint') }}</p>
        </div>

        <fieldset class="m-0 grid gap-2 border-0 p-0">
          <legend class="form-label">{{ t('catalog.filters.status') }}</legend>
          <label v-for="option in STATUS_CHOICES" :key="option" class="flex items-center gap-2.5 text-body text-text-primary">
            <input
              type="checkbox"
              class="h-[18px] w-[18px] accent-[var(--accent-gold)]"
              :checked="status === option"
              :data-testid="`catalog-status-${option}`"
              @change="status = ($event.target as HTMLInputElement).checked ? option : 'all'"
            />
            {{ t(`catalog.filters.statuses.${option}`) }}
          </label>
        </fieldset>

        <!-- The searches saved, to run again. -->
        <section v-if="savedSearches.length" class="grid gap-1.5" data-testid="catalog-saved-searches">
          <p class="form-label m-0">{{ t('catalog.saved.title') }}</p>
          <ul class="m-0 grid list-none gap-1 p-0">
            <li v-for="saved in savedSearches" :key="saved.id" class="flex min-w-0 items-center gap-1">
              <button
                type="button"
                class="min-w-0 flex-1 truncate rounded-md px-2 py-1.5 text-left text-body text-text-primary transition-colors hover:bg-card-hover focus-visible:outline-2 focus-visible:outline-gold"
                :title="t('catalog.saved.run', { label: savedLabel(saved) })"
                :data-testid="`catalog-saved-${saved.id}`"
                @click="runSaved(saved)"
              >
                <Bookmark :size="14" class="mr-1 inline align-[-2px] text-gold" aria-hidden="true" />{{ savedLabel(saved) }}
              </button>
              <button
                type="button"
                class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-full text-text-secondary transition-colors hover:bg-card-hover hover:text-text-primary"
                :aria-label="t('catalog.saved.remove', { label: savedLabel(saved) })"
                :title="t('catalog.saved.remove', { label: savedLabel(saved) })"
                :data-testid="`catalog-saved-remove-${saved.id}`"
                @click="removeSaved(saved)"
              >
                <X :size="14" aria-hidden="true" />
              </button>
            </li>
          </ul>
        </section>
      </aside>

      <div class="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-4 lg:col-start-2 lg:row-start-1">
        <!-- The search bar: the words, then saving, clearing and searching, in one row. -->
        <form class="flex min-w-0 flex-col gap-2 rounded-lg border border-border-subtle bg-card p-3 shadow-card md:flex-row md:items-center" role="search" @submit.prevent="runSearch(1)">
          <label class="sr-only" for="catalog-query">{{ text('query') }}</label>
          <span class="relative block min-w-0 flex-1">
            <Search :size="20" class="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 text-text-muted" aria-hidden="true" />
            <input
              id="catalog-query"
              v-model="query"
              class="h-12 w-full rounded-md border border-border-subtle bg-input pl-11 pr-3 text-base text-text-primary placeholder:text-text-muted focus:border-gold focus:outline-none"
              type="search"
              maxlength="200"
              :placeholder="text('queryPlaceholder')"
            />
          </span>
          <!-- On a phone the three share a row, saving shown by its icon. -->
          <span class="flex shrink-0 gap-2">
            <button
              type="button"
              class="btn btn-secondary h-12 shrink-0 whitespace-nowrap !px-3 sm:!px-5"
              :disabled="!canSearch || savingSearch"
              :aria-label="t('catalog.saved.save')"
              :title="t('catalog.saved.save')"
              data-testid="catalog-save-search"
              @click="saveSearch"
            >
              <Bookmark :size="16" aria-hidden="true" /> <span class="hidden sm:inline">{{ t('catalog.saved.save') }}</span>
            </button>
            <button type="button" class="btn btn-secondary h-12 flex-1 justify-center whitespace-nowrap md:flex-none" :disabled="!activeFilterCount" data-testid="catalog-clear" @click="clearFilters">
              {{ t('catalog.filters.clear') }}
            </button>
            <button type="submit" class="btn btn-primary h-12 flex-1 justify-center whitespace-nowrap md:flex-none" :disabled="!canSearch || searching">
              {{ searching && page === 1 ? t('common.searching') : t('common.search') }}
            </button>
          </span>
        </form>

        <p v-if="!searched" class="m-0 px-1 text-body text-text-secondary" data-testid="catalog-intro">{{ text('intro') }}</p>

        <section v-else class="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-3" aria-live="polite">
          <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 px-1">
            <p v-if="searchFailed" class="m-0 text-body text-text-secondary" role="status">{{ t('catalog.searchFailed') }}</p>
            <p v-else-if="searchStatus !== 'ok'" class="m-0 text-body text-text-secondary" role="status">{{ numistaStatusMessage(searchStatus) }}</p>
            <p v-else-if="!results.length && !searching" class="m-0 text-body text-text-secondary" role="status">{{ text('noResults') }}</p>
            <p v-else-if="results.length" class="m-0 text-base text-text-primary" data-testid="catalog-result-count">
              {{ text('resultCount', { count: total }) }}<span v-if="shown.length !== results.length" class="text-body text-text-secondary"> · {{ t('catalog.filters.shown', { shown: shown.length, loaded: results.length }) }}</span>
            </p>
            <span v-if="results.length" class="ml-auto flex min-w-0 items-center gap-3">
              <label class="flex min-w-0 items-center gap-1 text-base text-text-primary">
                <span class="whitespace-nowrap">{{ t('catalog.sort.label') }}:</span>
                <select v-model="sort" class="min-w-0 max-w-full cursor-pointer truncate border-0 bg-transparent py-1 pr-1 text-base font-medium text-text-primary focus-visible:outline-2 focus-visible:outline-gold" data-testid="catalog-sort">
                  <option v-for="option in CATALOG_SORTS" :key="option" :value="option">{{ t(`catalog.sort.${option}`) }}</option>
                </select>
              </label>
              <span class="flex shrink-0 rounded-md border border-border-subtle bg-input p-0.5" role="group" :aria-label="t('collection.view.layout')">
                <button
                  v-for="option in layoutOptions"
                  :key="option.value"
                  type="button"
                  class="inline-flex h-8 w-8 items-center justify-center rounded-[6px] transition-colors"
                  :class="layout === option.value ? 'bg-gold text-surface' : 'text-text-secondary hover:text-text-primary'"
                  :aria-pressed="layout === option.value"
                  :aria-label="option.label"
                  :title="option.label"
                  :data-testid="`catalog-layout-${option.value}`"
                  @click="layout = option.value"
                >
                  <component :is="option.icon" :size="16" aria-hidden="true" />
                </button>
              </span>
            </span>
          </div>

          <p v-if="results.length && !shown.length" class="m-0 px-1 text-body text-text-secondary" role="status" data-testid="catalog-none-shown">{{ t('catalog.filters.noneShown') }}</p>

          <!-- Each result with its photos: the ECB's or the mint's when there are,
               else Numista's, which the browser may be refused. -->
          <ul
            v-if="shown.length"
            class="m-0 grid list-none gap-3 p-0"
            :class="layout === 'grid' ? 'grid-cols-1 sm:grid-cols-2 xl:grid-cols-3' : 'grid-cols-1'"
            data-testid="catalog-results"
          >
            <li v-for="item in shown" :key="item.id" class="min-w-0">
              <CatalogResultCard
                :item="item"
                :layout="layout"
                :photos="shownPhotos(item)"
                :credit="shownPhotos(item).length ? photoCredit(item) : ''"
                :proxy="item.photoSource !== 'numista'"
                :holding="holdings.get(item.id)"
                :wishlist-busy="wishlistBusy.has(item.id)"
                @open="selectedTypeId = item.id"
                @wishlist="toggleWishlist(item)"
                @unavailable="markUnavailable"
              />
            </li>
          </ul>

          <button v-if="results.length < total && searchStatus === 'ok'" type="button" class="btn btn-secondary w-fit" :disabled="searching" @click="runSearch(page + 1)">
            {{ searching ? t('common.loading') : t('catalog.loadMore') }}
          </button>
          <p class="m-0 px-1 text-chip text-text-muted">{{ t('catalog.attribution') }}</p>
        </section>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
// Search the Numista catalogue (optionally within one country) and pick the
// type to add; for banknotes, also the 0 euro souvenir notes, which Numista
// keeps among its exonumia. Searches are cached server-side for a day. Beside
// the results: their years, what the collection has of them and the searches
// saved; each result can go straight to the wishlist.
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { Bookmark, LayoutGrid, List, Search, SlidersHorizontal, X } from 'lucide-vue-next'
import {
  deleteCatalogSavedSearch,
  getNumistaTypeHoldings,
  listCatalogSavedSearches,
  saveCatalogSearch,
  searchNumistaCatalog,
  type CatalogSavedSearch,
  type NumistaTypeHolding,
  type NumistaCatalogIssuer,
  type NumistaCatalogSearchItem,
  type NumistaDataStatus,
} from '@/api/client'
import { t } from '@/i18n'
import CatalogCountryPicker from '@/components/catalog/CatalogCountryPicker.vue'
import CatalogFilterChip from '@/components/catalog/CatalogFilterChip.vue'
import CatalogResultCard from '@/components/catalog/CatalogResultCard.vue'
import CatalogYearRange from '@/components/catalog/CatalogYearRange.vue'
import NumistaCatalogTypePreview from '@/components/catalog/NumistaCatalogTypePreview.vue'
import { CatalogTypeUnavailable, useCatalogWishlist } from '@/composables/useCatalogWishlist'
import { useToast } from '@/composables/useToast'
import {
  CATALOG_SORTS,
  CATALOG_STATUSES,
  catalogYearBounds,
  filterCatalogResults,
  savedSearchLabel,
  sortCatalogResults,
  type CatalogSort,
  type CatalogStatus,
} from '@/utils/catalogResults'
import { numistaLang } from '@/utils/numistaCatalog'
import type { CatalogSelection } from '@/utils/numistaCatalogPrefill'
import { numistaStatusMessage } from '@/utils/numistaMarketValue'
import { photoSourceName } from '@/utils/coinPhotos'

const props = withDefaults(defineProps<{
  /** Banknote types instead of coin types. */
  category?: 'coin' | 'banknote'
}>(), { category: 'coin' })

// A banknote search speaks of banknotes, a coin search of coins.
type CatalogText = 'intro' | 'query' | 'queryPlaceholder' | 'yearHint' | 'noResults' | 'resultCount' | 'obversePhoto' | 'reversePhoto'
  | 'loadingType' | 'typeFailed' | 'chooseGrade' | 'chooseGradeHint' | 'fillCurrentValue'
function text(key: CatalogText, params?: Parameters<typeof t>[1]): string {
  return props.category === 'banknote' ? t(`catalog.banknote.${key}`, params) : t(`catalog.${key}`, params)
}

defineEmits<{
  use: [selection: CatalogSelection]
}>()

const SORT_KEY = 'catalog:sort'
const LAYOUT_KEY = 'catalog:layout'

function readStored<T extends string>(key: string, allowed: readonly T[], fallback: T): T {
  try {
    const saved = localStorage.getItem(key)
    return allowed.find((value) => value === saved) ?? fallback
  } catch {
    return fallback
  }
}

function store(key: string, value: string) {
  try {
    localStorage.setItem(key, value)
  } catch {
    // The choice still applies for this visit.
  }
}

const { showToast } = useToast()

const country = ref<NumistaCatalogIssuer | null>(null)
// The words being typed in the search bar; those of the search made, shown as a chip.
const query = ref('')
const appliedQuery = ref('')
const yearFrom = ref<number | undefined>(undefined)
const yearTo = ref<number | undefined>(undefined)
// Banknotes only: the 0 euro notes, searched in Numista's exonumia.
const souvenir = ref(false)
const status = ref<CatalogStatus>('all')
const sort = ref<CatalogSort>(readStored(SORT_KEY, CATALOG_SORTS, 'relevance'))
const layout = ref<'grid' | 'list'>(readStored(LAYOUT_KEY, ['grid', 'list'] as const, 'list'))
watch(sort, (value) => store(SORT_KEY, value))
watch(layout, (value) => store(LAYOUT_KEY, value))
const layoutOptions = computed(() => [
  { value: 'list' as const, label: t('collection.view.list'), icon: List },
  { value: 'grid' as const, label: t('collection.view.grid'), icon: LayoutGrid },
])
// The place in the collection, as checkboxes: one at a time, or none for every result.
const STATUS_CHOICES = CATALOG_STATUSES.filter((option) => option !== 'all')
// A phone shows the filters when asked.
const filtersOpen = ref(false)

const results = ref<NumistaCatalogSearchItem[]>([])
const total = ref(0)
const page = ref(1)
// Numista's answer to the search ("status" is the collection filter's).
const searchStatus = ref<NumistaDataStatus>('ok')
const searching = ref(false)
const searched = ref(false)
const searchFailed = ref(false)
const searchedYear = ref<number | undefined>(undefined)
const selectedTypeId = ref<number | null>(null)
let searchSeq = 0

// The Numista types the user has already, in the collection or on the wishlist.
const holdings = ref(new Map<number, NumistaTypeHolding>())
const savedSearches = ref<CatalogSavedSearch[]>([])
onMounted(async () => {
  const kind = props.category === 'banknote' ? 'banknote' : 'coin'
  const [held, saved] = await Promise.allSettled([getNumistaTypeHoldings(kind), listCatalogSavedSearches(kind)])
  // Without them the cards say nothing of the collection, and no search is offered again.
  if (held.status === 'fulfilled') holdings.value = new Map(held.value.data.types.map((holding) => [holding.id, holding]))
  if (saved.status === 'fulfilled') savedSearches.value = saved.value.data.searches ?? []
})

// The photos the browser could not be given, left out of their cards.
const unavailablePhotos = reactive(new Set<string>())

function shownPhotos(item: NumistaCatalogSearchItem): Array<{ url: string, alt: string }> {
  return [
    { url: item.obverseThumbnail ?? '', alt: text('obversePhoto') },
    { url: item.reverseThumbnail ?? '', alt: text('reversePhoto') },
  ].filter((photo) => photo.url && !unavailablePhotos.has(photo.url))
}

function markUnavailable(url: string) {
  unavailablePhotos.add(url)
}

// "Foto: Monnaie de Paris": whose the card's photos are.
function photoCredit(item: NumistaCatalogSearchItem): string {
  if (!item.photoSource) return ''
  return t('catalog.photoFrom', { source: photoSourceName({ source: item.photoSource }) })
}

// The results loaded, within the years and the place in the collection chosen,
// in the order chosen. The one year Numista was asked for is its to judge (its
// years can be of another calendar than the types' own).
const shown = computed(() => {
  const askedNumista = exactYear.value !== undefined && exactYear.value === searchedYear.value
  const years = askedNumista ? {} : { yearFrom: yearFrom.value, yearTo: yearTo.value }
  return sortCatalogResults(filterCatalogResults(results.value, { ...years, status: status.value }, holdings.value), sort.value)
})
const yearBounds = computed(() => catalogYearBounds(results.value))
const activeFilterCount = computed(() => [country.value, appliedQuery.value, yearFrom.value !== undefined, yearTo.value !== undefined, status.value !== 'all', souvenir.value].filter(Boolean).length)

const canSearch = computed(() => query.value.trim() !== '' || appliedQuery.value !== '' || country.value !== null || souvenirSearch.value)
const souvenirSearch = computed(() => props.category === 'banknote' && souvenir.value)
// One year (from = to) is asked of Numista; a range keeps the results to it.
const exactYear = computed(() => (yearFrom.value !== undefined && yearFrom.value === yearTo.value ? yearFrom.value : undefined))

// What is sent: the 0 euro notes are found by their face value.
function searchText(): string | undefined {
  const words = appliedQuery.value
  if (!souvenirSearch.value) return words || undefined
  return /^0\s*euro/i.test(words) ? words : ['0 euro', words].filter(Boolean).join(' ')
}

function searchCategory(): 'banknote' | 'exonumia' | undefined {
  if (souvenirSearch.value) return 'exonumia'
  return props.category === 'banknote' ? 'banknote' : undefined
}

/** Every filter off, the words searched too: the search starts again. */
function clearFilters() {
  country.value = null
  appliedQuery.value = ''
  yearFrom.value = undefined
  yearTo.value = undefined
  status.value = 'all'
  souvenir.value = false
  searchAgain()
}

// After a search, another country or no words search again.
function searchAgain() {
  if (!searched.value) return
  if (canSearch.value) void runSearch(1)
  else {
    results.value = []
    total.value = 0
    searched.value = false
  }
}

function setCountry(issuer: NumistaCatalogIssuer | null) {
  country.value = issuer
  searchAgain()
}

function removeWords() {
  appliedQuery.value = ''
  searchAgain()
}

async function runSearch(nextPage: number) {
  if (!canSearch.value) return
  // The words typed become the search's, shown as a chip; the bar is free again.
  if (nextPage === 1 && query.value.trim()) {
    appliedQuery.value = query.value.trim().replace(/\s+/g, ' ')
    query.value = ''
  }
  const seq = ++searchSeq
  searching.value = true
  searched.value = true
  searchFailed.value = false
  filtersOpen.value = false
  if (nextPage === 1) {
    results.value = []
    total.value = 0
    searchedYear.value = exactYear.value
  }
  try {
    const res = await searchNumistaCatalog({
      q: searchText(),
      issuer: country.value?.code,
      year: exactYear.value,
      page: nextPage,
      lang: numistaLang(),
      ...(searchCategory() ? { category: searchCategory() } : {}),
    })
    if (seq !== searchSeq) return
    searchStatus.value = res.data.status
    total.value = res.data.count
    page.value = nextPage
    const known = new Set(results.value.map((item) => item.id))
    results.value = [...results.value, ...res.data.types.filter((item) => !known.has(item.id))]
  } catch {
    if (seq === searchSeq) searchFailed.value = true
  } finally {
    if (seq === searchSeq) searching.value = false
  }
}

// The saved searches: as a line, run again, saved, forgotten.
function savedLabel(saved: CatalogSavedSearch): string {
  return savedSearchLabel(saved, saved.souvenir ? t('catalog.saved.souvenir') : '')
}

function runSaved(saved: CatalogSavedSearch) {
  country.value = saved.issuerCode ? { code: saved.issuerCode, name: saved.issuerName || saved.issuerCode } : null
  query.value = ''
  appliedQuery.value = saved.query ?? ''
  yearFrom.value = saved.yearFrom
  yearTo.value = saved.yearTo
  souvenir.value = props.category === 'banknote' && saved.souvenir === true
  void runSearch(1)
}

const savingSearch = ref(false)
async function saveSearch() {
  if (!canSearch.value || savingSearch.value) return
  savingSearch.value = true
  try {
    const res = await saveCatalogSearch({
      category: props.category === 'banknote' ? 'banknote' : 'coin',
      issuerCode: country.value?.code,
      issuerName: country.value?.name,
      query: (query.value.trim() || appliedQuery.value) || undefined,
      yearFrom: yearFrom.value,
      yearTo: yearTo.value,
      souvenir: souvenirSearch.value || undefined,
    })
    if (!savedSearches.value.some((saved) => saved.id === res.data.id)) savedSearches.value = [res.data, ...savedSearches.value]
    showToast(res.status === 201 ? t('catalog.saved.saved') : t('catalog.saved.already'), res.status === 201 ? 'success' : 'info')
  } catch {
    showToast(t('catalog.saved.failed'), 'error')
  } finally {
    savingSearch.value = false
  }
}

async function removeSaved(saved: CatalogSavedSearch) {
  const before = savedSearches.value
  savedSearches.value = before.filter((entry) => entry.id !== saved.id)
  try {
    await deleteCatalogSavedSearch(saved.id)
  } catch {
    savedSearches.value = before
    showToast(t('catalog.saved.removeFailed'), 'error')
  }
}

// The heart: a type straight on the wishlist, or off it again.
const { saveToWishlist, removeFromWishlist } = useCatalogWishlist(props.category === 'banknote' ? 'banknote' : 'coin')
const wishlistBusy = ref(new Set<number>())

function setHolding(id: number, change: (holding: NumistaTypeHolding) => NumistaTypeHolding) {
  const next = new Map(holdings.value)
  next.set(id, change(next.get(id) ?? { id, collection: 0, wishlist: 0 }))
  holdings.value = next
}

function setBusy(id: number, busy: boolean) {
  const next = new Set(wishlistBusy.value)
  if (busy) next.add(id)
  else next.delete(id)
  wishlistBusy.value = next
}

async function toggleWishlist(item: NumistaCatalogSearchItem) {
  if (wishlistBusy.value.has(item.id)) return
  const holding = holdings.value.get(item.id)
  if (holding?.wishlist && !holding.wishlistCoinId) return
  setBusy(item.id, true)
  try {
    if (holding?.wishlist && holding.wishlistCoinId) {
      try {
        await removeFromWishlist(holding.wishlistCoinId)
        setHolding(item.id, (current) => ({ ...current, wishlist: 0, wishlistCoinId: undefined }))
        showToast(t('catalog.wishlist.removed', { title: item.title }), 'success')
      } catch {
        showToast(t('catalog.wishlist.removeFailed'), 'error')
      }
      return
    }
    try {
      const coinId = await saveToWishlist(item)
      setHolding(item.id, (current) => ({ ...current, wishlist: 1, wishlistCoinId: coinId }))
      showToast(t('catalog.wishlist.saved', { title: item.title }), 'success')
    } catch (error) {
      showToast(error instanceof CatalogTypeUnavailable ? numistaStatusMessage(error.status as NumistaDataStatus) : t('catalog.wishlist.failed'), 'error')
    }
  } finally {
    setBusy(item.id, false)
  }
}
</script>

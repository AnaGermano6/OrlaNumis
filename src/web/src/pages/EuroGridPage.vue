<template>
  <div class="container flex flex-col gap-4 pb-10">
    <DesktopPageContext :title="t('sets.euroGrid.title')">
      <header class="page-header">
        <h1>{{ t('sets.euroGrid.title') }}</h1>
      </header>
    </DesktopPageContext>

    <div v-if="loading" class="card flex items-center gap-3 p-6 text-text-secondary" role="status">
      <div class="spinner"></div>
      <span>{{ t('sets.euroGrid.loading') }}</span>
    </div>
    <div v-else-if="!grid" class="card flex flex-col items-start gap-3 p-6" role="alert">
      <p class="m-0 text-text-secondary">{{ t('sets.euroGrid.failed') }}</p>
      <button class="btn btn-primary" type="button" @click="load">{{ t('common.tryAgain') }}</button>
    </div>

    <template v-else>
      <!-- The circulation coins or the commemoratives; their filters beside them (a phone's behind a floating button). -->
      <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-3">
        <AppTabs v-model="kind" :tabs="tabs" id-prefix="euro-grid" :label="t('sets.euroGrid.kinds')" />
        <div v-if="!isMobile" class="flex flex-wrap items-center gap-2" data-testid="euro-grid-filters">
          <select v-model="country" class="form-select !w-auto" :aria-label="t('sets.euroGrid.country')" data-testid="euro-grid-country">
            <option value="">{{ t('sets.euroGrid.allCountries') }}</option>
            <option v-for="option in countryOptions" :key="option.code" :value="option.code">{{ option.label }}</option>
          </select>
          <select v-if="kind === 'commemorative'" v-model="year" class="form-select !w-auto" :aria-label="t('sets.euroGrid.year')" data-testid="euro-grid-year-filter">
            <option value="">{{ t('sets.euroGrid.allYears') }}</option>
            <option v-for="option in allYears" :key="option" :value="String(option)">{{ option }}</option>
          </select>
          <select v-model="state" class="form-select !w-auto" :aria-label="t('sets.euroGrid.state')" data-testid="euro-grid-state">
            <option v-for="option in STATES" :key="option" :value="option">{{ t(`sets.euroGrid.states.${option}`) }}</option>
          </select>
          <ClearFiltersButton v-if="activeFilters" @clear="clearFilters" />
        </div>
      </div>

      <!-- A phone zooms the coins in or out, and back to the size that fits. -->
      <div v-if="isMobile" class="flex items-center gap-3" data-testid="euro-grid-zoom">
        <input
          v-model.number="zoom"
          type="range"
          class="min-w-0 flex-1 accent-[var(--accent-gold)]"
          :min="EURO_GRID_ZOOM.min"
          :max="EURO_GRID_ZOOM.max"
          :step="EURO_GRID_ZOOM.step"
          :aria-label="t('sets.euroGrid.zoom')"
          :aria-valuetext="`${Math.round(zoom * 100)}%`"
          data-testid="euro-grid-zoom-range"
        />
        <button
          type="button"
          class="flex h-10 w-10 shrink-0 cursor-pointer items-center justify-center rounded-full text-text-secondary transition-colors hover:text-gold focus-visible:outline-2 focus-visible:outline-gold disabled:cursor-default disabled:opacity-40"
          :disabled="zoom === 1"
          :aria-label="t('sets.euroGrid.zoomReset')"
          :title="t('sets.euroGrid.zoomReset')"
          data-testid="euro-grid-zoom-reset"
          @click="zoom = 1"
        >
          <RotateCcw :size="20" aria-hidden="true" />
        </button>
      </div>

      <MobileFilterBar
        v-if="isMobile"
        v-model:menu-open="filtersOpen"
        :title="t('sets.euroGrid.filtersTitle')"
        :active-filters="activeFilters"
        :done-label="t('collection.menu.showResults', { count: shownCoins })"
        @clear="clearFilters"
      >
        <div class="flex flex-col gap-4" data-testid="euro-grid-filters">
          <label class="flex min-w-0 flex-col gap-1">
            <span class="section-label mb-0">{{ t('sets.euroGrid.country') }}</span>
            <select v-model="country" class="form-select h-10 w-full bg-card !py-0 text-body" data-testid="euro-grid-country">
              <option value="">{{ t('sets.euroGrid.allCountries') }}</option>
              <option v-for="option in countryOptions" :key="option.code" :value="option.code">{{ option.label }}</option>
            </select>
          </label>
          <label v-if="kind === 'commemorative'" class="flex min-w-0 flex-col gap-1">
            <span class="section-label mb-0">{{ t('sets.euroGrid.year') }}</span>
            <select v-model="year" class="form-select h-10 w-full bg-card !py-0 text-body" data-testid="euro-grid-year-filter">
              <option value="">{{ t('sets.euroGrid.allYears') }}</option>
              <option v-for="option in allYears" :key="option" :value="String(option)">{{ option }}</option>
            </select>
          </label>
          <label class="flex min-w-0 flex-col gap-1">
            <span class="section-label mb-0">{{ t('sets.euroGrid.state') }}</span>
            <select v-model="state" class="form-select h-10 w-full bg-card !py-0 text-body" data-testid="euro-grid-state">
              <option v-for="option in STATES" :key="option" :value="option">{{ t(`sets.euroGrid.states.${option}`) }}</option>
            </select>
          </label>
        </div>
      </MobileFilterBar>

      <div :id="`euro-grid-panel-${kind}`" role="tabpanel" :aria-labelledby="`euro-grid-tab-${kind}`">
        <p v-if="!shownCoins" class="m-0 text-body text-text-secondary" data-testid="euro-grid-empty">{{ t('sets.euroGrid.empty') }}</p>
        <EuroCirculationGrid
          v-else-if="kind === 'circulation'"
          :zoom="isMobile ? zoom : 1"
          :values="grid.values"
          :common-sides="country || state !== 'all' ? null : grid.commonSides"
          :countries="circulationCountries"
          :state="state"
          @select="selection = $event"
        />
        <EuroCommemorativeGrid v-else :zoom="isMobile ? zoom : 1" :countries="commemorativeCountries" :years="shownYears" :state="state" @select="selection = $event" />
      </div>
    </template>

    <EuroGridCoinDetail :selection="selection" @close="selection = null" @wishlist="onWishlist" />
  </div>
</template>

<script setup lang="ts">
// Every euro coin by country, in a grid: the circulation coins (a row for
// each series of a country, a column for each value, the common side first)
// or the €2 commemoratives (a row for each country, a column for each
// year), with the ECB's images and a tick on those the collection has.
// Filtered by country, by year (the commemoratives) and by what the
// collection has or misses (the others fade). A coin tapped shows how many
// were struck; a commemorative can be saved to the wishlist from there.
import { computed, onMounted, ref, watch } from 'vue'
import { RotateCcw } from 'lucide-vue-next'
import { getEuroGrid, type CoinRelease, type EuroGrid } from '@/api/client'
import AppTabs from '@/components/AppTabs.vue'
import DesktopPageContext from '@/components/DesktopPageContext.vue'
import MobileFilterBar from '@/components/collection/MobileFilterBar.vue'
import EuroCirculationGrid from '@/components/euro-grid/EuroCirculationGrid.vue'
import EuroCommemorativeGrid from '@/components/euro-grid/EuroCommemorativeGrid.vue'
import EuroGridCoinDetail from '@/components/euro-grid/EuroGridCoinDetail.vue'
import ClearFiltersButton from '@/components/ui/ClearFiltersButton.vue'
import { useLayout } from '@/composables/useLayout'
import { intlLocale, t } from '@/i18n'
import { releaseCountryName } from '@/utils/coinReleases'
import { withFlagOfCode } from '@/utils/countryFlags'
import { EURO_GRID_ZOOM, fadedByState, keepEuroGridZoom, readEuroGridZoom, releaseYear, type EuroGridSelection, type EuroGridState } from '@/utils/euroGrid'

type Kind = 'circulation' | 'commemorative'
const STATES: EuroGridState[] = ['all', 'owned', 'missing']

const { isMobile } = useLayout()
const grid = ref<EuroGrid | null>(null)
const loading = ref(true)
const kind = ref<Kind>('circulation')
const country = ref('')
/** A year of the commemoratives ("2007"), or '' for every one. */
const year = ref('')
const state = ref<EuroGridState>('all')
const filtersOpen = ref(false)
const selection = ref<EuroGridSelection | null>(null)
// A phone's zoom of the coins, kept for the next visit.
const zoom = ref(readEuroGridZoom())
watch(zoom, (value) => keepEuroGridZoom(value))

const tabs = computed(() => [
  { id: 'circulation' as const, label: t('sets.euroGrid.circulation') },
  { id: 'commemorative' as const, label: t('sets.euroGrid.commemorative') },
])

async function load() {
  loading.value = true
  try {
    grid.value = (await getEuroGrid()).data
  } catch {
    grid.value = null
  } finally {
    loading.value = false
  }
}
onMounted(load)

// The countries by name, in the language shown.
const countries = computed(() => [...(grid.value?.countries ?? [])]
  .sort((a, b) => releaseCountryName(a.country).localeCompare(releaseCountryName(b.country), intlLocale())))
const countryOptions = computed(() => countries.value.map((entry) => ({ code: entry.country, label: withFlagOfCode(entry.country, releaseCountryName(entry.country)) })))

// Every year of the commemoratives, from the first to the latest.
const allYears = computed(() => {
  const found = countries.value.flatMap((entry) => entry.commemoratives.map(releaseYear)).filter((value) => Number.isFinite(value))
  if (!found.length) return []
  const first = Math.min(...found)
  const last = Math.max(...found)
  return Array.from({ length: last - first + 1 }, (_, index) => first + index)
})

const circulationCountries = computed(() => countries.value.filter((entry) => !country.value || entry.country === country.value))
const shownYears = computed(() => (year.value ? [Number(year.value)] : allYears.value))
// Only the countries with a coin of the years shown.
const commemorativeCountries = computed(() => countries.value.filter((entry) => (!country.value || entry.country === country.value)
  && entry.commemoratives.some((release) => shownYears.value.includes(releaseYear(release)))))

// How many coins stand out (not faded), for the sheet's button.
const shownCoins = computed(() => {
  if (kind.value === 'circulation') {
    return circulationCountries.value.reduce((total, entry) => total + entry.series
      .reduce((sum, series) => sum + series.coins.filter((coin) => !fadedByState(coin.ownedYears.length > 0, state.value)).length, 0), 0)
  }
  return commemorativeCountries.value.reduce((total, entry) => total + entry.commemoratives
    .filter((release) => shownYears.value.includes(releaseYear(release)) && !fadedByState(release.owned, state.value)).length, 0)
})

// The year counts only where it is offered: the commemoratives.
const activeFilters = computed(() => [country.value, kind.value === 'commemorative' && year.value, state.value !== 'all'].filter(Boolean).length)

function clearFilters() {
  country.value = ''
  year.value = ''
  state.value = 'all'
}

// A commemorative saved to the wishlist, or taken off: its heart in the grid follows.
function onWishlist(release: CoinRelease, wishlisted: boolean, coinId: number | null) {
  release.wishlist = wishlisted
  release.wishlistCoinId = coinId ?? undefined
}

// The year is the commemoratives' own.
watch(kind, (value) => {
  if (value === 'circulation') year.value = ''
})
</script>

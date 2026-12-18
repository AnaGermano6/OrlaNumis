<template>
  <section :class="bare ? '' : 'rounded-md border border-border-subtle bg-card p-4'" :aria-label="t('map.controls.title')">
    <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
      <label class="flex min-w-0 flex-col gap-1">
        <span class="section-label mb-0">{{ t('map.controls.colorBy') }}</span>
        <select v-model="metric" class="form-select min-h-[38px] bg-card !py-0 text-body" data-testid="map-metric">
          <option value="coins">{{ mapT(kind, 'map.controls.metricCoins') }}</option>
          <option value="value">{{ t('map.controls.metricValue') }}</option>
          <option value="types">{{ t('map.controls.metricTypes') }}</option>
        </select>
      </label>
      <label class="flex min-w-0 flex-col gap-1">
        <span class="section-label mb-0">{{ t('map.controls.target') }}</span>
        <select v-model="target" class="form-select min-h-[38px] bg-card !py-0 text-body" data-testid="map-target">
          <option value="">{{ t('map.controls.targetNone') }}</option>
          <option value="euro">{{ t('map.controls.targetEuro') }}</option>
          <option value="europe">{{ t('map.controls.targetEurope') }}</option>
          <option value="world">{{ t('map.controls.targetWorld') }}</option>
        </select>
      </label>
      <!-- A phone has the continents here, in place of their totals under the
           map: one alone still zooms the map to it. -->
      <label v-if="continents?.length" class="flex min-w-0 flex-col gap-1">
        <span class="section-label mb-0">{{ t('map.controls.continent') }}</span>
        <select v-model="continent" class="form-select min-h-[38px] bg-card !py-0 text-body" data-testid="map-continent">
          <option value="">{{ t('map.continents.all') }}</option>
          <option v-for="row in continents" :key="row.continent" :value="row.continent">{{ t(CONTINENT_LABEL_KEYS[row.continent]) }} · {{ mapT(kind, 'map.country.coins', { count: row.coins }) }}</option>
        </select>
      </label>
      <label class="flex min-w-0 flex-col gap-1">
        <span class="section-label mb-0">{{ t('map.controls.circulation') }}</span>
        <select :value="filters.circulation" class="form-select min-h-[38px] bg-card !py-0 text-body" data-testid="map-circulation" @change="setFilter('circulation', ($event.target as HTMLSelectElement).value)">
          <option value="">{{ t('map.controls.allCoins') }}</option>
          <option value="current">{{ t('map.controls.current') }}</option>
          <option value="demonetized">{{ t('map.controls.demonetized') }}</option>
          <option value="nonCirculating">{{ t('map.controls.nonCirculating') }}</option>
        </select>
      </label>
      <label class="flex min-w-0 flex-col gap-1">
        <span class="section-label mb-0">{{ t('map.controls.commemorative') }}</span>
        <select :value="filters.commemorative" class="form-select min-h-[38px] bg-card !py-0 text-body" data-testid="map-commemorative" @change="setFilter('commemorative', ($event.target as HTMLSelectElement).value)">
          <option value="">{{ t('map.controls.allCoins') }}</option>
          <option value="true">{{ t('map.controls.commemorativeOnly') }}</option>
          <option value="false">{{ t('map.controls.regularOnly') }}</option>
        </select>
      </label>
      <label v-if="showsEra() && (eras.length > 1 || filters.era)" class="flex min-w-0 flex-col gap-1">
        <span class="section-label mb-0">{{ t('map.controls.era') }}</span>
        <select :value="filters.era" class="form-select min-h-[38px] bg-card !py-0 text-body" data-testid="map-era" @change="setFilter('era', ($event.target as HTMLSelectElement).value)">
          <option value="">{{ t('map.controls.allEras') }}</option>
          <option v-for="era in eras" :key="era" :value="era">{{ eraLabel(era) }}</option>
        </select>
      </label>
      <label class="flex min-w-0 flex-col gap-1">
        <span class="section-label mb-0">{{ t('map.controls.yearFrom') }}</span>
        <input :value="filters.yearFrom ?? ''" type="number" inputmode="numeric" class="form-input h-[38px]" data-testid="map-year-from" @change="setYear('yearFrom', ($event.target as HTMLInputElement).value)" />
      </label>
      <label class="flex min-w-0 flex-col gap-1">
        <span class="section-label mb-0">{{ t('map.controls.yearTo') }}</span>
        <input :value="filters.yearTo ?? ''" type="number" inputmode="numeric" class="form-input h-[38px]" data-testid="map-year-to" @change="setYear('yearTo', ($event.target as HTMLInputElement).value)" />
      </label>
      <fieldset class="m-0 flex min-w-0 flex-col gap-1 border-0 p-0">
        <legend class="section-label mb-1">{{ t('map.controls.layers') }}</legend>
        <!-- Mints strike coins: no layer of them for banknotes. -->
        <label v-if="kind !== 'banknote'" class="flex items-center gap-2 text-body text-text-primary">
          <input v-model="showMints" type="checkbox" class="h-4 w-4 accent-[var(--accent-gold)]" data-testid="map-layer-mints" />
          {{ t('map.controls.mints') }}
        </label>
        <label class="flex items-center gap-2 text-body text-text-primary">
          <input v-model="showExtinct" type="checkbox" class="h-4 w-4 accent-[var(--accent-gold)]" data-testid="map-layer-extinct" />
          {{ t('map.controls.extinct') }}
        </label>
      </fieldset>
    </div>
    <!-- How many coins the filters keep; and, beside, every filter and the
         target off at once (in a phone's sheet, its own button does it). -->
    <div v-if="hasMapFilters(filters) || (target && !bare)" class="mt-3 flex flex-wrap items-center gap-3 text-chip text-text-secondary">
      <span v-if="hasMapFilters(filters)" role="status">{{ mapT(kind, 'map.controls.filtered', { shown: shownCount, total: totalCount }) }}</span>
      <ClearFiltersButton v-if="!bare" @clear="clearFilters" />
    </div>
  </section>
</template>

<script setup lang="ts">
// The map's options: what the colours measure, which countries a target
// still misses, on a phone the continent, which coins count (legal tender,
// commemorative, period, years) and the extra layers (mints, extinct
// countries).
import ClearFiltersButton from '@/components/ui/ClearFiltersButton.vue'
import { t } from '@/i18n'
import { mapT, type MapKind } from '@/utils/mapText'
import { eraLabel, showsEra } from '@/i18n/coinVocabulary'
import { CONTINENT_LABEL_KEYS, EMPTY_MAP_FILTERS, hasMapFilters, type ContinentTotals, type MapFilters, type MapMetric, type MapTarget } from '@/utils/collectionMap'
import type { Continent } from '@/utils/mapGeography'

withDefaults(defineProps<{
  /** The periods of the collection's coins. */
  eras: string[]
  shownCount: number
  totalCount: number
  /** Without a card of its own: in a phone's sheet. */
  bare?: boolean
  /** The coins by continent, to choose one (a phone's sheet); none otherwise. */
  continents?: ContinentTotals[]
  /** Coins or banknotes: says "notas" for banknotes. */
  kind?: MapKind
}>(), { bare: false, continents: undefined, kind: 'coin' })

const metric = defineModel<MapMetric>('metric', { required: true })
const target = defineModel<MapTarget>('target', { required: true })
const filters = defineModel<MapFilters>('filters', { required: true })
const showMints = defineModel<boolean>('showMints', { required: true })
const showExtinct = defineModel<boolean>('showExtinct', { required: true })
/** The continent the list narrows to and the map zooms to, or ''. */
const continent = defineModel<Continent | 'other' | ''>('continent', { default: '' })

function setFilter<K extends 'era' | 'circulation' | 'commemorative'>(key: K, value: string) {
  filters.value = { ...filters.value, [key]: value }
}

function clearFilters() {
  filters.value = { ...EMPTY_MAP_FILTERS }
  target.value = ''
}

function setYear(key: 'yearFrom' | 'yearTo', value: string) {
  const year = value.trim() === '' ? null : Number.parseInt(value, 10)
  filters.value = { ...filters.value, [key]: year === null || Number.isNaN(year) ? null : year }
}
</script>

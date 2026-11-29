<template>
  <!-- Scrolls both ways inside the page, the years on top and the countries on the left kept in sight. -->
  <div
    class="@container max-h-[calc(100dvh-14rem)] overflow-auto overscroll-contain rounded-md border border-border-subtle bg-surface md:max-h-[calc(100dvh-16rem)]"
    :style="sizes"
    data-testid="euro-grid-commemorative"
  >
    <div
      class="grid w-max"
      :style="{ gridTemplateColumns: `var(--euro-grid-label) repeat(${slots}, var(--euro-grid-cell))` }"
      role="group"
      :aria-label="t('sets.euroGrid.commemorative')"
    >
      <div class="sticky top-0 left-0 z-30 bg-surface" :style="{ gridRow: 1, gridColumn: 1 }" aria-hidden="true"></div>
      <div
        v-for="column in columns"
        :key="column.year"
        class="sticky top-0 z-20 bg-surface p-[3px]"
        :style="{ gridRow: 1, gridColumn: `${column.start} / span ${column.width}` }"
        aria-hidden="true"
        data-testid="euro-grid-year"
        :data-width="column.width"
      >
        <span class="flex h-10 items-center justify-center rounded-md bg-card text-[clamp(0.75rem,2.8cqw,0.9375rem)] font-semibold text-text-primary">{{ column.year }}</span>
      </div>

      <template v-for="(country, index) in countries" :key="country.country">
        <div class="sticky left-0 z-10 bg-surface p-[3px]" :style="{ gridRow: index + 2, gridColumn: 1 }" :data-testid="`euro-grid-country-${country.country}`">
          <span class="flex h-full flex-col items-center justify-center gap-1 rounded-md bg-card p-1 text-center">
            <span class="text-[clamp(1.125rem,4.5cqw,1.5rem)] leading-none" aria-hidden="true">{{ flagOfCode(country.country) }}</span>
            <span class="text-[clamp(0.625rem,2.4cqw,0.8125rem)] leading-tight font-medium [overflow-wrap:anywhere] text-text-primary">{{ releaseCountryName(country.country) }}</span>
          </span>
        </div>
        <template v-for="column in columns" :key="`${country.country}-${column.year}`">
          <div
            v-for="(release, slot) in coinsOf(country, column.year)"
            :key="release.id ?? release.imageUrl"
            class="p-[3px]"
            :style="{ gridRow: index + 2, gridColumn: column.start + slot }"
          >
            <EuroGridCoinTile
              :image-url="release.imageUrl"
              :placeholder="formatFaceValue(release.faceValue)"
              :label="coinLabel(country.country, release)"
              :owned="release.owned"
              :wished="release.wishlist === true"
              :faded="fadedByState(release.owned, state)"
              @click="emit('select', { kind: 'commemorative', release })"
            />
          </div>
        </template>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
// The €2 commemoratives: a row for each country, a column for each year
// (as wide as the most coins a country issued that year), each coin with
// the ECB's image and a tick when the collection has it. Sized to the
// screen: five coins across at least.
import { computed } from 'vue'
import type { CoinRelease, EuroGridCountry } from '@/api/client'
import EuroGridCoinTile from '@/components/euro-grid/EuroGridCoinTile.vue'
import { t } from '@/i18n'
import { formatFaceValue, releaseCountryName } from '@/utils/coinReleases'
import { flagOfCode } from '@/utils/countryFlags'
import { euroGridSizes, fadedByState, releaseYear, type EuroGridSelection, type EuroGridState } from '@/utils/euroGrid'

const props = withDefaults(defineProps<{
  /** The countries shown, in their order. */
  countries: EuroGridCountry[]
  /** The years shown, oldest first. */
  years: number[]
  state: EuroGridState
  /** A phone's zoom of the coins (1: the size that fits). */
  zoom?: number
}>(), { zoom: 1 })

const emit = defineEmits<{ select: [selection: EuroGridSelection] }>()

function coinsOf(country: EuroGridCountry, year: number): CoinRelease[] {
  return country.commemoratives.filter((release) => releaseYear(release) === year)
}

// Each year's first column and how many it takes: the most coins a country shown issued that year.
const columns = computed(() => {
  let start = 2
  return props.years.map((year) => {
    const width = Math.max(1, ...props.countries.map((country) => coinsOf(country, year).length))
    const column = { year, start, width }
    start += width
    return column
  })
})

const slots = computed(() => columns.value.reduce((total, column) => total + column.width, 0))

// At least five coins across the screen, the rest a scroll away; a year or
// two chosen, not larger than the circulation coins on a computer.
const sizes = computed(() => euroGridSizes(Math.min(slots.value, 5), { largest: '6.5rem', zoom: props.zoom }))

function coinLabel(country: string, release: CoinRelease): string {
  const parts = [formatFaceValue(release.faceValue), releaseCountryName(country), String(releaseYear(release)), release.title]
  if (release.owned) parts.push(t('sets.euroGrid.owned'))
  else if (release.wishlist) parts.push(t('collectionOverview.releases.onWishlist'))
  return parts.join(' · ')
}
</script>

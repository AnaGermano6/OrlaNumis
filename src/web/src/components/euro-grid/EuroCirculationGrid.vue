<template>
  <!-- Scrolls both ways inside the page, the values on top and the countries on the left kept in sight. -->
  <div
    class="@container max-h-[calc(100dvh-14rem)] overflow-auto overscroll-contain rounded-md border border-border-subtle bg-surface md:max-h-[calc(100dvh-16rem)]"
    :style="sizes"
    data-testid="euro-grid-circulation"
  >
    <div class="grid w-max" :style="{ gridTemplateColumns: `var(--euro-grid-label) repeat(${values.length}, var(--euro-grid-cell))` }" role="group" :aria-label="t('sets.euroGrid.circulation')">
      <div class="sticky top-0 left-0 z-30 bg-surface" :style="{ gridRow: 1, gridColumn: 1 }" aria-hidden="true"></div>
      <div
        v-for="(value, index) in values"
        :key="value"
        class="sticky top-0 z-20 bg-surface p-[3px]"
        :style="{ gridRow: 1, gridColumn: index + 2 }"
        aria-hidden="true"
      >
        <span class="flex h-10 items-center justify-center rounded-md bg-card px-0.5 text-center text-[clamp(0.625rem,2.8cqw,0.9375rem)] leading-tight font-semibold text-text-primary">{{ euroValueLabel(value) }}</span>
      </div>

      <template v-for="group in groups" :key="group.key">
        <div
          class="sticky left-0 z-10 bg-surface p-[3px]"
          :style="{ gridRow: `${group.row} / span ${group.series.length}`, gridColumn: 1 }"
          :data-testid="`euro-grid-country-${group.key}`"
        >
          <span class="flex h-full flex-col items-center justify-center gap-1 rounded-md bg-card p-1 text-center">
            <span class="text-[clamp(1.125rem,4.5cqw,1.5rem)] leading-none" aria-hidden="true">{{ group.flag }}</span>
            <span class="text-[clamp(0.625rem,2.4cqw,0.8125rem)] leading-tight font-medium [overflow-wrap:anywhere] text-text-primary">{{ group.name }}</span>
          </span>
        </div>
        <template v-for="(series, s) in group.series" :key="`${group.key}-${series.from}`">
          <div
            v-for="(coin, c) in series.coins"
            :key="`${group.key}-${series.from}-${coin.value}`"
            class="p-[3px]"
            :style="{ gridRow: group.row + s, gridColumn: c + 2 }"
          >
            <EuroGridCoinTile
              :image-url="coin.imageUrl"
              :placeholder="euroValueLabel(coin.value)"
              :label="coinLabel(group, series, coin)"
              :owned="coin.ownedYears.length > 0"
              :faded="group.key === 'common' ? false : fadedByState(coin.ownedYears.length > 0, state)"
              @click="emit('select', { kind: 'circulation', country: group.code, series, coin })"
            />
          </div>
        </template>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
// The circulation coins: a row for each series of a country (a new monarch,
// pope or design), the country's name spanning its rows, and a column for
// each of the eight values; the common side's two series first. Each coin
// shows the ECB's image, a tick when the collection has it. The eight values
// fit the screen's width, whatever it is.
import { computed } from 'vue'
import type { EuroGridCoin, EuroGridCountry, EuroGridSeries, EuroGridValue } from '@/api/client'
import EuroGridCoinTile from '@/components/euro-grid/EuroGridCoinTile.vue'
import { t } from '@/i18n'
import { JOINT_ISSUE, releaseCountryName } from '@/utils/coinReleases'
import { flagOfCode } from '@/utils/countryFlags'
import { euroGridSizes, euroValueLabel, fadedByState, seriesYears, type EuroGridSelection, type EuroGridState } from '@/utils/euroGrid'

const props = withDefaults(defineProps<{
  values: EuroGridValue[]
  /** The common side's series; null leaves them out. */
  commonSides: EuroGridSeries[] | null
  /** The countries shown, in their order. */
  countries: EuroGridCountry[]
  state: EuroGridState
  /** A phone's zoom of the coins (1: the size that fits). */
  zoom?: number
}>(), { zoom: 1 })

const emit = defineEmits<{ select: [selection: EuroGridSelection] }>()

// The eight values always across the whole width, the coins as large as it
// makes them: on the narrowest phone too.
const sizes = computed(() => euroGridSizes(props.values.length, { smallest: '1.75rem', zoom: props.zoom }))

interface Group {
  key: string
  /** The country's ISO code; '' for the common side. */
  code: string
  name: string
  flag: string
  series: EuroGridSeries[]
  /** Its first row in the grid (the values' is 1). */
  row: number
}

const groups = computed<Group[]>(() => {
  const list: Omit<Group, 'row'>[] = [
    ...(props.commonSides ? [{ key: 'common', code: '', name: t('sets.euroGrid.commonSides'), flag: flagOfCode(JOINT_ISSUE), series: props.commonSides }] : []),
    ...props.countries.map((country) => ({ key: country.country, code: country.country, name: releaseCountryName(country.country), flag: flagOfCode(country.country), series: country.series })),
  ]
  let row = 2
  return list.map((group) => {
    const placed = { ...group, row }
    row += group.series.length
    return placed
  })
})

function coinLabel(group: Group, series: EuroGridSeries, coin: EuroGridCoin): string {
  const parts = [euroValueLabel(coin.value), group.name, seriesYears(series)]
  if (coin.ownedYears.length) parts.push(t('sets.euroGrid.owned'))
  return parts.join(' · ')
}
</script>

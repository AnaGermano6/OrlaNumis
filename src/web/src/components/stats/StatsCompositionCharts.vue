<template>
  <!-- Each part is marked (data-jump) for the shortcuts at the top of the statistics' tab. -->
  <div class="flex flex-col gap-6" data-testid="composition-charts">
    <!-- On the coins' tab, how much of each country's catalogue they fill with the decades under it (filling
         the column) and, beside them, what the tab puts there (the progress). -->
    <div v-if="showsLeaders || $slots['beside-leaders']" class="grid scroll-mt-24 gap-6 lg:grid-cols-2" data-jump="completion" data-testid="composition-leaders-row">
      <div v-if="showsLeaders" class="flex min-w-0 flex-col gap-6" data-testid="composition-leaders-column">
        <StatsCountryLeaders class="min-w-0" :countries="catalogue ?? []" />
        <StatsDecades v-if="showsDecades" class="min-w-0 flex-1 scroll-mt-24" data-jump="decades" :by-decade="stats.byDecade" />
      </div>
      <slot name="beside-leaders" />
    </div>

    <StatsDecades v-if="showsDecades && !showsLeaders" class="scroll-mt-24" data-jump="decades" :by-decade="stats.byDecade" />

    <StatsBarChart
      v-if="monetarySystems.bars.length"
      class="scroll-mt-24"
      data-jump="systems"
      :title="t('stats.charts.byMonetarySystem')"
      :items="monetarySystems.bars"
      :fill-class="() => 'fill-era'"
      :wide="true"
      data-testid="stats-monetary-systems"
    >
      <template #label="{ item }">
        <span :title="monetarySystemBarLabel(item.label, monetarySystems.others)">{{ monetarySystemBarLabel(item.label, monetarySystems.others) }}</span>
      </template>
    </StatsBarChart>

    <!-- The themes, once an item has one; until then, those the app can propose from the coins' names (not among the banknotes). -->
    <div v-if="showsThemes" class="flex min-w-0 scroll-mt-24 flex-col" data-jump="themes">
      <StatsThemes v-if="stats.byTheme?.length" :themes="stats.byTheme" />
      <section v-else class="card flex flex-wrap items-center justify-between gap-3" data-testid="stats-no-themes">
        <div class="min-w-0">
          <h2 class="m-0 text-lg">{{ t('stats.themeSuggestions.noThemesTitle') }}</h2>
          <p class="m-0 mt-1 text-body text-text-secondary">{{ t('stats.themeSuggestions.noThemesBody') }}</p>
        </div>
        <RouterLink :to="{ path: '/stats/health', query: { complete: 'themes' } }" class="btn btn-primary" data-testid="stats-suggest-themes">{{ t('stats.completeData.suggestThemes') }}</RouterLink>
      </section>
    </div>

    <!-- The eras, or each country's periods in their place (Admin › Propriedades). -->
    <div v-if="showsEras" class="flex min-w-0 scroll-mt-24 flex-col" data-jump="eras">
      <StatsEras :eras="stats.byEra" />
    </div>
    <div v-else-if="periodsShown" class="flex min-w-0 scroll-mt-24 flex-col" data-jump="periods">
      <StatsPeriods :periods="stats.byPeriod ?? []" :gallery="gallery" />
    </div>

    <!-- The rulers, unless the periods are shown: their regimes would repeat them. -->
    <StatsRulers v-if="!periodsShown" class="scroll-mt-24" data-jump="rulers" :rulers="rulers" :total="stats.totalCoins" :gallery="gallery" />

    <div v-if="heatMapBy && stats.byTheme?.length" class="flex min-w-0 scroll-mt-24 flex-col" data-jump="heatMap">
      <StatsHeatMap :key="`${heatMapBy}-${kind}`" ref="heatMapRef" :by="heatMapBy" :kind="kind" />
    </div>
  </div>
</template>

<script setup lang="ts">
// What the collection is made of — its decades, monetary systems, themes,
// eras (or each country's periods), rulers and the heat map of eras (or
// periods) by theme; of the coins, first how much of each country's
// catalogue they fill (and beside it what the tab puts there: the progress)
// — of every item, or of the coins or the banknotes only: each chart counts,
// and opens the gallery of, those. In each of the statistics' tabs.
import { computed, ref } from 'vue'
import type { CatalogueCountry, StatsKind } from '@/api/client'
import StatsBarChart, { type BarItem } from '@/components/stats/StatsBarChart.vue'
import StatsCountryLeaders from '@/components/stats/StatsCountryLeaders.vue'
import StatsDecades from '@/components/stats/StatsDecades.vue'
import StatsEras from '@/components/stats/StatsEras.vue'
import StatsHeatMap from '@/components/stats/StatsHeatMap.vue'
import StatsPeriods from '@/components/stats/StatsPeriods.vue'
import StatsRulers from '@/components/stats/StatsRulers.vue'
import StatsThemes from '@/components/stats/StatsThemes.vue'
import { t } from '@/i18n'
import { periodsInEraPlace, showsEra } from '@/i18n/coinVocabulary'
import type { StatsResponse } from '@/types'
import { monetarySystemBarLabel, monetarySystemBars } from '@/utils/monetarySystems'

const props = withDefaults(defineProps<{
  stats: StatsResponse
  /** What the charts count: every item ('') or one kind. */
  kind?: StatsKind
  /** The catalogue's countries, for how much of each one's coins the collection has (the coins' tab). */
  catalogue?: CatalogueCountry[] | null
}>(), { kind: '', catalogue: null })

const stats = computed(() => props.stats)
const heatMapRef = ref<InstanceType<typeof StatsHeatMap>>()

// The banknotes' charts open their own gallery.
const gallery = computed(() => (props.kind === 'banknote' ? 'banknotes' : 'coins'))
// The catalogue is of coins: on their tab only (the whole collection's would repeat it).
const showsLeaders = computed(() => props.kind === 'coin' && (props.catalogue?.length ?? 0) > 0)
const showsDecades = computed(() => (stats.value.byDecade?.length ?? 0) > 0)
const monetarySystems = computed(() => monetarySystemBars(stats.value.byMonetarySystem))
const eraItems = computed<BarItem[]>(() => stats.value.byEra?.map((entry) => ({ label: entry.era, count: entry.count })) ?? [])
// The eras only tell something when the collection has more than one.
const showsEras = computed(() => showsEra() && eraItems.value.length > 1)
const periodsShown = computed(() => !showsEra() && periodsInEraPlace() && (stats.value.byPeriod?.length ?? 0) > 1)
// The heat map's rows: the eras when there is more than one, or each
// country's periods in their place; none when the era is hidden.
const heatMapBy = computed<'era' | 'period' | null>(() => {
  if (showsEra()) return eraItems.value.length > 1 ? 'era' : null
  return periodsInEraPlace() && (stats.value.byPeriod?.length ?? 0) > 1 ? 'period' : null
})
// Every ruler with its country; from an older server, its first ten without.
const rulers = computed(() => stats.value.rulers ?? stats.value.byRuler?.map((entry) => ({ ...entry, country: '' })) ?? [])
// No proposal of themes for the coins among the banknotes.
const showsThemes = computed(() => (stats.value.byTheme?.length ?? 0) > 0 || props.kind !== 'banknote')

/** Loads the heat map again (a pull to refresh). */
async function fetchDistribution() {
  await heatMapRef.value?.fetchDistribution()
}

defineExpose({ fetchDistribution })
</script>

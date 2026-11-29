<template>
  <!-- Two a row, as the statistics' numbers: a tap zooms the map to the continent, a second back out. -->
  <section class="grid grid-cols-2 gap-3" :aria-label="t('map.continents.title')" data-testid="map-continent-kpis">
    <button
      v-for="row in totals"
      :key="row.continent"
      type="button"
      class="flex min-w-0 cursor-pointer flex-col items-center gap-1 rounded-md border bg-card p-4 text-center transition-colors hover:border-gold focus-visible:outline-2 focus-visible:outline-gold focus-visible:outline-offset-2"
      :class="row.continent === selected ? 'border-gold bg-gold-glow' : 'border-border-subtle'"
      :aria-pressed="row.continent === selected"
      :title="t('map.country.countries', { count: row.places })"
      :data-testid="`map-continent-kpi-${row.continent}`"
      @click="emit('select', row.continent === selected ? '' : row.continent)"
    >
      <span class="whitespace-nowrap font-display text-xl font-semibold text-text-primary">{{ formatNumber(row.coins) }}</span>
      <span class="text-label font-semibold tracking-[0.08em] text-text-muted uppercase">{{ t(CONTINENT_LABEL_KEYS[row.continent]) }}</span>
      <span v-if="row.value > 0" class="text-chip text-text-muted">{{ formatCurrency(row.value) }}</span>
    </button>
  </section>
</template>

<script setup lang="ts">
// The coins and their value by continent, as numbers to read at a glance (a
// phone's map, where the continent is chosen among the map's options): each
// continent's coins, its name and what they are worth; how many countries in
// its tooltip. A tap chooses it, as the options do.
import { t } from '@/i18n'
import { CONTINENT_LABEL_KEYS, type ContinentTotals } from '@/utils/collectionMap'
import type { Continent } from '@/utils/mapGeography'
import { formatCurrency } from '@/utils/format'
import { formatNumber } from '@/utils/numberFormat'

defineProps<{
  totals: ContinentTotals[]
  /** The chosen continent, or ''. */
  selected: Continent | 'other' | ''
}>()

const emit = defineEmits<{ select: [continent: Continent | 'other' | ''] }>()
</script>

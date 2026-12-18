<template>
  <!-- The coins of each period of each country (the era's place in a modern
       collection); each opens its coins in the gallery. -->
  <StatsBarChart
    :title="t('stats.charts.byPeriod')"
    :hint="gallery === 'banknotes' ? t('stats.periods.hintBanknotes') : t('stats.periods.hint')"
    :items="items"
    :fill-class="() => 'fill-era'"
    :wide="true"
    openable
    :open-title="(item) => t(gallery === 'banknotes' ? 'stats.periods.openBanknotes' : 'stats.periods.open', { period: entryOf(item.label)?.period ?? '' })"
    data-testid="stats-periods"
    @open="open($event.label)"
  >
    <!-- The period, and its country beneath it: many countries have a «União
         Europeia (Euro)». A long name goes on two lines rather than lose its
         end («República Portuguesa 1910–1969» and «… 1986–2001»). -->
    <template #label="{ item }">
      <span class="line-clamp-2 block whitespace-normal leading-tight" :title="titleOf(item.label)">{{ entryOf(item.label)?.period }}</span>
      <span class="block truncate text-chip text-text-muted" data-testid="stats-period-country">{{ entryOf(item.label)?.country }}</span>
    </template>
  </StatsBarChart>
  <button
    v-if="hidden"
    type="button"
    class="btn btn-ghost btn-sm mt-3 self-start"
    data-testid="stats-periods-all"
    @click="showAll = true"
  >
    {{ t('stats.periods.showAll', { count: hidden }) }}
  </button>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import StatsBarChart, { type BarItem } from '@/components/stats/StatsBarChart.vue'
import { useOpenBanknotes } from '@/composables/useOpenBanknotes'
import { useOpenGallery } from '@/composables/useOpenGallery'
import { t } from '@/i18n'
import type { StatsResponse } from '@/types'

type PeriodEntry = NonNullable<StatsResponse['byPeriod']>[number]

const props = defineProps<{
  periods: PeriodEntry[]
  /** The gallery a period opens: the coins' (the default), or the banknotes' when only they are counted. */
  gallery?: 'coins' | 'banknotes'
}>()

/** The periods shown before «Ver todos». */
const FIRST = 8

const openGallery = useOpenGallery()
const openBanknotes = useOpenBanknotes()
const showAll = ref(false)

// A period is one of its country: the same name in two countries is two bars.
const keyOf = (entry: PeriodEntry) => `${entry.country}␟${entry.period}`
const byKey = computed(() => new Map(props.periods.map((entry) => [keyOf(entry), entry])))
const shown = computed(() => (showAll.value ? props.periods : props.periods.slice(0, FIRST)))
const items = computed<BarItem[]>(() => shown.value.map((entry) => ({ label: keyOf(entry), count: entry.count })))
const hidden = computed(() => props.periods.length - shown.value.length)

function entryOf(key: string): PeriodEntry | undefined {
  return byKey.value.get(key)
}

function titleOf(key: string): string {
  const entry = entryOf(key)
  return entry ? `${entry.period} · ${entry.country}` : ''
}

function open(key: string) {
  const entry = entryOf(key)
  if (!entry) return
  if (props.gallery === 'banknotes') openBanknotes({ country: entry.country, period: entry.period })
  else openGallery({ country: entry.country, period: entry.period })
}
</script>
